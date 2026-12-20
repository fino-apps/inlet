package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/fino-apps/inlet/backend/infra/nacos"
	"github.com/fino-apps/inlet/backend/internal/inlet/api"
	"github.com/fino-apps/inlet/backend/internal/inlet/api/endpoint"
	"github.com/fino-apps/inlet/backend/internal/inlet/api/endpoint/middleware"
	transport "github.com/fino-apps/inlet/backend/internal/inlet/api/http"
	"github.com/fino-apps/inlet/backend/internal/inlet/app"
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/service"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/repo"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/dao"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/vault"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/fino-io/finokit/config"
	"github.com/fino-io/finokit/logs"
	gokitmetrics "github.com/fino-io/gokit/metrics"
	nserver "github.com/fino-io/gokit/server"
	"github.com/fino-io/gokit/tracing"
	"go.opentelemetry.io/otel/trace"
)

const (
	dsmPackageDir = "/var/packages/inlet"
	dsmWebDir     = "/var/packages/inlet/target/web"
	dsmListenAddr = "127.0.0.1:8082"
)

func loadConfig() (nserver.Config, error) {
	if err := nacos.LoadServiceConfig("inlet-server"); err != nil {
		return nserver.Config{}, err
	}

	var cfg nserver.Config
	if err := config.ScanFrom(&cfg, "inletServer", "server"); err != nil {
		return nserver.Config{}, err
	}

	if err := logs.NewConfig(); err != nil {
		return nserver.Config{}, err
	}

	return cfg, nil
}

func detectDSMWeb() (string, error) {
	if _, err := os.Stat(dsmPackageDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}

	info, err := os.Stat(dsmWebDir)
	if err != nil || !info.IsDir() {
		return "", errors.New("DSM web directory not found: " + dsmWebDir)
	}
	return dsmWebDir, nil
}

func serve(ctx context.Context, cfg nserver.Config) error {
	web, err := detectDSMWeb()
	if err != nil {
		return err
	}

	var localRoot string
	if web == "" {
		localRoot, err = filepath.Abs("files")
		if err != nil {
			return err
		}
		if err := os.MkdirAll(localRoot, 0o755); err != nil {
			return err
		}
	}

	tracer, shutdownTrace, err := tracing.New("inlet-server")
	if err != nil {
		logs.Warnw("failed to initialize tracing", "error", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), nserver.DefaultShutdownTimeout)
		defer cancel()
		if err := shutdownTrace(shutdownCtx); err != nil {
			logs.Warnw("failed to shut down tracing", "error", err)
		}
	}()

	instrumentation, err := gokitmetrics.New("inlet")
	if err != nil {
		logs.Warnw("failed to initialize metrics", "error", err)
		instrumentation = gokitmetrics.Disabled()
	}

	deps, err := newInfra()
	if err != nil {
		return err
	}
	defer func() {
		if err := deps.close(); err != nil {
			logs.Errorw("failed to close infrastructure", "error", err)
		}
	}()

	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	server, workspace, err := buildServer(runCtx, deps, localRoot)
	if err != nil {
		return err
	}
	defer func() {
		if err := workspace.Close(); err != nil {
			logs.Errorw("failed to close workspace", "error", err)
		}
	}()

	go func() {
		select {
		case err := <-workspace.Failure():
			cancel(err)
		case <-runCtx.Done():
		}
	}()

	if web != "" {
		err = serveDSM(runCtx, server, tracer, instrumentation, web)
	} else {
		err = api.RunContext(runCtx, cfg, server, tracer, instrumentation)
	}
	if cause := context.Cause(runCtx); cause != nil && !errors.Is(cause, context.Canceled) {
		return errors.Join(err, cause)
	}
	return err
}

// Keep the generated HTTP transport behind DSM auth and static file serving on one listener.
func serveDSM(ctx context.Context, service pb.InletServiceServer, tracer trace.Tracer, instrumentation *gokitmetrics.Instrumentation, web string) error {
	endpoints := middleware.WrapEndpoints(endpoint.NewEndpoints(service), middleware.DefaultOptions(tracer))
	apiHandler := transport.NewHandler(endpoints, tracer, instrumentation.HTTPMiddleware)
	handler := workbench(authorize, apiHandler, http.FileServer(http.Dir(web)))

	server := &http.Server{
		Addr:              dsmListenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	done := make(chan error, 1)
	go func() {
		done <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), nserver.DefaultShutdownTimeout)
		defer cancel()
		return server.Shutdown(shutdown)
	case err := <-done:
		return err
	}
}

func buildServer(ctx context.Context, deps infra, localRoot string) (pb.InletServiceServer, *service.Workspace, error) {
	if err := migrateSchema(deps.DB); err != nil {
		return nil, nil, err
	}

	sourceRepo := repo.NewSourceRepo(repo.SourceRepoDeps{
		SourceDao:      dao.NewSourceDaoImpl(deps.DB),
		PageTokenCodec: deps.Pagination,
	})
	taskRepo := repo.NewTaskRepo(repo.TaskRepoDeps{
		TaskDao:        dao.NewTaskDaoImpl(deps.DB),
		PageTokenCodec: deps.Pagination,
	})
	transferRepo := repo.NewTransferRepo(repo.TransferRepoDeps{
		TransferDao:    dao.NewTransferDaoImpl(deps.DB),
		PageTokenCodec: deps.Pagination,
	})
	fingerprintRepo := repo.NewFingerprintRepo(repo.FingerprintRepoDeps{
		FingerprintDao: dao.NewFingerprintDaoImpl(deps.DB),
		PageTokenCodec: deps.Pagination,
	})

	credentialVault, err := vault.NewAESGCMVault(os.Getenv("INLET_WEBDAV_CREDENTIAL_KEY"))
	if err != nil {
		return nil, nil, err
	}

	workspace, err := service.NewWorkspace(ctx, service.WorkspaceDeps{
		Sources:      sourceRepo,
		Tasks:        taskRepo,
		Transfers:    transferRepo,
		Fingerprints: fingerprintRepo,
		Vault:        credentialVault,
		LocalRoot:    localRoot,
	})
	if err != nil {
		return nil, nil, err
	}

	return app.NewService(app.ServiceDeps{
		Workspace: workspace,
	}), workspace, nil
}

package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/fino-apps/inlet/backend/infra/nacos"
	"github.com/fino-apps/inlet/backend/internal/inlet/api/endpoint"
	"github.com/fino-apps/inlet/backend/internal/inlet/api/endpoint/middleware"
	transport "github.com/fino-apps/inlet/backend/internal/inlet/api/http"
	"github.com/fino-apps/inlet/backend/internal/inlet/app"
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/service"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/repo"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/dao"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/vault"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/fino-io/finokit/logs"
	"github.com/fino-io/gokit/metrics"
	"go.opentelemetry.io/otel"
)

const (
	dsmPackageDir = "/var/packages/inlet"
	dsmWebDir     = "/var/packages/inlet/target/web"
)

func loadConfig() (string, error) {
	if err := nacos.LoadServiceConfig("inlet-server"); err != nil {
		return "", err
	}
	web, err := detectDSMWeb()
	if err != nil {
		return "", err
	}
	return web, logs.NewConfig()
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

// Keep the generated HTTP transport behind DSM auth without a second listener.
func serve(ctx context.Context, web string) error {
	var localRoot string
	addr := "127.0.0.1:8082"
	if web == "" {
		addr = "127.0.0.1:32197"
		var err error
		localRoot, err = filepath.Abs("files")
		if err != nil {
			return err
		}
		if err := os.MkdirAll(localRoot, 0o755); err != nil {
			return err
		}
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

	api, workspace, err := buildServer(ctx, deps, localRoot)
	if err != nil {
		return err
	}
	defer func() {
		if err := workspace.Close(); err != nil {
			logs.Errorw("failed to close workspace", "error", err)
		}
	}()

	tracer := otel.Tracer("inlet")
	endpoints := middleware.WrapEndpoints(endpoint.NewEndpoints(api), middleware.DefaultOptions(tracer))
	handler := transport.NewHandler(endpoints, tracer, metrics.Disabled().HTTPMiddleware)
	if web != "" {
		handler = workbench(authorize, handler, http.FileServer(http.Dir(web)))
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	case err := <-workspace.Failure():
		server.Close()
		return err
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

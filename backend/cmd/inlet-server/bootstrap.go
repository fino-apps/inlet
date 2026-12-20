package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/fino-apps/inlet/backend/infra/nacos"
	"github.com/fino-apps/inlet/backend/internal/inlet/api/endpoint"
	"github.com/fino-apps/inlet/backend/internal/inlet/api/endpoint/middleware"
	transport "github.com/fino-apps/inlet/backend/internal/inlet/api/http"
	"github.com/fino-apps/inlet/backend/internal/inlet/app"
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/service"
	"github.com/fino-io/finokit/logs"
	"github.com/fino-io/gokit/metrics"
	"go.opentelemetry.io/otel"
)

func loadConfig() (string, error) {
	if err := nacos.LoadServiceConfig("inlet-server"); err != nil {
		return "", err
	}
	return os.Getenv("INLET_DSM_WEB"), logs.NewConfig()
}

// Keep the generated HTTP transport behind DSM auth without a second listener.
func serve(ctx context.Context, web string) error {
	workspace, err := service.Open(ctx, "workspace.db", os.Getenv("INLET_WEBDAV_CREDENTIAL_KEY"))
	if err != nil {
		return err
	}
	defer workspace.Close()

	tracer := otel.Tracer("inlet")
	api := app.NewService(app.ServiceDeps{Workspace: workspace})
	endpoints := middleware.WrapEndpoints(endpoint.NewEndpoints(api), middleware.DefaultOptions(tracer))
	handler := transport.NewHandler(endpoints, tracer, metrics.Disabled().HTTPMiddleware)
	addr := "127.0.0.1:32197"
	if web != "" {
		addr = "127.0.0.1:8082"
		handler = workbench(authorize, handler, http.FileServer(http.Dir(web)))
	} else if os.Getenv("INLET_LOCAL_ROOT") == "" {
		return errors.New("set INLET_DSM_WEB or INLET_LOCAL_ROOT")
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

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sabbir185/crawling/config"
	"github.com/Sabbir185/crawling/infra/db"
	"github.com/Sabbir185/crawling/internal"
	"github.com/Sabbir185/crawling/internal/crawler"
	"github.com/Sabbir185/crawling/internal/job"
	"github.com/Sabbir185/crawling/internal/middleware"
	"github.com/Sabbir185/crawling/internal/source"
	"github.com/Sabbir185/crawling/internal/worker"
	"github.com/Sabbir185/crawling/pkg/logger"
)

const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 60 * time.Second
	writeTimeout      = 90 * time.Second
	idleTimeout       = 2 * time.Minute
	maxHeaderBytes    = 64 << 10
	shutdownTimeout   = 20 * time.Second
)

func main() {
	cnf := config.LoadConfig()
	logger.Setup(cnf.Observability, cnf.App.Production())

	database, err := db.Connect(cnf.DB.Url)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	sources, err := source.NewCatalog()
	if err != nil {
		slog.Error("site files could not be read", "error", err)
		os.Exit(1)
	}

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	jobWorker := worker.New(
		job.NewQueue(database),
		sources,
		crawler.NewClient(cnf.Crawl),
		cnf.Crawl,
	)
	go func() {
		defer close(workerDone)
		jobWorker.Run(workerCtx)
	}()

	mux := internal.RegisterRoutes(job.Deps{
		Service:    job.NewService(job.NewRepository(database), cnf.Crawl, sources.Domains()),
		TrustProxy: cnf.App.TrustProxy,
	})

	server := &http.Server{
		Addr:              ":" + cnf.App.Port,
		Handler:           middleware.Apply(cnf.App, mux),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn),
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("starting server", "app", cnf.App.Name, "port", cnf.App.Port, "env", cnf.App.Env)
		serverErrors <- server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	case sig := <-quit:
		slog.Info("server is shutting down", "signal", sig.String())
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced to shut down", "error", err)
	}
	stopWorker()
	<-workerDone
	slog.Info("server exited properly")
}

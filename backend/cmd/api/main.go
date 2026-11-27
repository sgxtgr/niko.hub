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

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/config"
	"niko-hub/core-service/internal/eventbus"
	"niko-hub/core-service/internal/httpapi"
	"niko-hub/core-service/internal/kim"
	"niko-hub/core-service/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()
	database, err := store.Open(startupCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer database.Close()

	var materials *kim.Reader
	if cfg.MinIOEndpoint != "" {
		objects, err := kim.NewMinIO(cfg.MinIOEndpoint, cfg.MinIOBucket, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOSecure)
		if err != nil {
			return err
		}
		materials = kim.NewReader(objects)
	}
	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	authService := auth.NewService(database, tokens)
	handler := httpapi.NewHandler(authService, database, database, cfg.CookieSecure)
	router, err := httpapi.NewRouter(handler, tokens, cfg.TrustedProxies, cfg.AllowedOrigins,
		httpapi.NewCore04(database, materials), httpapi.NewCore03(database, materials))
	if err != nil {
		return err
	}
	httpapi.MountChat(router, tokens, database, materials, os.Getenv("YANDEX_API_KEY"), os.Getenv("YANDEX_FOLDER_ID"))
	if len(cfg.KafkaBrokers) > 0 {
		workerCtx, cancelWorkers := context.WithCancel(context.Background())
		workersDone := make(chan struct{})
		go func() {
			defer close(workersDone)
			eventbus.Run(workerCtx, database, cfg.KafkaBrokers, cfg.KafkaGroup, logger)
		}()
		defer func() {
			cancelWorkers()
			<-workersDone
		}()
	}

	server := &http.Server{
		Addr: cfg.HTTPAddr, Handler: router,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("core service started", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case <-shutdownSignal.Done():
		logger.Info("shutting down")
	case err = <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancelShutdown()
	return server.Shutdown(shutdownCtx)
}

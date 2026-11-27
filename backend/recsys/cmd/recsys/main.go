package main

import (
	"context"
	"errors"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/segmentio/kafka-go"
	"log/slog"
	"net/http"
	"niko-hub/recsys-service/internal/config"
	"niko-hub/recsys-service/internal/consumer"
	"niko-hub/recsys-service/internal/metadata"
	"niko-hub/recsys-service/internal/recommendation"
	"niko-hub/recsys-service/internal/repository/postgres"
	api "niko-hub/recsys-service/internal/transport/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, e := config.FromEnv()
	if e != nil {
		return e
	}
	engine, e := recommendation.NewEngine(cfg)
	if e != nil {
		return e
	}
	secret, issuer := os.Getenv("JWT_SECRET"), os.Getenv("JWT_ISSUER")
	if len(secret) < 32 || issuer == "" || os.Getenv("DATABASE_URL") == "" {
		return errors.New("DATABASE_URL, JWT_SECRET (32+ characters), JWT_ISSUER required")
	}
	r, e := postgres.Open(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		return e
	}
	defer r.Close()
	errc := make(chan error, 2)
	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		k := kafka.NewReader(kafka.ReaderConfig{Brokers: strings.Split(brokers, ","), Topic: "test-submissions", GroupID: "recsys-service", StartOffset: kafka.FirstOffset})
		defer k.Close()
		go func() { errc <- consumer.Run(ctx, k, r) }()
	} else {
		slog.Warn("Kafka disabled: local HTTP-only mode")
	}
	if endpoint := os.Getenv("MINIO_ENDPOINT"); endpoint != "" {
		c, e := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""), Secure: os.Getenv("MINIO_SECURE") == "true"})
		if e != nil {
			return e
		}
		go func() {
			for {
				syncCtx, stop := context.WithTimeout(ctx, 60*time.Second)
				e := metadata.Sync(syncCtx, r, c)
				stop()
				if e != nil {
					slog.Warn("metadata sync incomplete")
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Minute):
				}
			}
		}()
	}
	addr := os.Getenv("RECSYS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8082"
	}
	s := &http.Server{Addr: addr, Handler: api.Handler(r, engine, secret, issuer), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() { errc <- s.ListenAndServe() }()
	slog.Info("RecSys final candidate started", "address", addr)
	select {
	case <-ctx.Done():
	case e = <-errc:
	}
	cancel()
	shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	_ = s.Shutdown(shutdown)
	if errors.Is(e, http.ErrServerClosed) || errors.Is(e, context.Canceled) {
		return nil
	}
	return e
}
func main() {
	if e := run(); e != nil {
		slog.Error("RecSys stopped; check configuration, database and broker")
		os.Exit(1)
	}
}

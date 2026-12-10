package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	pb "marketplace/api/proto"
	"marketplace/inventory-service/internal/config"
	"marketplace/inventory-service/internal/handler"
	"marketplace/inventory-service/internal/kafka"
	"marketplace/inventory-service/internal/repo"
)

func runMigrations(dsn, path string) error {
	m, err := migrate.New("file://"+path, dsn)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	// Postgres
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		slog.Error("pg connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := runMigrations(cfg.PostgresDSN, cfg.MigrationsPath); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	itemRepo := repo.NewItemRepo(pool)

	// Kafka consumer
	consumer := kafka.NewConsumer(
		[]string{cfg.KafkaBroker}, cfg.KafkaTopic, cfg.KafkaGroup, itemRepo,
	)
	defer consumer.Close()
	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		if err := consumer.Run(ctx); err != nil {
			slog.Error("consumer stopped", "err", err)
			stop()
		}
	}()

	mux := http.NewServeMux()
	h := handler.NewHTTPHandler(itemRepo)
	mux.HandleFunc("GET /items", h.ListItems)
	httpServer := &http.Server{Addr: cfg.HTTPPort, Handler: mux}
	go func() {
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http", "err", err)
			stop()
		}
	}()

	// gRPC
	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		slog.Error("listen", "err", err)
		os.Exit(1)
	}
	srv := grpc.NewServer()
	pb.RegisterInventoryServer(srv, handler.NewGRPCHandler(itemRepo))
	reflection.Register(srv) // удобно для grpcurl

	go func() {
		slog.Info("grpc listening", "addr", cfg.GRPCPort)
		if err := srv.Serve(lis); err != nil {
			slog.Error("grpc serve", "err", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	timer := time.AfterFunc(5*time.Second, srv.Stop)
	defer timer.Stop()
	srv.GracefulStop()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		_ = httpServer.Close()
	}
	<-consumerDone
}

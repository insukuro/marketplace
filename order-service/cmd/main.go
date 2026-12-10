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

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	pb "marketplace/api/proto"
	"marketplace/order-service/internal/config"
	"marketplace/order-service/internal/handler"
	"marketplace/order-service/internal/kafka"
	"marketplace/order-service/internal/repo"
	"marketplace/order-service/internal/service"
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
	cfg := config.Load()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		slog.Error("pg", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := runMigrations(cfg.PostgresDSN, cfg.MigrationsPath); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	// gRPC клиент к Inventory
	conn, err := grpc.NewClient(cfg.InventoryGRPC,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("grpc dial", "err", err)
		os.Exit(1)
	}
	defer conn.Close()

	invClient := service.NewInventoryAdapter(pb.NewInventoryClient(conn))

	// Kafka producer
	prod := kafka.NewProducer([]string{cfg.KafkaBroker}, cfg.KafkaTopic)
	defer prod.Close()

	orderRepo := repo.NewOrderRepo(pool)
	svc := service.New(orderRepo, invClient, prod)

	r := chi.NewRouter()
	h := handler.New(svc)
	r.Post("/orders", h.CreateOrder)
	r.Get("/orders", h.ListOrders)
	r.Get("/orders/{id}", h.GetOrder)

	srv := &http.Server{Addr: cfg.HTTPPort, Handler: r}

	go func() {
		slog.Info("http listening", "addr", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}

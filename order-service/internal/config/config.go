package config

import "os"

type Config struct {
	MigrationsPath string
	HTTPPort       string
	PostgresDSN    string
	RedisAddr      string
	KafkaBroker    string
	KafkaTopic     string
	InventoryGRPC  string
}

func Load() Config {
	return Config{
		MigrationsPath: getenv("MIGRATIONS_PATH", "migrations/orders"),
		HTTPPort:       getenv("HTTP_PORT", ":8080"),
		PostgresDSN:    getenv("POSTGRES_DSN", "postgres://app:app@postgres:5432/orders?sslmode=disable"),
		RedisAddr:      getenv("REDIS_ADDR", "redis:6379"),
		KafkaBroker:    getenv("KAFKA_BROKER", "kafka:9092"),
		KafkaTopic:     getenv("KAFKA_TOPIC", "order.created"),
		InventoryGRPC:  getenv("INVENTORY_GRPC", "inventory-service:50051"),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

package config

import "os"

type Config struct {
	MigrationsPath string
	GRPCPort       string
	HTTPPort       string
	PostgresDSN    string
	RedisAddr      string
	KafkaBroker    string
	KafkaTopic     string
	KafkaGroup     string
}

func Load() Config {
	return Config{
		MigrationsPath: getenv("MIGRATIONS_PATH", "migrations/inventory"),
		GRPCPort:       getenv("GRPC_PORT", ":50051"),
		HTTPPort:       getenv("HTTP_PORT", ":8081"),
		PostgresDSN:    getenv("POSTGRES_DSN", "postgres://app:app@postgres:5432/inventory?sslmode=disable"),
		RedisAddr:      getenv("REDIS_ADDR", "redis:6379"),
		KafkaBroker:    getenv("KAFKA_BROKER", "kafka:9092"),
		KafkaTopic:     getenv("KAFKA_TOPIC", "order.created"),
		KafkaGroup:     getenv("KAFKA_GROUP", "inventory-group"),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

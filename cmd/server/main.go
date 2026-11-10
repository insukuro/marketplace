package main

import (
	"log/slog"
	"net"
	"os"

	greeterv1 "github.com/insukuro/myapp/gen/greeter/v1"
	"github.com/insukuro/myapp/internal/interceptor"
	"github.com/insukuro/myapp/internal/service"
	"github.com/joho/godotenv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// --- НАСТРОЙКА ЛОГГЕРА ---
	// Создаем текстовый хэндлер для вывода в консоль (os.Stdout)
	// LevelDebug позволяет видеть вообще всё
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true, // Показывает файл и строку, где вызван лог
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
	slog.SetDefault(logger) // Делаем этот логгер глобальным

	// --- ЗАГРУЗКА ОКРУЖЕНИЯ ---
	_ = godotenv.Load()
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		// Лучше не паниковать, а задать дефолт
		port = "50052"
	}

	// --- ЗАПУСК СЕРВЕРА ---
	lis, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		// Обрати внимание: "error", err (ключ-значение)
		slog.Error("Не удалось запустить слушатель", "error", err)
		os.Exit(1)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.LoggingInterceptor),
	)
	// Создаем кэш
	userCache := service.NewCache()

	// Передаем его в Greeter
	greeterv1.RegisterGreeterServer(s, service.NewGreeter(userCache))

	reflection.Register(s)

	// slog.Info вместо log.Println
	slog.Info("gRPC сервер успешно запущен", "address", "127.0.0.1:"+port)

	if err := s.Serve(lis); err != nil {
		slog.Error("Ошибка при работе сервера", "error", err)
		os.Exit(1)
	}
}

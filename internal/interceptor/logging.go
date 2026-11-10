package interceptor

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
)

// LoggingInterceptor — это функция, которая оборачивает вызов метода
func LoggingInterceptor(
	ctx context.Context, // контекст запроса
	req interface{}, // сами данные запроса
	info *grpc.UnaryServerInfo, // инфа о методе (например, его имя)
	handler grpc.UnaryHandler, // САМ ВЫЗОВ твоего метода (SayHello и т.д.)
) (interface{}, error) {
	// 1. Засекаем время ДО вызова
	start := time.Now()

	// 2. Вызываем твой метод (handler)
	resp, err := handler(ctx, req)

	// 3. Засекаем время ПОСЛЕ и считаем разницу
	duration := time.Since(start)

	// 4. Логируем результат
	if err != nil {
		slog.Error("gRPC запрос завершился с ошибкой",
			"method", info.FullMethod,
			"duration", duration,
			"error", err,
		)
	} else {
		slog.Info("gRPC запрос выполнен",
			"method", info.FullMethod,
			"duration", duration,
		)
	}

	// 5. Возвращаем ответ клиенту
	return resp, err
}

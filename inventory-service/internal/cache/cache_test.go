package cache

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"marketplace/inventory-service/internal/model"
)

func TestUnavailableRedis(t *testing.T) {
	unavailable := errors.New("Redis unavailable")
	client := redis.NewClient(&redis.Options{
		MaxRetries: -1,
		Dialer: func(context.Context, string, string) (net.Conn, error) {
			return nil, unavailable
		},
	})
	defer client.Close()
	cache := NewItemCache(client)

	ctx := context.Background()
	_, err := cache.Get(ctx, 1)
	require.ErrorIs(t, err, unavailable)
	require.ErrorIs(t, cache.Set(ctx, &model.Item{ID: 1}), unavailable)
	require.ErrorIs(t, cache.Invalidate(ctx, 1), unavailable)
}

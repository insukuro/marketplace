package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"marketplace/inventory-service/internal/model"
)

var ErrMiss = errors.New("cache miss")

type ItemCache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewItemCache(rdb *redis.Client) *ItemCache {
	return &ItemCache{rdb: rdb, ttl: 60 * time.Second}
}

func (c *ItemCache) Get(ctx context.Context, id int64) (*model.Item, error) {
	raw, err := c.rdb.Get(ctx, fmt.Sprintf("item:%d", id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrMiss
	}
	if err != nil {
		return nil, err
	}
	var it model.Item
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil, err
	}
	return &it, nil
}

func (c *ItemCache) Set(ctx context.Context, it *model.Item) error {
	raw, _ := json.Marshal(it)
	return c.rdb.Set(ctx, fmt.Sprintf("item:%d", it.ID), raw, c.ttl).Err()
}

func (c *ItemCache) Invalidate(ctx context.Context, id int64) error {
	return c.rdb.Del(ctx, fmt.Sprintf("item:%d", id)).Err()
}

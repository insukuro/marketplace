package repo

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestDecreaseStockConcurrent(t *testing.T) {
	dsn := os.Getenv("TEST_INVENTORY_DSN")
	if dsn == "" {
		t.Skip("TEST_INVENTORY_DSN is required for PostgreSQL integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer admin.Close()
	schema := fmt.Sprintf("stock_test_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	defer func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+schema+" CASCADE")
		if err != nil {
			t.Error(err)
		}
	}()

	config, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	require.NoError(t, err)
	defer pool.Close()

	for _, migration := range []string{"002_items.up.sql", "004_processed_orders.up.sql", "005_order_event_outcome.up.sql"} {
		raw, err := os.ReadFile("../../../migrations/inventory/" + migration)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, string(raw))
		require.NoError(t, err)
	}

	r := NewItemRepo(pool)
	var itemID int64
	require.NoError(t, pool.QueryRow(ctx,
		"INSERT INTO items (name, qty, price) VALUES ('Test', 5, 1) RETURNING id",
	).Scan(&itemID))

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if err := r.DecreaseStock(ctx, 1, itemID, 1); err != nil {
				t.Errorf("duplicate delivery: %v", err)
			}
		})
	}
	wg.Wait()
	item, err := r.Get(ctx, itemID)
	require.NoError(t, err)
	require.EqualValues(t, 4, item.Qty)

	var applied atomic.Int32
	for orderID := int64(2); orderID < 12; orderID++ {
		wg.Go(func() {
			switch err := r.DecreaseStock(ctx, orderID, itemID, 1); err {
			case nil:
				applied.Add(1)
			case ErrNotEnough:
			default:
				t.Errorf("order %d: %v", orderID, err)
			}
		})
	}
	wg.Wait()
	item, err = r.Get(ctx, itemID)
	require.NoError(t, err)
	require.Zero(t, item.Qty)
	require.EqualValues(t, 4, applied.Load())

	var rejectedID int64
	require.NoError(t, pool.QueryRow(ctx,
		"SELECT order_id FROM processed_orders WHERE NOT applied LIMIT 1",
	).Scan(&rejectedID))
	_, err = pool.Exec(ctx, "UPDATE items SET qty=1 WHERE id=$1", itemID)
	require.NoError(t, err)
	require.NoError(t, r.DecreaseStock(ctx, rejectedID, itemID, 1))
	item, err = r.Get(ctx, itemID)
	require.NoError(t, err)
	require.EqualValues(t, 1, item.Qty)
}

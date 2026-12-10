package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"marketplace/inventory-service/internal/model"
)

var ErrNotFound = errors.New("not found")
var ErrNotEnough = errors.New("not enough stock")

type ItemRepo struct {
	db *pgxpool.Pool
}

func NewItemRepo(db *pgxpool.Pool) *ItemRepo { return &ItemRepo{db: db} }

func (r *ItemRepo) Get(ctx context.Context, id int64) (*model.Item, error) {
	var it model.Item
	err := r.db.QueryRow(ctx,
		`SELECT id, name, qty, price FROM items WHERE id=$1`, id,
	).Scan(&it.ID, &it.Name, &it.Qty, &it.Price)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func (r *ItemRepo) List(ctx context.Context) ([]model.Item, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, qty, price FROM items ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Item
	for rows.Next() {
		var it model.Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Qty, &it.Price); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// DecreaseStock records the event and updates stock in the same transaction.
func (r *ItemRepo) DecreaseStock(ctx context.Context, orderID, itemID int64, qty int32) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	event, err := tx.Exec(ctx,
		`INSERT INTO processed_orders (order_id) VALUES ($1) ON CONFLICT DO NOTHING`, orderID)
	if err != nil {
		return err
	}
	if event.RowsAffected() == 0 {
		return nil
	}

	update, err := tx.Exec(ctx,
		`UPDATE items SET qty = qty - $1 WHERE id=$2 AND qty >= $1`, qty, itemID)
	if err != nil {
		return err
	}
	applied := update.RowsAffected() != 0
	if !applied {
		_, err := tx.Exec(ctx, `UPDATE processed_orders SET applied=false WHERE order_id=$1`, orderID)
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if !applied {
		return ErrNotEnough
	}
	return nil
}

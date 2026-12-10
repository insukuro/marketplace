package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"marketplace/order-service/internal/model"
)

var ErrNotFound = errors.New("not found")

type OrderRepo struct {
	db *pgxpool.Pool
}

func NewOrderRepo(db *pgxpool.Pool) *OrderRepo { return &OrderRepo{db: db} }

func (r *OrderRepo) Create(ctx context.Context, o *model.Order) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO orders(user_id, item_id, qty, total, status)
         VALUES($1,$2,$3,$4,$5) RETURNING id, created_at`,
		o.UserID, o.ItemID, o.Qty, o.Total, o.Status,
	).Scan(&o.ID, &o.CreatedAt)
}

func (r *OrderRepo) Get(ctx context.Context, id int64) (*model.Order, error) {
	var o model.Order
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, item_id, qty, total, status, created_at
         FROM orders WHERE id=$1`, id,
	).Scan(&o.ID, &o.UserID, &o.ItemID, &o.Qty, &o.Total, &o.Status, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepo) List(ctx context.Context) ([]model.Order, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, item_id, qty, total, status, created_at
         FROM orders ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.ItemID, &o.Qty, &o.Total, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

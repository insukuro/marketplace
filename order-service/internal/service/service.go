package service

import (
	"context"
	"errors"
	"fmt"

	pb "marketplace/api/proto"
	kafkapkg "marketplace/order-service/internal/kafka"
	"marketplace/order-service/internal/model"
)

var ErrOutOfStock = errors.New("out of stock")

type Repo interface {
	Create(ctx context.Context, o *model.Order) error
	Get(ctx context.Context, id int64) (*model.Order, error)
	List(ctx context.Context) ([]model.Order, error)
}

type InventoryClient interface {
	CheckStock(ctx context.Context, itemID int64, qty int32) (*pb.CheckStockResponse, error)
}

type Producer interface {
	PublishOrderCreated(ctx context.Context, evt kafkapkg.OrderEvent) error
}

type OrderService struct {
	repo      Repo
	inventory InventoryClient
	producer  Producer
}

func New(repo Repo, inv InventoryClient, prod Producer) *OrderService {
	return &OrderService{repo: repo, inventory: inv, producer: prod}
}

func (s *OrderService) Create(ctx context.Context, userID, itemID int64, qty int32) (*model.Order, error) {
	stock, err := s.inventory.CheckStock(ctx, itemID, qty)
	if err != nil {
		return nil, fmt.Errorf("check stock: %w", err)
	}
	if !stock.Available {
		return nil, ErrOutOfStock
	}

	o := &model.Order{
		UserID: userID,
		ItemID: itemID,
		Qty:    qty,
		Total:  stock.Price * int64(qty),
		Status: "pending",
	}
	if err := s.repo.Create(ctx, o); err != nil {
		return nil, fmt.Errorf("repo create: %w", err)
	}

	if err := s.producer.PublishOrderCreated(ctx, kafkapkg.OrderEvent{
		OrderID: o.ID, ItemID: o.ItemID, Qty: o.Qty,
	}); err != nil {
		return nil, fmt.Errorf("publish: %w", err)
	}

	return o, nil
}

func (s *OrderService) Get(ctx context.Context, id int64) (*model.Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *OrderService) List(ctx context.Context) ([]model.Order, error) {
	return s.repo.List(ctx)
}

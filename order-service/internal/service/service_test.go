package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	pb "marketplace/api/proto"
	kafkapkg "marketplace/order-service/internal/kafka"
	"marketplace/order-service/internal/model"
)

type mockRepo struct {
	created *model.Order
	err     error
}

func (m *mockRepo) Create(ctx context.Context, o *model.Order) error {
	m.created = o
	o.ID = 42
	return m.err
}
func (m *mockRepo) Get(ctx context.Context, id int64) (*model.Order, error) { return nil, nil }
func (m *mockRepo) List(ctx context.Context) ([]model.Order, error)         { return nil, nil }

type mockInv struct {
	resp *pb.CheckStockResponse
	err  error
}

func (m *mockInv) CheckStock(ctx context.Context, id int64, qty int32) (*pb.CheckStockResponse, error) {
	return m.resp, m.err
}

type mockProd struct {
	published bool
	err       error
}

func (m *mockProd) PublishOrderCreated(ctx context.Context, evt kafkapkg.OrderEvent) error {
	m.published = true
	return m.err
}

func TestCreate_OK(t *testing.T) {
	r := &mockRepo{}
	inv := &mockInv{resp: &pb.CheckStockResponse{Available: true, Price: 100}}
	p := &mockProd{}
	s := New(r, inv, p)

	o, err := s.Create(context.Background(), 1, 10, 3)
	require.NoError(t, err)
	require.Equal(t, int64(42), o.ID)
	require.Equal(t, int64(300), o.Total)
	require.True(t, p.published)
}

func TestCreate_OutOfStock(t *testing.T) {
	s := New(&mockRepo{}, &mockInv{resp: &pb.CheckStockResponse{Available: false}}, &mockProd{})
	_, err := s.Create(context.Background(), 1, 10, 3)
	require.ErrorIs(t, err, ErrOutOfStock)
}

func TestCreate_InvErr(t *testing.T) {
	s := New(&mockRepo{}, &mockInv{err: errors.New("grpc")}, &mockProd{})
	_, err := s.Create(context.Background(), 1, 10, 3)
	require.Error(t, err)
}

func TestCreate_RepoErr(t *testing.T) {
	r := &mockRepo{err: errors.New("db")}
	inv := &mockInv{resp: &pb.CheckStockResponse{Available: true, Price: 100}}
	s := New(r, inv, &mockProd{})
	_, err := s.Create(context.Background(), 1, 10, 3)
	require.Error(t, err)
}

func TestCreate_PublishErr(t *testing.T) {
	r := &mockRepo{}
	inv := &mockInv{resp: &pb.CheckStockResponse{Available: true, Price: 100}}
	p := &mockProd{err: errors.New("kafka")}
	s := New(r, inv, p)
	_, err := s.Create(context.Background(), 1, 10, 3)
	require.Error(t, err)
}

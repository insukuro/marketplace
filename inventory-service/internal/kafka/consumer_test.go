package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type mockRepo struct {
	err    error
	lastID int64
	lastQt int32
}

func (m *mockRepo) DecreaseStock(ctx context.Context, orderID, itemID int64, qty int32) error {
	m.lastID, m.lastQt = itemID, qty
	return m.err
}

func TestHandle_OK(t *testing.T) {
	m := &mockRepo{}
	c := &Consumer{repo: m}
	body, _ := json.Marshal(OrderEvent{OrderID: 1, ItemID: 10, Qty: 2})
	require.NoError(t, c.handle(context.Background(), body))
	require.Equal(t, int64(10), m.lastID)
	require.Equal(t, int32(2), m.lastQt)
}

func TestHandle_BadJSON(t *testing.T) {
	c := &Consumer{repo: &mockRepo{}}
	err := c.handle(context.Background(), []byte("nope"))
	require.ErrorIs(t, err, ErrBadMessage)
}

func TestHandle_RepoErr(t *testing.T) {
	m := &mockRepo{err: errors.New("boom")}
	c := &Consumer{repo: m}
	body, _ := json.Marshal(OrderEvent{OrderID: 1, ItemID: 10, Qty: 2})
	require.Error(t, c.handle(context.Background(), body))
}

func TestHandle_InvalidEvent(t *testing.T) {
	for _, body := range []string{
		`{}`,
		`{"order_id":1,"item_id":1,"qty":-1}`,
		`{"order_id":1,"item_id":0,"qty":1}`,
	} {
		c := &Consumer{}
		require.ErrorIs(t, c.handle(context.Background(), []byte(body)), ErrBadMessage)
	}
}

package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"marketplace/inventory-service/internal/repo"
	"time"

	"github.com/segmentio/kafka-go"
)

type OrderEvent struct {
	OrderID int64 `json:"order_id"`
	ItemID  int64 `json:"item_id"`
	Qty     int32 `json:"qty"`
}

var ErrBadMessage = errors.New("bad message")

type StockRepo interface {
	DecreaseStock(ctx context.Context, orderID, itemID int64, qty int32) error
}

type Consumer struct {
	r    *kafka.Reader
	repo StockRepo
	log  *slog.Logger
}

func NewConsumer(brokers []string, topic, groupID string, repo StockRepo) *Consumer {
	return &Consumer{
		r: kafka.NewReader(kafka.ReaderConfig{
			Brokers:               brokers,
			Topic:                 topic,
			GroupID:               groupID,
			WatchPartitionChanges: true,
			MinBytes:              1,
			MaxBytes:              10e6,
		}),
		repo: repo,
		log:  slog.Default(),
	}
}

// handle — тестируемая единица, без Kafka.
func (c *Consumer) handle(ctx context.Context, value []byte) error {
	var evt OrderEvent
	if err := json.Unmarshal(value, &evt); err != nil || evt.OrderID <= 0 || evt.ItemID <= 0 || evt.Qty <= 0 {
		return ErrBadMessage
	}
	return c.repo.DecreaseStock(ctx, evt.OrderID, evt.ItemID, evt.Qty)
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, io.EOF) {
				return nil
			}
			c.log.Error("fetch failed", "err", err)
			if !waitRetry(ctx) {
				return nil
			}
			continue
		}

		for {
			msgCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := c.handle(msgCtx, msg.Value)
			cancel()
			if err == nil || errors.Is(err, ErrBadMessage) || errors.Is(err, repo.ErrNotEnough) {
				if err != nil {
					c.log.Warn("event rejected", "offset", msg.Offset, "err", err)
				}
				break
			}
			c.log.Error("handle failed", "err", err)
			if !waitRetry(ctx) {
				return nil
			}
		}

		for {
			if err := c.r.CommitMessages(ctx, msg); err == nil {
				break
			} else {
				c.log.Error("commit failed", "err", err)
			}
			if !waitRetry(ctx) {
				return nil
			}
		}
	}
}

func waitRetry(ctx context.Context) bool {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (c *Consumer) Close() error { return c.r.Close() }

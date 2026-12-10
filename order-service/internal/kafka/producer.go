package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

type OrderEvent struct {
	OrderID int64 `json:"order_id"`
	ItemID  int64 `json:"item_id"`
	Qty     int32 `json:"qty"`
}

type Producer interface {
	PublishOrderCreated(ctx context.Context, evt OrderEvent) error
	Close() error
}

type producer struct {
	w *kafka.Writer
}

func NewProducer(brokers []string, topic string) Producer {
	return &producer{
		w: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  topic,
			Balancer:               &kafka.Hash{},
			RequiredAcks:           kafka.RequireAll,
			Async:                  false,
			BatchTimeout:           10 * time.Millisecond,
			AllowAutoTopicCreation: true,
		},
	}
}

func (p *producer) PublishOrderCreated(ctx context.Context, evt OrderEvent) error {
	body, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	return p.w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(fmt.Sprintf("%d", evt.OrderID)),
		Value: body,
	})
}

func (p *producer) Close() error { return p.w.Close() }

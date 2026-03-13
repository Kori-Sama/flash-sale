package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	TopicSeckillOrderRequested = "seckill.order.requested"
	TopicOrderCreated          = "order.created"
	TopicPaymentSucceeded      = "payment.succeeded"
	TopicPaymentFailed         = "payment.failed"
	TopicPaymentExpired        = "payment.expired"
	TopicStockReleased         = "stock.released"
)

type SeckillOrderRequested struct {
	AttemptID      string `json:"attempt_id"`
	UserID         string `json:"user_id"`
	ProductID      string `json:"product_id"`
	SeckillItemID  string `json:"seckill_item_id"`
	AmountCents    int64  `json:"amount_cents"`
	RequestedAtUTC string `json:"requested_at_utc"`
}

type OrderCreated struct {
	OrderID       string `json:"order_id"`
	AttemptID     string `json:"attempt_id"`
	UserID        string `json:"user_id"`
	SeckillItemID string `json:"seckill_item_id"`
	ProductID     string `json:"product_id"`
	AmountCents   int64  `json:"amount_cents"`
	CreatedAtUTC  string `json:"created_at_utc"`
}

type PaymentResult struct {
	PaymentID     string `json:"payment_id"`
	OrderID       string `json:"order_id"`
	UserID        string `json:"user_id"`
	AttemptID     string `json:"attempt_id"`
	SeckillItemID string `json:"seckill_item_id"`
	ProductID     string `json:"product_id"`
	ResultAtUTC   string `json:"result_at_utc"`
}

type StockReleased struct {
	AttemptID     string `json:"attempt_id"`
	UserID        string `json:"user_id"`
	SeckillItemID string `json:"seckill_item_id"`
	ReleasedAtUTC string `json:"released_at_utc"`
}

func NewWriter(brokers []string, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}
}

func NewReader(brokers []string, topic, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID,
		MinBytes:    1,
		MaxBytes:    10e6,
		StartOffset: kafka.LastOffset,
	})
}

func PublishJSON(ctx context.Context, writer *kafka.Writer, key string, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: body,
		Time:  time.Now().UTC(),
	})
}

func DecodeMessage[T any](msg kafka.Message, out *T) error {
	return json.Unmarshal(msg.Value, out)
}

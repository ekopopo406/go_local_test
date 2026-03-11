package kafkawares

import (
	"context"
	"encoding/json"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	client *kgo.Client
}

func NewProducer(client *kgo.Client) *Producer {
	return &Producer{client: client}
}

func (p *Producer) Publish(ctx context.Context, topic string, key []byte, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}

	record := &kgo.Record{
		Topic: topic,
		Key:   key,
		Value: b,
	}

	// 异步发，带回调（推荐 web 场景，别阻塞 handler）
	p.client.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			log.Printf("produce fail topic=%s key=%s err=%v", topic, string(key), err)
			// 可以在这里埋 metric / alert
		}
	})

	return nil
}

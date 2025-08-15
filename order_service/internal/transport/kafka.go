package transport

import (
	"context"
	"fmt"
	"testask/pkg/logger"

	"github.com/segmentio/kafka-go"
)

const (
	LeaderNotAvailable = "fetching message: [5] Leader Not Available: the cluster is in the middle of a leadership election and there is currently no leader for this partition and hence it is unavailable for writes" // cause kafka.LeaderNotAvailable doesnt catch this error
)

type Broker struct {
	r   *kafka.Reader
	ctx context.Context
	srv ServiceInterface
}

type KafkaConfig struct {
	KafkaHost    string `env:"KAFKA_HOST"`
	KafkaPort    string `env:"KAFKA_PORT"`
	KafkaTopic   string `env:"KAFKA_TOPIC"`
	KafkaGroupId string `env:"KAFKA_GROUP_ID"`
}

func (b *Broker) Read() {
	lg := logger.LoggerFromCtx(b.ctx).Lg
	for {
		m, err := b.r.ReadMessage(context.Background())
		if err != nil {
			lg.Error(err.Error())
			if err.Error() != LeaderNotAvailable {
				break
			} else {
				continue
			}
		}
		err = b.srv.CreateOrder(m.Value)
		if err != nil && err.Error() != "invalid json" {
			lg.Error(err.Error())
		} else {
			lg.Info("message processed")
			if err := b.r.CommitMessages(context.Background(), m); err != nil {
				lg.Error(err.Error())
			}
		}
	}
	if err := b.r.Close(); err != nil {
		lg.Error(err.Error())
	} else {
		lg.Info("broker consumer closed")
	}
}

func (b *Broker) Stop() {
	lg := logger.LoggerFromCtx(b.ctx).Lg
	if err := b.r.Close(); err != nil {
		lg.Error(err.Error())
	} else {
		lg.Info("broker consumer closed")
	}
}

func NewBroker(cfg *ServerConfig, ctx context.Context, srv ServiceInterface) *Broker {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{fmt.Sprintf("%s:%s", cfg.KafkaHost, cfg.KafkaPort)},
		Topic:          cfg.KafkaTopic,
		MaxBytes:       10e6,
		GroupID:        cfg.KafkaGroupId,
		CommitInterval: 0,
	})
	return &Broker{reader, ctx, srv}
}

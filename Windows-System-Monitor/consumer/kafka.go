package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"windows-system-monitor/common"

	"github.com/IBM/sarama"
)

func NewKafkaConsumer(
	brokers []string,
	groupID string,
) (sarama.ConsumerGroup, error) {
	config := sarama.NewConfig()

	config.Version = sarama.V4_1_0_0
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRange()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumer, err := sarama.NewConsumerGroup(
		brokers,
		groupID,
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к Kafka: %w", err)
	}

	return consumer, nil
}

type MetricsHandler struct {
	OnMetrics func(common.SystemMetrics)
}

func (h *MetricsHandler) Setup(
	session sarama.ConsumerGroupSession,
) error {
	return nil
}

func (h *MetricsHandler) Cleanup(
	session sarama.ConsumerGroupSession,
) error {
	return nil
}

func (h *MetricsHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for {
		select {
		case message, ok := <-claim.Messages():
			if !ok {
				return nil
			}

			var metrics common.SystemMetrics

			if err := json.Unmarshal(message.Value, &metrics); err != nil {
				log.Printf("Ошибка декодирования JSON: %v", err)
				session.MarkMessage(message, "")
				continue
			}

			if h.OnMetrics != nil {
				h.OnMetrics(metrics)
			}

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}

func StartConsuming(
	ctx context.Context,
	consumer sarama.ConsumerGroup,
	topic string,
	onMetrics func(common.SystemMetrics),
) error {
	handler := &MetricsHandler{
		OnMetrics: onMetrics,
	}

	for {
		if ctx.Err() != nil {
			return nil
		}

		err := consumer.Consume(ctx, []string{topic}, handler)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return fmt.Errorf("ошибка чтения Kafka: %w", err)
		}
	}
}

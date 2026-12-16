package main

import (
	"encoding/json"
	"fmt"

	"windows-system-monitor/common"

	"github.com/IBM/sarama"
)

// NewKafkaProducer создаёт подключение к Kafka.
func NewKafkaProducer(broker string) (sarama.SyncProducer, error) {
	config := sarama.NewConfig()

	// Подтверждение успешной отправки сообщения.
	config.Producer.Return.Successes = true

	// Количество повторных попыток при ошибке.
	config.Producer.Retry.Max = 5

	producer, err := sarama.NewSyncProducer(
		[]string{broker},
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к Kafka: %w", err)
	}

	return producer, nil
}

// SendMetrics отправляет системные метрики в Kafka.
func SendMetrics(
	producer sarama.SyncProducer,
	topic string,
	metrics common.SystemMetrics,
) error {
	data, err := json.Marshal(metrics)
	if err != nil {
		return fmt.Errorf("ошибка сериализации метрик: %w", err)
	}

	message := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(data),
	}

	partition, offset, err := producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf("ошибка отправки сообщения в Kafka: %w", err)
	}

	fmt.Printf(
		"Метрики отправлены в Kafka: topic=%s partition=%d offset=%d\n",
		topic,
		partition,
		offset,
	)

	return nil
}

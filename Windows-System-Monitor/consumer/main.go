package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func main() {
	broker := getEnv("KAFKA_BROKER", "localhost:9092")
	topic := getEnv("KAFKA_TOPIC", "system-metrics")
	groupID := getEnv("KAFKA_GROUP_ID", "windows-system-monitor")

	log.Println("Запуск Windows System Monitor...")
	log.Printf("Kafka: %s", broker)
	log.Printf("Topic: %s", topic)

	consumer, err := NewKafkaConsumer(
		[]string{broker},
		groupID,
	)
	if err != nil {
		log.Fatalf("Ошибка подключения к Kafka: %v", err)
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	dashboard := NewDashboard()

	consumerDone := make(chan error, 1)
	consumerFinished := make(chan struct{})

	go func() {
		defer close(consumerFinished)

		consumerDone <- StartConsuming(
			ctx,
			consumer,
			topic,
			dashboard.Update,
		)
	}()

	go func() {
		select {
		case <-ctx.Done():
			dashboard.App().Stop()
		case <-consumerFinished:
			dashboard.App().Stop()
		}
	}()

	err = dashboard.App().Run()

	cancel()

	consumerErr := <-consumerDone

	if closeErr := consumer.Close(); closeErr != nil {
		log.Printf("Ошибка закрытия Consumer: %v", closeErr)
	}

	if err != nil {
		log.Printf("Ошибка интерфейса: %v", err)
	}

	if consumerErr != nil {
		log.Printf("Ошибка Consumer: %v", consumerErr)
	}

	log.Println("Windows System Monitor остановлен.")
}

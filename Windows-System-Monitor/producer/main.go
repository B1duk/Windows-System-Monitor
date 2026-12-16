package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"windows-system-monitor/common"
)

const (
	defaultKafkaBroker   = "localhost:9092"
	defaultKafkaTopic    = "system-metrics"
	defaultMetricsPeriod = 1 * time.Second
)

// getMetricsInterval получает интервал сбора метрик из переменной окружения.
func getMetricsInterval() time.Duration {
	value := os.Getenv("METRICS_INTERVAL")

	if value == "" {
		return defaultMetricsPeriod
	}

	interval, err := time.ParseDuration(value)
	if err != nil || interval <= 0 {
		log.Printf(
			"Некорректный METRICS_INTERVAL=%q. Используем 5 секунд.",
			value,
		)
		return defaultMetricsPeriod
	}

	return interval
}

// CollectAllMetrics собирает все доступные системные показатели.
func CollectAllMetrics() (common.SystemMetrics, error) {
	hostname, system, err := CollectSystemInfo()
	if err != nil {
		return common.SystemMetrics{}, err
	}

	cpuInfo, err := CollectCPUInfo()
	if err != nil {
		return common.SystemMetrics{}, err
	}

	memoryInfo, err := CollectMemoryInfo()
	if err != nil {
		return common.SystemMetrics{}, err
	}

	disks, err := CollectDiskInfo()
	if err != nil {
		return common.SystemMetrics{}, err
	}

	networks := CollectNetworkInfo()

	processes, err := CollectProcessInfo()
	if err != nil {
		return common.SystemMetrics{}, err
	}

	var battery *common.BatteryInfo

	if runtime.GOOS == "windows" {
		battery, err = CollectBatteryInfo()
		if err != nil {
			log.Printf("Предупреждение: аккумулятор недоступен: %v", err)
		}
	}

	return common.SystemMetrics{
		Timestamp: time.Now(),
		Hostname:  hostname,
		System:    system,
		CPU:       cpuInfo,
		Memory:    memoryInfo,
		Disks:     disks,
		Networks:  networks,
		Processes: processes,
		Battery:   battery,
	}, nil
}

func main() {
	log.Println("Windows System Monitor")
	log.Println("======================")

	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = defaultKafkaBroker
	}

	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = defaultKafkaTopic
	}

	interval := getMetricsInterval()

	log.Printf("Kafka: %s", broker)
	log.Printf("Топик: %s", topic)
	log.Printf("Интервал сбора: %s", interval)

	// Ожидаем Ctrl+C или сигнал завершения.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Подключаемся к Kafka.
	producer, err := NewKafkaProducer(broker)
	if err != nil {
		log.Fatalf("Ошибка подключения к Kafka: %v", err)
	}

	defer func() {
		log.Println("Закрываем подключение к Kafka...")
		if err := producer.Close(); err != nil {
			log.Printf("Ошибка закрытия Kafka Producer: %v", err)
		}
	}()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Мониторинг запущен. Для остановки нажмите Ctrl+C.")

	var messageNumber uint64

	for {
		if ctx.Err() != nil {
			break
		}

		// Собираем показатели компьютера.
		metrics, err := CollectAllMetrics()
		if err != nil {
			log.Printf("Ошибка сбора метрик: %v", err)
		} else {
			// Отправляем показатели в Kafka.
			err = SendMetrics(producer, topic, metrics)
			if err != nil {
				log.Printf("Ошибка отправки метрик: %v", err)
			} else {
				messageNumber++
				log.Printf("Успешно отправлено сообщений: %d", messageNumber)
			}
		}

		// Ждём следующего интервала или команды остановки.
		select {
		case <-ctx.Done():
			log.Println("Получена команда остановки.")
			return
		case <-ticker.C:
		}
	}

	log.Println("Мониторинг остановлен.")
}

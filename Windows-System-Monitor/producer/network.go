package main

import (
	"log"

	"windows-system-monitor/common"

	"github.com/shirou/gopsutil/v4/net"
)

// CollectNetworkInfo собирает статистику всех сетевых интерфейсов Windows.
func CollectNetworkInfo() []common.NetworkInfo {
	counters, err := net.IOCounters(true)
	if err != nil {
		log.Printf("Ошибка получения сетевой статистики: %v", err)
		return []common.NetworkInfo{}
	}

	result := make([]common.NetworkInfo, 0, len(counters))

	for _, counter := range counters {
		result = append(result, common.NetworkInfo{
			Name:        counter.Name,
			BytesSent:   counter.BytesSent,
			BytesRecv:   counter.BytesRecv,
			PacketsSent: counter.PacketsSent,
			PacketsRecv: counter.PacketsRecv,
		})
	}

	return result
}

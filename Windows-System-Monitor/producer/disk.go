package main

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/disk"

	"windows-system-monitor/common"
)

// CollectDiskInfo собирает информацию обо всех доступных дисках.
func CollectDiskInfo() ([]common.DiskInfo, error) {
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список дисков: %w", err)
	}

	var disks []common.DiskInfo

	for _, partition := range partitions {
		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			// Пропускаем диски, к которым нет доступа.
			continue
		}

		disks = append(disks, common.DiskInfo{
			Device:      partition.Device,
			Mountpoint:  partition.Mountpoint,
			Filesystem:  partition.Fstype,
			Total:       usage.Total,
			Used:        usage.Used,
			Free:        usage.Free,
			UsedPercent: usage.UsedPercent,
		})
	}

	return disks, nil
}

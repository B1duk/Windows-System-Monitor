package main

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"

	"windows-system-monitor/common"
)

// CollectMemoryInfo собирает информацию об оперативной памяти.
func CollectMemoryInfo() (common.MemoryInfo, error) {
	info, err := mem.VirtualMemory()
	if err != nil {
		return common.MemoryInfo{}, fmt.Errorf(
			"не удалось получить информацию об оперативной памяти: %w",
			err,
		)
	}

	return common.MemoryInfo{
		Total:       info.Total,
		Used:        info.Used,
		Free:        info.Free,
		UsedPercent: info.UsedPercent,
	}, nil
}

package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"

	"windows-system-monitor/common"
)

// CollectCPUInfo собирает информацию о процессоре.
func CollectCPUInfo() (common.CPUInfo, error) {
	// Получаем общую загрузку CPU.
	usage, err := cpu.Percent(time.Second, false)
	if err != nil {
		return common.CPUInfo{}, fmt.Errorf("не удалось получить загрузку CPU: %w", err)
	}

	// Получаем информацию о физических ядрах и потоках.
	counts, err := cpu.Counts(false)
	if err != nil {
		return common.CPUInfo{}, fmt.Errorf("не удалось получить количество ядер: %w", err)
	}

	logical, err := cpu.Counts(true)
	if err != nil {
		return common.CPUInfo{}, fmt.Errorf("не удалось получить количество потоков: %w", err)
	}

	// Получаем модель и частоту процессора.
	info, err := cpu.Info()
	if err != nil {
		return common.CPUInfo{}, fmt.Errorf("не удалось получить информацию о CPU: %w", err)
	}

	var model string
	var frequency float64

	if len(info) > 0 {
		model = info[0].ModelName
		frequency = info[0].Mhz
	}

	var usagePercent float64
	if len(usage) > 0 {
		usagePercent = usage[0]
	}

	return common.CPUInfo{
		UsagePercent: usagePercent,
		Cores:        counts,
		Threads:      logical,
		Model:        model,
		FrequencyMHz: frequency,
	}, nil
}

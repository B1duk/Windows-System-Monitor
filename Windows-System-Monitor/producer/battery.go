//go:build windows

package main

import (
	"fmt"

	"github.com/yusufpapurcu/wmi"

	"windows-system-monitor/common"
)

// BatteryWMI описывает данные аккумулятора из Windows WMI.
type BatteryWMI struct {
	EstimatedChargeRemaining uint16
	BatteryStatus            uint16
}

// CollectBatteryInfo получает информацию об аккумуляторе.
func CollectBatteryInfo() (*common.BatteryInfo, error) {
	var batteries []BatteryWMI

	err := wmi.Query(
		"SELECT EstimatedChargeRemaining, BatteryStatus FROM Win32_Battery",
		&batteries,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить информацию об аккумуляторе: %w", err)
	}

	// Если аккумулятора нет, возвращаем nil без ошибки.
	if len(batteries) == 0 {
		return nil, nil
	}

	var totalPercent float64
	var pluggedIn bool

	for _, battery := range batteries {
		totalPercent += float64(battery.EstimatedChargeRemaining)

		// Статусы 2 и 6–11 указывают на питание от сети
		// или процесс зарядки.
		status := battery.BatteryStatus
		if status == 2 || (status >= 6 && status <= 11) {
			pluggedIn = true
		}
	}

	averagePercent := totalPercent / float64(len(batteries))

	return &common.BatteryInfo{
		Percent:   averagePercent,
		PluggedIn: pluggedIn,
	}, nil
}

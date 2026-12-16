package main

import (
	"fmt"
	"runtime"

	"github.com/shirou/gopsutil/v4/host"

	"windows-system-monitor/common"
)

// CollectSystemInfo собирает информацию об операционной системе и компьютере.
func CollectSystemInfo() (string, common.SystemInfo, error) {
	info, err := host.Info()
	if err != nil {
		return "", common.SystemInfo{}, fmt.Errorf("не удалось получить информацию о системе: %w", err)
	}

	system := common.SystemInfo{
		OS:              info.OS,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		Architecture:    runtime.GOARCH,
		Uptime:          info.Uptime,
	}

	return info.Hostname, system, nil
}

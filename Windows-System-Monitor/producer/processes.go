package main

import (
	"fmt"
	"strings"

	"github.com/shirou/gopsutil/v4/process"

	"windows-system-monitor/common"
)

// CollectProcessInfo собирает информацию о запущенных процессах.
func CollectProcessInfo() ([]common.ProcessInfo, error) {
	processes, err := process.Processes()
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список процессов: %w", err)
	}

	result := make([]common.ProcessInfo, 0, len(processes))

	for _, proc := range processes {
		name, err := proc.Name()
		if err != nil {
			continue
		}

		cpuPercent, err := proc.CPUPercent()
		if err != nil {
			cpuPercent = 0
		}

		memory, err := proc.MemoryInfo()
		if err != nil {
			continue
		}

		result = append(result, common.ProcessInfo{
			PID:         proc.Pid,
			Name:        strings.TrimSpace(name),
			CPUPercent:  cpuPercent,
			MemoryBytes: memory.RSS,
		})
	}

	return result, nil
}

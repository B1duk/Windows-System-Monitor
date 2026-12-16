package common

import "time"

// Основная структура системных метрик
type SystemMetrics struct {
	Timestamp time.Time `json:"timestamp"`
	Hostname  string    `json:"hostname"`

	System    SystemInfo    `json:"system"`
	CPU       CPUInfo       `json:"cpu"`
	Memory    MemoryInfo    `json:"memory"`
	Disks     []DiskInfo    `json:"disks"`
	Networks  []NetworkInfo `json:"networks"`
	Processes []ProcessInfo `json:"processes"`
	Battery   *BatteryInfo  `json:"battery,omitempty"`
}

// Информация об операционной системе
type SystemInfo struct {
	OS              string `json:"os"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	Architecture    string `json:"architecture"`
	Uptime          uint64 `json:"uptime"`
}

// Информация о процессоре
type CPUInfo struct {
	UsagePercent float64 `json:"usage_percent"`
	Cores        int     `json:"cores"`
	Threads      int     `json:"threads"`
	Model        string  `json:"model"`
	FrequencyMHz float64 `json:"frequency_mhz"`
}

// Информация об оперативной памяти
type MemoryInfo struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

// Информация о дисках
type DiskInfo struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Filesystem  string  `json:"filesystem"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

// Информация о сетевых интерфейсах
type NetworkInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	LinkSpeed   string `json:"link_speed"`

	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
}

// Информация о запущенном процессе
type ProcessInfo struct {
	PID         int32   `json:"pid"`
	Name        string  `json:"name"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryBytes uint64  `json:"memory_bytes"`
}

// Информация о батарее
type BatteryInfo struct {
	Percent   float64 `json:"percent"`
	PluggedIn bool    `json:"plugged_in"`
}

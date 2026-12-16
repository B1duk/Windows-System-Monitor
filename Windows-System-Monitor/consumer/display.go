package main

import (
	"fmt"
	"strings"
)

func formatBytes(bytes uint64) string {
	const unit = 1024

	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	value := float64(bytes)
	units := []string{"KB", "MB", "GB", "TB"}

	for _, name := range units {
		value /= unit
		if value < unit || name == "TB" {
			return fmt.Sprintf("%.2f %s", value, name)
		}
	}

	return fmt.Sprintf("%.2f TB", value)
}

func formatGB(bytes uint64) string {
	return fmt.Sprintf("%.2f GB", float64(bytes)/1024/1024/1024)
}

func sparkline(values []float64, width int) string {
	if width <= 0 {
		return ""
	}

	if len(values) == 0 {
		return strings.Repeat(" ", width)
	}

	const levels = "▁▂▃▄▅▆▇█"
	chars := []rune(levels)

	if len(values) > width {
		values = values[len(values)-width:]
	}

	var result strings.Builder

	for _, value := range values {
		if value < 0 {
			value = 0
		}
		if value > 100 {
			value = 100
		}

		index := int(value / 100 * float64(len(chars)-1))
		result.WriteRune(chars[index])
	}

	return result.String()
}

func progressBar(percent float64, width int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	filled := int(percent / 100 * float64(width))

	return "[" +
		strings.Repeat("█", filled) +
		strings.Repeat("░", width-filled) +
		"]"
}

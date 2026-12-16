package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"windows-system-monitor/common"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Dashboard struct {
	app   *tview.Application
	pages *tview.Pages

	overview  *tview.TextView
	graphs    *tview.TextView
	disks     *tview.TextView
	network   *tview.TextView
	processes *tview.Table

	mu sync.Mutex

	cpuHistory []float64
	ramHistory []float64

	previousNetwork map[string]common.NetworkInfo
	previousTime    time.Time

	networkRates map[string][2]float64

	lastUpdate time.Time

	statusViews []*tview.TextView
	kafkaOnline bool
}

func NewDashboard() *Dashboard {
	d := &Dashboard{
		app:             tview.NewApplication(),
		pages:           tview.NewPages(),
		overview:        newTextView(),
		graphs:          newTextView(),
		disks:           newTextView(),
		network:         newTextView(),
		processes:       tview.NewTable().SetBorders(true),
		previousNetwork: make(map[string]common.NetworkInfo),
		networkRates:    make(map[string][2]float64),
	}

	d.buildUI()

	return d
}

func newTextView() *tview.TextView {
	return tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(false).
		SetWordWrap(false)
}

func (d *Dashboard) App() *tview.Application {
	return d.app
}

func (d *Dashboard) buildUI() {
	d.pages.AddPage(
		"overview",
		d.makePage("ОБЩИЙ ОБЗОР", d.overview),
		true,
		true,
	)

	d.pages.AddPage(
		"graphs",
		d.makePage("ГРАФИКИ", d.graphs),
		true,
		false,
	)

	d.pages.AddPage(
		"disks",
		d.makePage("ДИСКИ", d.disks),
		true,
		false,
	)

	d.pages.AddPage(
		"network",
		d.makePage("СЕТЬ", d.network),
		true,
		false,
	)

	d.pages.AddPage(
		"processes",
		d.makePage("ПРОЦЕССЫ", d.processes),
		true,
		false,
	)

	d.app.SetRoot(d.pages, true)

	d.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlC:
			d.app.Stop()
			return nil

		case tcell.KeyEscape:
			d.showPage("overview")
			return nil
		}

		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case '1':
				d.showPage("overview")
			case '2':
				d.showPage("graphs")
			case '3':
				d.showPage("disks")
			case '4':
				d.showPage("network")
			case '5':
				d.showPage("processes")
			case 'q', 'Q':
				d.app.Stop()
				return nil
			}
		}

		return event
	})
}

func (d *Dashboard) makePage(title string, content tview.Primitive) tview.Primitive {
	header := newTextView()
	header.SetText(
		"[yellow::b]WINDOWS SYSTEM MONITOR[-::-]  [gray] " + title + "[-]\n" +
			"[gray]1 Обзор  |  2 Графики  |  3 Диски  |  4 Сеть  |  5 Процессы  |  Q Выход[-]",
	)

	footer := newTextView()
	footer.SetText("[gray]Данные поступают из Kafka. Обновление в реальном времени.[-]")

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.AddItem(header, 2, 0, false)
	flex.AddItem(content, 0, 1, true)
	flex.AddItem(footer, 1, 0, false)

	return flex
}

func (d *Dashboard) showPage(name string) {
	d.pages.SwitchToPage(name)
}

func (d *Dashboard) Update(metrics common.SystemMetrics) {
	d.app.QueueUpdateDraw(func() {
		d.mu.Lock()
		defer d.mu.Unlock()

		d.updateHistory(metrics)
		d.updateNetworkRates(metrics)

		d.lastUpdate = time.Now()

		d.renderOverview(metrics)
		d.renderGraphs(metrics)
		d.renderDisks(metrics)
		d.renderNetwork(metrics)
		d.renderProcesses(metrics)
	})
}

func (d *Dashboard) updateHistory(metrics common.SystemMetrics) {
	d.cpuHistory = append(d.cpuHistory, metrics.CPU.UsagePercent)
	d.ramHistory = append(d.ramHistory, metrics.Memory.UsedPercent)

	if len(d.cpuHistory) > 60 {
		d.cpuHistory = d.cpuHistory[len(d.cpuHistory)-60:]
	}

	if len(d.ramHistory) > 60 {
		d.ramHistory = d.ramHistory[len(d.ramHistory)-60:]
	}
}

func (d *Dashboard) updateNetworkRates(metrics common.SystemMetrics) {
	now := time.Now()
	elapsed := now.Sub(d.previousTime).Seconds()

	if elapsed > 0 && len(d.previousNetwork) > 0 {
		for _, current := range metrics.Networks {
			previous, exists := d.previousNetwork[current.Name]
			if !exists {
				continue
			}

			var sent, received float64

			if current.BytesSent >= previous.BytesSent {
				sent = float64(current.BytesSent-previous.BytesSent) / elapsed
			}

			if current.BytesRecv >= previous.BytesRecv {
				received = float64(current.BytesRecv-previous.BytesRecv) / elapsed
			}

			d.networkRates[current.Name] = [2]float64{sent, received}
		}
	}

	d.previousNetwork = make(map[string]common.NetworkInfo)
	for _, network := range metrics.Networks {
		d.previousNetwork[network.Name] = network
	}

	d.previousTime = now
}

func colorForPercent(value float64) string {
	switch {
	case value >= 90:
		return "red"
	case value >= 70:
		return "yellow"
	default:
		return "green"
	}
}

func (d *Dashboard) renderOverview(m common.SystemMetrics) {
	var b strings.Builder

	fmt.Fprintf(&b, "[yellow::b]КОМПЬЮТЕР[-]\n")
	fmt.Fprintf(&b, "Имя: [white]%s[-]\n", m.Hostname)
	fmt.Fprintf(&b, "ОС: [white]%s %s[-]\n", m.System.Platform, m.System.PlatformVersion)
	fmt.Fprintf(&b, "Архитектура: [white]%s[-]\n", m.System.Architecture)
	fmt.Fprintf(&b, "Время работы: [white]%s[-]\n\n", (time.Duration(m.System.Uptime) * time.Second).Round(time.Second))

	cpuColor := colorForPercent(m.CPU.UsagePercent)
	ramColor := colorForPercent(m.Memory.UsedPercent)

	fmt.Fprintf(&b, "[yellow::b]ПРОЦЕССОР[-]\n")
	fmt.Fprintf(&b, "Модель: %s\n", m.CPU.Model)
	fmt.Fprintf(&b, "Загрузка: [%s]%.1f%%[-] %s\n",
		cpuColor, m.CPU.UsagePercent,
		progressBar(m.CPU.UsagePercent, 30))
	fmt.Fprintf(&b, "Ядра: %d | Потоки: %d | Частота: %.0f MHz\n\n",
		m.CPU.Cores, m.CPU.Threads, m.CPU.FrequencyMHz)

	fmt.Fprintf(&b, "[yellow::b]ОПЕРАТИВНАЯ ПАМЯТЬ[-]\n")
	fmt.Fprintf(&b, "Используется: %s / %s\n",
		formatBytes(m.Memory.Used), formatBytes(m.Memory.Total))
	fmt.Fprintf(&b, "Свободно: %s\n", formatBytes(m.Memory.Free))
	fmt.Fprintf(&b, "Загрузка: [%s]%.1f%%[-] %s\n\n",
		ramColor, m.Memory.UsedPercent,
		progressBar(m.Memory.UsedPercent, 30))

	fmt.Fprintf(&b, "[yellow::b]ДИСКИ[-]\n")
	for _, disk := range m.Disks {
		color := colorForPercent(disk.UsedPercent)
		fmt.Fprintf(&b, "[%s]%s[-]  %.1f%%  %s / %s\n",
			color, disk.Mountpoint, disk.UsedPercent,
			formatBytes(disk.Used), formatBytes(disk.Total))
	}

	fmt.Fprintf(&b, "\n[gray]Процессов: %d | Интерфейсов сети: %d[-]\n",
		len(m.Processes), len(m.Networks))
	fmt.Fprintf(&b, "[gray]Последнее обновление: %s[-]", d.lastUpdate.Format("15:04:05"))

	d.overview.SetText(b.String())
}

func (d *Dashboard) renderGraphs(m common.SystemMetrics) {
	var b strings.Builder

	fmt.Fprintf(&b, "[yellow::b]CPU — ИСТОРИЯ ЗАГРУЗКИ[-]\n")
	fmt.Fprintf(&b, "[green]%s[-]\n", sparkline(d.cpuHistory, 60))
	fmt.Fprintf(&b, "Текущая загрузка: %.2f%%\n\n", m.CPU.UsagePercent)

	fmt.Fprintf(&b, "[yellow::b]RAM — ИСТОРИЯ ИСПОЛЬЗОВАНИЯ[-]\n")
	fmt.Fprintf(&b, "[aqua]%s[-]\n", sparkline(d.ramHistory, 60))
	fmt.Fprintf(&b, "Текущее использование: %.2f%%\n\n", m.Memory.UsedPercent)

	fmt.Fprintf(&b, "[gray]История последних %d полученных измерений.[-]\n", len(d.cpuHistory))
	fmt.Fprintf(&b, "[gray]Каждый символ соответствует одному обновлению метрик.[-]")

	d.graphs.SetText(b.String())
}

func (d *Dashboard) renderDisks(m common.SystemMetrics) {
	var b strings.Builder

	fmt.Fprintf(&b, "[yellow::b]ИНФОРМАЦИЯ О ДИСКАХ[-]\n\n")

	fmt.Fprintf(&b, "%-15s %-12s %-12s %-12s %-10s\n",
		"Точка", "Файловая", "Всего", "Свободно", "Занято")

	for _, disk := range m.Disks {
		fmt.Fprintf(&b, "%-15s %-12s %-12s %-12s ",
			disk.Mountpoint,
			disk.Filesystem,
			formatBytes(disk.Total),
			formatBytes(disk.Free))

		fmt.Fprintf(&b, "[%s]%-9.1f%%[-]\n",
			colorForPercent(disk.UsedPercent), disk.UsedPercent)

		fmt.Fprintf(&b, "  Устройство: %s | Использовано: %s\n\n",
			disk.Device, formatBytes(disk.Used))
	}

	if len(m.Disks) == 0 {
		fmt.Fprintf(&b, "[gray]Информация о дисках недоступна.[-]")
	}

	d.disks.SetText(b.String())
}

func (d *Dashboard) renderNetwork(m common.SystemMetrics) {
	var b strings.Builder

	fmt.Fprintf(&b, "[yellow::b]NETWORK MONITOR[-]\n\n")

	if len(m.Networks) == 0 {
		fmt.Fprintf(&b, "[red::b]NO NETWORK DATA[-]\n\n")
		fmt.Fprintf(&b, "Kafka message received, but networks array is empty.\n")
		d.network.SetText(b.String())
		return
	}

	var totalDownload float64
	var totalUpload float64

	for _, network := range m.Networks {
		rate := d.networkRates[network.Name]
		totalDownload += rate[1]
		totalUpload += rate[0]
	}

	fmt.Fprintf(&b, "[yellow::b]NETWORK SUMMARY[-]\n")
	fmt.Fprintf(&b, "[green]DOWNLOAD:[-] %s/s\n",
		formatBytes(uint64(totalDownload)))
	fmt.Fprintf(&b, "[green]UPLOAD:[-]   %s/s\n",
		formatBytes(uint64(totalUpload)))
	fmt.Fprintf(&b, "Interfaces detected: %d\n\n", len(m.Networks))

	fmt.Fprintf(&b, "[yellow::b]NETWORK INTERFACES[-]\n\n")

	for _, network := range m.Networks {
		rate := d.networkRates[network.Name]

		kind := network.Kind
		if kind == "" {
			switch {
			case strings.Contains(strings.ToLower(network.Name), "happ"):
				kind = "VPN"
			case strings.Contains(strings.ToLower(network.Name), "ethernet"),
				strings.Contains(strings.ToLower(network.Name), "wi-fi"),
				strings.Contains(strings.ToLower(network.Name), "беспроводная"):
				kind = "NETWORK"
			default:
				kind = "VIRTUAL / OTHER"
			}
		}

		status := network.Status
		if status == "" {
			status = "UNKNOWN"
		}

		fmt.Fprintf(&b, "[aqua::b]%s[-]\n", network.Name)
		fmt.Fprintf(&b, "[gray]Type: %s | Status: %s[-]\n", kind, status)

		if network.Description != "" {
			fmt.Fprintf(&b, "Description: %s\n", network.Description)
		}

		if network.LinkSpeed != "" {
			fmt.Fprintf(&b, "Link speed: %s\n", network.LinkSpeed)
		}

		fmt.Fprintf(&b, "[green]Download:[-] %s/s\n",
			formatBytes(uint64(rate[1])))
		fmt.Fprintf(&b, "[green]Upload:[-]   %s/s\n",
			formatBytes(uint64(rate[0])))

		fmt.Fprintf(&b, "Total received: %s\n",
			formatBytes(network.BytesRecv))
		fmt.Fprintf(&b, "Total sent:     %s\n\n",
			formatBytes(network.BytesSent))
	}

	d.network.SetText(b.String())
}

func (d *Dashboard) renderProcesses(m common.SystemMetrics) {
	processes := append([]common.ProcessInfo(nil), m.Processes...)

	sort.Slice(processes, func(i, j int) bool {
		return processes[i].CPUPercent > processes[j].CPUPercent
	})

	d.processes.Clear()
	d.processes.SetFixed(1, 0)
	d.processes.SetSelectable(true, false)

	headers := []string{"PID", "Имя процесса", "CPU %", "RAM"}
	for col, header := range headers {
		d.processes.SetCell(0, col,
			tview.NewTableCell("[yellow::b]"+header+"[-]").
				SetAlign(tview.AlignCenter).
				SetSelectable(false))
	}

	limit := len(processes)
	if limit > 100 {
		limit = 100
	}

	for i := 0; i < limit; i++ {
		p := processes[i]
		row := i + 1

		cpuColor := colorForPercent(p.CPUPercent)

		d.processes.SetCell(row, 0,
			tview.NewTableCell(fmt.Sprintf("%d", p.PID)))

		d.processes.SetCell(row, 1,
			tview.NewTableCell(p.Name))

		d.processes.SetCell(row, 2,
			tview.NewTableCell(fmt.Sprintf("[%s]%.2f%%[-]", cpuColor, p.CPUPercent)))

		d.processes.SetCell(row, 3,
			tview.NewTableCell(formatBytes(p.MemoryBytes)))
	}

	d.processes.SetTitle(fmt.Sprintf(" ПРОЦЕССЫ — %d ", len(processes))).
		SetTitleColor(tcell.ColorYellow).
		SetTitleAlign(tview.AlignLeft)
}

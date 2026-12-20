package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"sysmon/monitor"
	"unsafe"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[91m"
	colorCyan   = "\033[36m"
)

type Dashboard struct {
	PageOffset int
	ViewMode   string // "listening", "outbound", "processes", "users", "disks", or "services"
	FilterText string
	StatusMsg  string
	LastRows   int
}

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func getTermSize() (rows, cols int) {
	ws := &winsize{}
	retCode, _, _ := syscall.Syscall(
		syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(ws)),
	)
	if int(retCode) == -1 || ws.Row == 0 {
		return 24, 80
	}
	return int(ws.Row), int(ws.Col)
}

func NewDashboard() *Dashboard {
	fmt.Print("\033[?1049h\033[2J\033[H")
	return &Dashboard{
		PageOffset: 0,
		ViewMode:   "listening",
		StatusMsg:  "Monitoring active...",
		LastRows:   10,
	}
}

func colorByThreshold(text string, val, warn, crit float64) string {
	switch {
	case val >= crit:
		return colorRed + text + colorReset
	case val >= warn:
		return colorYellow + text + colorReset
	default:
		return colorGreen + text + colorReset
	}
}

func matchesFilter(query string, fields ...string) bool {
	if query == "" {
		return true
	}
	q := strings.ToLower(query)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

func (d *Dashboard) filterBadge() string {
	if d.FilterText == "" {
		return ""
	}
	return fmt.Sprintf(" | %sFILTER: '%s'%s", colorCyan, d.FilterText, colorReset)
}

func (d *Dashboard) Render(stats monitor.SystemStats) {
	termRows, _ := getTermSize()

	const fixedChromeRows = 11
	availableDataRows := termRows - fixedChromeRows
	if availableDataRows < 1 {
		availableDataRows = 1
	}
	d.LastRows = availableDataRows

	fmt.Print("\033[s\033[1;1H")

	// --- TOP HEADER WITH COLOR THRESHOLDS ---
	load1Val, _ := strconv.ParseFloat(stats.Host.Load1, 64)
	cores := float64(stats.Host.CPUCores)
	if cores < 1 {
		cores = 1
	}
	loadRaw := fmt.Sprintf("%s, %s, %s", stats.Host.Load1, stats.Host.Load5, stats.Host.Load15)
	loadColored := colorByThreshold(loadRaw, load1Val, cores*0.75, cores*1.0)

	cpuPadded := fmt.Sprintf("%-18s", fmt.Sprintf("%.2f%%", stats.CPUPercent))
	cpuColored := colorByThreshold(cpuPadded, stats.CPUPercent, 70.0, 90.0)

	tempDisplay := "N/A (VM/No Sensor)"
	if stats.Host.MaxTempC > 0 {
		rawTemp := fmt.Sprintf("%.1f°C (%s)", stats.Host.MaxTempC, stats.Host.TempSensor)
		tempDisplay = colorByThreshold(rawTemp, stats.Host.MaxTempC, 65.0, 80.0)
	}

	ramRaw := fmt.Sprintf("%d MB / %d MB (%.2f%%)", stats.UsedMB, stats.TotalMB, stats.UsedPercent)
	ramColored := colorByThreshold(ramRaw, stats.UsedPercent, 75.0, 90.0)

	fmt.Printf("=== LINUX SYSTEM MONITOR ===   |   Uptime: %s   |   Load Avg: %s (%d Cores)\033[K\n",
		stats.Host.Uptime, loadColored, stats.Host.CPUCores)
	fmt.Printf("CPU Usage : %s |   Peak Temp: %s\033[K\n", cpuColored, tempDisplay)
	fmt.Printf("RAM Usage : %s\033[K\n", ramColored)
	fmt.Printf("Net Flow  : IN %.2f KB/s  |  OUT %.2f KB/s   ||   Disk I/O : READ %.2f MB/s  |  WRITE %.2f MB/s\033[K\n",
		float64(stats.Net.RxBytesPerSec)/1024,
		float64(stats.Net.TxBytesPerSec)/1024,
		float64(stats.DiskIO.ReadBytesPerSec)/(1024*1024),
		float64(stats.DiskIO.WriteBytesPerSec)/(1024*1024))
	fmt.Printf("----------------------------------------------------------------------------------------------------\033[K\n")

	linesDrawn := 0

	// --- DYNAMIC MIDDLE TABLE ---
	switch d.ViewMode {
	case "processes":
		var filtered []monitor.ProcessInfo
		for _, p := range stats.Processes {
			if matchesFilter(d.FilterText, p.Name, strconv.Itoa(p.PID), p.State) {
				filtered = append(filtered, p)
			}
		}

		total := len(filtered)
		start, end := d.getSliceBounds(total, availableDataRows)
		fmt.Printf("RUNNING PROCESSES (Showing %d-%d of %d | Sorted by CPU/RAM)%s\033[K\n",
			start+1, end, total, d.filterBadge())
		fmt.Printf("%-8s %-28s %-8s %-12s %-12s\033[K\n", "PID", "PROCESS NAME", "STATE", "CPU %", "RAM (MB)")

		if total == 0 {
			fmt.Printf("No matching processes found.\033[K\n")
			linesDrawn = 1
		} else {
			for i := start; i < end; i++ {
				p := filtered[i]
				cpuCell := colorByThreshold(fmt.Sprintf("%-12s", fmt.Sprintf("%.2f%%", p.CPUPercent)), p.CPUPercent, 50.0, 85.0)
				ramPct := 0.0
				if stats.TotalMB > 0 {
					ramPct = (p.RAMMB / float64(stats.TotalMB)) * 100.0
				}
				ramCell := colorByThreshold(fmt.Sprintf("%.2f MB", p.RAMMB), ramPct, 25.0, 50.0)

				fmt.Printf("%-8d %-28s %-8s %s %s\033[K\n",
					p.PID, truncate(p.Name, 26), p.State, cpuCell, ramCell)
				linesDrawn++
			}
		}

	case "outbound":
		var filtered []monitor.SocketSummary
		for _, c := range stats.ActiveConns {
			if matchesFilter(d.FilterText, c.Protocol, c.Process, c.RemoteIP, strconv.FormatUint(c.RemotePort, 10)) {
				filtered = append(filtered, c)
			}
		}

		total := len(filtered)
		start, end := d.getSliceBounds(total, availableDataRows)
		fmt.Printf("ACTIVE CONNECTIONS (Showing %d-%d of %d)%s\033[K\n",
			start+1, end, total, d.filterBadge())
		fmt.Printf("%-6s %-24s %-28s %-8s %-10s\033[K\n", "PROTO", "PROCESS (PID)", "REMOTE IP", "REM PORT", "QUEUE")

		if total == 0 {
			fmt.Printf("No matching active connections found.\033[K\n")
			linesDrawn = 1
		} else {
			for i := start; i < end; i++ {
				c := filtered[i]
				fmt.Printf("%-6s %-24s %-28s %-8d %d B\033[K\n",
					c.Protocol, truncate(c.Process, 22), c.RemoteIP, c.RemotePort, c.QueueBytes)
				linesDrawn++
			}
		}

	case "users":
		var filtered []monitor.UserSession
		for _, u := range stats.Users {
			if matchesFilter(d.FilterText, u.Username, u.Terminal, u.Host, strconv.Itoa(int(u.PID))) {
				filtered = append(filtered, u)
			}
		}

		total := len(filtered)
		start, end := d.getSliceBounds(total, availableDataRows)
		fmt.Printf("LOGGED-IN USERS (Showing %d-%d of %d)%s\033[K\n",
			start+1, end, total, d.filterBadge())
		fmt.Printf("%-16s %-12s %-28s %-8s %-20s\033[K\n", "USER", "TTY", "FROM / HOST", "PID", "LOGIN TIME")

		if total == 0 {
			fmt.Printf("No matching user sessions found.\033[K\n")
			linesDrawn = 1
		} else {
			for i := start; i < end; i++ {
				u := filtered[i]
				fmt.Printf("%-16s %-12s %-28s %-8d %s\033[K\n",
					truncate(u.Username, 14),
					u.Terminal,
					truncate(u.Host, 26),
					u.PID,
					u.LoginTime.Format("2006-01-02 15:04:05"))
				linesDrawn++
			}
		}

	case "disks":
		var filtered []monitor.DiskMount
		for _, dk := range stats.Disks {
			if matchesFilter(d.FilterText, dk.Device, dk.MountPoint, dk.FSType) {
				filtered = append(filtered, dk)
			}
		}

		total := len(filtered)
		start, end := d.getSliceBounds(total, availableDataRows)
		fmt.Printf("MOUNTED FILESYSTEMS (Showing %d-%d of %d)%s\033[K\n",
			start+1, end, total, d.filterBadge())
		fmt.Printf("%-20s %-22s %-8s %-12s %-12s %-12s %-10s\033[K\n",
			"DEVICE", "MOUNT POINT", "TYPE", "TOTAL", "USED", "FREE", "USE %")

		if total == 0 {
			fmt.Printf("No matching filesystems found.\033[K\n")
			linesDrawn = 1
		} else {
			for i := start; i < end; i++ {
				dk := filtered[i]
				usePctCell := colorByThreshold(fmt.Sprintf("%.1f%%", dk.UsedPercent), dk.UsedPercent, 75.0, 90.0)
				fmt.Printf("%-20s %-22s %-8s %-11.1fG %-11.1fG %-11.1fG %s\033[K\n",
					truncate(dk.Device, 18),
					truncate(dk.MountPoint, 20),
					dk.FSType,
					dk.TotalGB,
					dk.UsedGB,
					dk.FreeGB,
					usePctCell)
				linesDrawn++
			}
		}

	case "services":
		var filtered []monitor.ServiceInfo
		for _, svc := range stats.Services {
			if matchesFilter(d.FilterText, svc.Name, svc.ActiveState, svc.SubState, svc.Description) {
				filtered = append(filtered, svc)
			}
		}

		total := len(filtered)
		start, end := d.getSliceBounds(total, availableDataRows)

		failedCount := 0
		for _, svc := range filtered {
			if svc.ActiveState == "failed" {
				failedCount++
			}
		}

		failedLabel := fmt.Sprintf("Failed: %d", failedCount)
		if failedCount > 0 {
			failedLabel = colorRed + failedLabel + colorReset
		} else {
			failedLabel = colorGreen + failedLabel + colorReset
		}

		fmt.Printf("SYSTEMD SERVICES (Showing %d-%d of %d | %s)%s\033[K\n",
			start+1, end, total, failedLabel, d.filterBadge())
		fmt.Printf("%-28s %-10s %-12s %-45s\033[K\n", "SERVICE", "ACTIVE", "SUB-STATE", "DESCRIPTION")

		if total == 0 {
			fmt.Printf("No matching systemd services found.\033[K\n")
			linesDrawn = 1
		} else {
			for i := start; i < end; i++ {
				svc := filtered[i]
				if svc.ActiveState == "failed" {
					fmt.Printf("%s%-28s %-10s %-12s %-45s%s\033[K\n",
						colorRed,
						truncate(svc.Name, 26),
						svc.ActiveState,
						svc.SubState,
						truncate(svc.Description, 43),
						colorReset)
				} else {
					activeColored := svc.ActiveState
					if svc.ActiveState == "active" {
						activeColored = colorGreen + fmt.Sprintf("%-10s", svc.ActiveState) + colorReset
					} else {
						activeColored = colorYellow + fmt.Sprintf("%-10s", svc.ActiveState) + colorReset
					}
					fmt.Printf("%-28s %s %-12s %-45s\033[K\n",
						truncate(svc.Name, 26),
						activeColored,
						svc.SubState,
						truncate(svc.Description, 43))
				}
				linesDrawn++
			}
		}
	
	case "help":
		helpLines := []string{
			"VIEW SHORTCUTS:",
			"  1                 Force an immediate refresh of all metrics and systemd services",
			"  4                 Toggle between Open Listening Sockets (TCP/UDP) and Active Outbound Connections",
			"  5                 View all Running Processes (sorted by CPU% and RAM usage)",
			"  6                 View currently Logged-In Users (TTY, remote host, session PID, login time)",
			"  7                 View Mounted Filesystems (capacity, free space, usage %)",
			"  8                 View Systemd Services (failed services highlighted at the top)",
			"",
			"NAVIGATION & FILTERING:",
			"  next  (or n)      Scroll down to the next page of results",
			"  prev  (or p)      Scroll up to the previous page of results",
			"  filter <text>     Filter the active table by name, PID, port, IP, or status (alias: f <text>)",
			"  clear             Clear the active search filter (alias: filter)",
			"  help  (or ?)      Show this help reference screen",
			"  quit              Exit the monitor and restore your terminal history",
		}

		fmt.Printf("SYSMON COMMAND & SHORTCUT REFERENCE\033[K\n")
		fmt.Printf("%-18s %s\033[K\n", "COMMAND", "DESCRIPTION")

		for i := 0; i < len(helpLines) && linesDrawn < availableDataRows; i++ {
			fmt.Printf("%s\033[K\n", helpLines[i])
			linesDrawn++
		}
	
	case "about":
		aboutLines := []string{
			"APPLICATION:",
			"  sysmon — Linux Terminal System & Network Monitor",
			"  Built with Go (Zero External Dependencies)",
			"",
			"LICENSE & COPYRIGHT:",
			"  TSmith Copyright (c) 2026",
			"  www.mrsmith.nz",
			"  Released under the MIT License (Free & Open Source Software)",
			"",
			"  Permission is hereby granted, free of charge, to any person obtaining a copy",
			"  of this software and associated documentation files, to deal in the Software",
			"  without restriction, including without limitation the rights to use, copy,",
			"  modify, merge, publish, distribute, sublicense, and/or sell copies of the",
			"  Software, subject to the standard MIT License conditions.",
			"",
			"  THE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND.",
		}

		fmt.Printf("ABOUT SYSMON\033[K\n")
		fmt.Printf("----------------------------------------------------------------------------------------------------\033[K\n")

		for i := 0; i < len(aboutLines) && linesDrawn < availableDataRows; i++ {
			fmt.Printf("%s\033[K\n", aboutLines[i])
			linesDrawn++
		}

	default: // "listening"
		var filtered []monitor.SocketSummary
		for _, s := range stats.Sockets {
			if matchesFilter(d.FilterText, s.Protocol, s.LocalIP, strconv.FormatUint(s.Port, 10), s.Process) {
				filtered = append(filtered, s)
			}
		}

		total := len(filtered)
		start, end := d.getSliceBounds(total, availableDataRows)
		fmt.Printf("OPEN LISTENING SOCKETS (Showing %d-%d of %d)%s\033[K\n",
			start+1, end, total, d.filterBadge())
		fmt.Printf("%-6s %-24s %-8s %-24s %-8s %-10s\033[K\n", "PROTO", "LOCAL IP", "PORT", "PROCESS (PID)", "CONNS", "QUEUE")

		if total == 0 {
			fmt.Printf("No matching TCP/UDP sockets found.\033[K\n")
			linesDrawn = 1
		} else {


		for i := start; i < end; i++ {
					s := filtered[i]
					connsDisplay := fmt.Sprintf("%d", s.Connections)
					if (s.Protocol == "UDP" || s.Protocol == "UDP6") && s.Connections == 0 {
					connsDisplay = "-"
					}
					fmt.Printf("%-6s %-24s %-8d %-24s %-8s %d B\033[K\n",
					s.Protocol, s.LocalIP, s.Port, truncate(s.Process, 22), connsDisplay, s.QueueBytes)
					linesDrawn++
					}
		}
		}
		for linesDrawn < availableDataRows {
		fmt.Print("\033[K\n")
		linesDrawn++
		}
		// --- PINNED BOTTOM FOOTER ---
		fmt.Printf("----------------------------------------------------------------------------------------------------\033[K\n")
		fmt.Printf("Menu: [1] Refresh | [4] Sockets | [5] Processes | [6] Users | [7] Disks | [8] Services\033[K\n")
fmt.Printf("Cmds: 'next'(n)/'prev'(p) | 'filter <text>'(f) | 'clear' | 'help'(?) | 'about' | 'quit'\033[K\n")
	fmt.Print("\033[u\033[G> \033[u")
		}
		
		func (d *Dashboard) getSliceBounds(total, maxRows int) (int, int) {
				if total == 0 {
				return 0, 0
				}
				if d.PageOffset >= total {
				d.PageOffset = 0
				}
				end := d.PageOffset + maxRows
				if end > total {
				end = total
				}
				return d.PageOffset, end
				}
				
						
		func truncate(s string, max int) string {
				if len(s) <= max {
				return s
				}
				return s[:max-2] + ".."
				}
						
						
		func (d *Dashboard) ResetPrompt() {
			termRows, _ := getTermSize()
			fmt.Printf("\033[%d;1H\033[K> ", termRows)
			}
			
			
			func (d *Dashboard) Cleanup() {
				fmt.Print("\033[?1049l")
				fmt.Println("Monitor exited cleanly.")
				}

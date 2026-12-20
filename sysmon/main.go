package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sysmon/monitor"
	"sysmon/ui"
	"time"
)

func main() {
	statsChan := make(chan monitor.SystemStats)
	refreshNowChan := make(chan struct{}, 1)
	cmdChan := make(chan string)
	quitChan := make(chan struct{})

	collector := monitor.NewCollector()
	dash := ui.NewDashboard()

	latestStats := collector.Collect(0)
	dash.Render(latestStats)
	dash.ResetPrompt()

	// 1. Background Collector
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		lastTick := time.Now()

		for {
			select {
			case <-ticker.C:
				elapsed := time.Since(lastTick).Seconds()
				lastTick = time.Now()
				statsChan <- collector.Collect(elapsed)
			case <-refreshNowChan:
				elapsed := time.Since(lastTick).Seconds()
				lastTick = time.Now()
				statsChan <- collector.Collect(elapsed)
			case <-quitChan:
				return
			}
		}
	}()

	// 2. Input Listener
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			text := strings.TrimSpace(strings.ToLower(scanner.Text()))
			cmdChan <- text
			if text == "quit" {
				return
			}
		}
	}()

	// 3. Main Event Loop
	for {
		select {
		case stats := <-statsChan:
			latestStats = stats
			dash.Render(latestStats)

		case cmd := <-cmdChan:
			switch {
			case cmd == "quit":
				close(quitChan)
				dash.Cleanup()
				return
			case cmd == "1":
				dash.StatusMsg = "Manual refresh triggered."
				select {
				case refreshNowChan <- struct{}{}:
				default:
				}
			case cmd == "4":
				dash.PageOffset = 0
				if dash.ViewMode == "listening" {
					dash.ViewMode = "outbound"
					dash.StatusMsg = "Viewing active outbound connections."
				} else {
					dash.ViewMode = "listening"
					dash.StatusMsg = "Viewing open listening ports."
				}
			case cmd == "5":
				dash.PageOffset = 0
				dash.ViewMode = "processes"
				dash.StatusMsg = "Viewing all running processes (sorted by CPU/RAM)."
			case cmd == "6":
				dash.PageOffset = 0
				dash.ViewMode = "users"
				dash.StatusMsg = "Viewing currently logged-in users."
			case cmd == "7":
				dash.PageOffset = 0
				dash.ViewMode = "disks"
				dash.StatusMsg = "Viewing mounted filesystems and disk usage."
			case cmd == "8":
				dash.PageOffset = 0
				dash.ViewMode = "services"
				dash.StatusMsg = "Viewing systemd services (failed services shown first)."
			case cmd == "next" || cmd == "n":
				dash.PageOffset += dash.LastRows
				dash.StatusMsg = fmt.Sprintf("Page offset: %d", dash.PageOffset)
			case cmd == "prev" || cmd == "p":
				dash.PageOffset -= dash.LastRows
				if dash.PageOffset < 0 {
					dash.PageOffset = 0
				}
				dash.StatusMsg = fmt.Sprintf("Page offset: %d", dash.PageOffset)
			case cmd == "clear" || cmd == "filter" || cmd == "f":
				dash.PageOffset = 0
				dash.FilterText = ""
				dash.StatusMsg = "Filter cleared."
			case strings.HasPrefix(cmd, "filter "):
				dash.PageOffset = 0
				dash.FilterText = strings.TrimSpace(strings.TrimPrefix(cmd, "filter "))
				dash.StatusMsg = fmt.Sprintf("Filter set to '%s'.", dash.FilterText)
			case strings.HasPrefix(cmd, "f "):
				dash.PageOffset = 0
				dash.FilterText = strings.TrimSpace(strings.TrimPrefix(cmd, "f "))
				dash.StatusMsg = fmt.Sprintf("Filter set to '%s'.", dash.FilterText)
			case cmd == "help" || cmd == "?":
				dash.PageOffset = 0
				dash.ViewMode = "help"
				dash.StatusMsg = "Viewing command reference (press 4-8 to return to a monitor view)."
							case cmd == "about":
				dash.PageOffset = 0
				dash.ViewMode = "about"
				dash.StatusMsg = "Viewing application & open-source license information."


			case cmd == "":
			default:
				dash.StatusMsg = fmt.Sprintf("Unknown command: '%s'", cmd)
			}

			dash.Render(latestStats)
			dash.ResetPrompt()
		}
	}
}

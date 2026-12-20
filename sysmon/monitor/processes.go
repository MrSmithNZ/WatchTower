package monitor

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type ProcessInfo struct {
	PID        int
	Name       string
	CPUPercent float64
	RAMMB      float64
	State      string
}

// ProcessTracker stores previous CPU ticks per PID to calculate CPU%
type ProcessTracker struct {
	prevProcTicks map[int]uint64
}

func NewProcessTracker() *ProcessTracker {
	return &ProcessTracker{
		prevProcTicks: make(map[int]uint64),
	}
}

func (pt *ProcessTracker) GetProcesses(totalSystemCPUDelta uint64) []ProcessInfo {
	procDirs, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}

	var list []ProcessInfo
	currentTicks := make(map[int]uint64)

	for _, entry := range procDirs {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		name, state, ticks, ok := readProcStat(pid)
		if !ok {
			continue
		}

		currentTicks[pid] = ticks

		var cpuPct float64
		if prev, exists := pt.prevProcTicks[pid]; exists && totalSystemCPUDelta > 0 && ticks >= prev {
			procDelta := float64(ticks - prev)
			cpuPct = (procDelta / float64(totalSystemCPUDelta)) * 100.0
		}

		ramMB := readProcRAM(pid)

		list = append(list, ProcessInfo{
			PID:        pid,
			Name:       name,
			CPUPercent: cpuPct,
			RAMMB:      ramMB,
			State:      state,
		})
	}

	pt.prevProcTicks = currentTicks

	// Sort by CPU% descending, then RAM descending
	sort.Slice(list, func(i, j int) bool {
		if list[i].CPUPercent == list[j].CPUPercent {
			return list[i].RAMMB > list[j].RAMMB
		}
		return list[i].CPUPercent > list[j].CPUPercent
	})

	return list
}

func readProcStat(pid int) (name, state string, totalTicks uint64, ok bool) {
	data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return "", "", 0, false
	}

	raw := string(data)
	// Process names can contain spaces or parentheses, e.g. "(Web Content)"
	start := strings.IndexByte(raw, '(')
	end := strings.LastIndexByte(raw, ')')
	if start == -1 || end == -1 || end <= start {
		return "", "", 0, false
	}

	name = raw[start+1 : end]
	fields := strings.Fields(raw[end+2:])
	if len(fields) < 13 {
		return "", "", 0, false
	}

	state = fields[0]
	utime, _ := strconv.ParseUint(fields[11], 10, 64)
	stime, _ := strconv.ParseUint(fields[12], 10, 64)

	return name, state, utime + stime, true
}

func readProcRAM(pid int) float64 {
	file, err := os.Open(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	if err != nil {
		return 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kb, _ := strconv.ParseUint(fields[1], 10, 64)
				return float64(kb) / 1024.0
			}
		}
	}
	return 0
}

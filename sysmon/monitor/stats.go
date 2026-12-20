

package monitor

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type NetThroughput struct {
	RxBytesPerSec uint64
	TxBytesPerSec uint64
}

type SystemStats struct {
	Host        HostInfo
	CPUPercent  float64
	TotalMB     uint64
	AvailableMB uint64
	UsedMB      uint64
	UsedPercent float64
	Sockets     []SocketSummary
	ActiveConns []SocketSummary
	Processes   []ProcessInfo
	Users       []UserSession
	Disks       []DiskMount
	DiskIO      DiskIO
	Services    []ServiceInfo
	Net         NetThroughput
}


type Collector struct {
	prevIdle    uint64
	prevTotal   uint64
	prevRx      uint64
	prevTx      uint64
	procTracker *ProcessTracker
	diskTracker *DiskTracker
	serviceTracker *ServiceTracker
}

func NewCollector() *Collector {
	idle, total := getCPUTimes()
	rx, tx := getTotalNetBytes()
	return &Collector{
		prevIdle:    idle,
		prevTotal:   total,
		prevRx:      rx,
		prevTx:      tx,
		procTracker: NewProcessTracker(),
		diskTracker: NewDiskTracker(),
		serviceTracker: NewServiceTracker(),
	}
}

func (c *Collector) Collect(elapsedSec float64) SystemStats {
	currIdle, currTotal := getCPUTimes()
	var cpuPct float64
	var totalDelta uint64
	if currTotal > c.prevTotal {
		idleDelta := float64(currIdle - c.prevIdle)
		totalDelta = currTotal - c.prevTotal
		cpuPct = (1.0 - (idleDelta / float64(totalDelta))) * 100.0
	}
	c.prevIdle, c.prevTotal = currIdle, currTotal

	tot, avail, used, pct := getMemStats()
	sockets := GetOpenSockets()
	activeConns := GetActiveConnections()
	processes := c.procTracker.GetProcesses(totalDelta)
	users := GetLoggedInUsers()
	currRx, currTx := getTotalNetBytes()
	disks, diskIO := c.diskTracker.GetDiskStats(elapsedSec)
	
	var rxRate, txRate uint64
	if elapsedSec > 0 && currRx >= c.prevRx && currTx >= c.prevTx {
		rxRate = uint64(float64(currRx-c.prevRx) / elapsedSec)
		txRate = uint64(float64(currTx-c.prevTx) / elapsedSec)
	}
	c.prevRx, c.prevTx = currRx, currTx

	return SystemStats{
		Host:        GetHostInfo(),
		CPUPercent:  cpuPct,
		TotalMB:     tot,
		AvailableMB: avail,
		UsedMB:      used,
		UsedPercent: pct,
		Sockets:     sockets,
		ActiveConns: activeConns,
		Processes:   processes,
		Users:       users,
		Disks:       disks,  
		DiskIO:      diskIO, 
		Services:    c.serviceTracker.GetServices(elapsedSec == 0),
		Net: NetThroughput{
			RxBytesPerSec: rxRate,
			TxBytesPerSec: txRate,
		},
	}
}

// Keep getCPUTimes(), getMemStats(), and getTotalNetBytes() unchanged below...

func getCPUTimes() (idle, total uint64) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 5 && fields[0] == "cpu" {
			for i := 1; i < len(fields); i++ {
				val, _ := strconv.ParseUint(fields[i], 10, 64)
				total += val
				if i == 4 || i == 5 {
					idle += val
				}
			}
		}
	}
	return idle, total
}

func getMemStats() (totalMB, availMB, usedMB uint64, usedPct float64) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return
	}
	defer file.Close()

	var totalKB, availableKB uint64
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKB, _ = strconv.ParseUint(fields[1], 10, 64)
		case "MemAvailable:":
			availableKB, _ = strconv.ParseUint(fields[1], 10, 64)
		}
		if totalKB > 0 && availableKB > 0 {
			break
		}
	}

	usedKB := totalKB - availableKB
	if totalKB > 0 {
		usedPct = (float64(usedKB) / float64(totalKB)) * 100
	}
	return totalKB / 1024, availableKB / 1024, usedKB / 1024, usedPct
}

func getTotalNetBytes() (rxTotal, txTotal uint64) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	scanner.Scan()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 || parts[0] == "lo" {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) >= 9 {
			rx, _ := strconv.ParseUint(fields[0], 10, 64)
			tx, _ := strconv.ParseUint(fields[8], 10, 64)
			rxTotal += rx
			txTotal += tx
		}
	}
	return rxTotal, txTotal
}

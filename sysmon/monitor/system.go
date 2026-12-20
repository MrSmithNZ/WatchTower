package monitor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type HostInfo struct {
	Load1      string
	Load5      string
	Load15     string
	CPUCores   int
	Uptime     string
	MaxTempC   float64
	TempSensor string
}

func GetHostInfo() HostInfo {
	l1, l5, l15 := getLoadAvg()
	uptime := getUptime()
	tempC, sensor := getHardwareTemp()

	return HostInfo{
		Load1:      l1,
		Load5:      l5,
		Load15:     l15,
		CPUCores:   runtime.NumCPU(),
		Uptime:     uptime,
		MaxTempC:   tempC,
		TempSensor: sensor,
	}
}

func getLoadAvg() (l1, l5, l15 string) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "0.00", "0.00", "0.00"
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return "0.00", "0.00", "0.00"
	}
	return fields[0], fields[1], fields[2]
}

func getUptime() string {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "unknown"
	}
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return "unknown"
	}

	secsFloat, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return "unknown"
	}

	totalSecs := int64(secsFloat)
	days := totalSecs / 86400
	hours := (totalSecs % 86400) / 3600
	mins := (totalSecs % 3600) / 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}

// getHardwareTemp scans /sys/class/hwmon and /sys/class/thermal for the highest valid sensor reading
func getHardwareTemp() (float64, string) {
	var maxTemp float64
	sensorName := "N/A"

	// 1. Check /sys/class/hwmon/hwmon*/temp*_input (covers Intel coretemp, AMD k10temp, NVMe)
	hwmonMatches, _ := filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input")
	for _, tempPath := range hwmonMatches {
		raw, err := os.ReadFile(tempPath)
		if err != nil {
			continue
		}
		milliC, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
		if err != nil || milliC <= 0 || milliC > 150000 {
			continue
		}
		tempC := milliC / 1000.0
		if tempC > maxTemp {
			maxTemp = tempC
			dir := filepath.Dir(tempPath)
			if nameBytes, err := os.ReadFile(filepath.Join(dir, "name")); err == nil {
				sensorName = strings.TrimSpace(string(nameBytes))
			} else {
				sensorName = "hwmon"
			}
		}
	}

	// 2. Fallback to /sys/class/thermal/thermal_zone*/temp (common on VMs, laptops, ARM boards)
	if maxTemp == 0 {
		tzMatches, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
		for _, tempPath := range tzMatches {
			raw, err := os.ReadFile(tempPath)
			if err != nil {
				continue
			}
			milliC, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
			if err != nil || milliC <= 0 || milliC > 150000 {
				continue
			}
			tempC := milliC / 1000.0
			if tempC > maxTemp {
				maxTemp = tempC
				dir := filepath.Dir(tempPath)
				if typeBytes, err := os.ReadFile(filepath.Join(dir, "type")); err == nil {
					sensorName = strings.TrimSpace(string(typeBytes))
				} else {
					sensorName = "thermal"
				}
			}
		}
	}

	return maxTemp, sensorName
}


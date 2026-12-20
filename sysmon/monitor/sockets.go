package monitor

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type SocketSummary struct {
	Port        uint64
	LocalIP     string
	RemoteIP    string
	RemotePort  uint64
	Protocol    string
	Connections int
	QueueBytes  uint64
	Inode       string
	Process     string
}

// GetOpenSockets returns listening TCP/UDP ports
func GetOpenSockets() []SocketSummary {
	portMap := make(map[string]*SocketSummary)

	parseListening("/proc/net/tcp", "TCP", false, portMap)
	parseListening("/proc/net/tcp6", "TCP6", false, portMap)
	parseListening("/proc/net/udp", "UDP", true, portMap)
	parseListening("/proc/net/udp6", "UDP6", true, portMap)

	neededInodes := make(map[string]bool)
	for _, s := range portMap {
		if s.Inode != "" && s.Inode != "0" {
			neededInodes[s.Inode] = true
		}
	}

	inodeToProc := mapInodesToProcesses(neededInodes)

	var results []SocketSummary
	for _, s := range portMap {
		if proc, found := inodeToProc[s.Inode]; found {
			s.Process = proc
		}
		results = append(results, *s)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Port == results[j].Port {
			return results[i].Protocol < results[j].Protocol
		}
		return results[i].Port < results[j].Port
	})

	return results
}

// GetActiveConnections returns all ESTABLISHED connections (e.g., browsers, apps)
func GetActiveConnections() []SocketSummary {
	var results []SocketSummary
	results = append(results, parseEstablished("/proc/net/tcp", "TCP")...)
	results = append(results, parseEstablished("/proc/net/tcp6", "TCP6")...)

	neededInodes := make(map[string]bool)
	for _, s := range results {
		if s.Inode != "" && s.Inode != "0" {
			neededInodes[s.Inode] = true
		}
	}

	inodeToProc := mapInodesToProcesses(neededInodes)

	for i := range results {
		if proc, found := inodeToProc[results[i].Inode]; found {
			results[i].Process = proc
		}
	}

	// Sort by Process name so browser connections group together
	sort.Slice(results, func(i, j int) bool {
		if results[i].Process == results[j].Process {
			return results[i].RemoteIP < results[j].RemoteIP
		}
		return results[i].Process < results[j].Process
	})

	return results
}

func parseEstablished(path, proto string) []SocketSummary {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var conns []SocketSummary
	scanner := bufio.NewScanner(file)
	scanner.Scan() // Skip header

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}

		// Only grab ESTABLISHED ("01") connections
		if fields[3] != "01" {
			continue
		}

		localParts := strings.Split(fields[1], ":")
		remParts := strings.Split(fields[2], ":")
		if len(localParts) != 2 || len(remParts) != 2 {
			continue
		}

		localIP := decodeHexIP(localParts[0])
		localPort, _ := strconv.ParseUint(localParts[1], 16, 64)

		remIP := decodeHexIP(remParts[0])
		remPort, _ := strconv.ParseUint(remParts[1], 16, 64)

		// Skip purely local loopback chatter if desired, or keep it visible
		queues := strings.Split(fields[4], ":")
		var qBytes uint64
		if len(queues) == 2 {
			txQ, _ := strconv.ParseUint(queues[0], 16, 64)
			rxQ, _ := strconv.ParseUint(queues[1], 16, 64)
			qBytes = txQ + rxQ
		}

		conns = append(conns, SocketSummary{
			LocalIP:    localIP,
			Port:       localPort,
			RemoteIP:   remIP,
			RemotePort: remPort,
			Protocol:   proto,
			QueueBytes: qBytes,
			Inode:      fields[9],
			Process:    "restricted (need sudo)",
		})
	}
	return conns
}

func parseListening(path, proto string, isUDP bool, portMap map[string]*SocketSummary) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}

		localParts := strings.Split(fields[1], ":")
		if len(localParts) != 2 {
			continue
		}

		ipStr := decodeHexIP(localParts[0])
		port, err := strconv.ParseUint(localParts[1], 16, 64)
		if err != nil {
			continue
		}

		state := fields[3]
		queues := strings.Split(fields[4], ":")
		var qBytes uint64
		if len(queues) == 2 {
			txQ, _ := strconv.ParseUint(queues[0], 16, 64)
			rxQ, _ := strconv.ParseUint(queues[1], 16, 64)
			qBytes = txQ + rxQ
		}
		inode := fields[9]
		key := fmt.Sprintf("%s-%s-%d", proto, ipStr, port)

		isListening := (!isUDP && state == "0A") || (isUDP && (state == "07" || state == "01"))

		if isListening {
			if _, exists := portMap[key]; !exists {
				portMap[key] = &SocketSummary{
					Port:     port,
					LocalIP:  ipStr,
					Protocol: proto,
					Inode:    inode,
					Process:  "restricted (need sudo)",
				}
			}
			portMap[key].QueueBytes += qBytes
			if isUDP && state == "01" {
				portMap[key].Connections++
			}
		} else if !isUDP && state == "01" {
			wildcardKey := fmt.Sprintf("%s-0.0.0.0-%d", proto, port)
			if strings.Contains(ipStr, ":") {
				wildcardKey = fmt.Sprintf("%s-::-%d", proto, port)
			}

			if entry, exists := portMap[key]; exists {
				entry.Connections++
				entry.QueueBytes += qBytes
			} else if entry, exists := portMap[wildcardKey]; exists {
				entry.Connections++
				entry.QueueBytes += qBytes
			}
		}
	}
}

func decodeHexIP(hexIP string) string {
	raw, err := hex.DecodeString(hexIP)
	if err != nil {
		return hexIP
	}

	if len(raw) == 4 {
		ip := make(net.IP, 4)
		binary.LittleEndian.PutUint32(ip, binary.BigEndian.Uint32(raw))
		return ip.String()
	}

	if len(raw) == 16 {
		ip := make(net.IP, 16)
		for i := 0; i < 16; i += 4 {
			binary.LittleEndian.PutUint32(ip[i:i+4], binary.BigEndian.Uint32(raw[i:i+4]))
		}
		return ip.String()
	}

	return hexIP
}

func mapInodesToProcesses(targetInodes map[string]bool) map[string]string {
	result := make(map[string]string)
	if len(targetInodes) == 0 {
		return result
	}

	procDirs, err := os.ReadDir("/proc")
	if err != nil {
		return result
	}

	for _, entry := range procDirs {
		if !entry.IsDir() {
			continue
		}
		pid := entry.Name()
		if _, err := strconv.Atoi(pid); err != nil {
			continue
		}

		fdDir := filepath.Join("/proc", pid, "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}

		var procName string
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if strings.HasPrefix(link, "socket:[") && strings.HasSuffix(link, "]") {
				inode := link[8 : len(link)-1]
				if targetInodes[inode] {
					if procName == "" {
						commBytes, err := os.ReadFile(filepath.Join("/proc", pid, "comm"))
						if err == nil {
							procName = strings.TrimSpace(string(commBytes))
						} else {
							procName = "unknown"
						}
					}
					result[inode] = fmt.Sprintf("%s (%s)", procName, pid)
				}
			}
		}
	}
	return result
}


package monitor

import (
	"bufio"
	"bytes"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type ServiceInfo struct {
	Name        string
	LoadState   string
	ActiveState string
	SubState    string
	Description string
}

// ServiceTracker caches systemd units and refreshes them every 5 seconds to avoid subprocess overhead
type ServiceTracker struct {
	lastFetch time.Time
	cached    []ServiceInfo
}

func NewServiceTracker() *ServiceTracker {
	return &ServiceTracker{}
}

func (st *ServiceTracker) GetServices(force bool) []ServiceInfo {
	if !force && !st.lastFetch.IsZero() && time.Since(st.lastFetch) < 5*time.Second {
		return st.cached
	}

	// Query all systemd service units in plain, unpaged format
	cmd := exec.Command("systemctl", "list-units", "--type=service", "--all", "--no-pager", "--no-legend", "--plain")
	out, err := cmd.Output()
	if err != nil {
		return st.cached
	}

	var list []ServiceInfo
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Format: UNIT LOAD ACTIVE SUB DESCRIPTION...
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		name := strings.TrimSuffix(fields[0], ".service")
		loadState := fields[1]
		activeState := fields[2]
		subState := fields[3]
		desc := ""
		if len(fields) > 4 {
			desc = strings.Join(fields[4:], " ")
		}

		// Only show loaded services (skip not-found stubs) unless they failed
		if loadState != "loaded" && activeState != "failed" {
			continue
		}

		list = append(list, ServiceInfo{
			Name:        name,
			LoadState:   loadState,
			ActiveState: activeState,
			SubState:    subState,
			Description: desc,
		})
	}

	// Sort priority: 1) failed services first, 2) active/running services, 3) alphabetical by name
	sort.Slice(list, func(i, j int) bool {
		pI := servicePriority(list[i])
		pJ := servicePriority(list[j])
		if pI != pJ {
			return pI < pJ
		}
		return list[i].Name < list[j].Name
	})

	st.cached = list
	st.lastFetch = time.Now()
	return list
}

func servicePriority(s ServiceInfo) int {
	if s.ActiveState == "failed" {
		return 0 // Highest priority: show broken services at the very top
	}
	if s.ActiveState == "active" && s.SubState == "running" {
		return 1
	}
	if s.ActiveState == "active" {
		return 2
	}
	return 3
}

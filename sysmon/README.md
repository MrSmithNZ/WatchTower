sysmon

sysmon is a fast, lightweight, non-blocking Linux terminal system and network monitor written in Go using zero external dependencies. It reads live kernel metrics directly from /proc and /sys and renders a full-screen, color-coded interactive dashboard in your terminal.

Features

• Live System Vitals: Real-time CPU usage %, RAM usage, system uptime, 1/5/15-minute load averages, peak hardware temperature (hwmon / thermal_zone), network throughput (RX/TX KB/s), and disk I/O (Read/Write MB/s).
• Socket & Network Inspection:
	• View all open listening TCP, TCP6, UDP, and UDP6 ports with local IP bindings, active connection counts, kernel buffer queues, and owning Process Name (PID).
	• Toggle to view active outbound/established connections (e.g., web browsers and background services) with remote IP addresses and ports.
• Process Monitor: Lists all running processes sorted by live CPU% and RAM usage with full pagination.
• Logged-In Users: Displays active user sessions (/var/run/utmp), TTYs, remote hosts, session PIDs, and login timestamps.
• Disk Usage: Shows mounted physical filesystems, total/used/free space in GB, and usage percentages.
• Systemd Service Health: Lists systemd units with failed services automatically prioritized and highlighted at the top.
• Interactive Full-Screen Terminal UI:
	• Dynamically scales to fit your terminal window size using TIOCGWINSZ and restores your shell history cleanly on exit.
	• Color-coded warning (yellow) and critical (red) thresholds for CPU, RAM, Load Average, Hardware Temps, Disk capacity, and failed services.
	• Live case-insensitive filtering (filter <text>) across every view.

Project Structure

text
sysmon/
├── go.mod                 # Go module definition
├── main.go                # Entry point, background goroutines, and command loop
├── monitor/               # Linux /proc, /sys, and /var/run/utmp data collectors
│   ├── disk.go            # Mounted filesystems (Statfs) and disk I/O (/proc/diskstats)
│   ├── processes.go       # Per-process CPU% and RAM usage (/proc/[pid]/stat & status)
│   ├── services.go        # Cached systemd unit status queries
│   ├── sockets.go         # TCP/UDP listening ports, outbound connections, and PID mapping
│   ├── stats.go           # Core collector orchestrator, CPU, RAM, and network throughput
│   ├── system.go          # Uptime, load average, and hardware temperature sensors
│   └── users.go           # Active user sessions (/var/run/utmp binary parser)
└── ui/                    # Terminal rendering and ANSI cursor control
    └── terminal.go        # Full-screen layout, color thresholds, pagination, and filtering
Use code with caution.

Build & Run


Prerequisites

• Linux OS
• Go 1.20 or newer

Compilation

From the root sysmon/ directory, build the standalone binary:
bash
go build -o sysmon .
Use code with caution.

Running

Run with sudo so sysmon can inspect /proc/[pid]/fd across all system users and resolve root-owned process names for open ports:
bash
sudo ./sysmon
Use code with caution.
(Optional) To run without sudo while still resolving system process names on open ports, grant read-only capabilities to the binary:
bash
sudo setcap cap_dac_read_search,cap_sys_ptrace+ep ./sysmon
./sysmon
Use code with caution.
(Optional) Install globally to /usr/local/bin:
bash
sudo cp sysmon /usr/local/bin/
sudo sysmon
Use code with caution.

Interactive Commands

Type any command at the bottom >  prompt and press Enter:

Command	Alias	Description
1
	—	Force an immediate refresh of all metrics and systemd services
4
	—	Toggle between Open Listening Sockets and Active Outbound Connections
5
	—	View all Running Processes (sorted by CPU% and RAM usage)
6
	—	View currently Logged-In Users
7
	—	View Mounted Filesystems and disk space usage
8
	—	View Systemd Services (failed units highlighted first)
next
	n	Scroll down to the next page of results
prev
	p	Scroll up to the previous page of results
filter <text>
	f <text>	Filter the active view by name, PID, port, IP, or status
clear
	filter, f	Clear the active search filter
help
	?	Display the built-in command reference screen
about
	—	Display application and license information
quit
	—	Exit cleanly and restore the terminal screen

Interactive CommandsExport to Sheets

License

Copyright TSmith www.mrsmith.nz (c) 2026. Released under the MIT License — free to use, modify, and distribute.

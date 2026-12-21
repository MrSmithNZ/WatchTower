

Generic eBPF MySQL / MariaDB Export Watcher

A lightweight, dependency-free Linux eBPF monitoring tool written in Pure C and libbpf. 

It detects database exports and data exfiltration attempts in real time across both x86_64 (Debian/Ubuntu) and 32-bit ARM (armv7l) (Raspberry Pi OS) systems without requiring kernel BTF (vmlinux.h) or uprobes.

How It Works

Instead of polling database logs or relying on architecture-specific uprobes, this tool attaches three low-overhead hooks directly inside the Linux kernel:
1. CLI Export Detection (tracepoint/sched/sched_process_exec)
	• Intercepts process execution events across the system.
	• Immediately alerts if standard database dump utilities (mysqldump, mariadb-dump, mysqlpump, or mydumper) are invoked.
2. TCP Socket Exfiltration Detection (kretprobe/tcp_sendmsg)
	• Monitors outbound TCP packets sent by mariadbd or mysqld.
	• Tracks cumulative bytes transferred within a 1-second sliding window to catch remote database dumps or bulk SELECT * queries.
3. Unix Domain Socket Exfiltration Detection (kretprobe/unix_stream_sendmsg)
	• Monitors local Unix socket transfers from mariadbd or mysqld (used by local web apps like phpMyAdmin, PHP, or Python scripts).
	• Fires an alert when outbound data crosses a configurable threshold (SPIKE_THRESHOLD_BYTES, default 100 KB/s), ignoring lightweight metadata queries such as phpMyAdmin logins.

Project Structure

• watcher.bpf.c: The kernel-space eBPF C program containing the tracepoint, kretprobes, sliding-window byte tracker, and ring buffer producer.
• watcher.c: The user-space C loader that loads watcher.bpf.o into the kernel, gracefully attaches available probes, and prints real-time alerts from the ring buffer.
• Makefile: Cross-architecture build script that automatically detects CPU architecture (x86_64, armv7l, aarch64) and Debian multiarch header paths.



Project Structure

• watcher.bpf.c: The kernel-space eBPF C program containing the tracepoint, kretprobes, sliding-window byte tracker, and ring buffer producer.
• watcher.c: The user-space C loader that loads watcher.bpf.o into the kernel, gracefully attaches available probes, and prints real-time alerts from the ring buffer.
• Makefile: Cross-architecture build script that automatically detects CPU architecture (x86_64, armv7l, aarch64) and Debian multiarch header paths.


Prerequisites

Install the standard system compiler and libbpf development packages from your distribution's repositories (no external third-party repositories required):

sudo apt update && sudo apt install -y clang llvm libbpf-dev gcc make linux-libc-dev


Build & Run

1. Compile both the kernel eBPF object and user-space loader:

make

Run the watcher (requires root / CAP_BPF privileges):

sudo ./watcher


Example Output

Generic DB Watcher running (3/3 probes active). Press Ctrl+C to stop...
[ALERT - CLI EXPORT] Binary: /usr/bin/mariadb-dump | PID: 1420 | UID: 1000
[ALERT - BULK EXPORT] mariadbd (Unix Socket) sent 412.5 KB in <1s | PID: 592





Portability & Design Notes

During testing across a 64-bit Debian workstation (6.1.0-amd64) and a 32-bit Raspberry Pi (6.6.74+rpt-rpi-v7), several kernel portability constraints were addressed:
• No BTF (vmlinux.h) Dependency: 32-bit Raspberry Pi OS kernels disable CONFIG_DEBUG_INFO_BTF by default to conserve RAM. This project uses standard UAPI headers and avoids BPF_CORE_READ macros and external memcmp calls so it loads cleanly without /sys/kernel/btf/vmlinux.
• No uprobes or Syscall Tracepoints: CONFIG_UPROBE_EVENTS and CONFIG_FTRACE_SYSCALLS are disabled on rpi-v7 kernels. Using sched_process_exec and kretprobe on socket send functions provides full visibility across both architectures.
• Return-Value Byte Counting (kretprobe): Reading the return register (rax on x86_64, uregs[0] on 32-bit arm) from tcp_sendmsg and unix_stream_sendmsg captures the exact number of bytes sent by the kernel without relying on internal socket struct layouts.
• Cross-Architecture Struct Alignment: In struct event, the 64-bit __u64 bytes field is placed first to prevent 4-byte compiler padding mismatches between 32-bit ARM and 64-bit x86 systems.
• Verifier Instruction Limits: String matching loops avoid deep nested unrolling so the compiled bytecode stays well within the BPF 16-bit relative jump limit.


Customization & Optional Response Actions

• Adjusting Sensitivity: Edit #define SPIKE_THRESHOLD_BYTES (100 * 1024) in watcher.bpf.c and run make to raise or lower the 1-second alert threshold depending on normal database traffic volume.
• Blocking Exports Automatically:
	• Kill CLI dump utilities in-kernel: Uncomment bpf_send_signal(9); inside handle_exec in watcher.bpf.c to terminate mysqldump/mariadb-dump immediately upon execution.
	• Stop the database service: Uncomment system("systemctl stop mysql"); inside handle_event in watcher.c to trigger a graceful database shutdown when exfiltration is detected.
	


 






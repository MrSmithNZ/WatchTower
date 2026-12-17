# 01MILESTONE.md 
# Milestone 0.1 — Linux System Discovery and Capability Verification

**Project:** WatchTower  
**Milestone:** 0.1  
**Status:** Proposed  
**Type:** Initial implementation milestone

## 1. Objective

Create the first working WatchTower executable.

WatchTower must start, identify the Linux environment in which it is running, discover available monitoring mechanisms, and verify whether it can actually perform the basic operations required to use those mechanisms.

The objective is to establish an honest and reliable picture of WatchTower's monitoring capabilities before implementing continuous monitoring or threat detection.

A mechanism must not be reported as operationally usable simply because the underlying Linux feature appears to exist.

## 2. Scope

### 2.1 Application startup and system identification

The executable must:

- Start successfully on a supported Linux environment.
- Identify the operating system and Linux kernel version.
- Identify the system architecture.
- Identify the effective user and privilege context.
- Report relevant environmental information needed to understand monitoring limitations.
- Exit cleanly and report meaningful errors when initialisation fails.

### 2.2 Monitoring mechanism discovery

Investigate and report the availability and operational usability of the following mechanisms:

1. `/proc` filesystem.
2. Netlink / INET_DIAG.
3. eBPF.
4. Netfilter / nftables.
5. inotify filesystem monitoring.
6. fanotify filesystem monitoring.

Discovery must distinguish between underlying system support and WatchTower's actual ability to use the mechanism.

### 2.3 Operational capability verification

Each mechanism must have a basic, meaningful operational test.

Tests must use WatchTower's actual execution permissions and must not silently elevate privileges.

Initial test requirements:

| Mechanism | Required test |
|---|---|
| `/proc` | Successfully read relevant process and network information. |
| Netlink / INET_DIAG | Create a diagnostic Netlink socket and successfully retrieve TCP socket information. |
| eBPF | Attempt to load a minimal test program and, where supported, attach it to a suitable harmless hook. |
| Netfilter / nftables | Access the appropriate Netlink interface and attempt to retrieve the existing ruleset. |
| inotify | Create a temporary test resource and successfully establish a filesystem watch. |
| fanotify | Initialise fanotify and attempt a suitable test mark on a temporary directory. |

Tests must be controlled, non-disruptive and cleaned up afterwards.

Where a mechanism supports multiple distinct operations, report their results separately. For example, successfully loading an eBPF program does not establish that it can be attached to the hooks required by a future collector.

### 2.4 Capability reporting

The capability report must distinguish between:

- **Detected:** The underlying facility or system support appears to exist.
- **Operational test passed:** WatchTower successfully performed the tested operation.
- **Partially usable:** Some operations succeeded, but others failed or are unavailable.
- **Unavailable:** WatchTower cannot currently perform the required operation.
- **Not tested:** No operational test has been performed.

The report must include failure reasons wherever possible, including:

- Insufficient permissions.
- Missing kernel support.
- Missing interfaces or facilities.
- Kernel or security configuration restrictions.
- Unsupported operations.
- Unexpected operational errors.

The report must not imply that a mechanism is fully usable when only a limited test has succeeded.

### 2.5 Runtime status

Discovery and capability testing must be separate from starting continuous monitoring.

The initial executable must report that monitoring mechanisms have not yet been started. Future milestones will introduce the Monitoring Coordinator and collector lifecycle.

When collectors are introduced, their actual runtime status must be reported independently of discovery results.

## 3. Design requirements

- Keep system discovery independent of the future monitoring collectors.
- Use separate, focused discovery and test routines for each mechanism.
- Establish a common capability-reporting structure.
- Keep the design modular so additional monitoring mechanisms can be introduced without rewriting the discovery architecture.
- Prefer read-only tests wherever practical.
- Temporary test resources must be cleaned up.
- Tests must have sensible execution limits and must not hang application startup indefinitely.
- Report partial capabilities and limitations honestly.
- Use descriptive names, clear control flow and small, independently testable functions.
- Avoid unnecessary frameworks and premature abstractions.

The discovery process must not modify existing firewall rules, change system security settings or interfere with other running applications.

## 4. Terminal output

For this milestone, a straightforward human-readable terminal report is sufficient.

The report should contain:

- Linux environment information.
- Execution and privilege context.
- Each discovered monitoring mechanism.
- Results of individual operational tests.
- Any identified capability limitations.
- A concise overall capability summary.

A sophisticated interactive terminal interface is explicitly outside this milestone.

## 5. Out of scope

This milestone does not include:

- Continuous system monitoring.
- Network traffic collection.
- Excessive data transfer detection.
- Process behaviour detection.
- Security event generation and dispatch.
- SQLite persistence.
- WatchGhost integration.
- Watchdog integration.
- Remote communication.
- Automatic response or containment.
- Advanced statistical analysis.
- Machine-learning integration.
- A graphical or interactive terminal interface.

These will be addressed in subsequent milestones.

## 6. Acceptance criteria

This milestone is complete when:

1. WatchTower builds and runs as a standalone Linux executable.
2. It identifies and reports the Linux environment.
3. It identifies the effective execution and privilege context.
4. It investigates the agreed monitoring mechanisms.
5. It performs meaningful operational tests rather than relying solely on feature detection.
6. It distinguishes successful, partial and failed operational tests.
7. It provides useful reasons for failures wherever possible.
8. It does not claim a capability is operational when the relevant test has failed.
9. It performs no disruptive system modifications during discovery.
10. Temporary test resources are cleaned up.
11. Its capability report is understandable and useful to an operator.
12. The discovery routines and capability-reporting structures are independently testable and suitable for extension.

## 7. Completion outcome

At the end of this milestone, WatchTower will have its first functioning executable and a reliable initial capability report.

This establishes the foundation for selecting and starting monitoring collectors in subsequent milestones.

**Guiding principle: WatchTower must report what it can actually do, not merely what the operating system appears to support.**

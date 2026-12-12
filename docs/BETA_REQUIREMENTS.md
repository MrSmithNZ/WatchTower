# WatchTower Beta Requirements

**Document:** BETA_REQUIREMENTS.md  
**Version:** 0.2  
**Status:** Draft — Under Review  
**Target:** WatchTower Beta 0.1  
**Platform:** Linux  
**Primary capability:** Excessive outbound data transfer monitoring

---

## 1. Purpose

This document defines the functional and technical requirements for WatchTower Beta 0.1.

The objective is to deliver a small, reliable and independently useful Linux monitoring application capable of observing network activity, identifying excessive outbound data transfers, recording relevant evidence and presenting its findings through an interactive terminal interface.

Beta 0.1 must establish a sound technical foundation without attempting to implement the complete WatchTower vision.

The implementation must prioritise:

- Clear and maintainable code.
- Modular architecture.
- Reliable observation of network activity.
- Process attribution where available.
- Straightforward and testable detection.
- Honest reporting of monitoring capabilities and limitations.
- Useful evidence collection.
- A working standalone application.

## 2. Beta Objectives

Beta 0.1 must demonstrate that WatchTower can:

1. Discover relevant system and network information.
2. Monitor network activity using available Linux facilities.
3. Measure observed data transfers.
4. Identify excessive outbound data transfers.
5. Associate network activity with processes where possible.
6. Generate structured internal security events.
7. Record observations and events persistently.
8. Present monitoring information through an interactive terminal interface.
9. Report which monitoring capabilities are available and active.
10. Continue operating with reduced capabilities when a preferred monitoring facility is unavailable, where a suitable alternative exists.

The initial implementation must remain narrow enough to develop and test thoroughly.

## 3. Development and Code Quality Requirements

Code quality is a core project requirement, not an optional preference.

WatchTower is intended to be maintainable by its original developers and future open-source contributors. Code must be understandable without requiring someone to decipher cryptic names, compressed expressions or unnecessarily clever implementation techniques.

### 3.1 Descriptive Naming

Variables, functions, methods, types, interfaces and constants must use meaningful, self-explanatory names.

Avoid cryptic abbreviations and single-letter identifiers, except where their meaning is immediately obvious, such as a simple loop counter.

Names should communicate purpose and responsibility.

For example, avoid:

`get(c Conn, t time.Duration) (M, error)`

Prefer names that explain what the function does and what its parameters and results represent.

### 3.2 Readable Control Flow

Code should read as close to plain English as practical.

Prefer explicit conditions, clearly expressed loops and understandable error handling.

Avoid compressing several operations into dense expressions when separating them would make the logic easier to follow.

A developer should be able to understand the general operation of a routine by reading it without repeatedly having to investigate what each variable or abbreviated function represents.

### 3.3 Small, Focused Functions

Functions and methods should have clearly defined responsibilities.

Large routines that perform unrelated operations should be separated into smaller functions.

Where practical, each function should be independently testable.

### 3.4 Modular Design

Monitoring, detection, event management, evidence storage, configuration and presentation must remain separate responsibilities.

Monitoring backends must not contain detection policy or terminal presentation logic.

Detection logic must not depend on a particular monitoring technology.

### 3.5 Clarity Over Cleverness

Prefer straightforward, conventional Go code over clever shortcuts.

Code should be written for the next developer who has to understand, maintain or investigate it.

Comments should explain important decisions, limitations and unusual behaviour. They should not be used as a substitute for descriptive naming and understandable code.

### 3.6 Code Review and Contribution Requirements

Code that does not meet these standards should not be accepted merely because it appears to work.

A contribution that is difficult to understand or unnecessarily cryptic should be returned to its author for revision.

Where an immediate correction is impractical, the problematic implementation may be isolated within a clearly named routine, with its limitations documented and a corrective task recorded. This is a temporary exception, not permission for unclear code to become an accepted project standard.

These requirements apply to project code regardless of who contributes it.

## 4. Monitoring Architecture

### 4.1 Monitoring Coordinator

A Monitoring Coordinator will manage the available monitoring backends.

Its responsibilities include:

- Discovering which monitoring facilities are available.
- Checking whether required permissions and kernel capabilities exist.
- Selecting suitable monitoring backends.
- Managing collector startup and shutdown.
- Reporting backend availability and capabilities.
- Reporting failures and reduced monitoring coverage.
- Providing observations to the common observation and detection pipeline.

The coordinator must not assume that a particular backend is always available.

### 4.2 Independent Monitoring Collectors

Monitoring backends should be implemented as separate, replaceable collectors.

Potential backends include:

- eBPF.
- Netlink and INET_DIAG.
- `/proc` process and socket information.
- Netfilter accounting.
- Other suitable Linux monitoring facilities identified during development.

The purpose is not to implement every possible backend in Beta 0.1.

The purpose is to avoid designing WatchTower around one monitoring technology.

Each collector must have a clearly defined responsibility and report the information it can reliably provide.

### 4.3 Adaptive Backend Selection and Fallback

WatchTower should use the most suitable available monitoring backend for the required observation.

If a preferred backend is unavailable, WatchTower should attempt to use another available backend where that alternative can provide useful information.

For example:

- If eBPF is unavailable, attempt to use Netlink and `/proc` where possible.
- If process attribution is unavailable, continue collecting network information where possible.
- If a backend fails while WatchTower is running, report the failure and attempt an appropriate alternative where supported.

Fallback must not be represented as equivalent monitoring when it is not.

A fallback backend may provide less accurate, less detailed or less timely information. WatchTower must make those limitations visible.

If no suitable backend is available, WatchTower must report that the relevant monitoring capability is unavailable rather than silently pretending that monitoring continues normally.

### 4.4 Common Observation Model

Observations from different collectors must be converted into a common internal representation before being processed by the detection engine.

The observation should retain information about its origin and reliability.

Where available, observations should include:

- Timestamp.
- Source monitoring backend.
- Process ID.
- Process name.
- Executable path.
- Process start time.
- Parent process ID.
- Source and destination IP addresses.
- Source and destination ports.
- Network protocol.
- Transfer direction.
- Bytes sent and received.
- Observation method.
- Attribution confidence or reliability information.

Not every collector will provide every field.

Missing information must be represented honestly rather than filled with invented or assumed values.

The system must also avoid counting the same transfer more than once when multiple collectors observe overlapping activity.

## 5. Monitoring Requirements

Beta 0.1 must provide sufficient monitoring to support the initial excessive outbound transfer detection capability.

### 5.1 Network Activity

WatchTower must attempt to observe:

- Active network connections.
- Connection endpoints.
- Network protocols where available.
- Transfer direction where available.
- Data sent and received.
- Connection activity over time.

The implementation must document the limitations of its chosen monitoring methods.

### 5.2 Process Attribution

Where possible, WatchTower should associate network activity with the process responsible for it.

Process attribution should use appropriate process identity information, including process start time where available.

A process ID alone must not be treated as a permanent process identity because Linux can reuse process IDs.

The system should retain process information sufficient to help identify suspicious activity.

For example, it should be possible to identify that a process such as `curl` or an executable located in `/tmp/unknown_bin` was responsible for a significant observed transfer, where the available monitoring backend supports that attribution.

The system must distinguish direct process attribution from inferred or incomplete attribution.

### 5.3 Monitoring Coverage

WatchTower must maintain an understanding of its active monitoring capabilities.

It must be able to report:

- Which collectors are available.
- Which collectors are active.
- Which capabilities are provided by each collector.
- Whether process attribution is available.
- Whether observations are direct, inferred or aggregated.
- Which monitoring capabilities are degraded or unavailable.
- Whether a fallback backend is being used.

This information must be available to the terminal interface.

## 6. Detection Requirements

### 6.1 Excessive Outbound Transfers

The primary Beta 0.1 detection capability is identifying excessive outbound data transfers.

WatchTower must support configurable transfer thresholds.

The detection engine should consider:

- Amount of data transferred.
- Transfer direction.
- Transfer duration.
- Associated process, where known.
- Destination information, where available.
- Relevant observation confidence and limitations.

### 6.2 Threshold Detection

The initial implementation should provide straightforward threshold-based detection.

The system must be able to identify when an observed outbound transfer exceeds its configured threshold.

Thresholds should be configurable rather than permanently embedded in detection code.

### 6.3 Detection Independence

Detection logic must operate on the common observation model.

It must not depend directly on eBPF, Netlink, `/proc`, Netfilter or another particular collector.

This separation is essential to allow monitoring backends to be replaced or extended without rewriting the detection engine.

### 6.4 Detection Limitations

WatchTower must not claim that it has detected every transfer or that all network activity has been attributed to a process.

Where the monitoring facilities cannot provide complete coverage, that limitation must be reported.

## 7. Event Management

The application must use the agreed generic internal Event model.

Events must identify their event type and include common contextual information where available.

Event generation and distribution must be separate from terminal presentation.

The event system should support:

- Event creation.
- Event validation.
- Event distribution.
- Event recording.
- Event deduplication where appropriate.
- Future consumers without requiring changes to detection logic.

The mandatory core event definitions must remain protected by the compiled-in core catalogue.

The Beta implementation must use the JSON event registry and enforce its agreed integrity, authenticity and minimum-version requirements.

WatchGhost's independent registry monitoring is outside Beta 0.1.

## 8. Evidence and Data Storage

Beta 0.1 must retain useful monitoring information and security events for investigation.

SQLite is the preferred starting point for local persistence.

Data should be stored in a structured, queryable form rather than an opaque binary event format.

The initial storage design should support:

- Observed network activity.
- Relevant process context.
- Generated security events.
- Event timestamps.
- Monitoring backend and attribution information.
- Detection results.

Retention and database maintenance policies should be kept straightforward for Beta 0.1.

The database design must not prevent future historical analysis by WatchTower or Watchdog.

## 9. Terminal Interface

The terminal interface is the initial and sole user-facing interface for Beta 0.1.

It must provide useful live visibility into:

- Monitoring status.
- Active monitoring backends.
- Monitoring capability and coverage.
- Observed network activity.
- Relevant process information.
- Detected excessive transfers.
- Security events.
- Monitoring failures and degraded operation.

The terminal interface must remain separate from monitoring and detection logic.

It must not make security decisions or contain the implementation of detection rules.

The interface should be replaceable without requiring changes to the monitoring engine.

The terminal interface is the only interface authorised to issue control commands in Beta 0.1.

External consumers are not part of the initial control interface.

## 10. Configuration

Beta 0.1 must provide configuration for the settings required by the initial monitoring and detection capability.

This includes:

- Transfer thresholds.
- Relevant monitoring options.
- Data retention settings where implemented.
- Terminal presentation preferences where required.

Configuration must be validated.

Invalid or unsupported configuration must be reported clearly.

Configuration must not be allowed to weaken mandatory core event definitions or bypass required security checks.

## 11. MySQL Export and Download Test Scenario

A MySQL database export/download is a key test scenario for Beta 0.1.

The test must distinguish between:

1. Creating a local database export.
2. Transferring the resulting export across a network.
3. Receiving the exported data at another system.

WatchTower should identify the network transfer and associate it with the responsible process where the monitoring backend supports that capability.

The test should demonstrate that WatchTower can detect an excessive outbound transfer without relying on knowledge of MySQL internals.

The objective is to demonstrate behaviour-based monitoring, not application-specific database monitoring.

## 12. Testing Requirements

Testing must cover the following areas.

### 12.1 Monitoring

- Discovery of available monitoring facilities.
- Successful startup and shutdown of collectors.
- Collection of network observations.
- Collection of process information where available.
- Reporting of unavailable capabilities.
- Correct reporting of degraded monitoring.

### 12.2 Backend Fallback

- eBPF available and operating.
- eBPF unavailable, with an alternative backend available.
- Preferred backend failing during operation.
- Alternative backend starting successfully.
- Alternative backend providing reduced capabilities.
- No suitable backend available.
- Accurate reporting of capability changes.

### 12.3 Detection

- Normal network activity.
- Outbound transfers below the configured threshold.
- Outbound transfers exceeding the configured threshold.
- Multiple simultaneous transfers.
- Repeated transfers.
- Transfers with incomplete process attribution.
- Transfers observed by overlapping collectors without double counting.

### 12.4 MySQL Scenario

- Local export creation.
- Transfer of the resulting export.
- Process attribution where supported.
- Detection of an excessive outbound transfer.
- Recording of relevant evidence.

### 12.5 Reliability

- Collector failure and recovery.
- Monitoring backend changes.
- Invalid configuration.
- Event generation and storage failures.
- Database availability and recovery.
- Terminal interface operation during normal monitoring.

### 12.6 Performance

Monitoring overhead must be measured under representative workloads.

CPU and memory usage should be recorded for the monitoring configurations being tested.

No claim of negligible or near-zero overhead should be made without supporting measurements.

## 13. Explicit Beta 0.1 Exclusions

The following are outside the implementation requirements for Beta 0.1:

- WatchGhost implementation.
- Watchdog implementation.
- Remote monitoring and communication.
- Cross-installation correlation.
- Advanced statistical behaviour analysis.
- Machine-learning detection.
- Comprehensive application-level database monitoring.
- Comprehensive kernel attack detection.
- Automatic containment and remediation.
- Graphical user interface.
- Third-party event extensions.
- Full multi-component integrity monitoring.
- A general-purpose security incident response framework.

These exclusions do not prevent the architecture from allowing future development in these areas.

## 14. Acceptance Criteria

Beta 0.1 will be considered successful when:

1. WatchTower runs independently on a supported Linux system.
2. The application can discover and report its available monitoring capabilities.
3. At least one suitable monitoring backend can observe network activity.
4. The monitoring architecture supports replaceable collectors.
5. A preferred backend can be replaced by an available alternative where practical.
6. Reduced monitoring coverage is reported accurately.
7. Network observations are converted into the common observation model.
8. Excessive outbound transfers can be detected using configurable thresholds.
9. Process attribution is provided where supported and its reliability is represented honestly.
10. Relevant events and evidence are recorded persistently.
11. The interactive terminal interface provides useful live monitoring information.
12. The MySQL export/download scenario can be demonstrated.
13. Monitoring failures and unavailable capabilities are visible to the user.
14. The codebase conforms to the descriptive naming, readable control flow, modularity and code review requirements in this document.
15. The implementation has repeatable tests covering its principal monitoring and detection behaviour.

## 15. Future Development

Beta 0.1 is the foundation for subsequent development.

Future versions may introduce:

- Additional monitoring collectors.
- More comprehensive eBPF monitoring.
- Improved process and socket attribution.
- More advanced network accounting.
- Protected resource monitoring.
- Statistical behaviour analysis.
- WatchGhost integration.
- Watchdog integration.
- Remote evidence preservation.
- Cross-installation threat correlation.
- Additional user interfaces and external integrations.

These capabilities must not be treated as implemented merely because the architecture anticipates them.

## 16. Document Governance

This document is a living specification.

Requirements may be revised as development and testing reveal technical limitations or better approaches.

Changes should be deliberate and reviewed.

The approved document should be committed to the project repository before implementation work relies on it as an authoritative requirement.

Implementation discoveries may justify further revisions, but actual capabilities and limitations must always be documented honestly.

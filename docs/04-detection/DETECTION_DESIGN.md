# WatchTower Detection Design

**Document:** DETECTION_DESIGN.md  
**Version:** 0.2  
**Status:** Draft — Under Review  
**Target:** WatchTower Beta 0.1

---

## 1. Purpose

This document defines the detection architecture and approach used by WatchTower.

It describes how observations collected from the Linux operating system are evaluated to identify suspicious or potentially harmful activity.

The initial development focus is excessive outbound data transfer, providing a practical and testable detection capability for Beta 0.1.

The detection architecture must be generic and extensible. It must accommodate detection capabilities that have not yet been identified or implemented.

The design must allow individual detection capabilities to be developed, tested, improved and replaced independently without requiring fundamental changes to the overall architecture.

This document describes detection principles, responsibilities and arrangements. It does not prescribe every implementation detail or Go package structure.

## 2. Detection Philosophy

WatchTower focuses on observing what happens on a system rather than relying exclusively on known attack signatures or methods of intrusion.

The objective is to identify activity that falls outside expected operational behaviour, particularly where that activity could result in the loss of confidential information.

Detection should be based on observable evidence and clearly defined rules.

WatchTower must distinguish between:

- An observation: something the monitoring system has seen.
- A detection: an observation or combination of observations that meets a detection rule.
- An alert: a notification that informs an operator of a significant finding.
- An assessment: an interpretation of the available evidence and its significance.
- An action: a response requested or authorised as a result of a detection or policy decision.

These terms must not be treated as interchangeable.

A large data transfer is an observation. A transfer exceeding a configured threshold may produce a detection. Whether it represents data theft requires further context and investigation.

WatchTower must not automatically interpret suspicious activity as confirmed compromise.

## 3. Generic Detection Architecture

The detection architecture must accommodate different types of detection without requiring the central monitoring system to know the details of every detection capability.

Each detection capability must be independently identifiable and implemented through a clearly defined routine or set of routines.

The central detection mechanism is responsible for coordinating detection activities, providing the required observations and managing their results.

Individual detection routines are responsible for evaluating the information relevant to their particular detection.

The architecture must provide:

- A consistent way to register and identify detection capabilities.
- A common observation model.
- A consistent method of receiving relevant observations.
- A standard way to report detection results.
- A common event-generation mechanism.
- Access to shared evidence and contextual information.
- Consistent error handling and capability reporting.
- Independent testing of individual detection routines.

The central mechanism must not contain the implementation details of every detection.

Adding a new detection should normally require adding the detection implementation and its associated configuration or event definitions, rather than rewriting the central monitoring or detection architecture.

### 3.1 Individual Detection Routines

Each detection capability should have its own clearly named implementation.

For example:

- Excessive outbound transfer detection.
- Excessive connection frequency detection.
- Protected file access detection.
- Unusual process activity detection.
- Monitoring interference detection.

These are examples of possible detection capabilities, not a requirement to implement all of them in Beta 0.1.

Each routine must have a clearly defined responsibility and should be independently testable.

Detection routines may use shared observations and services, but should not duplicate common monitoring, event management or evidence functionality.

### 3.2 Central Detection Coordination

A central mechanism must coordinate detection activity.

Its responsibilities include:

- Managing available detection routines.
- Providing access to relevant observations.
- Coordinating evaluation.
- Managing detection state where required.
- Receiving detection results.
- Forwarding results for policy evaluation and event generation.
- Reporting unavailable or failed detection capabilities.

The central mechanism should not need to understand the internal algorithm used by each detection routine.

### 3.3 Incremental Development

Detection capabilities will be developed progressively.

The project will not attempt to solve every technical monitoring or detection problem before implementation begins.

Instead, development will proceed through individual, testable capabilities.

For each capability:

1. Define the event or behaviour to be detected.
2. Identify the information required.
3. Determine which monitoring facilities can provide that information.
4. Develop the monitoring and detection routines.
5. Test the implementation against representative scenarios.
6. Document accuracy, limitations and known gaps.
7. Improve the implementation as experience and testing identify weaknesses.

Some detection capabilities will be easier to implement than others.

The architecture must accommodate these differences without requiring every detection to use the same monitoring technique.

A detection capability may initially provide limited coverage and be improved later.

Limitations must be documented honestly.

## 4. Monitoring and Observation Architecture

Detection must be independent of monitoring collection.

The general processing sequence is:

1. Monitoring collectors observe system activity.
2. The Monitoring Coordinator receives observations.
3. Observations are normalised into the common internal observation model.
4. Relevant observations are made available to detection routines.
5. Detection routines evaluate the observations against their rules.
6. Matching rules produce detection results.
7. Detection results are evaluated against applicable policies.
8. Relevant results generate structured security events.
9. Events and supporting evidence are recorded.
10. Significant findings are presented through the terminal interface.
11. Where authorised, a response may be initiated.

The detection engine must not depend on a particular monitoring backend.

For example, it should not matter whether a network observation originated from eBPF, Netlink or another supported facility.

### 4.1 Centralised Monitoring Coordination

Monitoring collection and polling should be coordinated centrally rather than independently implemented in every detection routine.

Individual collectors are responsible for obtaining information from their respective monitoring facilities.

The Monitoring Coordinator manages the collection process and provides observations to the rest of the application.

This arrangement avoids unnecessary duplication of polling and allows multiple detection routines to use the same collected information.

Where an individual detection requires a specialised monitoring facility, that requirement should be handled through an appropriate collector or extension to the monitoring architecture.

A detection routine must not silently introduce its own unrelated polling mechanism.

### 4.2 Common Observation Model

Observations from different collectors must be converted into a common internal representation before being processed by detection routines.

The observation model must be generic enough to accommodate information that may be required by future detection capabilities.

Where available, observations should include:

- Observation timestamp.
- Monitoring backend and observation method.
- Observation type.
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
- Relevant file or resource information.
- Observation reliability and attribution information.
- Event-specific or observation-specific attributes.

Not every observation will contain every field.

Missing information must be represented explicitly.

The model must accommodate additional information without requiring fundamental changes whenever a new detection capability is introduced.

### 4.3 Observation Reliability

The detection system must be able to consider the reliability of its input.

Examples include:

- Direct process-level observation.
- Socket information associated with a process through correlation.
- Aggregate network traffic counters.
- Filesystem activity observed through a monitoring facility.
- Network activity with no known process attribution.
- Information inferred from multiple observations.

A detection must not claim a level of certainty greater than the underlying observations support.

## 5. Monitoring Backend Independence

The monitoring architecture must support multiple interchangeable monitoring backends.

Potential backends include:

- eBPF.
- Netlink and INET_DIAG.
- `/proc` process and socket information.
- Netfilter accounting.
- Filesystem monitoring facilities.
- Other suitable Linux monitoring mechanisms identified during development.

The purpose is not to implement every possible backend immediately.

The purpose is to avoid designing WatchTower around one monitoring technology.

If a preferred backend is unavailable, WatchTower should attempt to use another available backend where that alternative can provide useful information.

Fallback must not be represented as equivalent monitoring when it is not.

Each collector must report its capabilities, limitations and observation reliability.

The detection architecture must remain independent of the collector implementation.

## 6. Beta 0.1 Detection Capability

The primary Beta 0.1 detection capability is excessive outbound data transfer.

The initial implementation should concentrate on identifying significant transfers and associating them with processes where possible.

The detection routine should evaluate:

- Transfer volume.
- Transfer direction.
- Transfer duration.
- Transfer rate where available.
- Process identity where available.
- Destination information where available.
- Observation reliability.

The implementation should favour straightforward and testable detection rules rather than attempting to identify every possible form of suspicious network activity.

The architecture must nevertheless accommodate additional detection dimensions, including connection frequency and connection count.

## 7. Transfer Monitoring and Aggregation

### 7.1 Avoiding Double Counting

A connection may be observed repeatedly during its lifetime.

Repeated observations must not be treated as new transfers or added to the total transferred volume without accounting for previously observed data.

The monitoring and detection architecture must maintain sufficient connection and transfer state to calculate cumulative transfer volumes correctly.

Where a collector reports cumulative counters, the system should calculate the difference between successive valid observations.

Where a collector reports incremental measurements, those measurements should be accumulated appropriately.

The architecture must also prevent overlapping observations from multiple collectors from counting the same traffic more than once.

The precise accounting method may differ between monitoring backends and must be documented.

### 7.2 Continuous Monitoring

A transfer must remain under observation while it is active and relevant to an applicable detection policy.

Issuing a warning must not stop monitoring.

If a transfer subsequently reaches an action threshold, the system must be able to recognise that transition and request the configured response.

Detection routines must maintain sufficient state to recognise:

- New activity.
- Continuing activity.
- Threshold warnings.
- Action-level threshold exceedance.
- Significant changes in activity.
- Transfer completion.
- Monitoring interruption or loss of visibility.

### 7.3 Connection Frequency and Count

Detection must not concentrate exclusively on data volume.

An attacker may attempt to avoid transfer-volume thresholds by dividing activity into numerous small transfers.

The architecture must therefore accommodate detection based on:

- Number of connections.
- Connection frequency.
- Repeated connections to the same destination.
- Connections across multiple destinations.
- Short-lived connections.
- Repeated small transfers.
- Unusual connection attempts over a defined observation period.

Detection routines should be able to evaluate activity over configurable time windows.

The initial Beta implementation may prioritise transfer volume, but the observation model and detection architecture must not prevent the later addition of connection-frequency and connection-count detection.

## 8. Protected Resource Detection

WatchTower must support a configurable Protected Resource Catalogue.

The catalogue will define files, directories and file patterns that require special protection.

Possible entries include:

- Individual file paths.
- Directory paths.
- Recursive directory rules.
- File extensions.
- Wildcard patterns.
- Other supported resource-matching rules.

For example, an administrator may configure:

- `/var/lib/mysql/` as a protected directory.
- `*.MYD` as a protected file pattern.
- `*.MYI` as a protected file pattern.
- `*.ibd` as a protected file pattern.

Protected-resource policies must be capable of overriding ordinary transfer-volume thresholds.

A protected resource must not become eligible for transfer simply because its size is below a normal threshold.

### 8.1 Resource Observation and Correlation

Network monitoring alone may not identify which files are being transferred.

Encrypted connections create additional difficulties because the contents of the network traffic may not be visible to WatchTower.

The architecture must therefore allow filesystem observations to be correlated with process and network activity.

For example:

1. A process accesses a protected file.
2. A filesystem monitoring collector records the observation.
3. The process identity and relevant file information are retained.
4. Network monitoring observes subsequent activity associated with that process.
5. A detection routine evaluates the combined observations against the applicable protected-resource policy.

This is an intended detection capability, not a claim that every file transfer can be identified reliably in Beta 0.1.

The technical approach, available monitoring facilities and limitations must be established individually as the capability is developed.

Where reliable correlation is not possible, WatchTower must report the limitation rather than claim that the protected-resource rule is fully enforced.

## 9. Detection Policies and Thresholds

Detection policies must be configurable.

The architecture should support policies at different scopes, including:

- Individual network connections.
- Individual processes.
- Destinations.
- Protected resources.
- Global system-wide activity.

Policies should be capable of applying different thresholds and actions to different scopes.

The policy system must define how conflicting policies are evaluated.

More specific protection requirements must not be silently weakened by broader, less restrictive settings.

### 9.1 Warning Level

The warning level identifies activity that has reached a configured warning threshold.

A warning should:

- Generate an appropriate detection result.
- Record supporting observations.
- Generate a security event where appropriate.
- Notify the operator.
- Continue monitoring the relevant activity.

A warning must not automatically terminate monitoring of the activity.

### 9.2 Action Level

The action level identifies activity that has reached a configured threshold requiring a response.

The detection system should request the response defined by the applicable policy.

Possible responses may include:

- Blocking a network connection.
- Restricting selected network activity.
- Requesting process termination.
- Increasing monitoring intensity.
- Preserving additional evidence.
- Escalating the alert.

Detection and response must remain separate responsibilities.

The detection engine identifies the condition and requests an authorised response. It must not contain the implementation of every response mechanism.

### 9.3 Policy Evaluation

Where multiple policies apply to the same activity, the system must evaluate them consistently.

A restrictive policy must not be bypassed merely because a less restrictive global or process-level threshold has not been reached.

The policy evaluation mechanism must be independently testable.

## 10. Statistical Behaviour Analysis

Statistical behaviour analysis is an important future capability.

WatchTower should collect and retain suitable operational observations from the beginning so that future analysis is possible.

Statistical analysis must support configurable operating modes.

### 10.1 Collecting Only

In this mode, statistical information is collected and retained.

The system may establish baselines and calculate deviations, but statistical findings do not independently trigger protective actions.

This mode is intended to allow administrators to understand normal activity before enabling active statistical detection.

### 10.2 Active

In this mode, statistical analysis evaluates activity against configured baselines and thresholds.

Significant deviations may generate detections and warnings.

The administrator should be able to configure the conditions under which statistical findings escalate.

### 10.3 Panic Mode

The system should support a configurable Panic Mode.

Panic Mode is a more restrictive operating state that may be entered when explicitly configured critical conditions are met.

Possible triggers include:

- Excessive transfer volume.
- Excessive connection frequency.
- Significant deviations from established behaviour.
- Multiple related detection conditions.
- Other configured security conditions.

Possible responses include:

- Increasing monitoring intensity.
- Preserving additional evidence.
- Escalating relevant alerts.
- Restricting selected network activity.
- Applying stricter transfer policies.
- Requiring operator intervention before normal operation resumes.

Panic Mode must have an auditable reason for activation and a defined method of recovery.

Statistical analysis must supplement mandatory security rules and must never override them.

### 10.4 Watchdog

The intended division of responsibility is:

- WatchTower performs local detection and basic statistical checks.
- Watchdog performs more sophisticated historical, statistical and cross-installation analysis.

A separate Statistical Behaviour Monitoring document will define this area in greater detail.

## 11. Detection Results and Severity

Detection results must be separate from raw observations.

A detection result should contain sufficient information to explain:

- Which detection routine was triggered.
- Which detection rule was evaluated.
- What activity caused it.
- When it occurred.
- Which process was involved, if known.
- Which destination was involved, if known.
- The observed transfer volume or connection activity.
- The threshold or condition that was reached.
- The reliability and limitations of the supporting observations.
- Whether a warning or action condition was reached.

Event severity should reflect the significance of the finding and the strength of the supporting evidence.

A threshold being exceeded does not automatically establish a critical security incident.

Severity and response policy must remain distinguishable. An event's severity does not, by itself, authorise a particular response.

## 12. Event Generation and Deduplication

Detection routines must use the central event management mechanism.

They must not implement independent event storage or terminal presentation mechanisms.

The system must avoid generating excessive duplicate events for a single continuing activity.

For example, a transfer that remains above a threshold should not necessarily generate a new alert for every subsequent observation.

The detection design should distinguish between:

- Initial threshold exceedance.
- Continued activity.
- Further significant increases.
- Transfer completion.
- Recovery or return to normal activity, where applicable.
- Escalation from warning level to action level.

The implementation should retain sufficient information to associate related detections with the same underlying activity.

Event aggregation must not discard important evidence or conceal significant changes in behaviour.

## 13. Monitoring Failure and Reduced Visibility

Detection depends on the quality and availability of monitoring observations.

If a monitoring backend fails, becomes unavailable or loses a capability, the detection system must not continue to imply that it has complete visibility.

The Monitoring Coordinator must communicate changes in monitoring capability.

The detection system must account for:

- Missing observations.
- Incomplete process attribution.
- Reduced monitoring frequency.
- Backend changes.
- Monitoring interruptions.
- Potential gaps in transfer accounting.
- Loss of filesystem visibility.
- Loss of connection or process correlation.

A reduction in monitoring capability should produce an appropriate system or security event.

WatchTower must distinguish between an absence of suspicious activity and an inability to observe activity.

## 14. Evidence and Explainability

Every significant detection should be supported by recorded observations.

An operator should be able to understand why WatchTower raised an alert.

Evidence should include the relevant observations, detection routine, rule, threshold, process context and monitoring source where available.

Detection decisions should be reproducible from retained information where practical.

The terminal interface must present meaningful explanations rather than simply reporting that an alert has occurred.

Detection logic must not hide the underlying evidence or prevent an operator from examining it.

## 15. Future Detection Capabilities

The detection architecture should allow future capabilities to be added without fundamentally changing the monitoring pipeline.

Potential future detection areas include:

- Unusual process behaviour.
- Unexpected network destinations.
- Unusual transfer patterns.
- Excessive connection frequency.
- Excessive connection counts.
- Access to protected resources.
- Suspicious process relationships.
- Monitoring interference.
- Attempts to disable or weaken security mechanisms.
- Unexpected changes to system security settings.
- Statistical deviations from established behaviour.
- Coordinated activity across multiple installations.

These are future capabilities and must not be represented as implemented in Beta 0.1.

## 16. Testing Requirements

Detection routines must be independently testable.

The architecture must make it possible to test individual detection capabilities without requiring the entire application to be running.

Tests should cover:

- Transfers below configured thresholds.
- Transfers exceeding configured thresholds.
- Transfers approaching thresholds.
- Multiple simultaneous transfers.
- Repeated observations of the same transfer.
- Correct cumulative transfer accounting.
- Overlapping observations from multiple collectors.
- Excessive connection counts.
- Excessive connection frequency.
- Transfers with incomplete process attribution.
- Transfers with unavailable destination information.
- Protected resource matching.
- Policy conflicts and threshold precedence.
- Warning and action escalation.
- Statistical collecting-only and active modes.
- Panic Mode activation and recovery.
- Monitoring backend failure and fallback.
- Monitoring interruptions and missing observations.
- Correct event generation.
- Duplicate event prevention.
- Evidence recording and retrieval.

The MySQL export/download scenario must be used as a principal end-to-end detection test.

Testing must distinguish local export creation from the subsequent network transfer.

## 17. Development Workflow and Maintainability

Detection capabilities will be developed individually and incrementally.

The architecture must make it straightforward to add a new detection without requiring unnecessary changes to existing detection routines.

Each detection should have:

- A clearly defined purpose.
- A descriptive implementation name.
- A documented information requirement.
- Clearly defined inputs and outputs.
- Its own focused routines.
- Appropriate tests.
- Documented limitations.
- Associated event definitions where required.

Shared functionality should be provided through common modules rather than copied into individual detection implementations.

All detection code must conform to the project's coding standards.

Functions, methods, variables and types must use descriptive names. Control flow must be explicit and readable. Large, complicated routines should be divided into smaller functions with clear responsibilities.

Code that is difficult to understand or maintain must be revised rather than accepted simply because it appears to work.

Temporary exceptions must be isolated, documented and tracked for correction.

The objective is to ensure that WatchTower becomes more robust as detection capabilities are added, rather than becoming increasingly difficult to maintain.

## 18. Document Governance

This document defines the intended detection architecture and behaviour for WatchTower.

It may be revised as implementation and testing reveal technical limitations or improvements.

Changes must be reviewed and documented.

The approved version should be committed to the project repository before implementation relies on it as an authoritative design.

Implementation discoveries may justify further revisions. Actual capabilities and limitations must always be documented honestly.

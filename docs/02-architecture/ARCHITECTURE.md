
# WatchTower — System Architecture

**Document:** ARCHITECTURE.md  
**Version:** 0.2  
**Status:** Draft — Under Review  
**Project:** WatchTower  
**Primary Language:** Go  
**Target Platform:** Linux

---

## 1. Purpose

This document defines the high-level software architecture of WatchTower.

It describes the major components, their responsibilities, how information moves through the system, and the boundaries between monitoring, detection, event handling, statistical analysis, presentation and external integrations.

The architecture is intended to:

- Keep the monitoring and detection engine independent of the user interface.
- Allow the user interface to be replaced or extended.
- Provide a consistent internal event model.
- Support future integration with WatchGhost and Watchdog.
- Allow machine-learning applications and other external consumers to receive structured information.
- Support local statistical monitoring and more advanced remote statistical analysis.
- Allow the initial implementation to remain small enough to develop and test incrementally.
- Avoid unnecessary dependencies on particular Linux distributions or system services.

This document describes the intended architecture. It does not mean every component must be implemented in the first release.

## 2. Architectural Principles

The following principles guide the design.

### 2.1 Separation of Responsibilities

Monitoring, detection, statistical analysis, event processing, evidence recording, presentation and external communication should have clearly defined responsibilities.

A component should not take on responsibilities that belong to another component.

### 2.2 Independent Monitoring Engine

The monitoring engine must not depend on the terminal UI.

It should be possible to run the engine with a different UI, an external consumer, or eventually without an interactive presentation layer.

### 2.3 Replaceable User Interface

The user interface must be replaceable without rewriting the monitoring or detection engine.

The default terminal UI is the initial implementation, but alternative interfaces should be encouraged.

Community contributors should be able to develop alternative UIs and share them through the Git repository without needing to modify the security monitoring logic.

### 2.4 Structured Internal Data

Internal Go data structures should favour:

- Readability.
- Strong typing.
- Ease of development.
- Maintainability.
- Clear interfaces between packages.

The internal structures are implementation details. They are not required to match an external data format.

### 2.5 Explicit External Data Boundaries

Information exposed to Watchdog, machine-learning applications or other external consumers must cross a defined external data boundary.

JSON will be used for these external data exchanges.

The internal implementation remains independent of that format.

### 2.6 Honest Capability Reporting

WatchTower must identify and report limitations in its monitoring capabilities.

It must not imply that it is monitoring something when the required permissions, kernel facilities or system information are unavailable.

### 2.7 Incremental Development

The architecture must support a small initial implementation, with additional capabilities introduced as separately testable components.

The first implementation should not require WatchGhost or Watchdog.

### 2.8 Statistical Analysis Supplements Security Rules

Statistical analysis should improve the ability to recognise unusual activity, but it must never override mandatory security requirements or weaken fixed security rules.

Statistical results are evidence for assessment, not proof of an attack.

## 3. Main System Components

The wider WatchTower project consists of three principal components.

### 3.1 WatchTower — Sentinel

WatchTower is the primary monitoring and detection application.

Its responsibilities include:

- Discovering available system and network information.
- Monitoring activity.
- Measuring data transfers.
- Collecting and retaining operational statistics.
- Evaluating observed activity against defined policies.
- Identifying suspicious or excessive activity.
- Applying straightforward local statistical checks.
- Producing structured security and statistical events.
- Recording evidence.
- Providing information to the user interface.
- Exposing approved information to external consumers.

WatchTower must operate independently.

It must remain a useful security monitoring product without WatchGhost or Watchdog.

### 3.2 WatchGhost — Guardian

WatchGhost is an independent local monitoring component.

Its intended responsibilities include:

- Monitoring WatchTower availability.
- Monitoring WatchTower's integrity.
- Checking executable and configuration integrity.
- Monitoring event registry integrity.
- Detecting unexpected changes.
- Identifying missing heartbeats.
- Reporting suspected interference with WatchTower.

WatchGhost must not rely entirely on WatchTower to tell it whether WatchTower is functioning correctly.

WatchGhost is not required for the initial WatchTower standalone release.

### 3.3 Watchdog — Remote Overseer

Watchdog is the optional remote monitoring and advanced analysis component.

Its intended responsibilities include:

- Monitoring multiple WatchTower installations.
- Receiving health and status information.
- Detecting missing or unexpected heartbeats.
- Identifying unexpected system disappearance or reboot.
- Receiving relevant security and statistical events.
- Preserving remote evidence where appropriate.
- Performing more sophisticated statistical analysis.
- Developing longer-term behavioural baselines.
- Comparing activity across multiple installations.
- Identifying coordinated or distributed suspicious activity.
- Correlating observations that may appear insignificant when considered individually.
- Providing an additional layer of independent assurance.

Watchdog should be developed as a separately evolvable component.

Its advanced capabilities must not become dependencies that prevent WatchTower from operating independently.

### 3.4 Local Detection and Centralised Analysis

The division of responsibility between WatchTower and Watchdog is deliberate.

**WatchTower observes and detects locally. Watchdog analyses, correlates and provides wider intelligence.**

WatchTower should detect obvious suspicious activity using direct observations, established thresholds and straightforward statistical checks.

Watchdog should provide more sophisticated analysis using deeper historical information and observations from multiple installations.

WatchTower must not be deliberately restricted to make Watchdog appear necessary. Watchdog is an enhancement that provides additional protection and intelligence.

## 4. WatchTower Internal Architecture

WatchTower should be organised around the following logical components.

### 4.1 System Discovery

Responsible for identifying available system information and monitoring capabilities.

Examples include:

- Operating system information.
- Kernel information.
- Network interfaces.
- Network connections.
- Running processes, where accessible.
- Available monitoring facilities.
- Relevant permissions and access limitations.

Discovery should report what is available rather than assume every Linux system provides the same facilities.

### 4.2 Monitoring Engine

Responsible for collecting observations from the operating system.

Monitoring adapters should be independent where practical.

Examples of potential monitoring sources include:

- Linux socket information.
- Network interface statistics.
- Process information.
- Filesystem activity.
- System service information.
- Kernel event facilities.

The initial implementation should concentrate on the monitoring sources needed for data transfer detection.

### 4.3 Detection Engine

Responsible for evaluating observations and identifying activity that meets defined detection conditions.

The detection engine should not be responsible for presenting information to the user.

It should produce structured results that can be processed by the event system.

Detection rules should be independently testable.

### 4.4 Policy and Configuration

Responsible for defining the operational boundaries and thresholds used by WatchTower.

Examples include:

- Data transfer thresholds.
- Monitoring intervals.
- Detection sensitivity.
- Protected resource definitions.
- Alert severity.
- Statistical deviation thresholds.
- Response policies.

Configuration must not be allowed to weaken mandatory security requirements or disable mandatory core events.

### 4.5 Event Management

Responsible for accepting, validating, managing and distributing structured events.

Monitoring and detection components should submit events to this component rather than communicating directly with individual output destinations.

The event system should provide a consistent internal representation for events regardless of their original source.

Events should include sufficient structured information to support later investigation and statistical analysis.

### 4.6 Evidence Recording and Historical Data

Responsible for preserving relevant information about detected activity and retaining useful operational observations.

This includes:

- Security events.
- Statistical events.
- Relevant monitoring observations.
- Transfer measurements.
- Historical activity summaries.
- References to supporting evidence.

Data should be timestamped and associated with the relevant event or incident where possible.

Evidence recording should be separated from the presentation layer.

The design should consider integrity, retention, access control and detection of unauthorised deletion or modification.

Historical data should be retained in a form that supports later analysis by WatchTower and, where authorised, Watchdog.

### 4.7 Output and Dispatch

A central dispatch mechanism should distribute information to the appropriate destinations.

Potential destinations include:

- Terminal UI.
- Persistent event and evidence storage.
- Local external consumers.
- Watchdog in a future release.

Monitoring and detection components should not need to know how an event is displayed or where it is ultimately delivered.

The dispatcher should use clearly defined interfaces so destinations can be added or replaced without modifying the detection engine.

### 4.8 Local Statistical Monitoring

WatchTower should collect and retain operational measurements that describe activity on the local system.

It should use these measurements to identify obvious deviations from established local behaviour.

Examples include:

- Unusually high outbound data transfers.
- Unusually low network activity.
- Unexpected changes in connection counts.
- Significant changes in normal service activity.
- Activity outside expected operational periods, where known.

Local statistical monitoring should provide useful immediate alerts without requiring sophisticated statistical infrastructure.

Statistical observations and deviations should be represented as structured events.

WatchTower should preserve sufficient historical information to support more advanced analysis by Watchdog.

The statistical component must not automatically learn suspicious behaviour as normal. Baseline updates should be controlled and auditable.

## 5. User Interface Architecture

### 5.1 Default Terminal UI

The initial WatchTower release will provide an interactive terminal interface.

It should provide useful live representations of:

- Monitoring status.
- Network activity.
- Data transfer measurements.
- Detection activity.
- Statistical observations and deviations.
- Security alerts.
- Event details.
- Monitoring capabilities and limitations.

The terminal interface is not simply a log viewer. It is the primary interactive interface for the initial release.

### 5.2 UI Independence

The UI must not contain:

- Network monitoring logic.
- Data transfer calculations.
- Detection rules.
- Statistical analysis or baseline management.
- Security policy decisions.
- Event classification logic.

These responsibilities belong to the appropriate internal components.

The UI receives structured information and presents it.

### 5.3 Replaceability and Community Contributions

The UI should communicate with the rest of WatchTower through a clearly defined interface.

The architecture should allow alternative implementations without requiring changes to the monitoring engine.

The initial UI may be compiled into the main WatchTower executable. Replaceability does not require a separate executable or runtime plugin system.

The project should encourage community contributions that provide:

- Alternative terminal interfaces.
- Different visual layouts.
- Accessibility improvements.
- Different presentation styles.
- Other suitable user-interface implementations.

Any alternative UI must use the same underlying security decisions and event information. A replacement UI must not be able to weaken monitoring requirements or alter mandatory security behaviour.

### 5.4 Control Authority

For Beta 0.1, the terminal UI is the only interface authorised to issue WatchTower control commands.

External consumers may receive information but must remain read-only.

A future control API would require a separately designed authentication and authorisation model.

## 6. Internal Data Model

WatchTower should use native, strongly typed Go data structures internally.

The purpose is to make the code straightforward to understand, develop, test and maintain.

Examples include:

- Typed event structures.
- Typed severity values.
- Network address structures.
- Transfer counters.
- Statistical measurements.
- Timestamps.
- Monitoring capability descriptions.
- Detection results.
- Evidence references.

Internal structures should avoid unnecessary use of loosely typed maps or JSON strings.

A shared internal model should provide common definitions where multiple packages need to exchange the same information.

The model should remain an implementation detail. Changes to internal Go structures should not automatically require changes to external consumers.

## 7. External Integration and JSON

External integrations must be separated from the internal implementation.

Information exchanged with Watchdog, machine-learning applications or other external consumers should be converted into defined JSON representations.

This provides a stable and understandable integration boundary.

The architecture should support:

- Defined external event representations.
- Explicit schema versions.
- Validation of incoming data where applicable.
- Compatibility management.
- Structured statistical observations.
- Clear separation between internal and external data models.

The exact communication mechanism is intentionally not specified in this document.

It will be defined in a later integration design.

External consumers must not be granted control authority simply because they can receive WatchTower events.

## 8. Event Registry

WatchTower will use a JSON event registry to maintain the wider catalogue of event definitions.

The registry will describe event types, meanings, versions, severity guidance and associated metadata.

However, the minimum mandatory core-event set will be compiled directly into the Go application.

This provides two levels of event definition:

1. A compiled core set containing mandatory events and their required meanings.
2. A JSON registry containing the broader event catalogue and supported extensions.

The JSON registry must not be able to remove, redefine or weaken mandatory core events.

Statistical observations, deviations and baseline changes should have appropriate event definitions in the wider catalogue.

WatchGhost must independently monitor the registry's integrity, version and digest.

The detailed event definitions, schema and registry format will be documented separately.

## 9. Linux Integration

WatchTower is intended to support a broad range of Linux environments.

It should not depend on a particular:

- Linux distribution.
- Desktop environment.
- Init system.
- Firewall.
- Web server.
- Database server.
- Network manager.

Where possible, operating-system-specific functionality should be isolated behind monitoring adapters.

The application should detect available facilities and report any limitations.

Different system profiles may eventually influence which monitoring capabilities are enabled, but the underlying product should remain the same.

## 10. Security Boundaries

The architecture must recognise that WatchTower operates within the operating system it is monitoring.

Consequently, it cannot independently guarantee its own integrity against an attacker with unrestricted control of the kernel or root privileges.

The architecture should support multiple independent layers of assurance.

These include:

- WatchTower's own integrity checks.
- WatchGhost's independent local monitoring.
- Watchdog's optional remote monitoring.
- Signed release information.
- Registry and configuration integrity verification.
- Protected evidence recording.

No single component should be able to declare the entire WatchTower installation trustworthy.

A detailed treatment of threats, trust boundaries and security controls will be provided in the Threat Model and Security Design documents.

## 11. Watchdog Statistical Analysis and Cross-Installation Correlation

Watchdog should provide a more sophisticated level of statistical analysis than the straightforward local analysis performed by WatchTower.

Its responsibilities should include:

- Developing longer-term behavioural baselines.
- Examining historical activity over extended periods.
- Comparing activity across similar installations.
- Identifying unusual patterns across multiple machines.
- Recognising gradual behavioural changes.
- Correlating related events across independent installations.
- Identifying potential coordinated or distributed attacks.

### 11.1 Cross-Installation Threat Correlation

A fundamental Watchdog capability should be the ability to identify patterns that may not appear significant when individual observations are considered in isolation.

**A threat that appears insignificant in isolation may become critical when correlated across independent installations.**

For example:

- One WatchTower installation observes an unusual access pattern.
- Another installation independently observes similar behaviour.
- A third installation records related network activity.
- Watchdog correlates the observations and identifies a possible coordinated threat.

The combined evidence may justify a significantly higher threat assessment than any individual observation.

This is particularly valuable where attackers are testing multiple machines, probing for vulnerabilities or attempting to exploit similar weaknesses across different environments.

### 11.2 Correlation and Confidence

Watchdog must consider the quality and independence of observations.

Repeated events do not automatically prove successful exploitation.

The analysis should distinguish between:

- Repeated probing or attack attempts.
- Similar suspicious behaviour across installations.
- Evidence of successful exploitation.
- Evidence suggesting coordinated compromise.

It should consider whether installations share software, configurations, infrastructure or other characteristics that could explain similar observations.

Threat assessments should reflect the strength of the combined evidence rather than simply counting matching events.

### 11.3 Fleet-Wide Early Warning

Cross-installation correlation should eventually allow Watchdog to identify emerging attack patterns before individual installations experience an obvious compromise.

This makes the wider WatchTower deployment a collective early-warning system.

Watchdog should be capable of identifying suspicious patterns without requiring every individual WatchTower installation to recognise the wider threat independently.

## 12. Beta 0.1 Architecture Priorities

The first implementation should establish a working vertical slice.

Its primary capability is excessive outbound data transfer detection.

The initial architecture should therefore provide:

1. System and network discovery.
2. Network activity monitoring.
3. Data transfer measurement.
4. Detection of excessive outbound transfers.
5. Collection and retention of basic operational measurements.
6. Straightforward local statistical checks where practical.
7. Structured internal security and statistical events.
8. Central event dispatch.
9. Basic evidence recording.
10. An interactive terminal UI.
11. Honest reporting of monitoring capabilities and limitations.

A MySQL database export and subsequent download or transfer will be an important test scenario.

The first release must operate without WatchGhost or Watchdog.

It will not include a machine-readable JSON command-line output mode. JSON remains the intended format for future external integrations, not a requirement for the initial terminal interface.

Sophisticated statistical analysis and cross-installation correlation are not Beta 0.1 implementation requirements.

However, the initial data collection and event design should avoid preventing these capabilities from being developed later.

## 13. Future Architectural Extensions

The architecture should leave room for future development without requiring these capabilities in the initial release.

Potential extensions include:

- WatchGhost integration.
- Watchdog remote monitoring.
- External JSON event interfaces.
- Alternative user interfaces.
- Additional monitoring adapters.
- Additional detection engines.
- Advanced statistical analysis.
- Cross-installation threat correlation.
- Protected resource monitoring.
- Database activity monitoring.
- Advanced incident correlation.
- Machine-learning-assisted detection.
- More advanced response and containment capabilities.

Future extensions must preserve the project's central security principles and must not weaken mandatory core behaviour.

## 14. Architecture Governance

Architectural changes should be deliberate and documented.

Changes that affect component responsibilities, security boundaries, external interfaces or event compatibility should be reviewed before implementation.

The architecture is a living document. It may evolve as implementation and testing reveal better approaches.

However, implementation convenience alone must not justify weakening security requirements or removing established architectural boundaries.

The Git repository is the authoritative home for approved project documentation and architecture decisions.

---

**End of Draft 0.2**

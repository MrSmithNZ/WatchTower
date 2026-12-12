# WatchTower — Threat Model

**Document:** THREAT_MODEL.md  
**Version:** 1.2  
**Status:** Draft — Under Review  
**Project:** WatchTower  
**Primary Platform:** Linux

---

## 1. Purpose

This document identifies the threats, attack scenarios, vulnerabilities and trust assumptions relevant to the WatchTower project.

Its purpose is to establish what WatchTower must be designed to withstand, what it should be capable of detecting, and where its limitations exist.

The threat model covers the wider WatchTower ecosystem:

- WatchTower — Sentinel.
- WatchGhost — Guardian.
- Watchdog — Remote Overseer.
- External integrations.
- Event and evidence storage.
- Configuration and event registries.
- Monitoring and detection mechanisms.
- Statistical analysis and machine-learning extensions.

This document is deliberately broader than the requirements of Beta 0.1.

It is intended to act as a long-term security reference for the project. Not every threat described here will be addressed in the first implementation.

The initial development priority remains a working, testable WatchTower implementation focused on excessive data transfer detection.

The threat model should be revisited as the project develops and as practical testing reveals additional weaknesses.

## 2. Security Philosophy

WatchTower is designed around the principle:

**Watch what happens, not just how they got in.**

The system should focus on identifying activity that falls outside expected operational boundaries.

It must not assume that activity is legitimate simply because it originates from:

- An authorised user.
- A legitimate process.
- A valid account.
- An approved service.
- A trusted application.
- A recognised network connection.

A compromised account or legitimate application may still be used to perform malicious activity.

WatchTower should therefore concentrate on observing behaviour and identifying deviations from expected operational activity.

### 2.1 Primary Security Objectives

The primary security objectives are:

1. Detect suspicious activity.
2. Detect excessive or unexpected data transfers.
3. Identify attempts to access protected resources.
4. Preserve evidence of suspicious activity.
5. Detect interference with the monitoring system.
6. Make the loss of monitoring visibility detectable.
7. Identify unexpected changes to security configuration.
8. Support investigation and incident analysis.
9. Limit the damage caused by a compromise where possible.
10. Provide independent assurance through WatchGhost and Watchdog.

### 2.2 Security Is Not a Guarantee

WatchTower cannot guarantee that a system will not be compromised.

It cannot reliably defend itself against every possible attack, particularly where an attacker has unrestricted control of the kernel, root privileges or the underlying hardware.

Its purpose is to improve visibility, identify suspicious behaviour, preserve evidence and provide opportunities to respond before damage becomes extensive.

The objective is not simply to detect a breach. It is to limit the damage, preserve the evidence and make disabling the security system itself detectable.

## 3. Scope

The threat model considers the following environments:

- Linux servers.
- Web servers.
- Database servers.
- Developer workstations.
- Desktop and laptop systems.
- Virtual machines.
- Cloud-hosted Linux systems.
- Small Linux devices.
- Restricted hosting environments.
- Multiple installations monitored by Watchdog.

The model considers both standalone WatchTower installations and installations using WatchGhost and Watchdog.

It also considers future statistical analysis and machine-learning integration, even though these are not Beta 0.1 implementation requirements.

## 4. Assets Requiring Protection

The following assets are important to the security of the system.

### 4.1 Protected Operational Data

Examples include:

- Customer records.
- Database contents.
- Application data.
- Configuration files.
- Business information.
- Credentials and authentication material.
- Personal or confidential information.

The primary concern is unauthorised access, modification or extraction.

### 4.2 Monitoring Integrity

The ability of WatchTower to observe the system must be protected.

Threats include:

- Stopping monitoring.
- Disabling monitoring adapters.
- Manipulating observations.
- Hiding processes or connections.
- Preventing events from being generated.
- Preventing events from being delivered.

A system that continues running but silently loses monitoring capability must not be treated as fully operational.

### 4.3 Event Registry

The event registry defines the wider catalogue of recognised events.

Its integrity is important because an attacker who can modify event definitions may be able to weaken detection or alter how events are interpreted.

### 4.4 Configuration

Configuration defines operational boundaries, thresholds and monitoring behaviour.

Unauthorised changes could:

- Increase alert thresholds.
- Disable monitoring.
- Exclude important processes.
- Change protected resources.
- Suppress notifications.
- Alter evidence retention.

### 4.5 Security Events and Evidence

Recorded events and evidence are important for detecting, investigating and understanding incidents.

They must be protected against:

- Modification.
- Deletion.
- Fabrication.
- Reordering.
- Suppression.
- Unauthorised disclosure.

### 4.6 Component Integrity

The integrity of the following components must be considered:

- WatchTower executable.
- WatchGhost executable.
- Watchdog software.
- Supporting configuration.
- Event registry.
- Release manifests.
- Integration interfaces.
- Security-related dependencies.

### 4.7 Historical and Statistical Data

Historical measurements may be used to establish normal behaviour.

An attacker who can manipulate these measurements could influence future statistical decisions.

This makes historical data an important security asset, not merely application telemetry.

### 4.8 External Integration Data

Data exchanged with Watchdog or machine-learning applications must be protected against manipulation, impersonation, replay and unauthorised disclosure.

## 5. Threat Actors

The design should consider the following potential threat actors.

### 5.1 External Attacker

An attacker operating over a network who may attempt to:

- Exploit a vulnerable service.
- Gain access to a system.
- Extract information.
- Establish persistence.
- Disrupt monitoring.
- Move between systems.

The attacker may have no initial credentials or legitimate access.

### 5.2 Compromised Legitimate Account

An attacker using stolen or otherwise compromised credentials.

The account may have legitimate permissions and may be used through normal applications and services.

This is particularly important because the activity may initially appear legitimate.

### 5.3 Malicious or Compromised Insider

An authorised person deliberately misusing their access.

The threat may involve:

- Unauthorised data extraction.
- Misuse of administrative privileges.
- Modification of security configuration.
- Deletion of evidence.
- Deliberate disruption of services.

### 5.4 Compromised Application or Service

A legitimate application or service that has been compromised.

The attacker may use the application's existing permissions to access data or communicate externally.

### 5.5 Privileged Attacker

An attacker with elevated privileges, including root access.

This actor may attempt to:

- Stop WatchTower.
- Modify its executable.
- Change its configuration.
- Interfere with monitoring.
- Delete evidence.
- Manipulate operating-system observations.

This is one of the most difficult threat classes for a local monitoring application.

### 5.6 Supply Chain Attacker

An attacker who compromises a dependency, build environment, release process, package repository or distribution channel.

The objective may be to introduce malicious functionality before WatchTower is installed or updated.

### 5.7 Automated and Distributed Attacker

An attacker using automated tools or multiple systems to probe, exploit or extract information from multiple installations.

This actor is particularly relevant to Watchdog's cross-installation threat correlation capabilities.

## 6. Trust Boundaries

The system must recognise that different components and information sources have different levels of trust.

### 6.1 Operating System Boundary

WatchTower obtains much of its information from the operating system.

It must recognise that operating-system information may become unreliable if the kernel or underlying system is compromised.

### 6.2 WatchTower Boundary

WatchTower must not assume that its own continued execution proves its integrity.

Its executable, configuration, registry and monitoring capabilities must be subject to independent verification where possible.

### 6.3 WatchGhost Boundary

WatchGhost provides an additional local monitoring layer.

It should independently observe WatchTower's availability and integrity.

It must not simply accept WatchTower's own claims about its health.

However, WatchGhost shares the underlying operating system and therefore cannot guarantee protection against unrestricted kernel compromise.

### 6.4 Watchdog Boundary

Watchdog provides a remote trust boundary.

Its location outside the monitored machine provides additional assurance because a compromised local system cannot necessarily manipulate the remote component.

Watchdog must still verify incoming information and must not assume that a remote installation is trustworthy merely because it can communicate.

### 6.5 External Application Boundary

Machine-learning applications and other integrations must be treated as external consumers.

They should receive explicitly defined JSON representations.

They must not automatically receive authority to modify security policy, disable mandatory events or control WatchTower.

### 6.6 Human Administration Boundary

Administrative users must be treated as potentially fallible or compromised.

Administrative access should not silently bypass security requirements or erase evidence of important changes.

## 7. Core Security Principles

The following principles apply throughout the system.

### 7.1 No Single Component Can Declare the Entire Installation Trustworthy

WatchTower, WatchGhost and Watchdog should provide independent observations.

No individual component should be able to unilaterally declare the complete installation secure.

### 7.2 Mandatory Security Requirements Cannot Be Weakened by Configuration

The minimum mandatory core-event set must be compiled into Go.

The JSON event registry may extend the catalogue but must not remove or redefine mandatory security requirements.

### 7.3 Monitoring Failure Must Be Visible

A failure to monitor must not be mistaken for an absence of suspicious activity.

WatchTower should report monitoring gaps, unavailable facilities and unexpected interruptions.

### 7.4 Evidence Should Be Preserved Independently Where Possible

Evidence should not exist solely in a location that the component being monitored can freely modify.

Remote evidence preservation through Watchdog provides an additional layer of protection.

### 7.5 Statistical Analysis Must Supplement Mandatory Security Rules

Statistical analysis may increase the severity of an assessment or identify previously unrecognised patterns.

It must not override mandatory security rules or make prohibited activity acceptable merely because it appears statistically normal.

### 7.6 Degraded Operation Must Be Reported Honestly

Where a component or monitoring facility is unavailable, WatchTower must identify the resulting loss of capability.

It must not report a normal security state when it cannot provide the expected level of monitoring.

## 8. Threat Scenarios

The following scenarios are intended to guide security design and future testing.

They are not all Beta 0.1 implementation requirements.

### 8.1 Data Extraction and Exfiltration

**TH-001 — Excessive Outbound Data Transfer**

An attacker extracts a large quantity of confidential information through a legitimate or compromised application.

Potential indicators:

- Unusual outbound transfer volume.
- Unexpected transfer rates.
- Significant changes in network activity.
- Transfers outside expected operating periods.
- Unusual combinations of processes and destinations.

**TH-002 — Slow Data Extraction**

An attacker extracts information slowly to remain below fixed transfer thresholds.

Potential indicators:

- Repeated smaller transfers.
- Persistent deviations from historical behaviour.
- Unusual aggregate transfer volume over longer periods.
- Changes in normal application communication patterns.

**TH-003 — Distributed Data Extraction**

An attacker extracts information through several connections, processes, destinations or services.

Individual transfers may appear harmless.

The system should eventually consider aggregate activity rather than evaluating every connection independently.

**TH-004 — Database Export and Extraction**

An attacker obtains a database export and subsequently transfers the information elsewhere.

The monitoring design should distinguish between creating a local export and transferring that export externally.

The MySQL export/download scenario is an important test case for this threat.

**TH-005 — Encrypted Data Exfiltration**

An attacker uses encrypted connections to extract information.

The monitoring system may not be able to inspect the contents of the communication.

Detection should therefore consider observable characteristics such as volume, direction, timing, destination and process attribution where available.

**TH-006 — Unusual Low-Volume Extraction**

An attacker extracts information in small amounts over an extended period.

This may evade short monitoring windows.

Historical measurements and longer-term analysis should eventually help identify this behaviour.

### 8.2 Monitoring Interference

**TH-007 — WatchTower Termination**

An attacker attempts to stop WatchTower to prevent further monitoring.

The system should make unexpected termination detectable through independent monitoring where available.

**TH-008 — WatchTower Monitoring Disabled**

An attacker leaves the application running but disables one or more monitoring facilities.

The application must distinguish between being operational and providing its expected monitoring coverage.

**TH-009 — Monitoring Blind Spot**

An attacker creates conditions that prevent WatchTower from observing relevant activity.

Examples include unavailable permissions, unsupported monitoring facilities or manipulated operating-system information.

The system should report known monitoring gaps.

**TH-010 — WatchGhost Interference**

An attacker attempts to stop or manipulate WatchGhost.

The absence of WatchGhost monitoring should be detectable by Watchdog where available.

**TH-011 — Watchdog Disconnection**

An attacker interferes with communication between WatchTower installations and Watchdog.

Watchdog should detect unexpected loss of communication and distinguish it from known maintenance or network outages where possible.

**TH-012 — False Health Reporting**

An attacker causes a component to report healthy operation despite degraded or compromised functionality.

Health reports must be supported by independent observations where possible.

### 8.3 Executable and Configuration Integrity

**TH-013 — Executable Replacement**

An attacker replaces a WatchTower, WatchGhost or Watchdog executable with a modified version.

Integrity verification should detect unexpected executable changes.

**TH-014 — Configuration Tampering**

An attacker changes monitoring configuration to weaken detection.

Examples include:

- Increasing transfer thresholds.
- Disabling monitoring.
- Excluding important processes.
- Changing protected resource definitions.
- Suppressing alerts.

Important configuration changes should be detected and recorded.

**TH-015 — Event Registry Tampering**

An attacker modifies the JSON event registry to remove or alter event definitions.

The registry's version, integrity and digest should be independently monitored.

Mandatory core events must remain protected by compiled definitions.

**TH-016 — Registry Rollback**

An attacker replaces the current event registry with an older, valid but vulnerable version.

Version and rollback protection should prevent an older registry from being accepted without an authorised recovery procedure.

**TH-017 — Release Manifest Manipulation**

An attacker modifies release information to make a malicious component appear legitimate.

Release manifests should be digitally signed and verified against trusted public keys.

### 8.4 Event and Evidence Manipulation

**TH-018 — Event Suppression**

An attacker prevents suspicious events from reaching the event management system.

Monitoring and event-delivery failures should be identifiable.

**TH-019 — Event Fabrication**

An attacker inserts false events to conceal malicious activity or create confusion.

Event sources, timestamps and integrity information should be recorded where practical.

**TH-020 — Evidence Deletion**

An attacker deletes recorded evidence to prevent investigation.

Unexpected deletion should be detected where possible, and remote evidence preservation should be considered.

**TH-021 — Evidence Modification**

An attacker changes historical records to conceal activity or create a false incident history.

Evidence integrity mechanisms should make unauthorised changes detectable.

**TH-022 — Timestamp Manipulation**

An attacker changes the system clock or manipulates timestamps to make event correlation unreliable.

The system should distinguish observation time from recorded event time where possible.

Clock changes and time synchronisation problems should be recorded.

**TH-023 — Evidence Storage Exhaustion**

An attacker generates excessive events or activity to exhaust available storage.

The system should monitor storage capacity and report when evidence recording becomes degraded.

Retention and storage limits must be designed to avoid allowing event floods to disable monitoring.

### 8.5 Process and Application Abuse

**TH-024 — Legitimate Process Misuse**

An attacker uses a legitimate process to perform malicious actions.

The process name alone must not be considered proof of legitimate behaviour.

**TH-025 — Compromised Service**

An attacker gains control of an authorised service and uses its permissions to access protected information.

Monitoring should consider behaviour rather than relying solely on service identity.

**TH-026 — Credential Abuse**

An attacker uses valid credentials to access resources and transfer information.

Successful authentication must not automatically make subsequent activity trustworthy.

**TH-027 — Process Attribution Evasion**

An attacker uses mechanisms that make it difficult to identify the process responsible for network activity.

The system should report uncertainty rather than invent attribution.

**TH-028 — Short-Lived Activity**

An attacker uses short-lived processes or connections that may begin and end between monitoring intervals.

Monitoring mechanisms should document their sampling limitations and consider more event-driven collection methods in future development.

### 8.6 Privilege and Operating-System Compromise

**TH-029 — Root-Level Compromise**

An attacker obtains unrestricted root privileges.

The attacker may modify files, stop processes and interfere with local monitoring.

WatchTower and WatchGhost cannot guarantee their integrity against this level of compromise when they rely entirely on the same operating system.

Watchdog provides an important independent monitoring opportunity.

**TH-030 — Kernel Compromise**

An attacker compromises the kernel or lower-level operating-system facilities.

Information provided to user-space monitoring applications may become unreliable.

Protection against this threat may require external monitoring, hardware-backed trust or other mechanisms outside the scope of a conventional user-space application.

**TH-031 — Privilege Escalation**

An attacker attempts to obtain additional permissions through vulnerable applications, services or system configuration.

WatchTower may observe suspicious activity associated with the escalation, but it is not intended to replace a vulnerability scanner or exploit detection engine.

**TH-032 — Monitoring Permission Abuse**

An attacker manipulates permissions or access controls so that WatchTower loses access to required monitoring information.

The resulting capability degradation must be reported.

### 8.7 Statistical and Behavioural Attacks

These threats are particularly important to the future relationship between WatchTower and Watchdog.

**TH-033 — Statistical Baseline Poisoning**

An attacker gradually changes system behaviour so that malicious activity becomes incorporated into the normal baseline.

Baseline updates must be controlled, auditable and protected from automatic acceptance of suspicious activity.

**TH-034 — Threshold Evasion**

An attacker deliberately keeps activity below configured statistical or fixed thresholds.

Detection should eventually consider multiple time windows, aggregate measurements and related observations.

**TH-035 — Statistical Flooding**

An attacker generates excessive activity to distort averages and standard deviations.

Statistical methods must consider outliers, data quality and the reliability of the historical baseline.

**TH-036 — False Statistical Anomaly**

An attacker generates activity intended to create false alarms or cause administrators to ignore genuine alerts.

Statistical alerts should provide supporting measurements and explanations.

**TH-037 — Unusual Low Activity**

An attacker causes a service or system to stop performing expected activity.

This may indicate disruption, configuration manipulation or a failure of normal operations.

Statistical monitoring should consider unusually low activity as well as unusually high activity.

**TH-038 — Historical Data Manipulation**

An attacker modifies or deletes historical measurements used by statistical analysis.

The integrity and provenance of historical data must be considered when establishing baselines.

**TH-039 — Time-Pattern Evasion**

An attacker schedules malicious activity during periods when similar activity is normally expected.

Future statistical analysis should consider time-of-day and day-of-week patterns without assuming that historically normal activity is automatically safe.

**TH-040 — Coordinated Baseline Manipulation**

An attacker gradually manipulates multiple installations to influence the statistical models used by Watchdog.

Watchdog should consider the possibility that several apparently independent data sources may be under coordinated influence.

### 8.8 Watchdog and Cross-Installation Threats

**TH-041 — Coordinated Probing**

An attacker probes multiple WatchTower installations using similar techniques.

Individual observations may be explainable, but their occurrence across multiple installations may indicate a coordinated campaign.

Watchdog should correlate related observations.

**TH-042 — Repeated Exploit Attempts**

An attacker attempts to exploit similar software or services across multiple installations.

Watchdog should distinguish between repeated attempts and evidence of successful exploitation.

**TH-043 — Distributed Compromise**

An attacker compromises multiple installations and uses them as part of a wider operation.

Watchdog should identify related activity and provide an overall threat assessment.

**TH-044 — Shared Destination Activity**

Multiple installations unexpectedly communicate with the same unusual destination.

This may indicate coordinated extraction, shared command infrastructure or a common legitimate service.

The destination alone must not determine the final threat assessment.

**TH-045 — Cross-Installation Statistical Anomaly**

An installation exhibits activity that appears normal locally but becomes unusual when compared with similar installations.

Watchdog should be capable of identifying this difference.

**TH-046 — False Cross-Installation Correlation**

An attacker or unusual legitimate event causes multiple installations to generate similar events.

Watchdog must not automatically treat correlation as proof of compromise.

It should consider shared software, scheduled tasks, common configuration and external events.

**TH-047 — Watchdog Compromise**

An attacker compromises Watchdog itself.

This could expose information from multiple installations or manipulate fleet-wide threat assessments.

Watchdog requires its own security model, integrity verification and access controls.

**TH-048 — Remote Installation Impersonation**

An attacker attempts to impersonate a legitimate WatchTower installation.

Remote identities and communications must be authenticated.

**TH-049 — Replay of Historical Events**

An attacker resubmits old events to create false incidents or conceal current activity.

External event interfaces should support replay detection and appropriate sequence or timestamp validation.

**TH-050 — Malicious Installation Registration**

An attacker attempts to register an unauthorised or impersonated installation with Watchdog.

Installation registration and identity management must be protected.

### 8.9 External Integration and Machine Learning

**TH-051 — Malicious External Consumer**

An external application attempts to misuse information received from WatchTower.

External integrations should receive only the information and permissions required for their purpose.

**TH-052 — Unauthorised Control Through Integration**

An external consumer attempts to issue commands or modify security configuration.

Beta 0.1 external consumers must be read-only.

Future control interfaces require explicit authentication and authorisation.

**TH-053 — Malformed External Data**

An external consumer submits invalid or unexpected information.

Incoming data must be validated before being accepted.

**TH-054 — Machine-Learning Data Poisoning**

An attacker manipulates the information used by a machine-learning system to influence its conclusions.

Machine-learning systems must not be trusted as the sole source of security decisions.

**TH-055 — Machine-Learning False Negative**

A machine-learning system incorrectly identifies suspicious behaviour as normal.

Mandatory security rules must continue to operate independently.

**TH-056 — Machine-Learning False Positive**

A machine-learning system incorrectly identifies legitimate behaviour as malicious.

Its conclusions should be explainable where practical and subject to appropriate assessment.

**TH-057 — Model or Configuration Tampering**

An attacker modifies a statistical model, model configuration or associated data.

The integrity and provenance of models and configuration must be considered.

**TH-058 — Excessive External Data Exposure**

An integration receives more system information than it requires.

External data exchanges should minimise unnecessary disclosure.

## 9. Cross-Installation Threat Correlation

Cross-installation correlation deserves particular attention because it introduces a security capability that individual WatchTower installations cannot provide independently.

### 9.1 Core Principle

**A threat that appears insignificant in isolation may become critical when correlated across independent installations.**

Watchdog should be capable of identifying related activity across multiple installations, even when each individual event does not justify a critical local alert.

### 9.2 Correlation Inputs

Potential correlation information includes:

- Event types.
- Event timestamps.
- Source processes.
- Destination addresses.
- Connection patterns.
- Resource access patterns.
- Detection classifications.
- Statistical deviations.
- Relevant software and service information.
- Installation characteristics.
- Incident history.

The precise information exchanged should be defined through the external JSON schema and privacy design.

### 9.3 Independence of Observations

Watchdog must consider whether observations are genuinely independent.

For example, ten servers running the same vulnerable application may all receive the same automated internet scan.

This is different from ten independently configured systems experiencing successful exploitation.

The analysis should consider:

- Shared software.
- Shared infrastructure.
- Common configuration.
- Common external services.
- Shared administrators.
- Similar operating environments.
- Timing and sequence of events.

### 9.4 Escalation

Watchdog should be able to increase the overall threat assessment when multiple related observations provide stronger evidence.

It should distinguish between:

- Repeated attempts.
- Related suspicious activity.
- Strong indicators of coordinated activity.
- Evidence of successful compromise.

The final assessment should explain why the combined observations justify the escalation.

### 9.5 Independent Local Operation

Cross-installation analysis must remain an enhancement.

A WatchTower installation must continue to perform its local monitoring and detection responsibilities when Watchdog is unavailable.

## 10. Integrity Verification Architecture

The wider system should support independent integrity verification.

### 10.1 Release Manifests

Release information should be represented by a signed manifest.

The manifest should identify:

- Component versions.
- Component digests.
- Event registry version.
- Event registry digest.
- Release sequence.
- Signing key identifier.
- Compatibility information.

### 10.2 Cryptographic Verification

The initial design should consider:

- SHA-256 for integrity digests.
- Ed25519 for digital signatures.
- Trusted public keys embedded or securely provisioned.
- Signed release manifests.
- Version and rollback protection.

Production installations must not contain the private signing keys used to create trusted releases.

### 10.3 Independent Verification

WatchGhost should independently verify relevant WatchTower integrity information.

Watchdog should be capable of independently checking information received from remote installations where sufficient evidence is available.

### 10.4 Limitations

Cryptographic integrity checks cannot prove that software is safe or free of malicious functionality.

They establish whether the verified material matches an authorised reference.

The integrity of the reference, signing process and trusted keys must also be protected.

## 11. Mandatory Core Security Events

The following events are proposed as mandatory core events.

Their definitions and exact implementation will be specified in the Event Catalogue and Event Registry documents.

| Event identifier | Purpose |
|---|---|
| `security.component.stopped` | A security component unexpectedly stops. |
| `security.component.unresponsive` | A component fails to respond as expected. |
| `security.component.integrity_failure` | A component fails integrity verification. |
| `security.registry.integrity_failure` | Event registry integrity verification fails. |
| `security.registry.modified` | An unexpected registry modification occurs. |
| `security.registry.version_mismatch` | An unexpected registry version is detected. |
| `security.configuration.tampered` | Security configuration has been unexpectedly modified. |
| `security.monitoring.blind_spot` | A significant monitoring capability becomes unavailable. |
| `security.heartbeat.missing` | An expected component heartbeat is not received. |
| `security.system.unexpected_reboot` | An unexpected system reboot is detected. |
| `security.audit.evidence_deleted` | Evidence deletion is detected. |

These events must not be removable or redefined by JSON configuration or third-party extensions.

The exact conditions for generating each event will be established separately.

## 12. Assurance States

The system should eventually provide a clear indication of its current assurance state.

The following states are proposed.

### 12.1 NORMAL

Expected monitoring components are operational and the available monitoring capabilities are functioning as expected.

This does not mean that the system is guaranteed to be free of compromise.

### 12.2 DEGRADED

One or more expected monitoring capabilities are unavailable or operating with limitations.

The system remains operational but provides reduced assurance.

### 12.3 COMPROMISED

There is sufficient evidence that a security component, its integrity or a protected part of the monitoring environment has been compromised.

This state should require appropriate supporting evidence.

### 12.4 UNKNOWN

The system cannot establish a reliable assurance state.

Examples include:

- Incomplete monitoring information.
- Unexpected loss of communication.
- Conflicting integrity information.
- Insufficient evidence to establish component health.

The distinction between DEGRADED and UNKNOWN is important.

A known limitation should be reported as degraded operation. An inability to establish what is happening should be reported as unknown.

## 13. Evidence Protection

Evidence should be designed with integrity and availability in mind.

Potential future protections include:

- Append-oriented event storage.
- Cryptographic hashes.
- Hash chaining.
- Signed event batches.
- Separate evidence storage.
- Restricted deletion permissions.
- Remote evidence preservation.
- Independent timestamps.
- Retention policies.
- Detection of storage exhaustion.

No individual mechanism should be treated as a complete solution.

For example, hash chaining can help identify modifications to a sequence of records, but it does not prevent an attacker with sufficient privileges from deleting the entire sequence unless an independent reference or copy exists.

Watchdog may provide an important remote preservation mechanism.

## 14. Privilege Separation

The system should minimise the privileges required by individual components.

Potential future design considerations include:

- Separating privileged monitoring operations from ordinary application logic.
- Running non-privileged components under dedicated accounts.
- Restricting filesystem access.
- Restricting access to configuration and evidence.
- Limiting IPC permissions.
- Avoiding unnecessary root execution.
- Restricting external integration permissions.

The initial architecture should avoid assuming that the entire application must always run with unrestricted root privileges.

Actual privilege requirements will depend on the monitoring capabilities implemented.

## 15. External Communication Security

Communication between WatchTower, WatchGhost and Watchdog must be designed with authentication, integrity and confidentiality in mind.

Future requirements should consider:

- Mutual authentication where appropriate.
- Secure transport.
- Installation identity.
- Message integrity.
- Replay protection.
- Schema validation.
- Version compatibility.
- Connection failure reporting.
- Key rotation and revocation.
- Access control.

The precise transport mechanisms are deliberately left to the Integration Design.

JSON is the intended external data representation. It is not itself a security mechanism.

## 16. Availability and Resource Exhaustion

WatchTower must avoid becoming a source of system instability.

Threats include:

- Excessive CPU consumption.
- Excessive memory consumption.
- Event flooding.
- Storage exhaustion.
- Excessive logging.
- Monitoring overhead.
- Uncontrolled retries.
- Network communication failures.

The monitoring application should be designed to operate within reasonable resource limits.

However, resource limits must not silently discard important security events.

Where event loss or evidence recording failure occurs, the system should report the resulting limitation.

## 17. Supply Chain and Release Security

The project should eventually establish a secure software development and release process.

Areas requiring attention include:

- Dependency review.
- Dependency version control.
- Reproducible or verifiable builds where practical.
- Signed releases.
- Protected signing keys.
- Release verification.
- Security updates.
- Vulnerability reporting.
- Build environment protection.
- Source repository protection.

AI coding agents and automated development tools may assist with development and security testing.

However, they must not be permitted to independently weaken mandatory security requirements, remove security tests, modify trusted signing keys or approve and merge their own security changes into protected branches.

AI-assisted adversarial testing should take place only in isolated, authorised test environments.

## 18. Privacy and Data Minimisation

Monitoring information may contain sensitive operational details.

Examples include:

- IP addresses.
- Process names.
- User identifiers.
- File paths.
- Application names.
- Network destinations.
- Activity patterns.
- Resource access information.

The system should collect information necessary for its security purpose without unnecessarily exposing unrelated personal or operational data.

External data exchanges should use explicitly defined JSON schemas and appropriate access controls.

The eventual Watchdog design should consider data retention, access permissions and the information necessary for cross-installation correlation.

## 19. Statistical Analysis Security

Statistical analysis introduces additional security considerations.

### 19.1 Baseline Integrity

Historical measurements used to establish normal behaviour must be protected against unauthorised modification.

### 19.2 Baseline Reliability

The system should recognise when insufficient or unreliable historical information exists to establish a meaningful baseline.

A statistical result based on inadequate data must not be presented with unjustified confidence.

### 19.3 Exceptional Legitimate Activity

Unusual behaviour may have legitimate explanations.

Examples include:

- Unexpected publicity causing a sudden increase in web traffic.
- A large scheduled backup.
- A new application deployment.
- A legitimate database migration.
- A major change in business activity.

Statistical alerts should provide enough information to allow investigation rather than automatically declaring these events malicious.

### 19.4 Multiple Measurements

Statistical analysis should eventually consider relationships between measurements rather than relying exclusively on a single standard deviation calculation.

For example, outbound data volume, connection count, time of day and process attribution may provide a stronger assessment together.

### 19.5 Statistical Methods

Standard deviation and configurable deviation boundaries are potential initial methods.

More sophisticated approaches may eventually include:

- Time-based baselines.
- Rolling averages.
- Seasonal patterns.
- Robust statistical methods.
- Multi-variable analysis.
- Cross-installation comparison.
- Machine-learning-assisted analysis.

These methods will be defined in a separate Statistical Behaviour Monitoring document.

## 20. Machine Learning Security

Machine-learning capabilities may eventually assist with detecting patterns that are difficult to express through fixed rules.

However:

- Machine learning must not replace mandatory security rules.
- Models must not be allowed to redefine mandatory event meanings.
- Model outputs must be treated as assessments rather than unquestionable facts.
- Training data must be protected against poisoning.
- Model versions and configuration must be identifiable.
- False positives and false negatives must be considered.
- Significant decisions should retain supporting evidence.
- The system should be able to operate without machine-learning services.

Watchdog is the natural location for more sophisticated statistical and machine-learning analysis, although the exact design remains open.

## 21. Response and Containment

Detection and response must remain separate responsibilities.

The identification of suspicious activity does not automatically authorise every possible response.

Potential future response mechanisms include:

- Raising alerts.
- Recording incidents.
- Notifying administrators.
- Requesting human approval.
- Isolating selected network connections.
- Disabling or restricting a compromised service.
- Preserving additional evidence.

Response mechanisms must consider the possibility of false positives and operational disruption.

Automatic containment must be carefully designed and must not be allowed to cause unnecessary system outages.

Mandatory security requirements must not be weakened by statistical or machine-learning decisions.

## 22. Residual Risks and Fundamental Limitations

The following limitations must be acknowledged.

### 22.1 Unrestricted Root or Kernel Compromise

A sufficiently privileged attacker may manipulate the same operating system on which WatchTower and WatchGhost operate.

Independent remote monitoring reduces this risk but does not eliminate it.

### 22.2 Incomplete Monitoring Visibility

Some Linux environments do not provide all required information to ordinary user-space applications.

Monitoring capability will vary according to kernel support, permissions and configuration.

### 22.3 Encrypted Communications

Encrypted network traffic may prevent inspection of application content.

Behavioural measurements can still provide useful indicators, but cannot guarantee identification of the information being transferred.

### 22.4 Legitimate Activity Used Maliciously

A valid user or application may perform actions that are malicious in context.

The distinction between legitimate and malicious activity cannot always be made from a single observation.

### 22.5 False Positives

Unusual activity may be entirely legitimate.

Detection and statistical systems must provide useful context and allow investigation.

### 22.6 False Negatives

Some attacks may remain within normal operating patterns or exploit capabilities that WatchTower cannot observe.

No threat model can guarantee detection of every possible attack.

### 22.7 Watchdog Availability

A standalone WatchTower installation does not have the additional independent assurance provided by Watchdog.

Loss of Watchdog connectivity must be reported where Watchdog integration is enabled.

## 23. Security Testing Strategy

The threats identified in this document should eventually inform a structured security testing programme.

Potential testing areas include:

- Excessive data transfer detection.
- Slow and distributed extraction.
- Monitoring interruption.
- Executable replacement.
- Configuration tampering.
- Registry modification.
- Evidence deletion.
- Event suppression.
- Storage exhaustion.
- False event generation.
- Statistical baseline poisoning.
- Cross-installation correlation.
- Remote identity impersonation.
- Replay of historical events.
- External integration validation.
- Privilege boundary testing.
- Failure and recovery testing.

Testing should distinguish between:

1. A threat being detected.
2. An event being correctly recorded.
3. Evidence being preserved.
4. An alert being correctly raised.
5. A component correctly reporting degraded operation.
6. A response being correctly authorised and executed.

A successful test of one stage does not establish that all the other stages work correctly.

All adversarial testing must be conducted in systems and environments for which the project has explicit authorisation.

## 24. Relationship to Other Documents

This document establishes the threats and security assumptions that inform the wider project.

Detailed implementation requirements will be maintained separately.

| Document | Responsibility |
|---|---|
| PROJECT_SCOPE.md | Defines the project's purpose and boundaries. |
| ARCHITECTURE.md | Defines components and their responsibilities. |
| SECURITY_DESIGN.md | Defines the mechanisms used to address identified threats. |
| EVENT_CATALOGUE.md | Defines recognised event categories and meanings. |
| EVENT_SCHEMA.md | Defines the structured event representation. |
| EVENT_REGISTRY.md | Defines the registry and its integrity requirements. |
| STATISTICAL_BEHAVIOUR_MONITORING.md | Defines statistical methods, baselines and correlation. |
| BETA_REQUIREMENTS.md | Defines the initial implementation requirements. |
| TEST_PLAN.md | Defines how implementation and security behaviour will be tested. |

## 25. Implementation Priorities

This threat model is deliberately more extensive than the initial implementation.

It should not be interpreted as a requirement to implement every defence before Beta 0.1.

The immediate development priority remains a working standalone WatchTower implementation capable of monitoring and detecting excessive outbound data transfers.

The threat model will be used as a reference when:

- Expanding monitoring capabilities.
- Designing WatchGhost.
- Designing Watchdog.THREAT_MODEL.md
- Implementing external integrations.
- Introducing statistical analysis.
- Introducing machine-learning capabilities.
- Improving evidence protection.
- Conducting security testing.

The document should be reviewed and updated as practical implementation and testing reveal additional threats or limitations.

---

**End of Draft 1.2**

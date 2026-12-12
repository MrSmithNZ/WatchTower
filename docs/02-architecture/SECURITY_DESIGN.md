# WatchTower — Security Design

**Document:** SECURITY_DESIGN.md  
**Version:** 0.2  
**Status:** Draft — Under Review  
**Project:** WatchTower  
**Scope:** Security architecture and design principles for WatchTower, WatchGhost and Watchdog

---

## 1. Purpose

This document defines the security design principles, requirements and intended mechanisms for the WatchTower security monitoring system.

It translates the threats identified in the Threat Model into security design requirements.

The document covers:

- Protection of WatchTower and its supporting components.
- Privilege management and separation.
- Component identity and integrity verification.
- Monitoring and detection of interference.
- Event and evidence protection.
- Configuration and event registry protection.
- Secure software distribution and updates.
- Communication between local and remote components.
- Maintenance, availability and heartbeat monitoring.
- Security response and containment.
- Privacy and data protection.
- Kernel-related security boundaries.

The design considers the complete intended system, including future functionality. Not every mechanism described here is required for the initial Beta release.

## 2. Security Objectives

WatchTower must be designed to provide security monitoring that remains useful even when an attacker has gained access to the monitored system.

The primary security objectives are:

1. Detect suspicious activity, particularly activity involving unauthorised data access and transfer.
2. Detect attempts to interfere with, disable or manipulate security monitoring.
3. Identify suspicious activity before an attacker obtains unrestricted control of the operating system.
4. Preserve security events and available evidence.
5. Make unexpected interruptions of security monitoring independently detectable.
6. Protect the integrity of security components, configuration and event definitions.
7. Establish verifiable identities for official WatchTower components and releases.
8. Provide honest reporting of monitoring capabilities and limitations.
9. Prevent a single compromised component from silently declaring the entire installation trustworthy.

WatchTower must not assume that a legitimate user account, administrator account or root process is necessarily acting legitimately.

Authentication establishes identity. It does not establish that an action is safe.

## 3. Security Architecture Principles

### 3.1 Defence in Depth

WatchTower must use multiple complementary security mechanisms.

No single mechanism should be relied upon to provide complete protection.

Examples include:

- Process identity obfuscation.
- Cryptographic integrity verification.
- Multiple WatchGhost instances.
- Mutual component monitoring.
- Independent remote heartbeat monitoring.
- Event and evidence preservation.
- Privilege separation.
- Secure software distribution.

If one protection is defeated, other protections should continue to provide useful detection or evidence.

### 3.2 Independent Verification

No single component should be able to declare the entire WatchTower installation trustworthy.

WatchTower, WatchGhost and Watchdog have different responsibilities and different levels of independence.

Where possible, security decisions should be verified using information obtained from an independent component or trust boundary.

Multiple local WatchGhost instances improve resilience, but they still share the host operating system and kernel.

### 3.3 Minimum Necessary Privilege

Each component should operate with the minimum privileges required to perform its responsibilities.

The design must not grant unrestricted root privileges simply because a component performs security monitoring.

Where privileged operations are necessary, they should be separated from ordinary monitoring functions and restricted to the specific operations required.

### 3.4 Fail Honestly

WatchTower must not claim that monitoring is functioning correctly when required capabilities are unavailable.

Examples include:

- Insufficient permissions to inspect a resource.
- Unavailable kernel monitoring facilities.
- Failure to obtain process attribution.
- Loss of access to network statistics.
- Failure to communicate with WatchGhost or Watchdog.

These conditions must be represented as monitoring limitations or security events as appropriate.

A monitoring blind spot must never be silently treated as normal operation.

### 3.5 Detection and Response Separation

Detection and response are separate responsibilities.

Detecting suspicious behaviour does not automatically authorise a disruptive response.

Actions such as blocking network access, terminating processes, closing SSH access or isolating a machine must be governed by a separately defined response policy.

This separation is intended to prevent an attacker from using WatchTower's own response mechanisms to cause denial of service.

### 3.6 Behavioural Security Focus

WatchTower's primary security focus is the observation and assessment of overall system behaviour.

It should identify suspicious activity, unusual operational patterns and attempts to exceed authorised boundaries.

It is not intended to become a comprehensive kernel protection product, vulnerability scanner or replacement for specialised endpoint security technologies.

Its principal objective is to identify threats early enough to provide useful warning and preserve evidence before an attacker gains unrestricted control of the operating system.

## 4. Component Security

### 4.1 WatchTower

WatchTower is the primary local monitoring and detection component.

Its security responsibilities include:

- Monitoring system and network activity.
- Detecting suspicious behaviour.
- Monitoring all registered WatchGhost instances.
- Recording security events.
- Maintaining local evidence.
- Reporting monitoring limitations.
- Reporting unexpected component changes.
- Detecting observable attempts to undermine system security.

WatchTower must not rely exclusively on WatchGhost or Watchdog to detect local threats.

It must remain useful as a standalone system.

The visible executable, process and service names of WatchTower should be configurable by the administrator, independently of its cryptographic identity.

### 4.2 WatchGhost

WatchGhost provides independent local monitoring of WatchTower and the security environment.

The design must support multiple WatchGhost instances on a single installation.

Each instance must have:

- Its own registered identity.
- Its own administrator-selected process and service name.
- Independently verifiable executable integrity.
- A defined monitoring responsibility.
- An expected operational state.
- Its own availability and heartbeat status.

WatchGhost responsibilities may include:

- Monitoring WatchTower availability.
- Verifying WatchTower executable and configuration integrity.
- Monitoring other registered WatchGhost instances.
- Detecting unexpected changes to critical components.
- Monitoring the event registry's integrity, version and digest.
- Detecting attempts to disable or interfere with security monitoring.
- Reporting its operational status to Watchdog where configured.

The system should allow different WatchGhost instances to have different monitoring responsibilities where this provides a genuine security benefit.

The loss of one instance must not automatically disable the remaining instances.

WatchTower should monitor the expected availability of every registered WatchGhost instance.

Watchdog should independently monitor their expected remote reporting where configured.

Multiple WatchGhost instances improve resilience against targeted termination, but do not provide protection against unrestricted kernel compromise.

### 4.3 Watchdog

Watchdog provides remote monitoring and analysis.

Its responsibilities include:

- Receiving authenticated status information from installations.
- Monitoring expected heartbeats from WatchTower and registered WatchGhost instances.
- Detecting unexpected loss of communication.
- Retaining remotely received security events and evidence.
- Performing advanced statistical analysis.
- Correlating activity across installations.
- Identifying suspicious patterns that may not be significant when viewed locally.

Watchdog must independently assess the reliability and quality of information received.

A valid heartbeat does not prove that an installation is uncompromised.

## 5. Component Identity and Integrity

### 5.1 Cryptographic Identity

Security components must have identities that are independent of their visible process and service names.

Cryptographic identity should be used where appropriate to establish that a component is an expected and authorised WatchTower component.

Process names, executable filenames and service names must not be treated as proof of authenticity.

Each registered WatchGhost instance must have its own identity so that WatchTower and Watchdog can distinguish between instances.

### 5.2 Executable Integrity

Critical executables must be subject to cryptographic integrity verification.

The design should support:

- Cryptographic hashes, using SHA-256 or an appropriate stronger successor.
- Signed release manifests.
- Verification of expected executable versions.
- Verification of component compatibility.
- Detection of unexpected executable replacement or modification.

The verification process must obtain its trusted reference information from a source that an attacker cannot simply modify alongside the executable being checked.

### 5.3 Registry Integrity

The event registry contains the full catalogue of recognised events.

The minimum mandatory core-event definitions must be compiled into the relevant Go components and must not be weakened by registry configuration or extensions.

WatchGhost must independently monitor:

- Registry integrity.
- Registry version.
- Registry digest.
- Unexpected modification.
- Version mismatches.

A registry modification must be recorded and reported.

### 5.4 Configuration Integrity

Security-sensitive configuration must be protected against unauthorised modification.

This includes:

- Monitoring configuration.
- Protected resource definitions.
- Event thresholds and detection policies.
- Component identity information.
- Security-sensitive communication settings.
- Trusted signing keys and verification information.
- Registered WatchGhost instances and their responsibilities.

Changes to security-sensitive configuration must be recorded.

The system must distinguish between authorised configuration changes and unexpected changes without assuming that an authenticated administrator is always acting legitimately.

## 6. Process Identity and Obfuscation

### 6.1 Name Your Watchers

The system should support administrator-selected process and service names for:

- WatchTower.
- Each WatchGhost instance.
- Future monitoring components where appropriate.

The feature should provide a way to choose unobtrusive names that do not immediately identify the security software.

Names that impersonate existing operating-system processes or commonly installed system services should be discouraged or rejected.

The administrator should be able to configure different names for different installations and different WatchGhost instances.

### 6.2 Identity Must Not Depend on the Name

The chosen name is a concealment measure, not an authentication mechanism.

WatchTower, WatchGhost and Watchdog must identify genuine components using separately registered identities.

Changing the visible name must not invalidate cryptographic verification.

### 6.3 Name Changes

Unexpected changes to process identity must be detected and recorded.

Authorised changes must be auditable and should be reported to Watchdog where configured.

Names should remain stable across normal restarts and updates.

### 6.4 Limitations

Process identity obfuscation is defence in depth.

It cannot prevent a sufficiently privileged attacker from enumerating processes, examining executable files or identifying monitoring activity through other operating-system interfaces.

It must never replace integrity verification, mutual monitoring or remote heartbeat detection.

## 7. Protected Resources

### 7.1 Configurable Protected Resource Catalogue

WatchTower should support a configurable catalogue of protected resources.

The administrator must be able to identify resources requiring additional monitoring.

Resources may include:

- Files.
- Directories.
- Database files and database services.
- Application data.
- Configuration files.
- Backup locations.
- Other explicitly identified system resources.

The catalogue should support resource-specific monitoring policies.

### 7.2 Resource Policy

Each protected resource may define:

- Resource identity and location.
- Resource type.
- Permitted access or activity.
- Expected users or services, where applicable.
- Monitoring requirements.
- Alert thresholds.
- Evidence-retention requirements.

The system should distinguish between normal access, unusual access and activity that violates a defined security policy.

### 7.3 Configuration Changes

Adding, modifying or removing a protected resource must be an auditable operation.

Unexpected changes to the protected resource catalogue must generate security events.

WatchGhost should independently monitor the integrity of this catalogue where practical.

### 7.4 Monitoring Limitations

The system must not claim complete protection of a resource simply because it appears in the catalogue.

Actual monitoring capability depends on operating-system permissions, available monitoring facilities and the resource type.

Unavailable or incomplete monitoring must be reported.

## 8. Privilege Management

### 8.1 Principle of Least Privilege

WatchTower and WatchGhost should not operate with unrestricted root privileges by default.

The design should separate:

- Ordinary monitoring.
- Privileged monitoring operations.
- Security-sensitive configuration changes.
- Component integrity verification.
- Administrative control operations.

### 8.2 Privileged Monitoring

Some monitoring capabilities may require elevated privileges.

Where possible, these should be provided through narrowly scoped privileged facilities rather than granting the entire monitoring application unrestricted access.

The implementation must document which capabilities require elevated privileges and why.

### 8.3 Privilege Escalation and Administrative Activity

Privileged operations are security-relevant events.

The system should monitor and record significant changes in privilege, particularly operations affecting:

- Security components.
- Protected resources.
- Monitoring configuration.
- Network access.
- Event and evidence storage.
- Kernel security settings.

Root access must not automatically establish trust.

## 9. Monitoring and Reconnaissance Detection

### 9.1 Security Component Discovery

WatchTower should eventually support detection of activity directed towards discovering or identifying security components.

This includes attempts to locate, inspect or identify WatchTower and WatchGhost.

The objective is to detect reconnaissance before an attacker attempts to disable the monitoring system.

### 9.2 Ghost-Hunter

The proposed detection capability will be called **Ghost-Hunter**.

Ghost-Hunter should identify suspicious patterns of activity indicating that someone may be searching for WatchTower or WatchGhost.

Potential evidence sources include:

- Process execution.
- Process information inspection.
- Executable and installation path inspection.
- Service discovery and inspection.
- Access to security component configuration.
- Attempts to inspect or interfere with monitoring processes.
- Attempts to terminate or suspend security components.

### 9.3 Modular Design

Ghost-Hunter should initially be designed as a separate logical monitoring subsystem within the WatchTower architecture.

It should have clearly defined inputs, detection responsibilities and event outputs.

It does not initially need to run as a separate operating-system process.

The design should allow it to be separated into an independent process in the future if testing demonstrates a meaningful security benefit.

A separate process must not be assumed to provide additional security automatically. Its privileges, identity, integrity and communication mechanisms must also be protected.

### 9.4 Behaviour Correlation

Ordinary process enumeration is normal Linux activity and must not automatically generate critical alerts.

Ghost-Hunter should assess combinations of events, repetition, context and targeting.

For example:

- Ordinary process listing may be normal.
- Repeated inspection of process metadata may be suspicious.
- Attempts to identify a protected monitoring process may indicate targeted reconnaissance.
- Attempts to manipulate or terminate a monitoring component should generate a critical security event when detected.

### 9.5 Evidence Sources

Potential monitoring mechanisms include Linux Audit, eBPF, process execution monitoring and filesystem monitoring.

Shell history files such as `.bash_history` and `.zsh_history` may be considered supplementary evidence sources in the future.

Reading all users' shell histories must not be a mandatory requirement. It introduces privacy concerns and is unreliable as a primary detection mechanism.

## 10. Mutual Monitoring and Availability

### 10.1 Local Mutual Monitoring

WatchTower and all registered WatchGhost instances should monitor each other's expected availability and operation.

WatchTower should detect the unexpected disappearance or failure of any registered WatchGhost instance.

WatchGhost instances should independently detect the unexpected disappearance or failure of WatchTower and, where configured, other registered guardians.

Neither WatchTower nor an individual WatchGhost should be able to silently disable the remaining monitoring responsibilities.

### 10.2 Multiple Guardian Instances

The installation should maintain a registered list of expected WatchGhost instances.

The security status should reflect the actual availability of these instances.

For example, if three instances are registered and one disappears, the installation should report that it has lost one of its expected guardians.

A single functioning guardian reporting the unexpected disappearance of another must be sufficient to raise an alert. A majority vote must not be required before reporting a suspected security event.

The system should distinguish between:

- Fully operational monitoring.
- Degraded monitoring.
- Loss of a registered component.
- Complete loss of local monitoring.

### 10.3 Remote Heartbeat

Where Watchdog is configured, each registered WatchGhost instance should send authenticated heartbeat and operational status information to it.

WatchTower should also be independently identifiable and report its expected operational status.

The heartbeat mechanism should allow Watchdog to identify:

- Expected installations.
- Expected monitoring components.
- Registered WatchGhost instances.
- Last successful communication.
- Unexpected communication gaps.
- Component recovery and reconnection.

### 10.4 Missing Heartbeat

Loss of an expected heartbeat must generate a Watchdog alert.

This requirement applies regardless of whether the cause is:

- Deliberate component termination.
- System reboot.
- Power failure.
- Network failure.
- Operating-system failure.
- Unexplained loss of communication.

Watchdog must not automatically classify every missing heartbeat as confirmed compromise.

The initial classification should indicate that the installation or monitoring component is unexpectedly unreachable, with the cause unknown unless additional evidence is available.

### 10.5 No Silent Shutdown

The system must not provide a normal shutdown path that silently removes all independent monitoring without leaving a record or generating an alert.

If all local components disappear, Watchdog must detect the loss through its independent heartbeat mechanism.

Local software cannot guarantee a final notification when the entire machine or its network connection becomes unavailable. Remote heartbeat monitoring is therefore essential.

## 11. Maintenance and Administrative Operations

### 11.1 Authenticated Maintenance Notification

An authorised administrator should be able to send an authenticated maintenance notification to Watchdog.

The notification should identify:

- The installation.
- The authenticated initiating identity.
- The maintenance reason.
- The expected start time.
- The expected duration or end time.
- The expected interruption, if known.

### 11.2 Maintenance Must Generate an Alert

A maintenance notification must itself generate an alert at Watchdog.

It must not be treated as a silent exemption from monitoring.

The purpose is to ensure that recipients know maintenance has been declared and can distinguish it from an unexpected interruption.

### 11.3 Maintenance Does Not Establish Trust

A valid maintenance notification establishes that an authorised credential submitted the notification.

It does not prove that the person or activity is legitimate.

Watchdog must continue to record expected heartbeat interruptions and subsequent recovery.

### 11.4 Maintenance Completion

When monitoring resumes, the installation should report its recovery and maintenance completion.

Watchdog should record:

- The original maintenance notification.
- The actual interruption.
- The duration of the interruption.
- Any unexpected events received.
- The recovery notification.

### 11.5 Alert Acknowledgement

Recipients may acknowledge, annotate or classify a maintenance alert as expected.

Acknowledgement must not delete the original alert or erase the fact that monitoring was interrupted.

For higher-security environments, the design may support approval by a second authorised person.

## 12. Event and Evidence Protection

### 12.1 Event Integrity

Security events must be recorded in a manner that supports integrity verification and subsequent investigation.

Events should contain sufficient contextual information to establish:

- What was observed.
- When it occurred.
- Which component reported it.
- Which resource or process was involved, where known.
- The detection method.
- The confidence or limitations associated with the observation.

### 12.2 Evidence Retention

Evidence should be retained independently of the live terminal interface.

The terminal UI must not be the authoritative store of security evidence.

The design should support:

- Persistent local event storage.
- Event timestamps.
- Evidence integrity verification.
- Retention policies.
- Detection of unexpected deletion or modification.
- Remote evidence preservation through Watchdog where configured.

### 12.3 Evidence Limitations

A local attacker with unrestricted root or kernel control may be able to manipulate local evidence.

WatchTower must not claim that local evidence is tamper-proof under these conditions.

Remote preservation provides an additional trust boundary but depends on successful communication with Watchdog.

## 13. Secure Communication

### 13.1 Component Communication

Communication between WatchTower components and Watchdog must use authenticated and integrity-protected mechanisms.

The eventual protocol must provide:

- Authentication of communicating components.
- Message integrity.
- Protection against unauthorised message injection.
- Replay protection.
- Installation and component identification.
- Appropriate handling of expired or revoked credentials.

### 13.2 Watchdog Trust

Watchdog must not accept an installation as trustworthy solely because it sends a correctly formatted message.

It should verify the sender's registered identity and assess the consistency and reliability of received information.

### 13.3 Communication Failure

Communication failure must be visible and recorded.

The system should distinguish between:

- An unavailable remote service.
- A local network problem.
- An authentication failure.
- An unexpected loss of heartbeat.
- A communication integrity failure.

Where the precise cause cannot be established, the system must report uncertainty rather than inventing a cause.

## 14. Cryptographic Trust and Software Distribution

### 14.1 Official Source

The project must maintain one clearly identified canonical source repository.

Official release information and installation instructions must identify the authorised distribution channels.

Users must be able to distinguish official WatchTower releases from independent forks, repackaged software and unofficial binaries.

### 14.2 Signed Releases

Official releases must be cryptographically signed.

The release process should support:

- Signed release manifests.
- Cryptographic checksums.
- Verification of executable and package integrity.
- Version identification.
- Release provenance.
- Signing-key protection.
- Key rotation and revocation procedures.

Signing keys should not be stored as ordinary files on production machines used to build or distribute releases.

Offline keys or appropriately protected hardware-backed signing mechanisms should be considered.

### 14.3 Official Package Repository

The project should aim to provide an official package repository for supported Linux distributions.

For Debian-based distributions, the intended user experience should eventually support normal package-management operations, such as:

`sudo apt update`

`sudo apt install watchtower`

`sudo apt upgrade`

Repository metadata and packages must be authenticated through an appropriately secured package-signing process.

The method used to establish initial trust in the repository signing key must also be documented.

### 14.4 Independent Forks

WatchTower is intended to be open source.

The project cannot prevent users from creating independent forks or redistributing modified versions where permitted by the chosen licence.

However, independent versions must not be confused with official releases.

The project should clearly identify its official source and distribution channels, and document how users can verify official releases.

The project must not claim that every unofficial version is malicious. It should explain that unofficial versions have not necessarily undergone the official project's release and verification process.

### 14.5 Build and Release Assurance

The project should work towards reproducible or independently verifiable builds where practical.

Software bills of materials, build provenance and automated release checks should be considered as the project matures.

The release process itself must be treated as part of the security boundary.

## 15. Security Response and Containment

### 15.1 Separate Response Authority

Security detection and response must remain separate.

WatchTower may identify suspicious behaviour and recommend actions, but disruptive actions must be governed by an explicit response policy.

### 15.2 Remote Isolation

Where supported, remote isolation should be performed through an independently managed mechanism.

Examples may include:

- Data-centre firewall controls.
- Network access controllers.
- Hypervisor or virtualisation controls.
- Other independently managed infrastructure.

A compromised local machine must not be able to silently disable the only mechanism responsible for isolating it.

### 15.3 SSH and Remote Access

Suspicious SSH activity may justify investigation or a response recommendation.

Automatic closure of SSH or blocking of a source IP must not be assumed to be safe.

The response design must account for legitimate administration, compromised credentials, intermediary systems and deliberate denial-of-service attempts.

### 15.4 Administrative Control

Administrative actions that affect security monitoring must remain auditable.

An administrator may acknowledge or authorise an event, but must not be able to silently erase the fact that monitoring was interrupted.

## 16. Privacy and Data Protection

WatchTower must collect information proportionate to its security monitoring responsibilities.

The design should consider:

- Minimising collection of unrelated personal information.
- Restricting access to security evidence.
- Protecting stored credentials and authentication material.
- Defining retention periods.
- Protecting user and application data.
- Avoiding unnecessary collection of shell history and other private activity.

Where process, user or network information is collected, the system should retain only the information necessary for monitoring, detection, investigation and defined operational requirements.

Privacy considerations must not be used to conceal genuine monitoring limitations. Equally, security monitoring must not become unrestricted collection of unrelated user activity.

## 17. Statistical and Machine-Learning Security

Statistical analysis and future machine-learning functionality must supplement deterministic security rules.

They must not override mandatory security requirements.

The design should account for:

- Baseline manipulation.
- Gradual behavioural changes.
- Poisoning of collected data.
- Misleading correlations.
- False positives.
- False negatives.
- Unreliable or incomplete observations.

Watchdog should assess the quality and independence of observations when correlating activity across installations.

Statistical confidence must not be represented as proof of compromise.

Machine-learning components must not be granted authority to weaken mandatory security rules, modify trusted keys or silently alter core event definitions.

## 18. Kernel Security Boundary

### 18.1 Primary Scope

WatchTower's primary objective is to detect suspicious behaviour and security violations before an attacker obtains unrestricted control of the operating system.

It is not intended to be a comprehensive kernel security product, kernel exploit detector or replacement for specialised kernel protection technologies.

The project should concentrate its development effort on system behaviour, access patterns, privilege changes, data movement, monitoring interference and other observable indicators of compromise.

### 18.2 Observable Kernel-Related Activity

Although kernel-level protection is outside the primary scope, observable attempts to modify, interfere with or weaken kernel security mechanisms must be treated as significant security events.

Potential indicators include:

- Unexpected kernel module loading or unloading.
- Attempts to modify kernel security settings.
- Unexpected changes to kernel parameters.
- Attempts to disable operating-system security mechanisms.
- Unexpected changes to kernel-related files.
- Unexpected changes to boot configuration.
- Changes to Secure Boot state, where observable.

The system should distinguish between expected administrative operations, such as legitimate kernel updates, and unexpected or suspicious changes.

### 18.3 Alerting

Attempts to modify or weaken kernel security mechanisms should generate significant security events.

Where the activity indicates an attempt to undermine system security, a critical alert should be raised.

An alert does not necessarily establish that the kernel has been compromised.

### 18.4 Limitations Following Kernel Compromise

A sufficiently privileged attacker may be able to manipulate kernel-level information, conceal processes, interfere with monitoring facilities or falsify local observations.

WatchTower must not claim reliable local visibility after the kernel or underlying operating system has been compromised.

WatchGhost shares the host operating system and cannot independently guarantee protection against unrestricted kernel compromise.

Where Watchdog is configured, its independent remote monitoring provides an additional opportunity to detect disappearance or interruption of local monitoring.

### 18.5 External Security Technologies

WatchTower should remain compatible with, and avoid unnecessarily duplicating, specialised Linux security technologies.

Its role is to provide behavioural monitoring, early warning, evidence preservation and independent reporting rather than attempting to solve every kernel-level security problem itself.

## 19. Security Assurance and Testing

Security mechanisms must be testable.

Testing should include:

- Unexpected component termination.
- Termination of individual and multiple WatchGhost instances.
- Executable modification.
- Configuration tampering.
- Registry modification and rollback.
- Invalid signatures.
- Authentication failures.
- Missing heartbeats.
- Network interruption.
- Unauthorised maintenance notifications.
- Protected resource access.
- Evidence deletion or modification.
- Attempts to disable monitoring.
- Process identity changes.
- Ghost-Hunter detection scenarios.
- Observable attempts to weaken kernel security.
- False-positive and false-negative scenarios.

Tests must verify both successful detection and honest reporting when a capability is unavailable.

Security tests should be performed in isolated, authorised environments.

Automated tools and AI agents may assist with testing and analysis, but must not independently weaken mandatory requirements, alter trusted keys, remove security tests or approve their own changes.

## 20. Known Limitations and Trust Boundaries

WatchTower operates within the security limitations of the host operating system.

A sufficiently privileged attacker may be able to interfere with local monitoring, manipulate system information or prevent communication.

Multiple WatchGhost instances provide additional local resilience but share the same underlying operating system and kernel.

WatchGhost provides an additional local monitoring boundary but cannot guarantee protection against unrestricted kernel compromise.

Watchdog provides a separate remote trust boundary, but its effectiveness depends on network availability, authentication security and the integrity of the remote service.

Physical access to a machine may allow an attacker to disconnect, modify or destroy it. WatchTower cannot guarantee prevention of such actions.

The system must clearly distinguish between:

- Confirmed observations.
- Suspicious behaviour.
- Missing information.
- Unavailable monitoring capabilities.
- Suspected compromise.
- Confirmed compromise, where sufficient evidence exists.

## 21. Implementation Priorities

This document describes the intended security architecture, not a commitment to implement every mechanism in the initial release.

### Beta 0.1

The initial release should concentrate on:

- Standalone operation.
- Excessive outbound data-transfer detection.
- Appropriate privilege and capability reporting.
- Structured security events.
- Basic evidence recording.
- Honest reporting of monitoring limitations.
- A replaceable terminal interface.

### Future Development

The following capabilities are future design objectives:

- Multiple WatchGhost instances.
- Mutual local monitoring.
- Watchdog and independent remote heartbeat monitoring.
- Cryptographic component integrity verification.
- Protected resource catalogue.
- Administrator-selected component names.
- Ghost-Hunter reconnaissance detection.
- Secure official package distribution.
- Advanced evidence protection.
- Remote containment and response.
- Advanced statistical and cross-installation analysis.
- Additional observable kernel-related security monitoring.

Implementation order will be determined by the project roadmap, security priorities and testing results.

## 22. Document Governance

This document is a living security design specification.

Changes must be reviewed and documented.

New security mechanisms must be assessed against the Threat Model and Architecture document.

Implementation decisions must distinguish between:

- Mandatory security requirements.
- Approved architectural decisions.
- Proposed mechanisms.
- Future capabilities.
- Known limitations.

No proposed mechanism should be described as implemented until it has been developed and tested.

---

**End of document — Version 0.2**

# WatchTower — Project Scope

**Document ID:** WT-DOC-001  
**Version:** 0.3  
**Status:** Draft — Under Review  
**Project:** WatchTower  
**Implementation Language:** Go  
**Primary Platform:** Linux

---

## 1. Purpose

This document defines the overall scope, objectives, responsibilities and boundaries of the WatchTower project.

It establishes what WatchTower is intended to achieve, the problems it is designed to address, the environments it should support and the responsibilities it deliberately leaves to other security applications.

It also distinguishes between the long-term objectives of the WatchTower project and the limited functionality planned for its initial beta release.

This document provides the foundation for subsequent technical architecture, security design and development specifications.

## 2. Project Definition

WatchTower is an open-source Linux security monitoring and damage-limitation system.

Its primary purpose is to observe activity on a Linux machine, identify behaviour that falls outside authorised operational boundaries, raise alerts and support appropriate responses to limit potential damage.

WatchTower is designed around the assumption that a machine may become compromised despite the presence of conventional security controls.

An attacker may obtain legitimate credentials, exploit an authorised application or abuse an existing process. Once access has been obtained, the attacker may be able to perform operations that appear legitimate when examined individually.

WatchTower aims to identify suspicious behaviour by examining what is actually happening rather than relying exclusively on the identity of the user, process or connection responsible.

The fundamental objective is to make unauthorised activity harder to conduct unnoticed and to reduce the consequences when a security breach occurs.

**WatchTower is a security lookout, not a guarantee of security.**

It does not attempt to make a Linux machine invulnerable. It provides an additional layer of observation, early warning, evidence preservation and, where supported, protective intervention.

## 3. The Problem WatchTower Addresses

Traditional security tools provide important protection through mechanisms such as:

- Vulnerability scanning.
- Malware detection.
- Intrusion detection.
- Firewall rules.
- Authentication and access control.
- Known attack signatures.
- Threat intelligence.

These mechanisms remain valuable and are not intended to be replaced by WatchTower.

However, they cannot guarantee that every possible attack or misuse of an authorised resource will be identified.

WatchTower addresses the gap between obtaining access to a system and recognising that the subsequent activity is inappropriate.

Examples include:

- A compromised web application accessing customer records.
- An attacker using stolen credentials to access a database.
- A legitimate process being abused to transfer confidential information.
- Data being extracted gradually through many small requests.
- Data being distributed across multiple connections or remote destinations.
- An attacker attempting to disable or interfere with monitoring.
- A service behaving outside its intended operational boundaries.

The individual operations involved may be valid from an operating system or application perspective.

WatchTower is concerned with whether the resulting behaviour is appropriate for the machine and its configured security policies.

## 4. Primary Objectives

The following objectives define the overall purpose of WatchTower.

### 4.1 System visibility

Provide visibility into relevant activity occurring on a Linux machine.

This includes network activity, processes, services, data transfers and access to protected resources where the operating environment permits.

### 4.2 Behavioural monitoring

Identify activity that is inconsistent with authorised operational boundaries.

Monitoring should consider individual operations as well as cumulative behaviour over time.

### 4.3 Data protection

Prioritise the protection of confidential information.

WatchTower should aim to recognise and limit suspicious data extraction before substantial quantities of sensitive information can be removed.

### 4.4 Early warning

Raise meaningful security alerts when potentially unauthorised activity is identified.

Alerts should contain sufficient information to support investigation and an appropriate response.

### 4.5 Damage limitation

Support configurable protective responses that can reduce the impact of a security incident.

Depending on available capabilities and authorised policies, this may include restricting data transfers, limiting access to affected services or placing systems into a containment state.

### 4.6 Evidence preservation

Maintain structured security events and supporting evidence so that incidents can be investigated.

Evidence protection should remain an important consideration even when monitoring components fail or are subjected to interference.

### 4.7 Monitoring integrity

Detect attempts to disable, manipulate or conceal WatchTower monitoring.

The security system itself must be considered a potential target.

### 4.8 Operational visibility

Provide an active, understandable view of monitoring activity.

WatchTower should not be designed solely as an invisible background process. Its primary interactive mode should give an operator a live view of system activity, monitoring status, detections and alerts.

## 5. Fundamental Security Philosophy

WatchTower is based on the following principles.

### 5.1 Behaviour over identity

A process or user having legitimate access does not automatically make its actions legitimate.

Identity, ownership and authentication information should contribute to security decisions but must not independently establish trust.

### 5.2 Operational boundaries over known attacks

WatchTower should primarily identify activity that violates defined operational boundaries.

It is not intended to become another known-exploit detection engine, vulnerability scanner or malware signature database.

The system should be able to identify suspicious activity without needing prior knowledge of the particular exploit or technique used to initiate it.

### 5.3 Data confidentiality takes priority

Protecting confidential data is a primary objective.

Where a security incident threatens substantial data extraction, limiting that extraction may be more important than maintaining unrestricted service availability.

The exact response should depend on the configured security policy and operational requirements.

### 5.4 No single component establishes complete trust

No individual WatchTower component should be able to unilaterally declare the entire installation trustworthy.

Independent verification and monitoring are important architectural principles.

### 5.5 Detection and response are separate responsibilities

Identifying suspicious activity and deciding what action to take should be separate operations.

Detection should produce evidence and a security event. Response policies should determine whether an alert, restriction, containment action or human approval is appropriate.

### 5.6 Capability limitations must be visible

WatchTower must report what it can and cannot monitor in its current environment.

It must not claim complete visibility or protection where operating-system permissions, hosting restrictions or unavailable kernel facilities prevent it.

## 6. Project Components

The long-term WatchTower project consists of three principal components.

### 6.1 WatchTower — Sentinel

WatchTower is the primary monitoring and detection application.

Its responsibilities include:

- Monitoring network connections and traffic.
- Identifying associated processes and services where possible.
- Measuring data transfers.
- Monitoring access to protected resources where supported.
- Detecting activity outside configured boundaries.
- Generating and processing security events.
- Applying authorised response policies.
- Preserving security evidence.
- Reporting its operational state and monitoring capabilities.

WatchTower must be capable of operating independently without requiring WatchGhost or Watchdog.

It should also provide an active terminal interface for observing its operation.

### 6.2 WatchGhost — Guardian

WatchGhost is an independent local security monitoring component.

Its responsibilities are intended to include:

- Monitoring WatchTower availability.
- Detecting unexpected termination or communication failure.
- Independently checking executable and configuration integrity.
- Monitoring the integrity of the event registry.
- Detecting interference with important security components.
- Reporting security failures independently where possible.

WatchGhost is intended to strengthen the local security model and make interference with WatchTower more difficult to conceal.

### 6.3 Watchdog — Remote Overseer

Watchdog is an optional remote monitoring and assurance component.

Its responsibilities are intended to include:

- Monitoring multiple WatchTower installations.
- Receiving independently verifiable heartbeats.
- Detecting unexpected system disappearance or reboot.
- Receiving and preserving important security events remotely.
- Supporting independent monitoring between separately operated installations.

Watchdog should not be a mandatory dependency for ordinary WatchTower operation.

Its absence must, however, be reported as a reduction in independent remote monitoring and assurance.

## 7. Intended Operating Environments

WatchTower is intended for general Linux use rather than being restricted to production servers.

Supported deployment objectives include:

- Desktop Linux systems.
- Laptops.
- Developer workstations.
- General-purpose Linux machines.
- Virtual machines.
- Production servers.
- Small Linux devices.
- Restricted hosting environments.
- Shared hosting environments where sufficient monitoring access is available.

The same core application should operate across these environments.

Differences in available permissions and capabilities should be handled through modular monitoring integrations and capability detection.

Machine roles and deployment profiles should influence monitoring policies rather than require entirely separate products.

Where a restricted environment prevents a monitoring capability from operating, WatchTower should report that limitation accurately.

## 8. Scope of Monitoring and Integration

The long-term project may include monitoring of the following areas.

### 8.1 Network activity

- Listening TCP and UDP ports.
- Established connections.
- Local and remote endpoints.
- Connection ownership and associated processes where available.
- Incoming and outgoing traffic volumes.
- Aggregate traffic across multiple connections.

### 8.2 Processes and services

- Running processes.
- Executable identity and integrity.
- Process ownership.
- Service availability.
- Unexpected process behaviour.
- Changes to important services.

### 8.3 Data transfers

- Excessive inbound and outbound transfers.
- Per-process transfer volumes.
- Per-service transfer volumes.
- Per-destination transfer volumes.
- Aggregate transfer volumes.
- Sustained or distributed data extraction.
- Suspicious transfer patterns over configurable time windows.

### 8.4 Protected resources

Where suitable application or operating-system integrations exist:

- Database access.
- Database export operations.
- Sensitive file access.
- Web application data access.
- Large-scale record retrieval.
- Access to configured protected resources.

### 8.5 Security component integrity

- Unexpected component termination.
- Communication failures.
- Executable modification.
- Configuration tampering.
- Event registry modification.
- Evidence deletion.
- Monitoring blind spots.
- Unexpected system restarts.

### 8.6 Event and output architecture

WatchTower should provide a consistent internal mechanism for generating, processing and distributing monitoring information and security events.

Monitoring and detection components should not need to know how information is presented or which external destination receives it.

A common event/output dispatcher should route information to the appropriate destinations.

Potential destinations include:

- The interactive terminal interface.
- Persistent event and evidence storage.
- Local applications and monitoring integrations.
- Local machine-learning or behavioural analysis components.
- Remote monitoring services such as Watchdog.

The initial integration design should distinguish between consumers of monitoring information and applications authorised to control WatchTower.

Local applications should be able to receive permitted monitoring information through an independently defined local interface.

During the initial beta, the terminal interface will be the only interface authorised to issue WatchTower control commands. Local event consumers will not have control privileges.

The exact local communication protocol and future remote integration mechanisms will be defined separately. No particular REST API or transport protocol is mandated by this document.

### 8.7 Internal data representation

WatchTower should use its own strongly typed Go data structures to represent monitoring information, events, system states and commands.

These shared structures should be defined centrally and used consistently by the monitoring engine, detection components, event dispatcher and presentation layer.

Internal components should exchange structured data rather than relying on JSON strings, loosely typed maps or destination-specific representations.

External formats such as JSON may be generated when required by an output or integration interface.

The internal data model and external serialization formats should remain separate concerns.

## 9. Response and Damage Limitation

WatchTower is intended to progress beyond passive monitoring.

The longer-term system should support configurable responses to identified security events.

Potential responses include:

- Local and remote notifications.
- Administrator alerts.
- Network traffic restrictions.
- Outbound transfer throttling.
- Restrictions on sensitive services.
- Limiting access to protected resources.
- Temporary containment.
- Requiring human approval for sensitive operations.

Response actions must be controlled by explicit policies and supported capabilities.

Security responses should be appropriate to the severity and confidence of the detection.

WatchTower must avoid introducing unnecessary operational disruption through poorly configured or overly aggressive automated actions.

The availability of a response mechanism does not imply that WatchTower can enforce that response in every Linux environment.

## 10. What WatchTower Is Not Intended to Do

Clearly defining what is outside the project's responsibility is important.

WatchTower is not intended to:

### 10.1 Replace existing security tools

It complements existing security software rather than replacing firewalls, antivirus products, intrusion detection systems, vulnerability scanners or access-control mechanisms.

### 10.2 Become a vulnerability scanner

Identifying known software vulnerabilities is not a primary WatchTower responsibility.

Other specialised projects are better suited to maintaining vulnerability databases and scanning systems for known weaknesses.

### 10.3 Become a malware signature engine

WatchTower is not intended to maintain an exhaustive database of known malicious files or attack signatures.

Its primary focus is monitoring behaviour and enforcing operational boundaries.

### 10.4 Guarantee that a machine cannot be compromised

No monitoring application can guarantee that a machine is completely secure.

WatchTower must be presented as an additional security layer, not an absolute security guarantee.

### 10.5 Guarantee protection against unrestricted root or kernel compromise

Software operating within a compromised kernel or fully controlled root environment cannot independently guarantee its own integrity.

Stronger assurance requires independent trust mechanisms, external monitoring or hardware-supported capabilities where available.

### 10.6 Replace application security

WatchTower does not remove the need for secure application development, correct database permissions, authentication, authorisation or appropriate data-access controls.

Application integrations may provide additional visibility but do not replace secure application design.

### 10.7 Automatically treat every unusual operation as malicious

Unusual activity is not necessarily an attack.

WatchTower must distinguish between observations, suspected violations and confirmed security conditions.

Detection confidence, supporting evidence and configured policies should influence subsequent responses.

## 11. Beta Scope Versus Long-Term Scope

The long-term WatchTower vision is considerably larger than its initial implementation.

Development must therefore proceed through clearly defined milestones.

### 11.1 Initial beta objective

**WatchTower Beta 0.1 — Standalone Linux Data Transfer Monitoring**

The initial implementation will focus on a single detection capability: excessive data transfers.

WatchTower Beta 0.1 should be an active terminal application, not merely a background process that writes alerts to a log.

When launched, it should present an interactive terminal display that provides a live view of its operation.

The initial implementation should demonstrate:

- Standalone terminal operation.
- An interactive terminal interface.
- Live visual representations of monitoring activity.
- Clear presentation of monitoring status and available capabilities.
- Linux network activity discovery.
- Data transfer measurement.
- Excessive outbound transfer detection.
- Structured security event generation.
- Useful alerts and event details within the terminal interface.
- Basic evidence recording.
- Capability and limitation reporting.

A MySQL database export and subsequent data transfer will be a principal test scenario.

### 11.2 Event and output architecture

The event architecture should be established from the beginning, even though the initial beta will have a limited number of event types.

Monitoring and detection components should publish events through a common internal mechanism.

A central output or event dispatcher should then route those events to the appropriate destinations.

This separation is intended to allow future output mechanisms to be introduced without rewriting the monitoring and detection components.

The initial terminal interface will consume monitoring information through this common mechanism.

Future destinations may include local event consumers, persistent evidence storage and remote Watchdog connections.

The event structure should remain machine-readable internally. The external event representation and IPC protocol will be specified separately.

### 11.3 Terminal interface

The terminal interface is a first-class part of WatchTower's operational design.

It should provide meaningful visual representations of what WatchTower is observing rather than acting merely as a text log viewer.

The initial interface should focus on useful operational information, including:

- Monitoring status.
- Network activity.
- Data transfer volumes.
- Significant changes in activity.
- Detection alerts.
- Security events.
- Monitoring capability warnings.

The terminal interface should be implemented separately from the monitoring and detection logic.

It should be possible to replace or extend the presentation implementation without having to rewrite the monitoring engine.

The UI may be implemented in separate Go source files or packages while remaining compiled into the WatchTower executable.

The monitoring engine should provide structured information to the UI through clearly defined interfaces. The UI should not contain detection rules, traffic calculations or independent security decisions.

The initial interface does not need to implement the complete future terminal experience.

Advanced menus, configuration screens and more sophisticated visual presentation can be developed as the project progresses.

### 11.4 Command and control boundaries

During Beta 0.1, the terminal interface is the only authorised mechanism for issuing WatchTower control commands.

Local applications and external event consumers may receive monitoring information through authorised interfaces but must not be able to issue control commands through those interfaces.

A more sophisticated administrative or remote control interface may be considered in a future development stage.

Any future control interface must have its own authentication, authorisation and security requirements.

### 11.5 Internal data structures

The initial implementation should establish a common set of strongly typed Go data structures.

These structures should represent shared concepts such as:

- Network activity.
- Transfer statistics.
- Processes and services.
- Security events.
- Event severity.
- Monitoring capabilities.
- Operational states.
- Commands and responses.

The structures should be shared between relevant application components rather than independently recreated in each subsystem.

They should be designed to support future external representations, including JSON, without making those representations the internal data model.

### 11.6 Explicitly outside Beta 0.1

The following capabilities are not required for the initial beta:

- WatchGhost implementation.
- Watchdog implementation.
- Machine-readable JSON command-line output mode.
- Full application-level database monitoring.
- Comprehensive protected-resource monitoring.
- Machine-learning-based detection.
- Advanced automated containment.
- Complete multi-component integrity verification.
- A graphical interface.
- Advanced terminal menus and configuration management.
- A general-purpose external control API.

These capabilities remain part of the longer-term project where appropriate.

### 11.7 Future development

Future releases may introduce additional monitoring capabilities, stronger local and remote assurance, application integrations, advanced behavioural analysis and more extensive response mechanisms.

The addition of these capabilities must remain consistent with the fundamental security philosophy established in this document.

## 12. Development and Quality Objectives

WatchTower is intended to be a maintainable, modular and technically credible open-source project.

Development should prioritise:

- Go as the primary implementation language.
- Clear separation of responsibilities.
- Minimal unnecessary dependencies.
- Well-defined interfaces.
- Shared, strongly typed internal data structures.
- Structured and versioned events.
- A common event/output dispatch mechanism.
- Separation of monitoring, detection and presentation.
- Replaceable presentation implementations.
- Security-conscious configuration management.
- Automated functional and security testing.
- Reproducible builds.
- Documented installation and operation.
- Portability across supported Linux environments.
- Independent security review.

The project should also be designed so that developers and authorised AI agents can contribute without being able to silently weaken mandatory security requirements.

## 13. Long-Term Project Objective

The long-term objective is to develop WatchTower into a useful, reliable and widely deployable Linux security monitoring system.

The project should eventually be suitable for consideration by Linux distribution maintainers and organisations seeking an additional layer of visibility and damage limitation.

Distribution inclusion is an aspiration, not a guarantee or a requirement for the initial beta.

The quality of the project should be demonstrated through reliable operation, transparent security design, clear documentation, testing and independent review.

Ultimately, WatchTower should help answer three important questions:

1. What is happening on this machine?
2. Is that activity consistent with what this machine is authorised to do?
3. If something has gone wrong, what can we do to limit the damage and preserve the evidence?

## 14. Related Documents

This document establishes the overall project scope.

Detailed technical requirements and implementation decisions are maintained separately.

Related documentation includes:

- `README.md` — Project introduction and overview.
- `ARCHITECTURE.md` — Technical architecture.
- `THREAT_MODEL.md` — Threat model and security assumptions.
- `SECURITY_DESIGN.md` — Security and integrity design.
- `EVENT_CATALOGUE.md` — Security event definitions.
- `EVENT_SCHEMA.md` — Event representation and structure.
- `EVENT_REGISTRY.md` — Machine-readable event definitions.
- `BETA_REQUIREMENTS.md` — Initial beta requirements.
- `DETECTION_DESIGN.md` — Initial detection capability.
- `TEST_PLAN.md` — Functional and security testing.
- `ROADMAP.md` — Development milestones.

## 15. Document Maintenance

This document is a living project specification.

Its contents may be modified as development progresses, implementation details are tested, unforeseen issues arise or the project objectives evolve.

The current approved version represents the agreed direction at the time of approval. It is not intended to prevent reasonable changes based on technical evidence or practical experience.

Changes to fundamental security principles, project responsibilities or scope should be deliberate and documented.

Individual implementation details should normally be maintained in their respective technical specifications rather than unnecessarily expanding this document.

The project documentation should remain aligned with the actual implementation. Implemented, proposed and future capabilities must be clearly distinguished.

---

**WatchTower — Watch what happens, not just how they got in.**

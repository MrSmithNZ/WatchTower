
# WatchTower
<img width="1009" height="836" alt="Screenshot_2026-12-21_16-46-52" src="https://github.com/user-attachments/assets/dc18fd04-e18d-45c1-aa82-3fb735b67eb9" />

**Watch what happens, not just how they got in.**

WatchTower is an open-source Linux security monitoring project built around a simple principle:

**Activity outside authorised operational boundaries should be treated as potentially untrustworthy, regardless of how access was obtained.**

WatchTower is designed to act as an independent lookout for Linux systems. Its purpose is to observe system activity, identify behaviour that falls outside authorised boundaries, raise the alarm and help limit the damage when something goes wrong.

It is not intended to be a complete security solution or a guarantee that a machine cannot be compromised. No single application can provide that guarantee.

Instead, WatchTower concentrates on something equally important: recognising suspicious activity, preserving evidence and helping prevent a compromise from becoming a major data breach.

The objective is not simply to detect a breach. It is to limit the damage, preserve the evidence and make disabling the security system itself detectable.

> Watch what happens, not just how they got in.

---

## Project status

**Current stage: Initial development planning**

WatchTower is in its early development stage. The architecture, security principles, event definitions and initial development objectives are being established before implementation.

The first development milestone is a standalone Linux monitoring application focused on detecting excessive data transfers.

WatchTower is not yet intended for production security deployment. Features described as future capabilities are part of the proposed architecture and should not be interpreted as implemented functionality.

## The purpose of WatchTower

Modern security systems provide many important capabilities, including vulnerability scanning, intrusion detection, malware detection, access control and threat intelligence.

WatchTower is not intended to replace these systems or duplicate their primary responsibilities.

Its approach is different.

A system can be accessed using completely legitimate credentials and still be compromised.

An attacker might:

- Use stolen credentials to access a legitimate account.
- Exploit an application that already has authorised database access.
- Abuse a legitimate process to extract confidential information.
- Distribute data extraction across many connections or remote addresses.
- Modify security configurations or monitoring components to hide their activity.
- Operate slowly enough to remain below conventional per-connection traffic thresholds.

In many of these situations, individual operations may appear legitimate.

Authentication establishes who or what has access. It does not establish that every subsequent action is appropriate.

WatchTower focuses on observing what happens after access has been obtained.

It aims to identify activity that is inconsistent with the intended operation of the machine, regardless of whether the activity originates from a legitimate user, process or service.

## A different approach to security

WatchTower is based on the idea that we cannot know every possible exploit, attack technique or method an attacker might use.

Rather than attempting to identify every possible attack, WatchTower concentrates on defining and observing authorised behaviour.

A useful analogy is a referee in a sporting event.

A referee does not need to know every possible way someone might attempt to cheat. The referee needs to understand the rules, observe what happens and recognise when those rules are broken.

WatchTower applies a similar principle to system security.

It observes system activity and compares that activity against defined operational boundaries and security policies.

Known attack signatures and threat intelligence may provide useful additional information through integration with other tools, but identifying known exploits is not WatchTower's primary purpose.

**The system should not need to know how an attacker got in to recognise that what they are doing is not permitted.**

## What WatchTower is intended to achieve

The most important objective is protecting data when a system is compromised.

Detecting suspicious activity is valuable, but detection alone is not enough.

If an attacker gains access to a web application or database, the real damage may occur when confidential information is extracted.

WatchTower aims to identify suspicious activity early enough to support an appropriate response, restrict dangerous operations where possible and preserve evidence for investigation.

For example, if an attacker begins extracting customer records from a database, the goal is not merely to generate an alert after the transfer has completed.

The longer-term objective is to recognise the behaviour, raise an alarm and, where the available controls permit, limit or interrupt the extraction.

This means WatchTower is concerned with:

- Observing system and network behaviour.
- Identifying unusual or unauthorised data transfers.
- Recognising activity that falls outside configured operational boundaries.
- Preserving evidence of suspicious behaviour.
- Supporting appropriate responses to reduce potential damage.
- Detecting attempts to disable, manipulate or conceal security monitoring.

WatchTower is therefore best understood as a security lookout and damage-limitation system.

It does not guarantee that an attack will be prevented, but it aims to make attacks harder to conduct unnoticed and less damaging when they succeed.

## Design principles

The following principles guide the development of WatchTower.

### Behaviour over identity

A legitimate user, process or service can be compromised or abused. Authentication and ownership information are useful evidence, but they do not automatically establish that an operation is trustworthy.

### Boundaries over attack signatures

Security decisions should be based on authorised behaviour and operational constraints, not exclusively on a database of known attacks.

### Protect data first

Confidentiality and the prevention or limitation of unauthorised data extraction are primary objectives. Availability is important, but should not automatically take precedence over protecting sensitive information.

### Visibility and early warning

WatchTower should provide a clear picture of what is happening on a machine and make suspicious activity visible before it becomes a major incident.

### Preserve evidence

Security events should produce useful, structured evidence that can be investigated independently. Important evidence should remain available even when monitoring components fail or are compromised.

### Independent verification

No single component should be able to declare the entire WatchTower installation trustworthy.

Security components should independently verify one another where possible. The system should also make monitoring failures, unexpected termination and integrity problems visible.

### Defence in depth

WatchTower should operate independently in its basic configuration while supporting additional security components that provide stronger protection and independent verification.

### Honest capability reporting

Linux systems differ considerably in their available permissions, kernel capabilities and monitoring facilities.

WatchTower must identify which monitoring capabilities are available and clearly report limitations. It must never imply that it has visibility or control that it does not actually possess.

## Architecture overview

The longer-term WatchTower architecture consists of three cooperating components.

### WatchTower — Sentinel

The primary monitoring and detection application.

Responsibilities include:

- Monitoring network connections and traffic.
- Identifying processes and services associated with activity.
- Measuring data transfers and detecting abnormal volumes.
- Monitoring access to protected resources where supported.
- Processing security events.
- Applying configured response policies.
- Recording structured evidence.

WatchTower is intended to operate on a wide range of Linux machines, including desktops, laptops, workstations, virtual machines and servers.

### WatchGhost — Guardian

An independent local security component.

Its intended responsibilities include:

- Monitoring WatchTower availability and integrity.
- Detecting unexpected termination or loss of communication.
- Independently checking important security definitions and configuration integrity.
- Reporting failures that the primary monitoring process may not be able to report itself.

WatchGhost is intended to provide additional protection against interference with the primary monitoring application.

### Watchdog — Remote Overseer

An optional remote monitoring component.

Its intended responsibilities include:

- Monitoring multiple WatchTower installations.
- Receiving independently verifiable heartbeats and security events.
- Detecting unexpected disappearance or reboot of monitored machines.
- Maintaining independent copies of important security evidence.
- Supporting communication between independently operated monitoring installations.

Watchdog is optional. WatchTower must remain useful without it, although standalone operation cannot provide the same level of independent remote assurance.

## Initial development objective

The first development milestone is deliberately small.

**WatchTower Beta 0.1 — Standalone Linux Data Transfer Monitoring**

The initial implementation will focus on one important security capability: identifying excessive data transfers.

This provides a practical foundation for developing the monitoring engine, event system, evidence recording and terminal interface.

The initial objectives are to:

- Run WatchTower independently from a Linux terminal.
- Discover available network monitoring capabilities.
- Observe and measure network data transfers.
- Identify excessive outbound data transfers.
- Generate structured security events.
- Display events in a human-readable format.
- Provide machine-readable JSON output suitable for automation and AI-assisted analysis.
- Preserve useful evidence for subsequent investigation.
- Clearly report monitoring capabilities and limitations.

A MySQL database export and subsequent data transfer will be an important test scenario.

The initial implementation will not attempt to build the entire WatchTower architecture. WatchGhost, Watchdog, machine learning and advanced automated response capabilities will be developed as later milestones.

## Linux support

WatchTower is intended to support a broad range of Linux environments rather than being limited to conventional servers.

Potential deployment environments include:

- Desktop Linux systems.
- Laptops.
- Developer workstations.
- General-purpose Linux machines.
- Virtual machines.
- Production servers.
- Small Linux devices.
- Restricted or shared hosting environments where sufficient monitoring access is available.

Different environments provide different levels of visibility and control.

The architecture will therefore use capability detection and modular Linux integration rather than assuming that every system has the same services, permissions or kernel facilities.

## Technology

The primary implementation language is **Go**.

Go provides a suitable foundation for a portable Linux security application, with support for concurrency, efficient resource usage, static compilation and system-level integration.

The project will favour:

- Small, well-defined components.
- Clear interfaces between monitoring and detection.
- Structured and versioned event definitions.
- Explicit security boundaries.
- Automated testing.
- Documented behaviour.
- Minimal unnecessary dependencies.

The implementation should remain understandable, maintainable and suitable for long-term development.

## Open-source development

WatchTower is intended to become a community-driven open-source security project.

Development will prioritise:

- Transparent design decisions.
- Documented security assumptions.
- Reproducible builds.
- Thorough testing.
- Responsible vulnerability reporting.
- Clear contribution guidelines.
- Independent security review.

AI-assisted development and adversarial testing may be used to help identify weaknesses. Such testing must take place in controlled, authorised environments, and proposed changes must not be allowed to weaken mandatory security requirements or bypass independent review.

## Project roadmap

The project is expected to develop through several broad stages.

| Stage | Objective |
|---|---|
| Documentation | Establish architecture, threat model, security principles and requirements. |
| Initial implementation | Build the standalone monitoring engine and excessive-transfer detection. |
| Beta 0.1 | Demonstrate reliable monitoring, detection, event reporting and evidence recording. |
| Local security expansion | Introduce WatchGhost and stronger local integrity verification. |
| Remote assurance | Develop Watchdog and independent evidence monitoring. |
| Advanced detection | Introduce broader behavioural analysis and carefully controlled machine learning. |
| Mature release | Expand platform support, response capabilities, integrations and distribution readiness. |

The roadmap will evolve as implementation and testing reveal what is practical and necessary.

## Contributing

Contribution guidelines and development procedures will be published as the project progresses.

Security-related changes require particular care. Contributions must not silently weaken mandatory security controls, remove required tests or compromise the independent verification model.

## Licence

The project licence and copyright notices will be established before the first public source-code release.

---

**WatchTower — Watch what happens, not just how they got in.**

# MODULE_DESIGN.md

**Project:** WatchTower  
**Document:** Module Design  
**Version:** 0.1  
**Status:** Draft — Under Review

## 1. Purpose

This document defines the proposed modular structure of WatchTower, the responsibilities of its major modules, and the principles governing how those modules interact and evolve.

The intention is to establish a simple and adaptable foundation without prematurely defining every implementation detail.

WatchTower is expected to grow. New monitoring backends, detection capabilities, event types, policies, storage mechanisms and user interfaces may be introduced over time. The architecture must allow these developments without requiring unnecessary changes to the entire application.

This document describes the initial design direction. It does not require every proposed module or capability to be implemented in Beta 0.1.

## 2. Core Design Principles

### 2.1 Evolution

Evolution is a fundamental principle of WatchTower.

Modules should be designed so they can be improved, extended, adapted or replaced as the project develops.

The architecture should support:

- Adding new monitoring collectors without rewriting detection logic.
- Adding new detection capabilities without changing the monitoring infrastructure unnecessarily.
- Adding event types without restructuring the event management system.
- Improving or replacing storage implementations without changing detection routines.
- Replacing or extending the terminal interface without embedding interface logic into monitoring or detection.
- Introducing future integrations without making them mandatory dependencies of the standalone application.

Evolution should be incremental. Existing functionality should continue to work while new capabilities are developed and tested.

### 2.2 Simplicity

The simplest effective solution should be preferred.

WatchTower should avoid unnecessary abstraction, excessive package fragmentation, complicated dependency systems and speculative frameworks.

A design should solve an actual requirement or provide a clear architectural benefit. Flexibility alone is not sufficient justification for adding complexity.

Where a straightforward implementation is reliable and maintainable, it should be preferred over a more elaborate alternative.

### 2.3 Separation of Responsibilities

Each module should have a clearly defined responsibility.

A module should not take on unrelated responsibilities simply because it is convenient to do so.

For example:

- Collectors acquire observations; they do not decide whether activity is malicious.
- Detection routines evaluate observations; they do not acquire data through their own hidden polling mechanisms.
- Event management handles event creation and distribution; it does not implement terminal presentation.
- The terminal interface presents information and accepts authorised user commands; it does not contain detection logic.
- Storage records information; it does not make security decisions.

### 2.4 Loose Coupling

Modules should depend on clearly defined behaviour rather than the internal implementation of other modules.

Where practical, modules should communicate through small interfaces and well-defined data structures.

A change inside one module should not require unrelated modules to be rewritten.

### 2.5 Strong Internal Design

Internal Go structures should favour readability, strong typing and ease of development.

Internal structures are implementation details. They do not need to mirror external JSON formats or database schemas.

External interfaces must be explicitly defined and validated at their boundaries.

### 2.6 Honest Capability Reporting

Modules must report whether they are operational and what capabilities they provide.

If a monitoring backend is unavailable, WatchTower may use another suitable backend where possible. However, it must report any resulting reduction in monitoring coverage or reliability.

A fallback must never be represented as providing capabilities it does not actually have.

## 3. High-Level Module Structure

The initial logical structure is:

1. Application Lifecycle
2. System Discovery and Capabilities
3. Monitoring Coordination
4. Monitoring Collectors
5. Observation Management
6. Detection Engine
7. Policy Evaluation
8. Event Management
9. Event Registry
10. Evidence and Storage
11. Response Management
12. Configuration Management
13. Terminal Interface
14. Linux Platform Integration

These are logical responsibilities, not a requirement to create fourteen separate Go packages immediately.

Packages should be introduced where they provide a useful boundary. Closely related functionality may remain together when separating it would add complexity without a clear benefit.

## 4. Module Responsibilities

### 4.1 Application Lifecycle

Responsible for starting, coordinating and shutting down WatchTower.

Responsibilities:

- Initialise required modules.
- Load and validate configuration.
- Initialise the event registry.
- Discover available system capabilities.
- Start monitoring and detection.
- Start the terminal interface.
- Coordinate orderly shutdown.
- Handle startup failures and report unavailable functionality.

The application lifecycle module should coordinate the system rather than contain the implementation of monitoring or detection.

### 4.2 System Discovery and Capabilities

Responsible for identifying the environment in which WatchTower is running.

Responsibilities:

- Identify relevant operating system and kernel information.
- Discover available monitoring facilities.
- Determine permissions and privileges.
- Identify available system resources and relevant services.
- Report capability limitations.
- Make capability information available to other modules.

Discovery should distinguish between a capability being available, unavailable, partially available or not yet verified.

### 4.3 Monitoring Coordination

Responsible for coordinating monitoring activity.

Responsibilities:

- Start and stop monitoring collectors.
- Manage collector lifecycles.
- Coordinate collection intervals and scheduling.
- Receive observations from collectors.
- Maintain monitoring status.
- Detect collector failures and unexpected interruptions.
- Report changes in monitoring coverage.
- Ensure that monitoring continues where possible when an individual collector fails.

The coordinator should not contain the detailed implementation of individual monitoring methods.

Polling and scheduling should be managed centrally where appropriate, rather than independently implemented by every detection routine.

### 4.4 Monitoring Collectors

Collectors acquire information from the operating system and available monitoring facilities.

Potential collectors include:

- `/proc` filesystem monitoring.
- Netlink and INET_DIAG network socket monitoring.
- eBPF-based monitoring.
- Netfilter accounting.
- Filesystem activity monitoring.
- Other Linux monitoring facilities introduced in the future.

Each collector should:

- Have a clearly defined data acquisition responsibility.
- Report its availability and capabilities.
- Produce observations in the common observation format.
- Report errors and interruptions.
- Identify the source and reliability of its observations.
- Avoid making security decisions.

Collectors should be independent wherever practical. A new collector should be addable without requiring detection routines to understand its underlying technology.

Not every collector is required for Beta 0.1.

### 4.5 Observation Management

Responsible for providing a consistent representation of information collected from different monitoring backends.

Observations should retain useful context, including where available:

- Observation timestamp.
- Collection source and method.
- Observation type.
- Process identity.
- Network connection information.
- Data transfer counters.
- File or resource information.
- Reliability and attribution information.
- Additional observation-specific attributes.

The observation model should be sufficiently general to accommodate future monitoring capabilities without needing a different central data structure for every observation type.

Observations from different collectors may describe the same underlying activity. The system must account for this to avoid double-counting transfers or generating duplicate detections.

### 4.6 Detection Engine

Responsible for evaluating observations and identifying activity that meets defined detection criteria.

The detection engine should support independent detection routines.

Examples include:

- Excessive outbound data transfer.
- Unusual connection frequency.
- Suspicious short-lived connections.
- Access to protected resources.
- Suspicious combinations of process, file and network activity.
- Attempts to interfere with security components.

Each detection capability should have a clearly defined responsibility and be independently testable.

Detection routines should consume observations and relevant shared context. They should not implement their own independent operating-system polling mechanisms.

The detection engine should coordinate detection routines and provide a consistent way to report their results.

Adding a new detection capability should not require rewriting the central monitoring coordinator.

### 4.7 Policy Evaluation

Responsible for evaluating configured rules and thresholds against relevant activity.

Policies may eventually apply at different levels, including:

- Individual connections.
- Processes.
- Destinations.
- Protected resources.
- Global system activity.

Policy evaluation should be separate from the underlying detection mechanism.

This allows the same detection capability to be used with different thresholds or operational policies.

Policy evaluation should also distinguish between warning conditions and conditions that request a response.

### 4.8 Event Management

Responsible for creating, managing and distributing WatchTower events.

Responsibilities:

- Create events from detection results and important system conditions.
- Validate event types against the event catalogue.
- Apply consistent event metadata and severity.
- Distribute events to registered consumers.
- Preserve event context and relevant evidence references.
- Avoid unnecessary duplicate events.
- Support future event consumers.

Event management should not depend on a particular terminal interface or storage implementation.

Consumers may include the terminal interface, evidence storage and future external integrations.

The internal event model should remain generic rather than requiring a separate Go structure for every event type.

### 4.9 Event Registry

Responsible for loading and validating the JSON event registry.

Responsibilities:

- Load the registry.
- Validate its structure and contents.
- Verify authenticity and integrity.
- Enforce the minimum accepted registry version.
- Protect mandatory core event definitions.
- Report unexpected changes or validation failures.

The mandatory core event definitions must remain compiled into WatchTower and cannot be weakened by registry configuration.

Registry management should be sufficiently independent that its integrity can be checked by WatchGhost in a future implementation.

### 4.10 Evidence and Storage

Responsible for preserving events, observations and other information required for investigation.

The initial local storage implementation is expected to use SQLite.

Responsibilities:

- Persist events and relevant evidence.
- Record timestamps and associated context.
- Support historical queries.
- Preserve information required for investigation.
- Handle storage failures and report them.
- Apply configured retention policies when implemented.

Storage should be accessed through a defined boundary so the underlying database implementation can evolve without requiring changes to detection routines.

Binary storage formats should not be introduced merely to obscure the contents of evidence.

### 4.11 Response Management

Responsible for carrying out actions requested by policy evaluation.

Potential future responses include:

- Increasing monitoring intensity.
- Preserving additional evidence.
- Blocking or restricting network activity.
- Terminating a process.
- Other configured containment actions.

Detection routines should not directly perform system-changing actions.

A detection result should be evaluated by policy, and any requested response should be passed to the response management module.

This separation allows detection capabilities to evolve independently from response mechanisms.

The precise response capabilities authorised for Beta 0.1 will be defined in the Beta requirements and implementation design.

### 4.12 Configuration Management

Responsible for loading, validating and providing WatchTower configuration.

Configuration may eventually cover:

- Monitoring settings.
- Detection thresholds.
- Protected resources.
- Policy rules.
- Evidence retention.
- Response settings.
- Terminal interface preferences.

Configuration should be validated before being applied.

Security-sensitive configuration changes must be detectable and must not silently weaken mandatory security requirements.

### 4.13 Terminal Interface

Responsible for presenting WatchTower's operational state and allowing authorised local interaction.

Responsibilities:

- Present monitoring and detection status.
- Display events and alerts.
- Show active monitoring capabilities and limitations.
- Provide access to relevant historical information.
- Accept authorised user commands.
- Display errors and degraded operating conditions.

The terminal interface must not contain monitoring or detection logic.

It should communicate with the application through defined commands and data interfaces.

For Beta 0.1, the terminal interface is the authorised control interface. External consumers are read-only.

### 4.14 Linux Platform Integration

Responsible for shared Linux-specific functionality required by other modules.

Examples may include:

- Process information.
- System and kernel information.
- File and directory operations.
- Linux permissions and privilege information.
- Access to kernel monitoring interfaces.

This module should provide reusable operating-system functionality without becoming a general collection of unrelated helper functions.

Monitoring collectors may use platform-specific implementations where necessary.

## 5. Module Interaction

The intended high-level information flow is:

1. Application Lifecycle starts the system.
2. System Discovery identifies available capabilities.
3. Monitoring Coordination starts suitable collectors.
4. Collectors acquire information and produce observations.
5. Observation Management normalises and manages those observations.
6. Detection routines evaluate relevant observations.
7. Policy Evaluation determines whether configured warning or action conditions have been met.
8. Event Management creates and distributes the resulting events.
9. Evidence and Storage preserve relevant information.
10. The Terminal Interface presents events and operational status.
11. Response Management carries out authorised actions when requested.

This is a logical flow, not a requirement that every observation must pass through every module.

For example, an important component-integrity failure may generate an event without requiring network observations or a data-transfer detection routine.

## 6. Dependency and Interaction Rules

The following rules should guide module implementation:

- Collectors must not depend on detection routines.
- Detection routines must not depend on a particular collector implementation.
- Detection routines must not directly control the terminal interface.
- Detection routines must not directly write to the database.
- Event management must not depend on terminal presentation.
- Storage must not make detection or policy decisions.
- The terminal interface must not contain security decision logic.
- Response actions must be separate from detection.
- Configuration must not be able to weaken mandatory compiled-in security requirements.
- Shared data structures should be defined in a location that avoids circular package dependencies.

Dependencies should flow through clear interfaces and data contracts. Circular dependencies should not be introduced.

## 7. Initial Go Directory Structure

The following is a proposed starting structure. It is deliberately conservative and should evolve as implementation reveals the need for additional boundaries.

```text
watchtower/
├── cmd/
│   └── watchtower/
│       └── main.go
│
├── internal/
│   ├── application/
│   ├── system/
│   ├── monitoring/
│   │   ├── collectors/
│   │   └── observation/
│   ├── detection/
│   ├── policy/
│   ├── events/
│   ├── registry/
│   ├── evidence/
│   ├── response/
│   ├── configuration/
│   ├── terminal/
│   └── platform/
│       └── linux/
│
├── configs/
│   └── event_registry.json
│
├── tests/
│   └── integration/
│
├── docs/
│
├── go.mod
├── go.sum
├── LICENSE
├── NOTICE
└── README.md
```

This structure is a starting point, not a fixed requirement.

For example, individual collectors may later be separated into packages such as `proc`, `netlink`, `ebpf` and `netfilter` when their implementations justify that separation.

Likewise, a module should not be split into multiple packages simply because it has several source files.

Go's package structure should reflect meaningful responsibility and dependency boundaries.

## 8. Module Evolution and Compatibility

Modules should evolve through small, deliberate changes.

When changing a module:

- Preserve existing behaviour unless a change is intentional.
- Identify other modules affected by the change.
- Maintain compatibility with established interfaces where practical.
- Add or update tests.
- Update relevant documentation.
- Record significant architectural changes.
- Remove obsolete code when it is safe to do so.

New functionality should normally be introduced alongside existing functionality, tested, and then adopted when it has demonstrated its value.

A new monitoring backend, for example, should be tested against the existing observation model before changes to that model are considered necessary.

The architecture must not become trapped by early design decisions, but neither should it be destabilised by unnecessary redesign.

## 9. Simplicity and Avoiding Overengineering

The following practices should be avoided:

- Creating packages that contain only trivial wrappers without a clear purpose.
- Introducing plugin frameworks before runtime extensibility is required.
- Creating a separate interface for every individual function.
- Building generic frameworks to solve hypothetical future problems.
- Duplicating common functionality across collectors or detection routines.
- Allowing modules to grow into large collections of unrelated responsibilities.
- Creating unnecessary layers between straightforward operations.

Abstraction should be introduced when it solves a real problem, removes duplication, establishes a useful boundary or enables a demonstrated future requirement.

The objective is not the smallest possible codebase. It is the simplest architecture that remains understandable, testable, reliable and capable of evolution.

## 10. Testing and Module Independence

Modules should be testable independently wherever practical.

Testing should include:

- Unit tests for individual module behaviour.
- Interface tests where modules interact.
- Integration tests for important workflows.
- Failure tests for unavailable collectors and dependencies.
- Tests for degraded capability reporting.
- Tests to ensure multiple collectors do not double-count the same activity.
- Regression tests when existing module behaviour changes.

The complete application must also be tested to verify that the modules work together as intended.

## 11. Code Quality

All modules must follow the WatchTower development standards.

Code should use descriptive, self-explanatory names for packages, types, variables, functions and methods.

Prefer explicit control flow and small, focused functions over compressed or clever implementations.

A contributor should be able to understand the purpose and behaviour of a module without having to reverse-engineer its internal implementation.

Code that is difficult to understand should not be accepted merely because it appears to work.

## 12. Future Components

The architecture should leave room for future components, including:

- WatchGhost integration.
- Watchdog communication.
- External read-only data consumers.
- Additional monitoring backends.
- Additional detection capabilities.
- Advanced statistical analysis.
- Additional user interfaces.
- Optional integrations with other security systems.

These possibilities should influence the design of appropriate boundaries, but should not create unnecessary implementation dependencies in Beta 0.1.

WatchTower must remain useful as a standalone application.

## 13. Document Governance

This document describes the current proposed module architecture.

It should be updated as implementation and testing reveal better ways to organise the system.

Significant changes to module responsibilities, dependencies or architectural boundaries should be reviewed and documented before implementation where practical.

The principle of evolution does not mean that architecture is uncontrolled. It means the architecture is deliberately designed to adapt while preserving reliability and simplicity.

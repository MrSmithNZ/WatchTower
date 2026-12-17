# GO_DATA_STRUCTURES.md

**Project:** WatchTower  
**Document:** Internal Go Data Structures  
**Version:** 0.1  
**Status:** Draft — Under Review

## 1. Purpose

This document defines the initial internal Go data structures used by WatchTower.

The objective is to establish a small set of reusable, strongly typed structures that can support the current Beta requirements while allowing the project to evolve.

The structures described here are internal implementation details. They are not the external JSON schema, database schema or a public API.

The external JSON schema is defined separately in `EVENT_SCHEMA.md`.

The initial design should favour:

- Readability.
- Strong typing.
- Clear meanings for fields.
- Reusable structures.
- Simple implementation.
- Future extensibility.
- Backwards compatibility.

The structures should contain the core information that WatchTower is most likely to need. We should avoid adding speculative fields simply because they might conceivably become useful in the future.

## 2. Data Structure Evolution

Evolution is a fundamental design principle of WatchTower.

The internal data structures must be designed to accommodate new requirements without repeatedly breaking existing functionality.

The following rules apply to established core structures.

### 2.1 Additive Changes

Once a field has been introduced and adopted into an established structure:

- New fields may be added.
- Existing fields must not be removed.
- Existing fields must not be repurposed.
- The meaning of an existing field must not change.
- The data type of an existing field must not change.
- Deprecated fields must remain available.
- New fields should not make existing functionality dependent on information that older implementations did not provide.

If a field is no longer required, it should be marked as deprecated rather than removed.

### 2.2 Extension Fields

Some future requirements cannot reasonably be predicted.

Where appropriate, structures should include an `Attributes` field to accommodate additional information without continually changing the core structure.

This field must not replace strongly typed fields for common information.

Information used frequently for detection, correlation or policy decisions should have an explicit field whenever practical.

### 2.3 Changes Requiring New Structures

If a future requirement cannot be accommodated safely by adding fields, a new supporting structure may be introduced.

Existing structures should retain their original meaning and remain usable.

Any significant change to established structures should be documented and tested.

### 2.4 Go Implementation Considerations

The structures are internal Go implementation details and should normally be constructed using named fields rather than positional composite literals.

This reduces the risk of problems when new fields are introduced.

The append-only rule is an architectural compatibility requirement, not a reason to retain unsafe or misleading implementations without review. Any exceptional migration must be explicitly documented and approved.

## 3. Core Data Concepts

WatchTower should distinguish between the following concepts:

| Concept | Meaning |
|---|---|
| Observation | Information acquired from a monitoring collector. |
| Event | An occurrence WatchTower records or reports. |
| Detection Result | A conclusion produced by a detection routine. |
| Policy Decision | A decision about whether a detection result requires a warning or response. |
| Response Request | A request to carry out an authorised action. |
| Collector Status | The operational state and capabilities of a monitoring collector. |

These concepts must remain distinct.

For example, a collector may observe a large network transfer. A detection routine may determine that the transfer exceeds a configured threshold. Policy evaluation may then decide that a warning or response is required.

The observation, detection result, event and policy decision are related, but they are not interchangeable.

## 4. Common Supporting Structures

### 4.1 Process Identity

Process identity should be represented consistently throughout WatchTower.

A PID alone is insufficient because Linux can reuse process IDs. The process start time should therefore be retained whenever available.

Initial proposed structure:

```go
type ProcessIdentity struct {
    PID              int
    ProcessStartTime time.Time
    ParentPID        int
    Name             string
    ExecutablePath   string
}
```

Field meanings:

- `PID`: Operating system process identifier. Zero means unavailable or unknown.
- `ProcessStartTime`: Time the process instance started. A zero time means unavailable.
- `ParentPID`: Parent process identifier. Zero means unavailable or unknown.
- `Name`: Process name.
- `ExecutablePath`: Executable path associated with the process.

The combination of PID and process start time should be used when identifying a particular process instance.

Names and executable paths provide useful context but should not be treated as proof of process identity.

### 4.2 Network Context

Network information should be represented independently of any particular monitoring backend.

Initial proposed structure:

```go
type NetworkContext struct {
    SourceIP        netip.Addr
    DestinationIP   netip.Addr
    SourcePort      uint16
    DestinationPort uint16
    Protocol        NetworkProtocol
    Direction       NetworkDirection
    BytesSent       uint64
    BytesReceived   uint64
    Measurement     NetworkMeasurement
}
```

The supporting types:

```go
type NetworkProtocol string

const (
    NetworkProtocolUnknown NetworkProtocol = "unknown"
    NetworkProtocolTCP     NetworkProtocol = "tcp"
    NetworkProtocolUDP     NetworkProtocol = "udp"
    NetworkProtocolICMP    NetworkProtocol = "icmp"
    NetworkProtocolOther   NetworkProtocol = "other"
)

type NetworkDirection string

const (
    NetworkDirectionUnknown  NetworkDirection = "unknown"
    NetworkDirectionInbound  NetworkDirection = "inbound"
    NetworkDirectionOutbound NetworkDirection = "outbound"
    NetworkDirectionLocal    NetworkDirection = "local"
)

type NetworkMeasurement string

const (
    NetworkMeasurementUnknown    NetworkMeasurement = "unknown"
    NetworkMeasurementDelta      NetworkMeasurement = "delta"
    NetworkMeasurementCumulative NetworkMeasurement = "cumulative"
    NetworkMeasurementAggregate  NetworkMeasurement = "aggregate"
)
```

Field meanings:

- `SourceIP`: Source IP address, when available.
- `DestinationIP`: Destination IP address, when available.
- `SourcePort`: Source port.
- `DestinationPort`: Destination port.
- `Protocol`: Network protocol.
- `Direction`: Direction of the observed traffic.
- `BytesSent`: Bytes sent in the measurement.
- `BytesReceived`: Bytes received in the measurement.
- `Measurement`: Identifies whether byte values represent a change, cumulative counter or aggregate measurement.

Invalid `netip.Addr` values indicate that an address is unavailable.

The measurement type is important. A cumulative counter must not be treated as a new transfer amount every time it is observed.

Collectors and detection routines must account for counter resets, repeated observations and overlapping monitoring sources to avoid double-counting traffic.

### 4.3 Resource Context

Resource context provides information about a file or other system resource involved in an observation or event.

Initial proposed structure:

```go
type ResourceContext struct {
    Path      string
    Operation ResourceOperation
}

type ResourceOperation string

const (
    ResourceOperationUnknown  ResourceOperation = "unknown"
    ResourceOperationOpen     ResourceOperation = "open"
    ResourceOperationRead     ResourceOperation = "read"
    ResourceOperationWrite    ResourceOperation = "write"
    ResourceOperationExecute  ResourceOperation = "execute"
    ResourceOperationMetadata ResourceOperation = "metadata"
    ResourceOperationDelete   ResourceOperation = "delete"
    ResourceOperationChange   ResourceOperation = "change"
)
```

This provides a common starting point for future protected-resource monitoring.

The structure describes the resource and operation. Whether the resource is protected, and what policy applies to it, should be determined separately.

## 5. Observation Structure

An observation represents information acquired from the operating system or another monitoring source.

Observations should preserve their origin so that WatchTower can distinguish direct measurements from inferred or aggregate information.

Initial proposed structure:

```go
type Observation struct {
    ObservationID   string
    ObservedAt      time.Time
    ObservationType string

    Source      ObservationSource
    Process     *ProcessIdentity
    Network     *NetworkContext
    Resource    *ResourceContext

    Attributes map[string]any
}
```

Supporting structure:

```go
type ObservationSource struct {
    CollectorName string
    Backend       string
    Method        string
    Reliability   ObservationReliability
}

type ObservationReliability string

const (
    ObservationReliabilityUnknown   ObservationReliability = "unknown"
    ObservationReliabilityDirect    ObservationReliability = "direct"
    ObservationReliabilityInferred  ObservationReliability = "inferred"
    ObservationReliabilityAggregate ObservationReliability = "aggregate"
)
```

Field meanings:

- `ObservationID`: Unique identifier for the observation.
- `ObservedAt`: Time the activity or condition was observed.
- `ObservationType`: Identifies the kind of observation.
- `Source`: Identifies the collector and collection method.
- `Process`: Associated process information, when available.
- `Network`: Associated network information, when available.
- `Resource`: Associated file or resource information, when available.
- `Attributes`: Additional observation-specific information.

The optional context structures use pointers so that the absence of context is distinguishable from an empty context.

An observation does not necessarily need process, network and resource information. For example, a system-level observation may have none of these.

The observation structure must not assume that every collector can provide the same level of information.

## 6. Event Structure

An event represents something WatchTower wants to record, report or alert on.

All event types should use one generic internal Go structure.

The event catalogue identifies the meaning of each event through its `EventType`.

Initial proposed structure:

```go
type Event struct {
    EventID   string
    EventType string
    Timestamp time.Time
    Severity  EventSeverity
    Source    string
    Message   string

    Process  *ProcessIdentity
    Network  *NetworkContext
    Resource *ResourceContext

    ObservationIDs   []string
    EvidenceReferences []string

    Attributes map[string]any
}
```

Supporting severity type:

```go
type EventSeverity string

const (
    EventSeverityInfo     EventSeverity = "info"
    EventSeverityNotice   EventSeverity = "notice"
    EventSeverityWarning  EventSeverity = "warning"
    EventSeverityHigh     EventSeverity = "high"
    EventSeverityCritical EventSeverity = "critical"
)
```

Field meanings:

- `EventID`: Unique event identifier.
- `EventType`: Event catalogue identifier, for example `network.transfer.excessive`.
- `Timestamp`: Time associated with the event.
- `Severity`: Event severity.
- `Source`: Module or component that generated the event.
- `Message`: Human-readable event description.
- `Process`: Associated process information, when available.
- `Network`: Associated network information, when available.
- `Resource`: Associated resource information, when available.
- `ObservationIDs`: Observations supporting the event.
- `EvidenceReferences`: References to separately preserved evidence.
- `Attributes`: Additional event-specific information.

The event structure deliberately contains common context fields.

This allows events to retain useful process, network and resource information even when the event types differ.

For example, an event concerning an unexpected executable may contain process context but no network context. An excessive transfer event may contain both process and network context.

We should not create separate Go event structures for each catalogue entry.

## 7. Detection Result Structure

A detection result represents the conclusion of a detection routine.

It should preserve enough information to explain why the detection routine reached its conclusion.

Initial proposed structure:

```go
type DetectionResult struct {
    DetectionID   string
    DetectorName  string
    RuleID        string
    DetectedAt    time.Time
    Severity      EventSeverity
    Summary       string

    ObservationIDs []string

    Process  *ProcessIdentity
    Network  *NetworkContext
    Resource *ResourceContext

    Attributes map[string]any
}
```

Field meanings:

- `DetectionID`: Unique identifier for the detection result.
- `DetectorName`: Name of the detection routine.
- `RuleID`: Identifier of the rule or condition that matched, when applicable.
- `DetectedAt`: Time the detection was made.
- `Severity`: Severity associated with the detected condition.
- `Summary`: Explanation of the detection.
- `ObservationIDs`: Observations supporting the result.
- `Process`: Associated process information.
- `Network`: Associated network information.
- `Resource`: Associated resource information.
- `Attributes`: Additional detection-specific information.

Detection severity describes the seriousness of the detected condition. It does not itself determine which response action should be taken.

The detection result should be suitable for conversion into one or more events by Event Management.

## 8. Policy Decision Structure

A policy decision records the outcome of evaluating a detection result against configured policies.

Initial proposed structure:

```go
type PolicyDecision struct {
    DecisionID  string
    DetectionID string
    PolicyID    string
    DecidedAt   time.Time
    Outcome     PolicyOutcome
    Reason      string
}

type PolicyOutcome string

const (
    PolicyOutcomeNoAction        PolicyOutcome = "no_action"
    PolicyOutcomeWarning         PolicyOutcome = "warning"
    PolicyOutcomeRequestResponse PolicyOutcome = "request_response"
)
```

The policy decision is deliberately separate from the detection result.

This allows the same detection result to produce different outcomes under different configurations.

For example, a transfer may generate a warning under one policy and request a response under another.

The policy decision does not itself perform the response.

## 9. Collector Status Structure

Collectors must report their operational state and capabilities.

Initial proposed structure:

```go
type CollectorStatus struct {
    CollectorName  string
    Backend        string
    State          CollectorState
    Capabilities   []string
    CoverageGaps   []string
    LastObservation time.Time
    LastError      string
}

type CollectorState string

const (
    CollectorStateUnknown   CollectorState = "unknown"
    CollectorStateStarting  CollectorState = "starting"
    CollectorStateRunning   CollectorState = "running"
    CollectorStateDegraded  CollectorState = "degraded"
    CollectorStateStopped   CollectorState = "stopped"
    CollectorStateFailed    CollectorState = "failed"
)
```

This information allows the Monitoring Coordinator and Terminal Interface to report:

- Which collectors are running.
- Which capabilities are available.
- Which capabilities are degraded.
- Which monitoring coverage gaps exist.
- When the collector last produced an observation.
- Whether the collector has encountered an error.

A collector being operational does not necessarily mean it provides complete monitoring coverage.

## 10. Use of Attributes

The `Attributes` map provides flexibility for information specific to a particular observation, event or detection result.

For example:

```go
attributes := map[string]any{
    "transfer_threshold": uint64(104857600),
    "transfer_window":    "5m",
    "destination_name":   "example.internal",
}
```

Attributes should be used for information that does not justify a common strongly typed field.

They must not become a substitute for proper data modelling.

Where a particular field becomes important across multiple detection routines or modules, it should be considered for promotion into a strongly typed structure.

Attribute names and meanings should be documented where they become part of a recognised event or integration contract.

Values must be validated before being persisted or exposed through external interfaces.

## 11. Internal and External Data Boundaries

Internal Go structures must remain separate from external JSON representations.

The internal structures should be designed for maintainability and ease of development.

External data must pass through an explicit serialization and validation boundary.

The external JSON schema has its own compatibility requirements, including its append-only field rules and schema versioning.

Internal Go structures should not be forced to use JSON field names or JSON-specific types merely to simplify serialization.

Similarly, database storage should not dictate the design of the internal Go structures.

## 12. Data Structure Ownership

Each module should have a clear responsibility for creating or updating the structures it owns.

General guidance:

- Collectors create observations.
- Observation Management normalises and manages observations.
- Detection routines create detection results.
- Policy Evaluation creates policy decisions.
- Event Management creates and manages events.
- Monitoring Coordination maintains collector status.
- Evidence and Storage persist information.

Modules should avoid directly modifying structures owned by unrelated modules.

Where information needs to be enriched, the responsible module should produce a new value or perform a controlled update through an agreed interface.

## 13. Initial Implementation Scope

The first implementation should concentrate on the structures required for the initial monitoring workflow.

Priority should be given to:

1. `ProcessIdentity`
2. `NetworkContext`
3. `Observation`
4. `Event`
5. `DetectionResult`
6. `PolicyDecision`
7. `CollectorStatus`

`ResourceContext` should be included as a small foundational structure, even if comprehensive protected-resource monitoring is implemented later.

Additional fields and structures should be introduced when real implementation or testing demonstrates their need.

## 14. Document Governance

This document defines the initial internal Go data model.

It is expected to evolve as WatchTower develops.

Changes should preserve the established field meanings and types. New requirements should normally be accommodated through additive changes.

Any proposed exception to the compatibility rules must be explicitly reviewed and documented.

The goal is to create a small, reliable data foundation that can evolve with WatchTower without becoming unnecessarily complicated.

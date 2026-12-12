# WatchTower Event Schema

**Document:** `docs/03-events/EVENT_SCHEMA.md`  
**Version:** 0.2  
**Status:** Draft — Under Review

## 1. Purpose

This document defines the structure and conventions used when representing WatchTower events at defined data-exchange boundaries.

The Event Schema provides a consistent way to identify, describe, validate, exchange and interpret events regardless of which monitoring or detection component generated them.

It supports consistent event handling, persistent storage, terminal presentation, future Watchdog integration and external analysis applications.

This document defines the logical event representation and external data contract. It does not prescribe the final internal Go implementation.

## 2. Relationship with Other Documents

| Document | Responsibility |
|---|---|
| EVENT_CATALOGUE.md | Defines available events, their meanings and default severity. |
| EVENT_SCHEMA.md | Defines the common event envelope, field meanings, types and validation rules. |
| EVENT_REGISTRY.md | Defines how the event catalogue is represented, versioned and distributed. |

A separate internal data structures document will describe the Go structures, their intended purposes and implementation conventions.

The internal implementation and external event representation should remain separate.

## 3. General Design Principles

### 3.1 Consistent Event Representation

All events must follow a common logical structure.

Consumers should be able to identify the event type, timestamp, severity and source without needing to understand the particular event being represented.

### 3.2 Event Type Identification

Every event must identify its event type using the identifiers defined in `EVENT_CATALOGUE.md`.

Examples:

- `network.transfer.threshold_exceeded`
- `process.privilege.changed`
- `security.component.integrity_failure`

Event identifiers must remain consistent across internal processing, evidence storage and external data exchange.

### 3.3 Common Contextual Information

Where available and relevant, events should carry common contextual information, including:

- Process identity.
- Network addresses and connection information.
- Component identity.
- Host and installation identity.
- Event source and timestamp.

This information should be consistently represented so events can be correlated without requiring consumers to interpret event-specific attributes.

### 3.4 Optional Information

Not every event will contain every field.

A field should be omitted when it is not relevant or when its value cannot be reliably established.

WatchTower must not invent or assume contextual information simply to populate an event.

### 3.5 Extensibility

The schema must allow additional event-specific information without requiring changes to the common event envelope every time a new event type is introduced.

Schema changes must follow the compatibility rules in Section 11.

## 4. Common Event Envelope

Every externally represented event should follow a common envelope.

| Field | Type | Required | Purpose |
|---|---|---|---|
| `schema_version` | String | Yes | Identifies the event schema version. |
| `event_id` | String | Yes | Unique identifier for the individual event. |
| `event_type` | String | Yes | Identifies the catalogue event. |
| `timestamp` | String | Yes | Time the event occurred or was observed. |
| `severity` | String | Yes | Event severity. |
| `source` | String | Yes | Component or subsystem that generated the event. |
| `message` | String | No | Human-readable event description. |
| `process` | Object | No | Process-related contextual information. |
| `network` | Object | No | Network-related contextual information. |
| `attributes` | Object | No | Additional event-specific information. |

The common envelope must remain consistent regardless of event type.

## 5. Process Context

Where relevant and available, events should include process information.

| Field | Type | Purpose |
|---|---|---|
| `pid` | Integer | Operating system process identifier. |
| `name` | String | Process name. |
| `executable_path` | String | Executable path, where available. |
| `start_time` | String | Process start time. |
| `parent_pid` | Integer | Parent process identifier, where available. |

Process identity should not rely on PID alone.

Linux can reuse process identifiers, so combining PID with process start time provides a more reliable way to distinguish individual process instances.

Process names and executable paths are useful contextual information but must not be treated as proof of process identity. Processes can be renamed or impersonated.

## 6. Network Context

Where relevant and available, events should include network information.

| Field | Type | Purpose |
|---|---|---|
| `source_ip` | String | Source IP address. |
| `destination_ip` | String | Destination IP address. |
| `source_port` | Integer | Source network port. |
| `destination_port` | Integer | Destination network port. |
| `protocol` | String | Network protocol, where known. |
| `direction` | String | Direction of observed traffic. |
| `bytes_sent` | Integer | Observed bytes sent. |
| `bytes_received` | Integer | Observed bytes received. |

Network information must be included only when it can be established.

For example, an event may have a destination IP but no reliable process attribution. This should not prevent the event from being recorded.

## 7. Component and Installation Context

Events may originate from different WatchTower components and, in future, multiple WatchGhost instances.

The schema should support identifying:

- The originating component.
- The individual component instance.
- The host or installation that generated the event.

Component names should not be treated as cryptographic identities.

Where security verification is required, component identity must be established through the appropriate identity and integrity mechanisms rather than relying on a descriptive name.

The exact representation of installation and component identities remains subject to further design.

## 8. Event-Specific Attributes

The `attributes` object provides a flexible mechanism for carrying information specific to an individual event type.

For example, a network transfer threshold event might contain:

- The configured threshold.
- The measured transfer volume.
- The measurement period.
- The applicable policy.

An integrity failure might contain:

- The affected file or component.
- The expected integrity value.
- The observed integrity value.
- The verification result.

These attributes should be documented against their corresponding event types.

The use of flexible attributes must not result in arbitrary or undocumented data being introduced into the event stream.

Where an event has required attributes, those requirements must be validated before the event is accepted for external exchange.

## 9. Example Event Representation

The following is an illustrative JSON representation of a network transfer event.

```json
{
  "schema_version": "1.0",
  "event_id": "example-event-0001",
  "event_type": "network.transfer.threshold_exceeded",
  "timestamp": "2026-12-12T10:30:00Z",
  "severity": "high",
  "source": "watchtower.network",
  "message": "Outbound transfer exceeded configured threshold",
  "process": {
    "pid": 1420,
    "name": "mysqldump",
    "executable_path": "/usr/bin/mysqldump",
    "start_time": "2026-12-12T10:25:00Z"
  },
  "network": {
    "destination_ip": "203.0.113.25",
    "destination_port": 443,
    "protocol": "TCP",
    "direction": "outbound",
    "bytes_sent": 524288000
  },
  "attributes": {
    "threshold_bytes": 104857600,
    "measurement_period_seconds": 60
  }
}
```

This example illustrates the intended representation, not a final implementation specification.

## 10. Validation

Events crossing an external data-exchange boundary must be validated.

Validation should include:

- Presence of required envelope fields.
- Valid event identifiers.
- Recognised severity values.
- Valid timestamp representation.
- Correct data types.
- Valid contextual field values where applicable.
- Required event-specific attributes.
- Compatibility with the declared schema version.

Invalid events must not silently enter an external interface as valid data.

Validation failures should be observable and handled appropriately.

## 11. Versioning and Compatibility

Schema compatibility is a fundamental requirement for WatchTower and its future integrations.

**The event schema must follow a strict append-only field policy.**

Once a field has been introduced into a released schema, it must never be removed, repurposed or have its established meaning changed.

The following rules are mandatory:

1. **Fields may be added, but never removed.** Existing fields must remain supported in all subsequent schema versions.
2. **Field meanings must remain unchanged.** An existing field must never be reused to represent different information.
3. **Field data types must remain unchanged.** A field's established type cannot be silently modified.
4. **Deprecated fields must remain available.** A field that is no longer recommended for use may be marked deprecated, but must remain part of the schema for compatibility.
5. **New fields should be optional.** Older producers may not provide fields introduced in later schema versions. Consumers must handle their absence appropriately.
6. **Breaking changes must not be introduced by stealth.** Any proposed change that conflicts with these rules requires a separately designed migration strategy and explicit architectural approval.

This policy is intended to prevent compatibility problems when different WatchTower installations and software versions exchange information with Watchdog.

The schema version must still be updated when changes are introduced, including the addition of fields.

Database retention and archival policies are separate concerns. The append-only rule applies to the schema definition, not to the indefinite retention of every stored event.

## 12. Internal Implementation Boundary

The schema does not require a separate Go structure for every event type.

The intended internal direction is to use one generic Event data structure, with:

- A common set of strongly typed fields.
- An event type identifying the catalogue event.
- Optional common process and network context.
- Flexible event-specific attributes.

The internal representation may differ from the JSON representation.

Conversion and validation should take place at the defined external data-exchange boundary.

This allows internal Go structures to evolve as the implementation develops without unnecessarily changing external interfaces.

The precise internal structures and their intended purposes will be documented separately.

## 13. Beta 0.1 Considerations

Beta 0.1 should establish the event handling foundations without attempting to implement the complete external integration schema.

The initial implementation should:

- Use the generic internal event model.
- Provide consistent event identification and timestamps.
- Support common process and network context where available.
- Support event-specific attributes.
- Allow events to be recorded and presented consistently.
- Avoid coupling event generation to the terminal interface.

Full external JSON integration and compatibility guarantees can be introduced when the Watchdog integration boundary is designed.

## 14. Document Governance

This document is subject to review and approval.

Changes to the event schema should be deliberate, documented and versioned.

The strict append-only compatibility policy must be preserved.

The schema must remain consistent with the Event Catalogue and Event Registry.

**Current status:** Draft — Under Review  
**Version:** 0.2

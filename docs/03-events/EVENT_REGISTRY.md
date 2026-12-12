# WatchTower Event Registry

**Document:** `docs/03-events/EVENT_REGISTRY.md`  
**Version:** 0.2  
**Status:** Draft — Under Review

## 1. Purpose

The Event Registry defines how WatchTower's event catalogue is represented, distributed, loaded and maintained at runtime.

It provides a structured and extensible mechanism for defining event types without requiring every new event definition to be compiled directly into the WatchTower executable.

The registry supports:

- A complete catalogue of recognised event types.
- Event descriptions and metadata.
- Default severity definitions.
- Event-specific attribute definitions.
- Event categorisation.
- Registry versioning and compatibility.
- Cryptographic authentication and integrity verification.
- Future event extensions.

The registry is a source of event definitions and metadata. It is not an authority capable of overriding mandatory security requirements compiled into WatchTower.

## 2. Registry Design Principles

### 2.1 JSON Representation

The event registry will use JSON as its representation format.

JSON provides a widely supported, human-readable and machine-readable format that can be validated, versioned and processed by WatchTower and future integrations.

The registry should be easy for developers and administrators to inspect without requiring specialised tools.

### 2.2 Extensibility

New event definitions should be introducible through registry updates without requiring changes to the internal Go Event structure.

A new event definition should not require a new Go data structure.

The registry describes the event, while the application determines how the event is generated and processed.

The registry format should allow future third-party extensions without compromising mandatory core events or trusted definitions.

Third-party extension management is outside the scope of Beta 0.1.

### 2.3 Mandatory Core Events

WatchTower must contain a compiled-in definition of its mandatory core event set.

These events represent fundamental security and monitoring conditions that cannot be removed, disabled or weakened through registry configuration.

The registry may provide additional metadata for these events, but it must not override their mandatory status or weaken their security meaning.

### 2.4 Independent Verification

WatchGhost must independently monitor the registry's:

- Integrity.
- Version.
- Expected location.
- Cryptographic digest.
- Availability.

WatchGhost must not rely exclusively on WatchTower to report whether its own registry is trustworthy.

### 2.5 Fail-Secure Behaviour

An invalid, corrupted, unexpected or incompatible registry must not silently be accepted.

WatchTower must report registry problems and enter an appropriate degraded or restricted operating state.

Mandatory core events must remain available even if the external registry cannot be loaded.

## 3. Registry Structure

The registry should contain a top-level document describing its identity, version and event definitions.

The proposed structure is:

| Field | Type | Purpose |
|---|---|---|
| `registry_id` | String | Identifies the registry. |
| `registry_version` | String | Identifies the registry version. |
| `schema_version` | String | Identifies the registry document format. |
| `created_at` | String | Registry creation timestamp. |
| `updated_at` | String | Last registry modification timestamp. |
| `description` | String | Registry description. |
| `events` | Array | Collection of event definitions. |

The registry format version and the individual event catalogue version should be managed independently from the external Event Schema version.

## 4. Event Definitions

Each registry entry describes one event type.

Proposed fields:

| Field | Type | Purpose |
|---|---|---|
| `event_type` | String | Unique event identifier. |
| `category` | String | Event category. |
| `description` | String | Explanation of the event. |
| `default_severity` | String | Default severity. |
| `mandatory` | Boolean | Indicates whether the event is part of the mandatory core set. |
| `enabled_by_default` | Boolean | Indicates whether the event is enabled by default. |
| `attributes` | Array | Event-specific attribute definitions. |

The registry should also allow additional metadata where future requirements justify it.

The registry must not be permitted to change the meaning of an existing event identifier.

## 5. Mandatory Core Events

The following events are mandatory and must be compiled directly into WatchTower.

- `security.component.stopped`
- `security.component.unresponsive`
- `security.component.integrity_failure`
- `security.registry.integrity_failure`
- `security.registry.modified`
- `security.registry.version_mismatch`
- `security.configuration.tampered`
- `security.monitoring.blind_spot`
- `security.heartbeat.missing`
- `security.system.unexpected_reboot`
- `security.audit.evidence_deleted`

The compiled definitions must establish their:

- Event identifiers.
- Mandatory status.
- Minimum severity requirements.
- Core security meaning.

The JSON registry may supplement their descriptions and metadata but cannot reduce their security significance.

The mandatory list may be expanded through an application release. Registry configuration cannot remove or downgrade existing mandatory events.

## 6. Registry Loading

WatchTower should load the registry during startup and validate it before accepting it as the active registry.

The loading process should include:

1. Locate the expected registry.
2. Check that the registry is available.
3. Read the registry contents.
4. Validate the JSON syntax.
5. Validate the registry structure.
6. Validate the registry schema version.
7. Check the registry version against the supported version.
8. Verify the registry's cryptographic signature and integrity.
9. Check the registry against the locally maintained minimum accepted version.
10. Compare mandatory event definitions against the compiled-in core definitions.
11. Activate the registry only after successful validation.

WatchTower must not silently substitute an unverified registry when validation fails.

The compiled-in mandatory core event definitions must remain available independently of the registry.

## 7. Registry Authentication and Integrity

Registry authenticity and integrity are fundamental security requirements.

The registry distribution mechanism must support both cryptographic integrity verification and authentication of the authorised publisher.

### 7.1 Integrity Verification

WatchTower should use a cryptographic digest, initially SHA-256, to verify registry contents.

The expected digest must be obtained from a trusted source and must not simply be accepted from the registry file itself.

A digest stored alongside a registry that an attacker can freely modify does not provide meaningful protection against deliberate tampering.

### 7.2 Digital Signatures

Registry releases must be authenticated using a trusted digital signature.

The signature must establish that the registry was approved by an authorised publisher.

The design should support:

- Verification against trusted public keys.
- Detection of unauthorised modifications.
- Detection of registry replacement.
- Detection of unexpected version changes.
- Key rotation and revocation.
- Clear reporting of authentication failures.

Private signing keys must not be stored on ordinary production WatchTower installations.

The precise signing format, key-management process and release-signing infrastructure will be defined in the software distribution and security documentation.

### 7.3 Independent Trust

WatchTower must have a trusted means of identifying authorised signing keys.

It must not accept a new signing key merely because that key is supplied by the registry being verified.

Changes to trusted signing keys must follow an authenticated update process.

## 8. WatchGhost Registry Monitoring

WatchGhost must independently monitor the registry.

Its responsibilities should include:

- Monitoring the registry's expected location.
- Detecting unexpected changes.
- Verifying its cryptographic digest.
- Checking the expected registry version.
- Detecting replacement or removal.
- Reporting registry availability problems.
- Reporting integrity and authentication failures independently of WatchTower.

WatchGhost must contain sufficient independent knowledge of the expected registry identity and integrity requirements to detect unexpected changes.

It must not simply trust a status report supplied by WatchTower.

Registry integrity failures should generate significant security events and be communicated to Watchdog where available.

## 9. Registry Versioning and Rollback Protection

The registry must have its own versioning mechanism.

Changes to registry definitions must be versioned and documented.

The registry version must not be confused with:

- WatchTower application version.
- Event Schema version.
- Event Catalogue version.

### 9.1 Minimum Accepted Registry Version

Every WatchTower installation must maintain a minimum accepted registry version.

A registry older than this minimum must be rejected, even if its digital signature is valid.

The matching WatchTower installation must perform this check independently. It must not rely on WatchGhost or Watchdog to enforce the minimum version.

### 9.2 Protection Against Rollback

The minimum accepted version must itself be protected against unauthorised modification or rollback.

The design should include:

- A minimum version established by the application release.
- A locally maintained record of the highest accepted registry version.
- Protection of that record against unauthorised modification.
- Detection and reporting of attempted rollback.
- An authenticated process for raising the minimum accepted version.

The precise mechanism for protecting version state against privileged local attackers remains subject to the wider security architecture.

### 9.3 Version Compatibility

WatchTower must check whether a registry is compatible with the running application.

An older or unexpected registry must not automatically be accepted simply because its JSON structure remains valid.

A valid signature does not override version compatibility or rollback requirements.

## 10. Registry Updates

Registry updates must be controlled and verifiable.

An update should:

1. Be obtained from an authorised source.
2. Be authenticated using a trusted digital signature.
3. Be checked for integrity.
4. Be checked against the minimum accepted version.
5. Be checked for compatibility.
6. Be validated against the compiled-in mandatory event definitions.
7. Be installed without exposing a partially written registry.
8. Be recorded as a registry update event.
9. Be independently detected by WatchGhost.

An unsuccessful update must not leave WatchTower operating with an unknown or partially modified registry.

The update process should preserve the last known-good registry where safe, while ensuring that rollback protection and security requirements are not bypassed.

## 11. Registry Extensions

The registry should support future event extensions.

Extensions may introduce additional event definitions without requiring changes to the mandatory core event set.

However, extensions must not:

- Remove mandatory events.
- Change mandatory event identifiers.
- Reduce mandatory severity requirements.
- Disable mandatory monitoring.
- Override the meaning of existing events.
- Introduce definitions that conflict with the compiled-in core.

The registry format should avoid design decisions that would prevent future extension support.

Third-party extension installation, management, authentication and trust policies are not Beta 0.1 requirements.

The precise extension mechanism remains open for future design.

## 12. Registry Failure and Recovery

Registry failures must be observable.

Examples include:

- Registry missing.
- Registry unavailable.
- Invalid JSON.
- Unsupported registry format.
- Unexpected version.
- Version below the minimum accepted version.
- Invalid digital signature.
- Digest mismatch.
- Registry replacement.
- Rollback detected.
- Mandatory event definition mismatch.

Where possible, WatchTower should continue operating using its compiled-in mandatory core event definitions.

However, it must report that registry-dependent functionality is unavailable or degraded.

Recovery must require a validated registry. A failed integrity or authentication check must not be bypassed merely to restore normal operation.

## 13. Beta 0.1 Considerations

The initial Beta 0.1 implementation should establish the registry foundations without implementing every future capability.

The initial requirements should include:

- A JSON event registry.
- Compiled-in mandatory core event definitions.
- Registry loading and JSON validation.
- Registry version identification.
- A minimum accepted registry version.
- Registry authenticity verification.
- Registry integrity verification.
- Detection of unexpected registry changes.
- Clear reporting of registry failures.

WatchGhost integration and independent registry monitoring will be implemented in a later development stage.

Third-party extension management is also deferred.

The initial implementation must nevertheless establish the information and integrity requirements that WatchGhost and future extension support will need.

## 14. Document Governance

The Event Registry format and its definitions must be maintained as controlled project artefacts.

Changes should be reviewed, versioned and documented.

Changes must preserve the mandatory core security requirements and remain consistent with the Event Catalogue and Event Schema.

The registry authentication, minimum version and rollback protection requirements are fundamental security requirements and must not be weakened through ordinary registry configuration.

**Current status:** Draft — Under Review  
**Version:** 0.2

# DEVELOPMENT_GUIDE.md

**Project:** WatchTower  
**Document:** Development Guide  
**Version:** 0.1  
**Status:** Draft — Under Review

## 1. Introduction

This document describes the development philosophy behind WatchTower.

It is intended to provide contributors with a shared understanding of how we approach software development, architecture, code quality and collaboration.

It is not intended to be a rigid set of programming rules or a complete technical specification.

WatchTower is an evolving open-source project. Its design and implementation will develop as we learn from testing, real-world use and contributions from the wider community.

We want to encourage creativity and new ideas while maintaining a consistent approach to building reliable, understandable and maintainable software.

The objective is to create a project that can grow without becoming unnecessarily complicated.

## 2. The WatchTower Development Philosophy

Our development philosophy is based on a few fundamental ideas.

### 2.1 Evolution

Evolution is one of the core principles of WatchTower.

We should expect the project to change as our understanding improves and new requirements emerge.

Early designs are starting points, not permanent commitments.

We should be willing to:

- Revisit earlier architectural decisions.
- Improve or replace existing implementations.
- Introduce new monitoring techniques.
- Experiment with alternative detection approaches.
- Remove unnecessary complexity where it is safe to do so.
- Learn from failures and unexpected results.

We should not preserve a poor design simply because time has already been invested in it.

Equally, we should not redesign working components without a meaningful reason.

The objective is continuous improvement through deliberate, incremental development.

### 2.2 Simplicity

Simple solutions are often the most powerful.

We should prefer a straightforward implementation that reliably solves a problem over an elaborate design that introduces unnecessary complexity.

This does not mean avoiding sophisticated technology when it is genuinely required.

For example, eBPF may be the right solution for a particular monitoring requirement, while a simple `/proc` or Netlink implementation may be entirely sufficient for another.

The technology should be selected according to the problem being solved.

We should avoid:

- Building frameworks before we need them.
- Adding abstractions without a clear purpose.
- Creating unnecessary dependencies.
- Solving hypothetical problems at the expense of current requirements.
- Making straightforward operations unnecessarily complicated.

A design should be as simple as practical, but no simpler than the problem allows.

### 2.3 Clarity

Code should be understandable to another developer without requiring them to reverse-engineer its purpose.

We strongly favour descriptive names and explicit logic.

Functions, methods, variables and types should communicate what they do and represent.

For example, a name such as `calculateTransferRate` is preferable to an abbreviated name such as `calcTR`.

Likewise, explicit control flow is generally preferable to compressed expressions that make the logic difficult to follow.

We value:

- Meaningful names.
- Small, focused functions.
- Clear separation of responsibilities.
- Straightforward control flow.
- Useful error messages.
- Comments that explain why something is done, particularly where the reasoning is not obvious.

Code should be written for the next developer who has to understand and maintain it, not simply for the person who originally wrote it.

### 2.4 Experimentation and Creativity

WatchTower should be an environment where contributors can propose new ideas and explore alternative solutions.

We should not reject an approach simply because it differs from the current implementation.

A different approach may be more efficient, more reliable or easier to maintain.

Where appropriate, experimentation can begin with a small prototype or isolated implementation before being incorporated into the main application.

We should be particularly open to experimentation during pre-1.0 development.

However, experimentation should be accompanied by evidence. We should test new approaches and compare their practical results rather than assuming that a new technology or technique is automatically better.

### 2.5 Responsibility

WatchTower is a security monitoring application. Reliability and accuracy matter.

We must understand the consequences of the code we introduce.

A change that improves one feature but silently weakens monitoring coverage, evidence preservation or another security capability may not be an improvement overall.

We should consider:

- What happens when the component fails?
- What happens when permissions are unavailable?
- What happens when monitoring information is incomplete?
- Can the system report degraded operation honestly?
- Could the change introduce false alerts or missed detections?
- Can the behaviour be tested and explained?

Security-related functionality deserves particular care.

We should never claim a capability works reliably until it has been tested sufficiently to support that claim.

## 3. Build Small, Understandable Components

WatchTower should be developed as a collection of cooperating modules with clearly understood responsibilities.

Each module should solve a recognisable problem.

A module should ideally be understandable and testable without requiring the developer to understand the entire application.

We should avoid large, tightly coupled implementations where a change in one area unexpectedly affects several unrelated areas.

At the same time, modularity should not become an objective in itself.

We do not need a separate package, interface or abstraction for every small operation.

The purpose of modular design is to make the system easier to understand, test, maintain and evolve.

## 4. Prefer Reuse Without Forcing Generalisation

Common functionality should be shared where doing so makes the code simpler and more consistent.

For example, different monitoring collectors should produce observations using a common model wherever practical.

Different detection routines should use common mechanisms for reporting results and generating events.

However, we should not force unrelated functionality into a generic framework simply because some aspects appear similar.

Reuse should reduce complexity, not introduce it.

If two implementations genuinely have different requirements, keeping them separate may be the better design.

## 5. Design for Failure and Incomplete Information

WatchTower operates in environments that may differ considerably.

A monitoring facility may be unavailable, permissions may be restricted, a kernel feature may not exist, or an observation may contain incomplete information.

These conditions should be expected rather than treated as exceptional surprises.

We should design components to:

- Report failures clearly.
- Identify unavailable capabilities.
- Continue operating where safe and practical.
- Use alternative monitoring methods where appropriate.
- Report reduced coverage when a fallback is used.
- Avoid interpreting missing information as proof that nothing happened.

A degraded monitoring system should be able to explain why it is degraded.

Honest reporting is more valuable than presenting an inaccurate impression of complete protection.

## 6. Testing and Learning

Testing is part of development, not simply something performed at the end.

We should test components as they are developed and use the results to improve the design.

Testing should include more than confirming that the expected behaviour works.

We should also consider:

- Unexpected input.
- Missing information.
- Permission failures.
- Resource limitations.
- Collector interruption.
- Monitoring gaps.
- Duplicate observations.
- False positives.
- Missed detections.
- Performance and resource consumption.

Realistic scenarios are particularly valuable.

For example, the MySQL export and download scenario provides a practical way to evaluate whether WatchTower can identify a potentially significant data transfer and associate it with the process responsible.

We should use practical test scenarios to challenge our assumptions and guide further development.

## 7. Performance and Resource Awareness

WatchTower should be effective without unnecessarily consuming the resources of the systems it monitors.

We should consider CPU usage, memory consumption, storage growth and monitoring overhead.

However, performance should be measured rather than assumed.

We should avoid premature optimisation, but equally should not ignore inefficient implementations that could make continuous monitoring impractical.

Where multiple monitoring methods are available, their accuracy, coverage, reliability and overhead should be compared.

The best solution is not necessarily the one with the lowest resource consumption. It is the one that provides the required monitoring capability at an acceptable cost.

## 8. Data Structures and Architectural Evolution

WatchTower's internal data structures are expected to evolve during development.

Before version 1.0, we should allow ourselves to redesign structures when implementation and testing demonstrate a better approach.

We should not allow an early design to prevent meaningful improvements.

As WatchTower approaches version 1.0, the core data structures must be reviewed, consolidated and documented.

Version 1.0 will establish the stability and compatibility commitment for those structures.

After version 1.0, changes should follow the agreed append-only compatibility principle: existing fields retain their meanings and types, and new fields may be added without removing established fields.

This provides freedom to experiment during early development while creating a stable foundation for future users and integrations.

## 9. Dependencies and External Technologies

Dependencies should be selected carefully.

Before introducing a new dependency, we should consider:

- Whether the functionality is genuinely needed.
- Whether the Go standard library or existing project functionality is sufficient.
- Whether the dependency is actively maintained.
- Its licence and compatibility.
- Its security and operational implications.
- Whether it introduces unnecessary complexity.

We should avoid depending on external tools where a straightforward implementation using available Linux interfaces would be more reliable.

However, we should not reject a useful dependency simply to avoid dependencies altogether.

The decision should be based on practical engineering value.

## 10. Documentation

Documentation should evolve alongside the software.

Significant architectural decisions, data structures, event definitions and security-related behaviour should be documented.

Documentation should explain the intended design and the reasoning behind important decisions.

It should also distinguish between:

- Implemented functionality.
- Functionality currently under development.
- Proposed functionality.
- Future possibilities.
- Known limitations.

We should avoid documenting planned capabilities as though they already exist.

Documentation is part of the project, not an administrative task to be left until the end.

## 11. Collaboration and Contributions

WatchTower should welcome contributions from developers with different backgrounds and areas of expertise.

Contributors may have valuable experience in:

- Go development.
- Linux internals.
- eBPF.
- Network monitoring.
- Cybersecurity.
- Statistical analysis.
- Terminal interfaces.
- Database systems.
- Testing and quality assurance.

Different perspectives can improve the project.

We should evaluate contributions based on their technical merits, maintainability, security implications and alignment with the project philosophy.

A contribution should not be rejected merely because it takes a different approach from the original author.

Likewise, code should not be accepted solely because it works in a demonstration.

The wider impact on the system must be considered.

Code review should be constructive. Where an implementation is difficult to understand or maintain, the objective should be to improve it rather than discourage the contributor.

## 12. Versioning and Stability

WatchTower should distinguish between experimentation and stable releases.

During pre-1.0 development, significant changes to internal architecture and data structures are acceptable.

This is the period in which we learn, experiment and establish the foundations of the project.

Approaching version 1.0, we should review the architecture, interfaces and data structures to establish a stable foundation.

Version 1.0 should represent more than a version number. It should indicate that the core system has reached a level of maturity where compatibility and stability become explicit commitments.

After version 1.0, changes should be more deliberate and preserve established compatibility wherever required.

## 13. The Overall Objective

The objective of WatchTower development is not to create the most complicated security monitoring system or to implement every possible monitoring technique.

It is to create a useful, reliable and adaptable system that can grow over time.

We should:

- Build only what is justified.
- Keep the architecture understandable.
- Encourage experimentation.
- Learn from real-world testing.
- Improve designs when evidence supports doing so.
- Preserve the reliability of working functionality.
- Remain honest about limitations.
- Welcome good ideas and constructive contributions.

Above all, we should remember that WatchTower is intended to evolve.

We should build a strong foundation, but never confuse that foundation with a finished design.

**The goal is continuous improvement without unnecessary complexity.**

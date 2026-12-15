# Critical Component Engineering and ARB Approval Policy

**Audience:** Developers, technical leads, testers, delivery leads, product owners, service owners, and reviewers  
**Status:** Draft  
**Policy owner:** Enterprise Architecture  
**Approval authority:** Architecture Review Board (ARB)  

## 1. Purpose

This policy prevents critical software and configuration components from reaching production without complete, reviewable evidence that the component is understood, testable, supportable, secure, recoverable, and governed.

The policy is an assurance gate, not a mechanism to block delivery. The goal is to make production confidence visible and repeatable before risk is introduced.

## 2. Policy statement

A team **MUST NOT** deploy a new or materially changed critical component to production until:

1. A Critical Component Impact Assessment (CCIA) is complete.
2. All applicable mandatory checklist controls have objective evidence.
3. ARB has recorded approval for the exact release scope and version.
4. Any exception is written, time-bound, owned, and explicitly accepted by ARB.

Verbal agreement, an incomplete demonstration, a future promise, or “tests will be added later” is not approval.

## 3. What is a critical component?

Treat a component as critical when failure or incorrect behaviour could materially affect service delivery, customers or the community, security, privacy, financial outcomes, data integrity, regulatory obligations, recovery, or multiple consuming systems.

Examples include:

- Rules engines, decision services, workflow engines, and configuration-driven business logic.
- Authentication, authorisation, identity, security, privacy, or audit controls.
- Shared libraries, shared services, integration gateways, and foundational platform components.
- Financial calculations, charges, entitlements, eligibility, compliance, or approval decisions.
- Data access, migration, synchronisation, transformation, or master-data components.
- Components whose failure is difficult to detect, reverse, reconcile, or explain.

When uncertain, the team **MUST** raise the component with Enterprise Architecture before production planning.

## 4. Developer responsibilities

The delivery team **MUST**:

- Engage ARB before the design is fixed or implementation is substantially complete.
- Identify the component boundary, owners, consumers, dependencies, data, and failure impact.
- Keep source, database definitions, configuration, build files, tests, and documentation under controlled versioning.
- Supply a clean, reproducible build and deployable artefact.
- Link every release artefact to its source commit, automated test run, coverage report, migration set, and approval record.
- Demonstrate normal, boundary, invalid, failure, recovery, and rollback behaviour.
- Provide sufficient operational evidence for another authorised team member to support the component.
- Stop the release if a mandatory gate is not met.

## 5. The artefact rule

A NuGet package is not mandatory if a component is not naturally a package. A controlled, reproducible artefact **is** mandatory.

If the solution consists of database tables plus application classes, the submission **MUST** include:

- Version-controlled schema and migration scripts.
- The complete production class or service implementation.
- A versioned rule schema and validation model.
- Automated tests covering application and persistence behaviour.
- Promotion and rollback steps that avoid manual re-keying.
- Traceability from deployed database state and binaries to an approved release.
- A runnable example showing how consumers use and evaluate the component.

The team **MUST NOT** treat production database content as an undocumented substitute for source-controlled design and release artefacts.

## 6. Rules-engine requirements

A rules engine or configurable decision component **MUST** define and prove:

### 6.1 Rule semantics

- Supported predicates, operators, data types, comparisons, and validation.
- AND, OR, NOT, grouping, nesting, stacking, priority, and evaluation order.
- Default, no-match, null, invalid-input, boundary, and error behaviour.
- Conflict handling when more than one rule matches.
- Deterministic behaviour for the same input and approved rule version.
- Limits on rule count, complexity, nesting, recursion, and execution time.

### 6.2 Decision matrices

When a decision matrix is used, the team **MUST**:

- Version the matrix as an approved rule set.
- Test every matrix row.
- Test gaps, overlaps, conflicts, precedence, defaults, and boundary transitions.
- Show the selected row or rule in the decision trace.
- Prevent publication when the matrix is invalid or violates approved constraints.

### 6.3 Governance and audit

- Rule creation, independent review, approval, and publication **MUST** be separated as required by risk.
- Every published rule set **MUST** have a version, owner, approval record, and effective period.
- Production rule changes **MUST NOT** bypass source control or an equivalently controlled version history, automated testing, approval, and promotion.
- Every evaluation **MUST** distinguish a valid business outcome from a technical failure.
- Audit evidence **MUST** identify the evaluated rule version and outcome while respecting security, privacy, and retention controls.
- Emergency changes **MUST** use the documented exception path and receive retrospective review by the due date recorded in the exception.

## 7. Testing policy

### 7.1 Required test solution

For a .NET critical component, the team **MUST** provide a complete solution containing:

- The production project.
- An xUnit test project, unless another framework has been approved.
- NSubstitute tests for suitable external collaborators, unless another substitute framework has been approved.
- Integration tests using real boundaries where a mock cannot demonstrate actual behaviour.
- Examples for predicates, stacked or composed rules, decision matrices, persistence, failures, and audit output.

Mocks **MUST NOT** be used to claim that database migrations, SQL constraints, serialisation, provider behaviour, or integration contracts work in production. Those behaviours require appropriate integration or contract tests.

### 7.2 Coverage gate

For the approved scope:

- Rule-evaluation core line coverage **MUST** be 100%.
- Rule-evaluation core branch coverage **MUST** be 100%.
- Overall changed critical-component coverage **MUST** be at least 99.99%, calculated without rounding.
- Skipped or ignored critical tests **MUST** fail the release gate.
- Any exclusion **MUST** be approved by ARB for exact files and lines, with rationale, compensating evidence, owner, remediation date, and expiry.

Coverage alone does not prove correctness. Tests **MUST** contain meaningful assertions for outcomes, side effects, ordering, boundaries, failure handling, audit data, and recovery.

### 7.3 Required test categories

Testing **MUST** be proportionate to risk and include applicable:

- Unit tests.
- Rule composition and decision-matrix tests.
- Persistence and migration tests.
- Integration and contract tests.
- Regression tests for known business scenarios and defects.
- Security and abuse-case tests.
- Performance, capacity, and concurrency tests.
- Resilience, recovery, replay, and reconciliation tests.
- Deployment, upgrade, compatibility, and rollback tests.

## 8. Documentation policy

Before ARB approval, documentation **MUST** include:

- Purpose, scope, ownership, and criticality.
- Architecture, data flow, trust boundary, component, and deployment views.
- Architecture decisions and rejected alternatives.
- Rule model, predicate reference, composition semantics, and decision-matrix examples.
- API, class, schema, configuration, and consumer guidance.
- Versioning, build, deployment, migration, promotion, and rollback.
- Monitoring, diagnostics, audit, support, backup, restore, and recovery.
- Security, privacy, permissions, secrets, retention, and known limitations.
- A runnable example and commands needed to build and test the component.

Documentation **MUST** describe the deployed version, not only the intended design.

## 9. CI/CD and release controls

The pipeline **MUST**:

- Build from controlled source in a clean environment.
- Run all mandatory automated tests.
- Enforce coverage gates.
- Produce immutable or traceable artefacts.
- Retain test, coverage, scan, and deployment evidence.
- Promote an approved artefact without rebuilding unreviewed source.
- Apply version-controlled database changes.
- Prevent production deployment when ARB approval is missing, expired, or does not match the release scope.

Manual production changes are prohibited unless processed through the documented emergency exception control.

## 10. Production readiness

Before release, the team **MUST** provide:

- Named support and service ownership.
- Logs, metrics, traces, dashboards, and actionable alerts.
- Correlation and component / rule version identifiers.
- A support runbook and escalation path.
- Tested deployment, migration, rollback, backup, restore, recovery, replay, and reconciliation as applicable.
- A safe-disable mechanism, feature flag, kill switch, or an approved alternative.
- Evidence that performance, capacity, availability, and failure behaviour meet approved acceptance criteria.

## 11. ARB approval process

1. The team submits the CCIA and evidence register.
2. Reviewers assess the mandatory checklist.
3. Missing evidence is recorded as a failed gate or request for more evidence.
4. ARB records one decision: **Approved**, **Approved with conditions**, **Rejected**, or **More evidence required**.
5. Approval states the exact version, commit, migration set, release scope, conditions, and re-review triggers.
6. The deployment control verifies that approval matches the production artefact.

Approval is invalidated when the approved scope materially changes, when a condition expires unmet, or when a re-review trigger occurs.

## 12. Exceptions

An exception is not an informal waiver. Every exception **MUST** identify:

- The unmet control and affected scope.
- The reason compliance is not currently possible.
- The risk and impact.
- Compensating controls and evidence.
- A named risk owner.
- A remediation work item and due date.
- An expiry date.
- ARB approval.

Expired exceptions automatically fail the release gate.

## 13. Stop-work and escalation

Any developer, tester, architect, security reviewer, service owner, or release manager may stop a release when mandatory evidence is missing or inconsistent.

Raising a gate is not obstruction. It is the required response when confidence is not supported by evidence. Disagreement **MUST** be resolved through the recorded ARB decision and exception process, not by bypassing controls.

## 14. Minimum evidence for the current rules-engine scenario

The component is not ready for production until the team supplies, at minimum:

- Complete version-controlled production and test projects.
- xUnit and NSubstitute test evidence where applicable.
- Predicate examples and tests.
- Stacked and composed rule examples and tests.
- A decision matrix with row, gap, overlap, conflict, default, and boundary tests.
- Database schema, constraints, migrations, concurrency, persistence, promotion, and rollback evidence.
- 100% line and branch coverage of the rule-evaluation core and at least 99.99% overall changed critical-component coverage.
- Rule versioning, approval, audit, and decision-explanation evidence.
- Documentation, operational monitoring, runbook, recovery, and a recorded ARB approval.

Until that evidence is accepted, production release is **not authorised**.

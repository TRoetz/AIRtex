# Critical Component Impact Assessment (CCIA) Template

**Document status:** Draft / In review / Approved / Rejected / Withdrawn  
**Component or change:**  
**Service / product:**  
**Repository:**  
**Work item / release:**  
**Business owner:**  
**Technical owner:**  
**Delivery lead:**  
**Lead developer:**  
**Security / privacy contact:**  
**ARB review date:**  
**Target production date:**  

> A CCIA is required before implementation or production release where a change introduces, replaces, or materially alters a critical component. Examples include a rules engine, workflow engine, authentication or authorisation control, integration gateway, shared library, data access layer, financial calculation, decision service, or configuration-driven execution capability.

## 1. Executive summary

- **Problem being solved:**
- **Proposed solution:**
- **Why this component is needed:**
- **Why the component is considered critical:**
- **Business capabilities and processes affected:**
- **Applications, services, integrations, and data domains affected:**
- **Customer, regulatory, financial, safety, privacy, or operational consequence of failure:**
- **Decision requested from ARB:** Approve / Approve with conditions / Reject / More evidence required

## 2. Criticality assessment

| Dimension | Low | Medium | High / Critical | Selected | Evidence or rationale |
|---|---|---|---|---|---|
| Business impact | Local inconvenience | Degraded process | Material service interruption or incorrect decision |  |  |
| Data impact | Non-sensitive, recoverable | Significant correction required | Loss, corruption, disclosure, or irreversible processing |  |  |
| Security impact | Minimal | Contained exposure | Privilege, identity, control, or material attack-surface impact |  |  |
| Financial impact | Negligible | Correctable cost | Material loss, liability, or incorrect charging |  |  |
| Customer / community impact | Minimal | Noticeable degradation | Incorrect entitlement, decision, communication, or service outcome |  |  |
| Operational dependency | Standalone | Several consumers | Shared or foundational dependency |  |  |
| Recovery complexity | Simple restart | Restore or replay | Complex recovery, reconciliation, or manual intervention |  |  |
| Change frequency | Rare | Periodic | Frequent or configuration-driven production change |  |  |

**Overall classification:** Standard / Significant / Critical  
**Classification owner:**  
**ARB confirmation:**  

## 3. Architecture and design

Provide or link the following:

- Context, container, and component diagrams.
- Runtime and deployment topology.
- Data flows, trust boundaries, dependencies, and integration contracts.
- Technology choices and rejected alternatives.
- Architecture Decision Records.
- Failure modes, isolation boundaries, timeout and retry behaviour.
- Scalability, performance, availability, and capacity assumptions.
- Backward compatibility and migration approach.
- Ownership boundaries between application code, database objects, configuration, and third-party components.

### 3.1 Component form

- **Implementation form:** Source project / Internal package / External package / Database objects plus application classes / Platform configuration / Other
- **Versioned deployable artefact:**
- **Package or release identifier:**
- **If no package exists, explain how the complete component is versioned, built, tested, promoted, rolled back, and reproduced:**
- **Source-of-truth repository:**
- **Dependency and consumer inventory:**

## 4. Behavioural specification

### 4.1 Rules and decisions

Complete this section for any rules engine or configuration-driven decision component.

- Rule model and schema:
- Predicate model:
- Inputs, outputs, and data types:
- Evaluation order and precedence:
- Short-circuit behaviour:
- Can rules be stacked or composed? Describe AND, OR, NOT, grouping, and nesting:
- Conflict-resolution behaviour:
- Default and no-match behaviour:
- Null, missing, invalid, and out-of-range handling:
- Effective-from / effective-to behaviour:
- Rule versioning and immutability controls:
- Authoring, review, approval, and publication workflow:
- Decision matrix / decision table support:
- Determinism and repeatability guarantees:
- Maximum evaluation depth, rule count, and execution limits:
- Technical failures versus valid business outcomes:
- Human-readable explanation of each decision:
- Audit record produced for each evaluation:

### 4.2 Decision matrix example

| Rule ID | Priority | Condition A | Condition B | Condition C | Expected outcome | Effective period | Approved version |
|---|---:|---|---|---|---|---|---|
| R-001 |  |  |  |  |  |  |  |
| R-002 |  |  |  |  |  |  |  |

Attach tests proving overlaps, gaps, conflicts, order, default behaviour, and boundary values.

## 5. Engineering evidence

### 5.1 Complete reference implementation

A runnable reference implementation must be supplied when the component is new, novel, shared, or critical. For a .NET component, include:

- Production project and test project in the same solution.
- Build and dependency files with locked or controlled versions.
- xUnit test suite.
- NSubstitute tests for external dependencies where mocking is appropriate.
- Examples of individual predicates, composed predicates, stacked rules, and a decision matrix.
- Representative persistence and retrieval tests for database-configured rules.
- API or class usage examples.
- Local execution instructions and test command.
- CI pipeline evidence.

**Solution / repository link:**  
**Test project link:**  
**Example / sample link:**  
**Build result:**  

### 5.2 Test evidence

| Test category | Required evidence | Result / link |
|---|---|---|
| Unit tests | Every rule operator, predicate, branch, boundary, and error path |  |
| Composition tests | Stacked, nested, conflicting, and ordered rules |  |
| Decision matrix tests | Every row plus gap, overlap, default, and invalid-input cases |  |
| Persistence tests | Schema, constraints, concurrency, versioning, and round-trip behaviour |  |
| Integration tests | Real database and external contract boundaries |  |
| Contract tests | Producer / consumer compatibility |  |
| Security tests | Authorisation, tampering, injection, secrets, and audit access |  |
| Performance tests | Expected and peak rule volumes and latency |  |
| Resilience tests | Dependency failure, timeout, partial failure, rollback, and recovery |  |
| Regression tests | Known business scenarios and defects |  |
| Deployment tests | Migration, promotion, rollback, and clean-environment deployment |  |

### 5.3 Coverage gate

- **Rule-evaluation core branch coverage:** 100% required.
- **Rule-evaluation core line coverage:** 100% required.
- **Overall changed critical-component coverage:** minimum 99.99%, without rounding.
- Coverage exclusions require written ARB approval and must identify the exact file, line, reason, compensating test, owner, and expiry date.
- Coverage is necessary but not sufficient. Assertions must prove outcomes, side effects, ordering, audit evidence, and failure handling.

**Coverage report link:**  
**Mutation testing or equivalent test-quality evidence:**  
**Untested lines / branches:**  

## 6. Security, privacy, and data

- Threat model and abuse cases:
- Authentication and authorisation:
- Separation of rule author, approver, publisher, and operator duties:
- Input validation and injection controls:
- Encryption and secrets handling:
- Sensitive data classification:
- Logging and audit access controls:
- Retention and disposal:
- Privacy assessment required? Yes / No. Evidence:
- Security review required? Yes / No. Evidence:
- Database permissions, schema ownership, and migration identity:

## 7. Operability and production readiness

- Service owner and support team:
- Monitoring, metrics, logs, traces, and dashboards:
- Alerts and actionable thresholds:
- Runbook and troubleshooting guide:
- Business-readable decision trace:
- Correlation identifier and rule-version identifier:
- Backup, restore, reconciliation, and replay:
- Recovery objectives and evidence:
- Deployment and rollback plan:
- Feature flag, kill switch, or safe-disable mechanism:
- Support hours and escalation path:
- Capacity and performance evidence:
- Known limitations and operational risks:

## 8. Change and rule governance

- Who may create a rule?
- Who independently reviews a rule?
- Who approves publication?
- How are incompatible or duplicate rules detected?
- How are rule changes tested before promotion?
- How are environments kept consistent?
- How is an approved rule version promoted without manual re-keying?
- How is rollback performed?
- How are emergency changes controlled and reviewed afterward?
- How are consumers notified of breaking changes?

## 9. Delivery, migration, and rollback

- Environments and promotion path:
- Database migration scripts and verification:
- Existing data migration / backfill:
- Parallel run or shadow evaluation:
- Reconciliation approach:
- Cutover criteria:
- Abort criteria:
- Rollback steps:
- Post-deployment verification:
- Hypercare ownership:

## 10. Risks, controls, and residual risk

| ID | Risk / failure mode | Impact | Likelihood | Preventive control | Detective control | Recovery control | Owner | Residual rating |
|---|---|---|---|---|---|---|---|---|
| R1 |  |  |  |  |  |  |  |  |

## 11. Evidence register

| Evidence ID | Artefact | Required | Location | Version / commit | Owner | Reviewer | Status |
|---|---|---|---|---|---|---|---|
| E-01 | Architecture diagrams | Yes |  |  |  |  |  |
| E-02 | ADRs | Yes |  |  |  |  |  |
| E-03 | Complete source and xUnit solution | Yes |  |  |  |  |  |
| E-04 | Coverage report | Yes |  |  |  |  |  |
| E-05 | Rule composition and decision-matrix tests | If applicable |  |  |  |  |  |
| E-06 | Threat model / security review | Based on risk |  |  |  |  |  |
| E-07 | Performance and resilience results | Yes for critical components |  |  |  |  |  |
| E-08 | Operational runbook and dashboards | Yes |  |  |  |  |  |
| E-09 | Deployment and rollback evidence | Yes |  |  |  |  |  |
| E-10 | Documentation and usage examples | Yes |  |  |  |  |  |

## 12. Exceptions and conditions

No verbal exception is valid.

| Exception / unmet control | Reason | Compensating control | Risk owner | Expiry date | Remediation item | ARB decision |
|---|---|---|---|---|---|---|
|  |  |  |  |  |  |  |

## 13. Approvals

| Role | Name | Decision | Conditions | Date | Evidence / record |
|---|---|---|---|---|---|
| Business owner |  |  |  |  |  |
| Technical owner |  |  |  |  |  |
| Security / privacy |  |  |  |  |  |
| Operations / service owner |  |  |  |  |  |
| ARB chair / delegate |  |  |  |  |  |

## 14. Final ARB decision

- **Decision:** Approved / Approved with conditions / Rejected / More evidence required
- **Approved scope and version:**
- **Conditions and due dates:**
- **Approval expiry or review trigger:**
- **Production release authorised:** Yes / No
- **Decision record location:**

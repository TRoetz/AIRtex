# Volume 13: Geospatial Template Pack

## Document Control

| Field | Value |
|---|---|
| Template Pack ID | GSS-V13-TEMPLATES |
| Related Standard | GSS-V13 |
| Version | 1.0 |
| Status | Draft for Consultation |
| Owner | GIS Platform Owner |
| Architecture Custodian | Enterprise Architecture |
| Review Frequency | Annual or following a material Volume 13 change |
| Classification | Internal |

---

# Template Index

1. GIS Architecture Decision Record
2. Spatial Dataset Registration
3. Spatial Service Registration
4. Basemap Design and Registration
5. FME Integration Design
6. Vendor Spatial Integration Contract
7. Spatial Freshness Contract
8. Spatial Data Quality Plan
9. Spatial Schema Change Assessment
10. Spatial Editing and Write-Back Design
11. Imagery Acquisition Specification
12. Elevation, LiDAR and Point-Cloud Specification
13. ArcGIS Publication Request
14. GIS Security and Privacy Assessment
15. GIS Standards Conformance Assessment
16. Geospatial Standards Waiver
17. Vendor Spatial Onboarding
18. Vendor Spatial Offboarding
19. GIS Operational Runbook
20. Spatial Service Operational Acceptance
21. AI and Geospatial Impact Assessment
22. Spatial Incident and Data Correction Record
23. Worked Example ADR

---

# 1. GIS Architecture Decision Record

## ADR Metadata

| Field | Value |
|---|---|
| ADR ID | ADR-GIS-YYYY-NNN |
| Decision Title | |
| Status | Draft / Proposed / In ARB Review / Approved / Approved with Conditions / Needs Work / Rejected / Implemented / Superseded / Retired |
| Date Created | |
| Decision Date | |
| Review Date | |
| ADR Owner | |
| Business Owner | |
| Service Owner | |
| Data Owner | |
| Technical Owner | |
| GIS Platform Owner | |
| ARB Reference | |
| Project or Service | |
| Related Work Item | |
| Information Classification | |
| Risk Tier | Tier 1 / Tier 2 / Tier 3 |
| Supersedes | |
| Superseded By | |

## Context

Describe:

- The business problem.
- The service or capability affected.
- The current geospatial architecture.
- The spatial datasets involved.
- The ArcGIS services involved.
- The FME workflows involved.
- The vendor or external consumers involved.
- The reason a decision is required.
- Constraints.
- Assumptions.
- Current risks.

## Decision Required

State the decision in one sentence.

```text
The organisation must decide whether to:
```

## Scope of Decision

### In Scope

- 

### Out of Scope

- 

## Spatial Information Affected

| Dataset ID | Dataset | Authority Status | System of Record | Data Owner | Classification | CRS | Vertical Datum |
|---|---|---|---|---|---|---|---|
| | | | | | | | |

## Spatial Services Affected

| Service ID | Service | Type | Environment | Consumers | Current Version |
|---|---|---|---|---|---|
| | | | | | |

## FME Workflows Affected

| Integration ID | Workspace | Source | Destination | Schedule or Trigger | Owner |
|---|---|---|---|---|---|
| | | | | | |

## Options Considered

### Option 1: [Option Name]

#### Description

#### Architecture

#### Benefits

- 

#### Limitations

- 

#### Security and Privacy

#### Data Governance

#### Integration Impact

#### Operational Impact

#### Vendor Impact

#### Cost

#### Risks

| Risk | Impact | Likelihood | Mitigation |
|---|---|---|---|
| | | | |

---

### Option 2: [Option Name]

#### Description

#### Architecture

#### Benefits

- 

#### Limitations

- 

#### Security and Privacy

#### Data Governance

#### Integration Impact

#### Operational Impact

#### Vendor Impact

#### Cost

#### Risks

| Risk | Impact | Likelihood | Mitigation |
|---|---|---|---|
| | | | |

---

### Option 3: Do Nothing

Describe:

- Current-state risks.
- lifecycle risks.
- security risks.
- data-quality risks.
- vendor risks.
- operational consequences.
- costs of retaining the current state.

## Decision

```text
The organisation has decided to:
```

## Rationale

Explain why the selected option is preferred, including:

- Business outcome.
- target-state alignment.
- standards alignment.
- ownership.
- authority.
- security.
- interoperability.
- supportability.
- cost.
- transition feasibility.

## Consequences

### Positive Consequences

- 

### Negative Consequences

- 

### New Obligations

- 

### Technical Debt

- 

## Geodetic Implications

| Control | Decision |
|---|---|
| Horizontal CRS | |
| EPSG or OGC Identifier | |
| Axis Order | |
| Vertical Datum | |
| Height Method | |
| Coordinate Epoch | |
| Transformation Method | |
| Expected Transformation Accuracy | |
| Measurement Method | |

## Data Governance Implications

Document:

- System-of-Record impact.
- authority impact.
- metadata impact.
- quality impact.
- retention impact.
- deletion impact.
- legal-hold impact.
- lineage impact.
- cultural-data impact.
- statutory-disclosure impact.
- third-party licensing.

## Integration Implications

Document:

- ArcGIS service changes.
- FME workflow changes.
- schema changes.
- vendor-consumer changes.
- API or OGC impact.
- freshness impact.
- reconciliation impact.
- deletion-propagation impact.

## Security and Privacy Implications

Document:

- Authentication.
- authorisation.
- network routes.
- FortiGate inspection.
- public exposure.
- vendor access.
- sensitive geometry.
- personal-location information.
- offline copies.
- logging.
- data exfiltration.

## Operational Implications

Document:

- Monitoring.
- alerting.
- support.
- recovery.
- rollback.
- capacity.
- licences.
- costs.
- training.
- operational ownership.

## AI Implications

Document:

- AI consumers.
- model or service.
- authorised datasets.
- security trimming.
- freshness.
- citation requirements.
- sensitive-location controls.
- prohibited inferences.
- human-review requirements.

## Volume 13 Conformance

| Clause ID | Requirement | Assessment | Evidence | Waiver |
|---|---|---|---|---|
| GSS- | | Compliant / Not Compliant / Not Applicable | | |

## Approval Conditions

| Condition ID | Condition | Owner | Due Date | Go-Live Blocker | Evidence | Status |
|---|---|---|---|---|---|---|
| COND-001 | | | | Yes / No | | Open |

## Implementation Evidence

| Evidence | Reference |
|---|---|
| Repository | |
| FME Workspace | |
| ArcGIS Item | |
| Test Results | |
| Deployment | |
| Conformance Review | |
| CAB Reference | |

## Review Triggers

Review this ADR when:

- The ArcGIS platform version changes materially.
- The System of Record changes.
- The authoritative source changes.
- The CRS or vertical datum changes.
- A new vendor receives access.
- A schema-breaking change occurs.
- The information classification changes.
- The service becomes public.
- AI begins consuming the information.
- A material incident identifies an architectural weakness.

## Approval

| Role | Name | Decision | Date | Conditions |
|---|---|---|---|---|
| Business Owner | | | | |
| Service Owner | | | | |
| Data Owner | | | | |
| GIS Platform Owner | | | | |
| Security | | | | |
| Information Management | | | | |
| Enterprise Architecture | | | | |
| ARB | | | | |

---

# 2. Spatial Dataset Registration Template

## Dataset Identity

| Field | Value |
|---|---|
| Dataset ID | GEO-DATA-NNNN |
| Dataset Title | |
| Alternative Title | |
| Business Description | |
| Business Purpose | |
| Data Domain | |
| Feature Type | Point / Line / Polygon / Raster / Table / Network / 3D / Point Cloud |
| Lifecycle Status | Draft / In Assessment / Active / Suspended / Deprecated / Archived / Deleted at Source |
| Authority Status | Authoritative / Provisional / Non-Authoritative / Withdrawn |
| Risk Tier | Tier 1 / Tier 2 / Tier 3 |

## Ownership

| Role | Owner |
|---|---|
| Business Data Owner | |
| Data Steward | |
| GIS Custodian | |
| Technical Owner | |
| Service Owner | |
| Support Team | |
| Security Owner | |
| Information Management Contact | |

## Authority

| Field | Value |
|---|---|
| System of Record | |
| Authoritative Source | |
| Source Organisation | |
| Source Dataset | |
| Source Identifier | |
| Authority Scope | |
| Derived Dataset | Yes / No |
| Parent Dataset IDs | |
| Derivation Method | |
| Authority Approval Reference | |

## Spatial Characteristics

| Field | Value |
|---|---|
| Geometry Type | |
| Horizontal CRS | |
| EPSG or OGC Identifier | |
| Axis Order | |
| Vertical Datum | |
| Height Method | |
| Unit | |
| Coordinate Epoch | |
| Geographic Extent | |
| Spatial Resolution | |
| Positional Accuracy | |
| Vertical Accuracy | |
| Intended Scale Range | |
| Topology Rules | |

## Temporal Characteristics

| Field | Value |
|---|---|
| Source Effective Date | |
| Capture Date | |
| Last Source Update | |
| Last Successful Sync | |
| Update Frequency | |
| Freshness Threshold | |
| Next Expected Update | |
| Next Content Review | |
| Temporal Coverage | |

## Classification and Use

| Field | Value |
|---|---|
| The organisation's Classification | Open / Internal / Confidential / Restricted |
| Personal Information | Yes / No |
| Sensitive Geometry | Yes / No |
| Cultural Information | Yes / No |
| Statutory Use | Yes / No |
| Safety-Critical Use | Yes / No |
| Open-Data Status | |
| Permitted Uses | |
| Prohibited Uses | |
| Licence | |
| Attribution | |
| Redistribution Permitted | Yes / No / Conditional |
| AI Use Permitted | Yes / No / Conditional |

## Technical Location

| Field | Value |
|---|---|
| Source Connection | |
| Source Object | |
| Geodatabase | |
| ArcGIS Item ID | |
| Service Endpoint | |
| FME Workspace | |
| Schema Version | |
| Lineage Reference | |
| Monitoring Dashboard | |
| Runbook | |

## Quality

| Field | Value |
|---|---|
| Quality Status | |
| Completeness Threshold | |
| Accuracy Threshold | |
| Geometry Validation | |
| Topology Validation | |
| Domain Validation | |
| Known Issues | |
| Fitness-for-Purpose Statement | |
| Certification Status | |
| Certification Date | |
| Certifier | |

## Consumers

| Consumer ID | Consumer | Purpose | Interface | Version | Freshness Requirement |
|---|---|---|---|---|---|
| | | | | | |

## Retention and Lifecycle

| Field | Value |
|---|---|
| Retention Category | |
| Retention Period | |
| Legal Hold | Yes / No |
| Archive Requirement | |
| Deletion Process | |
| Deletion Propagation Required | |
| Retirement Owner | |
| Planned Retirement Date | |
| Replacement Dataset | |

---

# 3. Spatial Service Registration Template

## Service Identity

| Field | Value |
|---|---|
| Service ID | GEO-SVC-NNNN |
| Service Name | |
| Service Type | Feature / Map / Tile / Imagery / Geoprocessing / Network / OGC / Download |
| ArcGIS Item ID | |
| Environment | Development / Test / UAT / Production |
| Lifecycle Status | |
| Service Version | |
| Schema Version | |
| Risk Tier | |

## Ownership

| Role | Owner |
|---|---|
| Business Service Owner | |
| GIS Platform Owner | |
| Data Owner | |
| Technical Owner | |
| Item Owner | |
| Support Team | |

## Source

| Field | Value |
|---|---|
| Dataset ID | |
| System of Record | |
| Authoritative Source | |
| Authority Status | |
| Data Classification | |
| Freshness Contract | |

## Publication

| Field | Value |
|---|---|
| Publication Category | Internal / Restricted / Vendor / Cross-Agency / Public / Open Data |
| Target Audience | |
| ArcGIS Group | |
| Publicly Discoverable | Yes / No |
| Authoritative Badge | Yes / No |
| Cache Enabled | Yes / No |
| Scale Range | |
| Maximum Records | |
| Pagination | |
| Query Timeout | |
| Supported CRS | |
| OGC Interface | |
| Open Download Format | |

## Security

| Field | Value |
|---|---|
| Authentication | |
| Authorisation | |
| Entra Group | |
| Vendor Access | |
| Public Access | |
| FortiGate Inspection | |
| Private Connectivity | |
| Audit Logging | |
| Rate Limiting | |
| Exfiltration Controls | |

## Service Objectives

| Field | Value |
|---|---|
| Availability Target | |
| Response-Time Target | |
| Support Window | |
| RPO | |
| RTO | |
| Recovery-Test Frequency | |
| Expected Concurrent Users | |
| Expected Request Volume | |

## Monitoring

| Field | Value |
|---|---|
| Health Check | |
| Dashboard | |
| Alert Owner | |
| Last Successful Refresh | |
| Currency Status | |
| Delivery Status | |
| Certificate Expiry Monitoring | |
| Licence Capacity Monitoring | |

## Consumers

| Consumer | Owner | Purpose | Contract Version | Notification Contact |
|---|---|---|---|---|
| | | | | |

## Retirement

| Field | Value |
|---|---|
| Replacement Service | |
| Deprecation Date | |
| Retirement Date | |
| Consumer Notification Date | |
| Cache Disposal | |
| Archive Requirement | |

---

# 4. Basemap Design and Registration Template

## Basemap Identity

| Field | Value |
|---|---|
| Basemap ID | GEO-BASE-NNN |
| Basemap Name | |
| Purpose | |
| Audience | |
| Owner | |
| Custodian | |
| Classification | |
| Lifecycle Status | |
| ArcGIS Item ID | |

## Intended Use

### Approved Uses

- 

### Prohibited Uses

- Legal boundary determination.
- survey-grade positioning.
- engineering set-out.
- regulatory enforcement.
- emergency dispatch.
- asset certification.

Remove prohibitions only where the basemap is formally certified for that purpose.

## Constituent Layers

| Order | Dataset ID | Layer | Owner | Authority | Source Date | Min Scale | Max Scale |
|---:|---|---|---|---|---|---:|---:|
| 1 | | | | | | | |

## Cartography

| Field | Value |
|---|---|
| Visual Style | |
| Labelling Standard | |
| Dual-Name Treatment | |
| Accessibility Controls | |
| Colour Contrast | |
| Symbology Standard | |
| Scale Visibility | |
| Attribution Display | |
| Source and Freshness Display | |

## Geodetic Information

| Field | Value |
|---|---|
| Data CRS | |
| Tile CRS | |
| Display CRS | |
| Measurement Enabled | Yes / No |
| Measurement Restrictions | |

## Refresh and Cache

| Field | Value |
|---|---|
| Refresh Frequency | |
| Last Refresh | |
| Next Refresh | |
| Cache Strategy | |
| Cache Invalidation | |
| Offline Package Refresh | |
| Rollback Version | |

## Licensing

| Layer | Licence | Attribution | Public Rights | Derivative Rights |
|---|---|---|---|---|
| | | | | |

## Consumer Impact

| Consumer | Application | Owner | Notification Required |
|---|---|---|---|
| | | | |

## Approval

| Role | Approval | Date |
|---|---|---|
| GIS Platform Owner | | |
| Data Owners | | |
| Security | | |
| Information Management | | |
| Public Content Owner | | |

---

# 5. FME Integration Design Template

## Integration Identity

| Field | Value |
|---|---|
| Integration ID | FME-INT-NNNN |
| Integration Name | |
| Business Purpose | |
| Environment | |
| Risk Tier | |
| Lifecycle Status | |
| Workspace Name | |
| Workspace Version | |
| Repository | |
| Work Item | |

## Ownership

| Role | Owner |
|---|---|
| Business Owner | |
| Service Owner | |
| Data Owner | |
| Integration Owner | |
| FME Developer | |
| Technical Owner | |
| Support Team | |
| Vendor Owner | |

## Source

| Field | Value |
|---|---|
| Source System | |
| Source Dataset | |
| Source Authority | |
| Source Connection | |
| Source Schema Version | |
| Source CRS | |
| Source Vertical Datum | |
| Source Effective Timestamp | |
| Source Availability Window | |

## Destination

| Field | Value |
|---|---|
| Destination System | |
| Destination Dataset | |
| Destination Purpose | |
| Destination Schema Version | |
| Destination CRS | |
| Destination Vertical Datum | |
| Destination Authority Status | |
| Downstream Consumers | |

## Network Flow

```text
Source
  │
  ▼
Approved organisational Network Route
  │
  ▼
FortiGate Inspection
  │
  ▼
FME Flow
  │
  ▼
Validation and Transformation
  │
  ▼
Destination
```

## Connectivity

| Field | Value |
|---|---|
| Source DNS | |
| Destination DNS | |
| Protocol | |
| Ports | |
| Private Connectivity | |
| FortiGate Rule | |
| APIM Interface | |
| Proxy | |
| Firewall Owner | |

## Authentication and Authorisation

| Field | Value |
|---|---|
| Authentication Method | |
| Identity ID | |
| Identity Owner | |
| Credential Location | |
| Roles | |
| Permissions | |
| Access Review Date | |
| Expiry | |

## Trigger and Schedule

| Field | Value |
|---|---|
| Trigger Type | Schedule / Event / Manual / API |
| Frequency | |
| Run Window | |
| Timezone | |
| Timeout | |
| Concurrency | |
| Upstream Dependency | |
| Downstream Deadline | |
| Blackout Period | |

## Transformation Contract

| Source Field | Target Field | Source Type | Target Type | Transformation | Domain Mapping | Null Rule |
|---|---|---|---|---|---|---|
| | | | | | | |

## Geometry Transformation

| Control | Value |
|---|---|
| Source Geometry | |
| Target Geometry | |
| CRS Transformation | |
| Transformation Method | |
| Expected Accuracy | |
| Geometry Validation | |
| Invalid Geometry Handling | |
| Z and M Handling | |

## Synchronisation

| Field | Value |
|---|---|
| Sync Type | Full / Incremental / Event |
| Change-Detection Field | |
| Watermark | |
| Overlap Window | |
| Late-Arriving Data | |
| Out-of-Order Updates | |
| Idempotency Key | |
| Upsert Rule | |
| Duplicate Rule | |
| Delete Rule | |
| Replay Rule | |

## Reconciliation

| Measure | Source | Destination | Tolerance |
|---|---:|---:|---:|
| Record Count | | | |
| Geometry Count | | | |
| Inserts | | | |
| Updates | | | |
| Deletes | | | |
| Rejected Records | | | |
| Critical Attribute Total | | | |

## Error Handling

| Error Type | Handling | Retry | Escalation |
|---|---|---|---|
| Source unavailable | | | |
| Destination unavailable | | | |
| Invalid schema | | | |
| Invalid geometry | | | |
| Authentication failure | | | |
| Quality failure | | | |

## Freshness

| Field | Value |
|---|---|
| Expected Frequency | |
| Maximum Acceptable Age | |
| Warning Threshold | |
| Breach Threshold | |
| Last Successful Sync | |
| Next Expected Sync | |
| Stale Behaviour | |
| Escalation Owner | |

## Monitoring

Required telemetry:

```yaml
integrationId:
workspaceVersion:
correlationId:
sourceEffectiveTime:
startTime:
completionTime:
recordsRead:
recordsWritten:
recordsUpdated:
recordsDeleted:
recordsRejected:
reconciliationResult:
deliveryStatus:
currencyStatus:
```

## Testing

- [ ] Source connectivity tested.
- [ ] Destination connectivity tested.
- [ ] Authentication tested.
- [ ] Authorisation tested.
- [ ] Schema mapping tested.
- [ ] CRS transformation tested.
- [ ] Vertical transformation tested.
- [ ] Duplicate processing tested.
- [ ] Replay tested.
- [ ] Deletion tested.
- [ ] Reconciliation tested.
- [ ] Failure handling tested.
- [ ] Performance tested.
- [ ] Recovery tested.

## Deployment

| Field | Value |
|---|---|
| Build Pipeline | |
| Release Pipeline | |
| Configuration Store | |
| Test Environment | |
| Production Environment | |
| Rollback Version | |
| CAB Reference | |

## Supporting Evidence

| Evidence | Link |
|---|---|
| Source-to-Target Mapping | |
| Test Evidence | |
| Security Assessment | |
| Deployment Evidence | |
| Runbook | |
| Monitoring Dashboard | |

---

# 6. Vendor Spatial Integration Contract Template

## Contract Identity

| Field | Value |
|---|---|
| Integration ID | |
| Contract Reference | |
| Statement of Work | |
| The organisation's Business Owner | |
| The organisation's Service Owner | |
| The organisation's Data Owner | |
| Vendor | |
| Vendor Technical Owner | |
| Effective Date | |
| Expiry Date | |
| Risk Tier | |

## Business Purpose

## Permitted Use

## Prohibited Use

## Data Scope

| Dataset ID | Attributes | Geographic Extent | History | Classification |
|---|---|---|---|---|
| | | | | |

## Interface

| Field | Value |
|---|---|
| Interface Type | |
| Endpoint | |
| Protocol | |
| Interface Version | |
| Schema Version | |
| CRS | |
| Axis Order | |
| Vertical Datum | |
| Format | |

## Security

| Field | Value |
|---|---|
| Authentication | |
| Authorisation | |
| Vendor Identity | |
| Source Networks | |
| FortiGate Control | |
| Encryption | |
| Audit Logging | |
| Access Expiry | |
| Access Review | |

## Freshness

| Field | Value |
|---|---|
| Source Update Frequency | |
| Publication Frequency | |
| Delivery Frequency | |
| Maximum Age | |
| Warning Threshold | |
| Breach Threshold | |
| Vendor Notification | |
| Business Consequence | |
| Contractual Remedy | |

## Quality

| Field | Value |
|---|---|
| Completeness Threshold | |
| Accuracy Threshold | |
| Geometry Rules | |
| Attribute Rules | |
| Reconciliation | |
| Rejection Handling | |

## Retention

| Field | Value |
|---|---|
| Vendor Retention Period | |
| The organisation's Retention Category | |
| Offline Copies Permitted | |
| Backups | |
| Legal Hold Process | |
| Disposal Method | |
| Disposal Evidence | |

## Onward Sharing

List all:

- Subprocessors.
- related companies.
- hosting providers.
- analytics providers.
- support providers.
- AI services.

## Change Notification

The vendor must be notified of:

- Schema changes.
- domain changes.
- CRS changes.
- datum changes.
- service URL changes.
- authentication changes.
- classification changes.
- service retirement.
- freshness changes.

## Exit Requirements

- [ ] Credentials revoked.
- [ ] Firewall rules removed.
- [ ] APIs disabled.
- [ ] Feeds stopped.
- [ ] The organisation's data returned.
- [ ] Vendor copies disposed.
- [ ] Subprocessor copies disposed.
- [ ] Written confirmation received.
- [ ] Final reconciliation completed.
- [ ] Audit evidence stored.

---

# 7. Spatial Freshness Contract Template

## Identification

| Field | Value |
|---|---|
| Freshness Contract ID | FRESH-NNNN |
| Dataset ID | |
| Integration ID | |
| Source System | |
| Source Owner | |
| Publisher | |
| Consumer | |
| Business Process | |
| Risk Tier | |

## Timing

| Field | Value |
|---|---|
| Source Update Frequency | |
| Source Availability Time | |
| Publication Frequency | |
| Delivery Frequency | |
| Timezone | |
| Maximum Acceptable Age | |
| Warning Threshold | |
| Breach Threshold | |
| Reconciliation Frequency | |

## Required Metadata

```yaml
datasetId:
schemaVersion:
sourceSystem:
sourceEffectiveTime:
extractStartedTime:
extractCompletedTime:
publishedTime:
lastSuccessfulSyncTime:
nextExpectedSyncTime:
recordCount:
geometryCount:
coordinateReferenceSystem:
verticalDatum:
qualityStatus:
deliveryStatus:
currencyStatus:
authorityStatus:
correlationId:
```

## Behaviour Matrix

| Delivery | Currency | Authority | Required Behaviour |
|---|---|---|---|
| Healthy | Within Window | Authoritative | Display and permit approved use |
| Healthy | Approaching Threshold | Authoritative | Display and monitor |
| Healthy | Threshold Breached | Withdrawn | Warn, suppress, or block according to process criticality |
| Failed | Within Window | Authoritative | Use last known good data within approved tolerance |
| Failed | Threshold Breached | Withdrawn | Block dependent process or invoke approved fallback |
| Suspended | Not Applicable | Withdrawn | Do not publish |

## Escalation

| Threshold | Notification | Owner | Required Action |
|---|---|---|---|
| Warning | | | |
| Breach | | | |
| Extended Breach | | | |
| Repeated Breach | | | |

## Approval

| Role | Name | Date |
|---|---|---|
| Data Owner | | |
| Service Owner | | |
| Integration Owner | | |
| Vendor | | |

---

# 8. Spatial Data Quality Plan Template

## Dataset

| Field | Value |
|---|---|
| Dataset ID | |
| Dataset | |
| Data Owner | |
| Data Steward | |
| Risk Tier | |
| Intended Use | |
| Prohibited Use | |

## Quality Rules

| Rule ID | Dimension | Rule | Threshold | Severity | Owner |
|---|---|---|---:|---|---|
| DQ-001 | Completeness | | | | |
| DQ-002 | Positional Accuracy | | | | |
| DQ-003 | Attribute Accuracy | | | | |
| DQ-004 | Topology | | | | |
| DQ-005 | Currency | | | | |
| DQ-006 | Uniqueness | | | | |

## Validation Schedule

| Validation | Frequency | Tool | Evidence | Owner |
|---|---|---|---|---|
| | | | | |

## Exception Workflow

```text
Quality Failure
      │
      ▼
Quarantine or Flag
      │
      ▼
Assign Owner
      │
      ▼
Assess Business Impact
      │
      ├────► Correct at Source
      ├────► Correct Through Approved Process
      └────► Risk Acceptance
      │
      ▼
Revalidate
      │
      ▼
Close with Evidence
```

## Quality Exception Register

| Exception ID | Feature or Batch | Rule | Severity | Impact | Owner | Status | Evidence |
|---|---|---|---|---|---|---|---|
| | | | | | | | |

## Certification

| Field | Value |
|---|---|
| Certification Status | |
| Certification Scope | |
| Certifier | |
| Certification Date | |
| Expiry or Review Date | |
| Known Limitations | |

---

# 9. Spatial Schema Change Assessment Template

## Change Identity

| Field | Value |
|---|---|
| Change ID | GEO-SCH-NNNN |
| Dataset ID | |
| Current Version | |
| Proposed Version | |
| Change Owner | |
| Effective Date | |
| Breaking Change | Yes / No |

## Change Description

## Fields Added

| Field | Type | Definition | Mandatory | Default |
|---|---|---|---|---|
| | | | | |

## Fields Changed

| Field | Current | Proposed | Consumer Impact |
|---|---|---|---|
| | | | |

## Fields Deprecated or Removed

| Field | Deprecation Date | Removal Date | Replacement |
|---|---|---|---|
| | | | |

## Spatial Changes

- [ ] Geometry type change.
- [ ] CRS change.
- [ ] vertical-datum change.
- [ ] topology change.
- [ ] precision change.
- [ ] spatial-extent change.
- [ ] Z or M change.

## Consumer Impact

| Consumer | Owner | Impact | Test Required | Migration Date |
|---|---|---|---|---|
| | | | | |

## FME Impact

| Workspace | Change Required | Owner | Test Evidence |
|---|---|---|---|
| | | | |

## Transition

Document:

- Parallel version.
- deprecation period.
- test service.
- consumer notification.
- rollback.
- retirement.

## Approval

| Role | Decision | Date |
|---|---|---|
| Data Owner | | |
| GIS Platform Owner | | |
| Integration Owner | | |
| Vendor Owners | | |
| ARB if material | | |

---

# 10. Spatial Editing and Write-Back Design Template

## Editing Scope

| Field | Value |
|---|---|
| Dataset ID | |
| Editing Application | |
| System of Record | |
| Edit Audience | |
| Risk Tier | |
| Versioning Model | |
| Offline Editing | Yes / No |
| Vendor Editing | Yes / No |

## Attribute Authority

| Attribute | Authoritative Role or Source | Edit Role | Approval Required |
|---|---|---|---|
| | | | |

## Workflow

```text
User or Vendor Edit
        │
        ▼
Authentication and Authorisation
        │
        ▼
Staging or Edit Version
        │
        ▼
Schema, Geometry and Domain Validation
        │
        ▼
Review and Approval
        │
        ▼
System of Record
        │
        ▼
FME or ArcGIS Synchronisation
        │
        ▼
Publication and Reconciliation
```

## Conflict Rules

| Conflict | Precedence | Notification | Resolution Owner |
|---|---|---|---|
| Source changed after offline checkout | | | |
| Vendor and the organisation's edit same feature | | | |
| Geometry and attributes conflict | | | |
| Field observation contradicts source | | | |

## Offline Controls

- [ ] Device managed.
- [ ] Device encrypted.
- [ ] Authentication required.
- [ ] Offline scope minimised.
- [ ] Package expiry set.
- [ ] Synchronisation interval set.
- [ ] Lost-device process defined.
- [ ] Remote wipe available.
- [ ] Local cache disposal defined.

## Audit

Record:

- Editor.
- edit timestamp.
- original value.
- new value.
- source.
- device.
- approval.
- version.
- conflict.
- final disposition.

---

# 11. Imagery Acquisition Specification Template

## Acquisition

| Field | Value |
|---|---|
| Acquisition ID | IMG-NNNN |
| Purpose | |
| Area of Interest | |
| Capture Window | |
| Supplier | |
| Sensor | |
| Platform | |
| Risk Tier | |

## Technical Requirements

| Requirement | Value |
|---|---|
| Ground Sample Distance | |
| Horizontal Accuracy | |
| Vertical Accuracy | |
| Horizontal CRS | |
| Vertical Datum | |
| Coordinate Epoch | |
| Forward Overlap | |
| Side Overlap | |
| Cloud Tolerance | |
| Shadow Tolerance | |
| Colour Standard | |
| Radiometric Standard | |
| Nodata Treatment | |
| File Format | |
| Compression | |
| Tiling | |

## Deliverables

- [ ] Source imagery.
- [ ] orthorectified imagery.
- [ ] footprints.
- [ ] mosaic.
- [ ] seamlines.
- [ ] quality report.
- [ ] control information.
- [ ] metadata.
- [ ] licence.
- [ ] attribution.
- [ ] derivative products.
- [ ] rejected-area report.

## Licensing

| Right | Permitted |
|---|---|
| Internal Use | |
| Vendor Sharing | |
| Cross-Agency Sharing | |
| Public Publication | |
| Derivative Products | |
| Commercial Reuse | |
| AI Use | |

## Acceptance

| Test | Threshold | Result | Evidence |
|---|---|---|---|
| Spatial accuracy | | | |
| Coverage completeness | | | |
| Cloud | | | |
| Shadow | | | |
| Colour consistency | | | |
| CRS | | | |
| Metadata | | | |

---

# 12. Elevation, LiDAR and Point-Cloud Specification Template

## Product Identity

| Field | Value |
|---|---|
| Product ID | ELEV-NNNN |
| Product Type | LiDAR / Point Cloud / DEM / DTM / DSM / Contour / Flood Surface / 3D Mesh |
| Purpose | |
| Owner | |
| Supplier | |
| Capture Date | |
| Risk Tier | |

## Reference and Accuracy

| Field | Value |
|---|---|
| Horizontal CRS | |
| Vertical Datum | |
| Height Method | |
| Coordinate Epoch | |
| Horizontal Accuracy | |
| Vertical Accuracy | |
| Point Density | |
| Spatial Resolution | |

## Processing

| Field | Value |
|---|---|
| Classification Standard | |
| Ground Classification | |
| Noise Removal | |
| Breaklines | |
| Hydrological Conditioning | |
| Void Handling | |
| Tiling | |
| Format | |
| Derivative Products | |

## Fitness for Purpose

### Approved Uses

- 

### Prohibited Uses

- 

## Quality Evidence

| Test | Result | Evidence |
|---|---|---|
| Vertical accuracy | | |
| Horizontal accuracy | | |
| Classification accuracy | | |
| Coverage | | |
| Density | | |
| Voids | | |
| Hydro enforcement | | |

---

# 13. ArcGIS Publication Request Template

## Request

| Field | Value |
|---|---|
| Publication Request ID | PUB-NNNN |
| Requester | |
| Dataset ID | |
| Service Type | |
| Environment | |
| Target Audience | |
| Publication Category | |
| Risk Tier | |

## Governance

- [ ] Data Owner approval obtained.
- [ ] Classification confirmed.
- [ ] metadata complete.
- [ ] authority status confirmed.
- [ ] licence rights confirmed.
- [ ] privacy reviewed.
- [ ] security reviewed.
- [ ] cultural-data controls reviewed.
- [ ] public-disclosure review completed.
- [ ] AI use considered.

## Service Configuration

| Field | Value |
|---|---|
| Service Name | |
| ArcGIS Folder | |
| ArcGIS Group | |
| Item Owner | |
| Feature Access | |
| Editing | |
| Sync | |
| Export | |
| Query | |
| Maximum Records | |
| Pagination | |
| Cache | |
| Scale Range | |
| Supported CRS | |

## Performance and Support

| Field | Value |
|---|---|
| Availability Target | |
| Query Target | |
| Consumer Volume | |
| Monitoring | |
| Alert Owner | |
| Support Team | |
| Runbook | |
| Recovery | |
| Retirement Review | |

## Approval

| Role | Decision | Date |
|---|---|---|
| Data Owner | | |
| GIS Platform Owner | | |
| Security | | |
| Information Management | | |
| Public Content Owner | | |

---

# 14. GIS Security and Privacy Assessment Template

## Solution

| Field | Value |
|---|---|
| Assessment ID | GIS-SPA-NNNN |
| Service or Dataset | |
| Owner | |
| Risk Tier | |
| Classification | |
| Public Exposure | Yes / No |
| Vendor Exposure | Yes / No |
| AI Exposure | Yes / No |

## Sensitive Information

- [ ] Personal location.
- [ ] employee location.
- [ ] customer location.
- [ ] private-property detail.
- [ ] critical infrastructure.
- [ ] emergency-management information.
- [ ] sensitive environmental location.
- [ ] cultural or heritage location.
- [ ] unpublished planning data.
- [ ] security assets.

## Security Controls

| Control | Design | Evidence |
|---|---|---|
| Authentication | | |
| Authorisation | | |
| Least privilege | | |
| FortiGate inspection | | |
| Private connectivity | | |
| Encryption | | |
| Logging | | |
| Bulk export restriction | | |
| Rate limiting | | |
| Offline protection | | |
| Vendor controls | | |

## Privacy Controls

Document:

- Purpose.
- lawful basis.
- minimisation.
- transparency.
- retention.
- access.
- correction.
- disclosure.
- location sharing.
- privacy assessment.
- incident response.

## Spatial Generalisation

| Dataset | Exact Geometry Permitted | Public Generalisation | Suppression Rule |
|---|---|---|---|
| | | | |

## Approval

| Role | Decision | Conditions |
|---|---|---|
| Data Owner | | |
| Privacy | | |
| Security | | |
| Information Management | | |
| Cultural Authority if required | | |

---

# 15. GIS Standards Conformance Assessment Template

## Assessment

| Field | Value |
|---|---|
| Assessment ID | GSS-CONF-NNNN |
| Project or Service | |
| Change | |
| Assessor | |
| Technical Owner | |
| Risk Tier | |
| Release | |
| Date | |

## Clause Assessment

| Clause ID | Requirement | Applies | Status | Evidence | Waiver ID | Owner |
|---|---|---|---|---|---|---|
| GSS-0102 | Authoritative source identified | Yes | Compliant | | | |
| GSS-0103 | Metadata complete | Yes | | | | |
| GSS-0105 | Approved network transit | Yes | | | | |
| GSS-0106 | Freshness measurable | Yes | | | | |
| GSS-0801 | FortiGate inspection | Yes | | | | |
| GSS-1101 | Catalogue registered | Yes | | | | |
| GSS-1304 | QA before publication | Yes | | | | |

## Outcome

```text
Conformant
Conformant with Approved Waivers
Not Conformant
Evidence Pending
```

## Release Decision

| Role | Decision | Date |
|---|---|---|
| Technical Owner | | |
| GIS Platform Owner | | |
| Data Owner | | |
| Security | | |
| Architecture | | |

---

# 16. Geospatial Standards Waiver Template

## Waiver

| Field | Value |
|---|---|
| Waiver ID | GSS-WVR-NNNN |
| Clause ID | |
| Service or Dataset | |
| Requested By | |
| Risk Tier | |
| Classification | |
| Vendor | |
| Effective Date | |
| Expiry Date | |

## Requirement Not Met

## Business Justification

## Technical Justification

## Risk

| Risk | Impact | Likelihood | Owner |
|---|---|---|---|
| | | | |

## Compensating Controls

## Remediation Plan

| Action | Owner | Due Date | Evidence |
|---|---|---|---|
| | | | |

## Approval

| Role | Decision | Date | Conditions |
|---|---|---|---|
| Data Owner | | | |
| GIS Platform Owner | | | |
| Security | | | |
| Information Management | | | |
| Architecture | | | |

---

# 17. Vendor Spatial Onboarding Template

## Vendor

| Field | Value |
|---|---|
| Vendor | |
| Contract | |
| Statement of Work | |
| Business Sponsor | |
| The organisation's Service Owner | |
| Vendor Owner | |
| Start Date | |
| End Date | |
| Risk Tier | |

## Requested Data

| Dataset ID | Attributes | Extent | History | Frequency | Purpose |
|---|---|---|---|---|---|
| | | | | | |

## Technical Access

| Field | Value |
|---|---|
| Interface | |
| Test Endpoint | |
| Production Endpoint | |
| Authentication | |
| Vendor Identity | |
| Source IP | |
| Private Connectivity | |
| FortiGate Rule | |
| Certificate Expiry | |
| Access Review | |

## Governance

- [ ] Data Owner approval.
- [ ] minimum data scoped.
- [ ] licence rights confirmed.
- [ ] retention agreed.
- [ ] onward sharing declared.
- [ ] subprocessors declared.
- [ ] schema agreed.
- [ ] CRS agreed.
- [ ] vertical datum agreed.
- [ ] freshness agreed.
- [ ] test evidence accepted.
- [ ] monitoring operational.
- [ ] support route confirmed.
- [ ] exit plan agreed.

---

# 18. Vendor Spatial Offboarding Template

## Offboarding Identity

| Field | Value |
|---|---|
| Offboarding ID | VEND-OFF-NNNN |
| Vendor | |
| Contract | |
| Owner | |
| Trigger | Expiry / Termination / Replacement / Service Retirement |
| Feed Stop Date | |
| Completion Date | |

## Access Removal

- [ ] User accounts removed.
- [ ] service identities revoked.
- [ ] API keys revoked.
- [ ] certificates revoked.
- [ ] OAuth grants removed.
- [ ] firewall rules removed.
- [ ] private connections removed.
- [ ] ArcGIS group access removed.
- [ ] FME schedules stopped.

## Data Disposal

| Copy Type | Location | Retention | Disposal Required | Evidence |
|---|---|---|---|---|
| Vendor operational copy | | | | |
| Backup | | | | |
| Subprocessor copy | | | | |
| Offline copy | | | | |
| Test data | | | | |

## Closure

- [ ] Consumers notified.
- [ ] replacement service operational.
- [ ] final reconciliation completed.
- [ ] vendor disposal confirmed.
- [ ] subprocessor disposal confirmed.
- [ ] catalogue updated.
- [ ] contract record updated.
- [ ] evidence archived.
- [ ] audit right invoked if required.

---

# 19. GIS Operational Runbook Template

## Service Description

| Field | Value |
|---|---|
| Service | |
| Service ID | |
| Business Purpose | |
| Service Owner | |
| GIS Platform Owner | |
| Support Team | |
| Support Hours | |
| Risk Tier | |

## Health Checks

| Check | Method | Expected Result | Frequency |
|---|---|---|---|
| ArcGIS Portal | | | |
| ArcGIS Server | | | |
| Data Store | | | |
| Enterprise Geodatabase | | | |
| FME Flow | | | |
| Vendor Feeds | | | |
| Freshness | | | |

## Alerts

| Alert | Severity | Owner | Runbook Step |
|---|---|---|---|
| | | | |

## Common Incidents

### FME Job Failure

#### Symptoms

#### Diagnostic Queries

#### Recovery

#### Escalation

### ArcGIS Feature Service Unavailable

#### Symptoms

#### Diagnostic Queries

#### Recovery

#### Escalation

### Dataset Stale

#### Symptoms

#### Business Impact

#### Required User Warning

#### Recovery

#### Escalation

### Invalid Geometry

#### Symptoms

#### Quarantine Process

#### Correction Process

### Vendor Not Receiving Updates

#### Connectivity Checks

#### Authentication Checks

#### Batch Reconciliation

#### Vendor Notification

## Start Procedure

## Stop Procedure

## Recovery Procedure

## Rollback Procedure

## Failover Procedure

## Credential Process

The runbook must not contain passwords, secrets, certificates, tokens, or connection strings.

## Dependencies

| Dependency | Owner | Failure Impact | Support Route |
|---|---|---|---|
| | | | |

---

# 20. Spatial Service Operational Acceptance Template

## Service

| Field | Value |
|---|---|
| Service ID | |
| Service | |
| Release | |
| Service Owner | |
| Support Owner | |
| Acceptance Date | |

## Acceptance Controls

### Ownership

- [ ] Service Owner assigned.
- [ ] Data Owner assigned.
- [ ] GIS Platform Owner assigned.
- [ ] Technical Owner assigned.
- [ ] Support Team assigned.

### Documentation

- [ ] HLD complete.
- [ ] LLD complete.
- [ ] ADRs complete.
- [ ] metadata complete.
- [ ] lineage complete.
- [ ] integration design complete.
- [ ] runbook complete.
- [ ] support guide complete.

### Engineering

- [ ] Source transferred.
- [ ] FME source controlled.
- [ ] pipelines operational.
- [ ] configuration externalised.
- [ ] rollback available.

### Data

- [ ] authority confirmed.
- [ ] CRS confirmed.
- [ ] vertical datum confirmed.
- [ ] quality accepted.
- [ ] freshness monitored.
- [ ] reconciliation accepted.

### Security

- [ ] Authentication tested.
- [ ] authorisation tested.
- [ ] FortiGate route validated.
- [ ] logging operational.
- [ ] vendor access reviewed.

### Operations

- [ ] Monitoring operational.
- [ ] alerts tested.
- [ ] recovery tested.
- [ ] rollback tested.
- [ ] support trained.
- [ ] vendor escalation confirmed.

## Outstanding Items

| Item | Risk | Owner | Due Date | Go-Live Blocker |
|---|---|---|---|---|
| | | | | |

## Acceptance

| Role | Decision | Date | Conditions |
|---|---|---|---|
| Service Owner | | | |
| Data Owner | | | |
| Support Owner | | | |
| GIS Platform Owner | | | |
| Security | | | |

---

# 21. AI and Geospatial Impact Assessment Template

## AI Solution

| Field | Value |
|---|---|
| Assessment ID | AI-GEO-NNNN |
| Solution | |
| Business Purpose | |
| AI Service | |
| Model | |
| Agent | |
| Owner | |
| Risk Classification | |

## Spatial Sources

| Dataset ID | Authority | Freshness | Accuracy | Classification | AI Use Approved |
|---|---|---|---|---|---|
| | | | | | |

## AI Controls

- [ ] Sources identifiable.
- [ ] citations presented.
- [ ] security trimming enforced.
- [ ] stale-data handling defined.
- [ ] withdrawn authority respected.
- [ ] sensitive locations protected.
- [ ] cultural-data restrictions enforced.
- [ ] coordinate uncertainty disclosed.
- [ ] vertical-datum limitations disclosed.
- [ ] prohibited inferences defined.
- [ ] human review implemented.
- [ ] agent actions constrained.
- [ ] monitoring operational.

## Prohibited Outputs

The AI solution must not present as authoritative:

- Unsourced locations.
- stale boundaries.
- non-authoritative copies.
- unverified routes.
- inferred protected locations.
- engineering heights without a valid vertical datum.
- legal boundaries from a general basemap.
- regulatory conclusions from data not certified for that purpose.

## Evaluation

| Test | Threshold | Result | Evidence |
|---|---|---|---|
| Source citation | | | |
| Coordinate accuracy | | | |
| Freshness handling | | | |
| Security trimming | | | |
| Sensitive-location protection | | | |
| Hallucinated location rate | | | |
| Agent action boundary | | | |

---

# 22. Spatial Incident and Data Correction Record

## Incident

| Field | Value |
|---|---|
| Incident ID | GEO-INC-NNNN |
| Detected Date | |
| Detected By | |
| Dataset | |
| Service | |
| FME Integration | |
| Vendor | |
| Severity | |
| Classification | |

## Description

## Business Impact

## Geographic Impact

## Temporal Impact

## Affected Consumers

| Consumer | Impact | Notification |
|---|---|---|
| | | |

## Immediate Controls

- [ ] Publication suspended.
- [ ] authority withdrawn.
- [ ] stale warning displayed.
- [ ] vendor notified.
- [ ] dependent process blocked.
- [ ] last known good version restored.
- [ ] security notified.
- [ ] privacy notified.

## Root Cause

## Correction

| Field | Value |
|---|---|
| Corrected at Source | Yes / No |
| Corrected Dataset Version | |
| Republished Version | |
| FME Replay | |
| Reconciliation Result | |
| Vendor Confirmation | |
| Offline Package Action | |
| AI Index Action | |

## Closure Evidence

---

# 23. Worked GIS ADR Example

# ADR-GIS-2026-001: Vendor Consumption of Authoritative Property Layers

## Status

Proposed

## Context

A vendor-hosted business application requires access to the organisation's property and parcel context.

The vendor has requested a scheduled copy of the full enterprise feature class.

The organisation must determine whether to:

1. Provide direct database access.
2. Provide a scheduled file extract.
3. Publish a governed spatial data product through an approved service.
4. Allow the vendor to maintain its own uncontrolled copy.

The relevant information has multiple downstream consumers and requires consistent:

- Ownership.
- schema.
- coordinate reference.
- freshness.
- deletion.
- monitoring.
- vendor exit.

## Decision Required

Determine the approved pattern for providing current property spatial information to the vendor.

## Options Considered

### Option 1: Direct Enterprise Geodatabase Access

#### Benefits

- Low integration-development effort.
- Immediate access to source information.

#### Limitations

- Excessive coupling.
- difficult access control.
- schema exposure.
- increased security risk.
- vendor dependency on internal implementation.
- limited contract isolation.

### Option 2: Scheduled File Extract

#### Benefits

- Simple to generate.
- simple for the vendor to ingest.

#### Limitations

- Weak freshness visibility.
- difficult deletion propagation.
- risk of unmanaged copies.
- limited consumer reconciliation.
- file-format limitations.
- manual failure investigation.

### Option 3: Governed Vendor Spatial Data Product

#### Benefits

- Contracted schema.
- data minimisation.
- controlled access.
- observable freshness.
- consumer reconciliation.
- versioning.
- traceable vendor use.
- clearer exit controls.

#### Limitations

- Requires an integration implementation.
- requires service ownership.
- requires monitoring and support.

## Decision

Adopt a governed vendor spatial data product.

The integration will use:

```text
Authoritative Property System
            │
            ▼
Approved FME Workflow
            │
            ▼
Validated Vendor Spatial Data Product
            │
            ▼
FortiGate-Inspected Publication Path
            │
            ▼
Approved Vendor Interface
```

The vendor must not receive direct database access.

## Rationale

The selected option provides the clearest separation between:

- Source system.
- authoritative spatial product.
- integration contract.
- vendor copy.
- operational ownership.

It supports the Volume 13 requirements for:

- Authoritative source traceability.
- least-privileged access.
- freshness.
- reconciliation.
- schema versioning.
- deletion handling.
- vendor offboarding.

## Consequences

### Positive

- Vendor receives only required information.
- The organisation retains control of the interface.
- Freshness becomes measurable.
- Schema changes can be governed.
- Vendor exit can be controlled.

### Negative

- The organisation must operate an additional integration.
- Monitoring and support are required.
- Consumer-version management is required.
- Reconciliation must be developed.

## Geodetic Requirements

| Field | Decision |
|---|---|
| Authoritative CRS | [National Geodetic Datum / National Projected CRS] |
| EPSG | [CODE] |
| Vendor Exchange CRS | [SET] |
| Transformation | Recorded in FME lineage |
| Axis Order | Explicitly defined in contract |
| Accuracy | Inherited from the authoritative source and disclosed in metadata |

## Freshness

| Field | Requirement |
|---|---|
| Source Update | [SET] |
| Vendor Delivery | [SET] |
| Warning Threshold | [SET] |
| Breach Threshold | [SET] |
| Stale Behaviour | Vendor warned and dependent process assessed |
| Reconciliation | Source, publication, and vendor counts compared |

## Security

- Vendor authentication is required.
- Vendor authorisation is restricted to the approved data product.
- Traffic uses approved organisational security transit.
- Bulk extraction is limited to the contracted scope.
- Audit logging is enabled.
- Vendor access has an expiry date.

## Vendor Exit

At contract exit:

- Credentials are revoked.
- interfaces are disabled.
- firewall rules are removed.
- vendor copies are disposed of.
- subprocessors provide disposal confirmation.
- final reconciliation is completed.
- evidence is retained.

## Review Triggers

Review this ADR when:

- The property System of Record changes.
- The exchange schema changes materially.
- The vendor requests write access.
- The dataset becomes public.
- the classification changes.
- the CRS changes.
- AI begins consuming the vendor copy.
- the contract is renewed or replaced.
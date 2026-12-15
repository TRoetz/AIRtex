# Volume 13: Geospatial, GIS and Spatial Integration Standards

## Document Control

| Field | Value |
|---|---|
| Document ID | GSS-V13 |
| Document Title | Geospatial, GIS and Spatial Integration Standards |
| Version | 3.0 |
| Status | Draft for Consultation |
| Standard Owner | [SET: Accountable organisational Role] |
| Technical Custodian | GIS Platform Owner |
| Business Sponsor | [SET] |
| Approving Authority | [SET: ARB, Information Governance Forum, ELT, or Delegated Authority] |
| Approval Date | [SET] |
| Effective Date | [SET] |
| Next Mandatory Review | Twelve months after the effective date |
| Supersedes | [SET: Previous GIS, FME, mapping, and spatial integration standards] |
| Classification | Internal |
| Applies To | The organisation's employees, contractors, vendors, delivery partners, managed service providers, and shared-service consumers |
| Business Service | Geospatial and Location Services |

---

# 0. Document Administration

## 0.1 Purpose of This Standard

This standard defines how the organisation governs, designs, acquires, creates, edits, stores, integrates, publishes, consumes, secures, monitors, supports, archives, and retires geospatial information and GIS services.

The standard applies to:

- ArcGIS Enterprise.
- ArcGIS Online.
- ArcGIS Pro.
- ArcGIS Portal.
- ArcGIS Server.
- ArcGIS Data Store.
- Enterprise geodatabases.
- map services.
- feature services.
- imagery services.
- tile services.
- geoprocessing services.
- Survey123.
- Field Maps.
- Experience Builder.
- web maps.
- public mapping applications.
- basemaps.
- aerial imagery.
- elevation models.
- LiDAR.
- point clouds.
- 3D and digital-twin datasets.
- FME Form.
- FME Flow.
- FME Workbench.
- FME-based integrations.
- vendor spatial-data exchanges.
- spatial APIs and events.
- spatial analytics.
- spatial data products.
- AI solutions consuming spatial information.

The standard ensures that geospatial information remains:

- Authoritative.
- discoverable.
- current.
- secure.
- interoperable.
- supportable.
- reusable.
- observable.
- accurately represented.
- traceable to accountable owners.

---

## 0.2 Status of This Standard

This document is a binding organisational architecture and engineering standard once approved.

Mandatory requirements apply to:

- New spatial services.
- material changes to existing spatial services.
- new vendor spatial integrations.
- new public or partner data publication.
- new FME workflows.
- material schema changes.
- GIS platform upgrades.
- spatial services used by AI.
- production migrations.
- material changes to access, ownership, classification, or authority.

Legacy services must follow the transition process defined in this standard.

---

## 0.3 Normative Language

### Must

A mandatory requirement.

Non-compliance requires an approved waiver.

### Must Not

A mandatory prohibition.

A departure requires an approved waiver unless the clause explicitly prohibits waiver.

### Should

The normal organisational expectation.

A departure must be justified in the applicable design, change, or governance record.

### May

A permitted option.

### Will

A statement of the organisation's organisational intent rather than a direct obligation on the reader.

### Informative

Explanatory guidance, diagrams, examples, or implementation advice.

Informative content does not override a mandatory requirement.

---

## 0.4 Requirement Classification

Each normative requirement uses a stable identifier and classification.

```text
GSS-NNNN [M]
GSS-NNNN [S]
GSS-NNNN [I]
```

| Marker | Meaning |
|---|---|
| `[M]` | Mandatory and subject to compliance verification |
| `[S]` | Standard expectation with justification required for departure |
| `[I]` | Informative guidance |

Requirement identifiers must:

- Remain stable between versions.
- Never be reused.
- Be referenced in contracts.
- Be mapped to test cases.
- Be mapped to evidence.
- Be mapped to waivers.
- Be mapped to audit findings.
- Be marked as withdrawn if replaced.

---

## 0.5 Testable Conditional Requirements

### GSS-0008 [M]

Mandatory clauses must not rely upon undefined expressions such as:

- Where applicable.
- Where relevant.
- Where practical.
- Where supported.
- Where justified.
- Where appropriate.

A conditional requirement must name:

1. The condition being evaluated.
2. The role that evaluates the condition.
3. The evidence required.
4. The register or design record where the result is recorded.
5. The approval path when the control cannot be met.

Example:

```text
Use a Private Endpoint unless:

Platform.PrivateLinkSupported = False

The GIS Platform Owner determines the result.

The result and reason are recorded in the Spatial Service Register.

An approved waiver is required for a production public endpoint.
```

---

## 0.6 Policy Hierarchy

This standard operates beneath applicable:

1. Legislation, regulation, court orders, and legal holds.
2. The organisation's corporate policies.
3. The organisation's information-management and records requirements.
4. The organisation's privacy requirements.
5. The organisation's security requirements.
6. The organisation's procurement and contractual requirements.
7. The organisation's Architecture Principles.
8. Engineering Playbook standards.
9. Approved project, product, and service procedures.

This standard must not be interpreted as overriding:

- A statutory obligation.
- A court order.
- A legal hold.
- A privacy requirement.
- A records requirement.
- A security control.
- A contractual licence restriction.

Conflicts must be recorded and escalated through the decision-authority ladder.

---

## 0.7 Related Standards

This volume must be read with:

- The organisation's Architecture Principles.
- The organisation's Data Governance Standards.
- The organisation's Information Management Standards.
- The organisation's Privacy Standards.
- The organisation's Security Standards.
- The organisation's Networking Standards.
- The organisation's Integration Standards.
- The organisation's Application Engineering Standards.
- The organisation's DevSecOps Standards.
- The organisation's AI Standards.
- The organisation's Vendor Engagement Standards.
- The organisation's Project Delivery Standards.
- The organisation's Documentation and Knowledge Standards.

---

# 1. Purpose and Principles

## 1.1 Location as an Enterprise Data Domain

### GSS-0101 [M]

Geospatial information must be governed as enterprise information and not merely as files consumed by mapping software.

---

## 1.2 Authoritative Sources Before Copies

### GSS-0102 [M]

Every spatial dataset must identify:

- Its authoritative source.
- Its System of Record.
- Its Data Owner.
- Its declared business purpose.
- Its intended uses.
- Its known limitations.

A published map, extract, cache, replica, vendor copy, or analytical layer must not silently become a new System of Record.

---

## 1.3 Metadata by Default

### GSS-0103 [M]

A production spatial dataset, service, integration, basemap, imagery product, or vendor exchange must have sufficient metadata to support:

- Discovery.
- ownership.
- authority.
- classification.
- correct interpretation.
- fitness-for-purpose assessment.
- integration.
- freshness monitoring.
- support.
- retirement.

---

## 1.4 Contract-First Integration

### GSS-0104 [M]

Internal and vendor spatial integrations must use approved contracts and interfaces.

Direct and uncontrolled access to enterprise geodatabases, ArcGIS administration services, or FME administration services is prohibited.

---

## 1.5 Secure Network Transit

### GSS-0105 [M]

GIS and FME traffic must use approved organisational:

- Network routes.
- FortiGate inspection controls.
- identity services.
- secrets management.
- logging.
- monitoring.

A bypass requires an approved architecture and security waiver.

---

## 1.6 Freshness Must Be Measurable

### GSS-0106 [M]

Every published or replicated spatial dataset must define:

- Expected update frequency.
- freshness threshold.
- last successful update.
- current freshness state.
- stale-data behaviour.
- escalation owner.

---

## 1.7 No Uncontrolled Vendor Copies

### GSS-0107 [M]

A vendor must not create or maintain an undocumented copy of the organisation's spatial information.

Every vendor-held copy must be represented in the authoritative catalogue and vendor-consumer view.

---

## 1.8 Deletion and Retirement Must Propagate

### GSS-0108 [M]

Deleted, retired, superseded, restricted, or corrected spatial information must be managed across all registered:

- Source systems.
- FME workflows.
- staging areas.
- replicas.
- ArcGIS services.
- caches.
- portals.
- vendor destinations.
- offline packages.
- analytics platforms.
- AI indexes.

Propagation must respect retention and legal-hold requirements.

---

# 2. Definitions

## 2.1 Authoritative Dataset

A dataset that the organisation is entitled to rely upon for a defined business fact without requiring validation against another dataset.

Authority applies to a defined subject and purpose.

A dataset may be authoritative for one purpose and unsuitable for another.

---

## 2.2 System of Record

The system authorised to create, maintain, and resolve disputes concerning a defined business record.

Two Systems of Record must not exist for the same fact and scope without an explicitly governed reconciliation model.

---

## 2.3 Authoritative Source

The source dataset or service from which an authoritative fact originates.

The originating system is not automatically authoritative merely because it supplied the data.

---

## 2.4 Authoritative Replica

A registered replica that temporarily inherits authority because it:

- Has an approved source.
- Uses an approved synchronisation workflow.
- Is within its freshness threshold.
- Has passed reconciliation.
- Retains lineage to its source.

An authoritative replica loses authoritative status when currency or reconciliation controls fail.

---

## 2.5 Copy or Replica

A duplicate or transformed representation of data.

A copy is non-authoritative unless formally designated through the authoritative-governance process.

---

## 2.6 Basemap

A governed reference map that provides geographic context beneath operational or thematic information.

A basemap may include:

- Roads.
- labels.
- parcels.
- buildings.
- waterways.
- aerial imagery.
- administrative boundaries.
- locality names.
- approved landmarks.

A basemap is not automatically authoritative for every feature displayed within it.

---

## 2.7 Spatial Data Product

An owned, documented, quality-controlled, supported, and reusable spatial-information asset made available for defined consumption.

---

## 2.8 Material Change

A change is material if it:

- Affects a Tier 1 dataset or service.
- Changes a contractually shared field or value.
- Changes external access.
- Changes a statutory or safety-related process.
- Changes the System of Record.
- Changes the authoritative source.
- Requires a consumer to change its integration.
- Changes classification.
- Changes the coordinate reference system.
- Changes the vertical datum.
- Introduces a new vendor.
- Introduces AI consumption or action.
- Alters a public service materially.

The materiality assessment must be recorded.

---

## 2.9 Production

A dataset, service, application, automation, or integration is production when it has:

- At least one real-world consumer.
- A scheduled operational process.
- A statutory or business reliance.
- A production information source.
- A public, partner, vendor, or operational audience.

A self-declared development label does not override actual production use.

---

## 2.10 Govered and Consumable

A data product is governed and consumable when:

- Its owner is known.
- Its purpose is defined.
- Its contract is available.
- Its metadata is complete.
- Its classification is known.
- Its freshness is visible.
- Its quality state is visible.
- Its support route is known.

---

## 2.11 Stale

A dataset is stale when its source-effective age or last successful publication exceeds its approved freshness threshold.

---

# 3. Compliance, Assurance and Waivers

## 3.1 Conformance Assessment

### GSS-0301 [M]

Every material geospatial change must include a standards-conformance assessment.

Each applicable requirement must be marked:

```text
Compliant
Not Compliant
Not Applicable
Waiver Requested
Evidence Pending
```

A `Not Applicable` determination must record:

- Reason.
- evaluator.
- date.
- approval.
- evidence.

---

## 3.2 Assurance

### GSS-0302 [M]

The Standard Owner must establish a periodic assurance process covering:

- Production ArcGIS services.
- FME workflows.
- vendor feeds.
- public spatial services.
- spatial datasets used for statutory decisions.
- spatial datasets used by AI.
- waivers.
- unowned content.
- stale authoritative replicas.

---

## 3.3 Waiver Register

Each waiver must record:

- Waiver ID.
- clause ID.
- service.
- dataset.
- spatial service.
- FME integration.
- vendor.
- requester.
- business justification.
- technical justification.
- information classification.
- safety or statutory impact.
- introduced risk.
- compensating control.
- approval authority.
- approval date.
- effective date.
- expiry date.
- remediation owner.
- remediation date.
- evidence.
- status.

---

## 3.4 Waiver Duration

A waiver must expire at the earliest of:

- Twelve months after approval.
- Vendor contract expiry.
- Project completion.
- Planned remediation date.
- Material architecture change.
- Information-classification change.

---

## 3.5 Consequences of Non-Compliance

Depending on risk, non-compliance may result in:

- Publication being blocked.
- Production release being blocked.
- Vendor-feed suspension.
- Publisher privileges being removed.
- Public access being restricted.
- Authority status being withdrawn.
- Remediation being required.
- Formal risk acceptance being required.
- ARB escalation.
- Security escalation.
- Information Management escalation.
- Legal escalation.

---

# 4. Legacy Baseline and Transition

## 4.1 Baseline Inventory

### GSS-0401 [M]

Within the approved transition period, the GIS Platform Owner must create a baseline inventory of:

- ArcGIS Enterprise services.
- ArcGIS Online items.
- web maps.
- applications.
- basemaps.
- imagery.
- elevation surfaces.
- LiDAR and point clouds.
- FME workspaces.
- FME schedules.
- vendor feeds.
- vendor-held copies.
- staging datasets.
- offline packages.
- unmanaged file exports.
- non-human identities.
- unsupported services.
- unowned content.

Unknown ownership must be recorded as:

```text
Unowned
```

It must not be omitted.

---

## 4.2 Required Disposition

Each baseline entry must receive one disposition:

```text
Retain as Compliant
Remediate
Retire
Accepted Risk
Unresolved
```

Every remediation must identify:

- Owner.
- action.
- target date.
- funding path.
- evidence.
- escalation path.

---

## 4.3 Unmanaged Vendor Copies

An unmanaged vendor copy must be handled through:

1. Identification.
2. Contract review.
3. Licence and retention review.
4. Disposal or formalisation decision.
5. Written vendor instruction.
6. Disposal confirmation or approved retention.
7. Register update.
8. Escalation where confirmation is not received.

---

# 5. Governance and Decision Rights

## 5.1 Required Roles

The operating model must identify:

- Business Service Owner.
- GIS Platform Owner.
- Technical Owner.
- Spatial Data Owner.
- Data Steward.
- Integration Owner.
- Information Management Representative.
- Privacy Representative.
- Security Representative.
- Operational Support Team.
- Vendor Owner.
- Cultural Data Authority where required.
- Application Owner.
- ARB authority.

---

## 5.2 Decision-Authority Ladder

### Level 1: Routine Technical Decision

The Technical Owner decides and records the outcome.

### Level 2: Data or Service Decision

The GIS Platform Owner and Data Owner make a joint decision.

### Level 3: Governance Escalation

Classification, privacy, retention, public exposure, statutory, cultural, or unresolved ownership matters are referred to the applicable governance authority.

### Level 4: Architecture Decision

Material architecture decisions are referred to ARB.

### Level 5: Legal or Statutory Decision

Legal, statutory-disclosure, legal-hold, or licence matters are referred to the appropriate organisational authority.

---

## 5.3 Conflict Resolution

A decision record must include:

- Question.
- options.
- roles consulted.
- conflicting positions.
- accountable authority.
- decision.
- rationale.
- conditions.
- effective date.
- review trigger.
- related ADR.
- evidence.

A disagreement must not be resolved through an undocumented technical implementation.

---

## 5.4 RACI

The detailed RACI must be maintained in Appendix B.

At minimum, the RACI must cover:

- Dataset creation.
- ownership assignment.
- classification.
- metadata approval.
- schema approval.
- editing approval.
- publication.
- public release.
- vendor sharing.
- FME workflow approval.
- quality-exception acceptance.
- stale-data risk acceptance.
- retention.
- deletion.
- legal hold.
- service retirement.
- AI consumption.
- operational acceptance.

Every activity must have exactly one accountable role.

---

# 6. Risk and Service Tiering

## 6.1 Tier 1

Tier 1 applies where the dataset or service:

- Supports a statutory decision.
- Supports public safety.
- Contains Restricted information.
- Contains protected infrastructure locations.
- Enables write access to an authoritative source.
- Directly affects public-facing regulatory outcomes.
- Supports emergency management.
- Is used by an AI agent for a material decision or action.

---

## 6.2 Tier 2

Tier 2 applies to material internal operational services and enterprise data products.

---

## 6.3 Tier 3

Tier 3 applies to low-risk, non-production, temporary, or exploratory services that do not contain Tier 1 information.

A declared Tier 3 service becomes production if it acquires a real-world operational consumer.

---

# 7. Geospatial Platform Architecture

## 7.1 Strategic Platform

ArcGIS is the organisation’s strategic geospatial platform.

The target architecture must distinguish:

- Authoritative enterprise data.
- hosting services.
- operational services.
- public services.
- ArcGIS Online.
- development.
- test.
- UAT.
- production.
- integration.
- geoprocessing.
- imagery.
- vendor delivery.
- AI consumption.

---

## 7.2 Logical Architecture

```text
Business Systems and Systems of Record
                 │
                 ▼
Governed Integration and Synchronisation
                 │
      ┌──────────┼───────────┐
      ▼          ▼           ▼
   FME Flow   Organisation APIs    Events and
                          Messaging
                 │
                 ▼
Enterprise Geospatial Information
                 │
      ┌──────────┼───────────────┐
      ▼          ▼               ▼
Enterprise    ArcGIS Data      Managed
Geodatabase      Store         Imagery
                 │
                 ▼
       ArcGIS Enterprise Services
                 │
      ┌──────────┼───────────────┬───────────────┐
      ▼          ▼               ▼               ▼
Internal     ArcGIS Online    Vendors        Public and
Applications and Partners    and Agencies     Open Data
```

---

## 7.3 Environment Separation

Production must be separated from:

- Development.
- testing.
- UAT.
- sandbox.
- proof-of-concept environments.

Production data must not be copied into a lower environment without:

- Data Owner approval.
- privacy assessment where triggered.
- classification assessment.
- masking or minimisation.
- retention controls.
- disposal controls.

---

## 7.4 Sandbox and Proof of Concept

A sandbox or proof of concept must record:

- Owner.
- purpose.
- data classification.
- permitted information.
- creation date.
- maximum lifecycle.
- exit-to-production date or deletion date.
- costs.
- dependencies.
- disposal evidence.

A proof of concept must not become a production service without completing the production governance lifecycle.

---

# 8. Network, Identity and Access

## 8.1 FortiGate Security Transit

### GSS-0801 [M]

GIS and FME ingress, egress, hybrid, vendor, and cross-subscription traffic must traverse approved FortiGate inspection controls unless an approved waiver exists.

```text
External Consumer
       │
       ▼
Azure Front Door or Approved Private Entry
       │
       ▼
FortiGate Security Inspection
       │
       ▼
API Management or Approved GIS Publication Tier
       │
       ▼
ArcGIS, FME, or Integration Service
       │
       ▼
Authoritative Data or Downstream Subscription
```

---

## 8.2 Vendor Access

Vendors must not receive unrestricted access to:

- Enterprise geodatabases.
- ArcGIS administrative interfaces.
- FME administration.
- production servers.
- unrelated feature services.
- production file shares.
- shared credentials.

---

## 8.3 Access Roles

The platform must distinguish:

```text
Viewer
Editor
Publisher
Data Steward
Integration Operator
Platform Administrator
Security Administrator
Vendor Consumer
Vendor Contributor
```

Privileges must be assigned through approved groups rather than directly to individual users wherever the platform supports group management.

---

## 8.4 Non-Human Identity

Each non-human identity must record:

- Identity ID.
- owner.
- purpose.
- environment.
- permitted services.
- role assignments.
- authentication method.
- credential location.
- review date.
- expiry.
- last-used date.
- revocation process.

---

## 8.5 Mobile and Offline Security

Offline spatial applications must define:

- Approved devices.
- device-management requirements.
- authentication.
- device PIN or equivalent control.
- encryption of local data.
- offline-area scope.
- data minimisation.
- cache expiry.
- remote-wipe capability.
- synchronisation interval.
- conflict behaviour.
- lost-device procedure.
- user access removal.
- location-sharing controls.

---

## 8.6 Location Sharing

Collection or sharing of staff, contractor, customer, or public location data must have:

- Defined business purpose.
- identified owner.
- lawful-use assessment.
- privacy assessment where triggered.
- clear activation and deactivation controls.
- retention period.
- access restrictions.
- user communication.
- incident-response procedure.

---

# 9. Geodetic and Coordinate Standards

## 9.1 Corporate Horizontal Reference

Subject to approval by the appropriate organisational geospatial and survey authority, the organisation should use:

```text
[National Geodetic Datum] / [National Projected CRS]
EPSG:[CODE]
```

as the standard projected coordinate reference system for authoritative national spatial data.

Any alternative must record:

- Business need.
- CRS identifier.
- responsible authority.
- transformation method.
- accuracy impact.
- affected consumers.

---

## 9.2 Web Presentation

```text
EPSG:3857
```

may be used for:

- Web tiles.
- basemap presentation.
- compatible public map display.

EPSG:3857 must not be used as the authoritative basis for:

- Survey positioning.
- engineering measurement.
- land-area calculation.
- statutory-boundary determination.
- flood levels.
- asset-clearance calculation.

---

## 9.3 Vertical Datum

Subject to approval by the appropriate organisational geospatial and survey authority, the normal organisational vertical reference should be:

```text
[National Vertical Datum]
EPSG:[CODE]
```

Every height-bearing dataset must record:

- Vertical datum.
- height method.
- units.
- vertical accuracy.
- source.
- transformation.
- capture method.
- limitations.

Approved height methods should include:

```text
Ellipsoidal
Normal-Orthometric
Local Datum
Relative Height
Depth Datum
No Valid Vertical Reference
```

---

## 9.4 Coordinate Reference Declaration

Every dataset, service, file exchange, API, and FME contract must declare:

- CRS name.
- EPSG or OGC identifier.
- axis order.
- unit.
- horizontal datum.
- vertical datum where required.
- coordinate epoch where required.

A vendor must not infer the CRS from coordinate values.

---

## 9.5 Transformations

Every transformation must record:

- Source CRS.
- target CRS.
- operation or method.
- transformation parameters.
- grid used.
- expected accuracy.
- software and version.
- execution date.
- owner.
- lineage reference.

“Transformed to fit” is prohibited.

Geometry must not be manually shifted to match another dataset without an approved correction process.

---

## 9.6 Precision and Accuracy

Every applicable dataset must distinguish:

- Storage precision.
- source accuracy.
- spatial resolution.
- transformation accuracy.
- presentation rounding.
- measurement method.

Decimal places must not be presented as evidence of accuracy.

---

# 10. Formats and Interoperability

## 10.1 Preferred Interfaces

Preferred interfaces for new integration should include, according to use:

- Governed ArcGIS feature services.
- Governed REST APIs.
- OGC API standards.
- GeoPackage.
- GeoParquet for analytical use.
- Cloud Optimised GeoTIFF for raster use.
- approved point-cloud formats.
- approved event contracts.

---

## 10.2 OGC Support

Where interoperability requires standards-based access, designs should assess:

- OGC API Features.
- OGC API Maps.
- OGC API Tiles.
- WFS.
- WMS.
- WCS.
- STAC for spatiotemporal assets.
- other approved OGC standards.

The selected standard and version must be recorded.

---

## 10.3 Open-Format Parity

Public or open data must be available through at least one approved open or broadly interoperable format.

A tile-only map is a presentation service, not an open-data product.

---

## 10.4 Shapefile

Shapefile must not be the default contract format for new enterprise integrations.

Use requires recorded justification because the format has limitations concerning:

- Field names.
- character encoding.
- metadata.
- attribute domains.
- null handling.
- precision.
- schema governance.
- CRS assurance.

---

## 10.5 CSV Coordinates

CSV coordinates must include:

- CRS.
- axis order.
- unit.
- precision.
- unique identifier.
- geometry interpretation.
- null handling.

A CSV containing ambiguous `X`, `Y`, `latitude`, or `longitude` values must be rejected.

---

## 10.6 Service Versioning

Every service must record:

- Protocol.
- protocol version.
- schema version.
- supported clients.
- deprecation date.
- replacement.
- consumer-impact assessment.

ArcGIS platform upgrades must validate registered dependent services and consumers before production cutover.

---

# 11. Enterprise Data Catalogue and Metadata

## 11.1 Authoritative Register

### GSS-1101 [M]

The Enterprise Data Catalogue is the authoritative store for geospatial governance facts.

The following are controlled views over the same underlying governance model:

- Spatial Data Catalogue.
- Spatial Service Register.
- FME Integration Register.
- Vendor Spatial Consumer Register.
- Basemap Register.
- Imagery Register.
- Geoprocessing Tool Register.

---

## 11.2 Minimum Dataset Metadata

Each dataset must record:

### Identity

- Dataset ID.
- title.
- description.
- business purpose.
- data domain.
- feature type.
- lifecycle status.

### Ownership

- Business Data Owner.
- Data Steward.
- GIS Custodian.
- Technical Owner.
- Support Team.

### Authority

- System of Record.
- authoritative source.
- authority status.
- derived status.
- source organisation.
- source licence.

### Spatial Characteristics

- Geometry type.
- horizontal CRS.
- vertical datum.
- extent.
- resolution.
- positional accuracy.
- scale range.
- topology rules.

### Temporal Characteristics

- Effective date.
- capture date.
- last source update.
- last successful synchronisation.
- refresh frequency.
- freshness threshold.
- review date.
- temporal coverage.

### Governance

- Information classification.
- privacy status.
- open-data status.
- retention category.
- disposal requirement.
- statutory constraints.
- sharing constraints.
- attribution.

### Technical

- Source connection.
- source object.
- destination object.
- service endpoint.
- ArcGIS item ID.
- schema version.
- FME workspace.
- monitoring reference.
- lineage reference.

### Quality

- Completeness.
- accuracy.
- validation status.
- quality rules.
- known issues.
- fitness-for-purpose statement.
- certification status.

---

## 11.3 Field Metadata

Every material attribute must identify:

- Field name.
- business name.
- definition.
- data type.
- format.
- unit.
- mandatory status.
- permitted values.
- domain.
- null meaning.
- default value.
- source field.
- transformation.
- classification.
- example.
- owner.

---

# 12. Spatial Data Modelling

## 12.1 Stable Identifiers

Coordinates must not be used as the sole business identifier.

Feature identifiers must remain stable through:

- Geometry correction.
- synchronisation.
- republishing.
- vendor exchange.
- migration.
- service replacement.

---

## 12.2 Attribute Domains

Coded-value and range domains must record:

- Domain ID.
- business definition.
- owner.
- values.
- value meanings.
- effective dates.
- deprecation states.
- change process.
- consumer-impact assessment.

---

## 12.3 Topology

Applicable datasets must define rules such as:

- Must not overlap.
- must not contain gaps.
- lines must connect.
- geometry must be valid.
- points must fall within approved extents.
- required Z or M values must be present.
- multipart geometry is allowed or prohibited.
- minimum geometry size.
- coordinate precision.

---

## 12.4 Schema Change

Every schema change must record:

- Change ID.
- dataset.
- current version.
- target version.
- reason.
- changed fields.
- changed domains.
- changed geometry.
- affected services.
- affected FME workflows.
- affected vendors.
- affected applications.
- migration.
- effective date.
- deprecation date.
- approval.
- rollback.

---

# 13. Data Quality, Editing, and Versioning

## 13.1 Quality Dimensions

Quality must be assessed across:

- Positional accuracy.
- attribute accuracy.
- completeness.
- logical consistency.
- temporal currency.
- uniqueness.
- topology.
- validity.
- lineage.
- fitness for purpose.

---

## 13.2 Editable Dataset Declaration

Every editable authoritative dataset must declare:

- Edit audience.
- versioning model.
- approval workflow.
- immediate or delayed visibility.
- validation rules.
- write-back destination.
- conflict-resolution rule.
- archive and compress process.
- audit requirements.

---

## 13.3 Versioning Model

The selected model must be one of:

```text
No Versioning
Traditional Versioning
Branch Versioning
Application-Managed Versioning
```

The design must explain:

- Why the model is selected.
- who reconciles.
- who posts.
- conflict handling.
- retention.
- performance effect.
- recovery.
- audit evidence.

---

## 13.4 QA Before Publication

### GSS-1304 [M]

An edit must pass approved quality checks before becoming visible to downstream users where the dataset’s risk tier requires controlled publication.

Checks may include:

- Schema.
- geometry validity.
- required attributes.
- domains.
- expected extent.
- unique identifiers.
- topology.
- coordinate reference.
- temporal validity.

Failed edits must be held for remediation rather than silently published.

---

## 13.5 Write-Back

If an ArcGIS layer is an editing surface, the design must ensure either:

1. Approved edits are written back to the System of Record; or
2. The layer is formally designated as the System of Record by the accountable Data Owner.

A copy that cannot return an accepted edit to the authoritative source must not be used as an authoritative edit interface.

---

## 13.6 Conflict Resolution

Where a field edit conflicts with a concurrent source update, the dataset must define:

- Source precedence.
- field precedence.
- attribute-level authority.
- user notification.
- conflict evidence.
- resolution owner.
- escalation.

Silent overwriting is prohibited.

---

## 13.7 Field and Vendor Submissions

Field or vendor-submitted data must not become authoritative immediately upon upload.

The workflow must include:

- Submission identity.
- contract validation.
- CRS validation.
- vertical-datum validation.
- schema validation.
- quality validation.
- review.
- acceptance authority.
- System-of-Record update.
- publication.
- evidence.

---

# 14. Imagery, Elevation, LiDAR and 3D

## 14.1 Acquisition Specification

Every acquisition must define:

- Purpose.
- geographic coverage.
- acquisition date or window.
- sensor.
- expected resolution.
- ground sample distance.
- horizontal accuracy.
- vertical accuracy.
- overlap.
- cloud tolerance.
- shadow tolerance.
- radiometric requirements.
- colour requirements.
- coordinate reference.
- vertical datum.
- quality acceptance criteria.
- deliverable formats.
- licence rights.
- retention.
- historical-series treatment.

---

## 14.2 Imagery Lifecycle

Imagery must identify:

- Current series.
- historical series.
- superseded series.
- capture date.
- publication date.
- geographic gaps.
- quality issues.
- cloud or shadow impacts.
- licence.
- attribution.
- internal and public rights.

Historic imagery must not be overwritten by a new series.

---

## 14.3 Mosaic and Footprint

Imagery products must define:

- Mosaic method.
- seamline rules.
- colour balancing.
- footprint.
- nodata handling.
- boundary overlap.
- acquisition gaps.
- neighbouring-authority treatment.
- cache regeneration.
- rollback.

---

## 14.4 Elevation Models

The standard must distinguish:

```text
DEM
DTM
DSM
TIN
Contour
Hydrologically Conditioned Surface
Flood Surface
Depth Grid
```

Each product must identify:

- Source.
- resolution.
- vertical datum.
- horizontal CRS.
- accuracy.
- processing method.
- void handling.
- breaklines.
- hydrological conditioning.
- intended use.
- prohibited use.

---

## 14.5 LiDAR and Point Clouds

LiDAR and point-cloud products must record:

- Acquisition date.
- sensor.
- point density.
- classification scheme.
- coordinate system.
- vertical datum.
- accuracy.
- format.
- tiling.
- withheld areas.
- noise-removal method.
- quality report.
- derivative products.
- licence.
- storage tier.
- retention.

---

## 14.6 3D and Digital Twins

3D, mesh, building-height, and digital-twin datasets must define:

- Level of detail.
- source.
- acquisition method.
- vertical reference.
- temporal currency.
- feature identity.
- update process.
- relationship to authoritative 2D assets.
- texture rights.
- public-release rights.
- performance.
- intended decisions.
- known limitations.

A visual 3D model must not be assumed to be engineering-grade.

---

# 15. Cultural, Statutory, and Licensed Information

## 15.1 Cultural Information

Sensitive cultural or heritage information must be managed through controlled access rather than silent deletion from the authoritative record.

The design must identify:

- Responsible Data Owner.
- relevant relationship or governance authority.
- consultation requirements.
- access restrictions.
- publication scale.
- permitted users.
- retention.
- AI restrictions.
- audit requirements.

AI must not reproduce or infer withheld sensitive locations.

---

## 15.2 Place Names

Official and approved place naming must consider:

- National geographic naming authority.
- official names.
- dual names.
- indigenous-language names.
- correct spelling and diacritics.
- display order.
- label scale.
- source authority.
- application consistency.

---

## 15.3 Statutory Disclosure

Where sensitivity and statutory disclosure obligations interact, the decision must be referred to the accountable legal, privacy, security, information-management, and business authorities.

The outcome must be documented.

---

## 15.4 Legal Hold

Legal hold overrides normal deletion and disposal.

A legal hold must prevent physical deletion from:

- Source systems.
- archives.
- services.
- vendor-controlled copies.
- relevant backups.
- evidence repositories.

Access may still be restricted while the information is retained.

---

## 15.5 Third-Party Licence Register

Every licensed dataset must record:

- Licence holder.
- supplier.
- contract reference.
- permitted organisational use.
- redistribution permission.
- derivative-product permission.
- public-republication permission.
- commercial reuse permission.
- attribution text.
- expiry date.
- geographic restrictions.
- user restrictions.
- vendor-sharing rights.
- AI-use rights.

Publication or vendor delivery must be blocked until applicable rights are confirmed.

---

# 16. Basemap, Publication and Sharing

## 16.1 Basemap Governance

Every basemap must identify:

- Basemap ID.
- title.
- purpose.
- audience.
- owner.
- custodian.
- constituent layers.
- layer owners.
- classification.
- approved use.
- prohibited use.
- CRS.
- extent.
- scale.
- source dates.
- refresh schedule.
- last refresh.
- next review.
- endpoint.
- cache state.
- accessibility.
- licence.
- attribution.
- lifecycle status.

---

## 16.2 Basemap Suitability

A general basemap must not be used for:

- Legal boundary determination.
- survey-grade positioning.
- engineering set-out.
- emergency dispatch.
- statutory enforcement.
- asset certification.

unless it is expressly certified for that use.

---

## 16.3 Publication Categories

Every published item must be approved for one category:

```text
Internal
Restricted Internal
Partner or Vendor
Cross-Agency
Public
Open Data
```

---

## 16.4 ArcGIS Service Metadata

Every production ArcGIS service must identify:

- Service ID.
- service name.
- service type.
- source dataset.
- owner.
- item owner.
- environment.
- audience.
- authentication.
- classification.
- cache settings.
- scale range.
- refresh method.
- service objective.
- consumers.
- support team.
- lifecycle status.

---

## 16.5 Organisational Ownership

Production ArcGIS Online and Enterprise items must be owned by an approved organisational account or transferred through a controlled ownership process.

Items must not remain dependent upon a departed or unmonitored individual owner.

---

## 16.6 Open Data

Public or open spatial information must be reviewed for:

- Lawful release.
- privacy.
- security.
- critical-infrastructure exposure.
- cultural sensitivity.
- licence.
- attribution.
- accessibility.
- accuracy.
- currency.
- metadata.
- update commitment.
- feedback route.

---

# 17. Discovery, Access and Self-Service

## 17.1 Naming

The approved naming convention should follow:

```text
<domain>.<product>.<variant>.<lifecycle>
```

Names must not rely on:

- Personal initials.
- `final`.
- `latest`.
- `copy`.
- `new`.
- unexplained dates.
- unexplained project codes.

---

## 17.2 Authoritative Indicator

Every authoritative item must visibly display:

- Dataset ID.
- Data Owner.
- authority status.
- effective date.
- freshness status.
- link to catalogue metadata.

A badge or equivalent catalogue indicator should make authority visible to users.

---

## 17.3 Curated Groups

ArcGIS groups and catalogue views must distinguish:

- Authoritative enterprise data.
- operational data.
- reference data.
- public data.
- historical data.
- provisional data.
- deprecated data.

---

## 17.4 Search Quality

Search and discovery processes should monitor:

- No-result queries.
- duplicate results.
- orphaned items.
- outdated descriptions.
- missing tags.
- deprecated items appearing above current items.
- common information requests.

Authoritative and current content should be promoted.

---

## 17.5 Self-Service

The organisation must provide an internal self-service pathway for approved standard use.

The pathway should identify:

- Available datasets.
- permitted uses.
- access terms.
- classification.
- freshness.
- quality.
- support.
- request route for non-standard use.

A new project should not be required merely to consume an existing certified spatial data product for an approved purpose.

---

## 17.6 Consumer Notification

Internal and external consumers must be notified of:

- Breaking schema changes.
- service retirement.
- basemap replacement.
- authentication changes.
- URL changes.
- refresh changes.
- classification changes.
- material quality issues.
- prolonged staleness.

---

# 18. FME and Spatial Integration

## 18.1 FME Purpose

FME is the organisation’s governed capability for:

- Extraction.
- validation.
- transformation.
- schema mapping.
- coordinate transformation.
- format conversion.
- loading.
- synchronisation.
- publication.
- migration.
- reconciliation.

FME is not automatically a System of Record.

---

## 18.2 FME Workflow Registration

Every production FME workflow must record:

- Integration ID.
- workspace.
- repository.
- version.
- business purpose.
- source.
- target.
- Data Owner.
- Service Owner.
- Integration Owner.
- support team.
- vendor.
- trigger.
- schedule.
- schema version.
- CRS.
- classification.
- volume.
- freshness.
- retry.
- idempotency.
- deletion handling.
- monitoring.
- lifecycle status.

---

## 18.3 Source Control

FME source must be:

- Stored in an organisation-controlled repository.
- version controlled.
- associated with an approved work item.
- reviewed.
- tested.
- tagged.
- documented.
- recoverable without vendor-only knowledge.

---

## 18.4 Transformation Contract

Every workflow must document:

- Source schema.
- target schema.
- field mapping.
- type conversion.
- domain mapping.
- coordinate transformation.
- geometry transformation.
- default values.
- null handling.
- filtering.
- aggregation.
- rejected-feature processing.
- duplicate handling.
- deletion handling.
- reconciliation.

---

## 18.5 Idempotency

Repeated execution must not unintentionally:

- Duplicate features.
- duplicate attachments.
- corrupt relationships.
- overwrite newer information.
- republish stale information.
- reset effective dates incorrectly.

---

## 18.6 Incremental Synchronisation

Incremental workflows must define:

- Change-detection source.
- watermark.
- last successful watermark.
- timezone.
- overlap window.
- late-arriving records.
- out-of-order updates.
- deletion detection.
- replay.
- reconciliation.

---

## 18.7 Full Refresh

A full refresh must define:

- Volume.
- expected duration.
- target locking.
- destination replacement.
- consumer impact.
- cache refresh.
- rollback.
- reconciliation.
- staging disposal.

---

## 18.8 Error Handling

Failed records must be:

- Counted.
- logged.
- classified.
- traceable.
- linked to a batch.
- retained according to policy.
- assigned to an owner.
- remediated or accepted.

A workflow must not report success if material rejected records remain unresolved.

---

# 19. Vendor Lifecycle

## 19.1 Vendor Risk Tier

Vendor risk must consider whether the vendor:

- Receives Tier 1 or personal data.
- Can write or update data.
- Supports a statutory process.
- Supports safety activity.
- Receives bulk spatial information.
- Holds offline copies.
- uses subprocessors.
- processes information outside approved locations.
- uses AI.

---

## 19.2 Vendor Onboarding

Before access is enabled, the vendor must provide:

- Business purpose.
- contract reference.
- vendor owner.
- The organisation's Service Owner.
- datasets.
- attributes.
- extent.
- intended use.
- frequency.
- retention.
- onward-sharing.
- hosting location.
- processing location.
- authentication.
- volume.
- test requirements.
- failure process.
- deletion process.
- exit requirements.

---

## 19.3 Preferred Read Pattern

```text
Authoritative organisational Source
          │
          ▼
The organisation's Validation and FME Transformation
          │
          ▼
Governed organisational Spatial Data Product
          │
          ▼
Front Door or Approved Private Entry
          │
          ▼
FortiGate Security Inspection
          │
          ▼
APIM, ArcGIS Service, or Controlled Endpoint
          │
          ▼
Vendor System
```

---

## 19.4 Preferred Write Pattern

```text
Vendor System
      │
      ▼
Approved organisational Ingress
      │
      ▼
FortiGate Security Inspection
      │
      ▼
APIM or Controlled FME Endpoint
      │
      ▼
Schema, CRS, Security and Quality Validation
      │
      ▼
Controlled Staging
      │
      ▼
The organisation's Acceptance
      │
      ▼
Authoritative organisational System
      │
      ▼
ArcGIS Publication and Downstream Synchronisation
```

---

## 19.5 Freshness Contract

Every vendor feed must define:

- Source update frequency.
- publication frequency.
- delivery frequency.
- maximum age.
- availability time.
- timezone.
- source-effective timestamp.
- last successful publication.
- next expected publication.
- stale threshold.
- escalation threshold.
- stale-data behaviour.
- remedy for repeated breach.

---

## 19.6 Freshness Metadata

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
qualityStatus:
deliveryStatus:
currencyStatus:
authorityStatus:
correlationId:
```

---

## 19.7 Reconciliation

Reconciliation must compare, according to the contract:

- Source count.
- published count.
- vendor count.
- identifiers.
- inserts.
- updates.
- deletes.
- rejected features.
- invalid geometry.
- batch IDs.
- critical attribute totals.

A successful network transfer does not prove that the destination is complete or current.

---

## 19.8 Subprocessors

The vendor must disclose:

- Subprocessor.
- service.
- data accessed.
- hosting location.
- processing location.
- retention.
- onward sharing.
- security controls.
- exit process.

---

## 19.9 Vendor Outage

The design must define:

- Vendor service dependency.
- outage detection.
- The organisation's business impact.
- fallback.
- last known good dataset.
- stale warning.
- escalation.
- recovery.
- reconciliation after restoration.

---

## 19.10 Offboarding

Vendor offboarding must include:

1. Contract review.
2. consumer-impact assessment.
3. alternative-service decision.
4. credential revocation.
5. firewall-rule removal.
6. API and token revocation.
7. feed cessation.
8. offline-copy identification.
9. disposal instruction.
10. disposal confirmation.
11. subprocessor confirmation.
12. data-return requirement.
13. evidence retention.
14. register closure.
15. post-contract audit where required.

---

# 20. Retention, Archiving, Deletion and Legal Hold

## 20.1 Lifecycle States

Approved lifecycle states are:

```text
Draft
In Assessment
Active
Suspended
Deprecated
Archived
Deleted at Source
```

Informal values such as these are prohibited:

```text
Active-ish
Old
Quiet
Temporary
Archive Copy
Final Final
```

---

## 20.2 Archiving and Retention

Archiving is a technical state.

Retention is an information-management obligation.

Archiving must not be used as a substitute for retention.

Retention must not be used as a reason to keep a sensitive dataset actively published.

---

## 20.3 Deletion Preconditions

Deletion must be blocked when:

- A legal hold exists.
- Retention has not been satisfied.
- A statutory obligation requires preservation.
- Propagation remains incomplete.
- A registered consumer has not been addressed.
- Vendor disposal remains outstanding.
- Required evidence has not been retained.

---

## 20.4 Offline Copy Expiry

Offline packages must have:

- Package ID.
- owner.
- user or device.
- content scope.
- generated date.
- source version.
- expiry date.
- sync requirement.
- revocation process.
- disposal process.

---

# 21. Performance, Service Levels and Capacity

## 21.1 Service Objectives

Each service must define:

- Availability target.
- support window.
- maximum response time.
- query timeout.
- maximum returned records.
- pagination.
- geoprocessing timeout.
- concurrent-user assumption.
- batch window.
- RPO.
- RTO.
- recovery-test frequency.

Values must be set according to risk tier rather than assumed globally.

---

## 21.2 Silent Truncation

A query or service must not silently truncate results.

A truncated result must state:

```yaml
truncated: true
returnedRecordCount:
totalRecordCount:
continuationToken:
```

or provide an equivalent unambiguous mechanism.

---

## 21.3 Capacity

Capacity planning must consider:

- ArcGIS licences.
- compute.
- memory.
- storage.
- database growth.
- tile caches.
- imagery growth.
- LiDAR volume.
- FME processing.
- concurrent users.
- public traffic.
- vendor consumption.
- API calls.
- AI use.

---

# 22. Monitoring, Metrics and Assurance

## 22.1 Mandatory Telemetry

Production GIS and FME components must monitor:

- Platform availability.
- service availability.
- FME success.
- FME failure.
- job duration.
- records read.
- records written.
- records rejected.
- source connectivity.
- destination connectivity.
- authentication failures.
- schema mismatch.
- transformation failure.
- invalid geometry.
- stale datasets.
- failed publications.
- backlog.
- vendor-feed status.
- storage.
- database capacity.
- licences.
- certificates.
- service identities.

---

## 22.2 Correlation

Each production movement must use a batch or correlation identifier.

```text
Source
  │
  ▼
FME Job
  │
  ▼
Publication Batch
  │
  ▼
ArcGIS Service
  │
  ▼
Internal or Vendor Consumer
```

---

## 22.3 Required Metrics

The organisation should report:

- Percentage of datasets with an owner.
- Percentage with a steward.
- Percentage with complete metadata.
- Percentage with a declared CRS.
- Percentage of height datasets with a vertical datum.
- Percentage of services with lineage.
- Percentage of FME workspaces in source control.
- Percentage of vendor feeds within freshness contract.
- Unregistered outbound feeds.
- Stale authoritative replicas.
- Orphaned ArcGIS items.
- Public datasets with verified licence rights.
- Services with tested recovery.
- Material changes with conformance evidence.
- Expired live waivers.
- Mean time to detect staleness.
- Mean time to restore failed synchronisation.
- Licence utilisation.
- FME capacity and failure trends.
- No-result search volume.

Metrics must support service improvement and assurance.

They must not be used to rank individual employee performance.

---

# 23. Testing and Acceptance

## 23.1 Required Test Types

Based on risk, testing must include relevant:

- Schema testing.
- CRS testing.
- vertical-datum testing.
- transformation testing.
- geometry validation.
- topology testing.
- attribute-domain testing.
- source-to-target reconciliation.
- feature-service testing.
- API testing.
- authentication testing.
- authorisation testing.
- performance testing.
- volume testing.
- network testing.
- security testing.
- failover testing.
- stale-data testing.
- deletion testing.
- offline synchronisation testing.
- conflict testing.
- vendor acceptance testing.
- operational readiness testing.
- AI evaluation.

---

## 23.2 Minimum Vendor Test Pack

A vendor-facing integration must provide:

- Test strategy.
- test plan.
- test cases.
- source dataset.
- expected target dataset.
- CRS evidence.
- vertical-datum evidence.
- schema evidence.
- security evidence.
- reconciliation evidence.
- failure evidence.
- stale-data evidence.
- deletion evidence.
- vendor acceptance.
- The organisation's acceptance.
- test summary.

---

## 23.3 Production Validation

Production validation must confirm:

- Correct service version.
- correct dataset.
- correct schema.
- correct CRS.
- correct vertical datum where required.
- successful authentication.
- correct authorisation.
- current data.
- expected counts.
- valid geometry.
- monitoring operational.
- vendor receipt.
- rollback available.

---

# 24. Change and Release

A material change must follow:

```text
Approved Requirement
       │
       ▼
Design and ADR
       │
       ▼
Repository Change
       │
       ▼
Review and Testing
       │
       ▼
Architecture and Security Conformance
       │
       ▼
CAB or Release Approval
       │
       ▼
Deployment
       │
       ▼
Production Validation
       │
       ▼
Operational Evidence
```

Material GIS changes include:

- ArcGIS upgrade.
- FME upgrade.
- schema change.
- basemap change.
- imagery replacement.
- service URL change.
- authentication change.
- network change.
- new vendor integration.
- public-sharing change.
- CRS change.
- vertical-datum change.
- source-system change.
- refresh-frequency change.
- System-of-Record change.

---

# 25. AI and Geospatial Information

## 25.1 AI Requirements

AI solutions using spatial information must define:

- Business purpose.
- authorised datasets.
- Data Owners.
- source authority.
- spatial accuracy.
- temporal currency.
- information classification.
- security trimming.
- geographic restrictions.
- source citations.
- stale-content behaviour.
- sensitive-location controls.
- prohibited inferences.
- human-review requirements.
- operational owner.

---

## 25.2 Authoritative AI Responses

An AI-generated location, route, boundary, map, risk surface, or spatial conclusion must not be presented as authoritative where:

- The source is not identifiable.
- The Data Owner is unknown.
- The data is stale.
- The authority status is withdrawn.
- The spatial accuracy is insufficient.
- The vertical datum is unknown.
- The dataset is unsuitable for the intended use.
- The answer has not met the required evaluation threshold.

---

## 25.3 Sensitive Locations

AI must not reveal, infer, generalise back to, or reproduce protected locations contrary to:

- Classification.
- privacy.
- security.
- cultural-data controls.
- statutory restrictions.
- licences.

---

# 26. Cost, Demand, Training and Adoption

## 26.1 Cost Management

The service must monitor:

- ArcGIS licensing.
- FME licensing.
- infrastructure.
- storage.
- imagery.
- LiDAR.
- public traffic.
- vendor integrations.
- AI usage.
- support.
- third-party data licences.

---

## 26.2 Demand Management

New requests must determine whether the need can be met by:

- Existing certified dataset.
- existing spatial service.
- existing basemap.
- new data product.
- new integration.
- new acquisition.
- new public service.
- new vendor exchange.

---

## 26.3 Training

Training must be role based.

Roles may include:

- Viewer.
- analyst.
- editor.
- publisher.
- data steward.
- FME developer.
- vendor contributor.
- platform administrator.
- service owner.

Publisher and administrator privileges must require completion of the applicable training and acceptance of responsibilities.

---

# 27. Vendor Deliverables

Applicable vendor engagements must provide:

- Solution design.
- integration design.
- network requirements.
- source-to-target mapping.
- schema.
- CRS definition.
- vertical-datum definition.
- FME source.
- repository history.
- deployment configuration.
- scheduling configuration.
- test plan.
- test evidence.
- reconciliation evidence.
- security assessment.
- monitoring.
- runbook.
- support guide.
- retention statement.
- licence inventory.
- dependency inventory.
- known limitations.
- technical debt.
- knowledge transfer.
- exit plan.
- disposal plan.

The organisation must be able to operate, modify, test, deploy, recover, and retire the solution without undocumented vendor knowledge.

---

# 28. Operational Acceptance

Operational acceptance requires:

- Business Service Owner assigned.
- Spatial Data Owner assigned.
- GIS Platform Owner assigned.
- support team assigned.
- runbook tested.
- monitoring operational.
- alerts tested.
- source transferred.
- credentials governed.
- vendor support confirmed.
- freshness monitoring proven.
- reconciliation proven.
- recovery tested.
- rollback tested.
- knowledge transfer complete.
- known issues documented.
- technical debt recorded.
- access reviewed.
- evidence stored.

---

# 29. Target-State Architecture

```text
Authoritative Business Systems
       │
       ├── Assets
       ├── Property
       ├── Regulatory
       ├── Customer
       ├── Infrastructure
       └── Environmental
       │
       ▼
Governed Integration Layer
       │
       ├── FME Flow
       ├── API Management
       ├── Events and Messaging
       └── Validation and Reconciliation
       │
       ▼
Governed Spatial Data Products
       │
       ├── Enterprise Geodatabase
       ├── ArcGIS Data Store
       ├── Imagery
       ├── Basemaps
       ├── Elevation
       ├── LiDAR and 3D
       └── Metadata and Lineage
       │
       ▼
ArcGIS Enterprise Publication
       │
       ├── Internal Services
       ├── Restricted Services
       ├── ArcGIS Online
       ├── Public and Open Data
       ├── Field Applications
       └── AI and Analytics
       │
       ▼
Approved Consumers
       │
       ├── the organisation's Applications
       ├── the organisation's Staff
       ├── Field Users
       ├── Vendors
       ├── Other Agencies
       └── Public Users
```

---

# 30. Target-State Direction

The organisation will manage geospatial information as a governed enterprise service and information domain.

The target state establishes:

- ArcGIS as the strategic GIS platform.
- FME as a governed spatial integration capability.
- One authoritative enterprise catalogue.
- Stable ownership and decision rights.
- Standardised horizontal and vertical references.
- Governed editing and write-back.
- Quality gates before publication.
- Standard basemaps.
- Governed imagery, LiDAR, elevation, and 3D.
- Interoperable interfaces and open-format publication.
- Contract-first vendor integration.
- FortiGate-inspected connectivity.
- Measurable freshness.
- End-to-end reconciliation.
- Controlled deletion, archival, and legal hold.
- Discoverable authoritative datasets.
- Internal self-service.
- Complete operational monitoring.
- Tested recovery.
- Cost and licence governance.
- Controlled AI use.
- Vendor-independent operation.

Every spatial data product must answer:

```text
What does the dataset represent?

Who owns it?

What is its System of Record?

What is its authoritative source?

What coordinate and vertical reference does it use?

How accurate is it?

How current is it?

How is it validated?

How is it synchronised?

Who is authorised to receive it?

Which services, applications, vendors, and AI systems consume it?

How are changes, failures, deletion, archival, and retirement handled?
```

A vendor must never have to guess whether the organisation's spatial information is current.

The organisation must expose:

- Source-effective timestamps.
- publication timestamps.
- schema versions.
- coordinate references.
- quality states.
- freshness states.
- reconciliation results.
- support routes.

A map is a presentation.

A service is a technical interface.

A dataset is an information asset.

A basemap is governed geographic context.

An FME workspace is an integration asset.

None of these is authoritative without an identifiable source, owner, metadata record, quality definition, authority state, and lifecycle.

---

# Appendix A: Authoritative Field Dictionary

The field dictionary must contain the single authoritative definition of each field used by:

- Enterprise Data Catalogue.
- Spatial Data Catalogue view.
- Spatial Service Register view.
- FME Integration Register view.
- Vendor Consumer Register view.
- Basemap Register view.
- Imagery Register view.
- Geoprocessing Tool Register view.

Each field definition must include:

```text
Field ID
Field Name
Business Definition
Data Type
Mandatory Status
Applicable Object Types
Allowed Values
Owner
Validation Rule
Example
Source
Classification
Revision
```

---

# Appendix B: RACI

The RACI must allocate accountability for:

- Dataset creation.
- authority designation.
- metadata.
- classification.
- editing.
- publication.
- vendor sharing.
- public release.
- FME development.
- quality approval.
- stale-data acceptance.
- retention.
- deletion.
- legal hold.
- recovery.
- service retirement.
- AI consumption.

---

# Appendix C: Waiver Template

```markdown
# Geospatial Standards Waiver

## Waiver ID

## Clause ID

## Service or Dataset

## Requested By

## Business Justification

## Technical Justification

## Information Classification

## Statutory or Safety Impact

## Risk

## Compensating Controls

## Remediation Plan

## Remediation Owner

## Approval Authority

## Effective Date

## Expiry Date

## Evidence

## Status
```

---

# Appendix D: Legacy Baseline Template

```markdown
# Legacy Spatial Asset Baseline

## Asset ID

## Asset Type

## Name

## Location

## Owner

## Authority Status

## Classification

## Source

## Consumers

## Vendor Copies

## FME Workflow

## Support Status

## Compliance Status

## Required Disposition

## Remediation Owner

## Target Date

## Evidence
```

---

# Appendix E: Worked End-to-End Scenario

## Vendor As-Built Survey to Operational Spatial Service

1. The contract defines survey specification, horizontal CRS, vertical datum, accuracy, licence, format, and acceptance.
2. The vendor submits through an approved ingress channel.
3. Traffic uses approved organisational network inspection.
4. The submission receives a correlation identifier.
5. Schema, geometry, CRS, datum, attribute, and quality checks run.
6. Failed records enter the exception process.
7. A qualified organisational role reviews the accepted survey.
8. The accountable Data Owner approves authority transfer.
9. The System of Record is updated.
10. FME synchronises the approved change.
11. Reconciliation validates records, geometry, identifiers, and critical attributes.
12. ArcGIS republishes the service.
13. Internal and offline consumers receive the update.
14. Public and vendor consumers receive only authorised information.
15. Freshness metadata records source and publication dates.
16. Consumers acknowledge breaking changes.
17. A later asset retirement is recorded at source.
18. Retirement propagates across FME, ArcGIS, offline packages, vendors, analytics, and AI.
19. Legal hold and retention are checked before deletion.
20. Vendor disposal evidence is obtained where required.

---

# Appendix F: Minimum Conformance Metrics

```text
Datasets with Owner %
Datasets with Steward %
Mandatory Metadata Complete %
Datasets with Declared CRS %
Height Datasets with Vertical Datum %
Services with Lineage %
FME Workspaces in Source Control %
Vendor Feeds Within Freshness Contract %
Unregistered Outbound Flows
Stale Authoritative Replicas
Orphaned ArcGIS Items
Public Datasets with Verified Licence Rights %
Services with Tested Recovery %
Material Changes with Conformance Evidence %
Expired Live Waivers
Mean Time to Detect Staleness
Mean Time to Restore Failed Synchronisation
Licence Utilisation
FME Job Failure Rate
No-Result Search Count
```

---

# Appendix G: Vendor Spatial Integration Contract

The contract must define:

- Integration ID.
- parties.
- business purpose.
- The organisation's Service Owner.
- Data Owner.
- datasets.
- attributes.
- geographic extent.
- permitted use.
- prohibited use.
- onward sharing.
- interface.
- schema.
- CRS.
- vertical datum.
- classification.
- authentication.
- authorisation.
- refresh frequency.
- freshness threshold.
- quality criteria.
- reconciliation.
- retention.
- deletion.
- incident handling.
- service levels.
- breach remedies.
- subprocessors.
- exit.
- disposal.

---

# Appendix H: Freshness Contract

```yaml
datasetId:
sourceSystem:
sourceOwner:
consumer:
sourceUpdateFrequency:
publicationFrequency:
deliveryFrequency:
maximumAcceptableAge:
timezone:
freshnessWarningThreshold:
freshnessBreachThreshold:
lastSuccessfulSync:
nextExpectedSync:
staleDataBehaviour:
escalationOwner:
vendorNotification:
serviceRemedy:
```

---

# Appendix I: Vendor Offboarding Checklist

- [ ] Contract expiry confirmed.
- [ ] Replacement decision completed.
- [ ] Consumers notified.
- [ ] Vendor identities revoked.
- [ ] API credentials revoked.
- [ ] Certificates revoked.
- [ ] Firewall rules removed.
- [ ] FME schedules stopped.
- [ ] Vendor feeds stopped.
- [ ] The organisation's data returned where required.
- [ ] Vendor copies identified.
- [ ] Disposal requested.
- [ ] Disposal confirmation received.
- [ ] Subprocessor disposal confirmed.
- [ ] Offline copies addressed.
- [ ] Final reconciliation completed.
- [ ] Audit evidence stored.
- [ ] Catalogue updated.
- [ ] Service marked retired or transferred.
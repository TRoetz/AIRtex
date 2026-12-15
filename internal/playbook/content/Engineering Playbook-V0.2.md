# Engineering Playbook

## Enterprise Architecture, Engineering, AI, Delivery and Vendor Standards

| Document Control | Detail |
|---|---|
| Version | 0.2 Draft |
| Document Owner | Enterprise Architecture |
| Governance Owner | Architecture Review Board |
| Applies To | The organisation's teams, Project-Squad members, contractors, vendors and managed service providers |
| Review Cycle | At least annually and following significant architecture, technology, security or regulatory change |
| Classification | Internal |
| Status | Draft for consultation and approval |

---

# 1. Executive Summary

## 1.1 Purpose

The Engineering Playbook establishes the mandatory architecture, engineering, data, security, Artificial Intelligence, operational and delivery standards for digital initiatives undertaken on behalf of the organisation.

The Playbook applies to:

- The organisation's employees.
- The organisation's Project-Squad.
- Contractors and consultants.
- Software development partners.
- Systems integration vendors.
- Cloud service providers.
- Managed service providers.
- Data and analytics partners.
- Artificial Intelligence solution providers.
- Vendors producing software, documentation or configuration using AI-assisted tools.

The Playbook provides a consistent framework for:

- Enterprise architecture.
- Target-state alignment.
- Data architecture and governance.
- Platform architecture.
- Integration engineering.
- Application development.
- DevSecOps.
- Artificial Intelligence governance.
- AI-assisted software development.
- Security and privacy.
- Documentation.
- Operational readiness.
- Vendor engagement.
- Service ownership and accountability.

Every solution delivered for the organisation must be:

- Aligned to an approved business outcome.
- Accountable to an identified service owner.
- Secure by design.
- Privacy-aware.
- Observable and supportable.
- Maintainable by the organisation or an approved support provider.
- Documented to the required standard.
- Delivered through repeatable engineering practices.
- Aligned to the organisation's Target State Architecture.
- Capable of being transitioned away from a vendor.
- Governed appropriately where AI is used.

---

# 2. Strategic Objectives

## 2.1 Delivery Objectives

1. Establish a repeatable digital delivery capability.
2. define precisely what the organisation's Project-Squad looks like and how it operates.
3. Select and prioritise the first Project-Squad project before team mobilisation.
4. Establish architecture, platform and DevSecOps foundations before scaling delivery.
5. Reduce technical debt and architecture drift.
6. Accelerate delivery through reusable patterns, templates and automation.
7. Improve service ownership and accountability.
8. Improve vendor quality, transparency and accountability.
9. Protect the organisation's information, systems, services and customers.
10. Ensure every delivery aligns with the organisation's Target State Architecture.

## 2.2 AI Objectives

The organisation will use AI to improve:

- Delivery productivity.
- Software engineering.
- Documentation.
- Testing.
- Knowledge discovery.
- Operational support.
- Data analysis.
- Customer and employee services.
- Architecture analysis.
- Service management.

AI adoption must not reduce:

- Human accountability.
- Information security.
- Privacy.
- Intellectual property protection.
- Code quality.
- Architecture compliance.
- Operational supportability.
- Transparency.
- Auditability.
- Public trust.

---

# 3. Playbook Application

## 3.1 Mandatory Application

The Playbook must be referenced by:

- Project charters.
- Business cases.
- Requests for proposal.
- Requests for information.
- Statements of Work.
- Architecture reviews.
- Solution designs.
- Integration designs.
- Data designs.
- AI impact assessments.
- Security assessments.
- Privacy assessments.
- DevSecOps pipelines.
- Operational handovers.
- Vendor acceptance criteria.
- Project definitions of done.

## 3.2 Conformance Language

The following terms are used throughout the Playbook:

- **Must:** Mandatory requirement.
- **Must not:** Prohibited practice.
- **Should:** Expected practice unless an approved exception exists.
- **Should not:** Practice that normally requires justification.
- **May:** Optional practice.
- **Exception:** A documented and approved deviation from a standard.

## 3.3 Exceptions

Exceptions must document:

- The standard being varied.
- Business justification.
- Technical justification.
- Security and privacy implications.
- AI implications, where relevant.
- Risks introduced.
- Compensating controls.
- Remediation or expiry date.
- Accountable owner.
- Required ARB approval.

---

# 4. Governance Framework

## 4.1 Architecture Review Board

The Architecture Review Board is responsible for:

- Architecture governance.
- Target-state alignment.
- Solution review.
- Pattern approval.
- Technology evaluation.
- Architecture exception management.
- Technical debt visibility.
- AI architecture review.
- High-risk AI use-case review.
- Cross-domain design decisions.

## 4.2 Change Advisory Board

The Change Advisory Board is responsible for:

- Production change governance.
- Change risk assessment.
- Release scheduling.
- Service protection.
- Rollback confirmation.
- Operational communication.

CAB approval does not replace architecture, security, privacy, AI or service-owner approval.

## 4.3 AI Governance

AI governance must include representation from:

- Enterprise Architecture.
- Information Management.
- Data Governance.
- Cybersecurity.
- Privacy.
- Legal or risk functions where required.
- Digital delivery.
- Service ownership.
- Relevant business domains.

The governance function is responsible for:

- AI policy.
- AI use-case classification.
- AI risk acceptance.
- Model and AI service inventory.
- AI vendor assessment.
- Responsible AI controls.
- Information protection requirements.
- AI monitoring and assurance.
- Retirement of AI solutions.

## 4.4 Service Accountability

Every production service must have:

| Role | Requirement |
|---|---|
| Business Owner | Mandatory |
| Service Owner | Mandatory |
| Technical Owner | Mandatory |
| Data Owner | Mandatory where the service creates or manages business data |
| Information Owner | Mandatory where the service manages documents or records |
| AI System Owner | Mandatory where AI is included |
| Support Team | Mandatory |
| Security Contact | Mandatory |
| Vendor Contact | Mandatory where a vendor is involved |
| Escalation Path | Mandatory |

No service may enter production without operational ownership / RASCI.

---

# 5. Cross-Cutting Engineering Concerns

The following concerns apply across every Playbook volume and every stage of delivery:

1. Security.
2. Privacy.
3. Artificial Intelligence.
4. Data governance.
5. Information management.
6. Identity and access.
7. Accessibility.
8. Observability.
9. Resilience.
10. Service ownership.
11. Cost management.
12. Sustainability.
13. Documentation.
14. Vendor replaceability.
15. Operational readiness.

A solution cannot claim Playbook conformance by meeting only the technical requirements of one capability domain.

---

# 6. Artificial Intelligence as a Cross-Cutting Concern

## 6.1 Policy Statement

AI is a cross-cutting architectural and engineering concern.

AI requirements must be considered throughout:

- Business architecture.
- Data architecture.
- Information management.
- Solution architecture.
- Platform architecture.
- Integration architecture.
- Application engineering.
- DevSecOps.
- Cybersecurity.
- Privacy.
- Testing.
- Documentation.
- Operations.
- Procurement.
- Vendor management.
- Service retirement.

AI governance does not apply only to applications explicitly described as AI applications. It also applies when AI is used to produce:

- Source code.
- Infrastructure as Code.
- Scripts.
- Tests.
- Architecture designs.
- Requirements.
- Documentation.
- Operational procedures.
- Data models.
- Queries.
- Configuration.
- Security rules.
- User-facing content.
- Decision-support outputs.

## 6.2 Cross-Cutting AI Questions

Every initiative must answer:

1. Is AI used within the delivered solution?
2. Is AI used to produce any delivery artefact?
3. What AI services, models or tools are used?
4. What information is provided to the AI service?
5. What information classification is involved?
6. Is personal, confidential, restricted or commercially sensitive information processed?
7. Is the AI service approved by the organisation?
8. Where is information processed and retained?
9. Is customer or employee content used for model training?
10. What human review is required?
11. Could an AI output influence a material decision?
12. How are incorrect, unsafe or fabricated outputs detected?
13. How can an affected user challenge or correct an outcome?
14. What logs and evidence are retained?
15. Who owns the AI service and its outputs?
16. How will model, prompt and configuration changes be controlled?
17. How will the AI capability be monitored?
18. How can the AI capability be disabled or rolled back?
19. How will the AI component be supported?
20. How will the organisation exit or replace the AI provider?

## 6.3 Human Accountability

AI may assist a person, team or service.

AI cannot hold accountability.

The person or team submitting, approving, deploying or using an AI-generated artefact remains accountable for:

- Accuracy.
- Quality.
- Security.
- Privacy.
- Licensing.
- Architecture compliance.
- Operational impact.
- Business outcomes.

Statements such as "the AI produced it" do not transfer accountability.

## 6.4 Human Oversight

Human approval must be retained for decisions involving:

- Regulatory outcomes.
- Financial commitments.
- Legal interpretation.
- Employment decisions.
- Customer eligibility.
- Enforcement.
- Safety.
- Access approval.
- Security risk acceptance.
- Information classification.
- Production deployment.
- Architecture approval.
- Acceptance of vendor deliverables.

## 6.5 AI Risk Classification

| Risk Tier | Description | Examples | Minimum Governance |
|---|---|---|---|
| Tier 1: Assistive | Supports drafting or productivity with limited impact | Internal drafting, code suggestions, documentation assistance | Approved tool, information handling compliance and human review |
| Tier 2: Advisory | Produces analysis or recommendations that influence work | Knowledge assistant, architecture assistant, support recommendation | Documented owner, testing, source grounding, security and privacy review |
| Tier 3: Operational | Influences or performs a business process | Automated classification, workflow agent, customer interaction | ARB review, AI assessment, human controls, monitoring and rollback |
| Tier 4: Material or High Risk | Could materially affect rights, services, finances, safety or regulatory outcomes | Automated eligibility, regulatory recommendation, enforcement decision | Executive risk acceptance, legal and privacy involvement, formal assurance and ongoing monitoring |

An initiative must not reduce its classification by describing AI as a pilot where the actual impact is material.

## 6.6 Approved and Prohibited AI Use

### Approved in Principle

Subject to information classification and platform approval, AI may be used for:

- Code completion.
- Test generation.
- Documentation drafting.
- Architecture option generation.
- Knowledge discovery.
- Draft communication.
- Operational summarisation.
- Source-grounded knowledge assistants.
- Metadata recommendations.
- Data quality assistance.

### Prohibited Without Explicit Approval

AI must not be used to:

- Deploy unreviewed code to production.
- Make unreviewed regulatory or financial decisions.
- approve architecture or security risk.
- Circumvent approved access controls.
- Process the organisation's information in an unapproved public AI service.
- Generate or store credentials.
- Expose secrets, tokens or certificates.
- Bypass records management requirements.
- Treat AI output as an authoritative System of Record.
- Execute irreversible business actions without an authorised control.
- Train an external model on the organisation's information without explicit approval.

---

# Volume 1: Enterprise Architecture

## 1. Architecture Principles

Core principles include:

- Business Outcome First.
- Service Accountability.
- Cloud Appropriate.
- SaaS Before Custom Build.
- API First.
- Event Driven Where Appropriate.
- Security by Design.
- Privacy by Design.
- AI Governance by Design.
- Data as an Asset.
- Automation First.
- Reuse Before Build.
- Open Standards.
- Observable by Default.
- Configuration Outside Code.
- Vendor Replaceability.
- Operational Readiness Before Production.
- Human Accountability for AI Outcomes.

## 2. Target State Architecture

The Target State Architecture must cover:

- Business architecture.
- Service architecture.
- Application architecture.
- Integration architecture.
- Data architecture.
- Information architecture.
- Platform architecture.
- Security architecture.
- Identity architecture.
- AI architecture.
- Operational architecture.

## 3. Architecture Deliverables

Required architecture artefacts include:

- Architecture Context.
- Current-State Assessment.
- Target-State Architecture.
- Transition Architecture.
- Capability Map.
- Service Model.
- Technology Model.
- Data Flow Diagram and Sequence Diagrams - See Appendix F
- Trust-Boundary Diagram.
- Integration Catalogue.
- System of Record Register.
- AI System and Model Inventory.
- Architecture Decision Records.
- Risks, assumptions, issues and dependencies.
- Architecture compliance assessment.

## 4. Approved Technology Catalogue

The catalogue must identify technologies as:

- Strategic.
- Approved.
- Tolerated.
- Restricted.
- Emerging.
- Retire.
- Prohibited.

The catalogue must include approval conditions for AI services, models, development assistants and AI-enabled SaaS products.

---

# Volume 2: Data and Information Architecture

## 1. Systems of Record

The organisation must maintain a defined System of Record for each authoritative data domain.

Candidate domains include:

- Customer.
- Property.
- Asset.
- Finance.
- Employee.
- Regulatory.
- Spatial.
- Library.
- Water.
- Infrastructure.
- Supplier.
- Contract.
- Service Request.

For each domain, the organisation must record:

- Authoritative system.
- Business owner.
- Data owner.
- Data steward.
- Technical custodian.
- Authoritative entities.
- Downstream consumers.
- Integration methods.
- Data quality rules.
- Retention requirements.
- Current limitations.
- Target-state direction.

AI indexes, embeddings, vector stores and generated summaries must not be designated as Systems of Record unless explicitly designed and approved for that purpose.

## 2. Master Data Ownership

Master data standards must define:

- Authoritative source.
- Data owner.
- Data steward.
- Golden-record rules.
- Matching and survivorship rules.
- Creation and update authority.
- Internal and external responsibilities.
- Data sharing controls.
- Reconciliation.
- Quality measures.
- Exception handling.

Vendors must not create parallel master-data stores without approved architecture.

## 3. Data Lineage

Data lineage must record:

- Source.
- Destination.
- Entity and schema.
- Transformation.
- ETL or ELT process.
- Integration service.
- Schedule or trigger.
- Business owner.
- Technical owner.
- Classification.
- Retention.
- Quality controls.
- Schema version.
- Dependants.
- AI consumption.

Lineage must cover:

- SQL and NoSQL data.
- Files.
- APIs.
- Events.
- Reports.
- Semantic models.
- Data products.
- AI knowledge sources.
- Embeddings and vector indexes.
- Training, evaluation and grounding datasets.

## 4. Data Governance

Data governance must define:

- Data ownership.
- Stewardship.
- Quality expectations.
- Access approval.
- Classification.
- Sharing.
- Retention.
- Disposal.
- Data-product ownership.
- Issue management.
- Audit requirements.

## 5. Information Governance

Information governance must cover:

- Microsoft Purview.
- Sensitivity labels.
- Retention labels.
- Records obligations.
- SharePoint.
- Teams.
- Confluence.
- Knowledge bases.
- Source-code repositories.
- AI knowledge sources.
- AI-produced content.
- Prompt and response retention where required.

AI-generated content must be classified according to its subject matter and business use, not according to the fact that AI created it.

## 6. Reporting Governance

Reporting governance must define:

- Authoritative reporting sources.
- Operational reporting ownership.
- Enterprise reporting ownership.
- Access approval.
- Semantic model governance.
- Measure ownership.
- Report certification.
- Data freshness.
- Data quality.
- Retirement.
- AI-generated narrative and insight controls.

## 7. Data Platform Responsibilities

### Snowflake

Standards must define its approved role in:

- Enterprise data storage.
- Data products.
- Data sharing.
- Transformation.
- Analytics workloads.
- Data access.
- Lineage and governance.

### Microsoft Fabric

Standards must define its approved role in:

- Data engineering.
- Data pipelines.
- Lakehouse workloads.
- Semantic models.
- Power BI integration.
- AI and data-science workloads.

### Power BI

Standards must define:

- Workspace governance.
- Dataset and semantic model ownership.
- Certified reports.
- Access controls.
- Deployment pipelines.
- Self-service boundaries.
- AI-generated summaries or insights.

## 8. Medallion Architecture

### Bronze

- Raw source-aligned data.
- Immutable where practical.
- Source and ingestion metadata retained.

### Silver

- Validated and standardised data.
- Quality rules applied.
- Business keys aligned.
- Sensitive information protected.

### Gold

- Business-ready data products.
- Defined ownership.
- Certified measures.
- Controlled reporting access.

AI use must not bypass this governance by connecting directly to uncontrolled or undocumented data sources.

---

# Volume 3: Platform Architecture

## 1. Azure Landing Zones

Standards must define:

- Tenant architecture.
- Management groups.
- Policy assignment.
- Identity.
- Connectivity.
- Logging.
- Defender configuration.
- Cost governance.
- Shared services.
- Workload subscriptions.
- AI workload placement.

## 2. Subscription Governance

Subscription types may include:

- Shared Services.
- Connectivity.
- Identity.
- Security.
- Management.
- Development.
- Non-production.
- Production.
- Data.
- AI.
- Vendor.
- Sandbox.

Each subscription must have:

- Business owner.
- Technical owner.
- Cost owner.
- Environment.
- Data classification.
- Support model.
- Required tags.
- Policy baseline.

## 3. Vending Machine Standards

The subscription vending process must provide:

- Standard management-group placement.
- Policy assignment.
- Role assignment.
- Network connectivity.
- DNS integration.
- Logging.
- Defender configuration.
- Cost tags.
- Azure Container Registry access.
- DevSecOps service connections.
- Key Vault integration.
- Approved AI service controls where required.
- Expiry or handover arrangements for vendor access.

## 4. Networking Standards

Standards must define:

- Hub-and-spoke connectivity.
- IP address management.
- Subnet sizing.
- Route controls.
- Firewall integration.
- DNS.
- Private endpoints.
- Ingress and egress.
- Hybrid connectivity.
- Vendor network access.
- AI service connectivity.
- Data exfiltration controls.

## 5. Database Standards

The standards must define approved use cases and constraints for:

### Relational

- SQL Server.
- Azure SQL.
- Azure SQL Managed Instance.
- PostgreSQL.

### NoSQL

- Cosmos DB.
- Other services approved through ARB.

Selection must consider:

- Data ownership.
- Transaction requirements.
- Availability.
- Recovery.
- Support capability.
- Security.
- Cost.
- Data residency.
- Portability.
- AI and analytics consumption.

## 6. Security Standards

Platform security must include:

- Microsoft Defender.
- Microsoft Sentinel.
- Key Vault.
- Managed identities.
- Least privilege.
- Private connectivity.
- Vulnerability management.
- Security event logging.
- Environment separation.
- AI service safeguards.

## 7. Monitoring and APM

Standards must define:

- Azure Monitor.
- Application Insights.
- Log Analytics.
- PRTG integration.
- Metrics.
- Distributed tracing.
- Correlation identifiers.
- Alert ownership.
- Service dashboards.
- Log retention.
- AI usage and quality monitoring.

## 8. Identity Standards

Standards must define:

- Microsoft Entra ID.
- Managed identities.
- Privileged Identity Management.
- Conditional Access.
- Workload identities.
- Vendor identities.
- Service principals.
- Break-glass access.
- Access reviews.
- Agent and AI action identities.

AI agents must act through identifiable, least-privileged identities. Shared or untraceable AI credentials are not permitted.

## 9. Naming and Tagging

Naming and tagging standards must cover:

- Management groups.
- Subscriptions.
- Resource groups.
- Applications.
- Integration resources.
- Data resources.
- AI services.
- Model deployments.
- Search indexes.
- Vector stores.
- Environments.
- Owners.
- Cost centres.
- Information classifications.

---

# Volume 4: Integration Architecture Standards

## 1. Integration Principles

- API First.
- Contract First.
- Event Driven Where Appropriate.
- Loose Coupling.
- Idempotency.
- Secure by Default.
- Observable by Default.
- Versioned Interfaces.
- Managed Identity Preferred.
- No Uncontrolled Point-to-Point Integration.
- No AI Agent Action Without an Authorised Interface and Control.

## 2. Azure Functions

Standards must define:

- Supported runtime.
- Hosting model.
- Project structure.
- Dependency management.
- Configuration.
- Managed identity.
- Logging.
- Correlation.
- Retry policies.
- Error handling.
- Health checks.
- Testing.
- Deployment.
- Support expectations.

## 3. Service Bus

Standards must define:

- Queue, topic and subscription use.
- Naming.
- Message contracts.
- Correlation.
- Dead-letter handling.
- Retry.
- Duplicate detection.
- Ordering.
- Security.
- Monitoring.
- Retention.
- Ownership.

## 4. Event Grid

Standards must define:

- Event naming.
- Event envelope.
- Schema versioning.
- Publisher ownership.
- Subscriber ownership.
- Delivery failure handling.
- Security.
- Monitoring.
- Sensitive information restrictions.

## 5. API Management

Standards must define:

- API products.
- Versioning.
- Authentication.
- Authorisation.
- Policy fragments.
- Rate limiting.
- Quotas.
- Validation.
- Logging.
- Correlation.
- Error handling.
- Developer access.
- AI gateway and model-access controls where applicable.

## 6. Key Vault and Managed Identity

Standards must define:

- Secret ownership.
- Certificate ownership.
- Rotation.
- Network access.
- Role assignment.
- Audit logging.
- Prohibition of secrets in code or AI prompts.
- Managed identity as the preferred workload authentication method.

## 7. REST API Standards

Standards must define:

- URI conventions.
- Resources and nouns.
- HTTP methods.
- Status codes.
- Query parameters.
- Pagination.
- Filtering.
- Sorting.
- Idempotency.
- Error contracts.
- Correlation identifiers.
- Versioning.
- OpenAPI.
- Authentication.
- AI-agent access requirements.

## 8. Integration Pattern Catalogue

The pattern catalogue must include:

- Request and response.
- Publish and subscribe.
- Event notification.
- Command messaging.
- Batch processing.
- File transfer.
- Change Data Capture.
- Data synchronisation.
- Process orchestration.
- Anti-corruption layer.
- API facade.
- Agent-to-API interaction.
- Human approval before AI-triggered action.

---

# Volume 5: Application Engineering Standards

## 1. .NET and C# Standards

Standards must define:

- Supported LTS versions.
- Solution structure.
- Approved packages.
- Dependency management.
- Configuration.
- Dependency injection.
- Structured logging.
- Correlation identifiers.
- Telemetry.
- Exception handling.
- Resilience.
- Authentication.
- Authorisation.
- Testing.
- AI-produced code controls.

## 2. ASP.NET Core Standards

Standards must define:

- OpenAPI.
- Contract-first design.
- Authentication.
- Authorisation.
- Input validation.
- Error handling.
- API versioning.
- Health endpoints.
- Rate limiting.
- Secure defaults.

## 3. Blazor Standards

Standards must define:

- Fluent UI.
- Accessibility.
- Component reuse.
- State management.
- Authentication.
- Browser security.
- Testing.
- Application telemetry.

## 4. React Standards

Standards must define:

- Vite.
- Supported Node.js version.
- Package management.
- Lock files.
- ESLint.
- Formatting.
- Component structure.
- Routing.
- State management.
- Accessibility.
- Unit testing.
- Browser integration testing.
- Dependency and licence scanning.

## 5. AI-Produced Code Standards

AI-generated and AI-assisted code is permitted only where:

- The AI tool is approved.
- Information handling requirements are met.
- A developer accepts ownership of the output.
- The code follows the organisation's engineering standards.
- The code is peer reviewed.
- Automated tests are completed.
- Security scanning is completed.
- Dependency and licence checks are completed.
- Generated code is understandable and maintainable.
- No secrets or sensitive information were exposed.
- Required AI provenance is recorded.
- Production deployment follows the normal release process.

AI-generated code must not be:

- Treated as trusted by default.
- Merged solely because it compiles.
- Used without understanding its behaviour.
- Used to bypass design or code review.
- Deployed directly to production.
- Used with fabricated packages or dependencies.
- Accepted where licensing cannot be determined.
- Used to introduce credentials, insecure defaults or undocumented external calls.

## 6. AI Code Review Checklist

Reviewers must check:

- [ ] The developer understands the code.
- [ ] The code solves the stated requirement.
- [ ] Architecture boundaries are respected.
- [ ] Input validation is complete.
- [ ] Authentication and authorisation are correct.
- [ ] Secrets are not included.
- [ ] Sensitive information is not logged.
- [ ] Error handling is appropriate.
- [ ] Correlation and telemetry are included.
- [ ] Dependencies exist and are approved.
- [ ] Package licences are acceptable.
- [ ] Tests cover expected and failure paths.
- [ ] Security scanning has passed.
- [ ] Performance implications are understood.
- [ ] AI-generated comments and documentation are accurate.
- [ ] No unapproved data is sent to an AI service.
- [ ] Human review is recorded in the pull request.

---

# Volume 6: DevSecOps Standards

## 1. Repository Standards

Each repository must define:

- Owner.
- Support team.
- Service association.
- Branching strategy.
- Build instructions.
- Testing instructions.
- Deployment instructions.
- Security classification.
- AI-assisted development status.
- Documentation location.
- Retirement status.

## 2. Git and Pull Request Standards

Standards must include:

- Protected main branch.
- No direct production-branch commits.
- Pull-request review.
- Build validation.
- Test validation.
- Security validation.
- Traceability to an approved work item.
- Architecture review evidence where required.
- AI assistance declaration where materially used.

## 3. AI Provenance in Pull Requests

Where AI materially contributed to code or another technical artefact, the pull request should record:

```markdown
## AI Assistance Declaration

- AI-assisted development used: Yes / No
- Approved tool or service:
- Artefacts assisted:
- The organisation's information supplied to the tool:
- Human reviewer:
- Security and dependency checks completed:
- Known limitations or assumptions:
```

The declaration is intended to support assurance and accountability. It does not replace technical review.

## 4. Continuous Integration

CI must include, as applicable:

- Compilation.
- Linting.
- Unit tests.
- Integration tests.
- Contract tests.
- Static security analysis.
- Dependency scanning.
- Secret detection.
- Licence scanning.
- Infrastructure validation.
- Policy validation.
- Software Bill of Materials generation.
- Container scanning.

## 5. Continuous Delivery

CD must include:

- Controlled environment promotion.
- Separation of duties.
- Approval gates.
- Environment-specific configuration.
- Change traceability.
- Rollback.
- Deployment evidence.
- Production access controls.
- CAB integration where required.

## 6. Infrastructure as Code

Approved IaC standards must define:

- Bicep.
- Terraform.
- Module ownership.
- Versioning.
- Testing.
- Policy compliance.
- State management.
- Secret handling.
- Documentation.
- Vendor contribution requirements.
- AI-generated IaC review requirements.

## 7. Testing

Required test types must be selected according to solution risk:

- Unit.
- Integration.
- Contract.
- API.
- Browser.
- Accessibility.
- Performance.
- Resilience.
- Security.
- Disaster recovery.
- AI evaluation.
- Prompt and agent testing.

## 8. Software Supply Chain

Controls must include:

- Approved package sources.
- Dependency pinning.
- Lock files.
- Artefact signing where required.
- Software Bill of Materials.
- Vulnerability management.
- Package provenance.
- AI-generated dependency validation.
- No acceptance of non-existent packages suggested by AI.

---

# Volume 7: Architecture Standards

## 1. Solution Design

A High-Level Design must include:

- Business outcomes.
- Scope.
- Stakeholders.
- Current state.
- Target state.
- Business capabilities.
- Service ownership.
- Architecture diagrams.
- Data architecture.
- Integration architecture.
- Security and privacy.
- Identity.
- Infrastructure.
- AI usage and risk.
- Availability.
- Monitoring.
- Support.
- Costs.
- Risks.
- Decisions.
- Transition plan.
- Decommissioning impacts.

## 2. Integration Design

An Integration Design must include:

- Source and destination.
- Business purpose.
- Data owner.
- Service owner.
- Contract.
- Pattern.
- Schema.
- Authentication.
- Authorisation.
- Retry.
- Idempotency.
- Error handling.
- Dead-letter processing.
- Correlation.
- Monitoring.
- Support.
- AI or agent consumers.

## 3. Architecture Decision Records

ADRs must record:

- Context.
- Decision.
- Status.
- Options.
- Rationale.
- Consequences.
- Risks.
- Security and privacy implications.
- AI implications.
- Owner.
- Review trigger.

## 4. Architecture Review

Architecture review stages should include:

1. Concept review.
2. Options review.
3. High-Level Design review.
4. Detailed design review.
5. Pre-production conformance review.
6. Post-implementation review.

AI-enabled solutions must include an AI risk and control assessment as part of the review.

---

# Volume 8: Documentation and Knowledge Standards

## 1. High-Level Design

The HLD explains:

- Why the solution is required.
- What capabilities it provides.
- How it aligns to the target state.
- What major components are involved.
- What risks and decisions exist.
- How the service will be owned and operated.

## 2. Low-Level Design

The LLD explains:

- Resource configuration.
- Network configuration.
- Identity and permissions.
- Application configuration.
- Data schemas.
- API and event contracts.
- Monitoring.
- Deployment.
- Security controls.
- Recovery.
- AI prompts, model configuration and guardrails where applicable.

## 3. Runbooks

Runbooks must include:

- Service description.
- Health checks.
- Alerts.
- Common incidents.
- Diagnostic queries.
- Start and stop procedures.
- Recovery.
- Rollback.
- Escalation.
- Dependencies.
- Credentials process.
- AI failure, disablement and fallback procedures.

## 4. Support Guides

Support guides must include:

- Service owner.
- Support team.
- Support hours.
- Service dependencies.
- Known issues.
- Monitoring.
- Escalation.
- Vendor contacts.
- Maintenance procedures.
- AI limitations and expected failure modes.

## 5. Knowledge Transfer

Knowledge transfer must cover:

- Architecture.
- Source code.
- Infrastructure.
- Integration.
- Data.
- Security.
- Monitoring.
- Support.
- Deployment.
- Recovery.
- AI design and operation.
- Known limitations.
- Outstanding technical debt.

## 6. AI Knowledge Base Standards

AI-enabled knowledge solutions must define:

- Authoritative sources.
- Content owners.
- Information classification.
- Security trimming.
- Metadata.
- Indexing.
- Chunking.
- Embedding.
- Retrieval.
- Citation.
- Content review dates.
- Retention.
- Deleted-content handling.
- Stale-content handling.
- User feedback.
- Quality evaluation.
- Operational ownership.

An AI-generated answer must not be presented as authoritative where the underlying source is not identifiable.

---

# Volume 9: Vendor Engagement Standards

## 1. Procurement Requirements

Procurement documentation must reference:

- The organisation's Architecture Principles.
- Target State Architecture.
- Security standards.
- Privacy standards.
- Data standards.
- Integration standards.
- Application standards.
- DevSecOps standards.
- AI standards.
- Documentation standards.
- Operational acceptance.
- Service ownership.
- Source-code ownership.
- Vendor exit requirements.

## 2. Vendor AI Disclosure

Vendors must disclose:

- AI tools used during delivery.
- AI services included within the solution.
- Model providers and model versions.
- Hosting and processing locations.
- Data retention arrangements.
- Whether the organisation's data is used for model training.
- AI-generated code and artefacts.
- Human review controls.
- Security controls.
- Intellectual property and licence implications.
- Subprocessors.
- Monitoring.
- AI limitations.
- Exit arrangements.

## 3. Mandatory Vendor Deliverables

Every applicable engagement must provide:

- High-Level Design.
- Low-Level Design.
- Architecture Decision Records.
- Source code.
- Infrastructure as Code.
- Pipeline definitions.
- Test plans and evidence.
- Security assessment.
- Privacy assessment.
- AI impact assessment.
- Model and AI service inventory.
- Prompt and agent inventory.
- Data-source inventory.
- Runbooks.
- Support guides.
- Knowledge transfer.
- Operational handover.
- Licence and dependency inventory.
- Software Bill of Materials.
- Outstanding-risk register.

## 4. Vendor Accountability

The use of AI does not reduce vendor accountability.

Vendors remain responsible for:

- Accuracy.
- Code quality.
- Security.
- Intellectual property.
- Licence compliance.
- Testing.
- Documentation.
- Supportability.
- Architecture compliance.
- Delivery outcomes.

## 5. Definition of Done

A vendor deliverable is not complete until:

- [ ] Business acceptance is obtained.
- [ ] Service ownership is assigned.
- [ ] Architecture approval is obtained.
- [ ] Security review is complete.
- [ ] Privacy review is complete where required.
- [ ] AI review is complete where required.
- [ ] Source code is transferred.
- [ ] Infrastructure as Code is delivered.
- [ ] Pipelines are operational.
- [ ] Testing evidence is accepted.
- [ ] Documentation is complete.
- [ ] Monitoring is operational.
- [ ] Runbooks are tested.
- [ ] Knowledge transfer is complete.
- [ ] Support acceptance is obtained.
- [ ] Rollback is tested.
- [ ] Technical debt is recorded.
- [ ] Vendor access is removed or transitioned.

---

# Volume 10: Artificial Intelligence Standards and Governance

## 1. Purpose

This volume defines requirements for:

- AI-enabled solutions.
- Generative AI.
- Machine learning.
- Microsoft Copilot services.
- GitHub Copilot.
- Azure AI services.
- Azure OpenAI services.
- Retrieval Augmented Generation.
- AI agents.
- AI-assisted engineering.
- AI-produced documentation.
- AI-produced code.
- Vendor use of AI.

## 2. Responsible AI Principles

The organisation's AI solutions must demonstrate:

- Human accountability.
- Fairness.
- Reliability.
- Safety.
- Privacy.
- Security.
- Transparency.
- Explainability appropriate to risk.
- Accessibility.
- Auditability.
- Contestability.
- Operational ownership.

## 3. AI Use-Case Registration

Every production or material AI use case must be registered with:

- Use-case name.
- Business purpose.
- Business owner.
- Service owner.
- Technical owner.
- Data owner.
- Model or AI service.
- Hosting location.
- Data sources.
- Information classifications.
- Users.
- Decisions influenced.
- Human controls.
- Risk tier.
- Monitoring.
- Review date.
- Retirement plan.

## 4. Approved AI Services

The approved technology catalogue must define the status and permitted use of:

- Microsoft 365 Copilot.
- GitHub Copilot.
- Azure OpenAI.
- Azure AI services.
- Azure AI Search.
- Approved internal AI and RAG services.
- AI capabilities embedded in SaaS products.
- Other model or AI providers.

An AI product being technically available does not automatically mean that every use of it is approved.

## 5. AI Architecture

AI architecture documentation must identify:

- User.
- User interface.
- Application.
- Orchestrator.
- Model endpoint.
- System prompt.
- Safety controls.
- Knowledge sources.
- Retrieval service.
- Vector store.
- APIs and tools.
- Identity.
- Trust boundaries.
- Logging.
- Human approval points.
- Operational fallback.
- Provider exit path.

## 6. Retrieval Augmented Generation

RAG solutions must include:

- Authoritative source selection.
- Security trimming.
- Source citations.
- Content ownership.
- Classification enforcement.
- Metadata.
- Ingestion controls.
- Deleted-content propagation.
- Evaluation datasets.
- Retrieval quality testing.
- Hallucination testing.
- Prompt-injection protection.
- Monitoring.

## 7. AI Agent Standards

AI agents must:

- Have a named owner.
- Use an identifiable workload identity.
- Operate with least privilege.
- Use approved APIs and integration interfaces.
- Validate inputs and outputs.
- Log actions.
- Respect user permissions.
- Require human approval for material or irreversible actions.
- Support rate limits and transaction limits.
- Have a disable mechanism.
- Support rollback or compensation where relevant.
- Avoid unrestricted access to production systems.

## 8. Prompt Standards

Prompts used in production must be treated as governed configuration.

They must be:

- Version controlled.
- Reviewed.
- Tested.
- Environment managed.
- Protected from unauthorised change.
- Linked to an owner.
- Documented with intended behaviour.
- Evaluated for prompt injection.
- Evaluated for information leakage.
- Capable of rollback.

Secrets and credentials must not be stored in prompts.

## 9. Model and Configuration Management

The organisation must record:

- Model provider.
- Model name.
- Model version.
- Deployment configuration.
- Region.
- Parameters.
- Prompt version.
- Evaluation version.
- Safety configuration.
- Change history.
- Approval status.

Model, prompt or safety-control changes that can materially affect behaviour must follow change governance.

## 10. AI Testing

AI testing must consider:

- Functional behaviour.
- Accuracy.
- Source grounding.
- Citation quality.
- Hallucination.
- Prompt injection.
- Sensitive information disclosure.
- Access-control bypass.
- Harmful or inappropriate output.
- Bias and inconsistent outcomes.
- Performance.
- Availability.
- Cost.
- Model or prompt regression.
- Agent tool misuse.
- Failure and fallback behaviour.

## 11. AI Monitoring

Production AI services must monitor, where appropriate:

- Availability.
- Latency.
- Token or transaction usage.
- Cost.
- Errors.
- Safety-filter events.
- Retrieval success.
- Citation availability.
- User feedback.
- Quality evaluations.
- Access violations.
- Prompt-injection attempts.
- Agent actions.
- Model and configuration changes.

## 12. AI Records and Audit

The design must define whether prompts, responses, retrieved context and agent actions are retained.

Retention must consider:

- Privacy.
- Information classification.
- Public-record obligations.
- Security.
- Operational diagnostics.
- Litigation or investigation requirements.
- Data minimisation.

Sensitive prompt and response logs must not be retained by default without a defined need and appropriate controls.

## 13. AI Incident Management

AI incidents may include:

- Disclosure of protected information.
- Unsafe or materially incorrect output.
- Unauthorised action.
- Model or prompt compromise.
- Prompt injection.
- Access-control failure.
- Uncontrolled cost.
- Widespread hallucination.
- Inappropriate automated decision.
- Loss of auditability.

The incident process must define:

- Detection.
- Containment.
- Disablement.
- Evidence preservation.
- Notification.
- Escalation.
- Correction.
- Review.
- Lessons learned.

## 14. AI Operational Readiness

Before production, an AI solution must have:

- Named ownership.
- Approved architecture.
- Risk classification.
- Security review.
- Privacy review where required.
- Tested prompts and controls.
- Evaluation evidence.
- Monitoring.
- Cost controls.
- Runbook.
- Support guide.
- Failure fallback.
- Disablement procedure.
- Change process.
- Review schedule.
- Retirement plan.

---

# Volume 11: Project[Service] Operating Model

## 1. Purpose

The Project-Squad is a repeatable organisational engineering and delivery capability, not a temporary collection of vendor resources.

The Project-Squad must operate under:

- The organisation's service ownership.
- The organisation's architecture governance.
- The organisation's engineering standards.
- The organisation's DevSecOps.
- The organisation's security and privacy.
- The organisation's AI governance.
- Transparent delivery management.
- Defined operational handover.

## 2. Core Roles

The core model should include:

- Executive sponsor.
- Business service owner.
- Enterprise architect.
- Project Manager or Delivery Manager.
- Product Owner.
- Business Analyst.
- Technical Lead.
- Integration Engineers.
- Application Engineers.
- Data Engineer.
- DevSecOps Engineer.
- Test capability.
- Security representative.
- Information Management representative.
- Operational support representative.
- AI specialist where required.

## 3. Project Manager Day 1 Responsibilities

The PM must confirm:

1. The first project.
2. Project priority and authority.
3. Executive sponsor.
4. Business outcome.
5. Service owner.
6. Product owner.
7. Funding.
8. Delivery scope.
9. Success measures.
10. Architecture status.
11. Team composition.
12. Vendor engagement requirements.
13. Dependencies.
14. RAID process.
15. Governance calendar.
16. Environment readiness.
17. DevSecOps readiness.
18. Operational ownership.
19. AI use and governance requirements.
20. Definition of Done.

## 4. Mobilisation Entry Criteria

The Project-Squad should not be mobilised against a project until:

- [ ] The project has an agreed priority.
- [ ] A business outcome is defined.
- [ ] A service owner is assigned.
- [ ] A Product Owner is available.
- [ ] Funding is confirmed.
- [ ] Scope boundaries are understood.
- [ ] Initial architecture is available.
- [ ] Key systems and data owners are known.
- [ ] Environments can be provisioned.
- [ ] DevSecOps controls are available.
- [ ] Vendor responsibilities are defined.
- [ ] AI use has been identified.
- [ ] Acceptance criteria are agreed.
- [ ] Operational support is represented.

---

# Appendix A: Required Templates

The Playbook must provide templates for:

- Project Charter.
- Architecture Context.
- High-Level Design.
- Low-Level Design.
- Integration Design.
- Data Design.
- AI Impact Assessment.
- Security Assessment.
- Privacy Assessment.
- Architecture Decision Record.
- API Specification.
- Event Specification.
- Runbook.
- Support Guide.
- Operational Readiness Assessment.
- Vendor Compliance Response.
- Knowledge Transfer Plan.
- AI Use-Case Registration.
- AI Model and Service Inventory.
- AI Prompt and Agent Inventory.
- AI Evaluation Plan.
- AI Incident Runbook.

---

# Appendix B: Standards Compliance Checklist

Every solution must be assessed against:

- [ ] Business outcome.
- [ ] Service ownership.
- [ ] Enterprise architecture.
- [ ] Target-state alignment.
- [ ] Data architecture.
- [ ] System of Record.
- [ ] Master-data ownership.
- [ ] Data lineage.
- [ ] Information governance.
- [ ] Integration.
- [ ] Platform.
- [ ] Networking.
- [ ] Identity.
- [ ] Security.
- [ ] Privacy.
- [ ] AI governance.
- [ ] Application engineering.
- [ ] DevSecOps.
- [ ] Testing.
- [ ] Observability.
- [ ] Resilience.
- [ ] Documentation.
- [ ] Operational readiness.
- [ ] Vendor exit.
- [ ] Definition of Done.

---

# Appendix C: AI Pull Request Checklist

```markdown
## AI-Assisted Change

- AI-assisted development used: Yes / No
- Approved AI tool:
- Code, tests or documentation assisted:
- The organisation's data supplied to AI:
- Information classification:
- Developer accepts ownership: Yes / No
- Code understood by developer: Yes / No
- Peer review completed: Yes / No
- Unit tests completed: Yes / No
- Integration tests completed: Yes / No
- Security scan passed: Yes / No
- Dependency scan passed: Yes / No
- Licence review completed: Yes / No
- Secret scan passed: Yes / No
- Architecture standards met: Yes / No
- Known limitations:
```

---

# Appendix D: AI Solution Readiness Checklist

- [ ] Business purpose documented.
- [ ] Business owner assigned.
- [ ] Service owner assigned.
- [ ] AI risk tier assigned.
- [ ] AI service registered.
- [ ] Model and version recorded.
- [ ] Data sources recorded.
- [ ] Information classifications recorded.
- [ ] Human oversight defined.
- [ ] Security assessment completed.
- [ ] Privacy assessment completed where required.
- [ ] Legal or risk review completed where required.
- [ ] Prompt injection tested.
- [ ] Access control tested.
- [ ] Hallucination and grounding tested.
- [ ] Citations tested where applicable.
- [ ] Bias and consistency considered.
- [ ] Monitoring implemented.
- [ ] Costs controlled.
- [ ] Logs and retention defined.
- [ ] Runbook completed.
- [ ] Disablement procedure tested.
- [ ] Fallback process documented.
- [ ] Support team trained.
- [ ] ARB approval obtained.
- [ ] Production acceptance obtained.

---

# Appendix E: First Release Priorities

Version 0.2 of the Engineering Playbook should prioritise the standards required to mobilise the first Project-Squad project:

1. Architecture principles.
2. Service-accountability model.
3. First-project selection and entry criteria.
4. High-Level Design template.
5. Integration Design template.
6. Azure landing-zone and subscription standards.
7. Vendor vending-machine standard.
8. Networking and identity standards.
9. Azure Integration Services standards.
10. .NET and API engineering standards.
11. DevSecOps minimum controls.
12. Source control and pull-request standards.
13. Infrastructure as Code templates.
14. Logging, correlation and monitoring.
15. Documentation and operational handover.
16. Vendor Definition of Done.
17. AI acceptable-use standard.
18. AI-assisted code standard.
19. AI risk assessment.
20. AI solution and model inventory.

# Appendix F
# End-to-End Reference Sequence Diagrams

## Purpose

The following sequence diagrams define approved organisational reference patterns.

All solution designs, integration designs, Statements of Work, vendor implementations and Project-Squad projects should align to one or more of these patterns unless an architecture exception has been approved.

These diagrams form part of the organisation's Architecture Pattern Library and should be reviewed by the Architecture Review Board (ARB) during solution review.

---

# Sequence Diagram 1
# Standard API Integration Pattern

## Purpose

Standard synchronous request-response integration.

## Typical Use Cases

- Customer portals
- Internal applications
- Mobile applications
- CRM integrations
- Vendor APIs

```mermaid
sequenceDiagram

participant User
participant Portal
participant APIM
participant API
participant SQL

User->>Portal: Submit Request

Portal->>APIM: HTTPS API Call

APIM->>API: Forward Request

API->>SQL: Read/Write Data

SQL-->>API: Response

API-->>APIM: Success Response

APIM-->>Portal: API Response

Portal-->>User: Display Result
```

---

# Sequence Diagram 2
# Event Driven Architecture Pattern

## Purpose

Asynchronous event-based integration.

## Typical Use Cases

- ERP integrations
- Property updates
- Asset lifecycle events
- Customer updates
- Cross-system notifications

```mermaid
sequenceDiagram

participant ERP
participant ServiceBus
participant Consumer
participant SQL

ERP->>ServiceBus: Publish Customer Updated Event

ServiceBus->>Consumer: Deliver Event

Consumer->>SQL: Update Customer Record

SQL-->>Consumer: Success

Consumer-->>ServiceBus: Complete Message
```

---

# Sequence Diagram 3
# API and Event Hybrid Pattern

## Purpose

Preferred organisational integration pattern.

Synchronously accepts requests while asynchronously processing workloads.

## Benefits

- Decoupled services
- Improved scalability
- Better fault tolerance
- Future proof integration model

```mermaid
sequenceDiagram

participant User
participant Portal
participant APIM
participant API
participant ServiceBus
participant Consumer

User->>Portal: Submit Application

Portal->>APIM: POST Request

APIM->>API: Forward Request

API->>ServiceBus: Publish Event

API-->>Portal: Accepted 202 Response

ServiceBus->>Consumer: Deliver Event

Consumer-->>Consumer: Process Application
```

---

# Sequence Diagram 4
# Vendor Vending Machine Pattern

## Purpose

Standard onboarding approach for vendors, contractors and Project-Squad teams.

## Typical Use Cases

- Systems integrators
- IT service providers
- Professional services engagements
- Temporary delivery teams

```mermaid
sequenceDiagram

participant Vendor
participant AzureDevOps
participant LandingZone
participant SharedServices
participant Security

Vendor->>AzureDevOps: Request Environment

AzureDevOps->>LandingZone: Provision Subscription

LandingZone->>SharedServices: Connect Network

LandingZone->>Security: Apply Security Baseline

Security-->>LandingZone: Compliance Verified

LandingZone-->>Vendor: Environment Ready
```

---

# Sequence Diagram 5
# DevSecOps Deployment Pattern

## Purpose

Standard CI/CD delivery pattern.

## Mandatory Requirements

- Source Control
- Automated Build
- Automated Testing
- Security Scanning
- Deployment Automation

```mermaid
sequenceDiagram

participant Developer
participant Git
participant Pipeline
participant SecurityScan
participant Azure

Developer->>Git: Commit Code

Git->>Pipeline: Trigger Build

Pipeline->>SecurityScan: Execute SAST Scan

SecurityScan-->>Pipeline: Passed

Pipeline->>Azure: Deploy DEV

Pipeline->>Azure: Deploy TEST

Pipeline->>Azure: Deploy PROD
```

---

# Sequence Diagram 6
# AI Assisted Development Pattern

## Purpose

Standard pattern for GitHub Copilot and AI-assisted engineering.

## Governance Requirements

- Human ownership
- Mandatory peer review
- Security validation
- Automated testing

```mermaid
sequenceDiagram

participant Developer
participant GithubCopilot
participant PullRequest
participant Reviewer
participant Pipeline

Developer->>GithubCopilot: Generate Code

GithubCopilot-->>Developer: Suggested Code

Developer->>PullRequest: Submit Changes

PullRequest->>Reviewer: Review Code

Reviewer-->>PullRequest: Approval

PullRequest->>Pipeline: Build and Test

Pipeline-->>Developer: Deployment Approved
```

### Policy Statement

> AI may generate code. Humans remain accountable for approving and deploying code.

---

# Sequence Diagram 7
# AI RAG Knowledge Assistant Pattern

## Purpose

Enterprise Knowledge Management and Copilot pattern.

## Typical Use Cases

- Enterprise search
- Policy discovery
- Knowledge assistants
- AI-powered employee support

```mermaid
sequenceDiagram

participant User
participant Copilot
participant AISearch
participant Purview
participant KnowledgeBase

User->>Copilot: Ask Question

Copilot->>AISearch: Search Knowledge

AISearch->>Purview: Validate User Access

Purview-->>AISearch: Security Trimmed Results

AISearch->>KnowledgeBase: Retrieve Documents

KnowledgeBase-->>AISearch: Sources

AISearch-->>Copilot: Grounded Content

Copilot-->>User: Response and Citations
```

### Mandatory Controls

- Security trimming
- Citation support
- Information classification
- Source ownership
- Auditability

---

# Sequence Diagram 8
# AI Agent with Human Approval Pattern

## Purpose

Approved enterprise AI agent pattern.

## Use Cases

- Procurement
- ERP automation
- Service request orchestration
- Customer service workflows

```mermaid
sequenceDiagram

participant User
participant Agent
participant Approver
participant APIM
participant ERP

User->>Agent: Create Supplier

Agent->>Approver: Request Approval

Approver-->>Agent: Approved

Agent->>APIM: Create Supplier

APIM->>ERP: Execute Action

ERP-->>APIM: Success

APIM-->>Agent: Result

Agent-->>User: Supplier Created
```

### Policy Statement

> AI agents must not perform material business actions without an approved control point.

---

# Sequence Diagram 9
# Enterprise Data Platform Pattern

## Purpose

Illustrates organisation's strategic analytics and data architecture.

## Strategic Components

- Snowflake
- Fabric
- Medallion Architecture
- Power BI
- AI Knowledge Services

```mermaid
sequenceDiagram

participant SourceSystem
participant Integration
participant Bronze
participant Silver
participant Gold
participant PowerBI
participant AI

SourceSystem->>Integration: Source Data

Integration->>Bronze: Raw Data

Bronze->>Silver: Cleanse and Validate

Silver->>Gold: Curate Business Data

Gold->>PowerBI: Reporting Data

Gold->>AI: Semantic Data Access

PowerBI-->>Users: Dashboards

AI-->>Users: Insights
```

---

# Sequence Diagram 10
# Project-Squad Delivery Lifecycle

## Purpose

Illustrates how initiatives move from idea to operational service.

## Governance Flow

```mermaid
sequenceDiagram

participant Sponsor
participant PM
participant Architect
participant ARB
participant Project-Squad
participant Support

Sponsor->>PM: Approved Initiative

PM->>Architect: Architecture Request

Architect->>ARB: Review Solution

ARB-->>Architect: Architecture Approved

Architect->>Project-Squad: Design Package

Project-Squad->>Project-Squad: Build and Test

Project-Squad->>Support: Knowledge Transfer

Support-->>Sponsor: Service Operational
```

---

# Sequence Diagram 11
# End-to-End Project Lifecycle Pattern

## Purpose

Shows the complete the organisation's delivery model from idea through to operational support.

```mermaid
sequenceDiagram

participant Business
participant PM
participant EA
participant ARB
participant Project-Squad
participant DevOps
participant Support

Business->>PM: Business Need

PM->>EA: Initiate Discovery

EA->>ARB: Architecture Review

ARB-->>EA: Approved

EA-->>Project-Squad: Solution Design

Project-Squad->>DevOps: Build Solution

DevOps->>DevOps: CI/CD Pipeline

DevOps-->>Project-Squad: Deploy Solution

Project-Squad->>Support: Operational Handover

Support-->>Business: Service Supported
```

---

# Sequence Diagram 12
# Future Digital Service Pattern

## Purpose

Target-state digital interaction architecture.

## Strategic Components

- Customer Channels
- APIM
- Integration Services
- Business Systems
- Data Platform
- AI Services

```mermaid
sequenceDiagram

participant Citizen
participant Website
participant APIM
participant Integration
participant ERP
participant DataPlatform
participant AI

Citizen->>Website: Submit Request

Website->>APIM: API Request

APIM->>Integration: Process Request

Integration->>ERP: Business Transaction

ERP-->>Integration: Response

Integration->>DataPlatform: Publish Event

DataPlatform->>AI: Update Knowledge Context

Integration-->>APIM: Success

APIM-->>Website: Response

Website-->>Citizen: Outcome
```

---

# Architecture Review Requirement

Every High-Level Design (HLD), Low-Level Design (LLD), Integration Design and Statement of Work should:

- Reference at least one approved sequence pattern.
- Identify any deviations.
- Document architecture exceptions.
- Describe ownership and accountability.
- Describe security controls.
- Describe data governance controls.
- Describe AI governance controls.
- Describe operational support requirements.

Where a solution does not align with an approved reference pattern, an Architecture Review Board exception is required before implementation begins.

---

# Recommended Phase 0 Deliverable

Before launching the Project-Squad delivery programme, the organisation should approve an initial operational version of this Engineering Playbook.

The approved Playbook becomes the governing baseline against which:

- The first Project-Squad project is selected.
- The Project-Squad is mobilised.
- Vendors are engaged.
- Statements of Work are prepared.
- Architecture is reviewed.
- Code is produced.
- AI is used.
- Data is governed.
- Platforms are provisioned.
- Services are transitioned into support.
- Deliverables are accepted.

The objective is not to complete every possible standard before delivery begins.

The objective is to establish the minimum enforceable engineering, architecture, security, AI, data, DevSecOps and operational guardrails required for the Project-Squad and its first project to deliver safely, consistently and accountably.
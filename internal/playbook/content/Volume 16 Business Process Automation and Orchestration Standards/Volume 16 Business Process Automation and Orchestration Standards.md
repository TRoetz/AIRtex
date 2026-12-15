# Volume 16: Business Process Automation and Orchestration Standards

## Document Control

| Field | Value |
|---|---|
| Document ID | BPAO-V16 |
| Document Title | Business Process Automation and Orchestration Standards |
| Version | 1.0 |
| Status | Draft for Consultation |
| Standard Owner | [SET: Business Improvement or Process Management Owner] |
| Architecture Custodian | Enterprise Architecture |
| Technical Custodian | [SET: Automation and Orchestration Platform Owner] |
| Business Sponsor | [SET] |
| Approving Authority | [SET: ARB, Process Governance Forum, or Delegated Authority] |
| Approval Date | [SET] |
| Effective Date | [SET] |
| Next Review Date | Twelve months after the effective date |
| Classification | Internal |
| Applies To | The organisation's staff, contractors, consultants, vendors, managed service providers, project teams, product teams, and operational service teams |
| Related Capability | Business Process Management, Automation, Orchestration, and Digital Service Delivery |

---

# 1. Purpose

## 1.1 Introduction

This standard establishes organisation's governance, architecture, design, engineering, delivery, operational, and information-management requirements for:

- Business process management.
- Business process modelling.
- Process improvement.
- Process standardisation.
- Workflow automation.
- Robotic Process Automation.
- Integration-based automation.
- Business process orchestration.
- Human task orchestration.
- Decision automation.
- AI-assisted workflow.
- AI agent participation.
- Service orchestration.
- Vendor-delivered automation.
- Operational ownership of automated services.

The purpose of this volume is to enable the organisation to progress in a controlled manner from:

```text
Documented Processes
        │
        ▼
Improved Processes
        │
        ▼
Standardised Processes
        │
        ▼
Automated Activities
        │
        ▼
Orchestrated Business Processes
        │
        ▼
Orchestrated Digital Services
```

The intended outcome is a repeatable operating model in which:

- Business processes are business owned.
- Process definitions are authoritative and discoverable.
- Automation implements approved process intent.
- Orchestration coordinates people, systems, decisions, and automations.
- Systems of Record retain authoritative business information.
- Architecture governs platform and integration choices.
- Operational teams support the delivered service.
- Vendors follow the organisation's standards and transfer all required knowledge and artefacts.
- AI-assisted actions remain transparent, controlled, reviewable, and accountable.

---

# 2. Scope

## 2.1 In Scope

This standard applies to:

- Process Manager or Promapp process definitions.
- Halo workflows.
- Nintex workflows.
- Power Automate flows.
- Azure Logic Apps.
- Robotic Process Automation.
- API-based automation.
- event-driven automation.
- business rules.
- decision automation.
- human approval workflows.
- case management.
- low-code applications.
- unattended automation.
- attended automation.
- workflow agents.
- AI agents.
- AI-assisted process decisions.
- integration orchestration.
- business process orchestration.
- cross-service orchestration.
- vendor-developed workflows.
- vendor-managed automation.
- automation used by projects or operational services.

---

## 2.2 Systems Commonly Participating in Processes

Examples include:

- Halo.
- Process Manager or Promapp.
- Nintex.
- Microsoft Power Platform.
- Azure Logic Apps.
- Azure API Management.
- Azure Service Bus.
- Event Grid.
- Microsoft 365.
- Entra ID.
- Authority.
- ArcGIS.
- ERP platforms.
- CRM platforms.
- Finance systems.
- payroll systems.
- HR systems.
- data platforms.
- document and records systems.
- vendor-hosted SaaS solutions.

The inclusion of a technology in this section does not constitute automatic approval for every use case.

Technology selection remains subject to architecture, security, information-management, privacy, vendor, and operational-governance requirements.

---

## 2.3 Out of Scope

The following are outside this standard unless they participate in a governed business process:

- Personal productivity macros.
- individual reminders.
- temporary analytical scripts.
- proof-of-concept code with no operational consumer.
- standalone reporting with no automated action.
- infrastructure automation governed solely as Infrastructure as Code.

A temporary solution becomes in scope when it:

- Processes production information.
- performs an operational action.
- has a real business consumer.
- creates or changes a business record.
- makes or influences a business decision.
- communicates externally.
- runs on a schedule.
- is relied upon for service delivery.

---

# 3. Normative Language

## 3.1 Mandatory Requirements

### Must

A mandatory requirement.

Non-compliance requires an approved exception or waiver.

### Must Not

A mandatory prohibition.

### Should

The normal organisational expectation.

A departure must be documented with its rationale, risk, and owner.

### May

A permitted option.

### Will

A statement of direction from the organisation rather than an obligation on the reader.

---

## 3.2 Requirement Identifiers

Normative requirements should use stable identifiers:

```text
BPAO-NNNN
```

Example:

```text
BPAO-0101
```

Requirement identifiers must be referenced by:

- Architecture assessments.
- solution designs.
- process designs.
- test cases.
- vendor Statements of Work.
- compliance assessments.
- exceptions.
- operational-acceptance records.

---
## 3.3 Business Process Hierarchy

The organisation shall use the following process hierarchy.

```
L0 Value Stream
    ↓
L1 Business Capability
    ↓
L2 End-to-End Business Process
    ↓
L3 Subprocess
    ↓
L4 Activity
    ↓
L5 Task or Work Instruction
```

Automation and orchestration shall be linked to these levels but shall not be treated as lower decomposition levels.

```
Governed Business Hierarchy
        │
        ├── Automation View
        │       ├── Human Task
        │       ├── User Task
        │       ├── Service Task
        │       ├── Business Rule
        │       ├── RPA Task
        │       └── Integration Call
        │
        └── Orchestration View
                ├── End-to-End Process
                ├── Cross-System Coordination
                ├── Cross-Team Collaboration
                └── Cross-Process Service Journey
```

### Level 1: Business Capability

A Business Capability describes what the organisation must be able to do, independent of organisational structure, process design, or technology implementation.

Examples:

Customer Management.
Asset Management.
Procurement Management.
Financial Management.
Regulatory Case Management.
Workforce Management.
Geospatial Information Management.
Minimum Artefacts
capability name and identifier.
capability description.
accountable Business Service Owner.
capability maturity.
strategic importance.
supporting processes.
supporting information.
supporting applications.
known gaps and dependencies.
Governance

Business capabilities shall be governed through the organisation’s enterprise capability model and architecture governance.

### Level 2: End-to-End Business Process

An L2 process delivers a recognisable business outcome from a defined trigger to a defined result.

Examples:

* Manage Customer Request.
* Process Building Consent.
* Procure Goods or Services.
* Recruit Employee.
* Manage Asset Maintenance.
* Minimum Artefacts
* process identifier.
* process name.
* purpose and outcome.
* trigger and completion condition.
* Process Owner.
* participants.
* customers.
* inputs and outputs.
* key controls.
* subprocesses.
* systems and information used.
* performance measures.
* current-state status.
* future-state status.
* linked automation records.
* Governance

The Process Owner shall approve the L2 process scope, future state, controls, measures, and automation outcomes.

### Level 3: Subprocess

An L3 subprocess represents a major stage within an end-to-end process.

```
Manage Customer Request
    ├── Receive Request
    ├── Assess Request
    ├── Approve Response
    ├── Fulfil Request
    └── Close Request
```
* Minimum Artefacts
* parent process.
* subprocess owner or accountable role.
* entry and exit conditions.
* activities.
* participants.
* business rules.
* exceptions.
* handoffs.
* systems.
* data.
* measures.

### Level 4: Activity

An L4 activity represents a meaningful business action performed by a person, team, application, or automation.

Examples:

* validate a request.
* assess eligibility.
* obtain manager approval.
* create a work order.
* update the property record.
* notify the customer.

Activities are the primary level for identifying:

* automation opportunities.
* user tasks.
* service tasks.
* business-rule tasks.
* manual controls.
* integrations.
* handoffs.
* process bottlenecks.

### Level 5: Task or Work Instruction

An L5 task describes the detailed action required to perform an activity.

Examples:

* enter the property identifier.
* verify the applicant details.
* select the request category.
* upload supporting evidence.
* record the decision reason.

L5 work instructions may be maintained outside the primary end-to-end diagram where detailed instructions would make the process model unreadable.

A task shall not be decomposed indefinitely in BPMN. Detailed user instructions shall normally be maintained as linked procedures, guidance, checklists, or application documentation.

## 3.4 Automation Hierarchy

The automation view shall use the following structure:

```
Business Process
    ↓
Business Activity
    ↓
Automation Opportunity
    ↓
Automation Use Case
    ↓
Automation Component
    ↓
Execution Logic
    ↓
Runtime Instance
```

### 3.4.1 Automation Opportunity

An activity identified as potentially suitable for automation.

The opportunity record shall describe:

* current problem.
* business impact.
* volume.
* frequency.
* effort.
* expected benefit.
* process stability.
* exception rate.
* systems involved.
* data sensitivity.
* risk if automation fails.
* expected lifespan.
* strategic alignment.
* Process Owner.

### 3.4.2 Automation Use Case

An approved description of what the automation will perform.

Example:
```
When a complete service request is received:
1. Validate the property identifier.
2. Validate the request category.
3. Create the appropriate work item.
4. Route the item to the responsible queue.
5. Notify the requester.
```

### 3.4.3 Automation Component

A deployable or configurable component that executes one or more automation steps.

Examples:

* Power Automate cloud flow.
* Nintex workflow.
* Halo workflow action.
* Azure Logic App.
* RPA bot.
* API operation.
* scheduled function.
* event handler.
* decision service.
* AI-assisted classification component.

### 3.4.4 Execution Logic

Execution logic includes:

* triggers.
* conditions.
* rules.
* transformations.
* retries.
* timeouts.
* exception paths.
* compensating actions.
* escalation rules.
* manual fallback.
* completion logic.

Example:

```
IF application status = "Complete"
AND property identifier = "Valid"
THEN create assessment work item
ELSE route to information-required queue
```

## 3.5 Process Orchestration Hierarchy

Process orchestration shall coordinate the participants and components required to complete an end-to-end process.
```
Business Outcome
    ↓
Orchestrated Process
    ├── Human Tasks
    ├── User Tasks
    ├── Approval Tasks
    ├── Business Rules
    ├── System Tasks
    ├── API Calls
    ├── Events
    ├── Notifications
    ├── Timers
    ├── Exception Paths
    └── Compensating Actions
```

# 4. Foundational Governance Principles

## 4.1 Business Ownership

### BPAO-0101

Every business process must have a named Process Owner.

Automation does not replace process ownership.

---

## 4.2 Process Before Automation

### BPAO-0102

No production automation may be implemented without an approved business process definition.

The definition must be proportionate to the risk and complexity of the automation.

---

## 4.3 Improve Before Automating

### BPAO-0103

A process must be assessed for simplification, removal of duplication, elimination of unnecessary approvals, and standardisation before automation is approved.

Automation must not preserve a demonstrably defective process solely because the current process already exists.

---

## 4.4 Process Definition as the Business Source of Truth

### BPAO-0104

The approved process-management platform is the authoritative source for the organisation's business-process definitions at Levels 2 through 5.

The process model must describe business intent independently from the detailed implementation of a specific automation platform.

---

## 4.5 Orchestration Is Not the System of Record

### BPAO-0105

An orchestration engine coordinates work.

An orchestration engine must not become an undocumented System of Record.

Business records must remain in approved Systems of Record unless an approved architecture decision establishes otherwise.

---

## 4.6 Human Accountability

### BPAO-0106

Human accountability must remain identifiable for:

- Process outcomes.
- process decisions.
- approval decisions.
- automated actions.
- exceptions.
- AI-assisted recommendations.
- AI agent actions.
- operational incidents.

---

## 4.7 API and Event First

### BPAO-0107

Where an approved API or event interface exists, automation must use the approved interface rather than:

- Direct database access.
- user-interface simulation.
- screen scraping.
- unmanaged file exchange.
- shared credentials.

RPA may be used when a stable and supported system interface is unavailable and the design has been approved.

---

## 4.8 Observable by Default

### BPAO-0108

Every production automation and orchestration must provide sufficient telemetry to determine:

- What started it.
- Which process instance executed.
- What steps completed.
- What failed.
- What was retried.
- What decision was made.
- What human approval was provided.
- What systems were changed.
- What business outcome resulted.

---

## 4.9 Operational Ownership

### BPAO-0109

A production automation must have a designated Service Owner, Technical Owner, and Support Team before production deployment.

---

## 4.10 Vendor Independence

### BPAO-0110

The organisation must be able to operate, support, modify, test, deploy, recover, and retire vendor-delivered automation without undocumented vendor knowledge.

---

# 5. Business Process Hierarchy

## 5.1 Purpose

The Business Process Hierarchy provides a consistent model for decomposing the organisation's strategy, services, processes, activities, and execution logic.

The hierarchy establishes traceability from enterprise outcomes to individual automated actions.

---

## 5.2 Level 0: Enterprise Value Stream

### Definition

A Value Stream describes how the organisation's creates value or delivers a significant outcome.

### Typical Owner

Executive Leadership or delegated strategic authority.

### Examples

- Deliver Community Outcomes.
- Deliver Infrastructure.
- Engage Communities.
- Enable the Workforce.
- Manage Organisation Operations.

### Required Artefacts

- Value Stream identifier.
- value proposition.
- strategic outcome.
- accountable owner.
- contributing capabilities.
- performance measures.

---

## 5.3 Level 1: Business Capability

### Definition

A Business Capability describes what the organisation must be able to do.

A capability does not describe a particular organisational structure or technology implementation.

### Typical Owner

Business Service Owner or Capability Owner.

### Examples

- Customer Management.
- Asset Management.
- Procurement.
- Finance.
- Regulatory Services.
- Workforce Management.
- Information Management.

### Required Artefacts

- Capability identifier.
- capability description.
- owner.
- maturity.
- supporting services.
- supporting processes.
- supporting applications.
- strategic roadmap.

---

## 5.4 Level 2: Business Process

### Definition

A Business Process describes an end-to-end sequence of business behaviour that produces a defined business outcome.

### Typical Owner

Process Owner.

### Examples

- Manage Customer Request.
- Procure Goods and Services.
- Recruit Employee.
- Process Building Consent.
- Resolve Customer Complaint.

### Required Artefacts

- Process identifier.
- process name.
- Process Owner.
- Business Service Owner.
- trigger.
- outcome.
- inputs.
- outputs.
- participants.
- controls.
- regulatory obligations.
- key performance indicators.
- current-state process.
- future-state process.

---

## 5.5 Level 3: Subprocess

### Definition

A Subprocess is a major stage or reusable segment of an end-to-end process.

### Examples

- Receive Request.
- Assess Request.
- Approve Request.
- Fulfil Request.
- Close Request.

### Required Artefacts

- Subprocess identifier.
- parent process.
- owner.
- entry criteria.
- exit criteria.
- inputs.
- outputs.
- dependencies.
- exceptions.

---

## 5.6 Level 4: Activity

### Definition

An Activity is a meaningful business action within a process or subprocess.

### Examples

- Validate Request.
- Perform Manager Approval.
- Create Work Order.
- Assess Application Completeness.
- Confirm Property Details.

### Required Artefacts

- Activity identifier.
- responsible role.
- business rule.
- input.
- output.
- control.
- time expectation.
- automation suitability.

---

## 5.7 Level 5: Task or Work Instruction

### Definition

A Task is a specific human or system execution step.

### Examples

- Enter Property ID.
- Upload Attachment.
- Select Request Category.
- Review Supporting Evidence.
- Click Submit.

### Required Artefacts

- Task identifier.
- responsible party.
- procedure.
- system used.
- required information.
- validation.
- evidence of completion.
- exception route.

---

## 5.8 Level 6: Automation Component

### Definition

An Automation Component performs a defined machine-executed action.

### Examples

- API call.
- Power Automate flow.
- Logic App.
- Halo workflow action.
- Nintex action.
- RPA bot.
- business rule.
- event handler.
- AI classification task.

### Required Artefacts

- Automation identifier.
- related task or activity.
- technical owner.
- source code or configuration.
- inputs.
- outputs.
- trigger.
- permissions.
- error handling.
- monitoring.
- test evidence.
- operational runbook.

---

## 5.9 Level 7: Process Orchestration

### Definition

Process Orchestration coordinates multiple:

- Human tasks.
- system tasks.
- approvals.
- business decisions.
- automations.
- integrations.
- timers.
- exceptions.
- escalations.

### Examples

- Employee Onboarding.
- Procurement Approval.
- Building Consent Assessment.
- Customer Complaint Lifecycle.
- Contractor Onboarding.

### Required Artefacts

- Orchestration identifier.
- parent business process.
- orchestration owner.
- process-instance identifier.
- state model.
- human-task model.
- service-task model.
- decision model.
- integration contracts.
- compensation model.
- timeout and escalation.
- monitoring.
- support model.

---

## 5.10 Level 8: Business Service Orchestration

### Definition

Business Service Orchestration coordinates multiple business processes and platform services to deliver an end-to-end organisational service.

### Example

```text
Property Development Lifecycle
        │
        ├── Consent Management
        ├── Address Creation
        ├── GIS Update
        ├── Property Creation
        ├── Rating Update
        ├── Asset Registration
        └── Utility Notification
```

### Required Artefacts

- Business service identifier.
- Business Service Owner.
- contributing processes.
- contributing Process Owners.
- service-level objectives.
- shared data.
- Systems of Record.
- orchestration boundaries.
- cross-process compensation.
- end-to-end monitoring.
- service-continuity model.
- benefit and outcome measures.

---

# 6. Separation of Concerns

## 6.1 Business Architecture

Business Architecture defines:

- Why the organisation's exists.
- What value the organisation's creates.
- What capabilities the organisation requires.
- Which services the organisation provides.
- How capabilities relate to strategic outcomes.

Business Architecture primarily governs Levels 0 and 1.

---

## 6.2 Process Management

Process Management defines:

- How business outcomes are produced.
- Who owns each process.
- What work is performed.
- What controls apply.
- What performance is expected.
- How processes are improved.

Process Management primarily governs Levels 2 through 5.

---

## 6.3 Process Automation

Process Automation defines:

- Which tasks machines execute.
- What triggers execution.
- What rules apply.
- What systems are invoked.
- What evidence is produced.
- What happens when execution fails.

Process Automation primarily governs Level 6.

---

## 6.4 Business Process Orchestration

Business Process Orchestration defines:

- The sequence of work.
- coordination of human and system activities.
- process state.
- long-running transactions.
- approvals.
- exceptions.
- timeouts.
- escalation.
- compensation.
- end-to-end visibility.

Business Process Orchestration primarily governs Level 7.

---

## 6.5 Business Service Orchestration

Business Service Orchestration coordinates multiple business processes and systems to deliver a complete service outcome.

Business Service Orchestration primarily governs Level 8.

---

# 7. Governance Model

## 7.1 Governance Layers

```text
Executive Governance
        │
        ▼
Business Service and Capability Governance
        │
        ▼
Business Process Governance
        │
        ▼
Automation and Orchestration Governance
        │
        ▼
Technical Platform Governance
        │
        ▼
Operational Governance
```

---

## 7.2 Executive Governance

Executive governance is responsible for:

- Strategic outcomes.
- Value Streams.
- service priorities.
- investment.
- funding.
- risk appetite.
- customer and community outcomes.

Executive governance owns Level 0 Value Streams.

---

## 7.3 Business Service and Capability Governance

Business Service Owners and Capability Owners are responsible for:

- Business Capabilities.
- service design.
- service outcomes.
- regulatory obligations.
- service performance.
- benefits.
- service roadmap.
- investment priorities.

This layer primarily governs Level 1 capabilities and Level 8 services.

---

## 7.4 Process Governance

Process Owners are responsible for:

- Current-state process.
- future-state process.
- process performance.
- process controls.
- process compliance.
- improvement.
- approval of automation opportunities.
- acceptance of future-state implementation.

Process Owners govern Levels 2 through 5.

---

## 7.5 Automation and Orchestration Governance

The designated Automation Governance Forum is responsible for:

- Automation assessment.
- prioritisation.
- architecture triage.
- risk classification.
- platform selection.
- duplication prevention.
- approval requirements.
- reuse decisions.
- exception escalation.
- benefits review.
- retirement decisions.

Suggested representation includes:

- Business Improvement.
- Enterprise Architecture.
- Automation Platform Owners.
- Integration.
- Security.
- Privacy.
- Information Management.
- Data Governance.
- Operational Support.
- AI expertise when required.

---

## 7.6 Technical Platform Governance

Technical Platform Owners are responsible for:

- Platform standards.
- technical patterns.
- platform security.
- platform capacity.
- licences.
- environments.
- release controls.
- monitoring.
- recovery.
- product lifecycle.
- vendor support.
- technical roadmap.

Platforms may include:

- Process Manager or Promapp.
- Halo.
- Nintex.
- Power Platform.
- Azure Logic Apps.
- RPA platforms.
- integration platforms.
- AI platforms.

---

## 7.7 Operational Governance

Operational governance is responsible for:

- Service ownership.
- support.
- incident management.
- problem management.
- service levels.
- monitoring.
- continuity.
- access reviews.
- operational risks.
- service improvement.
- automation retirement.

---

# 8. Core Roles and Responsibilities

## 8.1 Executive Sponsor

Accountable for:

- Strategic sponsorship.
- funding.
- executive escalation.
- organisational outcomes.
- material risk acceptance.

---

## 8.2 Business Service Owner

Accountable for:

- End-to-end service outcomes.
- service funding.
- service performance.
- operational ownership.
- service acceptance.
- cross-process alignment.

---

## 8.3 Capability Owner

Accountable for:

- Capability outcomes.
- capability maturity.
- capability roadmap.
- alignment of services and processes.

---

## 8.4 Process Owner

Accountable for:

- Process design.
- process performance.
- process compliance.
- future-state approval.
- process controls.
- approval of automation opportunities.
- process metrics.

A Process Owner remains accountable after automation is implemented.

---

## 8.5 Product Owner

Responsible for:

- Backlog.
- prioritisation.
- requirements.
- acceptance criteria.
- user outcomes.
- delivery sequencing.

---

## 8.6 Business Analyst or Process Analyst

Responsible for:

- Process discovery.
- process decomposition.
- current-state analysis.
- future-state design.
- requirements.
- business rules.
- exception analysis.
- benefits analysis.
- traceability.

---

## 8.7 Enterprise Architect

Responsible for:

- Target-state alignment.
- business and technology separation.
- platform rationalisation.
- orchestration architecture.
- cross-domain dependencies.
- Architecture Decision Records.
- architecture review.

---

## 8.8 Automation Architect or Technical Lead

Responsible for:

- Automation design.
- platform pattern selection.
- technical quality.
- reusable components.
- technical dependencies.
- non-functional requirements.
- implementation conformance.

---

## 8.9 Integration Engineer

Responsible for:

- APIs.
- events.
- messaging.
- integration contracts.
- retries.
- idempotency.
- correlation.
- error handling.
- integration monitoring.

---

## 8.10 Automation Engineer

Responsible for:

- Flow or workflow implementation.
- source control.
- configuration.
- testing.
- technical documentation.
- deployment evidence.
- operational support documentation.

---

## 8.11 Security Representative

Responsible for:

- Security assessment.
- authentication.
- authorisation.
- privileged access.
- secrets.
- threat assessment.
- vulnerability management.
- security monitoring.

---

## 8.12 Information Management Representative

Responsible for:

- Recordkeeping.
- retention.
- disposal.
- information classification.
- evidence requirements.
- official-record treatment.
- legal-hold requirements.

---

## 8.13 Privacy Representative

Responsible for:

- Privacy assessment.
- personal-information use.
- data minimisation.
- transparency.
- retention.
- automated-decision implications.
- privacy risk.

---

## 8.14 Test Lead

Responsible for:

- Test strategy.
- test planning.
- automation testing.
- orchestration-path testing.
- exception testing.
- evidence.
- defect management.
- test closure.

---

## 8.15 Operational Support Representative

Responsible for:

- Operational readiness.
- monitoring review.
- runbook review.
- support acceptance.
- recovery testing.
- escalation model.
- knowledge transfer.

---

## 8.16 AI Specialist

Required when AI participates in:

- Process decisions.
- classification.
- prioritisation.
- content generation.
- agent actions.
- recommendations.
- exception handling.

The AI Specialist is responsible for:

- AI design.
- evaluation.
- model governance.
- prompt governance.
- agent boundaries.
- monitoring.
- human approval controls.
- failure and disablement procedures.

---

# 9. Authoritative Artefacts and Systems of Record

## 9.1 Business Process Definitions

The approved Process Manager or Promapp repository is the preferred authoritative source for:

- Level 2 Business Processes.
- Level 3 Subprocesses.
- Level 4 Activities.
- Level 5 Tasks and work instructions.
- Process Owners.
- review dates.
- approved current and future-state definitions.

---

## 9.2 Architecture Repository

The architecture repository is authoritative for:

- Architecture diagrams.
- target-state architecture.
- system context.
- platform decisions.
- ADRs.
- architecture exceptions.
- integration patterns.

---

## 9.3 Automation Repository

The approved engineering repository is authoritative for:

- Source code.
- workflow definitions.
- exported solution packages.
- configuration definitions.
- deployment pipelines.
- Infrastructure as Code.
- tests.
- version history.

An automation platform alone must not be the only source of the production implementation where export and source control are supported.

---

## 9.4 Automation Register

The Automation Register is authoritative for the inventory of production automations.

---

## 9.5 Orchestration Register

The Orchestration Register is authoritative for:

- Process orchestrations.
- service orchestrations.
- orchestration owners.
- platforms.
- process references.
- participating systems.
- process versions.
- operational status.
- lifecycle.

---

## 9.6 Business Records

Business information remains within approved Systems of Record.

Examples may include:

- Authority.
- GIS.
- ERP.
- CRM.
- finance.
- payroll.
- HR.
- records-management platforms.

---

# 10. Process Modelling Standards

## 10.1 Current-State Model

A current-state process model must document:

- Trigger.
- outcome.
- roles.
- activities.
- systems.
- information.
- hand-offs.
- delays.
- controls.
- exceptions.
- known issues.
- current measures.

---

## 10.2 Future-State Model

A future-state model must document:

- Intended outcome.
- simplified process.
- removed activities.
- changed roles.
- automated activities.
- human decisions.
- system decisions.
- integration points.
- exception paths.
- performance measures.
- operational ownership.

---

## 10.3 Process Identifier

Every governed process must have a stable identifier.

Recommended format:

```text
PROC-<Domain>-<Sequence>
```

Example:

```text
PROC-CUST-001
```

---

## 10.4 Process Metadata

Every process must identify:

- Process ID.
- process name.
- Value Stream.
- Business Capability.
- Business Service.
- Process Owner.
- Business Service Owner.
- trigger.
- outcome.
- inputs.
- outputs.
- customers or beneficiaries.
- roles.
- Systems of Record.
- information classification.
- regulatory obligations.
- process measures.
- review date.
- lifecycle status.
- automation status.
- orchestration status.

---

## 10.5 Modelling Depth

The modelling depth must be proportionate to:

- Business risk.
- regulatory impact.
- process complexity.
- number of systems.
- number of hand-offs.
- volume.
- exception rate.
- automation complexity.
- AI involvement.
- external stakeholder impact.

---

# 11. BPMN Mapping Standard

## 11.1 BPMN Purpose

BPMN is used for detailed behavioural and execution modelling.

BPMN should describe:

- Events.
- tasks.
- sequence.
- decisions.
- participants.
- hand-offs.
- messages.
- exceptions.
- timers.
- compensating actions.

---

## 11.2 BPMN Mapping

| Process Level | Recommended BPMN Representation |
|---|---|
| L0 Value Stream | Outside BPMN scope |
| L1 Business Capability | Outside BPMN scope |
| L2 Business Process | BPMN Process |
| L3 Subprocess | BPMN Subprocess |
| L4 Activity | Task or Subprocess |
| L5 Human Task | User Task or Manual Task |
| L5 Decision | Business Rule Task or Gateway |
| L6 System Automation | Service Task or Script Task |
| L6 Integration | Service Task, Send Task, or Receive Task |
| L6 AI Task | Service Task with AI governance metadata |
| L7 Process Orchestration | Executable Process or Collaboration |
| L8 Service Orchestration | Collaboration across multiple processes and participants |

---

## 11.3 BPMN Mandatory Elements

An executable orchestration model must show:

- Start event.
- end states.
- participants.
- human tasks.
- system tasks.
- decisions.
- timers.
- messages.
- exception paths.
- timeout paths.
- escalation.
- compensation where required.
- correlation.

Happy-path-only models are not sufficient for production orchestration.

---

# 12. ArchiMate Mapping Standard

## 12.1 Purpose

ArchiMate connects strategy, capability, business process, application, information, and technology architecture.

---

## 12.2 ArchiMate Mapping

| Process Level | Primary ArchiMate Element |
|---|---|
| L0 Value Stream | Value Stream |
| L1 Business Capability | Capability |
| L2 Business Process | Business Process |
| L3 Subprocess | Nested Business Process |
| L4 Activity | Business Process, Business Function, or Business Interaction |
| L5 Task | Business Behaviour element at appropriate decomposition |
| L6 Automation | Application Function, Application Process, or Application Service |
| L7 Process Orchestration | Application Process supported by Application Services |
| L8 Business Service Orchestration | Business Service realised by Business Processes and Application Services |

---

## 12.3 Required Traceability

Architecture models should support traceability:

```text
Strategic Outcome
      │
      ▼
Value Stream
      │
      ▼
Business Capability
      │
      ▼
Business Service
      │
      ▼
Business Process
      │
      ▼
Application Service
      │
      ▼
Application Component
      │
      ▼
Technology Service
```

---

# 13. Automation Opportunity Assessment

## 13.1 Purpose

Not every process or activity should be automated.

Automation must be selected because it improves the process outcome, not because a tool is available.

---

## 13.2 Assessment Criteria

Each automation opportunity must assess:

- Business value.
- process stability.
- transaction volume.
- repetition.
- rule clarity.
- exception rate.
- information quality.
- integration availability.
- security risk.
- privacy risk.
- records implications.
- operational complexity.
- maintenance cost.
- vendor dependency.
- expected lifecycle.
- AI suitability.
- human impact.

---

## 13.3 Suitable Automation Candidates

Suitable candidates normally exhibit:

- Stable inputs.
- defined outputs.
- repeatable decisions.
- low ambiguity.
- reliable source data.
- clear exception handling.
- sufficient transaction volume.
- measurable benefits.

---

## 13.4 Unsuitable Automation Candidates

Automation should not proceed where:

- The process is not understood.
- ownership is absent.
- rules are disputed.
- source information is unreliable.
- exceptions dominate.
- unlawful or unfair automated decisions could result.
- the expected lifecycle is shorter than the implementation effort.
- automation would merely conceal process failure.
- no support owner exists.
- benefits cannot be measured.

---

# 14. Automation Classification

## 14.1 Task Automation

Automates a discrete task.

Example:

```text
Validate Property Identifier
```

---

## 14.2 Workflow Automation

Automates a bounded sequence within one business area or system.

Example:

```text
Route an approved service request to an assessment queue
```

---

## 14.3 Integration Automation

Moves or transforms information between systems.

Example:

```text
Create an Authority record through an approved API
```

---

## 14.4 Robotic Process Automation

Automates user-interface interaction where no supported machine interface exists.

Example:

```text
Enter approved information into a legacy application
```

---

## 14.5 Decision Automation

Applies approved business rules to determine an outcome.

Example:

```text
If all mandatory evidence is present, route to assessment
```

Material decisions require explicit human-accountability and appeal or review controls.

---

## 14.6 AI-Assisted Automation

Uses an AI service to:

- classify.
- summarise.
- recommend.
- extract.
- prioritise.
- generate content.

AI-assisted outputs must not be treated as authoritative without required validation.

---

## 14.7 Agentic Automation

Allows an AI agent to invoke approved tools or perform actions.

Agentic automation requires:

- Named owner.
- approved actions.
- least-privileged identity.
- defined authority boundary.
- human approval points.
- complete audit trail.
- evaluation.
- disablement.
- fallback.
- incident response.

---

# 15. Platform Selection Standard

## 15.1 Selection Principles

Platform selection must consider:

- Process complexity.
- duration.
- volume.
- human-task requirements.
- integration requirements.
- state persistence.
- exception management.
- business ownership.
- development skills.
- operational support.
- licensing.
- security.
- auditability.
- recovery.
- target-state alignment.

---

## 15.2 Process Manager or Promapp

Use as the authoritative business-process definition platform for:

- Approved process models.
- process ownership.
- process documentation.
- review cycles.
- current and future-state process definitions.

Process Manager must not be treated as an execution engine unless a formally approved capability is established.

---

## 15.3 Halo Workflow

Use for automation closely coupled to:

- IT service management.
- service requests.
- IT incidents.
- IT approvals.
- IT operational activities.

Halo must not automatically become the orchestrator of unrelated enterprise business services solely because a workflow capability exists.

---

## 15.4 Nintex or BPM Platform

Use for:

- Human-centric workflow.
- long-running business processes.
- forms and approvals.
- cross-team business orchestration.
- process state management.

Enterprise adoption requires an approved architecture and operating model.

---

## 15.5 Power Automate

Use for:

- Microsoft 365 automation.
- individual or team productivity workflows.
- approvals.
- notifications.
- bounded business automations.
- supported connectors.

Business-critical flows require enterprise ownership, managed environments, solution packaging, support, monitoring, and deployment governance.

---

## 15.6 Azure Logic Apps

Use for:

- System integration.
- enterprise workflow.
- event-driven processing.
- scheduled integration.
- managed connectors.
- technically governed orchestration.

Logic Apps must align with Integration and DevSecOps standards.

---

## 15.7 Robotic Process Automation

Use only when:

- A supported API or integration is unavailable.
- the user interface is stable enough for automation.
- exception handling is viable.
- credentials can be governed.
- operational ownership exists.
- the automation has an approved retirement or replacement strategy.

---

## 15.8 APIs and Events

Use APIs and events for:

- Stable machine-to-machine interaction.
- reusable business services.
- decoupled notification.
- scalable integration.
- governed contracts.

---

## 15.9 AI Agents

Use AI agents only where:

- The business purpose is approved.
- actions are explicitly bounded.
- source information is governed.
- identities are least privileged.
- human approval is used for material actions.
- activities are logged.
- outputs are evaluated.
- fallback exists.

---

# 16. Reference Architecture

```text
Enterprise Strategy
        │
        ▼
Value Streams
        │
        ▼
Business Capabilities
        │
        ▼
Business Services
        │
        ▼
Process Manager / Promapp
Authoritative Process Definitions
        │
        ▼
Approved Future-State Process
        │
        ▼
Business Process Orchestration
Nintex, BPM Platform, or Approved Engine
        │
        ├── Human Tasks
        ├── Approvals
        ├── Business Rules
        ├── Timers
        ├── Exceptions
        ├── Escalations
        ├── AI Tasks
        └── Integration Calls
        │
        ▼
Automation and Integration Layer
        │
        ├── Power Automate
        ├── Logic Apps
        ├── Halo Actions
        ├── RPA
        ├── APIs
        ├── Events
        └── AI Agents
        │
        ▼
Systems of Record and Engagement
        │
        ├── Authority
        ├── GIS
        ├── ERP
        ├── CRM
        ├── M365
        ├── Finance
        ├── Payroll
        └── Data Platform
```

---

# 17. Orchestration Design Standard

## 17.1 Orchestration as Process State

Each orchestration must maintain an explicit process-instance state.

Example:

```text
Received
Validated
Awaiting Approval
Approved
In Fulfilment
Awaiting External Party
Completed
Cancelled
Failed
Compensating
```

---

## 17.2 Correlation Identifier

Every orchestration instance must have a unique correlation identifier.

The identifier must appear in:

- Orchestration logs.
- integration logs.
- downstream-system calls.
- approval records.
- incidents.
- operational dashboards.

---

## 17.3 Long-Running Processes

Long-running processes must define:

- Process state.
- waiting conditions.
- timers.
- expiry.
- reminders.
- escalation.
- cancellation.
- compensation.
- restart.
- version-change behaviour.
- archival.

---

## 17.4 Human Tasks

Human tasks must identify:

- Role.
- assignee rule.
- due date.
- delegation.
- escalation.
- information presented.
- decision options.
- evidence captured.
- accessibility requirements.
- reassignment when staff leave.

---

## 17.5 System Tasks

System tasks must identify:

- Service called.
- interface contract.
- identity.
- authorisation.
- timeout.
- retry.
- idempotency.
- error handling.
- monitoring.
- support owner.

---

## 17.6 Approval Tasks

Approval tasks must capture:

- Approver identity.
- authority.
- decision.
- date and time.
- evidence considered.
- comments.
- conditions.
- delegation.
- expiration.
- escalation.

Approval must not be inferred solely from the absence of a response unless the business rule explicitly allows deemed approval and has been formally approved.

---

## 17.7 Business Rules

Business rules must:

- Have a stable identifier.
- have a Business Owner.
- have an effective date.
- be version controlled.
- be testable.
- be traceable to policy or requirement.
- record decision outcomes.
- support controlled change.

---

## 17.8 Compensation and Rollback

The design must define what happens when an end-to-end business transaction partially completes.

Example:

```text
Employee Created
      │
      ▼
Account Created
      │
      ▼
Laptop Provisioning Fails
      │
      ├── Retry Provisioning
      ├── Assign Manual Action
      ├── Continue with Approved Exception
      └── Reverse Earlier Actions
```

Compensation must reflect business meaning rather than relying only on technical rollback.

---

# 18. Integration Standards

Each automation or orchestration integration must define:

- Source.
- destination.
- business purpose.
- Data Owner.
- Service Owner.
- contract.
- schema.
- authentication.
- authorisation.
- retry.
- idempotency.
- timeout.
- error handling.
- dead-letter handling.
- correlation.
- monitoring.
- support.

Direct database access requires architecture approval and documented risk acceptance.

---

# 19. Information and Data Governance

## 19.1 Information Ownership

Every process must identify the owner of information created, consumed, changed, or deleted.

---

## 19.2 Systems of Record

The process model must identify which system is authoritative for each material business record.

An orchestration engine must not become the de facto System of Record because downstream write-back is incomplete.

---

## 19.3 Information Classification

Every automation must identify:

- Information classification.
- personal information.
- sensitive information.
- records requirements.
- retention.
- deletion.
- legal hold.
- external disclosure.
- AI use.

---

## 19.4 Records

The process design must identify which events constitute official records.

Examples include:

- Applications.
- approvals.
- decisions.
- notices.
- commitments.
- consent.
- exceptions.
- completed transactions.
- rejected requests.
- correspondence.

---

## 19.5 Audit Evidence

Audit evidence must be retained in an approved repository and linked to:

- Process instance.
- business record.
- decision.
- approval.
- orchestration version.
- automation version.
- user or service identity.

---

# 20. Security and Privacy

## 20.1 Identity

Production automations must use:

- Managed Identity.
- workload identity.
- approved service identity.
- OAuth.
- certificate-based authentication.

Shared user identities and embedded credentials are prohibited.

---

## 20.2 Least Privilege

Automation identities must only have the access required to perform the approved task.

---

## 20.3 Secrets

Secrets must not be stored in:

- Workflow definitions.
- scripts.
- source code.
- process documentation.
- logs.
- emails.
- unmanaged configuration.

---

## 20.4 Personal Information

Automations processing personal information must define:

- Purpose.
- minimum required data.
- access.
- retention.
- transparency.
- correction.
- disclosure.
- deletion.
- incident handling.

---

## 20.5 Automated Decisions

A material automated decision must identify:

- Decision Owner.
- rule or model.
- evidence used.
- review route.
- appeal or correction route.
- audit record.
- human intervention conditions.

---

# 21. AI Governance

## 21.1 AI Use Declaration

Every automation must declare whether AI is used.

---

## 21.2 AI Task Types

AI may participate in:

- Classification.
- extraction.
- summarisation.
- recommendation.
- routing.
- content generation.
- anomaly detection.
- conversational assistance.
- agent action.

---

## 21.3 Human Approval

AI must not independently execute a material action affecting:

- Legal rights.
- regulatory outcomes.
- payments.
- employment.
- access.
- public safety.
- sensitive information.
- irreversible transactions.

unless the use has specific approval, evidence, assurance, and accountable authority.

---

## 21.4 Prompt and Agent Governance

Prompts and agents must be:

- Registered.
- owned.
- version controlled.
- tested.
- monitored.
- linked to approved data sources.
- assigned an information classification.
- supported by disablement and fallback procedures.

---

## 21.5 AI Failure Modes

The design must address:

- Hallucination.
- incorrect classification.
- missing grounding.
- unavailable model.
- prompt injection.
- unauthorised tool use.
- inappropriate content.
- stale source information.
- cost limit.
- agent loop.
- partial action completion.

---

# 22. Automation and Orchestration Registers

## 22.1 Automation Register

Each production automation must record:

- Automation ID.
- name.
- description.
- automation type.
- related Process ID.
- related Task or Activity ID.
- Process Owner.
- Service Owner.
- Technical Owner.
- platform.
- environment.
- trigger.
- Systems of Record.
- identity.
- information classification.
- AI usage.
- criticality.
- frequency.
- dependencies.
- repository.
- deployment pipeline.
- monitoring.
- runbook.
- last review.
- lifecycle status.
- retirement date.

---

## 22.2 Orchestration Register

Each production orchestration must record:

- Orchestration ID.
- process or service.
- orchestration owner.
- Process Owner.
- Service Owner.
- platform.
- process model version.
- technical version.
- participant systems.
- human tasks.
- system tasks.
- decisions.
- AI tasks.
- integration contracts.
- service objective.
- process-instance retention.
- monitoring dashboard.
- recovery process.
- support team.
- lifecycle status.

---

## 22.3 Business Rule Register

Each material business rule should record:

- Rule ID.
- name.
- Process Owner.
- policy or requirement source.
- rule expression.
- input.
- output.
- effective date.
- expiry.
- version.
- system implementation.
- test reference.
- decision evidence.
- last review.

---

# 23. Delivery Lifecycle

## 23.1 Stage 1: Intake

Required outputs:

- Business problem.
- business outcome.
- Process Owner.
- Service Owner.
- initial process reference.
- proposed benefit.
- risk classification.

---

## 23.2 Stage 2: Discovery

Required outputs:

- Current-state process.
- process measures.
- pain points.
- root causes.
- stakeholder impacts.
- information flows.
- Systems of Record.
- automation opportunities.
- non-automation improvements.

---

## 23.3 Stage 3: Future-State Design

Required outputs:

- Approved future-state process.
- role changes.
- activities removed.
- automation boundaries.
- human decisions.
- exception paths.
- target measures.
- operational model.

---

## 23.4 Stage 4: Architecture and Assessment

Required outputs:

- Automation assessment.
- platform decision.
- architecture design.
- integration design.
- security review.
- privacy review.
- information-management review.
- AI review.
- ADRs.
- estimated cost.
- delivery approach.

---

## 23.5 Stage 5: Build

Required outputs:

- Source code or controlled configuration.
- automated tests.
- deployment pipeline.
- technical documentation.
- process-linkage metadata.
- monitoring configuration.
- draft runbook.

---

## 23.6 Stage 6: Test

Required test categories include:

- Functional.
- business-rule.
- integration.
- human-task.
- approval.
- exception.
- timeout.
- retry.
- idempotency.
- performance.
- security.
- privacy.
- records.
- recovery.
- AI evaluation.
- operational-readiness testing.

---

## 23.7 Stage 7: Deploy

Deployment requires:

- Approved release.
- environment-specific configuration.
- access validated.
- monitoring operational.
- support ready.
- rollback or compensation verified.
- CAB approval where required.
- deployment evidence.

---

## 23.8 Stage 8: Operate

Operational activities include:

- Monitoring.
- incident response.
- performance review.
- process-measure review.
- access review.
- licence review.
- benefit review.
- continuous improvement.
- technical-debt management.

---

## 23.9 Stage 9: Retire

Retirement requires:

- Process Owner approval.
- consumer assessment.
- replacement decision.
- schedule disablement.
- identity revocation.
- subscription and trigger removal.
- records retention.
- source archival.
- licence recovery.
- documentation update.
- register closure.
- evidence.

---

# 24. Testing Standards

## 24.1 Test Strategy

Every material automation or orchestration must have a risk-proportionate Test Strategy.

---

## 24.2 Path Coverage

Testing must cover:

- Happy path.
- alternative path.
- exception path.
- timeout.
- unavailable system.
- duplicate event.
- replay.
- human rejection.
- delegated approval.
- partial completion.
- compensation.
- cancellation.
- recovery.

---

## 24.3 Rule Testing

Each business rule must have:

- Positive case.
- negative case.
- boundary case.
- missing-data case.
- invalid-data case.
- effective-date case.
- expired-rule case.

---

## 24.4 Orchestration Version Testing

Testing must determine what happens to process instances already running when a new orchestration version is deployed.

The design must select one of:

- Existing instances remain on the old version.
- Existing instances migrate to the new version.
- Existing instances complete manually.
- Existing instances are cancelled and restarted.

The selected approach must be tested.

---

## 24.5 Evidence

Test evidence must record:

- Process ID.
- Automation ID.
- Orchestration ID.
- version.
- environment.
- test case.
- input.
- expected result.
- actual result.
- evidence.
- defect.
- tester.
- date.
- acceptance.

---

# 25. Monitoring and Observability

## 25.1 Minimum Telemetry

Each automation must record:

```yaml
processId:
processInstanceId:
automationId:
orchestrationId:
correlationId:
version:
trigger:
startTime:
completionTime:
status:
currentStep:
businessOutcome:
recordsRead:
recordsWritten:
retryCount:
exceptionCode:
humanApprovalId:
downstreamSystem:
```

Sensitive information must not be logged.

---

## 25.2 Status Values

Approved execution statuses should include:

```text
Not Started
Running
Waiting for Human
Waiting for System
Completed
Completed with Exception
Failed
Compensating
Cancelled
Suspended
```

---

## 25.3 Operational Dashboard

The dashboard should show:

- Running instances.
- failed instances.
- waiting instances.
- overdue human tasks.
- retries.
- dead-letter items.
- average completion time.
- business outcomes.
- process bottlenecks.
- platform capacity.
- incidents.
- benefit metrics.

---

## 25.4 Business Monitoring

Technical success does not prove process success.

Business metrics should measure:

- End-to-end completion.
- cycle time.
- waiting time.
- first-time-right rate.
- exception rate.
- rework.
- abandonment.
- customer outcome.
- service outcome.
- benefit realisation.

---

# 26. Operational Runbook Requirements

The runbook must include:

- Service description.
- Process Owner.
- Service Owner.
- Technical Owner.
- platform.
- dependencies.
- health checks.
- alerts.
- diagnostic queries.
- common incidents.
- retry procedures.
- replay procedures.
- manual fallback.
- compensation.
- start and stop procedures.
- recovery.
- escalation.
- credential process.
- vendor support.
- AI disablement.
- AI fallback.
- process-instance correction.
- retirement.

---

# 27. Vendor Requirements

## 27.1 Vendor Accountability

Vendor use of workflow generators, low-code tools, AI, code assistants, or agents does not reduce vendor accountability.

The vendor remains responsible for:

- Process alignment.
- implementation quality.
- architecture compliance.
- security.
- privacy.
- records.
- testing.
- documentation.
- supportability.
- delivery outcomes.
- licence compliance.
- intellectual property.

---

## 27.2 Mandatory Vendor Deliverables

Vendors must provide:

- Current-state analysis where included in scope.
- future-state process design.
- BPMN models.
- architecture diagrams.
- ADRs.
- workflow definitions.
- source code.
- configuration.
- solution packages.
- integration contracts.
- business-rule catalogue.
- test strategy.
- test cases.
- test evidence.
- security assessment.
- privacy assessment.
- AI assessment.
- dependency inventory.
- licence inventory.
- Software Bill of Materials where applicable.
- monitoring.
- runbooks.
- support guides.
- deployment pipelines.
- rollback or compensation approach.
- knowledge transfer.
- technical-debt register.
- operational handover.
- exit deliverables.

---

## 27.3 Repository Control

Production source and configuration must reside in an organisation-controlled repository.

Vendor-hosted source repositories must not be the only location of organisation-funded artefacts.

---

## 27.4 Vendor Exit

Vendor exit must include:

- Account removal.
- credential revocation.
- repository transfer.
- source transfer.
- configuration transfer.
- platform administration transfer.
- documentation transfer.
- operational knowledge transfer.
- open-defect transfer.
- technical-debt transfer.
- vendor-data disposal.
- subprocessor-data disposal.
- licence transition.
- support transition.
- evidence.

---

# 28. Definition of Done

An automation or orchestration is not complete until:

- [ ] Business outcome is accepted.
- [ ] Process Owner is assigned.
- [ ] Service Owner is assigned.
- [ ] Current-state process is recorded.
- [ ] Future-state process is approved.
- [ ] Process Manager record is current.
- [ ] Architecture approval is obtained.
- [ ] Security review is complete.
- [ ] Privacy review is complete where required.
- [ ] Information-management review is complete.
- [ ] AI review is complete where required.
- [ ] Source code or controlled configuration is transferred.
- [ ] Integration contracts are complete.
- [ ] Environments are operational.
- [ ] Pipelines are operational.
- [ ] Testing evidence is accepted.
- [ ] Exception paths are tested.
- [ ] Retry and idempotency are tested.
- [ ] Compensation or rollback is tested.
- [ ] Monitoring is operational.
- [ ] Runbooks are tested.
- [ ] Manual fallback is tested.
- [ ] Knowledge transfer is complete.
- [ ] Support acceptance is obtained.
- [ ] Process measures are baselined.
- [ ] Benefits ownership is assigned.
- [ ] Technical debt is recorded.
- [ ] Vendor access is removed or transitioned.
- [ ] Automation Register is updated.
- [ ] Orchestration Register is updated.
- [ ] Evidence is stored in the approved project repository.

---

# 29. Cross-Cutting Standards

This volume must be applied with:

- Enterprise Architecture Standards.
- Project Delivery Standards.
- Vendor Engagement Standards.
- Data Governance Standards.
- Information Management Standards.
- Security and Privacy Standards.
- Integration Standards.
- DevSecOps Standards.
- AI Governance Standards.
- Documentation and Knowledge Standards.
- Stakeholder Relationship Management Standards.
- GIS and Spatial Integration Standards.
- PCI Governance Standards where payment processes are involved.

---

# 30. Pattern-Specific Governance

## 30.1 Customer Request

A customer-request orchestration must define:

- Authoritative request record.
- customer identity.
- property reference.
- classification.
- routing.
- service ownership.
- acknowledgement.
- assessment.
- fulfilment.
- status communication.
- closure.
- records.
- complaint and escalation paths.

---

## 30.2 Employee Onboarding

An onboarding orchestration must define:

- Authoritative employee record.
- HR trigger.
- manager approval.
- identity creation.
- mailbox creation.
- application access.
- device provisioning.
- payroll notification.
- induction.
- exception handling.
- cancellation when employment does not commence.
- offboarding relationship.

---

## 30.3 Procurement Approval

A procurement orchestration must define:

- Request.
- budget.
- approval authority.
- conflict-of-interest controls.
- vendor assessment.
- security and privacy assessment.
- architecture assessment.
- contract.
- purchase order.
- records.
- vendor onboarding.
- closeout.

---

## 30.4 Property Development Service

A property-development service orchestration may coordinate:

```text
Development Application
        │
        ▼
Consent Assessment
        │
        ▼
Address Creation
        │
        ▼
Property Record Creation
        │
        ▼
GIS Update
        │
        ▼
Rates Update
        │
        ▼
Asset Registration
        │
        ▼
Utility and Stakeholder Notifications
```

Each contributing process retains an accountable Process Owner.

The end-to-end service retains an accountable Business Service Owner.

---

# 31. Minimum Templates

The following templates must be maintained:

1. Process Registration Template.
2. Current-State Process Assessment.
3. Future-State Process Design.
4. Automation Opportunity Assessment.
5. Automation Register.
6. Orchestration Register.
7. Business Rule Register.
8. Automation Architecture Decision Record.
9. Orchestration Design.
10. Platform Selection Assessment.
11. Integration Design.
12. Security and Privacy Assessment.
13. AI Impact Assessment.
14. Test Strategy.
15. Operational Readiness Assessment.
16. Automation Runbook.
17. Manual Fallback Procedure.
18. Vendor Deliverables Checklist.
19. Standards Conformance Assessment.
20. Automation Retirement Checklist.

---

# 32. Conformance Metrics

The organisation should report:

- Percentage of production automations with Process Owners.
- Percentage with Service Owners.
- Percentage linked to approved process definitions.
- Percentage registered in the Automation Register.
- Percentage with current runbooks.
- Percentage with monitored failures.
- Percentage with tested recovery.
- Percentage using approved identities.
- Percentage with current access reviews.
- Percentage of business-critical automations with manual fallback.
- Percentage of vendor automations with source transferred.
- Percentage of AI automations with current evaluation.
- Number of orphaned automations.
- Number of automations using shared credentials.
- Number of unmanaged personal flows performing business-critical work.
- Mean time to detect automation failure.
- Mean time to recover automation failure.
- Process cycle-time improvement.
- Reduction in rework.
- Reduction in manual hand-offs.
- Benefit realisation against baseline.
- Number of expired exceptions.
- Number of unsupported platform components.

Metrics support service and control improvement.

Metrics must not be used to evaluate or rank individual employee performance.

---

# 33. Target-State Direction

The organisation will move from fragmented workflow automation toward governed process and service orchestration.

The target operating model is:

```text
Business Strategy
        │
        ▼
Value Streams
        │
        ▼
Business Capabilities
        │
        ▼
Business Services
        │
        ▼
Process Manager / Promapp
Authoritative L2 to L5 Process Definitions
        │
        ▼
Approved Future-State Processes
        │
        ▼
Business Process Orchestration
        │
        ├── Humans
        ├── Approvals
        ├── Business Rules
        ├── Timers
        ├── Exceptions
        ├── AI Tasks
        └── Integration Services
        │
        ▼
Automation Components
        │
        ├── Power Automate
        ├── Logic Apps
        ├── Halo Actions
        ├── Nintex Actions
        ├── RPA
        ├── APIs
        ├── Events
        └── AI Agents
        │
        ▼
Systems of Record and Engagement
        │
        ├── Authority
        ├── GIS
        ├── ERP
        ├── CRM
        ├── M365
        ├── Finance
        ├── Payroll
        └── Data Platform
```

The intended organisational division of responsibility is:

- Business Architecture defines what the organisation does.
- Process Management defines how the organisation's performs the work.
- Automation executes approved tasks.
- Process Orchestration coordinates people, systems, decisions, and automations.
- Service Orchestration coordinates multiple business processes to deliver an end-to-end 

# Volume 16 Appendix: Process Governance, Automation Portfolio Management, and Advanced Orchestration Standards

> This appendix extends Volume 16 by defining portfolio governance, business rule governance, human-in-the-loop controls, performance management, process intelligence, event-driven architecture, enterprise traceability, and maturity management requirements.

---

# 34. Process and Service Portfolio Governance

## 34.1 Purpose

The organisation shall maintain visibility of all governed business processes, process automations, orchestrations, workflow platforms, and business service orchestrations.

Portfolio governance ensures:

- Duplicate automations are identified and eliminated.
- Existing capabilities are reused before new solutions are created.
- Automation platforms remain aligned with the organisation's target-state architecture.
- Tactical automations do not become permanent unsupported services.
- Process ownership remains current.
- Lifecycle reviews occur.
- Strategic investment is directed toward measurable business outcomes.
- Automation demand is prioritised consistently.
- Process rationalisation opportunities are identified.
- Automation risks are managed across the entire portfolio.

Portfolio governance supports transparency, supportability, continuous improvement, and audit readiness.

---

## 34.2 Portfolio Governance Responsibilities

### Executive Governance

Executive governance is responsible for:

- Strategic outcomes.
- Investment direction.
- Enterprise priorities.
- Service transformation outcomes.
- Enterprise risk appetite.

### Business Service Owners

Business Service Owners are responsible for:

- Service outcomes.
- Cross-process consistency.
- Service performance.
- Service investment priorities.
- Benefits realisation.

### Process Owners

Process Owners are responsible for:

- Process ownership.
- Process review.
- Process performance.
- Process improvements.
- Automation acceptance.
- Process retirement.

### Automation Governance Forum

The Automation Governance Forum shall oversee:

- Automation demand.
- Prioritisation.
- Platform alignment.
- Reuse opportunities.
- Architectural consistency.
- Portfolio health.
- Automation risks.
- Technical debt.
- Exception approvals.
- Retirement decisions.

---

## 34.3 Required Registers

The following authoritative registers shall be maintained.

### Process Register

Minimum fields:

- Process ID
- Process Name
- Process Owner
- Business Service Owner
- Capability
- Value Stream
- Classification
- Status
- Last Review Date
- Next Review Date
- Repository Link

### Automation Register

As defined in Section 22.

### Orchestration Register

As defined in Section 22.

### Business Rule Register

As defined in Section 22.

### Exception Register

Minimum fields:

- Exception ID
- Standard Reference
- Description
- Owner
- Risk Assessment
- Mitigating Controls
- Approval Authority
- Approval Date
- Expiry Date
- Review Date

### Technical Debt Register

Minimum fields:

- Debt ID
- Description
- Cause
- Impact
- Priority
- Owner
- Resolution Strategy
- Target Resolution Date
- Related Process
- Related Automation

---

# 35. Business Rule Governance Standards

## 35.1 Purpose

Business rules are governed business assets and shall be managed independently from technology implementations wherever practical.

The intent is to ensure:

- Transparency.
- Consistency.
- Traceability.
- Auditability.
- Reusability.
- Controlled change management.

---

## 35.2 Business Rule Requirements

Every governed business rule shall include:

- Rule Identifier.
- Rule Name.
- Business Owner.
- Rule Description.
- Trigger Condition.
- Decision Logic.
- Inputs.
- Outputs.
- Effective Date.
- Review Date.
- Source Authority.
- Version.
- Status.

---

## 35.3 Authoritative Rule Sources

Business rules shall be traceable to one or more authoritative sources:

- Organisational Policy.
- Delegation Schedule.
- Legislation.
- Regulatory Requirements.
- Enterprise Standards.
- Service Agreements.
- Approved Procedures.
- Architecture Decision Records.

Business rules shall not exist solely within:

- Source code.
- Workflow definitions.
- Automation configuration.
- User documentation.

---

## 35.4 Business Rule Lifecycle

```text
Proposed
    ↓
Reviewed
    ↓
Approved
    ↓
Implemented
    ↓
Tested
    ↓
Operational
    ↓
Reviewed
    ↓
Retired
```

---

## 35.5 Rule Change Management

Changes to business rules shall assess:

- Business impact.
- Process impact.
- Automation impact.
- Integration impact.
- Reporting impact.
- Customer impact.
- Compliance impact.
- Training impact.

Test evidence shall be produced before release.

---

# 36. Human-in-the-Loop Standards

## 36.1 Purpose

Automation shall support human decision making where judgement, discretion, ethics, accountability, or delegated authority are required.

Human accountability shall remain clearly identifiable.

---

## 36.2 Mandatory Human Review Scenarios

Human review shall be mandatory where processes involve:

- Regulatory decisions.
- Enforcement decisions.
- Legislative decisions.
- Financial approvals.
- Delegated authority decisions.
- Employment decisions.
- Safety-critical decisions.
- Significant customer impact decisions.
- Policy interpretation.
- Exception handling outside approved business rules.
- AI-generated recommendations requiring approval.

---

## 36.3 Human Approval Requirements

Human approvals shall capture:

- Approver identity.
- Approval role.
- Delegation level.
- Decision.
- Decision rationale.
- Conditions imposed.
- Date and time.
- Supporting evidence reviewed.

---

## 36.4 Human Override Capability

Automated processes shall provide mechanisms for:

- Manual intervention.
- Manual reassignment.
- Escalation.
- Exception handling.
- Manual override.
- Emergency suspension.

The use of overrides shall be auditable.

---

# 37. Process Performance Management Standards

## 37.1 Purpose

Process performance shall be measured to support:

- Continuous improvement.
- Service excellence.
- Customer outcomes.
- Benefits realisation.
- Investment decisions.
- Automation prioritisation.

---

## 37.2 Mandatory Performance Categories

### Volume Metrics

- Requests Received.
- Requests Completed.
- Requests Rejected.
- Requests Escalated.

### Time Metrics

- End-to-End Cycle Time.
- Touch Time.
- Waiting Time.
- Approval Turnaround Time.

### Quality Metrics

- First Time Right Rate.
- Defect Rate.
- Error Rate.
- Rework Rate.

### Customer Metrics

- Response Time.
- Resolution Time.
- Customer Satisfaction.

### Operational Metrics

- Automation Success Rate.
- Automation Failure Rate.
- Manual Intervention Rate.
- Exception Rate.

### Strategic Metrics

- Benefit Realisation.
- Cost Avoidance.
- Productivity Gain.
- Compliance Improvement.
- Risk Reduction.

---

## 37.3 Process Review Requirements

Every material process shall be reviewed:

- Annually as a minimum.
- Following major incidents.
- Following regulatory changes.
- Following organisational changes.
- Following major platform changes.
- When performance declines materially.
- When ownership changes.

---

# 38. Process Mining and Process Intelligence Standards

## 38.1 Purpose

Where supported by approved tooling, the organisation should use process intelligence techniques to:

- Understand actual process behaviour.
- Discover process variants.
- Identify bottlenecks.
- Measure compliance.
- Validate design assumptions.
- Prioritise automation opportunities.
- Measure realised benefits.

---

## 38.2 Use Cases

Process mining may be applied to:

- Customer service processes.
- Regulatory processes.
- Procurement processes.
- HR processes.
- Asset management processes.
- Financial processes.
- Service management processes.

---

## 38.3 Governance Requirements

Process intelligence outputs:

- Shall not replace approved process definitions.
- Shall be reviewed with Process Owners.
- Shall be retained where used to justify investment decisions.
- Shall be treated as supporting evidence.

---

# 39. Event-Driven Process Architecture Standards

## 39.1 Purpose

Process orchestration should increasingly leverage event-driven architectures where appropriate.

Event-driven architecture improves:

- Scalability.
- Resilience.
- Decoupling.
- Real-time processing.
- Integration flexibility.

---

## 39.2 Common Business Events

Examples include:

- Customer Request Submitted.
- Customer Request Closed.
- Consent Lodged.
- Consent Approved.
- Property Created.
- Address Created.
- Invoice Approved.
- Payment Received.
- Employee Started.
- Employee Terminated.
- Work Order Created.
- Asset Registered.

---

## 39.3 Event Governance

Each governed event shall define:

- Event Identifier.
- Event Name.
- Business Meaning.
- Publisher.
- Consumers.
- Classification.
- Retention Requirements.
- Monitoring Requirements.
- Schema Definition.
- Ownership.

---

## 39.4 Event Design Principles

Events shall:

- Represent meaningful business outcomes.
- Be immutable once published.
- Be traceable.
- Support observability.
- Avoid duplication.
- Follow integration standards.

---

# 40. Enterprise Traceability Standards

## 40.1 End-to-End Traceability

Every material process automation shall support traceability across the following chain:

```text
Strategic Objective
        ↓
Value Stream
        ↓
Business Capability
        ↓
Business Service
        ↓
Business Process
        ↓
Subprocess
        ↓
Activity
        ↓
Business Rule
        ↓
Automation
        ↓
Integration
        ↓
System of Record
        ↓
Operational Evidence
```

---

## 40.2 Traceability Requirements

Traceability shall include links to:

- Architecture Decision Records.
- Risks.
- Controls.
- Security Assessments.
- Privacy Assessments.
- Data Assessments.
- Test Evidence.
- Release Evidence.
- Deployment Records.
- Incident Records.
- Benefits Reviews.
- Operational Reviews.

---

## 40.3 Traceability Matrix

Every material automation should maintain a traceability matrix.

| Artefact Type | Identifier |
|--------------|------------|
| Strategic Outcome | SO-001 |
| Capability | CAP-012 |
| Business Service | BS-004 |
| Process | PROC-021 |
| Activity | ACT-010 |
| Business Rule | BR-055 |
| Automation | AUT-008 |
| Integration | API-013 |
| Test Evidence | TEST-044 |
| ADR | ADR-022 |

---

# 41. Automation and Service Maturity Model

## 41.1 Process Maturity Progression

The organisation should progressively evolve through the following maturity levels.

| Level | Description |
|---------|---------|
| Level 1 | Documented Processes |
| Level 2 | Standardised Processes |
| Level 3 | Measured Processes |
| Level 4 | Automated Activities |
| Level 5 | Orchestrated Processes |
| Level 6 | Orchestrated Business Services |
| Level 7 | Event-Driven Digital Services |
| Level 8 | Intelligent and Adaptive Service Operations |

---

## 41.2 Target-State Characteristics

The target-state environment should provide:

- Reusable business capabilities.
- Reusable business rules.
- Reusable automation components.
- Reusable APIs.
- Event-driven integration patterns.
- End-to-end observability.
- Process intelligence.
- Outcome-based performance management.
- AI-assisted operations with governance controls.
- Complete lifecycle traceability.

---

## 41.3 Target-State Outcome

The goal is not simply more automation.

The goal is a governed operating model where:

- Every process has an owner.
- Every automation supports an approved process.
- Every orchestration supports a business outcome.
- Every decision has accountability.
- Every integration aligns with architecture standards.
- Every service has measurable outcomes.
- Every production automation has supportability, auditability, and a retirement path.
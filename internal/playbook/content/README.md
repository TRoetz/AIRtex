# Engineering Playbook — Agent Usage Guide

This package is a mandatory engineering standards library: 16 volumes of architecture, data, platform, integration, application, DevSecOps, documentation, vendor, AI, delivery, GIS, stakeholder, PCI and process-automation standards, plus the umbrella Engineering Playbook and a template pack. It is genericised for reuse — organisation-specific identifiers have been removed. Values shown as `[SET]`, `[CODE]`, `[Region N]` or similar placeholders are deployment-specific: they must be configured by the adopting organisation and never invented by an agent.

## How agents use this playbook

1. **Identify governing standards first.** Before planning or delivering any work item, map the work to the volumes below. Data changes are governed by Volume 2; anything integrated by Volumes 4 and 7; cloud provisioning by Volume 3; and so on. Multiple volumes usually apply at once.
2. **Navigate with `INDEX.md`.** It lists every file with its numbered sections. Open only the files and sections relevant to the work item — never load the whole library into context.
3. **Use `manifest.json` for programmatic retrieval.** Same structure as INDEX.md, machine-readable (path → title → sections). Suitable for RAG chunking or MCP resource exposure; chunk on section boundaries so retrieved context stays coherent and citable.
4. **Produce required artefacts from `Templates/`.** ADRs, ARB submissions, risk assessments, design documents, vendor evaluations and decommission plans have mandated shapes; deliverables that do not use them are incomplete. Volume 13 (GIS) carries its own template pack inside the volume folder.
5. **Cite standards in claims and evidence.** Reference as `Volume N §X.Y — Section Title` (e.g., "Volume 6 §7.2 Testing Strategy") together with the file path. The platform validates claims against retrieved sources: cite only sections actually read, so acceptance can re-verify every claim.
6. **Surface placeholders and conflicts; never resolve them silently.** If a standard requires a value this deployment has not set (`[SET]`), raise it as an assumption or risk on the work item. If two standards conflict, escalate through architecture review (Volume 7) rather than picking one quietly.

## Volume map

| Vol | Scope | Applies when |
|---|---|---|
| 1 | Enterprise Architecture: principles, target state, deliverables, approved technology catalogue | Any solution design; any technology selection |
| 2 | Data and Information Architecture: systems of record, master data, lineage, governance, medallion architecture, external collaboration | Anything touching data stores, data flows or reporting |
| 3 | Platform Architecture: landing zones, subscriptions, networking, databases, security, monitoring/APM, identity, naming and tagging | Provisioning or configuring cloud resources and platforms |
| 4 | Integration Architecture Standards: integration principles, functions, service bus, event registry and schema governance, Event Grid, API management, Key Vault/managed identity, REST APIs, pattern catalogue | Any system-to-system integration, API or event flow |
| 5 | Application Engineering Standards: .NET/C#, ASP.NET Core, background services, AI-assisted development, front-end, DevSecOps, AI engineering, review checklist, diagram standards | Building application code or producing architecture diagrams |
| 6 | DevSecOps Standards: repositories, git and pull requests, AI provenance in PRs, CI, CD, infrastructure as code, testing, software supply chain | Repository, pipeline, build or release work |
| 7 | Architecture Standards: solution design, integration design, ADRs, architecture review | Designing solutions; recording decisions; ARB submissions |
| 8 | Documentation and Knowledge Standards: HLD, LLD, runbooks, support guides, knowledge transfer, AI knowledge base | Producing documentation or operational handover |
| 9 | Vendor Engagement Standards: procurement requirements, vendor AI disclosure, mandatory deliverables, accountability, definition of done | Engaging vendors or contractors |
| 10 | AI Standards and Governance: scope, objectives, AI-enabled solutions, generative AI, ML, Copilot services, RAG, agents, vendor use of AI, governance responsibilities | Any AI-enabled solution or AI feature |
| 11 | Project Delivery, Governance and Evidence Management: delivery governance, evidence repository, schedules, deliverable/decision/RAID registers, reporting, PMO standards/templates/practices, test strategy and environment readiness | Running projects or programmes; managing delivery evidence |
| 12 | Project [Service] Operating Model: purpose and Project-Squad principles, core roles, project manager day-1 responsibilities | Staffing or operating delivery teams |
| 13 | GIS Standards: geospatial platform, data modelling, quality, imagery/LiDAR/3D, basemap and publication, FME integration, vendor lifecycle (+ template pack) | Anything spatial or GIS-related |
| 14 | Stakeholder Relationship Management and Engagement: stakeholder register, engagement plans, issues, grievances, commitments, health scoring | Managing stakeholders on projects or programmes |
| 15 | PCI Governance and Assurance: PCI DSS governance for cardholder-data environments | Any solution in scope of, or touching, a cardholder data environment |
| 16 | Business Process Automation and Orchestration: process hierarchy, BPMN/ArchiMate mapping, automation classification, platform selection, orchestration design, registers | Automating business processes or services |

## Package contents

- `Engineering Playbook-V0.2.md` — umbrella playbook: purpose, scope, operating rules
- `Volume 1/` … `Volume 16/` — domain standards (folder names carry the volume number)
- `Templates/` — mandated artefact templates (ADR, ARB intake and minutes, risk assessment, design documents, vendor evaluation, decommission plan, exceptions)
- `INDEX.md` — generated table of contents: every file with its numbered sections
- `manifest.json` — machine-readable index for retrieval pipelines

`INDEX.md` and `manifest.json` are generated snapshots (2026-12-15); regenerate them whenever the library content changes.

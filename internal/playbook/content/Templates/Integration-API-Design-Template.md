# Integration / API Design Document: [Integration Name]

**Date:** [YYYY-MM-DD]
**Author(s):**
**Related ADR/RFC/Design Doc:** [Link]
**Status:** [Draft | In Review | Approved]

## 1. Overview
[What systems are being integrated and why?]

## 2. Parties Involved
| System | Role (Source/Target/Both) | Owner/Team | Contact |
|--------|-----------------------------|------------|---------|
|        |                             |            |         |

## 3. Integration Pattern
[e.g. REST API, Event-driven/Messaging, File-based batch, Webhook, ETL]

## 4. Interface Details
**Protocol:** [REST/SOAP/GraphQL/AMQP/etc.]
**Endpoint(s)/Topic(s):**
**Authentication method:** [OAuth2/API Key/mTLS/etc.]
**Data format:** [JSON/XML/CSV/Avro/etc.]

## 5. Data Contract
| Field | Type | Required | Description | PII/Sensitive? |
|-------|------|----------|--------------|------------------|
|       |      |          |              |                  |

## 6. Sequence / Flow Diagram
[Insert or link a sequence diagram showing request/response or event flow]

## 7. Error Handling & Retry Strategy
[How are failures detected, retried, and escalated? Dead-letter handling if applicable.]

## 8. Volume & Performance
**Expected transaction volume/frequency:**
**Latency requirements:**
**Rate limiting/throttling:**

## 9. Security Considerations
[Encryption in transit/at rest, authentication/authorisation, data masking, network access controls]

## 10. Monitoring & Alerting
[How will this integration be monitored? Key metrics, alert thresholds, dashboards]

## 11. Versioning & Change Management
[How will breaking changes be managed? Versioning scheme, deprecation policy]

## 12. Testing Approach
[Unit, contract, integration, end-to-end testing plans]

## 13. Rollback Plan
[How to disable/roll back the integration if issues arise]

## 14. Approval
| Name | Role | Decision | Date |
|------|------|----------|------|
|      |      |          |      |

---
*Template version: 1.0 — Architecture Review Board*

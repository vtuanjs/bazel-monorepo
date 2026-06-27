// Package topic holds the canonical names of Kafka topics that cross service
// boundaries. A topic shared by more than one service (a producer in one, a
// consumer in another) lives here so there is a single source of truth; topics
// owned and used entirely within one service stay local to that service.
package topic

// Audit is the shared audit topic. Every service publishes its
// audit.v1.AuditLog records here (disambiguated by the record's Source field)
// and the audit-log-service is the sole consumer.
const Audit = "audit_log"

// Package constants holds service-wide constant values shared across modules.
package constants

// Kafka topics and consumer group IDs owned by iam-service.
const (
	// TopicAuditLog carries AuditLogEvent records published by the audit
	// interceptor and consumed by the log module.
	TopicAuditLog = "iam.audit_log"

	// TopicUserRegistered carries UserRegisteredEvent records published by the
	// user module after a successful self-registration.
	TopicUserRegistered = "iam.user.registered"

	// GroupIDLogConsumer is the single consumer group shared by every
	// subscription in the log module. Offsets are tracked per (group, topic,
	// partition), so one group ID across multiple topics never collides; the
	// only coupling is a shared rebalance lifecycle, which is negligible for
	// these low-volume internal topics.
	GroupIDLogConsumer = "iam-log-consumer"
)

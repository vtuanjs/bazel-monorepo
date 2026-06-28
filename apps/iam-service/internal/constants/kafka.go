// Package constants holds service-wide constant values shared across modules.
package constants

// Kafka topics and consumer group IDs owned by iam-service. The shared,
// cross-service audit topic lives in libs/go/events/auditlog, not here.
const (
	// TopicUserRegistered carries UserRegisteredEvent records published by the
	// user module after a successful self-registration.
	TopicUserRegistered = "iam.user.registered"
)

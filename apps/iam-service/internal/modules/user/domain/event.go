package domain

import "time"

// TopicUserRegistered is the Kafka topic carrying UserRegisteredEvent records.
const TopicUserRegistered = "iam.user.registered"

// UserRegisteredEvent is published after a user successfully self-registers.
// It is the cross-service contract for the topic, so keep it additive-only.
type UserRegisteredEvent struct {
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	RegisteredAt time.Time `json:"registered_at"`
}

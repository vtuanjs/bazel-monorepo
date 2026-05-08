package domain

// User represents an identity/user record.
type User struct {
	ID    string
	Email string
	Roles []string
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive    Status = "ACTIVE"
	StatusSuspended Status = "SUSPENDED"
	StatusInactive  Status = "INACTIVE"
)

type User struct {
	ID        string
	Email     string
	Password  string // always hashed
	FirstName string
	LastName  string
	Status    Status
	Roles     []Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Role struct {
	ID   string
	Name string
}

func (u *User) FullName() string { return u.FirstName + " " + u.LastName }
func (u *User) IsActive() bool   { return u.Status == StatusActive }

func (u *User) RoleNames() []string {
	names := make([]string, len(u.Roles))
	for i, r := range u.Roles {
		names[i] = r.Name
	}
	return names
}

func New(email, hashedPassword, firstName, lastName string) *User {
	return &User{
		ID:        uuid.Must(uuid.NewV7()).String(),
		Email:     email,
		Password:  hashedPassword,
		FirstName: firstName,
		LastName:  lastName,
		Status:    StatusActive,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

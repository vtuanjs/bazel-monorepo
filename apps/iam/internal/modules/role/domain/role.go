package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          string
	Name        string
	Description string
	Permissions []Permission
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Permission struct {
	ID     uint
	Action string // e.g. "user:read"
}

func New(name, description string, permissions []string) *Role {
	perms := make([]Permission, len(permissions))
	for i, a := range permissions {
		perms[i] = Permission{Action: a}
	}
	return &Role{
		ID:          uuid.Must(uuid.NewV7()).String(),
		Name:        name,
		Description: description,
		Permissions: perms,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

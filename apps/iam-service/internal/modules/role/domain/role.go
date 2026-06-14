package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          string
	Name        string
	Group       string
	Description string
	CreatedByID string
	UpdatedByID string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int32
}

// New builds a fresh aggregate. Version is intentionally not set here — it is
// DB-managed (DEFAULT 0 on insert, incremented by the version-guarded update)
// and read back from the row.
func New(name, group, description string) Role {
	return Role{
		ID:          uuid.Must(uuid.NewV7()).String(),
		Name:        name,
		Group:       group,
		Description: description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		DeletedAt:   nil,
	}
}

package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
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
		ID:          idutil.Uuidv7(),
		Name:        name,
		Group:       group,
		Description: description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		DeletedAt:   nil,
	}
}

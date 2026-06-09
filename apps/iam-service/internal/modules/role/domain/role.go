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
}

func New(name, group, description string) *Role {
	return &Role{
		ID:          uuid.Must(uuid.NewV7()).String(),
		Name:        name,
		Group:       group,
		Description: description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		DeletedAt:   nil,
	}
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(name, description string) *Role {
	return &Role{
		ID:          uuid.Must(uuid.NewV7()).String(),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

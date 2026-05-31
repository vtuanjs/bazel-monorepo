package persistence

import "github.com/vtuanjsorg/monorepo/apps/identity/internal/domain"

// Repository defines the identity persistence interface.
type Repository interface {
	GetUser(id string) (*domain.User, error)
}

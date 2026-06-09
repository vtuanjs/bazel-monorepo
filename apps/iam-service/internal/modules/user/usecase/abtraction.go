package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type command struct {
	db    *database.DBPool
	users domain.UserRepository
}

func NewCommand(db *database.DBPool, users domain.UserRepository) *command {
	return &command{db: db, users: users}
}

type query struct {
	db    *database.DBPool
	users domain.UserRepository
}

func NewQuery(db *database.DBPool, users domain.UserRepository) *query {
	return &query{db: db, users: users}
}

package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

type command struct {
	db    *database.DBPool
	roles domain.RoleRepository
}

func NewCommand(db *database.DBPool, roles domain.RoleRepository) *command {
	return &command{db: db, roles: roles}
}

type query struct {
	db    *database.DBPool
	roles domain.RoleRepository
}

func NewQuery(db *database.DBPool, roles domain.RoleRepository) *query {
	return &query{db: db, roles: roles}
}

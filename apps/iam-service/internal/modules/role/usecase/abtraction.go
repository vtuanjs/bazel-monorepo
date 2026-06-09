package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
)

type command struct {
	db    *database.DBPool
	roles domain.RoleRepository
}

func NewCommand(db *database.DBPool, roles domain.RoleRepository) *command {
	return &command{db: db, roles: roles}
}

type query struct {
	db *database.DBPool
	q  roledb.Querier
}

func NewQuery(db *database.DBPool) *query {
	return &query{db: db, q: roledb.New()}
}

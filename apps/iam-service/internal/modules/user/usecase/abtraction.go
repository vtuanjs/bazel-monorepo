package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

type command struct {
	db    *database.DBPool
	users domain.UserRepository
}

func NewCommand(db *database.DBPool, users domain.UserRepository) *command {
	return &command{db: db, users: users}
}

type query struct {
	db *database.DBPool
	q  userdb.Querier
}

func NewQuery(db *database.DBPool) *query {
	return &query{db: db, q: userdb.New()}
}

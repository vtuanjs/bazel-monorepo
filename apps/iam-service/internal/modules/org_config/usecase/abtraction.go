package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type command struct {
	db   *database.DBPool
	repo domain.OrgConfigRepository
}

func NewCommand(db *database.DBPool, repo domain.OrgConfigRepository) *command {
	return &command{db: db, repo: repo}
}

type query struct {
	db *database.DBPool
	q  ocdb.Querier
}

func NewQuery(db *database.DBPool) *query {
	return &query{db: db, q: ocdb.New()}
}

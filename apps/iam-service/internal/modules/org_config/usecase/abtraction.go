package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

type command struct {
	db   *database.DBPool
	repo domain.OrgConfigRepository
}

func NewCommand(db *database.DBPool, repo domain.OrgConfigRepository) *command {
	return &command{db: db, repo: repo}
}

type query struct {
	db   *database.DBPool
	repo domain.OrgConfigRepository
}

func NewQuery(db *database.DBPool, repo domain.OrgConfigRepository) *query {
	return &query{db: db, repo: repo}
}

package usecase

import (
	"github.com/vtuanjsorg/monorepo/libs/go/database"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository/db"
)

type command struct {
	db   *database.DBPool
	repo domain.FeatureFlagRepository
}

func NewCommand(db *database.DBPool, repo domain.FeatureFlagRepository) *command {
	return &command{db: db, repo: repo}
}

type query struct {
	db *database.DBPool
	q  ffdb.Querier
}

func NewQuery(db *database.DBPool) *query {
	return &query{db: db, q: ffdb.New()}
}

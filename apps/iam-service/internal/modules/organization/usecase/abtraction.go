package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type command struct {
	repo domain.OrgRepository
}

func NewCommand(repo domain.OrgRepository) *command {
	return &command{repo: repo}
}

type query struct {
	db orgdb.Querier
}

func NewQuery(db orgdb.Querier) *query {
	return &query{db: db}
}

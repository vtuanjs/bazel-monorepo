package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type Command struct {
	repo domain.OrgRepository
}

func NewCommand(repo domain.OrgRepository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	db orgdb.Querier
}

func NewQuery(db orgdb.Querier) *Query {
	return &Query{db: db}
}

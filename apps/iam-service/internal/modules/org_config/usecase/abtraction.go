package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
)

type Command struct {
	repo domain.Repository
}

func NewCommand(repo domain.Repository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	db ocdb.Querier
}

func NewQuery(db ocdb.Querier) *Query {
	return &Query{db: db}
}

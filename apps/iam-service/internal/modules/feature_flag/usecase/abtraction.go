package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

type Command struct {
	repo domain.Repository
}

func NewCommand(repo domain.Repository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	repo domain.Repository
}

func NewQuery(repo domain.Repository) *Query {
	return &Query{repo: repo}
}

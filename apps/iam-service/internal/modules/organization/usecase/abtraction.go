package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

type Command struct {
	repo domain.OrgRepository
}

func NewCommand(repo domain.OrgRepository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	repo domain.OrgRepository
}

func NewQuery(repo domain.OrgRepository) *Query {
	return &Query{repo: repo}
}

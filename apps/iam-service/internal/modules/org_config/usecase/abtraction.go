package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

var _ domain.OrgConfigCommandPort = (*Command)(nil)
var _ domain.OrgConfigQueryPort = (*Query)(nil)

type Command struct {
	repo domain.OrgConfigRepository
}

func NewCommand(repo domain.OrgConfigRepository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	repo domain.OrgConfigRepository
}

func NewQuery(repo domain.OrgConfigRepository) *Query {
	return &Query{repo: repo}
}

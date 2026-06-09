package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
)

type command struct {
	repo domain.OrgConfigRepository
}

func NewCommand(repo domain.OrgConfigRepository) *command {
	return &command{repo: repo}
}

type query struct {
	repo domain.OrgConfigRepository
}

func NewQuery(repo domain.OrgConfigRepository) *query {
	return &query{repo: repo}
}

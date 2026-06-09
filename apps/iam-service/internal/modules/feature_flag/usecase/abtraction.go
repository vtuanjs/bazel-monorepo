package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

type command struct {
	repo domain.FeatureFlagRepository
}

func NewCommand(repo domain.FeatureFlagRepository) *command {
	return &command{repo: repo}
}

type query struct {
	repo domain.FeatureFlagRepository
}

func NewQuery(repo domain.FeatureFlagRepository) *query {
	return &query{repo: repo}
}

package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
)

var _ domain.FeatureFlagCommandPort = (*Command)(nil)
var _ domain.FeatureFlagQueryPort = (*Query)(nil)

type Command struct {
	repo domain.FeatureFlagRepository
}

func NewCommand(repo domain.FeatureFlagRepository) *Command {
	return &Command{repo: repo}
}

type Query struct {
	repo domain.FeatureFlagRepository
}

func NewQuery(repo domain.FeatureFlagRepository) *Query {
	return &Query{repo: repo}
}

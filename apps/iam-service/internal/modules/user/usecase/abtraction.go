package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type command struct {
	users domain.UserRepository
}

func NewCommand(users domain.UserRepository) *command {
	return &command{users: users}
}

type query struct {
	users domain.UserRepository
}

func NewQuery(users domain.UserRepository) *query {
	return &query{users: users}
}

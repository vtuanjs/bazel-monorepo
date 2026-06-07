package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

type Command struct {
	Users domain.UserRepository
}

func NewCommand(users domain.UserRepository) *Command {
	return &Command{Users: users}
}

type Query struct {
	Users domain.UserRepository
}

func NewQuery(users domain.UserRepository) *Query {
	return &Query{Users: users}
}

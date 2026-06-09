package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

type Command struct{ roles domain.RoleRepository }

func NewCommand(roles domain.RoleRepository) *Command { return &Command{roles: roles} }

type Query struct{ roles domain.RoleRepository }

func NewQuery(roles domain.RoleRepository) *Query { return &Query{roles: roles} }

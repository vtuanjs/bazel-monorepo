package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

type Command struct{ Roles domain.RoleRepository }

func NewCommand(roles domain.RoleRepository) *Command { return &Command{Roles: roles} }

type Query struct{ Roles domain.RoleRepository }

func NewQuery(roles domain.RoleRepository) *Query { return &Query{Roles: roles} }

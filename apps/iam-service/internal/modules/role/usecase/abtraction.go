package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
)

type command struct{ roles domain.RoleRepository }

func NewCommand(roles domain.RoleRepository) *command { return &command{roles: roles} }

type query struct{ roles domain.RoleRepository }

func NewQuery(roles domain.RoleRepository) *query { return &query{roles: roles} }

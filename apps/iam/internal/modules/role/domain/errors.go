package domain

import "github.com/vtuanjsorg/monorepo/libs/go/errs"

var (
	ErrNotFound          = errs.NewNotFoundError("role.not_found", "role not found", nil)
	ErrNameAlreadyExists = errs.NewDuplicateError("role.name_already_exists", "role name already exists", nil)
)

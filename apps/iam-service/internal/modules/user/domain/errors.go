package domain

import "github.com/vtuanjsorg/monorepo/libs/go/errs"

var (
	ErrNotFound            = errs.NewNotFoundError("user.not_found", "user not found", nil)
	ErrEmailAlreadyExists  = errs.NewDuplicateError("user.email_already_exists", "email already registered", nil)
	ErrInvalidCredentials  = errs.NewUnauthorizedError("user.invalid_credentials", "invalid credentials", nil)
	ErrAccountNotActive    = errs.NewForbiddenError("user.account_not_active", "account is not active", nil)
	ErrRoleAlreadyAssigned = errs.NewDuplicateError("user.role_already_assigned", "role already assigned", nil)
	ErrRoleNotAssigned     = errs.NewConflictError("user.role_not_assigned", "role not assigned", nil)
	ErrRoleNotFound        = errs.NewNotFoundError("user.role_not_found", "role not found", nil)
)

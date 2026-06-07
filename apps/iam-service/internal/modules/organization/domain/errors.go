package domain

import "github.com/vtuanjsorg/monorepo/libs/go/errs"

var (
	ErrOrganizationNotFound   = errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	ErrOrgRoleNotFound        = errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	ErrOrgMemberNotFound      = errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	ErrOrgRoleIsSystem        = errs.NewConflictError("ORG_ROLE_IS_SYSTEM", "system roles cannot be deleted", nil)
	ErrOrgMemberAlreadyExists = errs.NewDuplicateError("ORG_MEMBER_ALREADY_EXISTS", "member already belongs to this organization", nil)
)

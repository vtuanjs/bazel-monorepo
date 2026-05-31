package domain

import "github.com/vtuanjsorg/monorepo/libs/go/errs"

var (
	ErrNotFound                = errs.NewNotFoundError("org.not_found", "organization not found", nil)
	ErrSlugAlreadyExists       = errs.NewDuplicateError("org.slug_already_exists", "organization slug already exists", nil)
	ErrMemberNotFound          = errs.NewNotFoundError("org.member_not_found", "organization member not found", nil)
	ErrMemberAlreadyExists     = errs.NewDuplicateError("org.member_already_exists", "user is already a member of this organization", nil)
	ErrInvitationNotFound      = errs.NewNotFoundError("org.invitation_not_found", "invitation not found", nil)
	ErrInvitationExpired       = errs.NewConflictError("org.invitation_expired", "invitation has expired", nil)
	ErrInvitationNotPending    = errs.NewConflictError("org.invitation_not_pending", "invitation is no longer pending", nil)
	ErrInvitationAlreadyExists = errs.NewDuplicateError("org.invitation_already_exists", "an invitation for this email already exists in the organization", nil)
)

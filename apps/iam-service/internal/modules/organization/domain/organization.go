package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// Organization represents a tenant organization.
type Organization struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Version     int
	CreatedByID *string
	UpdatedByID *string
	Code        string
	Name        string
	LogoURL     *string
	Locked      bool
	Metadata    *string // JSONB stored as string
	Address     *string
	OwnerID     *string
}

// OrgRole is a role scoped to an organization.
type OrgRole struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Version     int
	CreatedByID *string
	UpdatedByID *string
	Name        string
	IsSystem    bool
	OrgID       string
	Description *string
}

// OrgMember is a user membership record in an organization.
type OrgMember struct {
	ID            string
	CreatedAt     time.Time
	UpdatedAt     *time.Time
	DeletedAt     *time.Time
	Version       int
	CreatedByID   *string
	UpdatedByID   *string
	OrgID         string
	UserID        string
	RoleID        string
	Disabled      bool
	JobTitle      *string
	IsMainContact *bool
}

// ── Input DTOs ────────────────────────────────────────────────────

type CreateOrganizationInput struct {
	Code           string
	Name           string
	LogoURL        string
	Address        string
	Metadata       string
	AdminEmail     string
	AdminFirstName string
	AdminLastName  string
	CreatedByID    string
}

type UpdateOrganizationInput struct {
	ID          string
	Name        string
	LogoURL     string
	Address     string
	Metadata    string
	UpdatedByID string
}

type CreateOrgRoleInput struct {
	OrgID       string
	Name        string
	Description string
	CreatedByID string
}

type UpdateOrgRoleInput struct {
	OrgID       string
	RoleID      string
	Name        string
	Description string
	UpdatedByID string
}

type CreateOrgMemberInput struct {
	OrgID         string
	UserID        string
	RoleID        string
	JobTitle      string
	IsMainContact bool
	CreatedByID   string
}

type UpdateOrgMemberInput struct {
	OrgID         string
	MemberID      string
	RoleID        string
	JobTitle      string
	IsMainContact bool
	UpdatedByID   string
}

type ListOrganizationsInput struct {
	Skip  int
	Limit int
}

type ListOrgRolesInput struct {
	OrgID string
	Skip  int
	Limit int
}

type ListOrgMembersInput struct {
	OrgID string
	Skip  int
	Limit int
}

func (r *OrgRole) ValidateDelete() error {
	if r.IsSystem {
		return errs.NewConflictError("ORG_ROLE_IS_SYSTEM", "system roles cannot be deleted", nil)
	}
	return nil
}

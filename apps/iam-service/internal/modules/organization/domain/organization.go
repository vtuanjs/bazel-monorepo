package domain

import "time"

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

// OrgRole is a role within an organization.
type OrgRole struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Version     int
	CreatedByID *string
	UpdatedByID *string
	Name        string
	Group       string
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
	Name        string
	Group       string
	Description string
	CreatedByID string
}

type UpdateOrgRoleInput struct {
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
	Skip  int
	Limit int
}

type ListOrgMembersInput struct {
	OrgID string
	Skip  int
	Limit int
}

func (r *OrgRole) ValidateDelete() error {
	return nil
}

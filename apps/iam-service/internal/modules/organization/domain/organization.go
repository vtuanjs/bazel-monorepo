package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// Organization represents a tenant organization.
type Organization struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
	Version     int32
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
	Version     int32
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
	Version       int32
	CreatedByID   *string
	UpdatedByID   *string
	OrgID         string
	UserID        string
	RoleID        string
	Disabled      bool
	JobTitle      *string
	IsMainContact *bool
}

func NewOrganization(input CreateOrganizationInput) Organization {
	return Organization{
		ID:        uuid.Must(uuid.NewV7()).String(),
		Code:      input.Code,
		Name:      input.Name,
		LogoURL:   val.PtrStr(input.LogoURL),
		Address:   val.PtrStr(input.Address),
		Metadata:  val.PtrStr(input.Metadata),
		Locked:    false,
		CreatedAt: time.Now().UTC(),
	}
}

func NewOrgRole(input CreateOrgRoleInput) OrgRole {
	return OrgRole{
		ID:          uuid.Must(uuid.NewV7()).String(),
		Name:        input.Name,
		Group:       input.Group,
		Description: val.PtrStr(input.Description),
		CreatedAt:   time.Now().UTC(),
	}
}

func NewOrgMember(input CreateOrgMemberInput) OrgMember {
	isMainContact := input.IsMainContact
	return OrgMember{
		ID:            uuid.Must(uuid.NewV7()).String(),
		OrgID:         input.OrgID,
		UserID:        input.UserID,
		RoleID:        input.RoleID,
		Disabled:      false,
		JobTitle:      val.PtrStr(input.JobTitle),
		IsMainContact: &isMainContact,
		CreatedAt:     time.Now().UTC(),
	}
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
}

type UpdateOrganizationInput struct {
	ID       string
	Name     string
	LogoURL  string
	Address  string
	Metadata string
}

type CreateOrgRoleInput struct {
	Name        string
	Group       string
	Description string
}

type UpdateOrgRoleInput struct {
	RoleID      string
	Name        string
	Description string
}

type CreateOrgMemberInput struct {
	OrgID         string
	UserID        string
	RoleID        string
	JobTitle      string
	IsMainContact bool
}

type UpdateOrgMemberInput struct {
	OrgID         string
	MemberID      string
	RoleID        string
	JobTitle      string
	IsMainContact bool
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

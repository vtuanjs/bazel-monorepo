package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

// App represents an application that can be assigned to an organization.
type App struct {
	ID          string
	Description *string
}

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
	Apps        []string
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
	AppID       string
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
	RoleIDs       []string
	Disabled      bool
	JobTitle      *string
	IsMainContact *bool
	Email         string
	Name          string
}

func NewOrganization(input CreateOrganizationInput) Organization {
	apps := input.Apps
	if apps == nil {
		apps = []string{}
	}
	return Organization{
		ID:        idutil.Uuidv7(),
		Code:      input.Code,
		Name:      input.Name,
		LogoURL:   val.PtrStr(input.LogoURL),
		Address:   val.PtrStr(input.Address),
		Metadata:  val.PtrStr(input.Metadata),
		Locked:    false,
		Apps:      apps,
		CreatedAt: time.Now().UTC(),
	}
}

func NewOrgRole(input CreateOrgRoleInput) OrgRole {
	return OrgRole{
		ID:          idutil.Uuidv7(),
		Name:        input.Name,
		AppID:       input.AppID,
		Description: val.PtrStr(input.Description),
		CreatedAt:   time.Now().UTC(),
	}
}

func NewOrgMember(input CreateOrgMemberInput) OrgMember {
	isMainContact := input.IsMainContact
	return OrgMember{
		ID:            idutil.Uuidv7(),
		OrgID:         input.OrgID,
		UserID:        input.UserID,
		RoleIDs:       input.RoleIDs,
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
	Apps           []string
}

type UpdateOrganizationInput struct {
	ID       string
	Name     string
	LogoURL  string
	Address  string
	Metadata string
	Apps     []string
}

type CreateOrgRoleInput struct {
	Name        string
	AppID       string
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
	RoleIDs       []string
	JobTitle      string
	IsMainContact bool
}

type UpdateOrgMemberInput struct {
	OrgID         string
	MemberID      string
	RoleIDs       []string
	JobTitle      string
	IsMainContact bool
}

type ListOrganizationsInput struct {
	Offset int
	Limit  int
}

type ListOrgRolesInput struct {
	Offset int
	Limit  int
}

type ListOrgMembersInput struct {
	OrgID  string
	Offset int
	Limit  int
}

func (r *OrgRole) ValidateDelete() error {
	return nil
}

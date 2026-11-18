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

// NewOrganization builds a new organization created by actorID, who also
// becomes its owner.
func NewOrganization(input CreateOrganizationInput, actorID string) Organization {
	apps := input.Apps
	if apps == nil {
		apps = []string{}
	}
	return Organization{
		ID:          idutil.Uuidv7(),
		Code:        input.Code,
		Name:        input.Name,
		LogoURL:     val.PtrStr(input.LogoURL),
		Address:     val.PtrStr(input.Address),
		Metadata:    val.PtrStr(input.Metadata),
		Locked:      false,
		Apps:        apps,
		CreatedAt:   time.Now().UTC(),
		CreatedByID: &actorID,
		OwnerID:     &actorID,
	}
}

// Update applies an UpdateOrganizationInput; a nil Apps keeps the current apps.
func (o *Organization) Update(in UpdateOrganizationInput) {
	o.Name = in.Name
	o.LogoURL = val.PtrStr(in.LogoURL)
	o.Address = val.PtrStr(in.Address)
	o.Metadata = val.PtrStr(in.Metadata)
	if in.Apps != nil {
		o.Apps = in.Apps
	}
}

func (o *Organization) SoftDelete() {
	now := time.Now().UTC()
	o.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (o *Organization) MarkUpdated(actorID string) {
	now := time.Now().UTC()
	o.UpdatedAt = &now
	o.UpdatedByID = &actorID
}

func NewOrgRole(input CreateOrgRoleInput, actorID string) OrgRole {
	return OrgRole{
		ID:          idutil.Uuidv7(),
		Name:        input.Name,
		AppID:       input.AppID,
		Description: val.PtrStr(input.Description),
		CreatedAt:   time.Now().UTC(),
		CreatedByID: &actorID,
	}
}

func (r *OrgRole) Update(in UpdateOrgRoleInput) {
	r.Name = in.Name
	r.Description = val.PtrStr(in.Description)
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (r *OrgRole) MarkUpdated(actorID string) {
	now := time.Now().UTC()
	r.UpdatedAt = &now
	r.UpdatedByID = &actorID
}

// SoftDelete marks the role deleted once ValidateDelete allows it.
func (r *OrgRole) SoftDelete() error {
	if err := r.ValidateDelete(); err != nil {
		return err
	}
	now := time.Now().UTC()
	r.DeletedAt = &now
	return nil
}

func NewOrgMember(input CreateOrgMemberInput, actorID string) OrgMember {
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
		CreatedByID:   &actorID,
	}
}

func (m *OrgMember) Update(in UpdateOrgMemberInput) {
	isMainContact := in.IsMainContact
	m.RoleIDs = in.RoleIDs
	m.JobTitle = val.PtrStr(in.JobTitle)
	m.IsMainContact = &isMainContact
}

func (m *OrgMember) SoftDelete() {
	now := time.Now().UTC()
	m.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (m *OrgMember) MarkUpdated(actorID string) {
	now := time.Now().UTC()
	m.UpdatedAt = &now
	m.UpdatedByID = &actorID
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

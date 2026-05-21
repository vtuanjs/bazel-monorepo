package domain

import (
	"time"

	"github.com/google/uuid"
)

// ── Status types ──────────────────────────────────────────────────

type OrgStatus string

const (
	OrgStatusActive    OrgStatus = "active"
	OrgStatusSuspended OrgStatus = "suspended"
	OrgStatusInactive  OrgStatus = "inactive"
)

type MemberStatus string

const (
	MemberStatusActive   MemberStatus = "active"
	MemberStatusInactive MemberStatus = "inactive"
)

type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"
	InvitationStatusAccepted InvitationStatus = "accepted"
	InvitationStatusExpired  InvitationStatus = "expired"
	InvitationStatusRevoked  InvitationStatus = "revoked"
)

// ── Organization ──────────────────────────────────────────────────

type Organization struct {
	ID        string
	Name      string
	Slug      string
	ParentID  *string // nil for root orgs
	OwnerID   string
	Status    OrgStatus
	Metadata  map[string]any
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (o *Organization) IsActive() bool { return o.Status == OrgStatusActive }

func New(name, slug, ownerID string, parentID *string) *Organization {
	return &Organization{
		ID:        uuid.Must(uuid.NewV7()).String(),
		Name:      name,
		Slug:      slug,
		ParentID:  parentID,
		OwnerID:   ownerID,
		Status:    OrgStatusActive,
		Metadata:  map[string]any{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

// ── Member ────────────────────────────────────────────────────────

type Member struct {
	ID             string
	OrganizationID string
	UserID         string
	RoleID         string
	Status         MemberStatus
	JoinedAt       time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (m *Member) IsActive() bool { return m.Status == MemberStatusActive }

func NewMember(organizationID, userID, roleID string) *Member {
	now := time.Now().UTC()
	return &Member{
		ID:             uuid.Must(uuid.NewV7()).String(),
		OrganizationID: organizationID,
		UserID:         userID,
		RoleID:         roleID,
		Status:         MemberStatusActive,
		JoinedAt:       now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// ── Invitation ────────────────────────────────────────────────────

type Invitation struct {
	ID             string
	OrganizationID string
	Email          string
	RoleID         string
	InvitedBy      string
	Token          string
	Status         InvitationStatus
	ExpiresAt      time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (i *Invitation) IsExpired() bool { return time.Now().UTC().After(i.ExpiresAt) }
func (i *Invitation) IsPending() bool { return i.Status == InvitationStatusPending }

func NewInvitation(organizationID, email, roleID, invitedBy string, expiresAt time.Time) *Invitation {
	now := time.Now().UTC()
	return &Invitation{
		ID:             uuid.Must(uuid.NewV7()).String(),
		OrganizationID: organizationID,
		Email:          email,
		RoleID:         roleID,
		InvitedBy:      invitedBy,
		Token:          uuid.Must(uuid.NewV7()).String(),
		Status:         InvitationStatusPending,
		ExpiresAt:      expiresAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type Repository interface {
	// Inserts a new organization; returns ErrSlugAlreadyExists on unique slug violation.
	// impl: internal/organization/repository/postgres.go
	Save(ctx context.Context, org *Organization) error

	// Updates name, slug, status, and metadata of an organization; returns ErrSlugAlreadyExists on unique slug violation.
	// impl: internal/organization/repository/postgres.go
	Update(ctx context.Context, org *Organization) error

	// Hard-deletes an organization by ID.
	// impl: internal/organization/repository/postgres.go
	Delete(ctx context.Context, id string) error

	// Finds an organization by ID; returns ErrNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindByID(ctx context.Context, id string) (*Organization, error)

	// Finds an organization by slug; returns ErrNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindBySlug(ctx context.Context, slug string) (*Organization, error)

	// Returns true if an organization with the given slug exists.
	// impl: internal/organization/repository/postgres.go
	ExistsBySlug(ctx context.Context, slug string) (bool, error)

	// Returns a page of organizations (offset = (page-1)*limit) and the total count across all pages.
	// impl: internal/organization/repository/postgres.go
	List(ctx context.Context, page, limit int) ([]*Organization, int64, error)

	// Returns all organizations owned by the given user ID.
	// impl: internal/organization/repository/postgres.go
	ListByOwnerID(ctx context.Context, ownerID string) ([]*Organization, error)

	// Inserts a new organization member; returns ErrMemberAlreadyExists on duplicate (userID, organizationID).
	// impl: internal/organization/repository/postgres.go
	SaveMember(ctx context.Context, m *Member) error

	// Updates a member's roleID, status, and updatedAt.
	// impl: internal/organization/repository/postgres.go
	UpdateMember(ctx context.Context, m *Member) error

	// Hard-deletes an organization member by ID.
	// impl: internal/organization/repository/postgres.go
	DeleteMember(ctx context.Context, id string) error

	// Finds a member by ID; returns ErrMemberNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindMemberByID(ctx context.Context, id string) (*Member, error)

	// Finds a member by userID and organizationID; returns ErrMemberNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindMemberByUserAndOrg(ctx context.Context, userID, organizationID string) (*Member, error)

	// Returns all members of an organization.
	// impl: internal/organization/repository/postgres.go
	ListMembers(ctx context.Context, organizationID string) ([]*Member, error)

	// Inserts a new invitation; returns ErrInvitationAlreadyExists on duplicate (email, organizationID).
	// impl: internal/organization/repository/postgres.go
	SaveInvitation(ctx context.Context, inv *Invitation) error

	// Updates an invitation's status and updatedAt.
	// impl: internal/organization/repository/postgres.go
	UpdateInvitation(ctx context.Context, inv *Invitation) error

	// Finds an invitation by ID; returns ErrInvitationNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindInvitationByID(ctx context.Context, id string) (*Invitation, error)

	// Finds an invitation by its token; returns ErrInvitationNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindInvitationByToken(ctx context.Context, token string) (*Invitation, error)

	// Finds an invitation by email and organizationID; returns ErrInvitationNotFound if absent.
	// impl: internal/organization/repository/postgres.go
	FindInvitationByEmailAndOrg(ctx context.Context, email, organizationID string) (*Invitation, error)

	// Returns all invitations for an organization.
	// impl: internal/organization/repository/postgres.go
	ListInvitations(ctx context.Context, organizationID string) ([]*Invitation, error)
}

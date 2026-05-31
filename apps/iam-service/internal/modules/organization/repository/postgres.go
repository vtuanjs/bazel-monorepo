package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type organizationRepo struct{ q orgdb.Querier }

func NewPostgres(q orgdb.Querier) *organizationRepo {
	return &organizationRepo{q}
}

func organizationToDomain(row *orgdb.Organization) *domain.Organization {
	metadata := map[string]any{}
	if len(row.Metadata) > 0 {
		_ = json.Unmarshal(row.Metadata, &metadata)
	}
	return &domain.Organization{
		ID:        row.ID,
		Name:      row.Name,
		Slug:      row.Slug,
		ParentID:  row.ParentID,
		OwnerID:   row.OwnerID,
		Status:    domain.OrgStatus(row.Status),
		Metadata:  metadata,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func memberToDomain(row *orgdb.OrganizationMember) *domain.Member {
	return &domain.Member{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		UserID:         row.UserID,
		RoleID:         row.RoleID,
		Status:         domain.MemberStatus(row.Status),
		JoinedAt:       row.JoinedAt,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func invitationToDomain(row *orgdb.OrganizationInvitation) *domain.Invitation {
	return &domain.Invitation{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		Email:          row.Email,
		RoleID:         row.RoleID,
		InvitedBy:      row.InvitedBy,
		Token:          row.Token,
		Status:         domain.InvitationStatus(row.Status),
		ExpiresAt:      row.ExpiresAt,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

// ── Organization CRUD ──────────────────────────────────────────────

func (r *organizationRepo) Save(ctx context.Context, org *domain.Organization) error {
	metadata, err := json.Marshal(org.Metadata)
	if err != nil {
		return err
	}
	dbErr := r.q.InsertOrganization(ctx, orgdb.InsertOrganizationParams{
		ID:       org.ID,
		Name:     org.Name,
		Slug:     org.Slug,
		ParentID: org.ParentID,
		OwnerID:  org.OwnerID,
		Status:   string(org.Status),
		Metadata: metadata,
	})
	if dbErr != nil {
		if isUniqueViolation(dbErr) {
			return domain.ErrSlugAlreadyExists
		}
		return dbErr
	}
	return nil
}

func (r *organizationRepo) Update(ctx context.Context, org *domain.Organization) error {
	metadata, err := json.Marshal(org.Metadata)
	if err != nil {
		return err
	}
	dbErr := r.q.UpdateOrganization(ctx, orgdb.UpdateOrganizationParams{
		ID:        org.ID,
		Name:      org.Name,
		Slug:      org.Slug,
		Status:    string(org.Status),
		Metadata:  metadata,
		UpdatedAt: org.UpdatedAt,
	})
	if dbErr != nil {
		if isUniqueViolation(dbErr) {
			return domain.ErrSlugAlreadyExists
		}
		return dbErr
	}
	return nil
}

func (r *organizationRepo) Delete(ctx context.Context, id string) error {
	return r.q.DeleteOrganization(ctx, orgdb.DeleteOrganizationParams{ID: id})
}

func (r *organizationRepo) FindByID(ctx context.Context, id string) (*domain.Organization, error) {
	row, err := r.q.GetOrganizationByID(ctx, orgdb.GetOrganizationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return organizationToDomain(row), nil
}

func (r *organizationRepo) FindBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	row, err := r.q.GetOrganizationBySlug(ctx, orgdb.GetOrganizationBySlugParams{Slug: slug})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return organizationToDomain(row), nil
}

func (r *organizationRepo) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	return r.q.ExistsOrganizationBySlug(ctx, orgdb.ExistsOrganizationBySlugParams{Slug: slug})
}

func (r *organizationRepo) List(ctx context.Context, page, limit int) ([]*domain.Organization, int64, error) {
	rows, err := r.q.ListOrganizations(ctx, orgdb.ListOrganizationsParams{
		Limit:  int32(limit),
		Offset: int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.q.CountOrganizations(ctx)
	if err != nil {
		return nil, 0, err
	}
	orgs := make([]*domain.Organization, len(rows))
	for i, row := range rows {
		orgs[i] = organizationToDomain(row)
	}
	return orgs, total, nil
}

func (r *organizationRepo) ListByOwnerID(ctx context.Context, ownerID string) ([]*domain.Organization, error) {
	rows, err := r.q.ListOrganizationsByOwnerID(ctx, orgdb.ListOrganizationsByOwnerIDParams{OwnerID: ownerID})
	if err != nil {
		return nil, err
	}
	orgs := make([]*domain.Organization, len(rows))
	for i, row := range rows {
		orgs[i] = organizationToDomain(row)
	}
	return orgs, nil
}

// ── Member operations ──────────────────────────────────────────────

func (r *organizationRepo) SaveMember(ctx context.Context, m *domain.Member) error {
	dbErr := r.q.InsertOrganizationMember(ctx, orgdb.InsertOrganizationMemberParams{
		ID:             m.ID,
		OrganizationID: m.OrganizationID,
		UserID:         m.UserID,
		RoleID:         m.RoleID,
		Status:         string(m.Status),
		JoinedAt:       m.JoinedAt,
	})
	if dbErr != nil {
		if isUniqueViolation(dbErr) {
			return domain.ErrMemberAlreadyExists
		}
		return dbErr
	}
	return nil
}

func (r *organizationRepo) UpdateMember(ctx context.Context, m *domain.Member) error {
	return r.q.UpdateOrganizationMember(ctx, orgdb.UpdateOrganizationMemberParams{
		ID:        m.ID,
		RoleID:    m.RoleID,
		Status:    string(m.Status),
		UpdatedAt: m.UpdatedAt,
	})
}

func (r *organizationRepo) DeleteMember(ctx context.Context, id string) error {
	return r.q.DeleteOrganizationMember(ctx, orgdb.DeleteOrganizationMemberParams{ID: id})
}

func (r *organizationRepo) FindMemberByID(ctx context.Context, id string) (*domain.Member, error) {
	row, err := r.q.GetOrganizationMemberByID(ctx, orgdb.GetOrganizationMemberByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrMemberNotFound
	}
	return memberToDomain(row), nil
}

func (r *organizationRepo) FindMemberByUserAndOrg(ctx context.Context, userID, organizationID string) (*domain.Member, error) {
	row, err := r.q.GetOrganizationMemberByUserAndOrg(ctx, orgdb.GetOrganizationMemberByUserAndOrgParams{
		UserID:         userID,
		OrganizationID: organizationID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrMemberNotFound
	}
	return memberToDomain(row), nil
}

func (r *organizationRepo) ListMembers(ctx context.Context, organizationID string) ([]*domain.Member, error) {
	rows, err := r.q.ListOrganizationMembers(ctx, orgdb.ListOrganizationMembersParams{OrganizationID: organizationID})
	if err != nil {
		return nil, err
	}
	members := make([]*domain.Member, len(rows))
	for i, row := range rows {
		members[i] = memberToDomain(row)
	}
	return members, nil
}

// ── Invitation operations ──────────────────────────────────────────

func (r *organizationRepo) SaveInvitation(ctx context.Context, inv *domain.Invitation) error {
	dbErr := r.q.InsertOrganizationInvitation(ctx, orgdb.InsertOrganizationInvitationParams{
		ID:             inv.ID,
		OrganizationID: inv.OrganizationID,
		Email:          inv.Email,
		RoleID:         inv.RoleID,
		InvitedBy:      inv.InvitedBy,
		Token:          inv.Token,
		Status:         string(inv.Status),
		ExpiresAt:      inv.ExpiresAt,
	})
	if dbErr != nil {
		if isUniqueViolation(dbErr) {
			return domain.ErrInvitationAlreadyExists
		}
		return dbErr
	}
	return nil
}

func (r *organizationRepo) UpdateInvitation(ctx context.Context, inv *domain.Invitation) error {
	return r.q.UpdateOrganizationInvitation(ctx, orgdb.UpdateOrganizationInvitationParams{
		ID:        inv.ID,
		Status:    string(inv.Status),
		UpdatedAt: inv.UpdatedAt,
	})
}

func (r *organizationRepo) FindInvitationByID(ctx context.Context, id string) (*domain.Invitation, error) {
	row, err := r.q.GetOrganizationInvitationByID(ctx, orgdb.GetOrganizationInvitationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrInvitationNotFound
	}
	return invitationToDomain(row), nil
}

func (r *organizationRepo) FindInvitationByToken(ctx context.Context, tok string) (*domain.Invitation, error) {
	row, err := r.q.GetOrganizationInvitationByToken(ctx, orgdb.GetOrganizationInvitationByTokenParams{Token: tok})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrInvitationNotFound
	}
	return invitationToDomain(row), nil
}

func (r *organizationRepo) FindInvitationByEmailAndOrg(ctx context.Context, email, organizationID string) (*domain.Invitation, error) {
	row, err := r.q.GetOrganizationInvitationByEmailAndOrg(ctx, orgdb.GetOrganizationInvitationByEmailAndOrgParams{
		Email:          email,
		OrganizationID: organizationID,
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrInvitationNotFound
	}
	return invitationToDomain(row), nil
}

func (r *organizationRepo) ListInvitations(ctx context.Context, organizationID string) ([]*domain.Invitation, error) {
	rows, err := r.q.ListOrganizationInvitations(ctx, orgdb.ListOrganizationInvitationsParams{OrganizationID: organizationID})
	if err != nil {
		return nil, err
	}
	invitations := make([]*domain.Invitation, len(rows))
	for i, row := range rows {
		invitations[i] = invitationToDomain(row)
	}
	return invitations, nil
}

// ── helpers ────────────────────────────────────────────────────────

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

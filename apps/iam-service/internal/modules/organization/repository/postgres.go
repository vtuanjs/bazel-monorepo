package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type orgRepo struct{ q orgdb.Querier }

func NewPostgres(q orgdb.Querier) *orgRepo {
	return &orgRepo{q}
}

// ── helpers ────────────────────────────────────────────────────────

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ── Organization mappers ───────────────────────────────────────────

func orgToDomain(row *orgdb.Organization) *domain.Organization {
	var metadata *string
	if row.Metadata != nil && len(*row.Metadata) > 0 {
		s := string(*row.Metadata)
		metadata = &s
	}
	var app string
	if row.App != nil {
		app = *row.App
	}
	return &domain.Organization{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		App:         app,
		Name:        row.Name,
		LogoURL:     row.LogoUrl,
		Locked:      row.Locked,
		Metadata:    metadata,
		Address:     row.Address,
		OwnerID:     row.OwnerID,
	}
}

// ── OrgRole mapper ─────────────────────────────────────────────────

func orgRoleToDomain(row *orgdb.OrgRole) *domain.OrgRole {
	return &domain.OrgRole{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		Name:        row.Name,
		IsSystem:    row.IsSystem,
		OrgID:       row.OrgID,
		Description: row.Description,
	}
}

// ── OrgMember mapper ───────────────────────────────────────────────

func orgMemberToDomain(row *orgdb.OrgMember) *domain.OrgMember {
	return &domain.OrgMember{
		ID:            row.ID,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
		DeletedAt:     row.DeletedAt,
		Version:       int(row.Version),
		CreatedByID:   row.CreatedByID,
		UpdatedByID:   row.UpdatedByID,
		OrgID:         row.OrgID,
		UserID:        row.UserID,
		RoleID:        row.RoleID,
		Disabled:      row.Disabled,
		JobTitle:      row.JobTitle,
		IsMainContact: row.IsMainContact,
	}
}

// ── Organization CRUD ──────────────────────────────────────────────

func (r *orgRepo) CreateOrganization(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	var metadata *[]byte
	if input.Metadata != "" {
		b := []byte(input.Metadata)
		metadata = &b
	}
	row, err := r.q.InsertOrganization(ctx, orgdb.InsertOrganizationParams{
		ID:          uuid.Must(uuid.NewV7()).String(),
		CreatedByID: ptrString(input.CreatedByID),
		App:         ptrString(input.App),
		Name:        input.Name,
		LogoUrl:     ptrString(input.LogoURL),
		Locked:      false,
		Metadata:    metadata,
		Address:     ptrString(input.Address),
		OwnerID:     ptrString(input.CreatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrganizationNotFound
	}
	return orgToDomain(row), nil
}

func (r *orgRepo) GetOrganizationByID(ctx context.Context, id string) (*domain.Organization, error) {
	row, err := r.q.GetOrganizationByID(ctx, orgdb.GetOrganizationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrganizationNotFound
	}
	return orgToDomain(row), nil
}

func (r *orgRepo) UpdateOrganization(ctx context.Context, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	var metadata *[]byte
	if input.Metadata != "" {
		b := []byte(input.Metadata)
		metadata = &b
	}
	row, err := r.q.UpdateOrganization(ctx, orgdb.UpdateOrganizationParams{
		ID:          input.ID,
		Name:        input.Name,
		LogoUrl:     ptrString(input.LogoURL),
		Address:     ptrString(input.Address),
		Metadata:    metadata,
		UpdatedByID: ptrString(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrganizationNotFound
	}
	return orgToDomain(row), nil
}

func (r *orgRepo) SoftDeleteOrganization(ctx context.Context, id string, deletedByID string) (*domain.Organization, error) {
	row, err := r.q.SoftDeleteOrganization(ctx, orgdb.SoftDeleteOrganizationParams{
		ID:          id,
		UpdatedByID: ptrString(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrganizationNotFound
	}
	return orgToDomain(row), nil
}

func (r *orgRepo) ListOrganizations(ctx context.Context, input domain.ListOrganizationsInput) (*domain.ListOrganizationsResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListOrganizations(ctx, orgdb.ListOrganizationsParams{
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.q.CountOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	orgs := make([]domain.Organization, len(rows))
	for i, row := range rows {
		orgs[i] = *orgToDomain(row)
	}
	return &domain.ListOrganizationsResult{Items: orgs, Total: int(total)}, nil
}

// ── OrgRole CRUD ───────────────────────────────────────────────────

func (r *orgRepo) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
	row, err := r.q.InsertOrgRole(ctx, orgdb.InsertOrgRoleParams{
		CreatedByID: ptrString(input.CreatedByID),
		Name:        input.Name,
		OrgID:       input.OrgID,
		Description: ptrString(input.Description),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgRoleNotFound
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) GetOrgRoleByID(ctx context.Context, orgID, roleID string) (*domain.OrgRole, error) {
	row, err := r.q.GetOrgRoleByID(ctx, orgdb.GetOrgRoleByIDParams{ID: roleID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgRoleNotFound
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	row, err := r.q.UpdateOrgRole(ctx, orgdb.UpdateOrgRoleParams{
		ID:          input.RoleID,
		OrgID:       input.OrgID,
		Name:        input.Name,
		Description: ptrString(input.Description),
		UpdatedByID: ptrString(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgRoleNotFound
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) SoftDeleteOrgRole(ctx context.Context, orgID, roleID string, deletedByID string) (*domain.OrgRole, error) {
	row, err := r.q.SoftDeleteOrgRole(ctx, orgdb.SoftDeleteOrgRoleParams{
		ID:          roleID,
		OrgID:       orgID,
		UpdatedByID: ptrString(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgRoleNotFound
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) ListOrgRoles(ctx context.Context, input domain.ListOrgRolesInput) (*domain.ListOrgRolesResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListOrgRoles(ctx, orgdb.ListOrgRolesParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.q.CountOrgRoles(ctx, orgdb.CountOrgRolesParams{OrgID: input.OrgID})
	if err != nil {
		return nil, err
	}
	roles := make([]domain.OrgRole, len(rows))
	for i, row := range rows {
		roles[i] = *orgRoleToDomain(row)
	}
	return &domain.ListOrgRolesResult{Items: roles, Total: int(total)}, nil
}

// ── OrgMember CRUD ─────────────────────────────────────────────────

func (r *orgRepo) CreateOrgMember(ctx context.Context, input domain.CreateOrgMemberInput) (*domain.OrgMember, error) {
	isMainContact := input.IsMainContact
	row, err := r.q.InsertOrgMember(ctx, orgdb.InsertOrgMemberParams{
		CreatedByID:   ptrString(input.CreatedByID),
		OrgID:         input.OrgID,
		UserID:        input.UserID,
		RoleID:        input.RoleID,
		JobTitle:      ptrString(input.JobTitle),
		IsMainContact: &isMainContact,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrOrgMemberAlreadyExists
		}
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgMemberNotFound
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) GetOrgMemberByID(ctx context.Context, orgID, memberID string) (*domain.OrgMember, error) {
	row, err := r.q.GetOrgMemberByID(ctx, orgdb.GetOrgMemberByIDParams{ID: memberID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgMemberNotFound
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) UpdateOrgMember(ctx context.Context, input domain.UpdateOrgMemberInput) (*domain.OrgMember, error) {
	isMainContact := input.IsMainContact
	row, err := r.q.UpdateOrgMember(ctx, orgdb.UpdateOrgMemberParams{
		ID:            input.MemberID,
		OrgID:         input.OrgID,
		RoleID:        input.RoleID,
		JobTitle:      ptrString(input.JobTitle),
		IsMainContact: &isMainContact,
		UpdatedByID:   ptrString(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgMemberNotFound
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) SoftDeleteOrgMember(ctx context.Context, orgID, memberID string, deletedByID string) (*domain.OrgMember, error) {
	row, err := r.q.SoftDeleteOrgMember(ctx, orgdb.SoftDeleteOrgMemberParams{
		ID:          memberID,
		OrgID:       orgID,
		UpdatedByID: ptrString(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrOrgMemberNotFound
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) ListOrgMembers(ctx context.Context, input domain.ListOrgMembersInput) (*domain.ListOrgMembersResult, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListOrgMembers(ctx, orgdb.ListOrgMembersParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Skip),
	})
	if err != nil {
		return nil, err
	}
	total, err := r.q.CountOrgMembers(ctx, orgdb.CountOrgMembersParams{OrgID: input.OrgID})
	if err != nil {
		return nil, err
	}
	members := make([]domain.OrgMember, len(rows))
	for i, row := range rows {
		members[i] = *orgMemberToDomain(row)
	}
	return &domain.ListOrgMembersResult{Items: members, Total: int(total)}, nil
}

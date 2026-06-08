package repository

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type orgRepo struct{ q orgdb.Querier }

func NewPostgres(q orgdb.Querier) *orgRepo {
	return &orgRepo{q}
}

// ── Organization mappers ───────────────────────────────────────────

func orgToDomain(row *orgdb.Organization) *domain.Organization {
	var metadata *string
	if row.Metadata != nil && len(*row.Metadata) > 0 {
		s := string(*row.Metadata)
		metadata = &s
	}
	return &domain.Organization{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		Code:        row.Code,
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
		CreatedByID: val.PtrStr(input.CreatedByID),
		Code:        input.Code,
		Name:        input.Name,
		LogoUrl:     val.PtrStr(input.LogoURL),
		Locked:      false,
		Metadata:    metadata,
		Address:     val.PtrStr(input.Address),
		OwnerID:     val.PtrStr(input.CreatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	return orgToDomain(row), nil
}

func (r *orgRepo) GetOrganizationByIDForWrite(ctx context.Context, id string) (*domain.Organization, error) {
	row, err := r.q.GetOrganizationByIDForWrite(ctx, orgdb.GetOrganizationByIDForWriteParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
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
		LogoUrl:     val.PtrStr(input.LogoURL),
		Address:     val.PtrStr(input.Address),
		Metadata:    metadata,
		UpdatedByID: val.PtrStr(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	return orgToDomain(row), nil
}

func (r *orgRepo) SoftDeleteOrganization(ctx context.Context, id string, deletedByID string) (*domain.Organization, error) {
	row, err := r.q.SoftDeleteOrganization(ctx, orgdb.SoftDeleteOrganizationParams{
		ID:          id,
		UpdatedByID: val.PtrStr(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	return orgToDomain(row), nil
}

// ── OrgRole CRUD ───────────────────────────────────────────────────

func (r *orgRepo) CreateOrgRole(ctx context.Context, input domain.CreateOrgRoleInput) (*domain.OrgRole, error) {
	row, err := r.q.InsertOrgRole(ctx, orgdb.InsertOrgRoleParams{
		CreatedByID: val.PtrStr(input.CreatedByID),
		Name:        input.Name,
		OrgID:       input.OrgID,
		Description: val.PtrStr(input.Description),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) GetOrgRoleByIDForWrite(ctx context.Context, orgID, roleID string) (*domain.OrgRole, error) {
	row, err := r.q.GetOrgRoleByIDForWrite(ctx, orgdb.GetOrgRoleByIDForWriteParams{ID: roleID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) UpdateOrgRole(ctx context.Context, input domain.UpdateOrgRoleInput) (*domain.OrgRole, error) {
	row, err := r.q.UpdateOrgRole(ctx, orgdb.UpdateOrgRoleParams{
		ID:          input.RoleID,
		OrgID:       input.OrgID,
		Name:        input.Name,
		Description: val.PtrStr(input.Description),
		UpdatedByID: val.PtrStr(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	return orgRoleToDomain(row), nil
}

func (r *orgRepo) SoftDeleteOrgRole(ctx context.Context, orgID, roleID string, deletedByID string) (*domain.OrgRole, error) {
	row, err := r.q.SoftDeleteOrgRole(ctx, orgdb.SoftDeleteOrgRoleParams{
		ID:          roleID,
		OrgID:       orgID,
		UpdatedByID: val.PtrStr(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	return orgRoleToDomain(row), nil
}

// ── OrgMember CRUD ─────────────────────────────────────────────────

func (r *orgRepo) CreateOrgMember(ctx context.Context, input domain.CreateOrgMemberInput) (*domain.OrgMember, error) {
	isMainContact := input.IsMainContact
	row, err := r.q.InsertOrgMember(ctx, orgdb.InsertOrgMemberParams{
		CreatedByID:   val.PtrStr(input.CreatedByID),
		OrgID:         input.OrgID,
		UserID:        input.UserID,
		RoleID:        input.RoleID,
		JobTitle:      val.PtrStr(input.JobTitle),
		IsMainContact: &isMainContact,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ORG_MEMBER_ALREADY_EXISTS", "member already belongs to this organization", nil)
		}
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) GetOrgMemberByIDForWrite(ctx context.Context, orgID, memberID string) (*domain.OrgMember, error) {
	row, err := r.q.GetOrgMemberByIDForWrite(ctx, orgdb.GetOrgMemberByIDForWriteParams{ID: memberID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) UpdateOrgMember(ctx context.Context, input domain.UpdateOrgMemberInput) (*domain.OrgMember, error) {
	isMainContact := input.IsMainContact
	row, err := r.q.UpdateOrgMember(ctx, orgdb.UpdateOrgMemberParams{
		ID:            input.MemberID,
		OrgID:         input.OrgID,
		RoleID:        input.RoleID,
		JobTitle:      val.PtrStr(input.JobTitle),
		IsMainContact: &isMainContact,
		UpdatedByID:   val.PtrStr(input.UpdatedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	return orgMemberToDomain(row), nil
}

func (r *orgRepo) SoftDeleteOrgMember(ctx context.Context, orgID, memberID string, deletedByID string) (*domain.OrgMember, error) {
	row, err := r.q.SoftDeleteOrgMember(ctx, orgdb.SoftDeleteOrgMemberParams{
		ID:          memberID,
		OrgID:       orgID,
		UpdatedByID: val.PtrStr(deletedByID),
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	return orgMemberToDomain(row), nil
}

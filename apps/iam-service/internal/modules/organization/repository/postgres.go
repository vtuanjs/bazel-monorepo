package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type orgRepo struct {
	db database.DB
	q  orgdb.Querier
}

func NewPostgres(db database.DB) domain.OrgRepository {
	return &orgRepo{db: db, q: orgdb.New()}
}

func (r *orgRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

// ── Organization mappers ───────────────────────────────────────────

func orgToDomain(row orgdb.Organization) domain.Organization {
	var metadata *string
	if row.Metadata != nil && len(*row.Metadata) > 0 {
		s := string(*row.Metadata)
		metadata = &s
	}
	return domain.Organization{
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

func orgRoleToDomain(row orgdb.Role) domain.OrgRole {
	return domain.OrgRole{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     int(row.Version),
		CreatedByID: row.CreatedByID,
		UpdatedByID: row.UpdatedByID,
		Name:        row.Name,
		Group:       row.Group,
		Description: row.Description,
	}
}

// ── OrgMember mapper ───────────────────────────────────────────────

func orgMemberToDomain(row orgdb.OrgMember) domain.OrgMember {
	return domain.OrgMember{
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

func (r *orgRepo) GetOrganizationByIDForCmd(ctx context.Context, id string) (*domain.Organization, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrganizationByIDForCmd(ctx, db, orgdb.GetOrganizationByIDForCmdParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	result := orgToDomain(*row)
	return &result, nil
}

func (r *orgRepo) SaveOrganization(ctx context.Context, org *domain.Organization) (*domain.Organization, error) {
	db := r.getDB(ctx)
	if org.ID == "" {
		org.ID = uuid.Must(uuid.NewV7()).String()
	}
	var metadata *[]byte
	if org.Metadata != nil && len(*org.Metadata) > 0 {
		b := []byte(*org.Metadata)
		metadata = &b
	}
	row, err := r.q.SaveOrganization(ctx, db, orgdb.SaveOrganizationParams{
		ID:          org.ID,
		Code:        org.Code,
		Name:        org.Name,
		LogoUrl:     org.LogoURL,
		Locked:      org.Locked,
		Metadata:    metadata,
		Address:     org.Address,
		OwnerID:     org.OwnerID,
		CreatedByID: org.CreatedByID,
		UpdatedByID: org.UpdatedByID,
		DeletedAt:   org.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ORGANIZATION_CODE_ALREADY_EXISTS", "organization code already exists", nil)
		}
		return nil, err
	}
	result := orgToDomain(*row)
	return &result, nil
}

// ── OrgRole CRUD ───────────────────────────────────────────────────

func (r *orgRepo) GetOrgRoleByIDForCmd(ctx context.Context, id string) (*domain.OrgRole, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgRoleByIDForCmd(ctx, db, orgdb.GetOrgRoleByIDForCmdParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	result := orgRoleToDomain(*row)
	return &result, nil
}

func (r *orgRepo) SaveOrgRole(ctx context.Context, role *domain.OrgRole) (*domain.OrgRole, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveOrgRole(ctx, db, orgdb.SaveOrgRoleParams{
		ID:          role.ID,
		Name:        role.Name,
		Group:       role.Group,
		Description: role.Description,
		CreatedByID: role.CreatedByID,
		UpdatedByID: role.UpdatedByID,
		DeletedAt:   role.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ORG_ROLE_NAME_ALREADY_EXISTS", "org role name already exists", nil)
		}
		return nil, err
	}
	result := orgRoleToDomain(*row)
	return &result, nil
}

// ── OrgMember CRUD ─────────────────────────────────────────────────

func (r *orgRepo) GetOrgMemberByIDForCmd(ctx context.Context, id string) (*domain.OrgMember, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgMemberByIDForCmd(ctx, db, orgdb.GetOrgMemberByIDForCmdParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	result := orgMemberToDomain(*row)
	return &result, nil
}

func (r *orgRepo) SaveOrgMember(ctx context.Context, member *domain.OrgMember) (*domain.OrgMember, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveOrgMember(ctx, db, orgdb.SaveOrgMemberParams{
		ID:            member.ID,
		OrgID:         member.OrgID,
		UserID:        member.UserID,
		RoleID:        member.RoleID,
		Disabled:      member.Disabled,
		JobTitle:      member.JobTitle,
		IsMainContact: member.IsMainContact,
		CreatedByID:   member.CreatedByID,
		UpdatedByID:   member.UpdatedByID,
		DeletedAt:     member.DeletedAt,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, errs.NewDuplicateError("ORG_MEMBER_ALREADY_EXISTS", "member already belongs to this organization", nil)
		}
		return nil, err
	}
	result := orgMemberToDomain(*row)
	return &result, nil
}

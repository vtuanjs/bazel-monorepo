package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
)

type orgRepo struct {
	db database.Pool
	q  orgdb.Querier
}

func NewPostgres(db database.Pool) domain.OrgRepository {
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
		Version:     row.Version,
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

func orgMetadataBytes(metadata *string) *[]byte {
	if metadata != nil && len(*metadata) > 0 {
		b := []byte(*metadata)
		return &b
	}
	return nil
}

// ── OrgRole mapper ─────────────────────────────────────────────────

func orgRoleToDomain(row orgdb.Role) domain.OrgRole {
	return domain.OrgRole{
		ID:          row.ID,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		Version:     row.Version,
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
		Version:       row.Version,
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

func (r *orgRepo) GetOrganizationByID(ctx context.Context, id string) (*domain.Organization, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrganizationByID(ctx, db, orgdb.GetOrganizationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	result := orgToDomain(*row)
	return &result, nil
}

func (r *orgRepo) InsertOrganization(ctx context.Context, org *domain.Organization) (*domain.Organization, error) {
	db := r.getDB(ctx)
	row, err := r.q.SaveOrganization(ctx, db, orgdb.SaveOrganizationParams{
		ID:          org.ID,
		Code:        org.Code,
		Name:        org.Name,
		LogoUrl:     org.LogoURL,
		Locked:      org.Locked,
		Metadata:    orgMetadataBytes(org.Metadata),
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

func (r *orgRepo) RetryUpdateOrganization(ctx context.Context, id string, mutateFn func(*domain.Organization) error) (*domain.Organization, error) {
	var result *domain.Organization
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		org, err := r.GetOrganizationByID(ctx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(org); err != nil {
			return err // business rule failed, don't retry
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateOrganization(txCtx, txFromCtx, orgdb.UpdateOrganizationParams{
			ID:          org.ID,
			Code:        org.Code,
			Name:        org.Name,
			LogoUrl:     org.LogoURL,
			Locked:      org.Locked,
			Metadata:    orgMetadataBytes(org.Metadata),
			Address:     org.Address,
			OwnerID:     org.OwnerID,
			UpdatedByID: org.UpdatedByID,
			DeletedAt:   org.DeletedAt,
			Version:     org.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("ORGANIZATION_UPDATE_CONFLICT", "organization was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ORGANIZATION_CODE_ALREADY_EXISTS", "organization code already exists", nil)
			}
			return err
		}

		mapper := orgToDomain(*updated)
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ── OrgRole CRUD ───────────────────────────────────────────────────

func (r *orgRepo) GetOrgRoleByID(ctx context.Context, id string) (*domain.OrgRole, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgRoleByID(ctx, db, orgdb.GetOrgRoleByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	result := orgRoleToDomain(*row)
	return &result, nil
}

func (r *orgRepo) InsertOrgRole(ctx context.Context, role *domain.OrgRole) (*domain.OrgRole, error) {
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

func (r *orgRepo) RetryUpdateOrgRole(ctx context.Context, id string, mutateFn func(*domain.OrgRole) error) (*domain.OrgRole, error) {
	var result *domain.OrgRole
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		role, err := r.GetOrgRoleByID(ctx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(role); err != nil {
			return err // business rule failed, don't retry
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateOrgRole(txCtx, txFromCtx, orgdb.UpdateOrgRoleParams{
			ID:          role.ID,
			Name:        role.Name,
			Group:       role.Group,
			Description: role.Description,
			UpdatedByID: role.UpdatedByID,
			DeletedAt:   role.DeletedAt,
			Version:     role.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("ORG_ROLE_UPDATE_CONFLICT", "org role was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ORG_ROLE_NAME_ALREADY_EXISTS", "org role name already exists", nil)
			}
			return err
		}

		mapper := orgRoleToDomain(*updated)
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ── OrgMember CRUD ─────────────────────────────────────────────────

func (r *orgRepo) GetOrgMemberByID(ctx context.Context, id string) (*domain.OrgMember, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetOrgMemberByIDOnly(ctx, db, orgdb.GetOrgMemberByIDOnlyParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	result := orgMemberToDomain(*row)
	return &result, nil
}

func (r *orgRepo) InsertOrgMember(ctx context.Context, member *domain.OrgMember) (*domain.OrgMember, error) {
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

func (r *orgRepo) RetryUpdateOrgMember(ctx context.Context, id string, mutateFn func(*domain.OrgMember) error) (*domain.OrgMember, error) {
	var result *domain.OrgMember
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		member, err := r.GetOrgMemberByID(ctx, id)
		if err != nil {
			return err
		}

		if err := mutateFn(member); err != nil {
			return err // business rule failed, don't retry
		}

		txFromCtx := transaction.TxFromCtx(txCtx)
		updated, err := r.q.UpdateOrgMember(txCtx, txFromCtx, orgdb.UpdateOrgMemberParams{
			ID:            member.ID,
			RoleID:        member.RoleID,
			Disabled:      member.Disabled,
			JobTitle:      member.JobTitle,
			IsMainContact: member.IsMainContact,
			UpdatedByID:   member.UpdatedByID,
			DeletedAt:     member.DeletedAt,
			Version:       member.Version,
		})
		if err != nil {
			if errors.Is(err, database.ErrNoRows) {
				return errs.NewConflictError("ORG_MEMBER_UPDATE_CONFLICT", "org member was updated by another transaction, please retry", nil)
			}
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ORG_MEMBER_ALREADY_EXISTS", "member already belongs to this organization", nil)
			}
			return err
		}

		mapper := orgMemberToDomain(*updated)
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

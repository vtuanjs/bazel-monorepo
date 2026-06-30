package repository

import (
	"context"
	"errors"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
	"github.com/vtuanjsorg/monorepo/libs/go/val"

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
	apps := row.Apps
	if apps == nil {
		apps = []string{}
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
		Apps:        apps,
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
		AppID:       val.DerefStr(row.AppID),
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
		Apps:        org.Apps,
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
			Apps:        org.Apps,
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
		AppID:       val.PtrStr(role.AppID),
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
			AppID:       val.PtrStr(role.AppID),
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
	roleIDs, err := r.q.ListRoleIDsByMember(ctx, db, orgdb.ListRoleIDsByMemberParams{OrgMemberID: result.ID})
	if err != nil {
		return nil, err
	}
	result.RoleIDs = roleIDs
	return &result, nil
}

func (r *orgRepo) InsertOrgMember(ctx context.Context, member *domain.OrgMember) (*domain.OrgMember, error) {
	var result *domain.OrgMember
	err := transaction.WithTx(ctx, r.db, func(txCtx context.Context) error {
		tx := transaction.TxFromCtx(txCtx)
		row, err := r.q.SaveOrgMember(txCtx, tx, orgdb.SaveOrgMemberParams{
			ID:            member.ID,
			OrgID:         member.OrgID,
			UserID:        member.UserID,
			Disabled:      member.Disabled,
			JobTitle:      member.JobTitle,
			IsMainContact: member.IsMainContact,
			CreatedByID:   member.CreatedByID,
			UpdatedByID:   member.UpdatedByID,
			DeletedAt:     member.DeletedAt,
		})
		if err != nil {
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ORG_MEMBER_ALREADY_EXISTS", "member already belongs to this organization", nil)
			}
			return err
		}
		if err := r.replaceMemberRoles(txCtx, tx, member); err != nil {
			return err
		}
		m := orgMemberToDomain(*row)
		m.RoleIDs = member.RoleIDs
		result = &m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// replaceMemberRoles soft-deletes a member's active role assignments and inserts
// the set in member.RoleIDs, so the junction reflects exactly the desired roles.
// Caller must run it inside the same transaction as the org_members write.
func (r *orgRepo) replaceMemberRoles(ctx context.Context, tx database.DBTX, member *domain.OrgMember) error {
	actor := member.UpdatedByID
	if actor == nil {
		actor = member.CreatedByID
	}
	if err := r.q.SoftDeleteOrgMemberRolesByMember(ctx, tx, orgdb.SoftDeleteOrgMemberRolesByMemberParams{
		OrgMemberID: member.ID,
		UpdatedByID: actor,
	}); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(member.RoleIDs))
	for _, roleID := range member.RoleIDs {
		if _, ok := seen[roleID]; ok {
			continue
		}
		seen[roleID] = struct{}{}
		if err := r.q.InsertOrgMemberRole(ctx, tx, orgdb.InsertOrgMemberRoleParams{
			ID:          idutil.Uuidv7(),
			OrgMemberID: member.ID,
			RoleID:      roleID,
			CreatedByID: actor,
			UpdatedByID: actor,
		}); err != nil {
			if database.IsUniqueViolation(err) {
				return errs.NewDuplicateError("ORG_MEMBER_ROLE_ALREADY_EXISTS", "role already assigned to member", nil)
			}
			return err
		}
	}
	return nil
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

		// On soft delete, cascade-remove the member's role assignments; otherwise
		// replace them with the desired set the mutation left on member.RoleIDs.
		if member.DeletedAt != nil {
			if err := r.q.SoftDeleteOrgMemberRolesByMember(txCtx, txFromCtx, orgdb.SoftDeleteOrgMemberRolesByMemberParams{
				OrgMemberID: member.ID,
				UpdatedByID: member.UpdatedByID,
			}); err != nil {
				return err
			}
		} else if err := r.replaceMemberRoles(txCtx, txFromCtx, member); err != nil {
			return err
		}

		mapper := orgMemberToDomain(*updated)
		mapper.RoleIDs = member.RoleIDs
		result = &mapper
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

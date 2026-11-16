package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

func (q *query) GetOrganization(ctx context.Context, id string) (*domain.Organization, error) {
	row, err := q.querier.GetOrganizationByID(ctx, q.getDB(ctx), orgdb.GetOrganizationByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORGANIZATION_NOT_FOUND", "organization not found", nil)
	}
	result := orgToDomain(*row)
	return &result, nil
}

func (q *query) ListOrganizations(ctx context.Context, input domain.ListOrganizationsInput) ([]*domain.Organization, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrganizations(ctx, q.getDB(ctx), orgdb.ListOrganizationsParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrganizations(ctx, q.getDB(ctx))
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.Organization, len(rows))
	for i, r := range rows {
		v := orgToDomain(r)
		out[i] = &v
	}
	return out, total, nil
}

func (q *query) GetOrgRole(ctx context.Context, _, roleID string) (*domain.OrgRole, error) {
	row, err := q.querier.GetOrgRoleByID(ctx, q.getDB(ctx), orgdb.GetOrgRoleByIDParams{ID: roleID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_ROLE_NOT_FOUND", "org role not found", nil)
	}
	result := orgRoleToDomain(*row)
	return &result, nil
}

func (q *query) ListOrgRoles(ctx context.Context, input domain.ListOrgRolesInput) ([]*domain.OrgRole, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrgRoles(ctx, q.getDB(ctx), orgdb.ListOrgRolesParams{
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrgRoles(ctx, q.getDB(ctx))
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.OrgRole, len(rows))
	for i, r := range rows {
		v := orgRoleToDomain(r)
		out[i] = &v
	}
	return out, total, nil
}

func (q *query) GetOrgMember(ctx context.Context, orgID, memberID string) (*domain.OrgMember, error) {
	row, err := q.querier.GetOrgMemberByID(ctx, q.getDB(ctx), orgdb.GetOrgMemberByIDParams{ID: memberID, OrgID: orgID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("ORG_MEMBER_NOT_FOUND", "org member not found", nil)
	}
	result := orgMemberToDomain(*row)
	roleIDs, err := q.querier.ListRoleIDsByMember(ctx, q.getDB(ctx), orgdb.ListRoleIDsByMemberParams{OrgMemberID: result.ID})
	if err != nil {
		return nil, err
	}
	result.RoleIDs = roleIDs
	return &result, nil
}

func (q *query) ListOrgMembers(ctx context.Context, input domain.ListOrgMembersInput) ([]*domain.OrgMember, int64, error) {
	limit := int32(input.Limit)
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.querier.ListOrgMembers(ctx, q.getDB(ctx), orgdb.ListOrgMembersParams{
		OrgID:  input.OrgID,
		Limit:  limit,
		Offset: int32(input.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.querier.CountOrgMembers(ctx, q.getDB(ctx), orgdb.CountOrgMembersParams{OrgID: input.OrgID})
	if err != nil {
		return nil, 0, err
	}
	out := make([]*domain.OrgMember, len(rows))
	for i, r := range rows {
		v := orgMemberListRowToDomain(r)
		roleIDs, err := q.querier.ListRoleIDsByMember(ctx, q.getDB(ctx), orgdb.ListRoleIDsByMemberParams{OrgMemberID: v.ID})
		if err != nil {
			return nil, 0, err
		}
		v.RoleIDs = roleIDs
		out[i] = &v
	}
	return out, total, nil
}

func (q *query) ListApps(ctx context.Context) ([]*domain.App, error) {
	rows, err := q.querier.ListApps(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*domain.App, len(rows))
	for i, r := range rows {
		v := appToDomain(r)
		out[i] = &v
	}
	return out, nil
}

func appToDomain(row orgdb.ListAppsRow) domain.App {
	return domain.App{
		ID:          row.ID,
		Description: row.Description,
	}
}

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
		Apps:        row.Apps,
	}
}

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

func orgMemberListRowToDomain(row orgdb.ListOrgMembersRow) domain.OrgMember {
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
		Email:         row.UserEmail,
		Name:          row.UserName,
	}
}

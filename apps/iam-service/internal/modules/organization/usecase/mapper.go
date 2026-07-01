package usecase

import (
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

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

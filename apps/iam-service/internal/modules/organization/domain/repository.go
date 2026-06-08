//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgRepository interface {
	// Organizations
	CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*Organization, error)
	GetOrganizationByIDForWrite(ctx context.Context, id string) (*Organization, error)
	UpdateOrganization(ctx context.Context, input UpdateOrganizationInput) (*Organization, error)
	SoftDeleteOrganization(ctx context.Context, id string, deletedByID string) (*Organization, error)
	// OrgRoles
	CreateOrgRole(ctx context.Context, input CreateOrgRoleInput) (*OrgRole, error)
	GetOrgRoleByIDForWrite(ctx context.Context, orgID, roleID string) (*OrgRole, error)
	UpdateOrgRole(ctx context.Context, input UpdateOrgRoleInput) (*OrgRole, error)
	SoftDeleteOrgRole(ctx context.Context, orgID, roleID string, deletedByID string) (*OrgRole, error)
	// OrgMembers
	CreateOrgMember(ctx context.Context, input CreateOrgMemberInput) (*OrgMember, error)
	GetOrgMemberByIDForWrite(ctx context.Context, orgID, memberID string) (*OrgMember, error)
	UpdateOrgMember(ctx context.Context, input UpdateOrgMemberInput) (*OrgMember, error)
	SoftDeleteOrgMember(ctx context.Context, orgID, memberID string, deletedByID string) (*OrgMember, error)
}

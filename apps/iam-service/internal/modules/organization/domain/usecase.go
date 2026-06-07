//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgCommandPort interface {
	CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*Organization, error)
	UpdateOrganization(ctx context.Context, input UpdateOrganizationInput) (*Organization, error)
	DeleteOrganization(ctx context.Context, id string, deletedByID string) (*Organization, error)
	CreateOrgRole(ctx context.Context, input CreateOrgRoleInput) (*OrgRole, error)
	UpdateOrgRole(ctx context.Context, input UpdateOrgRoleInput) (*OrgRole, error)
	DeleteOrgRole(ctx context.Context, orgID, roleID string, deletedByID string) (*OrgRole, error)
	CreateOrgMember(ctx context.Context, input CreateOrgMemberInput) (*OrgMember, error)
	UpdateOrgMember(ctx context.Context, input UpdateOrgMemberInput) (*OrgMember, error)
	DeleteOrgMember(ctx context.Context, orgID, memberID string, deletedByID string) (*OrgMember, error)
}

type OrgQueryPort interface {
	GetOrganization(ctx context.Context, id string) (*Organization, error)
	ListOrganizations(ctx context.Context, input ListOrganizationsInput) (*ListOrganizationsResult, error)
	GetOrgRole(ctx context.Context, orgID, roleID string) (*OrgRole, error)
	ListOrgRoles(ctx context.Context, input ListOrgRolesInput) (*ListOrgRolesResult, error)
	GetOrgMember(ctx context.Context, orgID, memberID string) (*OrgMember, error)
	ListOrgMembers(ctx context.Context, input ListOrgMembersInput) (*ListOrgMembersResult, error)
}

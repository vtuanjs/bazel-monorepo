//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgRepository interface {
	// Organizations
	GetOrganizationByIDForCmd(ctx context.Context, id string) (*Organization, error)
	SaveOrganization(ctx context.Context, org *Organization) (*Organization, error)
	// OrgRoles
	GetOrgRoleByIDForCmd(ctx context.Context, id string) (*OrgRole, error)
	SaveOrgRole(ctx context.Context, role *OrgRole) (*OrgRole, error)
	// OrgMembers
	GetOrgMemberByIDForCmd(ctx context.Context, id string) (*OrgMember, error)
	SaveOrgMember(ctx context.Context, member *OrgMember) (*OrgMember, error)
}

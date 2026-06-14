//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type OrgRepository interface {
	// Organizations
	GetOrganizationByID(ctx context.Context, id string) (*Organization, error)
	InsertOrganization(ctx context.Context, org *Organization) (*Organization, error)
	RetryUpdateOrganization(ctx context.Context, id string, mutateFn func(*Organization) error) (*Organization, error)
	// OrgRoles
	GetOrgRoleByID(ctx context.Context, id string) (*OrgRole, error)
	InsertOrgRole(ctx context.Context, role *OrgRole) (*OrgRole, error)
	RetryUpdateOrgRole(ctx context.Context, id string, mutateFn func(*OrgRole) error) (*OrgRole, error)
	// OrgMembers
	GetOrgMemberByID(ctx context.Context, id string) (*OrgMember, error)
	InsertOrgMember(ctx context.Context, member *OrgMember) (*OrgMember, error)
	RetryUpdateOrgMember(ctx context.Context, id string, mutateFn func(*OrgMember) error) (*OrgMember, error)
}

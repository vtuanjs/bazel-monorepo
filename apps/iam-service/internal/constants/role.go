package constants

type Role string

const (
	RoleInternalAdmin Role = "INTERNAL_ADMIN"
	RoleOrgWrite      Role = "ORG_WRITE"
	RoleOrgRead       Role = "ORG_READ"
)

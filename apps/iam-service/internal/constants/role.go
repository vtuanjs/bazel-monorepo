package constants

type Role string

const (
	RoleAdmin    Role = "INTERNAL_ADMIN"
	RoleViewer   Role = "INTERNAL_VIEWER"
	RoleOperator Role = "INTERNAL_OPERATOR"
	RoleUser     Role = "USER"
)

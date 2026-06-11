package constants

type Role string

const (
	RoleAdmin    Role = "INTERNAL_ADMIN"
	RoleViewer   Role = "INTERNAL_VIEWER"
	RoleOperator Role = "INTERNAL_OPERATOR"
	RoleUser     Role = "USER"

	// From environment variable, not stored in DB
	SecretWeb     Role = "SECRET_WEB"
	SecretService Role = "SECRET_SERVICE"
)

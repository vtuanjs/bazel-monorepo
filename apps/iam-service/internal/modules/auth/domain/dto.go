package domain

type LoginInput struct {
	Username string // email
	Password string
}

type LoginOutput struct {
	Code    string
	Expired int64 // Unix ms
}

type DirectLoginOutput struct {
	ID                  string
	Name                string
	Email               string
	Token               string
	Expired             int64
	Role                string
	ChangePassRequired  bool
	RefreshToken        string
	RefreshTokenExpired int64
	Orgs                []OrgSummary
}

type OrgSummary struct {
	ID      string
	Name    string
	Code    string
	LogoURL string
}

type LoginByCodeOutput struct {
	ID                  string
	Name                string
	Email               string
	Token               string
	Expired             int64
	Role                string
	ChangePassRequired  bool
	RefreshToken        string
	RefreshTokenExpired int64
	Orgs                []OrgSummary
}

type GenerateTokenOutput struct {
	AccessToken           string
	AccessTokenExpiresAt  int64
	RefreshToken          string
	RefreshTokenExpiresAt int64
}

type ExchangeTokenInput struct {
	AccessToken string
	OrgCode     string
}

type ExchangeTokenOutput struct {
	AccessToken           string
	AccessTokenExpiresAt  int64 // Unix ms
	RefreshToken          string
	RefreshTokenExpiresAt int64 // Unix ms
}

type LogoutInput struct {
	RefreshToken string
}

type AuthenticateOutput struct {
	UserID   string
	JTI      string
	Role     string
	OrgID    string
	OrgCode  string
	OrgRoles []string
}

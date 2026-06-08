package domain

type LoginInput struct {
	Username string // email
	Password string
}

type LoginOutput struct {
	ID                 string
	Name               string
	Email              string
	Token              string // access token
	Expired            int64  // Unix ms
	Role               string
	ChangePassRequired bool
}

type LoginCodeOutput struct {
	Code    string
	Expired int64 // Unix ms
}

type RefreshLoginOutput struct {
	ID                  string
	Name                string
	Email               string
	Token               string
	Expired             int64
	Role                string
	ChangePassRequired  bool
	RefreshToken        string
	RefreshTokenExpired int64
}

type GenerateTokenOutput struct {
	AccessToken           string
	AccessTokenExpiresAt  int64
	RefreshToken          string
	RefreshTokenExpiresAt int64
}

type LogoutInput struct {
	RefreshToken string
}

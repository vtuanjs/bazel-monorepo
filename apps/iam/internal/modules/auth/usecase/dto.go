package usecase

type LoginInput struct {
	Email    string
	Password string
}

type TokenPairOutput struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

type RefreshInput struct {
	RefreshToken string
}

type LogoutInput struct {
	AccessJTI    string
	RefreshToken string
}

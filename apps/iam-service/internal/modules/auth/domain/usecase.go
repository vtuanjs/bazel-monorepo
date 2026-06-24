//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type AuthCommandPort interface {
	Login(ctx context.Context, in LoginInput) (*LoginOutput, error)
	LoginByCode(ctx context.Context, code string) (*LoginByCodeOutput, error)
	DirectLogin(ctx context.Context, in LoginInput) (*DirectLoginOutput, error)
	GenerateToken(ctx context.Context, refreshToken string) (*GenerateTokenOutput, error)
	ExchangeToken(ctx context.Context, in ExchangeTokenInput) (*ExchangeTokenOutput, error)
	Authenticate(ctx context.Context, accessToken string) (*AuthenticateOutput, error)
	Logout(ctx context.Context, refreshToken string) error
}

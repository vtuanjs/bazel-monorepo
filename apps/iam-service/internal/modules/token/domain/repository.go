//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type TokenRepository interface {
	SaveToken(ctx context.Context, t *Token) error
	GetTokenByJTI(ctx context.Context, jti string) (*Token, error)
	RevokeAllForUser(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context) error
}

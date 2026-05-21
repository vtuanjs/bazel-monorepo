//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package domain

import "context"

type Repository interface {
	// Upserts a token.
	// impl: internal/token/repository/postgres.go
	Save(ctx context.Context, t *Token) error

	// Finds a token by JTI.
	// impl: internal/token/repository/postgres.go
	FindByJTI(ctx context.Context, jti string) (*Token, error)

	// Revokes all tokens for a user.
	// impl: internal/token/repository/postgres.go
	RevokeAllForUser(ctx context.Context, userID string) error

	// Deletes all expired tokens.
	// impl: internal/token/repository/postgres.go
	DeleteExpired(ctx context.Context) error

	// Upserts token data.
	// impl: internal/token/repository/postgres.go
	SaveTokenData(ctx context.Context, t *TokenData) error

	// Finds token data by JTI.
	// impl: internal/token/repository/postgres.go
	FindTokenDataByJTI(ctx context.Context, jti string) (*TokenData, error)
}

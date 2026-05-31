package repository

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
)

type tokenRepo struct{ q tokendb.Querier }

// NewPostgres returns a concrete *tokenRepo that satisfies:
// - domain.Repository (for token operations)
// - shared.SharedTokenRepository (for auth application)
func NewPostgres(q tokendb.Querier) *tokenRepo {
	return &tokenRepo{q}
}

func tokenToDomain(row *tokendb.Token) *domain.Token {
	t := &domain.Token{
		ID:        row.ID,
		UserID:    row.UserID,
		JTI:       row.Jti,
		Kind:      domain.Kind(row.Kind),
		ExpiresAt: row.ExpiresAt,
		CreatedAt: row.CreatedAt,
	}
	if row.RevokedAt != nil {
		t.RevokedAt = row.RevokedAt
	}
	return t
}

func (r *tokenRepo) Save(ctx context.Context, t *domain.Token) error {
	return r.q.UpsertToken(ctx, tokendb.UpsertTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		Jti:       t.JTI,
		Kind:      string(t.Kind),
		ExpiresAt: t.ExpiresAt,
		RevokedAt: t.RevokedAt,
	})
}

func (r *tokenRepo) FindByJTI(ctx context.Context, jti string) (*domain.Token, error) {
	row, err := r.q.GetTokenByJTI(ctx, tokendb.GetTokenByJTIParams{Jti: jti})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return tokenToDomain(row), nil
}

func (r *tokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	return r.q.RevokeAllUserTokens(ctx, tokendb.RevokeAllUserTokensParams{UserID: userID})
}

func (r *tokenRepo) DeleteExpired(ctx context.Context) error {
	return r.q.DeleteExpiredTokens(ctx)
}

// SaveTokenData satisfies shared.SharedTokenRepository.
func (r *tokenRepo) SaveTokenData(ctx context.Context, t *domain.TokenData) error {
	return r.q.UpsertToken(ctx, tokendb.UpsertTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		Jti:       t.JTI,
		Kind:      t.Kind,
		ExpiresAt: t.ExpiresAt,
		RevokedAt: t.RevokedAt,
	})
}

// FindTokenDataByJTI satisfies shared.SharedTokenRepository.
func (r *tokenRepo) FindTokenDataByJTI(ctx context.Context, jti string) (*domain.TokenData, error) {
	row, err := r.q.GetTokenByJTI(ctx, tokendb.GetTokenByJTIParams{Jti: jti})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.ErrNotFound
	}
	return &domain.TokenData{
		ID:        row.ID,
		UserID:    row.UserID,
		JTI:       row.Jti,
		Kind:      row.Kind,
		ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt,
	}, nil
}

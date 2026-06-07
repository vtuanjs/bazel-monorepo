package repository

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
)

type tokenRepo struct{ q tokendb.Querier }

func NewPostgres(q tokendb.Querier) *tokenRepo {
	return &tokenRepo{q}
}

func tokenToDomain(row *tokendb.GetTokenByJTIRow) *domain.Token {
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

package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
)

type tokenRepo struct {
	db database.DB
	q  tokendb.Querier
}

func NewPostgres(db database.DB) domain.TokenRepository {
	return &tokenRepo{db: db, q: tokendb.New()}
}

func (r *tokenRepo) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return r.db
}

func tokenToDomain(row tokendb.GetTokenByJTIRow) domain.Token {
	return domain.Token{
		ID:        row.ID,
		UserID:    row.UserID,
		JTI:       row.Jti,
		Kind:      domain.Kind(row.Kind),
		ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt,
		CreatedAt: row.CreatedAt,
		Version:   row.Version,
		UpdatedAt: row.UpdatedAt,
	}
}

func (r *tokenRepo) SaveToken(ctx context.Context, t *domain.Token) error {
	db := r.getDB(ctx)
	return r.q.UpsertToken(ctx, db, tokendb.UpsertTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		Jti:       t.JTI,
		Kind:      string(t.Kind),
		ExpiresAt: t.ExpiresAt,
		RevokedAt: t.RevokedAt,
	})
}

func (r *tokenRepo) GetTokenByJTI(ctx context.Context, jti string) (*domain.Token, error) {
	db := r.getDB(ctx)
	row, err := r.q.GetTokenByJTI(ctx, db, tokendb.GetTokenByJTIParams{Jti: jti})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("TOKEN_NOT_FOUND", "token not found", nil)
	}
	result := tokenToDomain(*row)
	return &result, nil
}

func (r *tokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	db := r.getDB(ctx)
	return r.q.RevokeAllUserTokens(ctx, db, tokendb.RevokeAllUserTokensParams{UserID: userID})
}

func (r *tokenRepo) DeleteExpired(ctx context.Context) error {
	db := r.getDB(ctx)
	return r.q.DeleteExpiredTokens(ctx, db)
}

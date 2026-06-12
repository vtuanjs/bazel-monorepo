package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (q *query) GetCurrentUser(ctx context.Context) (*domain.UserOutput, error) {
	userID := cserver.UserIDFromCtx(ctx)
	row, err := q.q.GetUserByID(ctx, q.getDB(ctx), userdb.GetUserByIDParams{ID: userID})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	return getByIDRowToOutput(*row), nil
}

func (q *query) GetByID(ctx context.Context, id string) (*domain.UserOutput, error) {
	row, err := q.q.GetUserByID(ctx, q.getDB(ctx), userdb.GetUserByIDParams{ID: id})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil)
	}
	return getByIDRowToOutput(*row), nil
}

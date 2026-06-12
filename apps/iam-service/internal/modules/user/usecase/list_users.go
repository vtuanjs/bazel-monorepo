package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

func (q *query) List(ctx context.Context, in domain.ListInput) ([]domain.UserOutput, int64, error) {
	limit := in.Limit
	if limit < 1 || limit > 100 {
		limit = 50
	}
	var role *userdb.InternalRole
	if in.Role != nil {
		v := userdb.InternalRole(*in.Role)
		role = &v
	}
	rows, err := q.q.ListUsers(ctx, q.getDB(ctx), userdb.ListUsersParams{
		Role:      role,
		Activated: in.Activated,
		Locked:    in.Locked,
		Off:       int32(in.Skip),
		Lmt:       int32(limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.q.CountUsers(ctx, q.getDB(ctx), userdb.CountUsersParams{
		Role:      role,
		Activated: in.Activated,
		Locked:    in.Locked,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.UserOutput, len(rows))
	for i, row := range rows {
		out[i] = listUsersRowToOutput(row)
	}
	return out, total, nil
}

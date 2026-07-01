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
	var role *userdb.UserRole
	if in.Role != nil {
		v := userdb.UserRole(*in.Role)
		role = &v
	}
	var search *string
	if in.Search != nil {
		v := "%" + *in.Search + "%"
		search = &v
	}
	rows, err := q.q.ListUsers(ctx, q.getDB(ctx), userdb.ListUsersParams{
		Role:      role,
		Activated: in.Activated,
		Locked:    in.Locked,
		Search:    search,
		Off:       int32(in.Offset),
		Lmt:       int32(limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.q.CountUsers(ctx, q.getDB(ctx), userdb.CountUsersParams{
		Role:      role,
		Activated: in.Activated,
		Locked:    in.Locked,
		Search:    search,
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

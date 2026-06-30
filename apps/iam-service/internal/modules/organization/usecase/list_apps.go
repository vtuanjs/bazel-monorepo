package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
)

func (q *query) ListApps(ctx context.Context) ([]*domain.App, error) {
	rows, err := q.querier.ListApps(ctx, q.getDB(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*domain.App, len(rows))
	for i, r := range rows {
		v := appToDomain(r)
		out[i] = &v
	}
	return out, nil
}

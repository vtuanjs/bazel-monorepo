package repository

import (
	"context"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/domain"
	counterdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

type counterRepo struct {
	db database.Pool
	q  counterdb.Querier
}

func NewPostgres(db database.Pool) domain.CounterRepository {
	return &counterRepo{db: db, q: counterdb.New()}
}

func rowToDomain(row *counterdb.NextCounterRow, orgID, name string) domain.Counter {
	return domain.Counter{
		OrgID:      orgID,
		Name:       name,
		CurrentVal: int(row.CurrentVal),
		LastDate:   row.LastDate.Time,
	}
}

func (r *counterRepo) NextCounter(ctx context.Context, db database.DB, orgID, name string) (domain.Counter, error) {
	row, err := r.q.NextCounter(ctx, db, counterdb.NextCounterParams{
		OrgID: orgID,
		Name:  name,
	})
	if err != nil {
		return domain.Counter{}, err
	}
	return rowToDomain(row, orgID, name), nil
}

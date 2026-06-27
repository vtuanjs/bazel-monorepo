package domain

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
)

//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock

type CounterRepository interface {
	NextCounter(ctx context.Context, db database.DB, orgID, name string) (Counter, error)
}

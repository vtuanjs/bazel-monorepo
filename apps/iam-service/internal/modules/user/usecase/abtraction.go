package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/outboxevent"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

type command struct {
	db     database.Pool
	users  domain.UserRepository
	outbox outboxevent.OutboxEvents // transactional outbox; events commit with the business write
}

func NewCommand(db database.Pool, users domain.UserRepository, outbox outboxevent.OutboxEvents) *command {
	return &command{db: db, users: users, outbox: outbox}
}

type query struct {
	db database.DB
	q  userdb.Querier
}

func NewQuery(db database.DB) *query {
	return &query{db: db, q: userdb.New()}
}

func (q *query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}

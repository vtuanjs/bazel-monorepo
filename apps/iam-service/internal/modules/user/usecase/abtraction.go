package usecase

import (
	"context"

	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/outboxevent"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
)

// Command holds the user write usecases.
type Command struct {
	db     database.Pool
	users  domain.UserRepository
	outbox outboxevent.OutboxEvents // transactional outbox; events commit with the business write
}

func NewCommand(db database.Pool, users domain.UserRepository, outbox outboxevent.OutboxEvents) *Command {
	return &Command{db: db, users: users, outbox: outbox}
}

// Query holds the user read usecases.
type Query struct {
	db database.DB
	q  userdb.Querier
}

// NewQuery takes the querier so callers (and transport tests) can inject a
// mock; production passes userdb.New().
func NewQuery(db database.DB, q userdb.Querier) *Query {
	return &Query{db: db, q: q}
}

func (q *Query) getDB(ctx context.Context) database.DB {
	if tx := transaction.TxFromCtx(ctx); tx != nil {
		return tx
	}
	return q.db
}

package uow

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	orgrepo "github.com/vtuanjsorg/apps/iam/internal/modules/organization/repository"
	orgdb "github.com/vtuanjsorg/apps/iam/internal/modules/organization/repository/db"
	rolerepo "github.com/vtuanjsorg/apps/iam/internal/modules/role/repository"
	roledb "github.com/vtuanjsorg/apps/iam/internal/modules/role/repository/db"
	tokenrepo "github.com/vtuanjsorg/apps/iam/internal/modules/token/repository"
	tokendb "github.com/vtuanjsorg/apps/iam/internal/modules/token/repository/db"
	userrepo "github.com/vtuanjsorg/apps/iam/internal/modules/user/repository"
	userdb "github.com/vtuanjsorg/apps/iam/internal/modules/user/repository/db"
)

type unitOfWork struct{ pool *pgxpool.Pool }

func NewUnitOfWork(pool *pgxpool.Pool) UnitOfWork {
	return &unitOfWork{pool}
}

func (u *unitOfWork) Execute(ctx context.Context, fn func(r Repositories) error) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return err
	}
	err = fn(Repositories{
		Users:  userrepo.NewPostgres(userdb.New(tx)),
		Roles:  rolerepo.NewPostgres(roledb.New(tx)),
		Tokens: tokenrepo.NewPostgres(tokendb.New(tx)),
		Orgs:   orgrepo.NewPostgres(orgdb.New(tx)),
	})
	if err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

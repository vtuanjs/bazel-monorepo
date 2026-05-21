//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package uow

import (
	"context"

	orgdomain "github.com/vtuanjsorg/apps/iam/internal/modules/organization/domain"
	roledomain "github.com/vtuanjsorg/apps/iam/internal/modules/role/domain"
	tokendomain "github.com/vtuanjsorg/apps/iam/internal/modules/token/domain"
	userdomain "github.com/vtuanjsorg/apps/iam/internal/modules/user/domain"
)

// Repositories groups shared repo references for transactional use cases.
type Repositories struct {
	Users  userdomain.Repository
	Roles  roledomain.Repository
	Tokens tokendomain.Repository
	Orgs   orgdomain.Repository
}

// UnitOfWork — implemented by infrastructure/postgres
type UnitOfWork interface {
	Execute(ctx context.Context, fn func(r Repositories) error) error
}

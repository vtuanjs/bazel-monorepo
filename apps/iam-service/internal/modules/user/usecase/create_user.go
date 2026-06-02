package usecase

import (
	"context"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
)

func (c *Command) Create(ctx context.Context, in domain.CreateInput) (*domain.UserOutput, error) {
	exists, err := c.Users.ExistsByEmail(ctx, in.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrEmailAlreadyExists
	}
	hashed, err := sharedcrypto.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	u := domain.New(in.Email, hashed, in.FirstName, in.LastName)
	if err := c.Users.Save(ctx, u); err != nil {
		return nil, err
	}
	return domain.ToOutput(u), nil
}

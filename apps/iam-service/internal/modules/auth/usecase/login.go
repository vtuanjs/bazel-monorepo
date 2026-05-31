package usecase

import (
	"context"

	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
)

func (c *Command) Login(ctx context.Context, in LoginInput) (*TokenPairOutput, error) {
	u, err := c.users.FindAuthUserByEmail(ctx, in.Email)
	if err != nil {
		return nil, userdomain.ErrInvalidCredentials
	}
	if !u.IsActive {
		return nil, userdomain.ErrAccountNotActive
	}
	if err := sharedcrypto.Verify(in.Password, u.Password); err != nil {
		return nil, userdomain.ErrInvalidCredentials
	}
	return c.issueTokenPair(ctx, u)
}

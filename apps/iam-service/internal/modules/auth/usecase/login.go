package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func (c *command) Login(ctx context.Context, in authdomain.LoginInput) (*authdomain.LoginOutput, error) {
	u, err := c.users.FindByEmail(ctx, in.Username)
	if err != nil {
		return nil, errs.NewUnauthorizedError("USER_INVALID_CREDENTIALS", "invalid credentials", nil)
	}
	if !u.IsActive() {
		return nil, errs.NewForbiddenError("USER_ACCOUNT_NOT_ACTIVE", "account is not active", nil)
	}
	if err := sharedcrypto.Verify(in.Password, u.Password); err != nil {
		return nil, errs.NewUnauthorizedError("USER_INVALID_CREDENTIALS", "invalid credentials", nil)
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	code := base64.URLEncoding.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(5 * time.Minute)
	_ = c.users.SaveCode(ctx, &userdomain.UserCode{
		UserID:    u.ID,
		Code:      code,
		Kind:      userdomain.CodeKindLoginCode,
		ExpiresAt: expiresAt,
	})
	return &authdomain.LoginOutput{
		Code:    code,
		Expired: expiresAt.UnixMilli(),
	}, nil
}

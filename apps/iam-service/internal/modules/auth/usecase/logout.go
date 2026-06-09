package usecase

import (
	"context"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *command) Logout(ctx context.Context, refreshToken string) error {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, refreshToken)
	if err != nil {
		return nil // best-effort, don't error on invalid token
	}
	if t, err := c.tokens.FindByJTI(ctx, parsed.JTI); err == nil {
		t.Revoke()
		_ = c.tokens.Save(ctx, t)
	}
	return nil
}

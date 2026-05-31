package usecase

import (
	"context"

	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func (c *Command) Logout(ctx context.Context, in LogoutInput) error {
	if t, err := c.tokens.FindTokenDataByJTI(ctx, in.AccessJTI); err == nil {
		t.Revoke()
		_ = c.tokens.SaveTokenData(ctx, t)
	}
	if in.RefreshToken != "" {
		if parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, in.RefreshToken); err == nil {
			if t, err := c.tokens.FindTokenDataByJTI(ctx, parsed.JTI); err == nil {
				t.Revoke()
				_ = c.tokens.SaveTokenData(ctx, t)
			}
		}
	}
	return nil
}

package usecase

import (
	"context"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

// Authenticate parses and signature-verifies a JWT access token on behalf of
// another service, returning its claims. It is the reusable counterpart of the
// inline parse the auth interceptor performs — IAM owns token validation, so
// callers never need the signing secret.
func (c *command) Authenticate(ctx context.Context, accessToken string) (*authdomain.AuthenticateOutput, error) {
	parsed, err := sharedjwt.ParseJTI(c.jwt.Secret, accessToken)
	if err != nil || parsed.Kind != "ACCESS" {
		return nil, errs.NewUnauthorizedError("INVALID_ACCESS_TOKEN", "invalid access token", nil)
	}

	return &authdomain.AuthenticateOutput{
		UserID:   parsed.UserID,
		JTI:      parsed.JTI,
		Role:     parsed.Role,
		OrgID:    parsed.OrgID,
		OrgCode:  parsed.OrgCode,
		OrgRoles: parsed.OrgRoles,
	}, nil
}

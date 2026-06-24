package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
)

func TestCommand_Authenticate(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	newSuite := func(_ *gomock.Controller) *command {
		return &command{jwt: testJWTCfg}
	}

	t.Run("return error when token is not a jwt", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		sut := newSuite(ctrl)
		// act
		_, err := sut.Authenticate(ctx, "not-a-jwt")
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when token kind is not ACCESS", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		sut := newSuite(ctrl)
		refresh, _ := sharedjwt.GenerateRefreshToken(testJWTCfg, sharedjwt.AccessTokenInput{UserID: "u1"})
		// act
		_, err := sut.Authenticate(ctx, refresh.Token)
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return claims when access token is valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		sut := newSuite(ctrl)
		generated, _ := sharedjwt.GenerateAccessToken(testJWTCfg, sharedjwt.AccessTokenInput{
			UserID:   "u1",
			Role:     "INTERNAL_ADMIN",
			OrgID:    "org-1",
			OrgCode:  "ORG1",
			OrgRoles: []string{"MEMBER", "OWNER"},
		})
		// act
		out, err := sut.Authenticate(ctx, generated.Token)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "u1", out.UserID)
		assert.Equal(t, "INTERNAL_ADMIN", out.Role)
		assert.Equal(t, "org-1", out.OrgID)
		assert.Equal(t, "ORG1", out.OrgCode)
		assert.Equal(t, []string{"MEMBER", "OWNER"}, out.OrgRoles)
		assert.NotEmpty(t, out.JTI)
	})
}

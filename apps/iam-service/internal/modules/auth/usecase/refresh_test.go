package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_GenerateToken(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *command
		mockUsers  *mock_user_domain.MockUserRepository
		mockTokens *mock_token_domain.MockTokenRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		return &testSuite{
			sut:        &command{users: mu, tokens: mt, jwt: testJWTCfg},
			mockUsers:  mu,
			mockTokens: mt,
		}
	}

	t.Run("return error when token is malformed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		// act
		_, err := s.sut.GenerateToken(ctx, "not-a-jwt")
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when token kind is not REFRESH", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		accessToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-a", "ACCESS")
		// act
		_, err := s.sut.GenerateToken(ctx, accessToken)
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when token not found in store", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-nf", "REFRESH")
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-nf").Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when token is revoked", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-rv", "REFRESH")
		now := time.Now()
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-rv", ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &now}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-rv").Return(stored, nil)
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when user not found after token validation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-un", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-un", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-un").Return(stored, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil)
		s.mockUsers.EXPECT().GetUserByIDForCmd(ctx, "u1").Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return token pair when refresh token is valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-ok", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-ok", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1"}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-ok").Return(stored, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockUsers.EXPECT().GetUserByIDForCmd(ctx, "u1").Return(u, nil)
		// act
		out, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.AccessToken)
		assert.NotEmpty(t, out.RefreshToken)
	})
}

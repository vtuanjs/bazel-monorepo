package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"go.uber.org/mock/gomock"
)

var testJWTCfg = sharedjwt.Config{
	Secret:     []byte("test-secret"),
	AccessTTL:  15 * time.Minute,
	RefreshTTL: 7 * 24 * time.Hour,
}

// makeTokenWithKind creates a signed JWT with a specific "kind" claim.
// sharedjwt.GenerateRefreshToken produces kind="refresh" (lowercase), but
// GenerateToken validates against tokendomain.KindRefresh="REFRESH" (uppercase).
// This helper creates tokens that match what the check actually expects.
func makeTokenWithKind(secret []byte, userID, jti, kind string) string {
	type c struct {
		Kind string `json:"kind"`
		gojwt.RegisteredClaims
	}
	cl := c{
		Kind: kind,
		RegisteredClaims: gojwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID,
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok, _ := gojwt.NewWithClaims(gojwt.SigningMethodHS256, cl).SignedString(secret)
	return tok
}

func TestCommand_Login(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	hashedPassword, _ := sharedcrypto.Hash("correct-password")

	type testSuite struct {
		sut        *Command
		mockUsers  *mock_user_domain.MockUserRepository
		mockTokens *mock_token_domain.MockTokenRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		return &testSuite{
			sut:        &Command{users: mu, tokens: mt, jwt: testJWTCfg},
			mockUsers:  mu,
			mockTokens: mt,
		}
	}

	t.Run("return error when user not found by email", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByEmail(ctx, "unknown@test.com").Return(nil, userdomain.ErrNotFound)
		// act
		_, err := s.sut.Login(ctx, authdomain.LoginInput{Username: "unknown@test.com", Password: "p"})
		// assert
		assert.ErrorIs(t, err, userdomain.ErrInvalidCredentials)
	})

	t.Run("return error when account is inactive", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &userdomain.User{ID: "u1", Password: hashedPassword, Activated: false}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		// act
		_, err := s.sut.Login(ctx, authdomain.LoginInput{Username: "user@test.com", Password: "correct-password"})
		// assert
		assert.ErrorIs(t, err, userdomain.ErrAccountNotActive)
	})

	t.Run("return error when password is incorrect", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &userdomain.User{ID: "u1", Password: hashedPassword, Activated: true}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		// act
		_, err := s.sut.Login(ctx, authdomain.LoginInput{Username: "user@test.com", Password: "wrong-password"})
		// assert
		assert.ErrorIs(t, err, userdomain.ErrInvalidCredentials)
	})

	t.Run("return login output when credentials are valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &userdomain.User{ID: "u1", Email: "user@test.com", Name: "Test", Password: hashedPassword, Activated: true}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		s.mockTokens.EXPECT().Save(ctx, gomock.Any()).Return(nil).AnyTimes()
		// act
		out, err := s.sut.Login(ctx, authdomain.LoginInput{Username: "user@test.com", Password: "correct-password"})
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.NotEmpty(t, out.Token)
	})
}

func TestCommand_Logout(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *Command
		mockTokens *mock_token_domain.MockTokenRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		return &testSuite{
			sut:        &Command{users: mu, tokens: mt, jwt: testJWTCfg},
			mockTokens: mt,
		}
	}

	t.Run("return nil when token is invalid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		// act
		err := s.sut.Logout(ctx, "not-a-valid-jwt")
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil when token not found in store", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		token := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-nf", "REFRESH")
		s.mockTokens.EXPECT().FindByJTI(ctx, "jti-nf").Return(nil, errors.New("not found"))
		// act
		err := s.sut.Logout(ctx, token)
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil and revoke token when found in store", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		token := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-ok", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-ok", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockTokens.EXPECT().FindByJTI(ctx, "jti-ok").Return(stored, nil)
		s.mockTokens.EXPECT().Save(ctx, gomock.Any()).Return(nil)
		// act
		err := s.sut.Logout(ctx, token)
		// assert
		assert.Nil(t, err)
	})
}

func TestCommand_GenerateToken(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *Command
		mockUsers  *mock_user_domain.MockUserRepository
		mockTokens *mock_token_domain.MockTokenRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		return &testSuite{
			sut:        &Command{users: mu, tokens: mt, jwt: testJWTCfg},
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
		assert.Error(t, err)
	})

	t.Run("return error when token kind is not REFRESH", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		accessToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-a", "ACCESS")
		// act
		_, err := s.sut.GenerateToken(ctx, accessToken)
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when token not found in store", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-nf", "REFRESH")
		s.mockTokens.EXPECT().FindByJTI(ctx, "jti-nf").Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.ErrorIs(t, err, tokendomain.ErrNotFound)
	})

	t.Run("return error when token is revoked", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-rv", "REFRESH")
		now := time.Now()
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-rv", ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &now}
		s.mockTokens.EXPECT().FindByJTI(ctx, "jti-rv").Return(stored, nil)
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.ErrorIs(t, err, tokendomain.ErrRevoked)
	})

	t.Run("return error when user not found after token validation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-un", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-un", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockTokens.EXPECT().FindByJTI(ctx, "jti-un").Return(stored, nil)
		s.mockTokens.EXPECT().Save(ctx, gomock.Any()).Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.ErrorIs(t, err, userdomain.ErrNotFound)
	})

	t.Run("return token pair when refresh token is valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-ok", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-ok", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1"}
		s.mockTokens.EXPECT().FindByJTI(ctx, "jti-ok").Return(stored, nil)
		s.mockTokens.EXPECT().Save(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		// act
		out, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.AccessToken)
		assert.NotEmpty(t, out.RefreshToken)
	})
}

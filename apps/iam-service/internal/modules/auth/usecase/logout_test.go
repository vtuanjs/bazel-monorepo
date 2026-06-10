package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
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

func TestCommand_Logout(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *command
		mockTokens *mock_token_domain.MockTokenRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		return &testSuite{
			sut:        &command{users: mu, tokens: mt, jwt: testJWTCfg},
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
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-nf").Return(nil, errors.New("not found"))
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
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-ok").Return(stored, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil)
		// act
		err := s.sut.Logout(ctx, token)
		// assert
		assert.Nil(t, err)
	})
}

package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_Login(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	hashedPassword, _ := sharedcrypto.Hash("correct-password")

	type testSuite struct {
		sut       *command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		return &testSuite{
			sut:       &command{users: mu, tokens: mt, jwt: testJWTCfg},
			mockUsers: mu,
		}
	}

	t.Run("return error when user not found by email", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByEmail(ctx, "unknown@test.com").Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.Login(ctx, authdomain.LoginInput{Username: "unknown@test.com", Password: "p"})
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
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
		assert.True(t, errs.IsForbiddenError(err))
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
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return code and expiry when credentials are valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &userdomain.User{ID: "u1", Email: "user@test.com", Password: hashedPassword, Activated: true}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		s.mockUsers.EXPECT().SaveCode(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.Login(ctx, authdomain.LoginInput{Username: "user@test.com", Password: "correct-password"})
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.Code)
		assert.Greater(t, out.Expired, time.Now().UnixMilli())
	})
}

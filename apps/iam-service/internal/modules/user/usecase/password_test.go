package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

func TestCommand_ForgotPassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return blank output when email not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByEmail(ctx, "unknown@test.com").Return(nil, errors.New("not found"))
		// act
		out, err := s.sut.ForgotPassword(ctx, "unknown@test.com")
		// assert
		assert.Nil(t, err)
		assert.Empty(t, out.ID)
	})

	t.Run("return user output when reset code saved", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Email: "user@test.com"}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		s.mockUsers.EXPECT().SaveCode(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.ForgotPassword(ctx, "user@test.com")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
	})
}

func TestCommand_ResetPassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	// Carry a stub tx so command.ResetPassword's transaction.WithTx runs its
	// callback inline (the command's db pool is nil in unit tests).
	ctx = testutil.StubTxCtx(ctx)

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when code not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(ctx, "bad-code", domain.CodeKindPasswordReset).Return(nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "user code not found", nil))
		// act
		_, err := s.sut.ResetPassword(ctx, "bad-code", "newpass")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when code already used", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		now := time.Now()
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour), UsedAt: &now}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindPasswordReset).Return(uc, nil)
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return db error when loading the code fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindPasswordReset).Return(nil, errors.New("db down"))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.EqualError(t, err, "db down")
	})

	t.Run("return not found without consuming when code is expired", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — no MarkCodeUsed / RetryUpdateUser expected
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(-time.Minute)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindPasswordReset).Return(uc, nil)
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.True(t, errs.IsKey(err, "USER_CODE_NOT_FOUND"))
	})

	t.Run("return already used without updating user when a concurrent request consumed the code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — MarkCodeUsed loses the race; RetryUpdateUser must not run
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").
			Return(errs.NewConflictError("USER_CODE_ALREADY_USED", "code already used or expired", nil))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.True(t, errs.IsKey(err, "USER_CODE_ALREADY_USED"))
	})

	t.Run("return error when marking code used fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(errors.New("db error"))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when password reset", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", ChangePassRequired: true}))
		// act
		out, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.False(t, out.ChangePassRequired)
		assert.NotNil(t, out.UpdatedAt)
	})
}

func TestCommand_ChangePassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	hashedOldPassword, _ := sharedcrypto.Hash("old-password")
	authCtx := cserver.SetAuthClaims(ctx, "u1", "jti", "")

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
		// act
		_, err := s.sut.ChangePassword(authCtx, "old-password", "new-password")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when old password is wrong", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(&domain.User{ID: "u1", Password: hashedOldPassword}))
		// act
		_, err := s.sut.ChangePassword(authCtx, "wrong-old-password", "new-password")
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.ChangePassword(authCtx, "old-password", "new-password")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when password changed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		stored := &domain.User{ID: "u1", Password: hashedOldPassword, ChangePassRequired: true}
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "u1", gomock.Any()).
			DoAndReturn(mutateReturn(stored))
		// act
		out, err := s.sut.ChangePassword(authCtx, "old-password", "new-password")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.False(t, out.ChangePassRequired)
		assert.NoError(t, sharedcrypto.Verify("new-password", stored.Password))
		assert.Equal(t, "u1", stored.UpdatedByID)
		assert.NotNil(t, stored.UpdatedAt)
	})
}

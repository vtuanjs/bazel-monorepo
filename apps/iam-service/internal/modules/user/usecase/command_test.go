package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"go.uber.org/mock/gomock"
)

func TestCommand_RegisterUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when checking email existence fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(false, errors.New("db error"))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when email already exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(true, nil)
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
	})

	t.Run("return error when saving user fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(false, nil)
		s.mockUsers.EXPECT().Save(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when registration succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		in := domain.CreateInput{Email: "test@example.com", Password: "pass", Name: "Test User"}
		s.mockUsers.EXPECT().ExistsByEmail(ctx, in.Email).Return(false, nil)
		s.mockUsers.EXPECT().Save(ctx, gomock.Any()).Return(nil)
		s.mockUsers.EXPECT().SaveCode(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.RegisterUser(ctx, in)
		// assert
		assert.Nil(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, "test@example.com", out.Email)
	})
}

func TestCommand_VerifyEmail(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when code not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(ctx, "bad-code", domain.CodeKindEmailVerification).Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "bad-code")
		// assert
		assert.ErrorIs(t, err, domain.ErrCodeNotFound)
	})

	t.Run("return error when code already used", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		now := time.Now()
		uc := &domain.UserCode{ID: "c1", UserID: "u1", UsedAt: &now}
		s.mockUsers.EXPECT().FindCode(ctx, "used-code", domain.CodeKindEmailVerification).Return(uc, nil)
		// act
		_, err := s.sut.VerifyEmail(ctx, "used-code")
		// assert
		assert.ErrorIs(t, err, domain.ErrCodeAlreadyUsed)
	})

	t.Run("return error when marking code used fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(errors.New("db error"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when account already active", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		u := &domain.User{ID: "u1", Activated: true}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.ErrorIs(t, err, domain.ErrAccountAlreadyActive)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		u := &domain.User{ID: "u1", Activated: false}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when email verified", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		u := &domain.User{ID: "u1", Email: "user@test.com", Activated: false}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindEmailVerification).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.VerifyEmail(ctx, "code")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.True(t, out.Activated)
	})
}

func TestCommand_ResendVerification(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return nil when email not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByEmail(ctx, "unknown@test.com").Return(nil, errors.New("not found"))
		// act
		err := s.sut.ResendVerification(ctx, "unknown@test.com")
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil when user already activated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Activated: true}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		// act
		err := s.sut.ResendVerification(ctx, "user@test.com")
		// assert
		assert.Nil(t, err)
	})

	t.Run("return nil and save verification code when user not activated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Activated: false}
		s.mockUsers.EXPECT().FindByEmail(ctx, "user@test.com").Return(u, nil)
		s.mockUsers.EXPECT().SaveCode(ctx, gomock.Any()).Return(nil)
		// act
		err := s.sut.ResendVerification(ctx, "user@test.com")
		// assert
		assert.Nil(t, err)
	})
}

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
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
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

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when code not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(ctx, "bad-code", domain.CodeKindPasswordReset).Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.ResetPassword(ctx, "bad-code", "newpass")
		// assert
		assert.ErrorIs(t, err, domain.ErrCodeNotFound)
	})

	t.Run("return error when code already used", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		now := time.Now()
		uc := &domain.UserCode{ID: "c1", UserID: "u1", UsedAt: &now}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindPasswordReset).Return(uc, nil)
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.ErrorIs(t, err, domain.ErrCodeAlreadyUsed)
	})

	t.Run("return error when marking code used fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(errors.New("db error"))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		u := &domain.User{ID: "u1"}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when password reset", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &domain.UserCode{ID: "c1", UserID: "u1"}
		u := &domain.User{ID: "u1", ChangePassRequired: true}
		s.mockUsers.EXPECT().FindCode(ctx, "code", domain.CodeKindPasswordReset).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "c1").Return(nil)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.ResetPassword(ctx, "code", "newpass")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.False(t, out.ChangePassRequired)
	})
}

func TestCommand_ChangePassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	hashedOldPassword, _ := sharedcrypto.Hash("old-password")

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.ChangePassword(ctx, "u1", "old-password", "new-password")
		// assert
		assert.Error(t, err)
	})

	t.Run("return error when old password is wrong", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Password: hashedOldPassword}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		// act
		_, err := s.sut.ChangePassword(ctx, "u1", "wrong-old-password", "new-password")
		// assert
		assert.ErrorIs(t, err, domain.ErrWrongPassword)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Password: hashedOldPassword}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.ChangePassword(ctx, "u1", "old-password", "new-password")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when password changed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Password: hashedOldPassword, ChangePassRequired: true}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.ChangePassword(ctx, "u1", "old-password", "new-password")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
		assert.False(t, out.ChangePassRequired)
	})
}

func TestCommand_ActivateUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, domain.ErrNotFound)
		// act
		_, err := s.sut.ActivateUser(ctx, "u1")
		// assert
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Activated: false}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.ActivateUser(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output with activated set to true", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Activated: false}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.ActivateUser(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.True(t, out.Activated)
	})
}

func TestCommand_BlockUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, domain.ErrNotFound)
		// act
		_, err := s.sut.BlockUser(ctx, "u1")
		// assert
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Locked: false}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.BlockUser(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output with locked set to true", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Locked: false}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.BlockUser(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.True(t, out.Locked)
	})
}

func TestCommand_UnlockUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(nil, domain.ErrNotFound)
		// act
		_, err := s.sut.UnlockUser(ctx, "u1")
		// assert
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("return error when update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Locked: true}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))
		// act
		_, err := s.sut.UnlockUser(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output with locked set to false", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		u := &domain.User{ID: "u1", Locked: true}
		s.mockUsers.EXPECT().FindByID(ctx, "u1").Return(u, nil)
		s.mockUsers.EXPECT().Update(ctx, gomock.Any()).Return(nil)
		// act
		out, err := s.sut.UnlockUser(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.False(t, out.Locked)
	})
}

func TestCommand_Delete(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut       *Command
		mockUsers *mock_user_domain.MockUserRepository
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		return &testSuite{sut: &Command{Users: mu}, mockUsers: mu}
	}

	t.Run("return error when delete fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().Delete(ctx, "u1").Return(errors.New("db error"))
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return nil when user deleted", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().Delete(ctx, "u1").Return(nil)
		// act
		err := s.sut.Delete(ctx, "u1")
		// assert
		assert.Nil(t, err)
	})
}

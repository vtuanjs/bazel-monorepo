package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	mock_user_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

func TestUserHandler_RegisterUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().RegisterUser(ctx, gomock.Any()).Return(nil, errors.New("email already exists"))
		// act
		resp, err := s.sut.RegisterUser(ctx, connect.NewRequest(&iamv1.RegisterUserRequest{Email: "new@example.com", Password: "pass"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "new@example.com", Name: "New User", CreatedAt: now}
		s.mockCmd.EXPECT().RegisterUser(ctx, gomock.Any()).Return(out, nil)
		// act
		resp, err := s.sut.RegisterUser(ctx, connect.NewRequest(&iamv1.RegisterUserRequest{Email: "new@example.com", Password: "pass"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.Equal(t, "new@example.com", resp.Msg.User.Email)
	})
}

func TestUserHandler_VerifyEmail(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().VerifyEmail(ctx, "verify-code").Return(nil, errors.New("code expired"))
		// act
		resp, err := s.sut.VerifyEmail(ctx, connect.NewRequest(&iamv1.VerifyEmailRequest{Code: "verify-code"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", Activated: true, CreatedAt: now}
		s.mockCmd.EXPECT().VerifyEmail(ctx, "verify-code").Return(out, nil)
		// act
		resp, err := s.sut.VerifyEmail(ctx, connect.NewRequest(&iamv1.VerifyEmailRequest{Code: "verify-code"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.True(t, resp.Msg.User.Activated)
	})
}

func TestUserHandler_ResendVerification(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return ok even when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ResendVerification(ctx, "user@example.com").Return(errors.New("user not found"))
		// act
		resp, err := s.sut.ResendVerification(ctx, connect.NewRequest(&iamv1.ResendVerificationRequest{Username: "user@example.com"}))
		// assert
		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("return ok on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ResendVerification(ctx, "user@example.com").Return(nil)
		// act
		resp, err := s.sut.ResendVerification(ctx, connect.NewRequest(&iamv1.ResendVerificationRequest{Username: "user@example.com"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "verification email sent", resp.Msg.Message)
	})
}

func TestUserHandler_ForgotPassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ForgotPassword(ctx, "user@example.com").Return(nil, errors.New("user not found"))
		// act
		resp, err := s.sut.ForgotPassword(ctx, connect.NewRequest(&iamv1.ForgotPasswordRequest{Username: "user@example.com"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", CreatedAt: now}
		s.mockCmd.EXPECT().ForgotPassword(ctx, "user@example.com").Return(out, nil)
		// act
		resp, err := s.sut.ForgotPassword(ctx, connect.NewRequest(&iamv1.ForgotPasswordRequest{Username: "user@example.com"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

func TestUserHandler_ResetPassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ResetPassword(ctx, "reset-code", "newpass123").Return(nil, errors.New("code expired"))
		// act
		resp, err := s.sut.ResetPassword(ctx, connect.NewRequest(&iamv1.ResetPasswordRequest{Code: "reset-code", NewPassword: "newpass123"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", CreatedAt: now}
		s.mockCmd.EXPECT().ResetPassword(ctx, "reset-code", "newpass123").Return(out, nil)
		// act
		resp, err := s.sut.ResetPassword(ctx, connect.NewRequest(&iamv1.ResetPasswordRequest{Code: "reset-code", NewPassword: "newpass123"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

func TestUserHandler_GetCurrentUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetCurrentUser(ctx).Return(nil, errors.New("unauthorized"))
		// act
		resp, err := s.sut.GetCurrentUser(ctx, connect.NewRequest(&iamv1.GetCurrentUserRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", CreatedAt: now}
		s.mockQry.EXPECT().GetCurrentUser(ctx).Return(out, nil)
		// act
		resp, err := s.sut.GetCurrentUser(ctx, connect.NewRequest(&iamv1.GetCurrentUserRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})

	t.Run("return user with org info and org_roles when org_id provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockCmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		mockQry := mock_user_domain.NewMockUserQueryPort(ctrl)
		mockQ := mock_user_repo.NewMockQuerier(ctrl)

		sut := &Handler{cmd: mockCmd, qry: mockQry, q: mockQ}

		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", CreatedAt: now}
		logoURL := "https://example.com/logo.png"
		orgRow := &userdb.GetOrgByIDRow{ID: "org-1", Name: "Acme", Code: "ACME", LogoUrl: &logoURL}

		orgCtx := cserver.SetAuthClaims(ctx, "user-1", "jti", "")
		orgCtx = cserver.SetOrgContext(orgCtx, "org-1", "ACME", []string{"ADMIN", "MEMBER"})
		mockQry.EXPECT().GetCurrentUser(orgCtx).Return(out, nil)
		mockQ.EXPECT().GetOrgByID(orgCtx, gomock.Any(), userdb.GetOrgByIDParams{ID: "org-1"}).Return(orgRow, nil)
		mockQ.EXPECT().ListOrgRolesByUserAndOrg(orgCtx, gomock.Any(), userdb.ListOrgRolesByUserAndOrgParams{
			UserID: "user-1",
			OrgID:  "org-1",
		}).Return([]userdb.ListOrgRolesByUserAndOrgRow{
			{ID: "role-1", Name: "ADMIN", Group: "admin"},
			{ID: "role-2", Name: "MEMBER", Group: "default"},
		}, nil)
		// act
		resp, err := sut.GetCurrentUser(orgCtx, connect.NewRequest(&iamv1.GetCurrentUserRequest{OrgId: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.Equal(t, "org-1", resp.Msg.Org.Id)
		assert.Equal(t, "Acme", resp.Msg.Org.Name)
		assert.Equal(t, "ACME", resp.Msg.Org.Code)
		assert.Equal(t, "https://example.com/logo.png", resp.Msg.Org.LogoUrl)
		assert.Len(t, resp.Msg.OrgRoles, 2)
		assert.Equal(t, "role-1", resp.Msg.OrgRoles[0].Id)
		assert.Equal(t, "ADMIN", resp.Msg.OrgRoles[0].Name)
		assert.Equal(t, "admin", resp.Msg.OrgRoles[0].Group)
		assert.Equal(t, "role-2", resp.Msg.OrgRoles[1].Id)
		assert.Equal(t, "MEMBER", resp.Msg.OrgRoles[1].Name)
		assert.Equal(t, "default", resp.Msg.OrgRoles[1].Group)
	})
}

func TestUserHandler_ChangePassword(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ChangePassword(ctx, "oldpass", "newpass").Return(nil, errors.New("wrong password"))
		// act
		resp, err := s.sut.ChangePassword(ctx, connect.NewRequest(&iamv1.ChangePasswordRequest{OldPassword: "oldpass", NewPassword: "newpass"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", CreatedAt: now}
		s.mockCmd.EXPECT().ChangePassword(ctx, "oldpass", "newpass").Return(out, nil)
		// act
		resp, err := s.sut.ChangePassword(ctx, connect.NewRequest(&iamv1.ChangePasswordRequest{OldPassword: "oldpass", NewPassword: "newpass"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

func TestUserHandler_ListUsers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().List(ctx, gomock.Any()).Return(nil, int64(0), errors.New("db error"))
		// act
		resp, err := s.sut.ListUsers(ctx, connect.NewRequest(&iamv1.ListUsersRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return users on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		users := []domain.UserOutput{
			{ID: "user-1", Email: "a@example.com", CreatedAt: now},
			{ID: "user-2", Email: "b@example.com", CreatedAt: now},
		}
		s.mockQry.EXPECT().List(ctx, gomock.Any()).Return(users, int64(2), nil)
		// act
		resp, err := s.sut.ListUsers(ctx, connect.NewRequest(&iamv1.ListUsersRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Len(t, resp.Msg.Users, 2)
		assert.Equal(t, "user-1", resp.Msg.Users[0].Id)
	})
}

func TestUserHandler_GetUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQry.EXPECT().GetByID(ctx, "user-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.GetUser(ctx, connect.NewRequest(&iamv1.GetUserRequest{Id: "user-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", CreatedAt: now}
		s.mockQry.EXPECT().GetByID(ctx, "user-1").Return(out, nil)
		// act
		resp, err := s.sut.GetUser(ctx, connect.NewRequest(&iamv1.GetUserRequest{Id: "user-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

func TestUserHandler_ActivateUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().ActivateUser(ctx, "user-1").Return(nil, errors.New("already activated"))
		// act
		resp, err := s.sut.ActivateUser(ctx, connect.NewRequest(&iamv1.ActivateUserRequest{Id: "user-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", Activated: true, CreatedAt: now}
		s.mockCmd.EXPECT().ActivateUser(ctx, "user-1").Return(out, nil)
		// act
		resp, err := s.sut.ActivateUser(ctx, connect.NewRequest(&iamv1.ActivateUserRequest{Id: "user-1"}))
		// assert
		assert.NoError(t, err)
		assert.True(t, resp.Msg.User.Activated)
	})
}

func TestUserHandler_BlockUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().BlockUser(ctx, "user-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.BlockUser(ctx, connect.NewRequest(&iamv1.BlockUserRequest{Id: "user-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", Locked: true, CreatedAt: now}
		s.mockCmd.EXPECT().BlockUser(ctx, "user-1").Return(out, nil)
		// act
		resp, err := s.sut.BlockUser(ctx, connect.NewRequest(&iamv1.BlockUserRequest{Id: "user-1"}))
		// assert
		assert.NoError(t, err)
		assert.True(t, resp.Msg.User.Locked)
	})
}

func TestUserHandler_UnlockUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut     *Handler
		mockCmd *mock_user_domain.MockUserCommandPort
		mockQry *mock_user_domain.MockUserQueryPort
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		cmd := mock_user_domain.NewMockUserCommandPort(ctrl)
		qry := mock_user_domain.NewMockUserQueryPort(ctrl)
		return &testSuite{sut: &Handler{cmd: cmd, qry: qry}, mockCmd: cmd, mockQry: qry}
	}

	t.Run("return error when command fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockCmd.EXPECT().UnlockUser(ctx, "user-1").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.UnlockUser(ctx, connect.NewRequest(&iamv1.UnlockUserRequest{Id: "user-1"}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return user on success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		now := time.Now()
		out := &domain.UserOutput{ID: "user-1", Email: "user@example.com", Locked: false, CreatedAt: now}
		s.mockCmd.EXPECT().UnlockUser(ctx, "user-1").Return(out, nil)
		// act
		resp, err := s.sut.UnlockUser(ctx, connect.NewRequest(&iamv1.UnlockUserRequest{Id: "user-1"}))
		// assert
		assert.NoError(t, err)
		assert.False(t, resp.Msg.User.Locked)
	})
}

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
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/usecase"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	mockoutbox "github.com/vtuanjsorg/monorepo/libs/go/outboxevent/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
)

// The handler runs on the real usecases; only the repository, querier and
// outbox are mocked. ctx carries a stub tx so usecases that open WithTx run
// inline without a pool.

type testSuite struct {
	sut        *Handler
	mockUsers  *mock_user_domain.MockUserRepository
	mockQ      *mock_user_repo.MockQuerier
	mockOutbox *mockoutbox.MockOutboxEvents
}

func newSuite(ctrl *gomock.Controller) *testSuite {
	users := mock_user_domain.NewMockUserRepository(ctrl)
	q := mock_user_repo.NewMockQuerier(ctrl)
	outbox := mockoutbox.NewMockOutboxEvents(ctrl)
	h := NewHandler(usecase.NewCommand(nil, users, outbox), usecase.NewQuery(nil, q))
	return &testSuite{sut: h, mockUsers: users, mockQ: q, mockOutbox: outbox}
}

func newCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return testutil.StubTxCtx(ctx)
}

func validCode(kind string) *domain.UserCode {
	return &domain.UserCode{ID: "c1", UserID: "user-1", Kind: kind, ExpiresAt: time.Now().Add(time.Hour)}
}

func TestUserHandler_RegisterUser(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.RegisterUserRequest{Email: "new@example.com", Password: "pass"})

	t.Run("return error when email already exists", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).
			Return(nil, errs.NewDuplicateError("EMAIL_ALREADY_EXISTS", "email already registered", nil))
		// act
		resp, err := s.sut.RegisterUser(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	})

	t.Run("return user when registration succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		saved := &domain.User{ID: "user-1", Email: "new@example.com", Name: "New User", CreatedAt: time.Now()}
		s.mockUsers.EXPECT().InsertUser(gomock.Any(), gomock.Any()).Return(saved, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		s.mockOutbox.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
		// act
		resp, err := s.sut.RegisterUser(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.Equal(t, "new@example.com", resp.Msg.User.Email)
	})
}

func TestUserHandler_VerifyEmail(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.VerifyEmailRequest{Code: "abc"})

	t.Run("return not found when code does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "abc", domain.CodeKindEmailVerification).
			Return(nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.VerifyEmail(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return user when email is verified", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "abc", domain.CodeKindEmailVerification).
			Return(validCode(domain.CodeKindEmailVerification), nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "user-1", gomock.Any()).
			Return(&domain.User{ID: "user-1", Activated: true}, nil)
		// act
		resp, err := s.sut.VerifyEmail(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.True(t, resp.Msg.User.Activated)
	})
}

func TestUserHandler_ResendVerification(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ResendVerificationRequest{Username: "u@example.com"})

	t.Run("return ok when user does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "u@example.com").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.ResendVerification(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "verification email sent", resp.Msg.Message)
	})

	t.Run("return ok when a new code is sent", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "u@example.com").Return(&domain.User{ID: "user-1"}, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		// act
		resp, err := s.sut.ResendVerification(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "verification email sent", resp.Msg.Message)
	})
}

func TestUserHandler_ForgotPassword(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ForgotPasswordRequest{Username: "u@example.com"})

	t.Run("return empty user when email is unknown", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "u@example.com").Return(nil, errors.New("not found"))
		// act
		resp, err := s.sut.ForgotPassword(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Empty(t, resp.Msg.User.Id)
	})

	t.Run("return user when reset code is issued", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindByEmail(gomock.Any(), "u@example.com").
			Return(&domain.User{ID: "user-1", Email: "u@example.com"}, nil)
		s.mockUsers.EXPECT().SaveCode(gomock.Any(), gomock.Any()).Return(nil)
		// act
		resp, err := s.sut.ForgotPassword(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

func TestUserHandler_ResetPassword(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.ResetPasswordRequest{Code: "abc", NewPassword: "new-pass"})

	t.Run("return not found when code does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "abc", domain.CodeKindPasswordReset).
			Return(nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "not found", nil))
		// act
		resp, err := s.sut.ResetPassword(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return user when password is reset", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().FindCode(gomock.Any(), "abc", domain.CodeKindPasswordReset).
			Return(validCode(domain.CodeKindPasswordReset), nil)
		s.mockUsers.EXPECT().MarkCodeUsed(gomock.Any(), "c1").Return(nil)
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "user-1", gomock.Any()).
			Return(&domain.User{ID: "user-1"}, nil)
		// act
		resp, err := s.sut.ResetPassword(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

func TestUserHandler_GetCurrentUser(t *testing.T) {
	t.Parallel()
	ctx := cserver.SetAuthClaims(newCtx(t), "user-1", "jti", "")

	t.Run("return not found when user does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetCurrentUser(gomock.Any(), gomock.Any(), userdb.GetCurrentUserParams{ID: "user-1"}).Return(nil, nil)
		// act
		resp, err := s.sut.GetCurrentUser(ctx, connect.NewRequest(&iamv1.GetCurrentUserRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return user without org when no org_id is given", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetCurrentUser(gomock.Any(), gomock.Any(), userdb.GetCurrentUserParams{ID: "user-1"}).
			Return(&userdb.GetCurrentUserRow{ID: "user-1", Email: "user@example.com"}, nil)
		// act
		resp, err := s.sut.GetCurrentUser(ctx, connect.NewRequest(&iamv1.GetCurrentUserRequest{}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.Nil(t, resp.Msg.Org)
		assert.Empty(t, resp.Msg.OrgRoles)
	})

	t.Run("return user with org info and org_roles when org_id provided", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		orgID, name, code, logo := "org-1", "Acme", "ACME", "https://example.com/logo.png"
		s.mockQ.EXPECT().GetCurrentUser(gomock.Any(), gomock.Any(), userdb.GetCurrentUserParams{ID: "user-1", OrgID: &orgID}).
			Return(&userdb.GetCurrentUserRow{
				ID: "user-1", OrgID: &orgID, OrgName: &name, OrgCode: &code, OrgLogoUrl: &logo,
				OrgRoleIds: []string{"role-1", "role-2"}, OrgRoleNames: []string{"ADMIN", "MEMBER"},
			}, nil)
		// act
		resp, err := s.sut.GetCurrentUser(ctx, connect.NewRequest(&iamv1.GetCurrentUserRequest{OrgId: "org-1"}))
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "org-1", resp.Msg.Org.Id)
		assert.Equal(t, "Acme", resp.Msg.Org.Name)
		assert.Equal(t, "ACME", resp.Msg.Org.Code)
		assert.Equal(t, logo, resp.Msg.Org.LogoUrl)
		assert.Len(t, resp.Msg.OrgRoles, 2)
		assert.Equal(t, "role-1", resp.Msg.OrgRoles[0].Id)
		assert.Equal(t, "ADMIN", resp.Msg.OrgRoles[0].Name)
		assert.Equal(t, "MEMBER", resp.Msg.OrgRoles[1].Name)
	})
}

func TestUserHandler_ChangePassword(t *testing.T) {
	t.Parallel()
	ctx := cserver.SetAuthClaims(newCtx(t), "user-1", "jti", "")
	req := connect.NewRequest(&iamv1.ChangePasswordRequest{OldPassword: "old-pass", NewPassword: "new-pass"})
	oldHash, err := sharedcrypto.Hash("old-pass")
	if err != nil {
		t.Fatal(err)
	}
	// applyTo runs the usecase's mutateFn against a stored user, like the repo.
	applyTo := func(u *domain.User) func(context.Context, string, func(*domain.User) error) (*domain.User, error) {
		return func(_ context.Context, _ string, mutate func(*domain.User) error) (*domain.User, error) {
			if err := mutate(u); err != nil {
				return nil, err
			}
			return u, nil
		}
	}

	t.Run("return unauthenticated when old password is wrong", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "user-1", gomock.Any()).
			DoAndReturn(applyTo(&domain.User{ID: "user-1", Password: "not-the-old-hash"}))
		// act
		resp, err := s.sut.ChangePassword(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	})

	t.Run("return user when password is changed", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "user-1", gomock.Any()).
			DoAndReturn(applyTo(&domain.User{ID: "user-1", Password: oldHash, ChangePassRequired: true}))
		// act
		resp, err := s.sut.ChangePassword(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
		assert.False(t, resp.Msg.User.ChangePassRequired)
	})
}

func TestUserHandler_ListUsers(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	t.Run("return error when list query fails", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListUsers(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		// act
		resp, err := s.sut.ListUsers(ctx, connect.NewRequest(&iamv1.ListUsersRequest{}))
		// assert
		assert.Nil(t, resp)
		assert.Error(t, err)
	})

	t.Run("return users when list succeeds", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().ListUsers(gomock.Any(), gomock.Any(), gomock.Any()).Return([]userdb.ListUsersRow{
			{ID: "user-1", Email: "a@example.com"},
			{ID: "user-2", Email: "b@example.com"},
		}, nil)
		s.mockQ.EXPECT().CountUsers(gomock.Any(), gomock.Any(), gomock.Any()).Return(int64(2), nil)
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
	ctx := newCtx(t)
	req := connect.NewRequest(&iamv1.GetUserRequest{Id: "user-1"})

	t.Run("return not found when user does not exist", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).Return(nil, nil)
		// act
		resp, err := s.sut.GetUser(ctx, req)
		// assert
		assert.Nil(t, resp)
		assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	})

	t.Run("return user when found", func(t *testing.T) {
		// arrange
		s := newSuite(gomock.NewController(t))
		s.mockQ.EXPECT().GetUserByID(gomock.Any(), gomock.Any(), userdb.GetUserByIDParams{ID: "user-1"}).
			Return(&userdb.GetUserByIDRow{ID: "user-1", Email: "u@example.com"}, nil)
		// act
		resp, err := s.sut.GetUser(ctx, req)
		// assert
		assert.NoError(t, err)
		assert.Equal(t, "user-1", resp.Msg.User.Id)
	})
}

// Activate/Block/Unlock share one shape: RetryUpdateUser → toUserMsg.
func TestUserHandler_AccountStatus(t *testing.T) {
	t.Parallel()
	ctx := newCtx(t)

	cases := []struct {
		name string
		call func(h *Handler) (*iamv1.UserMessage, error)
	}{
		{"activate", func(h *Handler) (*iamv1.UserMessage, error) {
			r, err := h.ActivateUser(ctx, connect.NewRequest(&iamv1.ActivateUserRequest{Id: "user-1"}))
			if err != nil {
				return nil, err
			}
			return r.Msg.User, nil
		}},
		{"block", func(h *Handler) (*iamv1.UserMessage, error) {
			r, err := h.BlockUser(ctx, connect.NewRequest(&iamv1.BlockUserRequest{Id: "user-1"}))
			if err != nil {
				return nil, err
			}
			return r.Msg.User, nil
		}},
		{"unlock", func(h *Handler) (*iamv1.UserMessage, error) {
			r, err := h.UnlockUser(ctx, connect.NewRequest(&iamv1.UnlockUserRequest{Id: "user-1"}))
			if err != nil {
				return nil, err
			}
			return r.Msg.User, nil
		}},
	}
	for _, tc := range cases {
		t.Run("return error when "+tc.name+" fails", func(t *testing.T) {
			// arrange
			s := newSuite(gomock.NewController(t))
			s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "user-1", gomock.Any()).
				Return(nil, errs.NewNotFoundError("USER_NOT_FOUND", "user not found", nil))
			// act
			msg, err := tc.call(s.sut)
			// assert
			assert.Nil(t, msg)
			assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
		})

		t.Run("return user when "+tc.name+" succeeds", func(t *testing.T) {
			// arrange
			s := newSuite(gomock.NewController(t))
			s.mockUsers.EXPECT().RetryUpdateUser(gomock.Any(), "user-1", gomock.Any()).
				Return(&domain.User{ID: "user-1"}, nil)
			// act
			msg, err := tc.call(s.sut)
			// assert
			assert.NoError(t, err)
			assert.Equal(t, "user-1", msg.Id)
		})
	}
}

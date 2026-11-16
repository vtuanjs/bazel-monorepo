package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/db"
	mockdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/cserver"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestQuery_GetCurrentUser(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	authCtx := cserver.SetAuthClaims(ctx, "u1", "jti", "")

	type testSuite struct {
		sut   *Query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mq}, mockQ: mq}
	}

	t.Run("return error when query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetCurrentUser(authCtx, gomock.Any(), userdb.GetCurrentUserParams{ID: "u1"}).Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GetCurrentUser(authCtx, "")
		// assert
		assert.Error(t, err)
	})

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetCurrentUser(authCtx, gomock.Any(), userdb.GetCurrentUserParams{ID: "u1"}).Return(nil, nil)
		// act
		_, err := s.sut.GetCurrentUser(authCtx, "")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return user without org when no org is requested", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		role := userdb.UserRole("USER")
		row := &userdb.GetCurrentUserRow{ID: "u1", Email: "user@test.com", Role: &role}
		s.mockQ.EXPECT().GetCurrentUser(authCtx, gomock.Any(), userdb.GetCurrentUserParams{ID: "u1"}).Return(row, nil)
		// act
		out, err := s.sut.GetCurrentUser(authCtx, "")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.User.ID)
		assert.Equal(t, "user@test.com", out.User.Email)
		assert.Equal(t, domain.RoleUser, out.User.Role)
		assert.Nil(t, out.Org)
		assert.Empty(t, out.OrgRoles)
	})

	t.Run("return user with org and roles when org is requested", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		orgID, name, code, logo := "org-1", "Acme", "ACME", "https://example.com/logo.png"
		row := &userdb.GetCurrentUserRow{
			ID: "u1", OrgID: &orgID, OrgName: &name, OrgCode: &code, OrgLogoUrl: &logo,
			OrgRoleIds: []string{"role-1", "role-2"}, OrgRoleNames: []string{"ADMIN", "MEMBER"},
		}
		s.mockQ.EXPECT().GetCurrentUser(authCtx, gomock.Any(), userdb.GetCurrentUserParams{ID: "u1", OrgID: &orgID}).Return(row, nil)
		// act
		out, err := s.sut.GetCurrentUser(authCtx, "org-1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, &domain.OrgInfo{ID: "org-1", Name: "Acme", Code: "ACME", LogoURL: logo}, out.Org)
		assert.Equal(t, []domain.OrgRoleInfo{{ID: "role-1", Name: "ADMIN"}, {ID: "role-2", Name: "MEMBER"}}, out.OrgRoles)
	})
}

func TestQuery_GetByID(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mq}, mockQ: mq}
	}

	t.Run("return not found error when row is nil", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "u1"}).Return(nil, nil)
		// act
		_, err := s.sut.GetByID(ctx, "u1")
		// assert
		assert.Error(t, err)
	})

	t.Run("return user output when found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		row := &userdb.GetUserByIDRow{ID: "u1", Email: "user@test.com", Name: "Test"}
		s.mockQ.EXPECT().GetUserByID(ctx, gomock.Any(), userdb.GetUserByIDParams{ID: "u1"}).Return(row, nil)
		// act
		out, err := s.sut.GetByID(ctx, "u1")
		// assert
		assert.Nil(t, err)
		assert.Equal(t, "u1", out.ID)
	})
}

func TestQuery_List(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut   *Query
		mockQ *mockdb.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mq := mockdb.NewMockQuerier(ctrl)
		return &testSuite{sut: &Query{q: mq}, mockQ: mq}
	}

	t.Run("return error when list fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), gomock.Any()).Return(nil, errors.New("db error"))
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 10})
		assert.Error(t, err)
	})

	t.Run("apply default limit 50 when limit is zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Lmt: 50}).Return([]userdb.ListUsersRow{}, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{}).Return(int64(0), nil)
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 0})
		assert.Nil(t, err)
	})

	t.Run("apply default limit 50 when limit exceeds 100", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Lmt: 50}).Return([]userdb.ListUsersRow{}, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{}).Return(int64(0), nil)
		_, _, err := s.sut.List(ctx, domain.ListInput{Limit: 200})
		assert.Nil(t, err)
	})

	t.Run("return users and total when list succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		rows := []userdb.ListUsersRow{{ID: "u1"}, {ID: "u2"}}
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Off: 5, Lmt: 20}).Return(rows, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{}).Return(int64(2), nil)
		out, total, err := s.sut.List(ctx, domain.ListInput{Limit: 20, Offset: 5})
		assert.Nil(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, out, 2)
	})

	t.Run("wrap search term with wildcards when search is set", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		s := newSuite(ctrl)
		search := "jane"
		wrapped := "%jane%"
		s.mockQ.EXPECT().ListUsers(ctx, gomock.Any(), userdb.ListUsersParams{Search: &wrapped, Lmt: 50}).Return([]userdb.ListUsersRow{}, nil)
		s.mockQ.EXPECT().CountUsers(ctx, gomock.Any(), userdb.CountUsersParams{Search: &wrapped}).Return(int64(0), nil)
		_, _, err := s.sut.List(ctx, domain.ListInput{Search: &search})
		assert.Nil(t, err)
	})
}

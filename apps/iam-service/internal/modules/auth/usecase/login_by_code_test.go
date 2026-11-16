package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/constants"
	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"go.uber.org/mock/gomock"
)

func TestCommand_LoginByCode(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *command
		mockUsers  *mock_user_domain.MockUserRepository
		mockTokens *mock_token_domain.MockTokenRepository
		mockOrgq   *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		mo := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:        &command{users: mu, tokens: mt, jwt: testJWTCfg, orgq: mo},
			mockUsers:  mu,
			mockTokens: mt,
			mockOrgq:   mo,
		}
	}

	t.Run("return error when code not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(gomock.Any(), gomock.Any(), userdomain.CodeKindLoginCode).Return(nil, errs.NewNotFoundError("USER_CODE_NOT_FOUND", "user code not found", nil))
		// act
		_, err := s.sut.LoginByCode(context.Background(), "bad-code")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when code already used", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		usedAt := time.Now()
		uc := &userdomain.UserCode{ID: "uc1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour), UsedAt: &usedAt}
		s.mockUsers.EXPECT().FindCode(ctx, "used-code", userdomain.CodeKindLoginCode).Return(uc, nil)
		// act
		_, err := s.sut.LoginByCode(ctx, "used-code")
		// assert
		assert.True(t, errs.IsConflictError(err))
	})

	t.Run("return error when code is expired", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &userdomain.UserCode{ID: "uc1", UserID: "u1", ExpiresAt: time.Now().Add(-time.Hour)}
		s.mockUsers.EXPECT().FindCode(ctx, "expired-code", userdomain.CodeKindLoginCode).Return(uc, nil)
		// act
		_, err := s.sut.LoginByCode(ctx, "expired-code")
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return db error when loading the code fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		s.mockUsers.EXPECT().FindCode(ctx, "code", userdomain.CodeKindLoginCode).Return(nil, errors.New("db down"))
		// act
		_, err := s.sut.LoginByCode(ctx, "code")
		// assert
		assert.EqualError(t, err, "db down")
	})

	t.Run("return already used without issuing tokens when a concurrent request consumed the code", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange — no GetUserByID / token issuance expected
		s := newSuite(ctrl)
		uc := &userdomain.UserCode{ID: "uc1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(ctx, "code", userdomain.CodeKindLoginCode).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "uc1").
			Return(errs.NewConflictError("USER_CODE_ALREADY_USED", "code already used or expired", nil))
		// act
		_, err := s.sut.LoginByCode(ctx, "code")
		// assert
		assert.True(t, errs.IsKey(err, "USER_CODE_ALREADY_USED"))
	})

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &userdomain.UserCode{ID: "uc1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockUsers.EXPECT().FindCode(ctx, "valid-code", userdomain.CodeKindLoginCode).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "uc1").Return(nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.LoginByCode(ctx, "valid-code")
		// assert
		assert.Error(t, err)
	})

	t.Run("return output with orgs when login succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &userdomain.UserCode{ID: "uc1", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1", Name: "Alice", Email: "alice@example.com", Role: userdomain.UserRole(constants.RoleUser)}
		logoURL := "https://example.com/logo.png"
		orgs := []orgdb.Organization{
			{ID: "org1", Name: "Org One", Code: "ORG1", LogoUrl: &logoURL},
		}
		s.mockUsers.EXPECT().FindCode(ctx, "valid-code", userdomain.CodeKindLoginCode).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "uc1").Return(nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(u, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockOrgq.EXPECT().ListOrganizationsByUserID(ctx, gomock.Any(), orgdb.ListOrganizationsByUserIDParams{UserID: "u1"}).Return(orgs, nil)
		// act
		out, err := s.sut.LoginByCode(ctx, "valid-code")
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.Token)
		assert.NotEmpty(t, out.RefreshToken)
		assert.Equal(t, "u1", out.ID)
		assert.Equal(t, []authdomain.OrgSummary{
			{ID: "org1", Name: "Org One", Code: "ORG1", LogoURL: logoURL},
		}, out.Orgs)
	})

	t.Run("return empty orgs when user has no memberships", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &userdomain.UserCode{ID: "uc2", UserID: "u2", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u2", Role: userdomain.UserRole(constants.RoleUser)}
		s.mockUsers.EXPECT().FindCode(ctx, "valid-code2", userdomain.CodeKindLoginCode).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "uc2").Return(nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u2").Return(u, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockOrgq.EXPECT().ListOrganizationsByUserID(ctx, gomock.Any(), orgdb.ListOrganizationsByUserIDParams{UserID: "u2"}).Return(nil, nil)
		// act
		out, err := s.sut.LoginByCode(ctx, "valid-code2")
		// assert
		assert.Nil(t, err)
		assert.Empty(t, out.Orgs)
	})

	t.Run("return output with empty orgs when org query fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		uc := &userdomain.UserCode{ID: "uc3", UserID: "u3", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u3", Role: userdomain.UserRole(constants.RoleUser)}
		s.mockUsers.EXPECT().FindCode(ctx, "valid-code3", userdomain.CodeKindLoginCode).Return(uc, nil)
		s.mockUsers.EXPECT().MarkCodeUsed(ctx, "uc3").Return(nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u3").Return(u, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockOrgq.EXPECT().ListOrganizationsByUserID(ctx, gomock.Any(), orgdb.ListOrganizationsByUserIDParams{UserID: "u3"}).Return(nil, errors.New("db error"))
		// act
		out, err := s.sut.LoginByCode(ctx, "valid-code3")
		// assert
		assert.Nil(t, err)
		assert.Empty(t, out.Orgs)
	})
}

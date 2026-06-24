package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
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

	t.Run("return error when user not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-un", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-un", ExpiresAt: time.Now().Add(time.Hour)}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-un").Return(stored, nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when user is blocked", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-bl", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-bl", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1", Locked: true, Activated: true}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-bl").Return(stored, nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(u, nil)
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.True(t, errs.IsForbiddenError(err))
		assert.True(t, errs.IsKey(err, "USER_ACCOUNT_BLOCKED"))
	})

	t.Run("return error when user is not active", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-na", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-na", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1", Activated: false}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-na").Return(stored, nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(u, nil)
		// act
		_, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.True(t, errs.IsForbiddenError(err))
		assert.True(t, errs.IsKey(err, "USER_ACCOUNT_NOT_ACTIVE"))
	})

	t.Run("return token pair when refresh token is valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		refreshToken := makeTokenWithKind(testJWTCfg.Secret, "u1", "jti-ok", "REFRESH")
		stored := &tokendomain.Token{ID: "tid", JTI: "jti-ok", ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1", Activated: true}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, "jti-ok").Return(stored, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(u, nil)
		// act
		out, err := s.sut.GenerateToken(ctx, refreshToken)
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.AccessToken)
		assert.NotEmpty(t, out.RefreshToken)
	})

	t.Run("return org-scoped token pair with current role when org refresh token is valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		orgRefresh, _ := sharedjwt.GenerateRefreshToken(testJWTCfg, sharedjwt.AccessTokenInput{
			UserID:   "u1",
			Role:     "USER",
			OrgID:    "org-1",
			OrgCode:  "ORG1",
			OrgRoles: []string{"OLD_ROLE"},
		})
		stored := &tokendomain.Token{ID: "tid", JTI: orgRefresh.JTI, ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1", Role: userdomain.RoleUser, Activated: true}
		member := &orgdb.OrgMember{ID: "mem-1", UserID: "u1", OrgID: "org-1"}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, orgRefresh.JTI).Return(stored, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(u, nil)
		s.mockOrgq.EXPECT().GetOrgMemberByUserAndOrg(ctx, gomock.Any(), orgdb.GetOrgMemberByUserAndOrgParams{UserID: "u1", OrgID: "org-1"}).Return(member, nil)
		s.mockOrgq.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "mem-1"}).Return([]string{"role-new"}, nil)
		// act
		out, err := s.sut.GenerateToken(ctx, orgRefresh.Token)
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.AccessToken)
		// verify the new access token carries the updated roles, not the stale one
		parsed, _ := sharedjwt.ParseJTI(testJWTCfg.Secret, out.AccessToken)
		assert.Equal(t, "USER", parsed.Role)
		assert.Equal(t, "org-1", parsed.OrgID)
		assert.Equal(t, "ORG1", parsed.OrgCode)
		assert.Equal(t, []string{"role-new"}, parsed.OrgRoles)
		parsedRefresh, _ := sharedjwt.ParseJTI(testJWTCfg.Secret, out.RefreshToken)
		assert.Equal(t, "USER", parsedRefresh.Role)
		assert.Equal(t, "org-1", parsedRefresh.OrgID)
		assert.Equal(t, "ORG1", parsedRefresh.OrgCode)
	})

	t.Run("return error when user is no longer a member of the org", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		orgRefresh, _ := sharedjwt.GenerateRefreshToken(testJWTCfg, sharedjwt.AccessTokenInput{
			UserID:   "u1",
			OrgID:    "org-1",
			OrgCode:  "ORG1",
			OrgRoles: []string{"MEMBER"},
		})
		stored := &tokendomain.Token{ID: "tid", JTI: orgRefresh.JTI, ExpiresAt: time.Now().Add(time.Hour)}
		u := &userdomain.User{ID: "u1", Activated: true}
		s.mockTokens.EXPECT().GetTokenByJTI(ctx, orgRefresh.JTI).Return(stored, nil)
		s.mockUsers.EXPECT().GetUserByID(ctx, "u1").Return(u, nil)
		s.mockOrgq.EXPECT().GetOrgMemberByUserAndOrg(ctx, gomock.Any(), orgdb.GetOrgMemberByUserAndOrgParams{UserID: "u1", OrgID: "org-1"}).Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.GenerateToken(ctx, orgRefresh.Token)
		// assert
		assert.True(t, errs.IsForbiddenError(err))
	})
}

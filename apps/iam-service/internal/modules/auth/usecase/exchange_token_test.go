package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	mock_org_repo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/mock"
	mock_token_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain/mock"
	mock_user_domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain/mock"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"go.uber.org/mock/gomock"
)

func TestCommand_ExchangeToken(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	type testSuite struct {
		sut        *command
		mockTokens *mock_token_domain.MockTokenRepository
		mockOrgq   *mock_org_repo.MockQuerier
	}
	newSuite := func(ctrl *gomock.Controller) *testSuite {
		mu := mock_user_domain.NewMockUserRepository(ctrl)
		mt := mock_token_domain.NewMockTokenRepository(ctrl)
		mo := mock_org_repo.NewMockQuerier(ctrl)
		return &testSuite{
			sut:        &command{users: mu, tokens: mt, jwt: testJWTCfg, orgq: mo},
			mockTokens: mt,
			mockOrgq:   mo,
		}
	}

	t.Run("return error when access token is invalid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		// act
		_, err := s.sut.ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: "not-a-jwt", OrgCode: "ORG1"})
		// assert
		assert.True(t, errs.IsUnauthorizedError(err))
	})

	t.Run("return error when organization not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		generated, _ := sharedjwt.GenerateAccessToken(testJWTCfg, sharedjwt.AccessTokenInput{UserID: "u1", Role: "USER"})
		s.mockOrgq.EXPECT().GetOrganizationByCode(ctx, gomock.Any(), orgdb.GetOrganizationByCodeParams{Code: "UNKNOWN"}).
			Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: generated.Token, OrgCode: "UNKNOWN"})
		// assert
		assert.True(t, errs.IsNotFoundError(err))
	})

	t.Run("return error when user is not a member", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		generated, _ := sharedjwt.GenerateAccessToken(testJWTCfg, sharedjwt.AccessTokenInput{UserID: "u1", Role: "USER"})
		org := &orgdb.Organization{ID: "org-1", Code: "ORG1", Name: "Org One"}
		s.mockOrgq.EXPECT().GetOrganizationByCode(ctx, gomock.Any(), orgdb.GetOrganizationByCodeParams{Code: "ORG1"}).
			Return(org, nil)
		s.mockOrgq.EXPECT().GetOrgMemberByUserAndOrg(ctx, gomock.Any(), orgdb.GetOrgMemberByUserAndOrgParams{UserID: "u1", OrgID: "org-1"}).
			Return(nil, errors.New("not found"))
		// act
		_, err := s.sut.ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: generated.Token, OrgCode: "ORG1"})
		// assert
		assert.True(t, errs.IsForbiddenError(err))
	})

	t.Run("return error when listing org roles fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		generated, _ := sharedjwt.GenerateAccessToken(testJWTCfg, sharedjwt.AccessTokenInput{UserID: "u1", Role: "USER"})
		org := &orgdb.Organization{ID: "org-1", Code: "ORG1", Name: "Org One"}
		member := &orgdb.OrgMember{ID: "mem-1", UserID: "u1", OrgID: "org-1"}
		s.mockOrgq.EXPECT().GetOrganizationByCode(ctx, gomock.Any(), orgdb.GetOrganizationByCodeParams{Code: "ORG1"}).
			Return(org, nil)
		s.mockOrgq.EXPECT().GetOrgMemberByUserAndOrg(ctx, gomock.Any(), orgdb.GetOrgMemberByUserAndOrgParams{UserID: "u1", OrgID: "org-1"}).
			Return(member, nil)
		s.mockOrgq.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "mem-1"}).
			Return(nil, errors.New("db error"))
		// act
		_, err := s.sut.ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: generated.Token, OrgCode: "ORG1"})
		// assert
		assert.Error(t, err)
	})

	t.Run("return token pair when exchange succeeds", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		// arrange
		s := newSuite(ctrl)
		generated, _ := sharedjwt.GenerateAccessToken(testJWTCfg, sharedjwt.AccessTokenInput{UserID: "u1", Role: "USER"})
		org := &orgdb.Organization{ID: "org-1", Code: "ORG1", Name: "Org One"}
		member := &orgdb.OrgMember{ID: "mem-1", UserID: "u1", OrgID: "org-1"}
		s.mockOrgq.EXPECT().GetOrganizationByCode(ctx, gomock.Any(), orgdb.GetOrganizationByCodeParams{Code: "ORG1"}).
			Return(org, nil)
		s.mockOrgq.EXPECT().GetOrgMemberByUserAndOrg(ctx, gomock.Any(), orgdb.GetOrgMemberByUserAndOrgParams{UserID: "u1", OrgID: "org-1"}).
			Return(member, nil)
		s.mockOrgq.EXPECT().ListRoleIDsByMember(ctx, gomock.Any(), orgdb.ListRoleIDsByMemberParams{OrgMemberID: "mem-1"}).
			Return([]string{"role-1", "role-2"}, nil)
		s.mockTokens.EXPECT().SaveToken(ctx, gomock.Any()).Return(nil).AnyTimes()
		// act
		out, err := s.sut.ExchangeToken(ctx, authdomain.ExchangeTokenInput{AccessToken: generated.Token, OrgCode: "ORG1"})
		// assert
		assert.Nil(t, err)
		assert.NotEmpty(t, out.AccessToken)
		assert.NotEmpty(t, out.RefreshToken)
		assert.Greater(t, out.AccessTokenExpiresAt, time.Now().UnixMilli())
		// access token should carry all org roles
		parsedAccess, _ := sharedjwt.ParseJTI(testJWTCfg.Secret, out.AccessToken)
		assert.Equal(t, "USER", parsedAccess.Role)
		assert.Equal(t, []string{"role-1", "role-2"}, parsedAccess.OrgRoles)
		// verify refresh token carries org context but no roles (re-fetched at next refresh)
		parsedRefresh, _ := sharedjwt.ParseJTI(testJWTCfg.Secret, out.RefreshToken)
		assert.Equal(t, "USER", parsedRefresh.Role)
		assert.Equal(t, "org-1", parsedRefresh.OrgID)
		assert.Equal(t, "ORG1", parsedRefresh.OrgCode)
	})
}

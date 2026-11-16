//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	orgdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository/db"
	tokendomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/domain"
	tokenrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository"
	tokendb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository/db"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type AuthSuite struct {
	testutil.DBSuite
	cmd *Command
}

func TestAuthSuite(t *testing.T) {
	suite.Run(t, new(AuthSuite))
}

func (s *AuthSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *AuthSuite) SetupTest() {
	s.DBSuite.SetupTest()
	jwtCfg, err := sharedjwt.NewConfig("integ-test-secret", "15m", "7d")
	s.Require().NoError(err)
	users := userrepo.NewPostgres(s.Pool)
	tokens := tokenrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, users, tokens, jwtCfg, orgdb.New())
}

// ─── DirectLogin ─────────────────────────────────────────────────────────────

func (s *AuthSuite) TestDirectLogin_Success() {
	out, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: "alice@vtuan.js",
		Password: "123456",
	})

	s.NoError(err)
	s.NotEmpty(out.Token)
	s.NotEmpty(out.RefreshToken)
	s.Equal("alice@vtuan.js", out.Email)

	parsed, err := sharedjwt.ParseJTI(s.cmd.jwt.Secret, out.RefreshToken)
	s.Require().NoError(err)
	row, err := tokendb.New().GetTokenByJTI(s.Ctx, s.Tx, tokendb.GetTokenByJTIParams{Jti: parsed.JTI})
	s.Require().NoError(err)
	s.Require().NotNil(row)
	s.Equal(string(tokendomain.KindRefresh), row.Kind)
	s.Nil(row.RevokedAt)
}

func (s *AuthSuite) TestDirectLogin_InvalidCredentials() {
	_, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: "no.such.user@integ.test",
		Password: "wrong",
	})

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestDirectLogin_AccountNotActive() {
	_, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: "inactive.user@vtuan.js",
		Password: "123456",
	})

	s.True(errs.IsForbiddenError(err))
}

func (s *AuthSuite) TestDirectLogin_WrongPassword() {
	_, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: "alice@vtuan.js",
		Password: "WrongPassword!",
	})

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestDirectLogin_UserRoleIncludesOrgs() {
	// alice@vtuan.js has role USER and is a member of org-alpha and org-epsilon (seed data)
	out, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: "alice@vtuan.js",
		Password: "123456",
	})

	s.NoError(err)
	s.NotEmpty(out.Orgs)
	s.Len(out.Orgs, 2)
}

// ─── Login (code generation) ─────────────────────────────────────────────────

func (s *AuthSuite) TestLogin_Success() {
	out, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{
		Username: "bob@vtuan.js",
		Password: "123456",
	})

	s.NoError(err)
	s.NotEmpty(out.Code)
	s.Positive(out.Expired)
}

func (s *AuthSuite) TestLogin_InvalidCredentials() {
	_, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{
		Username: "no.such.user@integ.test",
		Password: "wrong",
	})

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestLogin_AccountNotActive() {
	_, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{
		Username: "inactive.user@vtuan.js",
		Password: "123456",
	})

	s.True(errs.IsForbiddenError(err))
}

func (s *AuthSuite) TestLogin_WrongPassword() {
	_, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{
		Username: "bob@vtuan.js",
		Password: "WrongPassword!",
	})

	s.True(errs.IsUnauthorizedError(err))
}

// ─── LoginByCode ─────────────────────────────────────────────────────────────

func (s *AuthSuite) TestLoginByCode_Success() {
	loginOut, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{Username: "charlie@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	out, err := s.cmd.LoginByCode(s.Ctx, loginOut.Code)

	s.NoError(err)
	s.Equal("charlie@vtuan.js", out.Email)
	s.NotEmpty(out.Token)
	s.NotEmpty(out.RefreshToken)
	s.Positive(out.Expired)
	s.Positive(out.RefreshTokenExpired)

	parsed, err := sharedjwt.ParseJTI(s.cmd.jwt.Secret, out.RefreshToken)
	s.Require().NoError(err)
	row, err := tokendb.New().GetTokenByJTI(s.Ctx, s.Tx, tokendb.GetTokenByJTIParams{Jti: parsed.JTI})
	s.Require().NoError(err)
	s.Require().NotNil(row)
	s.Equal(string(tokendomain.KindRefresh), row.Kind)
}

func (s *AuthSuite) TestLoginByCode_IncludesOrgsForUserRole() {
	// alice@vtuan.js has role USER and is a member of org-alpha and org-epsilon (seed data)
	loginOut, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{Username: "alice@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	out, err := s.cmd.LoginByCode(s.Ctx, loginOut.Code)

	s.NoError(err)
	s.NotEmpty(out.Orgs)
	s.Len(out.Orgs, 2)
}

func (s *AuthSuite) TestLoginByCode_CodeNotFound() {
	_, err := s.cmd.LoginByCode(s.Ctx, "nonexistent-code-xyz")

	s.True(errs.IsNotFoundError(err))
}

func (s *AuthSuite) TestLoginByCode_CodeAlreadyUsed() {
	var userID string
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, `SELECT id FROM users WHERE email = $1`, "alice@vtuan.js").Scan(&userID))
	userRepo := userrepo.NewPostgres(s.Pool)
	uc := &userdomain.UserCode{
		UserID:    userID,
		Code:      "test-already-used-code",
		Kind:      userdomain.CodeKindLoginCode,
		ExpiresAt: time.Now().UTC().Add(5 * time.Minute),
	}
	s.Require().NoError(userRepo.SaveCode(s.Ctx, uc))
	s.Require().NoError(userRepo.MarkCodeUsed(s.Ctx, uc.ID))

	_, err := s.cmd.LoginByCode(s.Ctx, uc.Code)

	s.True(errs.IsConflictError(err))
}

func (s *AuthSuite) TestLoginByCode_CodeExpired() {
	var userID string
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, `SELECT id FROM users WHERE email = $1`, "alice@vtuan.js").Scan(&userID))
	userRepo := userrepo.NewPostgres(s.Pool)
	uc := &userdomain.UserCode{
		UserID:    userID,
		Code:      "test-expired-code",
		Kind:      userdomain.CodeKindLoginCode,
		ExpiresAt: time.Now().UTC().Add(-1 * time.Minute),
	}
	s.Require().NoError(userRepo.SaveCode(s.Ctx, uc))

	_, err := s.cmd.LoginByCode(s.Ctx, uc.Code)

	s.True(errs.IsNotFoundError(err))
}

// ─── GenerateToken (Refresh) ─────────────────────────────────────────────────

func (s *AuthSuite) TestGenerateToken_Success() {
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "diana@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	out, err := s.cmd.GenerateToken(s.Ctx, loginOut.RefreshToken)

	s.NoError(err)
	s.NotEmpty(out.AccessToken)
	s.NotEmpty(out.RefreshToken)

	oldParsed, err := sharedjwt.ParseJTI(s.cmd.jwt.Secret, loginOut.RefreshToken)
	s.Require().NoError(err)
	newParsed, err := sharedjwt.ParseJTI(s.cmd.jwt.Secret, out.RefreshToken)
	s.Require().NoError(err)

	oldRow, err := tokendb.New().GetTokenByJTI(s.Ctx, s.Tx, tokendb.GetTokenByJTIParams{Jti: oldParsed.JTI})
	s.Require().NoError(err)
	s.Nil(oldRow)

	newRow, err := tokendb.New().GetTokenByJTI(s.Ctx, s.Tx, tokendb.GetTokenByJTIParams{Jti: newParsed.JTI})
	s.Require().NoError(err)
	s.Require().NotNil(newRow)
	s.Equal(string(tokendomain.KindRefresh), newRow.Kind)
	s.Nil(newRow.RevokedAt)
}

func (s *AuthSuite) TestGenerateToken_InvalidToken() {
	_, err := s.cmd.GenerateToken(s.Ctx, "not.a.valid.refresh.token")

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestGenerateToken_RevokedToken() {
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "eve@vtuan.js", Password: "123456"})
	s.Require().NoError(err)
	s.Require().NoError(s.cmd.Logout(s.Ctx, loginOut.RefreshToken))

	_, err = s.cmd.GenerateToken(s.Ctx, loginOut.RefreshToken)

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestGenerateToken_WithOrgContext() {
	// alice@vtuan.js is a member of org-alpha (code: ALPHA); ExchangeToken yields an org-scoped refresh token
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "alice@vtuan.js", Password: "123456"})
	s.Require().NoError(err)
	exchOut, err := s.cmd.ExchangeToken(s.Ctx, authdomain.ExchangeTokenInput{
		AccessToken: loginOut.Token,
		OrgCode:     "ALPHA",
	})
	s.Require().NoError(err)

	out, err := s.cmd.GenerateToken(s.Ctx, exchOut.RefreshToken)

	s.NoError(err)
	s.NotEmpty(out.AccessToken)
	s.NotEmpty(out.RefreshToken)
	s.Positive(out.AccessTokenExpiresAt)
}

// ─── ExchangeToken ────────────────────────────────────────────────────────────

func (s *AuthSuite) TestExchangeToken_Success() {
	// alice@vtuan.js is a member of org-alpha (code: ALPHA) with role-developer (seed data)
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "alice@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	out, err := s.cmd.ExchangeToken(s.Ctx, authdomain.ExchangeTokenInput{
		AccessToken: loginOut.Token,
		OrgCode:     "ALPHA",
	})

	s.NoError(err)
	s.NotEmpty(out.AccessToken)
	s.NotEmpty(out.RefreshToken)
	s.Positive(out.AccessTokenExpiresAt)
	s.Positive(out.RefreshTokenExpiresAt)
}

func (s *AuthSuite) TestExchangeToken_InvalidAccessToken() {
	_, err := s.cmd.ExchangeToken(s.Ctx, authdomain.ExchangeTokenInput{
		AccessToken: "not.a.valid.jwt",
		OrgCode:     "ALPHA",
	})

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestExchangeToken_OrgNotFound() {
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "alice@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	_, err = s.cmd.ExchangeToken(s.Ctx, authdomain.ExchangeTokenInput{
		AccessToken: loginOut.Token,
		OrgCode:     "NONEXISTENT",
	})

	s.True(errs.IsNotFoundError(err))
}

func (s *AuthSuite) TestExchangeToken_NotAMember() {
	// frank@vtuan.js is only a member of org-delta, not org-alpha (seed data)
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "frank@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	_, err = s.cmd.ExchangeToken(s.Ctx, authdomain.ExchangeTokenInput{
		AccessToken: loginOut.Token,
		OrgCode:     "ALPHA",
	})

	s.True(errs.IsForbiddenError(err))
}

// ─── Logout ───────────────────────────────────────────────────────────────────

func (s *AuthSuite) TestLogout_NoErrorOnInvalidToken() {
	err := s.cmd.Logout(s.Ctx, "invalid.token.string")

	s.NoError(err)
}

func (s *AuthSuite) TestLogout_RevokesToken() {
	loginOut, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{Username: "frank@vtuan.js", Password: "123456"})
	s.Require().NoError(err)

	err = s.cmd.Logout(s.Ctx, loginOut.RefreshToken)

	s.NoError(err)
	parsed, err := sharedjwt.ParseJTI(s.cmd.jwt.Secret, loginOut.RefreshToken)
	s.Require().NoError(err)
	row, err := tokendb.New().GetTokenByJTI(s.Ctx, s.Tx, tokendb.GetTokenByJTIParams{Jti: parsed.JTI})
	s.Require().NoError(err)
	s.Require().NotNil(row)
	s.NotNil(row.RevokedAt)
}

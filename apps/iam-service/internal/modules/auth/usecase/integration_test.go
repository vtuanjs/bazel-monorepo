//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	authdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/auth/domain"
	tokenrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/token/repository"
	userdomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	sharedcrypto "github.com/vtuanjsorg/monorepo/libs/go/crypto"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	sharedjwt "github.com/vtuanjsorg/monorepo/libs/go/jwt"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type AuthSuite struct {
	testutil.DBSuite
	cmd *command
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
	s.cmd = NewCommand(s.Pool, users, tokens, jwtCfg)
}

func (s *AuthSuite) seedUser(email, password string, activated bool) *userdomain.UserOutput {
	hashed, err := sharedcrypto.Hash(password)
	s.Require().NoError(err)
	u := userdomain.New(email, hashed, "Test User", "Test", "User")
	u.Activated = activated
	repo := userrepo.NewPostgres(s.Pool)
	saved, err := repo.InsertUser(s.Ctx, &u)
	s.Require().NoError(err)
	return userdomain.ToOutput(saved)
}

func (s *AuthSuite) TestDirectLogin_Success() {
	email, password := "active.user@integ.test", "Password123!"
	s.seedUser(email, password, true)

	out, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: email,
		Password: password,
	})

	s.NoError(err)
	s.NotEmpty(out.Token)
	s.NotEmpty(out.RefreshToken)
	s.Equal(email, out.Email)
}

func (s *AuthSuite) TestDirectLogin_InvalidCredentials() {
	email := "no.such.user@integ.test"

	_, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: email,
		Password: "wrong",
	})

	s.True(errs.IsUnauthorizedError(err))
}

func (s *AuthSuite) TestDirectLogin_AccountNotActive() {
	email, password := "inactive.user@integ.test", "Password123!"
	s.seedUser(email, password, false)

	_, err := s.cmd.DirectLogin(s.Ctx, authdomain.LoginInput{
		Username: email,
		Password: password,
	})

	s.True(errs.IsForbiddenError(err))
}

func (s *AuthSuite) TestLogin_Success() {
	email, password := "login.code.user@integ.test", "Password123!"
	s.seedUser(email, password, true)

	out, err := s.cmd.Login(s.Ctx, authdomain.LoginInput{
		Username: email,
		Password: password,
	})

	s.NoError(err)
	s.NotEmpty(out.Code)
	s.Positive(out.Expired)
}

func (s *AuthSuite) TestLogout_Success() {
	err := s.cmd.Logout(s.Ctx, "invalid.token.string")

	s.NoError(err)
}

//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/domain"
	userrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/user/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type UserSuite struct {
	testutil.DBSuite
	cmd *command
	qry *query
}

func TestUserSuite(t *testing.T) {
	suite.Run(t, new(UserSuite))
}

func (s *UserSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *UserSuite) SetupTest() {
	s.DBSuite.SetupTest()
	repo := userrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

func (s *UserSuite) TestRegisterUser_Success() {
	// arrange
	in := domain.CreateInput{
		Email:     "test.register@example.com",
		Password:  "Password123!",
		FirstName: "John",
		LastName:  "Doe",
		Name:      "John Doe",
	}

	// act
	out, err := s.cmd.RegisterUser(s.Ctx, in)

	// assert
	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Email, out.Email)
	s.Equal(in.FirstName, out.FirstName)
	s.Equal(in.LastName, out.LastName)
}

func (s *UserSuite) TestRegisterUser_DuplicateEmail() {
	// arrange
	in := domain.CreateInput{
		Email:     "duplicate@example.com",
		Password:  "Password123!",
		FirstName: "Jane",
		LastName:  "Doe",
		Name:      "Jane Doe",
	}
	_, err := s.cmd.RegisterUser(s.Ctx, in)
	s.Require().NoError(err)

	// act — register same email again
	_, err = s.cmd.RegisterUser(s.Ctx, in)

	// assert
	s.True(errs.IsDuplicateError(err))
}

func (s *UserSuite) TestGetByID_NotFound() {
	_, err := s.qry.GetByID(s.Ctx, "nonexistent-user-id")

	s.True(errs.IsNotFoundError(err))
}

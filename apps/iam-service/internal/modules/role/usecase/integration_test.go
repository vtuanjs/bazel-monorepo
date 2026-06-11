//go:build integration

package usecase

import (
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	rolerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/testutil"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

type RoleSuite struct {
	testutil.DBSuite
	cmd *command
	qry *query
}

func TestRoleSuite(t *testing.T) {
	suite.Run(t, new(RoleSuite))
}

func (s *RoleSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
	repo := rolerepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

func (s *RoleSuite) TestCreate_Success() {
	in := domain.CreateInput{
		Name:        "integration-role",
		Group:       "test-group",
		Description: "a test role",
	}

	out, err := s.cmd.Create(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Name, out.Name)
	s.Equal(in.Group, out.Group)
}

func (s *RoleSuite) TestCreate_DuplicateName() {
	in := domain.CreateInput{Name: "dup-role", Group: "g", Description: ""}
	_, err := s.cmd.Create(s.Ctx, in)
	s.Require().NoError(err)

	_, err = s.cmd.Create(s.Ctx, in)

	s.True(errs.IsDuplicateError(err))
}

func (s *RoleSuite) TestGetByID_NotFound() {
	_, err := s.qry.GetByID(s.Ctx, "nonexistent-role-id")

	s.True(errs.IsNotFoundError(err))
}

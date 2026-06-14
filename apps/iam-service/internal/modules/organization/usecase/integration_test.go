//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/domain"
	orgrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/organization/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type OrgSuite struct {
	testutil.DBSuite
	cmd *command
	qry *query
}

func TestOrgSuite(t *testing.T) {
	suite.Run(t, new(OrgSuite))
}

func (s *OrgSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *OrgSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
	repo := orgrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

func (s *OrgSuite) TestCreateOrganization_Success() {
	in := domain.CreateOrganizationInput{
		Code: "TESTORG",
		Name: "Test Organization",
	}

	out, err := s.cmd.CreateOrganization(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Code, out.Code)
	s.Equal(in.Name, out.Name)
}

func (s *OrgSuite) TestCreateOrganization_DuplicateCode() {
	in := domain.CreateOrganizationInput{Code: "DUPORG", Name: "Dup Org"}
	_, err := s.cmd.CreateOrganization(s.Ctx, in)
	s.Require().NoError(err)

	_, err = s.cmd.CreateOrganization(s.Ctx, domain.CreateOrganizationInput{Code: "DUPORG", Name: "Other Org"})

	s.True(errs.IsDuplicateError(err))
}

func (s *OrgSuite) TestGetOrganization_NotFound() {
	_, err := s.qry.GetOrganization(s.Ctx, "nonexistent-org-id")

	s.True(errs.IsNotFoundError(err))
}

func (s *OrgSuite) TestCreateOrgRole_Success() {
	in := domain.CreateOrgRoleInput{
		Name:        "org-admin",
		Group:       "admin",
		Description: "org admin role",
	}

	out, err := s.cmd.CreateOrgRole(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Name, out.Name)
	s.Equal(in.Group, out.Group)
}

//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/domain"
	rolerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository"
	roledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/role/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
	"github.com/vtuanjsorg/monorepo/libs/go/val"
)

type RoleSuite struct {
	testutil.DBSuite
	cmd *command
	qry *query
}

func TestRoleSuite(t *testing.T) {
	suite.Run(t, new(RoleSuite))
}

func (s *RoleSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *RoleSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
	repo := rolerepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(repo)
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

func (s *RoleSuite) TestUpdate_Success() {
	created, err := s.cmd.Create(s.Ctx, domain.CreateInput{Name: "before-update", Group: "g", Description: "old"})
	s.Require().NoError(err)

	out, err := s.cmd.Update(s.Ctx, domain.UpdateInput{ID: created.ID, Name: "after-update", Description: "new"})

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.Equal("after-update", out.Name)

	got, err := s.qry.GetByID(s.Ctx, created.ID)
	s.Require().NoError(err)
	s.Equal("after-update", got.Name)
	s.Equal("new", got.Description)
}

func (s *RoleSuite) TestDelete_Success() {
	created, err := s.cmd.Create(s.Ctx, domain.CreateInput{Name: "to-delete", Group: "g", Description: ""})
	s.Require().NoError(err)

	err = s.cmd.Delete(s.Ctx, created.ID)
	s.Require().NoError(err)

	_, err = s.qry.GetByID(s.Ctx, created.ID)
	s.True(errs.IsNotFoundError(err))
}

func (s *RoleSuite) TestUpdate_NotFound() {
	_, err := s.cmd.Update(s.Ctx, domain.UpdateInput{ID: "nonexistent-role-id", Name: "x", Description: "y"})

	s.True(errs.IsNotFoundError(err))
}

// TestUpdateRole_OptimisticLock exercises the version-guarded UpdateRole query
// directly: a stale expected version matches zero rows (the conflict signal
// RetryUpdateRole turns into a retryable ConflictError), and the current
// version updates the row and bumps version by one.
func (s *RoleSuite) TestUpdateRole_OptimisticLock() {
	created, err := s.cmd.Create(s.Ctx, domain.CreateInput{Name: "ol-role", Group: "g", Description: "d"})
	s.Require().NoError(err)

	q := roledb.New()
	desc := "d"

	// stale version → no row matched. UPDATE ... RETURNING surfaces this as
	// ErrNoRows (not a nil row), which RetryUpdateRole maps to a ConflictError.
	_, err = q.UpdateRole(s.Ctx, s.Tx, roledb.UpdateRoleParams{
		ID: created.ID, Name: "x", Group: "g", Description: &desc,
		UpdatedByID: val.PtrStr("actor-id"), Version: 999,
	})
	s.Require().ErrorIs(err, database.ErrNoRows)

	// current version → updates and increments version
	cur, err := q.GetRoleByID(s.Ctx, s.Tx, roledb.GetRoleByIDParams{ID: created.ID})
	s.Require().NoError(err)
	ok, err := q.UpdateRole(s.Ctx, s.Tx, roledb.UpdateRoleParams{
		ID: created.ID, Name: "ol-role-renamed", Group: "g", Description: &desc,
		UpdatedByID: val.PtrStr("actor-id"), Version: cur.Version,
	})
	s.Require().NoError(err)
	s.Require().NotNil(ok)
	s.Equal("ol-role-renamed", ok.Name)
	s.Equal(cur.Version+1, ok.Version)
}

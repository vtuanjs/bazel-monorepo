//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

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
	cmd *Command
	qry *Query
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
	// roles.app_id references apps(id); create the app the tests use so they
	// don't depend on seed data.
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO apps (id, description) VALUES ('test-app-id', 'Integration test app')
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
	repo := rolerepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(repo)
	s.qry = NewQuery(s.Pool, roledb.New())
}

func (s *RoleSuite) TestCreate_Success() {
	in := domain.CreateInput{
		Name:        "integration-role",
		AppID:       "test-app-id",
		Description: "a test role",
	}

	out, err := s.cmd.Create(s.Ctx, in)

	s.NoError(err)
	s.NotEmpty(out.ID)
	s.Equal(in.Name, out.Name)
	s.Equal(in.AppID, out.AppID)

	// Verify the row was actually persisted — read columns straight from the
	// table (via s.Tx) rather than through the query usecase under test. The
	// write lives in the per-test tx (rolled back in teardown) and is never
	// committed, so s.Pool (a separate connection) would not see it; s.Tx does.
	var (
		name        string
		appID       *string
		description *string
		createdBy   *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, app_id, description, created_by_id FROM roles WHERE id = $1`, out.ID,
	).Scan(&name, &appID, &description, &createdBy))
	s.Equal(in.Name, name)
	s.Require().NotNil(description)
	s.Equal(in.Description, *description)
	s.Require().NotNil(createdBy)
	s.Equal("actor-id", *createdBy)
	// app_id is nullable; if non-empty it should match
	if in.AppID != "" {
		s.Require().NotNil(appID)
		s.Equal(in.AppID, *appID)
	}
}

func (s *RoleSuite) TestCreate_DuplicateName() {
	in := domain.CreateInput{Name: "dup-role", AppID: "", Description: ""}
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
	created, err := s.cmd.Create(s.Ctx, domain.CreateInput{Name: "before-update", AppID: "", Description: "old"})
	s.Require().NoError(err)

	out, err := s.cmd.Update(s.Ctx, domain.UpdateInput{ID: created.ID, Name: "after-update", Description: "new"})

	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.Equal("after-update", out.Name)

	// Verify the row was actually persisted — read columns straight from the
	// table (via s.Tx) rather than through the query usecase under test. The
	// update lives in the uncommitted per-test tx, so only s.Tx observes it.
	var (
		name        string
		description *string
		updatedBy   *string
		version     int32
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, description, updated_by_id, version FROM roles WHERE id = $1`, created.ID,
	).Scan(&name, &description, &updatedBy, &version))
	s.Equal("after-update", name)
	s.Require().NotNil(description)
	s.Equal("new", *description)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
	s.Equal(int32(1), version)
}

func (s *RoleSuite) TestDelete_Success() {
	created, err := s.cmd.Create(s.Ctx, domain.CreateInput{Name: "to-delete", AppID: "", Description: ""})
	s.Require().NoError(err)

	err = s.cmd.Delete(s.Ctx, created.ID)
	s.Require().NoError(err)

	// Delete is a soft delete: the row stays but deleted_at is set, and the read
	// path (deleted_at IS NULL) can no longer load it. Confirm both — the query
	// usecase no longer finds it, and the soft-delete column is set on the row
	// read straight from the table (via s.Tx, the only connection that sees the
	// uncommitted write).
	_, err = s.qry.GetByID(s.Ctx, created.ID)
	s.True(errs.IsNotFoundError(err))

	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM roles WHERE id = $1`, created.ID,
	).Scan(&deletedAt))
	s.NotNil(deletedAt)
}

// TestGetByID_ReturnsSeedRole reads a committed seed role through the query path.
// Seed rows are committed before the per-test tx begins, so they're visible from
// either connection — no inline insert needed (seed-over-inline for reads).
func (s *RoleSuite) TestGetByID_ReturnsSeedRole() {
	out, err := s.qry.GetByID(s.Ctx, "role-developer")

	s.NoError(err)
	s.Equal("role-developer", out.ID)
	s.Equal("Developer", out.Name)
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
	created, err := s.cmd.Create(s.Ctx, domain.CreateInput{Name: "ol-role", AppID: "", Description: "d"})
	s.Require().NoError(err)

	q := roledb.New()
	desc := "d"

	// stale version → no row matched. UPDATE ... RETURNING surfaces this as
	// ErrNoRows (not a nil row), which RetryUpdateRole maps to a ConflictError.
	_, err = q.UpdateRole(s.Ctx, s.Tx, roledb.UpdateRoleParams{
		ID: created.ID, Name: "x", AppID: nil, Description: &desc,
		UpdatedByID: val.PtrStr("actor-id"), Version: 999,
	})
	s.Require().ErrorIs(err, database.ErrNoRows)

	// current version → updates and increments version
	cur, err := q.GetRoleByID(s.Ctx, s.Tx, roledb.GetRoleByIDParams{ID: created.ID})
	s.Require().NoError(err)
	ok, err := q.UpdateRole(s.Ctx, s.Tx, roledb.UpdateRoleParams{
		ID: created.ID, Name: "ol-role-renamed", AppID: nil, Description: &desc,
		UpdatedByID: val.PtrStr("actor-id"), Version: cur.Version,
	})
	s.Require().NoError(err)
	s.Require().NotNil(ok)
	s.Equal("ol-role-renamed", ok.Name)
	s.Equal(cur.Version+1, ok.Version)
}

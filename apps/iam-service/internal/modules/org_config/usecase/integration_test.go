//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository"
	ocdb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type OrgConfigSuite struct {
	testutil.DBSuite
	cmd       *command
	qry       *query
	orgID     string
	configKey string
}

func TestOrgConfigSuite(t *testing.T) {
	suite.Run(t, new(OrgConfigSuite))
}

func (s *OrgConfigSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *OrgConfigSuite) SetupTest() {
	s.DBSuite.SetupTest()

	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)

	s.orgID = "org-cfg-integ-1"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name, owner_id, created_by_id) VALUES ($1, $2, $3, 'actor-id', 'actor-id')`,
		s.orgID, "CFGORG", "Config Test Org",
	)
	s.Require().NoError(err)

	s.configKey = "integ-theme"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO config_keys (id, name, value_type) VALUES ($1, $2, 'string')`,
		"cfg-key-integ-1", s.configKey,
	)
	s.Require().NoError(err)

	repo := ocrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

func (s *OrgConfigSuite) TestSetOrgConfig_Success() {
	in := domain.SetOrgConfigInput{
		OrgID: s.orgID,
		Key:   s.configKey,
		Value: "dark",
	}

	out, err := s.cmd.SetOrgConfig(s.Ctx, in)

	s.NoError(err)
	s.Equal(in.OrgID, out.OrgID)
	s.Equal(in.Key, out.KeyName)
	s.Equal(in.Value, out.Value)

	// Verify the row was actually persisted — read columns straight from the
	// org_configs table (via s.Tx) rather than through the query usecase under
	// test. The write happens inside the per-test tx and is never committed, so
	// s.Tx (the same connection) observes it while s.Pool would not.
	var (
		value     string
		createdBy *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT value, created_by_id FROM org_configs WHERE org_id = $1 AND key_id = $2`,
		s.orgID, "cfg-key-integ-1",
	).Scan(&value, &createdBy))
	s.Equal(in.Value, value)
	s.Require().NotNil(createdBy)
	s.Equal("actor-id", *createdBy)
}

func (s *OrgConfigSuite) TestSetOrgConfig_KeyNotFound() {
	in := domain.SetOrgConfigInput{
		OrgID: s.orgID,
		Key:   "nonexistent-key",
		Value: "value",
	}

	_, err := s.cmd.SetOrgConfig(s.Ctx, in)

	s.True(errs.IsNotFoundError(err))
}

func (s *OrgConfigSuite) TestDeleteOrgConfig_Success() {
	_, err := s.cmd.SetOrgConfig(s.Ctx, domain.SetOrgConfigInput{
		OrgID: s.orgID,
		Key:   s.configKey,
		Value: "dark",
	})
	s.Require().NoError(err)

	out, err := s.cmd.DeleteOrgConfig(s.Ctx, s.orgID, s.configKey)
	s.Require().NoError(err)
	s.Require().NotNil(out)
	s.NotNil(out.DeletedAt)
	s.Equal(s.configKey, out.KeyName)

	// PRIMARY DB validation: DeleteOrgConfig is a soft delete (it sets deleted_at
	// via RetryUpdateOrgConfig). Read deleted_at straight from the table via s.Tx
	// — the uncommitted write is visible on the same connection — independent of
	// the query usecase.
	var deletedAt *time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at FROM org_configs WHERE org_id = $1 AND key_id = $2`,
		s.orgID, "cfg-key-integ-1",
	).Scan(&deletedAt))
	s.NotNil(deletedAt)

	// Secondary check: the query path (which filters deleted_at IS NULL) no
	// longer returns the soft-deleted row.
	_, err = s.qry.GetOrgConfig(s.Ctx, s.orgID, s.configKey)
	s.True(errs.IsNotFoundError(err))
}

func (s *OrgConfigSuite) TestDeleteOrgConfig_NotFound() {
	_, err := s.cmd.DeleteOrgConfig(s.Ctx, s.orgID, "nonexistent-key")

	s.True(errs.IsNotFoundError(err))
}

// TestUpdateOrgConfig_OptimisticLock exercises the version-guarded
// UpdateOrgConfig query directly: a stale expected version matches zero rows
// (the conflict signal RetryUpdateOrgConfig turns into a retryable
// ConflictError), and the current version updates the row and bumps version.
func (s *OrgConfigSuite) TestUpdateOrgConfig_OptimisticLock() {
	created, err := s.cmd.SetOrgConfig(s.Ctx, domain.SetOrgConfigInput{
		OrgID: s.orgID,
		Key:   s.configKey,
		Value: "dark",
	})
	s.Require().NoError(err)

	q := ocdb.New()

	// stale version → no row matched. UPDATE ... RETURNING surfaces this as
	// ErrNoRows, which RetryUpdateOrgConfig maps to a ConflictError.
	_, err = q.UpdateOrgConfig(s.Ctx, s.Tx, ocdb.UpdateOrgConfigParams{
		ID: created.ID, Value: "x", Version: 999,
	})
	s.Require().ErrorIs(err, database.ErrNoRows)

	// current version → updates and increments version
	cur, err := q.GetOrgConfigByID(s.Ctx, s.Tx, ocdb.GetOrgConfigByIDParams{ID: created.ID})
	s.Require().NoError(err)
	ok, err := q.UpdateOrgConfig(s.Ctx, s.Tx, ocdb.UpdateOrgConfigParams{
		ID: created.ID, Value: "light", Version: cur.Version,
	})
	s.Require().NoError(err)
	s.Require().NotNil(ok)
	s.Equal("light", ok.Value)
	s.Equal(cur.Version+1, ok.Version)
}

func (s *OrgConfigSuite) TestListOrgConfigs_ReturnsWrittenConfig() {
	// arrange — write a config through the command path (into the per-test tx)
	_, err := s.cmd.SetOrgConfig(s.Ctx, domain.SetOrgConfigInput{
		OrgID: s.orgID,
		Key:   s.configKey,
		Value: "dark",
	})
	s.Require().NoError(err)

	// act — read it back through the query path (same tx)
	res, err := s.qry.ListOrgConfigs(s.Ctx, domain.ListOrgConfigsInput{OrgID: &s.orgID, Limit: 10})

	// assert — the query observes the command's uncommitted write
	s.NoError(err)
	s.Equal(1, res.Total)
	s.Require().Len(res.Items, 1)
	s.Equal(s.configKey, res.Items[0].KeyName)
	s.Equal("dark", res.Items[0].Value)
}

// TestGetOrgConfig_ReturnsSeedConfig is a pure read against committed seed data
// (no inline write), demonstrating the seed-over-inline rule. Seed 001 links
// org-alpha to cfg-max-members (MAX_MEMBERS_PER_ORG) with value "100"; that row
// is committed before the per-test tx begins, so it is visible here.
func (s *OrgConfigSuite) TestGetOrgConfig_ReturnsSeedConfig() {
	out, err := s.qry.GetOrgConfig(s.Ctx, "org-alpha", "MAX_MEMBERS_PER_ORG")

	s.NoError(err)
	s.Equal("org-alpha", out.OrgID)
	s.Equal("MAX_MEMBERS_PER_ORG", out.KeyName)
	s.Equal("100", out.Value)
}

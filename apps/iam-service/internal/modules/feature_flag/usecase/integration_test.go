//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/domain"
	ffrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/feature_flag/repository"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type FeatureFlagSuite struct {
	testutil.DBSuite
	cmd    *command
	qry    *query
	flagID string
}

func TestFeatureFlagSuite(t *testing.T) {
	suite.Run(t, new(FeatureFlagSuite))
}

func (s *FeatureFlagSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *FeatureFlagSuite) SetupTest() {
	s.DBSuite.SetupTest()

	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)

	s.flagID = "ff-integ-test-1"
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO feature_flags (id, name, enabled, org_percentage) VALUES ($1, $2, false, 0)`,
		s.flagID, "integ-test-flag",
	)
	s.Require().NoError(err)

	// A second flag (enabled=true, percentage=0, no orgs) used to exercise the
	// IsFeatureEnabled default-false branch (enabled but no allowlist + percentage=0).
	_, err = s.Tx.Exec(s.Ctx,
		`INSERT INTO feature_flags (id, name, enabled, org_percentage) VALUES ('ff-integ-test-2', 'integ-test-flag-enabled', true, 0)`,
	)
	s.Require().NoError(err)

	repo := ffrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

// orgIDsFor reads the org IDs linked to a flag straight from feature_flag_orgs,
// independent of the query usecase under test. It uses s.Tx (not s.Pool) so it
// observes the per-test transaction's uncommitted writes.
func (s *FeatureFlagSuite) orgIDsFor(ffID string) []string {
	rows, err := s.Tx.Query(s.Ctx, `SELECT org_id FROM feature_flag_orgs WHERE feature_flag_id = $1`, ffID)
	s.Require().NoError(err)
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		s.Require().NoError(rows.Scan(&id))
		ids = append(ids, id)
	}
	s.Require().NoError(rows.Err())
	return ids
}

// ── UpdateFeatureFlag ──────────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestUpdateFeatureFlag_Success() {
	in := domain.UpdateFeatureFlagInput{
		ID:            s.flagID,
		Description:   "updated description",
		Enabled:       true,
		OrgPercentage: 50,
	}

	out, err := s.cmd.UpdateFeatureFlag(s.Ctx, in)

	s.NoError(err)
	s.Equal(s.flagID, out.ID)
	s.True(out.Enabled)
	s.Equal(int16(50), out.OrgPercentage)

	// Verify the row was actually persisted — read columns straight from the
	// table (via s.Tx) rather than through the query usecase under test.
	var (
		enabled     bool
		orgPct      int16
		description *string
		updatedBy   *string
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT enabled, org_percentage, description, updated_by_id FROM feature_flags WHERE id = $1`, s.flagID,
	).Scan(&enabled, &orgPct, &description, &updatedBy))
	s.True(enabled)
	s.Equal(int16(50), orgPct)
	s.Require().NotNil(description)
	s.Equal("updated description", *description)
	s.Require().NotNil(updatedBy)
	s.Equal("actor-id", *updatedBy)
}

func (s *FeatureFlagSuite) TestUpdateFeatureFlag_NotFound() {
	in := domain.UpdateFeatureFlagInput{
		ID:      "nonexistent-ff-id",
		Enabled: true,
	}

	_, err := s.cmd.UpdateFeatureFlag(s.Ctx, in)

	s.True(errs.IsNotFoundError(err))
}

// ── GetFeatureFlag ─────────────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestGetFeatureFlag_ReturnsUpdatedFlag() {
	// arrange — update the seeded flag through the command path (into the per-test tx)
	_, err := s.cmd.UpdateFeatureFlag(s.Ctx, domain.UpdateFeatureFlagInput{
		ID:            s.flagID,
		Description:   "read-after-write",
		Enabled:       true,
		OrgPercentage: 25,
	})
	s.Require().NoError(err)

	// act — read it back through the query path (same tx)
	out, err := s.qry.GetFeatureFlag(s.Ctx, s.flagID)

	// assert — the query observes the command's uncommitted write
	s.NoError(err)
	s.Equal(s.flagID, out.ID)
	s.True(out.Enabled)
	s.Equal(int16(25), out.OrgPercentage)
}

func (s *FeatureFlagSuite) TestGetFeatureFlag_NotFound() {
	_, err := s.qry.GetFeatureFlag(s.Ctx, "nonexistent-ff-id")

	s.True(errs.IsNotFoundError(err))
}

// ── ListFeatureFlags ───────────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestListFeatureFlags_ReturnsAll() {
	out, err := s.qry.ListFeatureFlags(s.Ctx, domain.ListFeatureFlagsInput{Limit: 100})

	s.NoError(err)
	s.NotNil(out)
	s.Greater(out.Total, 0)
	s.Len(out.Items, out.Total)
}

func (s *FeatureFlagSuite) TestListFeatureFlags_DefaultLimitWhenZero() {
	// Limit=0 should apply the 50-row default; with fewer than 50 total flags all are returned.
	out, err := s.qry.ListFeatureFlags(s.Ctx, domain.ListFeatureFlagsInput{Limit: 0})

	s.NoError(err)
	s.NotNil(out)
	s.Greater(out.Total, 0)
	s.Len(out.Items, out.Total)
}

func (s *FeatureFlagSuite) TestListFeatureFlags_SkipBeyondTotal() {
	out, err := s.qry.ListFeatureFlags(s.Ctx, domain.ListFeatureFlagsInput{Limit: 50, Skip: 10000})

	s.NoError(err)
	s.NotNil(out)
	s.Greater(out.Total, 0)
	s.Empty(out.Items)
}

// ── AddFeatureFlagOrgs ─────────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestAddFeatureFlagOrgs_Success() {
	orgIDs := []string{"org-alpha", "org-beta"}

	out, err := s.cmd.AddFeatureFlagOrgs(s.Ctx, s.flagID, orgIDs)

	s.NoError(err)
	s.Equal(s.flagID, out.ID)

	// Confirm the rows were persisted by reading feature_flag_orgs directly.
	s.ElementsMatch(orgIDs, s.orgIDsFor(s.flagID))
}

// ── RemoveFeatureFlagOrgs ──────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestRemoveFeatureFlagOrgs_Success() {
	_, err := s.cmd.AddFeatureFlagOrgs(s.Ctx, s.flagID, []string{"org-alpha", "org-beta"})
	s.Require().NoError(err)

	out, err := s.cmd.RemoveFeatureFlagOrgs(s.Ctx, s.flagID, []string{"org-alpha"})

	s.NoError(err)
	s.Equal(s.flagID, out.ID)

	// Confirm org-alpha is gone and org-beta remains, read straight from the table.
	s.ElementsMatch([]string{"org-beta"}, s.orgIDsFor(s.flagID))
}

// ── GetFeatureFlagOrgIDs ───────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestGetFeatureFlagOrgIDs_ReturnsSeedOrgs() {
	// Seed data associates org-alpha and org-beta with ff-dark-mode.
	ids, err := s.qry.GetFeatureFlagOrgIDs(s.Ctx, "ff-dark-mode")

	s.NoError(err)
	s.ElementsMatch([]string{"org-alpha", "org-beta"}, ids)
}

func (s *FeatureFlagSuite) TestGetFeatureFlagOrgIDs_EmptyForNewFlag() {
	ids, err := s.qry.GetFeatureFlagOrgIDs(s.Ctx, s.flagID)

	s.NoError(err)
	s.Empty(ids)
}

// ── IsFeatureEnabled ───────────────────────────────────────────────────────

func (s *FeatureFlagSuite) TestIsFeatureEnabled_FlagNotFound() {
	enabled, err := s.qry.IsFeatureEnabled(s.Ctx, "NONEXISTENT_FLAG_NAME", "org-alpha")

	s.NoError(err)
	s.False(enabled)
}

func (s *FeatureFlagSuite) TestIsFeatureEnabled_FlagDisabled() {
	// ff-integ-test-1 (name: integ-test-flag) is enabled=false.
	enabled, err := s.qry.IsFeatureEnabled(s.Ctx, "integ-test-flag", "org-alpha")

	s.NoError(err)
	s.False(enabled)
}

func (s *FeatureFlagSuite) TestIsFeatureEnabled_OrgInAllowlist() {
	// Seed: ff-dark-mode (enabled=true) has org-alpha in feature_flag_orgs.
	enabled, err := s.qry.IsFeatureEnabled(s.Ctx, "DARK_MODE", "org-alpha")

	s.NoError(err)
	s.True(enabled)
}

func (s *FeatureFlagSuite) TestIsFeatureEnabled_PercentageRollout() {
	// ff-dark-mode: enabled=true, org_percentage=100. org-gamma is not in the allowlist
	// but a 100% rollout guarantees true for any org via the hash check.
	enabled, err := s.qry.IsFeatureEnabled(s.Ctx, "DARK_MODE", "org-gamma")

	s.NoError(err)
	s.True(enabled)
}

func (s *FeatureFlagSuite) TestIsFeatureEnabled_DefaultFalseWhenPercentageZero() {
	// ff-integ-test-2 (name: integ-test-flag-enabled): enabled=true, org_percentage=0, no allowlist orgs.
	// Falls through all checks to the default false return.
	enabled, err := s.qry.IsFeatureEnabled(s.Ctx, "integ-test-flag-enabled", "org-alpha")

	s.NoError(err)
	s.False(enabled)
}

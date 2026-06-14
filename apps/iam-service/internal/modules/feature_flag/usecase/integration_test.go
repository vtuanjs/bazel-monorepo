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

	repo := ffrepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, repo)
	s.qry = NewQuery(s.Pool)
}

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
}

func (s *FeatureFlagSuite) TestUpdateFeatureFlag_NotFound() {
	in := domain.UpdateFeatureFlagInput{
		ID:      "nonexistent-ff-id",
		Enabled: true,
	}

	_, err := s.cmd.UpdateFeatureFlag(s.Ctx, in)

	s.True(errs.IsNotFoundError(err))
}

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

//go:build integration

package usecase

import (
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/domain"
	ocrepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/org_config/repository"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/internal/testutil"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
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

func (s *OrgConfigSuite) TestListOrgConfigs_ReturnsWrittenConfig() {
	// arrange — write a config through the command path (into the per-test tx)
	_, err := s.cmd.SetOrgConfig(s.Ctx, domain.SetOrgConfigInput{
		OrgID: s.orgID,
		Key:   s.configKey,
		Value: "dark",
	})
	s.Require().NoError(err)

	// act — read it back through the query path (same tx)
	res, err := s.qry.ListOrgConfigs(s.Ctx, domain.ListOrgConfigsInput{OrgID: s.orgID, Limit: 10})

	// assert — the query observes the command's uncommitted write
	s.NoError(err)
	s.Equal(1, res.Total)
	s.Require().Len(res.Items, 1)
	s.Equal(s.configKey, res.Items[0].KeyName)
	s.Equal("dark", res.Items[0].Value)
}

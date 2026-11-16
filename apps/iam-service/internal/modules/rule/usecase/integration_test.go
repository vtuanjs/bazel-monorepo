//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	rulerepo "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository"
	ruledb "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type RuleSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestRuleSuite(t *testing.T) {
	suite.Run(t, new(RuleSuite))
}

func (s *RuleSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *RuleSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO users (id, email, password, name, activated) VALUES ('actor-id', 'actor@test.internal', 'placeholder', 'Actor', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
	repo := rulerepo.NewPostgres(s.Pool)
	s.cmd = NewCommand(repo)
	s.qry = NewQuery(s.Pool, ruledb.New())
}

// strPtr is a local helper for tenant scoping in tests.
func strPtr(v string) *string { return &v }

func (s *RuleSuite) TestEvaluate_GlobalMembershipRule() {
	label, err := s.cmd.CreateRuleLabel(s.Ctx, domain.CreateRuleLabelInput{
		Key:  "tenant_access",
		Name: "Tenant Access",
	})
	s.Require().NoError(err)

	_, err = s.cmd.CreateRule(s.Ctx, domain.CreateRuleInput{
		LabelID:       label.ID,
		Name:          "allowed_tenants",
		Priority:      10,
		ConditionExpr: "tenant in ['org-A', 'org-B', 'org-C']",
		OutputExpr:    "true",
		Enabled:       true,
	})
	s.Require().NoError(err)

	// A tenant in the list matches.
	res, err := s.qry.EvaluateLabel(s.Ctx, domain.EvaluateInput{
		LabelKey: "tenant_access",
		Facts:    map[string]any{"tenant": "org-A"},
	})
	s.Require().NoError(err)
	s.True(res.Matched)
	s.Equal(true, res.Output)

	// A tenant not in the list does not match (no default → nil output).
	res, err = s.qry.EvaluateLabel(s.Ctx, domain.EvaluateInput{
		LabelKey: "tenant_access",
		Facts:    map[string]any{"tenant": "org-Z"},
	})
	s.Require().NoError(err)
	s.False(res.Matched)
	s.Nil(res.Output)
}

func (s *RuleSuite) TestEvaluate_TenantScopedFee() {
	label, err := s.cmd.CreateRuleLabel(s.Ctx, domain.CreateRuleLabelInput{
		Key:           "shipping_fee",
		Name:          "Shipping Fee",
		DefaultOutput: []byte(`0`),
	})
	s.Require().NoError(err)

	_, err = s.cmd.CreateRule(s.Ctx, domain.CreateRuleInput{
		LabelID:       label.ID,
		Name:          "org_a_shipping_fee",
		OrgID:         strPtr("org-A"),
		Priority:      10,
		ConditionExpr: "price > total * 0.10",
		OutputExpr:    "price * 0.02",
		Enabled:       true,
	})
	s.Require().NoError(err)

	// org-A sees its tenant-scoped rule fire.
	res, err := s.qry.EvaluateLabel(s.Ctx, domain.EvaluateInput{
		LabelKey: "shipping_fee",
		OrgID:    "org-A",
		Facts:    map[string]any{"price": 120.0, "total": 1000.0},
	})
	s.Require().NoError(err)
	s.True(res.Matched)
	s.Equal(2.4, res.Output)

	// A different tenant doesn't see org-A's rule → falls back to default.
	res, err = s.qry.EvaluateLabel(s.Ctx, domain.EvaluateInput{
		LabelKey: "shipping_fee",
		OrgID:    "org-B",
		Facts:    map[string]any{"price": 120.0, "total": 1000.0},
	})
	s.Require().NoError(err)
	s.False(res.Matched)
	s.EqualValues(0, res.Output)
}

func (s *RuleSuite) TestEvaluate_LabelNotFound() {
	_, err := s.qry.EvaluateLabel(s.Ctx, domain.EvaluateInput{LabelKey: "nonexistent"})
	s.True(errs.IsNotFoundError(err))
}

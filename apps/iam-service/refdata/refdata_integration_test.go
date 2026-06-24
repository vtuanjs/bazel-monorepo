//go:build integration

package refdata_test

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/iam-service/refdata"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

type RefdataSuite struct {
	testutil.DBSuite
}

func TestRefdataSuite(t *testing.T) {
	suite.Run(t, new(RefdataSuite))
}

func (s *RefdataSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..")
	s.EnvFiles = []string{filepath.Join(root, ".env"), filepath.Join(root, ".env.local")}
	s.DBSuite.SetupSuite()
}

func (s *RefdataSuite) TestRun_SeedsEveryCatalogIdempotently() {
	// s.Ctx already carries the per-test tx, so Run's WithTx reuses it and
	// nothing commits — the seeded rows roll back at teardown.
	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))
	// A second run upserts only name/description and an unchanged row is a
	// no-op, so it must be a clean re-run.
	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))

	// Config keys, flags and roles keep slug ids; rule labels/fields are keyed
	// by their business key (their id is an app-generated UUID).
	s.assertSeeded("config_keys", "max_login_attempts")
	s.assertSeeded("feature_flags", "new_billing_flow")
	s.assertSeeded("roles", "internal_admin")
	s.assertSeededByKey("rule_labels", "loan_risk")

	// Free-form YAML round-trips into the JSONB column.
	var defaultOutput []byte
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT default_output FROM rule_labels WHERE key = 'loan_risk'`).Scan(&defaultOutput))
	s.JSONEq(`{"decision":"REVIEW"}`, string(defaultOutput))

	// A field is idempotent by (label_id, key); its FK to the parent label is
	// resolved from the label's key within the same transaction.
	var fieldLabelID, labelID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT f.label_id, l.id
		   FROM rule_label_fields f
		   JOIN rule_labels l ON l.id = f.label_id
		  WHERE l.key = 'loan_risk' AND f.key = 'amount'`).Scan(&fieldLabelID, &labelID))
	s.Equal(labelID, fieldLabelID, "field must reference its parent label's id")
}

func (s *RefdataSuite) TestRun_UpdatesNameAndDescriptionButNotBehavioralFields() {
	// Force the flag into a known stale state: stale display fields, and a
	// behavioral field (enabled=true) deliberately opposite to the YAML's
	// false. Upsert (not plain insert) so the test is independent of whatever
	// is already committed in the dev DB.
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO feature_flags (id, name, description, enabled, inverse)
		 VALUES ('new_billing_flow', 'stale name', 'stale description', true, false)
		 ON CONFLICT (id) DO UPDATE
		 SET name = 'stale name', description = 'stale description', enabled = true, inverse = false`)
	s.Require().NoError(err)

	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))

	var (
		name        string
		description *string
		enabled     bool
		inverse     bool
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, description, enabled, inverse FROM feature_flags WHERE id = 'new_billing_flow'`).
		Scan(&name, &description, &enabled, &inverse))

	// name/description are synced from the YAML.
	s.Equal("new_billing_flow", name)
	s.Require().NotNil(description)
	s.Equal("Route checkout through the redesigned billing pipeline.", *description)
	// Behavioral fields keep their existing values — never overwritten.
	s.True(enabled, "enabled must not be overwritten by refdata")
	s.False(inverse, "inverse must not be overwritten by refdata")
}

func (s *RefdataSuite) TestRun_LinksFeatureFlagToOrgByCode() {
	// Ensure an org with code ALPHA exists (the embedded YAML lists it under
	// new_billing_flow.org_codes). Upsert-by-code so the test is independent of
	// what's already committed; then read back its id.
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name)
		 VALUES ('refdata-test-alpha', 'ALPHA', 'Alpha Corporation')
		 ON CONFLICT (code) DO NOTHING`)
	s.Require().NoError(err)
	var orgID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT id FROM organizations WHERE code = 'ALPHA'`).Scan(&orgID))

	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))

	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT count(*) FROM feature_flag_orgs WHERE feature_flag_id = 'new_billing_flow' AND org_id = $1`, orgID).
		Scan(&count))
	s.Equal(1, count, "expected new_billing_flow linked to org ALPHA")
}

func (s *RefdataSuite) TestRun_SeedsOrgConfigValueByCode() {
	// Ensure org ALPHA exists (configs.yaml sets max_login_attempts=5 for it).
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name)
		 VALUES ('refdata-test-alpha', 'ALPHA', 'Alpha Corporation')
		 ON CONFLICT (code) DO NOTHING`)
	s.Require().NoError(err)
	var orgID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT id FROM organizations WHERE code = 'ALPHA'`).Scan(&orgID))

	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))

	var value string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT value FROM org_configs WHERE org_id = $1 AND key_id = 'max_login_attempts'`, orgID).
		Scan(&value))
	s.Equal("5", value)
}

func (s *RefdataSuite) TestRun_UnchangedRowDoesNotBumpVersionOrUpdatedAt() {
	// Bring the row to its YAML state, then move version/updated_at to known
	// sentinels without touching name/description.
	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))
	_, err := s.Tx.Exec(s.Ctx,
		`UPDATE config_keys SET version = 999, updated_at = '2000-01-01T00:00:00Z'
		 WHERE id = 'max_login_attempts'`)
	s.Require().NoError(err)

	// Re-run: name/description are unchanged, so the guarded DO UPDATE must not
	// fire — version and updated_at stay exactly as set above.
	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))

	var version int
	var updatedAt time.Time
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT version, updated_at FROM config_keys WHERE id = 'max_login_attempts'`).
		Scan(&version, &updatedAt))
	s.Equal(999, version, "version must not bump when nothing changed")
	s.Equal(2000, updatedAt.Year(), "updated_at must not change when nothing changed")
}

func (s *RefdataSuite) TestRun_SeedsRulesWithResolvedAndGlobalOrg() {
	_, err := s.Tx.Exec(s.Ctx,
		`INSERT INTO organizations (id, code, name)
		 VALUES ('refdata-test-alpha', 'ALPHA', 'Alpha Corporation')
		 ON CONFLICT (code) DO NOTHING`)
	s.Require().NoError(err)
	var alphaID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT id FROM organizations WHERE code = 'ALPHA'`).Scan(&alphaID))

	// Drop any rows already committed by a prior real seed so Run inserts fresh
	// — condition_expr/clauses_json are seeded once (then owned by the API/UI),
	// so an existing row would otherwise mask the compile path under test. Rules
	// are idempotent by (label_id, name); delete by name within the loan_risk
	// label. The delete is part of the per-test tx and rolls back with everything
	// else.
	_, err = s.Tx.Exec(s.Ctx,
		`DELETE FROM rules r USING rule_labels l
		 WHERE r.label_id = l.id AND l.key = 'loan_risk'
		   AND r.name IN ('alpha_high_amount', 'global_cap')`)
	s.Require().NoError(err)

	s.Require().NoError(refdata.Run(s.Ctx, s.Pool))

	// The parent label's id (an app-generated UUID) is resolved from its key.
	var loanRiskLabelID string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT id FROM rule_labels WHERE key = 'loan_risk'`).Scan(&loanRiskLabelID))

	// Org-scoped rule: label_id from the parent, org_id resolved from ALPHA.
	// It is authored with structured clauses, so condition_expr is compiled from
	// them and clauses_json holds the structured form. Identified by its name
	// within the label.
	var (
		labelID    string
		orgID      *string
		condition  string
		clausesRaw []byte
		enabled    bool
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT r.label_id, r.org_id, r.condition_expr, r.clauses_json, r.enabled
		   FROM rules r JOIN rule_labels l ON l.id = r.label_id
		  WHERE l.key = 'loan_risk' AND r.name = 'alpha_high_amount'`).
		Scan(&labelID, &orgID, &condition, &clausesRaw, &enabled))
	s.Equal(loanRiskLabelID, labelID)
	s.Require().NotNil(orgID)
	s.Equal(alphaID, *orgID)
	s.Equal("(amount > 1e+06)", condition)
	s.JSONEq(`{"logic":"AND","clauses":[{"field":"amount","op":">","value":1000000}]}`, string(clausesRaw))
	s.True(enabled)

	// Global rule: no org_code → NULL org_id. Authored as raw CEL, so it keeps
	// the verbatim condition_expr and a NULL clauses_json.
	var (
		globalOrgID     *string
		globalCondition string
		globalClauses   []byte
	)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT r.org_id, r.condition_expr, r.clauses_json
		   FROM rules r JOIN rule_labels l ON l.id = r.label_id
		  WHERE l.key = 'loan_risk' AND r.name = 'global_cap'`).
		Scan(&globalOrgID, &globalCondition, &globalClauses))
	s.Nil(globalOrgID, "a rule without org_code must have NULL org_id")
	s.Equal("amount > 5000000", globalCondition)
	s.Nil(globalClauses, "a raw-CEL rule must have NULL clauses_json")
}

func (s *RefdataSuite) assertSeeded(table, id string) {
	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		"SELECT count(*) FROM "+table+" WHERE id = $1", id).Scan(&count))
	s.Equalf(1, count, "expected exactly one %s row with id %q", table, id)
}

func (s *RefdataSuite) assertSeededByKey(table, key string) {
	var count int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		"SELECT count(*) FROM "+table+" WHERE key = $1", key).Scan(&count))
	s.Equalf(1, count, "expected exactly one %s row with key %q", table, key)
}

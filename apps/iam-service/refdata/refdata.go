// Package refdata seeds global reference catalogs (config keys, feature flags,
// roles, rule labels/fields) from YAML files embedded in the binary.
//
// It is run as a one-off command after a deploy — like goose migrations — not
// as part of the running service. Environment differences are controlled by
// the deployed git branch, not by per-env files. The applied data lives under
// data/*.yaml and ships inside the binary via go:embed.
//
// Rows are upserted by slug id, but on conflict only the safe display fields
// (name, description) are synced from the YAML — behavioral fields (enabled,
// inverse, group, key, result_strategy, default_output, …) are seeded once on
// create and then owned by the API/UI. rule_label_fields has no such fields, so
// it stays insert-only. An unchanged row is a true no-op, so Run is idempotent
// and safe to re-run on every deploy.
package refdata

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"reflect"

	"gopkg.in/yaml.v3"

	ruledomain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
	"github.com/vtuanjsorg/monorepo/apps/iam-service/refdata/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/transaction"
)

//go:embed data/*.yaml
var dataFS embed.FS

// defaultResultStrategy mirrors the rule_labels.result_strategy column default;
// applied when a YAML entry omits the field.
const defaultResultStrategy = "FIRST_MATCH"

type configKey struct {
	KeyID       string           `yaml:"key_id"`
	Name        string           `yaml:"name"`
	Description *string          `yaml:"description"`
	Values      []orgConfigValue `yaml:"values"`
}

type orgConfigValue struct {
	OrgCode string `yaml:"org_code"`
	Value   string `yaml:"value"`
}

type featureFlag struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Description *string  `yaml:"description"`
	Enabled     *bool    `yaml:"enabled"`
	Inverse     *bool    `yaml:"inverse"`
	OrgCodes    []string `yaml:"org_codes"`
}

type role struct {
	ID          string  `yaml:"id"`
	Name        string  `yaml:"name"`
	Group       string  `yaml:"group"`
	Description *string `yaml:"description"`
}

type ruleLabel struct {
	ID             string           `yaml:"id"`
	Key            string           `yaml:"key"`
	Name           string           `yaml:"name"`
	Description    *string          `yaml:"description"`
	ResultStrategy string           `yaml:"result_strategy"`
	DefaultOutput  any              `yaml:"default_output"`
	Fields         []ruleLabelField `yaml:"fields"`
	Rules          []ruleInstance   `yaml:"rules"`
}

type ruleLabelField struct {
	ID        string `yaml:"id"`
	Key       string `yaml:"key"`
	FieldType string `yaml:"field_type"`
	Options   any    `yaml:"options"`
	SortOrder int32  `yaml:"sort_order"`
}

type ruleInstance struct {
	ID            string  `yaml:"id"`
	OrgCode       string  `yaml:"org_code"` // optional; empty → global rule (NULL org_id)
	Priority      int32   `yaml:"priority"`
	ConditionExpr string  `yaml:"condition_expr"`
	OutputExpr    string  `yaml:"output_expr"`
	Enabled       *bool   `yaml:"enabled"`
	Description   *string `yaml:"description"`
	Clauses       any     `yaml:"clauses"`
}

// catalogs holds every parsed YAML file. Loading is split from inserting so the
// data can be validated (and unit-tested) without a database.
type catalogs struct {
	ConfigKeys   []configKey   `yaml:"-"`
	FeatureFlags []featureFlag `yaml:"-"`
	Roles        []role        `yaml:"-"`
	Labels       []ruleLabel   `yaml:"-"` // each label nests its Fields
}

// Batch row payloads. Their JSON field names match the jsonb_to_recordset
// column lists in refdata.sql; a nil pointer / nil any marshals to JSON null,
// which jsonb_to_recordset maps to SQL NULL.

type configKeyRow struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type orgConfigRow struct {
	OrgID string `json:"org_id"`
	KeyID string `json:"key_id"`
	Value string `json:"value"`
}

type featureFlagRow struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Enabled     bool    `json:"enabled"`
	Inverse     bool    `json:"inverse"`
}

type featureFlagOrgRow struct {
	FeatureFlagID string `json:"feature_flag_id"`
	OrgID         string `json:"org_id"`
}

type roleRow struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Group       string  `json:"group"`
	Description *string `json:"description"`
}

type ruleLabelRow struct {
	ID             string  `json:"id"`
	Key            string  `json:"key"`
	Name           string  `json:"name"`
	Description    *string `json:"description"`
	ResultStrategy string  `json:"result_strategy"`
	DefaultOutput  any     `json:"default_output"`
}

type ruleLabelFieldRow struct {
	ID        string `json:"id"`
	LabelID   string `json:"label_id"`
	Key       string `json:"key"`
	FieldType string `json:"field_type"`
	Options   any    `json:"options"`
	SortOrder int32  `json:"sort_order"`
}

type ruleRow struct {
	ID            string  `json:"id"`
	LabelID       string  `json:"label_id"`
	OrgID         *string `json:"org_id"` // nil → global rule (SQL NULL)
	Priority      int32   `json:"priority"`
	ConditionExpr string  `json:"condition_expr"`
	OutputExpr    string  `json:"output_expr"`
	Enabled       bool    `json:"enabled"`
	Description   *string `json:"description"`
	ClausesJSON   any     `json:"clauses_json"`
}

// Run loads, validates, then applies every embedded catalog inside a single
// transaction so a partial failure rolls back cleanly. Inserts run in FK order:
// rule labels before their fields.
func Run(ctx context.Context, pool database.Pool) error {
	c, err := load()
	if err != nil {
		return err
	}
	if err := c.validate(); err != nil {
		return err
	}

	q := db.New()
	return transaction.WithTx(ctx, pool, func(txCtx context.Context) error {
		tx := transaction.TxFromCtx(txCtx)
		return c.insert(txCtx, tx, q)
	})
}

// load reads and unmarshals every embedded catalog file.
func load() (*catalogs, error) {
	var c catalogs
	files := []struct {
		name string
		out  any
	}{
		{"data/configs.yaml", &struct {
			V *[]configKey `yaml:"configs"`
		}{V: &c.ConfigKeys}},
		{"data/feature_flags.yaml", &struct {
			V *[]featureFlag `yaml:"feature_flags"`
		}{V: &c.FeatureFlags}},
		{"data/roles.yaml", &struct {
			V *[]role `yaml:"roles"`
		}{V: &c.Roles}},
		{"data/rules.yaml", &struct {
			V *[]ruleLabel `yaml:"labels"`
		}{V: &c.Labels}},
	}
	for _, f := range files {
		if err := parseYAML(f.name, f.out); err != nil {
			return nil, err
		}
	}
	return &c, nil
}

// validate catches hand-editing mistakes (the YAML is maintained per branch)
// before any DB write: missing ids, duplicate ids within a catalog, empty
// org_codes, and rule field ids duplicated across rules.
func (c *catalogs) validate() error {
	if err := requireUniqueIDs("config", configKeyIDs(c.ConfigKeys)); err != nil {
		return err
	}
	for _, ck := range c.ConfigKeys {
		seen := make(map[string]struct{}, len(ck.Values))
		for _, v := range ck.Values {
			if v.OrgCode == "" {
				return fmt.Errorf("config %q: empty org_code in values", ck.KeyID)
			}
			if _, dup := seen[v.OrgCode]; dup {
				return fmt.Errorf("config %q: duplicate org_code %q in values", ck.KeyID, v.OrgCode)
			}
			seen[v.OrgCode] = struct{}{}
		}
	}
	if err := requireUniqueIDs("feature_flag", featureFlagIDs(c.FeatureFlags)); err != nil {
		return err
	}
	for _, ff := range c.FeatureFlags {
		for _, code := range ff.OrgCodes {
			if code == "" {
				return fmt.Errorf("feature_flag %q: empty org_code", ff.ID)
			}
		}
	}
	if err := requireUniqueIDs("role", roleIDs(c.Roles)); err != nil {
		return err
	}
	if err := requireUniqueIDs("label", ruleLabelIDs(c.Labels)); err != nil {
		return err
	}
	// Field ids are a global PK, so they must be unique across every label.
	// Field type + options are validated with the rule domain (the same checks
	// the API enforces) so a bad field can't break rule evaluation later.
	fieldIDs := make([]string, 0)
	for _, rl := range c.Labels {
		for _, f := range rl.Fields {
			fieldIDs = append(fieldIDs, f.ID)
			if !ruledomain.IsValidFieldType(f.FieldType) {
				return fmt.Errorf("label %q field %q: invalid field_type %q", rl.ID, f.ID, f.FieldType)
			}
			var optionsJSON []byte
			if f.Options != nil {
				b, err := json.Marshal(f.Options)
				if err != nil {
					return fmt.Errorf("label %q field %q: marshal options: %w", rl.ID, f.ID, err)
				}
				optionsJSON = b
			}
			if err := ruledomain.ValidateFieldOptions(f.FieldType, optionsJSON); err != nil {
				return fmt.Errorf("label %q field %q: %w", rl.ID, f.ID, err)
			}
		}
	}
	if err := requireUniqueIDs("label field", fieldIDs); err != nil {
		return err
	}
	// Rule ids are a global PK; condition/output are validated by the shared
	// domain.ValidateExpressions (the same check the rule engine runs).
	ruleIDs := make([]string, 0)
	for _, rl := range c.Labels {
		for _, r := range rl.Rules {
			ruleIDs = append(ruleIDs, r.ID)
			if err := ruledomain.ValidateExpressions(r.ConditionExpr, r.OutputExpr); err != nil {
				return fmt.Errorf("rule %q: %w", r.ID, err)
			}
		}
	}
	if err := requireUniqueIDs("rule", ruleIDs); err != nil {
		return err
	}
	return nil
}

// insert applies every catalog as a batch — one statement per table. Org codes
// are resolved once up front; each table's rows are built in Go and sent as a
// single JSONB array. Order respects FKs: parents before children.
func (c *catalogs) insert(ctx context.Context, tx database.DBTX, q db.Querier) error {
	orgByCode, err := c.resolveOrgCodes(ctx, tx, q)
	if err != nil {
		return err
	}

	batches := []struct {
		table string
		rows  any
		exec  func(rows []byte) error
	}{
		{"config_keys", c.configKeyRows(), func(r []byte) error {
			return q.InsertConfigKeys(ctx, tx, db.InsertConfigKeysParams{Rows: r})
		}},
		{"org_configs", c.orgConfigRows(orgByCode), func(r []byte) error {
			return q.InsertOrgConfigs(ctx, tx, db.InsertOrgConfigsParams{Rows: r})
		}},
		{"feature_flags", c.featureFlagRows(), func(r []byte) error {
			return q.InsertFeatureFlags(ctx, tx, db.InsertFeatureFlagsParams{Rows: r})
		}},
		{"feature_flag_orgs", c.featureFlagOrgRows(orgByCode), func(r []byte) error {
			return q.InsertFeatureFlagOrgs(ctx, tx, db.InsertFeatureFlagOrgsParams{Rows: r})
		}},
		{"roles", c.roleRows(), func(r []byte) error {
			return q.InsertRoles(ctx, tx, db.InsertRolesParams{Rows: r})
		}},
		{"rule_labels", c.ruleLabelRows(), func(r []byte) error {
			return q.InsertRuleLabels(ctx, tx, db.InsertRuleLabelsParams{Rows: r})
		}},
		{"rule_label_fields", c.ruleLabelFieldRows(), func(r []byte) error {
			return q.InsertRuleLabelFields(ctx, tx, db.InsertRuleLabelFieldsParams{Rows: r})
		}},
		{"rules", c.ruleRows(orgByCode), func(r []byte) error {
			return q.InsertRules(ctx, tx, db.InsertRulesParams{Rows: r})
		}},
	}
	for _, b := range batches {
		if err := runBatch(b.table, b.rows, b.exec); err != nil {
			return err
		}
	}
	return nil
}

// runBatch marshals rows to a JSONB array and applies them in one statement.
// An empty/nil slice is a no-op and skips the round-trip.
func runBatch(table string, rows any, exec func(rows []byte) error) error {
	v := reflect.ValueOf(rows)
	if v.Kind() == reflect.Slice && v.Len() == 0 {
		return nil
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("refdata %s: marshal rows: %w", table, err)
	}
	if err := exec(raw); err != nil {
		return fmt.Errorf("refdata %s: %w", table, err)
	}
	return nil
}

// resolveOrgCodes looks up every org code referenced by feature flags and
// config values in one round-trip, returning code→id. Codes absent in this
// environment are simply missing from the map and skipped by the row builders.
func (c *catalogs) resolveOrgCodes(ctx context.Context, tx database.DBTX, q db.Querier) (map[string]string, error) {
	codes := c.referencedOrgCodes()
	if len(codes) == 0 {
		return map[string]string{}, nil
	}
	rows, err := q.GetOrgIDsByCodes(ctx, tx, db.GetOrgIDsByCodesParams{Codes: codes})
	if err != nil {
		return nil, fmt.Errorf("refdata: resolve org codes: %w", err)
	}
	byCode := make(map[string]string, len(rows))
	for _, r := range rows {
		byCode[r.Code] = r.ID
	}
	return byCode, nil
}

func (c *catalogs) referencedOrgCodes() []string {
	seen := make(map[string]struct{})
	var codes []string
	add := func(code string) {
		if _, ok := seen[code]; ok {
			return
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	for _, ff := range c.FeatureFlags {
		for _, code := range ff.OrgCodes {
			add(code)
		}
	}
	for _, ck := range c.ConfigKeys {
		for _, v := range ck.Values {
			add(v.OrgCode)
		}
	}
	for _, rl := range c.Labels {
		for _, r := range rl.Rules {
			if r.OrgCode != "" {
				add(r.OrgCode)
			}
		}
	}
	return codes
}

func (c *catalogs) configKeyRows() []configKeyRow {
	rows := make([]configKeyRow, len(c.ConfigKeys))
	for i, ck := range c.ConfigKeys {
		rows[i] = configKeyRow{ID: ck.KeyID, Name: ck.Name, Description: ck.Description}
	}
	return rows
}

func (c *catalogs) orgConfigRows(orgByCode map[string]string) []orgConfigRow {
	var rows []orgConfigRow
	for _, ck := range c.ConfigKeys {
		for _, v := range ck.Values {
			orgID, ok := orgByCode[v.OrgCode]
			if !ok {
				log.Printf("refdata: config %q: org code %q not found, skipping", ck.KeyID, v.OrgCode)
				continue
			}
			rows = append(rows, orgConfigRow{OrgID: orgID, KeyID: ck.KeyID, Value: v.Value})
		}
	}
	return rows
}

func (c *catalogs) featureFlagRows() []featureFlagRow {
	rows := make([]featureFlagRow, len(c.FeatureFlags))
	for i, ff := range c.FeatureFlags {
		rows[i] = featureFlagRow{
			ID:          ff.ID,
			Name:        ff.Name,
			Description: ff.Description,
			Enabled:     defaultBool(ff.Enabled, false),
			Inverse:     defaultBool(ff.Inverse, true),
		}
	}
	return rows
}

func (c *catalogs) featureFlagOrgRows(orgByCode map[string]string) []featureFlagOrgRow {
	var rows []featureFlagOrgRow
	for _, ff := range c.FeatureFlags {
		for _, code := range ff.OrgCodes {
			orgID, ok := orgByCode[code]
			if !ok {
				log.Printf("refdata: feature_flag %q: org code %q not found, skipping", ff.ID, code)
				continue
			}
			rows = append(rows, featureFlagOrgRow{FeatureFlagID: ff.ID, OrgID: orgID})
		}
	}
	return rows
}

func (c *catalogs) roleRows() []roleRow {
	rows := make([]roleRow, len(c.Roles))
	for i, r := range c.Roles {
		rows[i] = roleRow{ID: r.ID, Name: r.Name, Group: r.Group, Description: r.Description}
	}
	return rows
}

func (c *catalogs) ruleLabelRows() []ruleLabelRow {
	rows := make([]ruleLabelRow, len(c.Labels))
	for i, rl := range c.Labels {
		strategy := rl.ResultStrategy
		if strategy == "" {
			strategy = defaultResultStrategy
		}
		rows[i] = ruleLabelRow{
			ID:             rl.ID,
			Key:            rl.Key,
			Name:           rl.Name,
			Description:    rl.Description,
			ResultStrategy: strategy,
			DefaultOutput:  rl.DefaultOutput,
		}
	}
	return rows
}

func (c *catalogs) ruleLabelFieldRows() []ruleLabelFieldRow {
	var rows []ruleLabelFieldRow
	for _, rl := range c.Labels {
		// Fields take their label_id from the enclosing label.
		for _, f := range rl.Fields {
			rows = append(rows, ruleLabelFieldRow{
				ID:        f.ID,
				LabelID:   rl.ID,
				Key:       f.Key,
				FieldType: f.FieldType,
				Options:   f.Options,
				SortOrder: f.SortOrder,
			})
		}
	}
	return rows
}

func (c *catalogs) ruleRows(orgByCode map[string]string) []ruleRow {
	var rows []ruleRow
	for _, rl := range c.Labels {
		// Rules take their label_id from the enclosing label; org_code (if any)
		// is resolved to org_id, NULL means a global rule.
		for _, r := range rl.Rules {
			var orgID *string
			if r.OrgCode != "" {
				id, ok := orgByCode[r.OrgCode]
				if !ok {
					log.Printf("refdata: rule %q: org code %q not found, skipping", r.ID, r.OrgCode)
					continue
				}
				orgID = &id
			}
			rows = append(rows, ruleRow{
				ID:            r.ID,
				LabelID:       rl.ID,
				OrgID:         orgID,
				Priority:      r.Priority,
				ConditionExpr: r.ConditionExpr,
				OutputExpr:    r.OutputExpr,
				Enabled:       defaultBool(r.Enabled, true),
				Description:   r.Description,
				ClausesJSON:   r.Clauses,
			})
		}
	}
	return rows
}

func parseYAML(name string, out any) error {
	raw, err := dataFS.ReadFile(name)
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	if err := yaml.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	return nil
}

// requireUniqueIDs fails if any id is empty or repeated within a catalog.
func requireUniqueIDs(kind string, ids []string) error {
	_, err := uniqueIDSet(kind, ids)
	return err
}

func uniqueIDSet(kind string, ids []string) (map[string]struct{}, error) {
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if id == "" {
			return nil, fmt.Errorf("%s: empty id", kind)
		}
		if _, dup := set[id]; dup {
			return nil, fmt.Errorf("%s: duplicate id %q", kind, id)
		}
		set[id] = struct{}{}
	}
	return set, nil
}

func configKeyIDs(in []configKey) []string {
	ids := make([]string, len(in))
	for i, v := range in {
		ids[i] = v.KeyID
	}
	return ids
}

func featureFlagIDs(in []featureFlag) []string {
	ids := make([]string, len(in))
	for i, v := range in {
		ids[i] = v.ID
	}
	return ids
}

func roleIDs(in []role) []string {
	ids := make([]string, len(in))
	for i, v := range in {
		ids[i] = v.ID
	}
	return ids
}

func ruleLabelIDs(in []ruleLabel) []string {
	ids := make([]string, len(in))
	for i, v := range in {
		ids[i] = v.ID
	}
	return ids
}

func defaultBool(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

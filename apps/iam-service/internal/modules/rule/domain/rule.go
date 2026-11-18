package domain

import (
	"regexp"
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// ResultStrategy decides which matching rule's output a label evaluation returns.
type ResultStrategy string

const (
	// FirstMatch returns the output of the first matching rule by priority order.
	FirstMatch ResultStrategy = "FIRST_MATCH"
)

// ruleNamePattern constrains a rule name to a key-like slug: a letter (either
// case) followed by letters, digits, or underscores (e.g. alpha_high_amount or
// AlphaHighAmount). It is the single source of truth shared by the API/UI and
// refdata.
var ruleNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

// ValidateRuleName checks a rule name is present and a valid key-like slug.
func ValidateRuleName(name string) error {
	if name == "" {
		return errs.NewValidationError("RULE_NAME_REQUIRED", "rule name is required", nil)
	}
	if !ruleNamePattern.MatchString(name) {
		return errs.NewValidationError(
			"RULE_NAME_INVALID",
			"rule name must be a key-like slug: letters, digits and underscores, starting with a letter (e.g. alpha_high_amount)",
			nil,
		)
	}
	return nil
}

// RuleLabel is a named decision point grouping an ordered set of Rules.
type RuleLabel struct {
	ID             string
	Key            string
	Name           string
	Description    string
	ResultStrategy string
	DefaultOutput  []byte // raw JSON; nil = no default
	CreatedByID    string
	UpdatedByID    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
	Version        int32
}

// NewRuleLabel builds a fresh label aggregate. Version is DB-managed.
func NewRuleLabel(in CreateRuleLabelInput) RuleLabel {
	strategy := in.ResultStrategy
	if strategy == "" {
		strategy = string(FirstMatch)
	}
	now := time.Now().UTC()
	return RuleLabel{
		ID:             idutil.Uuidv7(),
		Key:            in.Key,
		Name:           in.Name,
		Description:    in.Description,
		ResultStrategy: strategy,
		DefaultOutput:  in.DefaultOutput,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// CreateRuleLabel builds a new label on behalf of actorID, who is recorded as
// both creator and last updater.
func CreateRuleLabel(in CreateRuleLabelInput, actorID string) RuleLabel {
	l := NewRuleLabel(in)
	l.CreatedByID = actorID
	l.UpdatedByID = actorID
	return l
}

// Update applies the mutable fields of in; Key is immutable. An empty
// ResultStrategy keeps the current strategy.
func (l *RuleLabel) Update(in UpdateRuleLabelInput) {
	l.Name = in.Name
	l.Description = in.Description
	if in.ResultStrategy != "" {
		l.ResultStrategy = in.ResultStrategy
	}
	l.DefaultOutput = in.DefaultOutput
}

func (l *RuleLabel) SoftDelete() {
	now := time.Now().UTC()
	l.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (l *RuleLabel) MarkUpdated(actorID string) {
	l.UpdatedAt = time.Now().UTC()
	l.UpdatedByID = actorID
}

// Rule is one entry under a label: a CEL condition guarding a CEL output.
// OrgID nil = global rule (applies to every org); set = org-only.
type Rule struct {
	ID            string
	LabelID       string
	Name          string
	OrgID         *string
	Priority      int32
	ConditionExpr string
	OutputExpr    string
	Enabled       bool
	Description   string
	Clauses       []byte // raw JSON RuleCondition; nil when authored as raw CEL
	CreatedByID   string
	UpdatedByID   string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
	Version       int32
}

// NewRule builds a fresh rule aggregate. Version is DB-managed. ConditionExpr
// and Clauses are set by the usecase after compiling the structured condition.
func NewRule(in CreateRuleInput) Rule {
	now := time.Now().UTC()
	return Rule{
		ID:            idutil.Uuidv7(),
		LabelID:       in.LabelID,
		Name:          in.Name,
		OrgID:         in.OrgID,
		Priority:      in.Priority,
		ConditionExpr: in.ConditionExpr,
		OutputExpr:    in.OutputExpr,
		Enabled:       in.Enabled,
		Description:   in.Description,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// CompiledCondition is a rule condition resolved to the CEL expression that is
// evaluated and the structured clauses JSON it came from (nil for raw CEL).
type CompiledCondition struct {
	Expr    string
	Clauses []byte
}

// CreateRule builds a new rule with its already-compiled condition on behalf
// of actorID, who is recorded as both creator and last updater.
func CreateRule(in CreateRuleInput, cond CompiledCondition, actorID string) Rule {
	r := NewRule(in)
	r.ConditionExpr = cond.Expr
	r.Clauses = cond.Clauses
	r.CreatedByID = actorID
	r.UpdatedByID = actorID
	return r
}

// Update applies the mutable fields of in with its already-compiled
// condition. LabelID and Name are immutable — set once on create.
func (r *Rule) Update(in UpdateRuleInput, cond CompiledCondition) {
	r.OrgID = in.OrgID
	r.Priority = in.Priority
	r.ConditionExpr = cond.Expr
	r.Clauses = cond.Clauses
	r.OutputExpr = in.OutputExpr
	r.Enabled = in.Enabled
	r.Description = in.Description
}

func (r *Rule) SoftDelete() {
	now := time.Now().UTC()
	r.DeletedAt = &now
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the UPDATE query.
func (r *Rule) MarkUpdated(actorID string) {
	r.UpdatedAt = time.Now().UTC()
	r.UpdatedByID = actorID
}

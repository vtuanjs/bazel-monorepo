package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// ResultStrategy decides which matching rule's output a label evaluation returns.
type ResultStrategy string

const (
	// FirstMatch returns the output of the first matching rule by priority order.
	FirstMatch ResultStrategy = "FIRST_MATCH"
)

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

// Rule is one entry under a label: a CEL condition guarding a CEL output.
// TenantID nil = global rule (applies to every tenant); set = tenant-only.
type Rule struct {
	ID            string
	LabelID       string
	TenantID      *string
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
		TenantID:      in.TenantID,
		Priority:      in.Priority,
		ConditionExpr: in.ConditionExpr,
		OutputExpr:    in.OutputExpr,
		Enabled:       in.Enabled,
		Description:   in.Description,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

package domain

import (
	"fmt"
	"strings"

	"github.com/google/cel-go/cel"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// baseCELEnv has no declared variables; it is used only for write-time syntax
// validation of rule expressions. Full type-checking happens at evaluation
// time once the fact variables are known. cel.NewEnv with no options does not
// fail in practice, so a failure here is a programming error.
var baseCELEnv = func() *cel.Env {
	env, err := cel.NewEnv()
	if err != nil {
		panic(fmt.Sprintf("rule domain: base CEL env: %v", err))
	}
	return env
}()

// ValidateExpressions checks that a rule's condition and output are present and
// parse as CEL. It is the single source of truth for rule-expression
// validation, shared by the rule engine (write path) and the refdata seeder.
func ValidateExpressions(condition, output string) error {
	if strings.TrimSpace(condition) == "" {
		return errs.NewValidationError("RULE_CONDITION_REQUIRED", "rule condition is required", nil)
	}
	if strings.TrimSpace(output) == "" {
		return errs.NewValidationError("RULE_OUTPUT_REQUIRED", "rule output is required", nil)
	}
	if _, iss := baseCELEnv.Parse(condition); iss != nil && iss.Err() != nil {
		return errs.NewValidationError("RULE_CONDITION_INVALID", fmt.Sprintf("invalid condition expression: %v", iss.Err()), nil)
	}
	if _, iss := baseCELEnv.Parse(output); iss != nil && iss.Err() != nil {
		return errs.NewValidationError("RULE_OUTPUT_INVALID", fmt.Sprintf("invalid output expression: %v", iss.Err()), nil)
	}
	return nil
}

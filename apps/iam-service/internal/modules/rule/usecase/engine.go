package usecase

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/google/cel-go/cel"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// ruleEngine compiles and evaluates CEL condition/output expressions. Facts are
// supplied per evaluation as a map; each top-level key is declared as a dynamic
// CEL variable, so expressions reference facts directly (e.g. `tenant in ['A']`,
// `price > total * 0.10`). Compiled environments and programs are cached.
type ruleEngine struct {
	baseEnv  *cel.Env // no declared vars; used for write-time syntax validation
	envCache sync.Map // factsSignature -> *cel.Env
	prgCache sync.Map // factsSignature + "|" + expr -> cel.Program
}

func newRuleEngine() *ruleEngine {
	base, err := cel.NewEnv()
	if err != nil {
		// cel.NewEnv with no options does not fail in practice.
		panic(fmt.Sprintf("rule engine: base env: %v", err))
	}
	return &ruleEngine{baseEnv: base}
}

// validate checks that condition and output parse as CEL. Full type-checking
// happens at evaluation time, once the fact variables are known.
func (e *ruleEngine) validate(condition, output string) error {
	if strings.TrimSpace(condition) == "" {
		return errs.NewValidationError("RULE_CONDITION_REQUIRED", "rule condition is required", nil)
	}
	if strings.TrimSpace(output) == "" {
		return errs.NewValidationError("RULE_OUTPUT_REQUIRED", "rule output is required", nil)
	}
	if _, iss := e.baseEnv.Parse(condition); iss != nil && iss.Err() != nil {
		return errs.NewValidationError("RULE_CONDITION_INVALID", fmt.Sprintf("invalid condition expression: %v", iss.Err()), nil)
	}
	if _, iss := e.baseEnv.Parse(output); iss != nil && iss.Err() != nil {
		return errs.NewValidationError("RULE_OUTPUT_INVALID", fmt.Sprintf("invalid output expression: %v", iss.Err()), nil)
	}
	return nil
}

func factsSignature(facts map[string]any) string {
	keys := make([]string, 0, len(facts))
	for k := range facts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func (e *ruleEngine) envFor(sig string, facts map[string]any) (*cel.Env, error) {
	if v, ok := e.envCache.Load(sig); ok {
		return v.(*cel.Env), nil
	}
	opts := make([]cel.EnvOption, 0, len(facts))
	for k := range facts {
		opts = append(opts, cel.Variable(k, cel.DynType))
	}
	env, err := cel.NewEnv(opts...)
	if err != nil {
		return nil, err
	}
	e.envCache.Store(sig, env)
	return env, nil
}

func (e *ruleEngine) program(env *cel.Env, sig, expr string) (cel.Program, error) {
	key := sig + "|" + expr
	if v, ok := e.prgCache.Load(key); ok {
		return v.(cel.Program), nil
	}
	ast, iss := env.Compile(expr)
	if iss != nil && iss.Err() != nil {
		return nil, iss.Err()
	}
	prg, err := env.Program(ast)
	if err != nil {
		return nil, err
	}
	e.prgCache.Store(key, prg)
	return prg, nil
}

// matches evaluates condition against facts. A non-boolean result is an error.
func (e *ruleEngine) matches(condition, sig string, env *cel.Env, facts map[string]any) (bool, error) {
	prg, err := e.program(env, sig, condition)
	if err != nil {
		return false, err
	}
	out, _, err := prg.Eval(facts)
	if err != nil {
		return false, err
	}
	b, ok := out.Value().(bool)
	if !ok {
		return false, fmt.Errorf("condition did not evaluate to a boolean")
	}
	return b, nil
}

// output evaluates the output expression and returns its value as a JSON-native
// Go value (bool, float64, string, []any, map[string]any, nil).
func (e *ruleEngine) output(expr, sig string, env *cel.Env, facts map[string]any) (any, error) {
	prg, err := e.program(env, sig, expr)
	if err != nil {
		return nil, err
	}
	out, _, err := prg.Eval(facts)
	if err != nil {
		return nil, err
	}
	nv, err := out.ConvertToNative(reflect.TypeFor[*structpb.Value]())
	if err != nil {
		return nil, err
	}
	pv, ok := nv.(*structpb.Value)
	if !ok {
		return nil, fmt.Errorf("output is not a JSON-compatible value")
	}
	return pv.AsInterface(), nil
}

package usecase

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/google/cel-go/cel"
	"google.golang.org/protobuf/types/known/structpb"

	domain "github.com/vtuanjsorg/monorepo/apps/iam-service/internal/modules/rule/domain"
)

// ruleEngine compiles and evaluates CEL condition/output expressions. Facts are
// supplied per evaluation as a map; each top-level key is declared as a dynamic
// CEL variable, so expressions reference facts directly (e.g. `tenant in ['A']`,
// `price > total * 0.10`). Compiled environments and programs are cached.
type ruleEngine struct {
	envCache sync.Map // factsSignature -> *cel.Env
	prgCache sync.Map // factsSignature + "|" + expr -> cel.Program
}

func newRuleEngine() *ruleEngine {
	return &ruleEngine{}
}

// validate checks that condition and output parse as CEL. It delegates to
// domain.ValidateExpressions so the write path and the refdata seeder share a
// single validation implementation.
func (e *ruleEngine) validate(condition, output string) error {
	return domain.ValidateExpressions(condition, output)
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
	// Facts arrive via structpb, which decodes every JSON number to float64
	// (CEL double). Authors naturally write integer literals in conditions
	// (e.g. `amount > 1000000`), which CEL parses as int. Without cross-type
	// numeric comparisons there is no `double > int` overload, so the eval
	// errors and the rule is silently skipped. Enable comparisons across
	// numeric types so `double`/`int`/`uint` mix freely.
	opts := make([]cel.EnvOption, 0, len(facts)+1)
	opts = append(opts, cel.CrossTypeNumericComparisons(true))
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

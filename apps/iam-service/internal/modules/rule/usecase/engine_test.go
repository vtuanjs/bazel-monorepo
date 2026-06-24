package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestRuleEngine_Validate(t *testing.T) {
	t.Parallel()
	e := newRuleEngine()

	t.Run("return nil when condition and output are valid CEL", func(t *testing.T) {
		err := e.validate("tenant in ['A', 'B']", "true")
		assert.NoError(t, err)
	})

	t.Run("return validation error when condition is empty", func(t *testing.T) {
		err := e.validate("", "true")
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return validation error when output is empty", func(t *testing.T) {
		err := e.validate("price > 1.0", "")
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return validation error when condition does not parse", func(t *testing.T) {
		err := e.validate("price >", "true")
		assert.True(t, errs.IsValidationError(err))
	})

	t.Run("return validation error when output does not parse", func(t *testing.T) {
		err := e.validate("price > 1.0", "price *")
		assert.True(t, errs.IsValidationError(err))
	})
}

func TestRuleEngine_Matches(t *testing.T) {
	t.Parallel()
	e := newRuleEngine()

	t.Run("return true when tenant is in the allowed list", func(t *testing.T) {
		facts := map[string]any{"tenant": "org-A"}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		matched, err := e.matches("tenant in ['org-A', 'org-B', 'org-C']", sig, env, facts)
		require.NoError(t, err)
		assert.True(t, matched)
	})

	t.Run("return false when tenant is not in the allowed list", func(t *testing.T) {
		facts := map[string]any{"tenant": "org-Z"}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		matched, err := e.matches("tenant in ['org-A', 'org-B']", sig, env, facts)
		require.NoError(t, err)
		assert.False(t, matched)
	})

	t.Run("return true when price exceeds ten percent of total", func(t *testing.T) {
		facts := map[string]any{"price": 120.0, "total": 1000.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		matched, err := e.matches("price > total * 0.10", sig, env, facts)
		require.NoError(t, err)
		assert.True(t, matched)
	})

	t.Run("return true when a double fact exceeds an integer literal", func(t *testing.T) {
		// Facts arrive via structpb as float64; authors write integer literals
		// (e.g. `amount > 1000000`). Cross-type numeric comparisons must let
		// the two mix without a "no such overload" error.
		facts := map[string]any{"amount": 1500000.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		matched, err := e.matches("amount > 1000000", sig, env, facts)
		require.NoError(t, err)
		assert.True(t, matched)
	})

	t.Run("return false when a double fact is below an integer literal", func(t *testing.T) {
		facts := map[string]any{"amount": 500000.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		matched, err := e.matches("amount > 1000000", sig, env, facts)
		require.NoError(t, err)
		assert.False(t, matched)
	})

	t.Run("return error when condition does not evaluate to a boolean", func(t *testing.T) {
		facts := map[string]any{"price": 120.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		_, err = e.matches("price", sig, env, facts)
		assert.Error(t, err)
	})

	t.Run("return error when condition references an unknown fact", func(t *testing.T) {
		facts := map[string]any{"price": 120.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		_, err = e.matches("tenant == 'org-A'", sig, env, facts)
		assert.Error(t, err)
	})
}

func TestRuleEngine_Output(t *testing.T) {
	t.Parallel()
	e := newRuleEngine()

	t.Run("return computed scalar output", func(t *testing.T) {
		facts := map[string]any{"price": 120.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		out, err := e.output("price * 0.02", sig, env, facts)
		require.NoError(t, err)
		assert.Equal(t, 2.4, out)
	})

	t.Run("return boolean output", func(t *testing.T) {
		facts := map[string]any{"tenant": "org-A"}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		out, err := e.output("true", sig, env, facts)
		require.NoError(t, err)
		assert.Equal(t, true, out)
	})

	t.Run("return named map output", func(t *testing.T) {
		facts := map[string]any{"price": 100.0}
		sig := factsSignature(facts)
		env, err := e.envFor(sig, facts)
		require.NoError(t, err)

		out, err := e.output("{'fee': price * 0.02, 'tier': 'gold'}", sig, env, facts)
		require.NoError(t, err)
		m, ok := out.(map[string]any)
		require.True(t, ok)
		assert.Equal(t, 2.0, m["fee"])
		assert.Equal(t, "gold", m["tier"])
	})
}

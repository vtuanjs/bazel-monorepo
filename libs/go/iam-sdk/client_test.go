package iamsdk

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_Validation(t *testing.T) {
	t.Parallel()

	t.Run("return error when base URL missing", func(t *testing.T) {
		_, err := New(Options{SecretKey: "s"})
		assert.Error(t, err)
	})

	t.Run("return error when secret key missing", func(t *testing.T) {
		_, err := New(Options{BaseURL: "http://x"})
		assert.Error(t, err)
	})

	t.Run("return client when options valid", func(t *testing.T) {
		c, err := New(Options{BaseURL: "http://x", SecretKey: "s"})
		require.NoError(t, err)
		assert.NotNil(t, c)
	})
}

func TestClient_ReadsBeforeStartAreSafe(t *testing.T) {
	t.Parallel()
	c, err := New(Options{BaseURL: "http://x", SecretKey: "s"})
	require.NoError(t, err)
	// Empty snapshot stored by New → zero values, no nil panic.
	assert.False(t, c.IsEnabled("anything", "org-1"))
	_, ok := c.GetConfig("org-1", "k")
	assert.False(t, ok)
	_, ok = c.Flag("anything")
	assert.False(t, ok)
}

func TestClient_Reads(t *testing.T) {
	t.Parallel()
	c := newTestClient()
	c.snap.Store(&snapshot{
		flags: map[string]flag{
			"on":  {id: "1", enabled: true, orgPercentage: 100},
			"off": {id: "2", enabled: false},
		},
		configs: map[string]map[string]string{
			"org-1": {"THEME": "dark"},
		},
	})

	assert.True(t, c.IsEnabled("on", "org-1"))
	assert.False(t, c.IsEnabled("off", "org-1"))
	assert.False(t, c.IsEnabled("missing", "org-1"))

	v, ok := c.GetConfig("org-1", "THEME")
	assert.True(t, ok)
	assert.Equal(t, "dark", v)
	_, ok = c.GetConfig("org-1", "missing")
	assert.False(t, ok)
	_, ok = c.GetConfig("org-9", "THEME")
	assert.False(t, ok)

	fv, ok := c.Flag("on")
	assert.True(t, ok)
	assert.Equal(t, "1", fv.ID)
	assert.Equal(t, "on", fv.Name)
	assert.True(t, fv.Enabled)
}

func TestClient_StartTwiceReturnsError(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	c := newTestClient()
	c.ff = stubFF{resp: emptyFlagsResp()}
	c.oc = stubOC{resp: emptyConfigsResp()}

	require.NoError(t, c.Start(ctx))
	defer c.Close()
	assert.Error(t, c.Start(ctx))
}

func TestClient_CloseIsIdempotent(t *testing.T) {
	t.Parallel()
	c := newTestClient()
	assert.NoError(t, c.Close()) // never started
	assert.NoError(t, c.Close())
}

func TestClient_StartPropagatesInitialLoadError(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	c := newTestClient()
	c.ff = stubFF{err: errors.New("boom")}
	c.oc = stubOC{resp: emptyConfigsResp()}
	assert.Error(t, c.Start(ctx))
}

func TestClient_PollErrorKeepsStaleCache(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	c := newTestClient()
	// First load succeeds and populates the cache.
	c.ff = stubFF{resp: flagsResp(ffMsg("on", "1", true, 100, nil))}
	c.oc = stubOC{resp: emptyConfigsResp()}
	snap, err := c.load(ctx)
	require.NoError(t, err)
	c.snap.Store(snap)
	require.True(t, c.IsEnabled("on", "org-1"))

	// A subsequent failing load must not wipe the previous snapshot.
	c.ff = stubFF{err: errors.New("down")}
	_, err = c.load(ctx)
	assert.Error(t, err)
	assert.True(t, c.IsEnabled("on", "org-1"))
}

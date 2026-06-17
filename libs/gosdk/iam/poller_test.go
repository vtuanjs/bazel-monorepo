package iamsdk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
	shared "github.com/vtuanjsorg/monorepo/libs/gobuf/shared/v1"
)

// ── shared test helpers ─────────────────────────────────────────────

func newTestClient() *Client {
	opts := Options{BaseURL: "http://x", SecretKey: "s"}
	opts.applyDefaults()
	c := &Client{opts: opts}
	c.snap.Store(emptySnapshot())
	return c
}

func ffMsg(name, id string, enabled bool, pct int32, orgIDs []string) *iamv1.FeatureFlagMessage {
	return &iamv1.FeatureFlagMessage{Name: name, Id: id, Enabled: enabled, OrgPercentage: pct, OrgIds: orgIDs}
}

func flagsResp(msgs ...*iamv1.FeatureFlagMessage) *iamv1.ListFeatureFlagsResponse {
	return &iamv1.ListFeatureFlagsResponse{FeatureFlags: msgs}
}

func emptyFlagsResp() *iamv1.ListFeatureFlagsResponse    { return &iamv1.ListFeatureFlagsResponse{} }
func emptyConfigsResp() *iamv1.ListAllOrgConfigsResponse { return &iamv1.ListAllOrgConfigsResponse{} }

// stubFF / stubOC are single-page fake listers injected directly (no transport).
type stubFF struct {
	resp *iamv1.ListFeatureFlagsResponse
	err  error
}

func (s stubFF) ListFeatureFlags(_ context.Context, _ *connect.Request[iamv1.ListFeatureFlagsRequest]) (*connect.Response[iamv1.ListFeatureFlagsResponse], error) {
	if s.err != nil {
		return nil, s.err
	}
	return connect.NewResponse(s.resp), nil
}

type stubOC struct {
	resp *iamv1.ListAllOrgConfigsResponse
	err  error
}

func (s stubOC) ListAllOrgConfigs(_ context.Context, _ *connect.Request[iamv1.ListAllOrgConfigsRequest]) (*connect.Response[iamv1.ListAllOrgConfigsResponse], error) {
	if s.err != nil {
		return nil, s.err
	}
	return connect.NewResponse(s.resp), nil
}

// ── httptest fake handlers (exercise the real transport + interceptor) ──

type fakeFFHandler struct {
	iamv1connect.UnimplementedFeatureFlagServiceHandler
	mu     sync.Mutex
	all    []*iamv1.FeatureFlagMessage
	secret string
	calls  int
}

func (h *fakeFFHandler) ListFeatureFlags(_ context.Context, req *connect.Request[iamv1.ListFeatureFlagsRequest]) (*connect.Response[iamv1.ListFeatureFlagsResponse], error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls++
	h.secret = req.Header().Get("secret-key")
	skip := req.Msg.GetPagination().GetSkip()
	limit := req.Msg.GetPagination().GetLimit()
	total := int32(len(h.all))
	var page []*iamv1.FeatureFlagMessage
	if skip < total {
		end := skip + limit
		if end > total {
			end = total
		}
		page = h.all[skip:end]
	}
	return connect.NewResponse(&iamv1.ListFeatureFlagsResponse{
		FeatureFlags: page,
		Pagination:   &shared.PaginationResponse{Total: total},
	}), nil
}

type fakeOCHandler struct {
	iamv1connect.UnimplementedOrgConfigServiceHandler
	mu     sync.Mutex
	all    []*iamv1.OrgConfigEntry
	secret string
	calls  int
}

func (h *fakeOCHandler) ListAllOrgConfigs(_ context.Context, req *connect.Request[iamv1.ListAllOrgConfigsRequest]) (*connect.Response[iamv1.ListAllOrgConfigsResponse], error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls++
	h.secret = req.Header().Get("secret-key")
	skip := req.Msg.GetPagination().GetSkip()
	limit := req.Msg.GetPagination().GetLimit()
	total := int32(len(h.all))
	var page []*iamv1.OrgConfigEntry
	if skip < total {
		end := skip + limit
		if end > total {
			end = total
		}
		page = h.all[skip:end]
	}
	return connect.NewResponse(&iamv1.ListAllOrgConfigsResponse{
		Configs:    page,
		Pagination: &shared.PaginationResponse{Total: total},
	}), nil
}

func newTestServer(t *testing.T, ff iamv1connect.FeatureFlagServiceHandler, oc iamv1connect.OrgConfigServiceHandler) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	p, h := iamv1connect.NewFeatureFlagServiceHandler(ff)
	mux.Handle(p, h)
	p, h = iamv1connect.NewOrgConfigServiceHandler(oc)
	mux.Handle(p, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// ── tests ────────────────────────────────────────────────────────────

func TestPoller_EndToEnd_HeaderAndPagination(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	ffH := &fakeFFHandler{all: []*iamv1.FeatureFlagMessage{
		ffMsg("on", "f1", true, 0, []string{"org-1"}),
		ffMsg("off", "f2", false, 0, nil),
		ffMsg("rollout", "f3", true, 100, nil),
	}}
	ocH := &fakeOCHandler{all: []*iamv1.OrgConfigEntry{
		{OrgId: "org-1", KeyId: "THEME", Value: "dark"},
		{OrgId: "org-1", KeyId: "LANG", Value: "en"},
		{OrgId: "org-2", KeyId: "THEME", Value: "light"},
	}}
	srv := newTestServer(t, ffH, ocH)

	c, err := New(Options{
		BaseURL:      srv.URL,
		SecretKey:    "test-secret",
		HTTPClient:   srv.Client(),
		PageSize:     2, // forces 2 pages over 3 items
		PollInterval: time.Hour,
	})
	require.NoError(t, err)
	require.NoError(t, c.Start(ctx))
	defer c.Close()

	// secret-key header reached the server on both services
	assert.Equal(t, "test-secret", ffH.secret)
	assert.Equal(t, "test-secret", ocH.secret)
	// ceil(3/2) = 2 paged calls each
	assert.Equal(t, 2, ffH.calls)
	assert.Equal(t, 2, ocH.calls)

	// flag evaluation against the cache
	assert.True(t, c.IsEnabled("on", "org-1"))       // allowlisted
	assert.False(t, c.IsEnabled("on", "org-9"))      // not allowlisted, percentage 0
	assert.False(t, c.IsEnabled("off", "org-1"))     // disabled
	assert.True(t, c.IsEnabled("rollout", "anyone")) // 100% rollout
	assert.False(t, c.IsEnabled("missing", "org-1")) // unknown flag

	// config lookups
	v, ok := c.GetConfig("org-1", "THEME")
	assert.True(t, ok)
	assert.Equal(t, "dark", v)
	v, ok = c.GetConfig("org-2", "THEME")
	assert.True(t, ok)
	assert.Equal(t, "light", v)
	_, ok = c.GetConfig("org-1", "MISSING")
	assert.False(t, ok)
}

func TestPoller_ConcurrentReadsDuringSwap(t *testing.T) {
	t.Parallel()
	c := newTestClient()
	build := func() *snapshot {
		return &snapshot{
			flags:   map[string]flag{"on": {id: "1", enabled: true, orgPercentage: 100}},
			configs: map[string]map[string]string{"org-1": {"K": "v"}},
		}
	}
	c.snap.Store(build())

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_ = c.IsEnabled("on", "org-1")
					_, _ = c.GetConfig("org-1", "K")
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			c.snap.Store(build())
		}
	}()
	time.Sleep(50 * time.Millisecond)
	close(stop)
	wg.Wait()
	assert.True(t, c.IsEnabled("on", "org-1"))
}

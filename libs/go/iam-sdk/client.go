package iamsdk

import (
	"context"
	"sync"
	"sync/atomic"

	"connectrpc.com/connect"

	iamv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1"
	"github.com/vtuanjsorg/monorepo/libs/go/buf/iam/v1/iamv1connect"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

// featureFlagLister and orgConfigLister are the narrow seams the poller depends
// on. The generated Connect clients satisfy them; tests inject fakes.
type featureFlagLister interface {
	ListFeatureFlags(context.Context, *connect.Request[iamv1.ListFeatureFlagsRequest]) (*connect.Response[iamv1.ListFeatureFlagsResponse], error)
}

type orgConfigLister interface {
	ListAllOrgConfigs(context.Context, *connect.Request[iamv1.ListAllOrgConfigsRequest]) (*connect.Response[iamv1.ListAllOrgConfigsResponse], error)
}

// Client is a read-only, in-memory-cached IAM feature-flag and org-config
// client. It is safe for concurrent use; reads are lock-free.
type Client struct {
	opts Options

	ff featureFlagLister
	oc orgConfigLister

	snap atomic.Pointer[snapshot]

	mu     sync.Mutex // guards Start/Close lifecycle only
	cancel context.CancelFunc
	done   chan struct{}
}

// New constructs a Client. It performs no network I/O — call Start to load the
// cache and begin polling.
func New(opts Options) (*Client, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}
	opts.applyDefaults()

	interceptors := connect.WithInterceptors(secretKeyInterceptor(opts.SecretKey))
	c := &Client{
		opts: opts,
		ff:   iamv1connect.NewFeatureFlagServiceClient(opts.HTTPClient, opts.BaseURL, interceptors),
		oc:   iamv1connect.NewOrgConfigServiceClient(opts.HTTPClient, opts.BaseURL, interceptors),
	}
	c.snap.Store(emptySnapshot())
	return c, nil
}

// Start performs a synchronous initial load (returning its error) then launches
// the background poller. Calling Start more than once returns an error.
func (c *Client) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		return errs.NewConflictError("IAM_SDK_ALREADY_STARTED", "Start already called", nil)
	}

	snap, err := c.load(ctx)
	if err != nil {
		return errs.NewInternalError("IAM_SDK_INITIAL_LOAD_FAILED", "initial cache load failed", err)
	}
	c.snap.Store(snap)

	// The poller uses its own context (cancelled by Close), not the caller's
	// request-scoped ctx, so it keeps running after Start returns.
	pollCtx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.done = make(chan struct{})
	go c.run(pollCtx)
	return nil
}

// Close stops the poller and waits for it to exit. It is safe to call multiple times.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel == nil {
		return nil
	}
	c.cancel()
	<-c.done
	c.cancel = nil
	c.done = nil
	return nil
}

// IsEnabled reports whether a feature flag is enabled for the given org,
// evaluated locally against the cached snapshot. Unknown flags return false.
func (c *Client) IsEnabled(flagName, orgID string) bool {
	f, ok := c.snap.Load().flags[flagName]
	if !ok {
		return false
	}
	return evalFlag(f, orgID)
}

// GetConfig returns the cached config value for (orgID, key). ok is false when
// the org or key is not present in the cache.
func (c *Client) GetConfig(orgID, key string) (string, bool) {
	m, ok := c.snap.Load().configs[orgID]
	if !ok {
		return "", false
	}
	v, ok := m[key]
	return v, ok
}

// Flag returns a read-only view of a cached flag and whether it exists.
func (c *Client) Flag(name string) (FlagView, bool) {
	f, ok := c.snap.Load().flags[name]
	if !ok {
		return FlagView{}, false
	}
	return FlagView{ID: f.id, Name: name, Enabled: f.enabled, OrgPercentage: f.orgPercentage}, true
}

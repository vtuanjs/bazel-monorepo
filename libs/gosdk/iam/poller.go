package iamsdk

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/vtuanjsorg/monorepo/libs/go/retry"
	iamv1 "github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1"
	shared "github.com/vtuanjsorg/monorepo/libs/gobuf/shared/v1"
)

// run is the background poll loop. On a failed poll it logs and keeps serving
// the previous snapshot (it never wipes the cache); it exits when ctx is
// cancelled by Close.
func (c *Client) run(ctx context.Context) {
	defer close(c.done)
	ticker := time.NewTicker(c.opts.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			snap, err := c.load(ctx)
			if err != nil {
				c.opts.Logger.Error("iam-sdk: poll failed, serving stale cache", "error", err)
				continue
			}
			c.snap.Store(snap)
		}
	}
}

// load fetches all flags and configs and builds a fresh snapshot. Transient
// failures are retried with backoff before the whole load is reported as failed,
// so a partial fetch never replaces a good snapshot.
func (c *Client) load(ctx context.Context) (*snapshot, error) {
	var (
		flags   map[string]flag
		configs map[string]map[string]string
	)
	err := retry.Do(3, 200*time.Millisecond, func() error {
		f, err := c.loadFlags(ctx)
		if err != nil {
			return err
		}
		cfg, err := c.loadConfigs(ctx)
		if err != nil {
			return err
		}
		flags, configs = f, cfg
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &snapshot{flags: flags, configs: configs}, nil
}

func (c *Client) loadFlags(ctx context.Context) (map[string]flag, error) {
	out := map[string]flag{}
	limit := int32(c.opts.PageSize)
	for skip := int32(0); ; {
		resp, err := c.ff.ListFeatureFlags(ctx, connect.NewRequest(&iamv1.ListFeatureFlagsRequest{
			Pagination: &shared.PaginationRequest{Skip: skip, Limit: limit},
		}))
		if err != nil {
			return nil, err
		}
		msgs := resp.Msg.GetFeatureFlags()
		for _, m := range msgs {
			f := flag{id: m.GetId(), enabled: m.GetEnabled(), orgPercentage: m.GetOrgPercentage()}
			if ids := m.GetOrgIds(); len(ids) > 0 {
				f.orgIDs = make(map[string]struct{}, len(ids))
				for _, id := range ids {
					f.orgIDs[id] = struct{}{}
				}
			}
			out[m.GetName()] = f
		}
		skip += int32(len(msgs))
		if len(msgs) < int(limit) {
			return out, nil
		}
		if p := resp.Msg.GetPagination(); p != nil && p.GetTotal() > 0 && skip >= p.GetTotal() {
			return out, nil
		}
	}
}

func (c *Client) loadConfigs(ctx context.Context) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	limit := int32(c.opts.PageSize)
	for skip := int32(0); ; {
		resp, err := c.oc.ListAllOrgConfigs(ctx, connect.NewRequest(&iamv1.ListAllOrgConfigsRequest{
			Pagination: &shared.PaginationRequest{Skip: skip, Limit: limit},
		}))
		if err != nil {
			return nil, err
		}
		entries := resp.Msg.GetConfigs()
		for _, e := range entries {
			m := out[e.GetOrgId()]
			if m == nil {
				m = map[string]string{}
				out[e.GetOrgId()] = m
			}
			m[e.GetKeyId()] = e.GetValue()
		}
		skip += int32(len(entries))
		if len(entries) < int(limit) {
			return out, nil
		}
		if p := resp.Msg.GetPagination(); p != nil && p.GetTotal() > 0 && skip >= p.GetTotal() {
			return out, nil
		}
	}
}

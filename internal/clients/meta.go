package clients

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"sync"
	"time"

	"github.com/bytebase/terraform-provider-bytebase/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	tfsdk "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/pkg/errors"
	"golang.org/x/sync/singleflight"
)

// metaTTL limits for how long a Bytebase client is reused. Clients renew their
// access tokens, but they cache workspace information.
const metaTTL = time.Hour

type configureFn func(ctx context.Context, cfg map[string]any) (any, error)

// configureProvider returns the metadata the Terraform provider passes to its
// resources, which is an authenticated Bytebase client.
func configureProvider(ctx context.Context, cfg map[string]any) (any, error) {
	p := provider.NewProvider()
	diags := p.Configure(context.WithoutCancel(ctx), tfsdk.NewResourceConfigRaw(cfg))
	for _, d := range diags {
		if d.Severity != diag.Error {
			continue
		}
		if d.Detail != "" {
			return nil, errors.Errorf("%s: %s", d.Summary, d.Detail)
		}
		return nil, errors.New(d.Summary)
	}
	return p.Meta(), nil
}

// metaCache reuses Bytebase clients, because creating one involves a login.
type metaCache struct {
	configure configureFn
	now       func() time.Time

	group   singleflight.Group
	mu      sync.Mutex
	entries map[string]metaEntry
}

type metaEntry struct {
	meta    any
	expires time.Time
}

func newMetaCache(fn configureFn) *metaCache {
	return &metaCache{configure: fn, now: time.Now, entries: map[string]metaEntry{}}
}

func (c *metaCache) get(ctx context.Context, cfg map[string]any) (any, error) {
	b, err := json.Marshal(cfg)
	if err != nil {
		return nil, errors.New("cannot compute the cache key of the provider configuration")
	}
	sum := sha256.Sum256(b)
	key := string(sum[:])

	if meta, ok := c.load(key); ok {
		return meta, nil
	}
	meta, err, _ := c.group.Do(key, func() (any, error) {
		if meta, ok := c.load(key); ok {
			return meta, nil
		}
		meta, err := c.configure(ctx, cfg)
		if err != nil {
			return nil, err
		}
		c.store(key, meta)
		return meta, nil
	})
	return meta, err
}

func (c *metaCache) load(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || !c.now().Before(e.expires) {
		return nil, false
	}
	return e.meta, true
}

func (c *metaCache) store(key string, meta any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for k, e := range c.entries {
		if !now.Before(e.expires) {
			delete(c.entries, k)
		}
	}
	c.entries[key] = metaEntry{meta: meta, expires: now.Add(metaTTL)}
}

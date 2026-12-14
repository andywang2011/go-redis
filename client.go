package redis

import (
	"context"
	"fmt"
	"sync"

	goredislib "github.com/redis/go-redis/v9"
)

type client struct {
	goredislib.UniversalClient
	raw   *goredislib.Client // nil in cluster mode
	retry *retryManager

	closeOnce sync.Once
	closeErr  error
}

var _ Client = (*client)(nil)

func newClientWithConfig(ctx context.Context, cfg Config) (Client, error) { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if ctx == nil {
		ctx = context.Background()
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	uni, raw, err := connectClient(cfg)
	if err != nil {
		return nil, err
	}
	rm := newRetryManager(cfg.RetryConfig)
	if err := rm.execute(ctx, func(ctx context.Context) error {
		return pingRedis(ctx, uni)
	}); err != nil {
		_ = uni.Close()
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &client{UniversalClient: uni, raw: raw, retry: rm}, nil
}

// NewClient creates a client and pings Redis with startup retry.
// The context bounds the startup Ping retry loop.
func NewClient(ctx context.Context, cfg Config) (Client, error) {
	return newClientWithConfig(ctx, cfg)
}

// PingWithRetry pings Redis with exponential-backoff retry.
func (c *client) PingWithRetry(ctx context.Context) error {
	if c == nil || c.UniversalClient == nil {
		return ErrNotInitialized
	}
	return c.retry.execute(ctx, func(ctx context.Context) error {
		return pingRedis(ctx, c.UniversalClient)
	})
}

// Close closes the client; safe to call multiple times.
func (c *client) Close() error {
	if c == nil || c.UniversalClient == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		c.closeErr = c.UniversalClient.Close()
	})
	return c.closeErr
}

// Redis returns the underlying *goredislib.Client for standalone/sentinel (nil for cluster).
func (c *client) Redis() *goredislib.Client {
	if c == nil {
		return nil
	}
	return c.raw
}

// Universal returns the underlying go-redis client in every mode (standalone,
// Sentinel and Cluster). Prefer it over Redis when the mode is not fixed.
func (c *client) Universal() goredislib.UniversalClient {
	if c == nil {
		return nil
	}
	return c.UniversalClient
}

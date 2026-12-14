package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func Test_applySingleOptions(t *testing.T) {
	cfg := Config{
		Address:     "127.0.0.1:6379",
		DialTimeout: 2 * time.Second,
		MaxRetries:  3,
	}
	_ = cfg.Validate()
	o := applySingleOptions(cfg, nil)
	if o.Addr != cfg.Address || o.DialTimeout != 2*time.Second || o.MaxRetries != 3 {
		t.Fatal(o)
	}
}

func Test_applyClusterOptions(t *testing.T) {
	cfg := Config{ClusterAddrs: []string{"a:7000", "b:7000"}}
	_ = cfg.Validate()
	o := applyClusterOptions(cfg, nil)
	if len(o.Addrs) != 2 {
		t.Fatal(o.Addrs)
	}
}

func TestStandalone_PassesACLUsername(t *testing.T) {
	s := miniredis.RunT(t)
	s.RequireUserAuth("app", "secret")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cfg := Config{Address: s.Addr(), Username: "app", Password: "secret", AllowInsecure: true}
	cfg.RetryConfig = RetryConfig{MaxAttempts: 1}
	c, err := NewClient(ctx, cfg)
	if err != nil {
		t.Fatalf("NewClient with ACL user failed: %v", err)
	}
	defer c.Close()
	if got := c.Redis().Options().Username; got != "app" {
		t.Fatalf("Username = %q, want app", got)
	}
}

func TestStandalone_DoesNotForceRESP2(t *testing.T) {
	s := miniredis.RunT(t)
	cfg := Config{Address: s.Addr()}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.Protocol != 0 {
		t.Fatalf("Validate rewrote Protocol to %d, want 0 (driver default)", cfg.Protocol)
	}
	if got := ConfigDefault().Protocol; got != 0 {
		t.Fatalf("ConfigDefault().Protocol = %d, want 0 (driver default)", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := NewClient(ctx, Config{Address: s.Addr()})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if got := c.Redis().Options().Protocol; got != 3 {
		t.Fatalf("effective Protocol = %d, want driver default 3", got)
	}
}

func TestStandalone_ExplicitProtocolIsHonored(t *testing.T) {
	s := miniredis.RunT(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := NewClient(ctx, Config{Address: s.Addr(), Protocol: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if got := c.Redis().Options().Protocol; got != 2 {
		t.Fatalf("explicit Protocol 2 became %d", got)
	}
}

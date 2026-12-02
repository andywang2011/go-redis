package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func TestS055_Standalone_PassesACLUsername(t *testing.T) {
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

func TestS055_Standalone_DoesNotForceRESP2(t *testing.T) {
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

func TestS055_Standalone_ExplicitProtocolIsHonored(t *testing.T) {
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

func TestS055_Validate_PasswordWithoutTLS(t *testing.T) {
	cfg := Config{Address: "127.0.0.1:6379", Password: "secret"}
	err := cfg.Validate()
	if err == nil || !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("Validate = %v, want ErrInvalidConfig for password without TLS", err)
	}

	cfg = Config{Address: "127.0.0.1:6379", Password: "secret", AllowInsecure: true}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("explicit AllowInsecure rejected: %v", err)
	}

	cfg = Config{Address: "127.0.0.1:6379", Password: "secret", CA: testCAPEM}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("password with TLS rejected: %v", err)
	}

	cfg = Config{Address: "127.0.0.1:6379"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("no password, no TLS rejected: %v", err)
	}
}

func TestS055_Validate_PasswordWithoutTLS_AllModes(t *testing.T) {
	for name, cfg := range map[string]Config{
		"sentinel": {MasterName: "m", SentinelAddrs: []string{"s:26379"}, Password: "secret"},
		"cluster":  {ClusterAddrs: []string{"c:6379"}, Password: "secret"},
	} {
		if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: Validate = %v, want ErrInvalidConfig", name, err)
		}
	}
}

package redis

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestTLSFlagUsesSystemRootsAndServerName(t *testing.T) {
	c := Config{Address: "cache.example:6380", Password: "pw", TLS: true, TLSServerName: "cache.example"}
	if err := c.Validate(); err != nil {
		t.Fatalf("a password over TLS with system roots must validate: %v", err)
	}
	tc, err := c.BuildTLS()
	if err != nil || tc == nil || tc.RootCAs != nil || tc.ServerName != "cache.example" {
		t.Fatalf("tls=%+v err=%v", tc, err)
	}
	plain := Config{Address: "cache.example:6379", Password: "pw"}
	if plain.Validate() == nil {
		t.Fatal("a password without TLS must still be refused")
	}
	if tc, _ := (Config{Address: "a:1"}).BuildTLS(); tc != nil {
		t.Fatal("no TLS settings must stay plaintext")
	}
}

func TestMaxRetriesCanBeDisabledAndMinIdleIsClamped(t *testing.T) {
	c := Config{Address: "a:1", MaxRetries: -1, PoolSize: 4}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.MaxRetries != -1 {
		t.Fatalf("MaxRetries = %d, want -1 (go-redis: disabled)", c.MaxRetries)
	}
	if c.MinIdleConns != 4 {
		t.Fatalf("MinIdleConns = %d, want it clamped to PoolSize 4", c.MinIdleConns)
	}
	d := Config{Address: "a:1"}
	_ = d.Validate()
	if d.MaxRetries != defaultMaxRetries {
		t.Fatalf("zero must still mean the default, got %d", d.MaxRetries)
	}
}

func TestConfigNeverPrintsPasswordInAnyLogFormat(t *testing.T) {
	c := Config{Address: "a:1", Password: "pw-secret", SentinelPassword: "sp-secret", Key: "KEY-PEM", AllowInsecure: true}
	var text, js strings.Builder
	slog.New(slog.NewTextHandler(&text, nil)).Info("c", "config", c)
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	for _, out := range []string{fmt.Sprintf("%v %+v %#v", c, c, c), text.String(), js.String()} {
		for _, s := range []string{"pw-secret", "sp-secret", "KEY-PEM"} {
			if strings.Contains(out, s) {
				t.Fatalf("%q leaked: %s", s, out)
			}
		}
	}
}

package redis

import (
	"errors"
	"testing"
)

// S-055: the Sentinel password is a credential too.
func TestS055_Validate_SentinelPasswordWithoutTLS(t *testing.T) {
	cfg := Config{MasterName: "m", SentinelAddrs: []string{"127.0.0.1:26379"}, SentinelPassword: "secret"}
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("Validate = %v, want ErrInvalidConfig", err)
	}
	cfg.AllowInsecure = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("explicit AllowInsecure rejected: %v", err)
	}
}

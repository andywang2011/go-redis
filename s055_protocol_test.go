package redis

import "testing"

// S-055: Protocol applies to every deployment mode, not only standalone.
func TestS055_ProtocolReachesSentinelAndCluster(t *testing.T) {
	cfg := Config{Protocol: 2}
	if got := applyFailoverOptions(cfg, nil).Protocol; got != 2 {
		t.Fatalf("sentinel Protocol = %d", got)
	}
	if got := applyClusterOptions(cfg, nil).Protocol; got != 2 {
		t.Fatalf("cluster Protocol = %d", got)
	}
}

package redis

import (
	"errors"
	"testing"
	"time"
)

func TestConfig_Validate_standalone(t *testing.T) {
	cfg := Config{Address: "127.0.0.1:6379"}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.PoolSize != defaultPoolSize {
		t.Fatalf("PoolSize=%d", cfg.PoolSize)
	}
	if cfg.DialTimeout != defaultIOTimeout || cfg.ReadTimeout != defaultIOTimeout || cfg.WriteTimeout != defaultIOTimeout {
		t.Fatalf("timeouts dial=%v read=%v write=%v", cfg.DialTimeout, cfg.ReadTimeout, cfg.WriteTimeout)
	}
}

func TestConfig_Validate_errors(t *testing.T) {
	cfgEmpty := Config{}
	if err := cfgEmpty.Validate(); err == nil {
		t.Fatal("expected error")
	}
	cfg := Config{MasterName: "m"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected sentinel error")
	}
	cfg2 := Config{Address: "a", ClusterAddrs: []string{"c"}}
	if err := cfg2.Validate(); err == nil {
		t.Fatal("expected exclusive mode error")
	}
}

func TestConfig_Validate_cluster(t *testing.T) {
	cfg := Config{ClusterAddrs: []string{"127.0.0.1:7000"}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestConfig_Validate_sentinel(t *testing.T) {
	cfg := Config{MasterName: "m", SentinelAddrs: []string{"127.0.0.1:26379"}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestConfig_BuildTLS_Empty(t *testing.T) {
	tlsCfg, err := (Config{}).BuildTLS()
	if err != nil || tlsCfg != nil {
		t.Fatal(tlsCfg, err)
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	c := DefaultRetryConfig()
	if c.MaxAttempts != 3 {
		t.Fatal(c)
	}
}

func TestConfigDefault(t *testing.T) {
	c := ConfigDefault()
	if c.PoolSize != defaultPoolSize {
		t.Fatal(c.PoolSize)
	}
}

func TestConfig_Validate_retry(t *testing.T) {
	cfg := Config{
		Address: "127.0.0.1:6379",
		RetryConfig: RetryConfig{
			MaxAttempts: 2, InitialDelay: time.Millisecond, MaxDelay: time.Second, Multiplier: 2,
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func Test_clientMode(t *testing.T) {
	if clientMode(Config{ClusterAddrs: []string{"a"}}) != "cluster" {
		t.Fatal()
	}
	if clientMode(Config{MasterName: "m"}) != "sentinel" {
		t.Fatal()
	}
	if clientMode(Config{Address: "a"}) != "standalone" {
		t.Fatal()
	}
}

const testCAPEM = `-----BEGIN CERTIFICATE-----
MIIBhTCCASugAwIBAgIQIRi6zePL6mKjOipn+dNuaTAKBggqhkjOPQQDAjASMRAw
DgYDVQQKEwdBY21lIENvMB4XDTE3MTAyMDE5NDMwNloXDTE4MTAyMDE5NDMwNlow
EjEQMA4GA1UEChMHQWNtZSBDbzBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABD0d
7VNhbWvZLWPuj/RtHFjvtJBEwOkhbN/BnnE8rnZR8+sbwnc/KhCk3FhnpHZnQz7B
5aETbbIgmuvewdjvSBSjYzBhMA4GA1UdDwEB/wQEAwICpDATBgNVHSUEDDAKBggr
BgEFBQcDATAPBgNVHRMBAf8EBTADAQH/MCkGA1UdEQQiMCCCDmxvY2FsaG9zdDo1
NDUzgg4xMjcuMC4wLjE6NTQ1MzAKBggqhkjOPQQDAgNIADBFAiEA2zpJEPQyz6/l
Wf86aX6PepsntZv2GYlA5UpabfT2EZICICpJ5h/iI+i341gBmLiAFQOyTDT+/wQc
6MF9+Yw1Yy0t
-----END CERTIFICATE-----`

func TestConfig_BuildTLS_CAOnly(t *testing.T) {
	tlsCfg, err := (Config{CA: testCAPEM}).BuildTLS()
	if err != nil {
		t.Fatal(err)
	}
	if tlsCfg == nil || tlsCfg.RootCAs == nil || len(tlsCfg.Certificates) != 0 {
		t.Fatalf("unexpected tls config: %+v", tlsCfg)
	}
}

func TestConfig_BuildTLS_badCA(t *testing.T) {
	if _, err := (Config{CA: "bad"}).BuildTLS(); err == nil {
		t.Fatal("expected error")
	}
}

func TestConfig_BuildTLS_certKeyMismatch(t *testing.T) {
	if _, err := (Config{Cert: "x"}).BuildTLS(); err == nil {
		t.Fatal("expected error for cert without key")
	}
	if _, err := (Config{Key: "x", CA: testCAPEM}).BuildTLS(); err == nil {
		t.Fatal("expected error for key without cert")
	}
}

func TestConfig_BuildTLS_badKeyPair(t *testing.T) {
	if _, err := (Config{Cert: "bad", Key: "bad"}).BuildTLS(); err == nil {
		t.Fatal("expected error")
	}
}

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

func TestValidate_PasswordWithoutTLS(t *testing.T) {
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

func TestValidate_PasswordWithoutTLS_AllModes(t *testing.T) {
	for name, cfg := range map[string]Config{
		"sentinel": {MasterName: "m", SentinelAddrs: []string{"s:26379"}, Password: "secret"},
		"cluster":  {ClusterAddrs: []string{"c:6379"}, Password: "secret"},
	} {
		if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: Validate = %v, want ErrInvalidConfig", name, err)
		}
	}
}

func TestValidate_RejectsIgnoredOrUnsupportedSettings(t *testing.T) {
	for name, c := range map[string]Config{
		"sentinel addrs without master": {Address: "a:6379", SentinelAddrs: []string{"s:26379"}},
		"db with cluster":               {ClusterAddrs: []string{"a:1"}, DB: 1},
		"negative db":                   {Address: "a:6379", DB: -1},
	} {
		c.AllowInsecure = true
		if err := c.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

package redis

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"time"
)

const (
	defaultPoolSize     = 50
	defaultMinIdleConns = 10
	defaultMaxRetries   = 2
	defaultIOTimeout    = 3 * time.Second
)

// Config holds Redis connection settings for standalone, Sentinel, or Cluster.
type Config struct {
	// TLS turns TLS on with the system root CAs, for managed Redis services
	// whose certificates are publicly trusted. Setting CA, Cert or Key also
	// turns TLS on.
	TLS bool
	// TLSServerName overrides the name the server certificate is verified
	// against. Sentinel hands out the master's IP address, which would never
	// match a hostname certificate; set this to the certificate's name.
	TLSServerName string

	// Address is host:port for standalone mode.
	Address string
	// ClusterAddrs lists broker addresses for cluster mode.
	ClusterAddrs []string
	// Password is the Redis AUTH password.
	Password string
	// DB is the logical database index (standalone only).
	DB int
	// PoolSize is the connection pool size (default 50).
	PoolSize int
	// MinIdleConns is the minimum idle connections (default 10).
	MinIdleConns int
	// Cert is the client certificate PEM for TLS.
	Cert string
	// Key is the client private key PEM for TLS.
	Key string
	// CA is the root CA PEM for TLS.
	CA string
	// MasterName is the Sentinel master name for failover mode.
	MasterName string
	// SentinelAddrs lists Sentinel host:port addresses.
	SentinelAddrs []string
	// Username is the Redis ACL username (Redis 6+).
	Username string
	// SentinelUsername is the Sentinel ACL username.
	SentinelUsername string
	// SentinelPassword is the Sentinel AUTH password.
	SentinelPassword string
	// DialTimeout bounds initial dial time.
	DialTimeout time.Duration
	// ReadTimeout bounds read operations.
	ReadTimeout time.Duration
	// WriteTimeout bounds write operations.
	WriteTimeout time.Duration
	// PoolTimeout bounds waiting for a pool connection.
	PoolTimeout time.Duration
	// ConnMaxIdleTime closes idle connections after this duration.
	ConnMaxIdleTime time.Duration
	// ConnMaxLifetime is the maximum connection lifetime.
	ConnMaxLifetime time.Duration
	// MaxRetries is the per-command retry count in go-redis.
	MaxRetries int
	// Protocol is the RESP protocol version. Zero leaves the go-redis driver default (3).
	Protocol int
	// RetryConfig controls startup Ping retry.
	RetryConfig RetryConfig
	// AllowInsecure permits a non-empty Password or SentinelPassword to be sent without TLS. Leave false in production.
	AllowInsecure bool
}

// RetryConfig controls exponential-backoff retry during startup Ping and PingWithRetry.
type RetryConfig struct {
	// MaxAttempts is the total number of attempts (including the first).
	MaxAttempts int
	// InitialDelay is the first backoff pause.
	InitialDelay time.Duration
	// MaxDelay caps exponential backoff.
	MaxDelay time.Duration
	// Multiplier scales delay after each failed attempt.
	Multiplier float64
}

// ConfigDefault returns production-oriented defaults (Address or Sentinel/Cluster must still be set).
func ConfigDefault() Config {
	return Config{
		PoolSize:     defaultPoolSize,
		MinIdleConns: defaultMinIdleConns,
		MaxRetries:   defaultMaxRetries,
		RetryConfig:  DefaultRetryConfig(),
	}
}

// DefaultRetryConfig returns startup retry defaults.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	}
}

// Validate checks config and applies defaults without connecting.
func (c *Config) Validate() error {
	modes := 0
	if c.Address != "" {
		modes++
	}
	if c.MasterName != "" {
		modes++
	}
	if len(c.ClusterAddrs) > 0 {
		modes++
	}
	if modes == 0 {
		return fmt.Errorf("%w: address, sentinel (master_name), or cluster_addrs is required", ErrInvalidConfig)
	}
	if modes > 1 {
		return fmt.Errorf("%w: only one of address, sentinel, or cluster_addrs may be set", ErrInvalidConfig)
	}
	if c.MasterName != "" && len(c.SentinelAddrs) == 0 {
		return fmt.Errorf("%w: sentineladdrs required for failover", ErrInvalidConfig)
	}
	if c.MasterName == "" && len(c.SentinelAddrs) > 0 {
		return fmt.Errorf("%w: sentinel addresses without master_name would be ignored", ErrInvalidConfig)
	}
	if len(c.ClusterAddrs) > 0 && c.DB != 0 {
		return fmt.Errorf("%w: db is not supported in cluster mode", ErrInvalidConfig)
	}
	if c.DB < 0 {
		return fmt.Errorf("%w: db must not be negative", ErrInvalidConfig)
	}
	if (c.Password != "" || c.SentinelPassword != "") && !c.AllowInsecure {
		tlsCfg, err := c.BuildTLS()
		if err != nil {
			return err
		}
		if tlsCfg == nil {
			return fmt.Errorf("%w: password is set but TLS is not configured (set ca/cert/key, or AllowInsecure to send it in plaintext)", ErrInvalidConfig)
		}
	}
	if c.PoolSize <= 0 {
		c.PoolSize = defaultPoolSize
	}
	if c.MinIdleConns <= 0 {
		c.MinIdleConns = defaultMinIdleConns
	}
	if c.MinIdleConns > c.PoolSize {
		c.MinIdleConns = c.PoolSize // more idle than pooled connections cannot exist
	}
	if c.MaxRetries == 0 {
		c.MaxRetries = defaultMaxRetries // a negative value is passed through and disables retries
	}
	normalizeRetry(&c.RetryConfig)
	if c.DialTimeout <= 0 {
		c.DialTimeout = defaultIOTimeout
	}
	if c.ReadTimeout <= 0 {
		c.ReadTimeout = defaultIOTimeout
	}
	if c.WriteTimeout <= 0 {
		c.WriteTimeout = defaultIOTimeout
	}
	return nil
}

// BuildTLS builds a TLS config from CA, Cert, and Key.
//
// It returns (nil, nil) when none of CA, Cert, or Key is set.
// CA alone enables server verification against the given root CAs.
// Cert and Key must be set together (mutual TLS); CA is optional in that case
// and, when empty, the system root pool is used.
func (c Config) BuildTLS() (*tls.Config, error) {
	if !c.TLS && c.Cert == "" && c.Key == "" && c.CA == "" {
		return nil, nil
	}
	if (c.Cert == "") != (c.Key == "") {
		return nil, fmt.Errorf("%w: cert and key must be set together", ErrInvalidConfig)
	}
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: c.TLSServerName}
	if c.CA != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(c.CA)) {
			return nil, fmt.Errorf("%w: failed to parse ca", ErrInvalidConfig)
		}
		tlsCfg.RootCAs = pool
	}
	if c.Cert != "" {
		certificate, err := tls.X509KeyPair([]byte(c.Cert), []byte(c.Key))
		if err != nil {
			return nil, err
		}
		tlsCfg.Certificates = []tls.Certificate{certificate}
	}
	return tlsCfg, nil
}

func clientMode(cfg Config) string {
	if len(cfg.ClusterAddrs) > 0 {
		return "cluster"
	}
	if cfg.MasterName != "" {
		return "sentinel"
	}
	return "standalone"
}

const redactedValue = "***"

// maskSecret returns "" for an empty secret and "***" otherwise.
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	return redactedValue
}

// String formats the config for logs with secrets masked.
func (c Config) String() string {
	type plain Config // drops methods so Sprintf does not recurse
	p := plain(c)
	p.Password = maskSecret(p.Password)
	p.SentinelPassword = maskSecret(p.SentinelPassword)
	p.Key = maskSecret(p.Key)
	return fmt.Sprintf("redis.Config%+v", p)
}

// GoString makes %#v safe as well.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer so structured loggers, JSON handlers
// included, never print the password.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

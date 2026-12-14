package redis

import (
	"crypto/tls"

	goredislib "github.com/redis/go-redis/v9"
)

func applySingleOptions(cfg Config, tlsConfig *tls.Config) *goredislib.Options {
	o := &goredislib.Options{
		Addr:                  cfg.Address,
		Username:              cfg.Username,
		Password:              cfg.Password,
		DB:                    cfg.DB,
		TLSConfig:             tlsConfig,
		PoolSize:              cfg.PoolSize,
		MinIdleConns:          cfg.MinIdleConns,
		MaxRetries:            cfg.MaxRetries,
		Protocol:              cfg.Protocol,
		DialTimeout:           cfg.DialTimeout,
		ReadTimeout:           cfg.ReadTimeout,
		WriteTimeout:          cfg.WriteTimeout,
		PoolTimeout:           cfg.PoolTimeout,
		ConnMaxIdleTime:       cfg.ConnMaxIdleTime,
		ConnMaxLifetime:       cfg.ConnMaxLifetime,
		ContextTimeoutEnabled: true,
	}
	return o
}

func applyFailoverOptions(cfg Config, tlsConfig *tls.Config) *goredislib.FailoverOptions {
	return &goredislib.FailoverOptions{
		MasterName:            cfg.MasterName,
		Username:              cfg.Username,
		Password:              cfg.Password,
		DB:                    cfg.DB,
		SentinelAddrs:         cfg.SentinelAddrs,
		SentinelUsername:      cfg.SentinelUsername,
		SentinelPassword:      cfg.SentinelPassword,
		TLSConfig:             tlsConfig,
		PoolSize:              cfg.PoolSize,
		MinIdleConns:          cfg.MinIdleConns,
		MaxRetries:            cfg.MaxRetries,
		Protocol:              cfg.Protocol,
		DialTimeout:           cfg.DialTimeout,
		ReadTimeout:           cfg.ReadTimeout,
		WriteTimeout:          cfg.WriteTimeout,
		PoolTimeout:           cfg.PoolTimeout,
		ConnMaxIdleTime:       cfg.ConnMaxIdleTime,
		ConnMaxLifetime:       cfg.ConnMaxLifetime,
		ContextTimeoutEnabled: true,
	}
}

func applyClusterOptions(cfg Config, tlsConfig *tls.Config) *goredislib.ClusterOptions {
	return &goredislib.ClusterOptions{
		Addrs:                 cfg.ClusterAddrs,
		Username:              cfg.Username,
		Password:              cfg.Password,
		TLSConfig:             tlsConfig,
		PoolSize:              cfg.PoolSize,
		MinIdleConns:          cfg.MinIdleConns,
		MaxRetries:            cfg.MaxRetries,
		Protocol:              cfg.Protocol,
		DialTimeout:           cfg.DialTimeout,
		ReadTimeout:           cfg.ReadTimeout,
		WriteTimeout:          cfg.WriteTimeout,
		PoolTimeout:           cfg.PoolTimeout,
		ConnMaxIdleTime:       cfg.ConnMaxIdleTime,
		ConnMaxLifetime:       cfg.ConnMaxLifetime,
		ContextTimeoutEnabled: true,
	}
}

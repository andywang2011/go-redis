# go-redis

Thin, testable Redis client wrapper (package `redis`).

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-redis.svg)](https://pkg.go.dev/github.com/andywang2011/go-redis)
[![test](https://github.com/andywang2011/go-redis/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-redis/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-redis@latest
```

## Quick start

```go
// One client per process, shared across goroutines: the pool is thread-safe.
// NewClient pings with exponential-backoff retry, so a Redis that is still
// starting up does not fail the boot.
cli, err := redis.NewClient(ctx, redis.Config{
	Address:  "redis.internal:6379",
	Password: os.Getenv("REDIS_PASSWORD"),
	TLS:      true, // required whenever a password is set
	DB:       0,
})
if err != nil {
	return err
}
defer cli.Close()

// Client embeds go-redis/v9's Cmdable, so every command is available directly.
if err := cli.Set(ctx, "session:"+id, token, 30*time.Minute).Err(); err != nil {
	return err
}
token, err := cli.Get(ctx, "session:"+id).Result()
if errors.Is(err, goredis.Nil) {
	return ErrSessionExpired
}
```

For Sentinel set `MasterName` and `SentinelAddrs`; for Cluster set `ClusterAddrs`.
In unit tests point `Address` at a [miniredis](https://github.com/alicebob/miniredis)
instance — see `example_test.go`.

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-redis#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.2] - 2026-12-16

### Documentation

- The README Quick start now shows a real client against a real address instead of opening with a miniredis test harness; the miniredis setup is still in `example_test.go`, where it belongs.
- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.

## [0.5.1] - 2026-12-15

### Changed

- `github.com/redis/go-redis/v9` v9.23.0 → v9.24.1 (tests: `alicebob/miniredis/v2` v2.41.0).

## [0.5.0] - 2026-12-14

### Removed

- `NewClientWithRetry`: it was an exact alias of `NewClient` (the startup ping always retries). Use `NewClient`. **Breaking.**

### Added

- `Client.Universal()` returns the underlying `redis.UniversalClient` in every mode. `Client.Redis()` is nil in Cluster mode (there is no single-node client there); its doc now says so.

### Fixed

- Context deadlines and cancellation now reach the connection (`ContextTimeoutEnabled`): before, a cancelled or timed-out request context did not interrupt a command already waiting on the server, so a blocking command (`BLPOP`, `XREAD BLOCK`) or a stalled node could hold the goroutine until `ReadTimeout`, or forever when it had none. **Behaviour change.**
- `Validate` rejects settings that were silently ignored: `SentinelAddrs` without `MasterName`, `DB` in Cluster mode, a negative `DB`.

### Internal

- One `UniversalClient` field replaces the three references (`Cmdable`, `close`, `raw`-as-closer) the client kept to the same object; the `redisCloser` interface is gone. Retry normalization in `Validate` is a single call.
- Test files renamed after the source they cover (`main_test.go`, `config_apply_protocol_test.go`, ...).

### Security

- `Config.LogValue` (`slog.LogValuer`): structured loggers, the JSON handler included, no longer print `Password`, `SentinelPassword` and `Key`. Before, only `fmt` verbs were masked.

### Added

- `Config.TLS` enables TLS with the system root CAs, and `Config.TLSServerName` overrides the verified name. Managed Redis services (ElastiCache, Azure Cache, Memorystore) use publicly trusted certificates, which until now could not be used without supplying a `CA`; Sentinel returns the master as an IP address, which fails hostname verification without a `TLSServerName`. A password over `TLS: true` passes `Validate`.

### Fixed

- `MaxRetries: -1` is passed through to go-redis and disables retries; it used to be overwritten with the default 2. Zero still means the default.
- `MinIdleConns` is clamped to `PoolSize`; the default of 10 exceeded a small pool.

### Internal

- `config_redact.go` merged into `config.go`.

## [0.4.1] - 2026-12-12

## [0.4.0] - 2026-12-12

### Security

- `Config` implements `String` / `GoString`; `Password`, `SentinelPassword` and the client `Key` are masked.

### Removed

- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/` modules (they used `replace => ../..` and a placeholder `v0.0.0`); the scenarios now live in compile-checked `Example*` functions.

### Changed

- `go` directive raised to 1.27.5.
- Tests renamed from opaque ids (`s055_*`) to descriptive names; added `ExampleNewClient_sentinel`.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.3.0] - 2026-12-11

### Security

- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).
- S-055: `SentinelPassword` without TLS is rejected like `Password` (**behavior change**; `AllowInsecure` opts in).
- S-055: `Config.Protocol` now also applies to Sentinel and Cluster.
- S-055: standalone mode now passes `Config.Username` (Redis ACL user) to the driver, like Sentinel and Cluster.
- S-055: `Config.Protocol` is no longer rewritten to 2; zero leaves the go-redis driver default (RESP3), the same as
  Sentinel/Cluster (**behavior change**; set `Protocol: 2` explicitly to keep RESP2 on standalone).
- S-055: `Validate` fails with `ErrInvalidConfig` when `Password` is set but no TLS material (`CA`/`Cert`/`Key`) is
  configured. New `Config.AllowInsecure` opts in to plaintext AUTH (**behavior change**).

## [0.2.2] - 2026-11-30

### Changed

- `Config.Validate` applies conservative 3s defaults for `DialTimeout` / `ReadTimeout` / `WriteTimeout` when unset (0).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

### Changed

- **Breaking:** package renamed `goredis` -> `redis`; upstream is imported as `goredislib`.
- **Breaking:** `NewClient` and `NewClientWithRetry` now take a `context.Context` for the startup Ping retry.
- `Close` is idempotent via `sync.Once`; `BuildTLS` supports CA-only TLS and rejects cert without key.
- Retry helper uses `math/rand/v2` and a stoppable timer instead of `time.After`.
- Retry helper returns `ctx.Err()` when ctx is cancelled during an attempt and tolerates a nil ctx.

## [0.1.0] - 2026-11-07

### Added

- Standalone, Sentinel, and Cluster clients with startup Ping retry and pool defaults.

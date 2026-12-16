# go-redis AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-redis`: a wrapper over `go-redis/v9` (**the package is named `redis`**) whose `Client` embeds `Cmdable`.
- Depends on no other go-*. Consumers: every demo-* (sessions, captcha, rate limiting, caching) — required infrastructure.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `NewClient(ctx, cfg Config) (Client, error)` | Standalone, Sentinel or Cluster; startup `Ping` with exponential-backoff retry |
| `Client.Universal()` / `Client.Redis()` | `Universal()` works in any mode; `Redis()` returns nil in Cluster mode |
| The `Client` interface (`client_iface.go`) | Embeds `Cmdable`, which makes mocking and miniredis unit tests easy |

Convention: **miniredis** is the recommended way for callers to unit test. It complements the narrow-port stub pattern used in the demo repositories — the library layer offers the full `Cmdable`, and the business layer narrows the interface.

## Design constraints (doc.go is the source of truth)

- The caller injects `Config`, which carries the pool and retry parameters. No viper, no environment reads, no `log.Fatal`, no package-level singletons.
- Secure defaults: TLS first — `TLS: true` uses the system roots, or configure `CA` / `Cert` / `Key`. Setting a password requires TLS unless `AllowInsecure` is set. The password never reaches a log or an error, because `String`, `GoString` and `LogValue` redact it.

## Rules for changing this library

- A change to the `Client` interface's method set affects every Redis call site in demo, so grep first; a breaking change takes CHANGELOG plus a major version.
- A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- The README has exactly four sections (Install / Quick start / Examples / License). The Quick start shows how an application actually calls the library and must contain no test scaffolding (no `httptest`, no fake server, no recorder); `example_test.go` carries the compiled proof, and the two no longer have to match word for word. Every exported identifier carries English godoc.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)

---
name: go-redis-dev
description: >-
  Modify, extend, or fix the go-redis library (go-redis/v9 wrapper: Client
  interface, retry, Sentinel/Cluster). Use when the user asks to change go-redis
  itself or a defect is found while using it. Not for writing demo cache/session
  code.
---

# Working on the go-redis library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- `Client` embeds `Cmdable` (`client_iface.go`). A change to the method set or to the wrapping behaviour affects every call site in demo, so grep before changing anything.
- No viper, no environment reads, no Fatal, no singletons. TLS first. The password never reaches a log.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read [doc.go](../../../doc.go) and `go doc .`.
2. Implement, with tests against miniredis: construction success and failure, `Ping` retry, and that the Sentinel and Cluster settings are applied.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] The `Cmdable` wrapping behaviour is covered by tests
- [ ] No sensitive value reaches a log
- [ ] CHANGELOG and examples are in step, and a tag has been requested

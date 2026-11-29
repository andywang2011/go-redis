---
name: go-redis-dev
description: >-
  Modify, extend, or fix the go-redis library (go-redis/v9 wrapper: Client
  interface, retry, Sentinel/Cluster). Use when the user asks to change go-redis
  itself or a defect is found while using it. Not for writing demo cache/session
  code.
---

# go-redis 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- `Client` 嵌入 `Cmdable`（client_iface.go）：方法集/包装行为变更影响 demo 全部调用点，改前 grep。
- 无 viper / env / Fatal / 单例；TLS 优先；密码禁入日志。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（miniredis；构造成败、Ping 重试、Sentinel/Cluster 配置应用）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] Cmdable 包装行为有测试覆盖
- [ ] 无敏感信息进日志
- [ ] CHANGELOG / example 已同步；已提醒打 tag

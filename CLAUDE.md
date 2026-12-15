# go-redis AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-redis`：`go-redis/v9` 包装（**包名 `redis`**），`Client` 嵌入 `Cmdable`。
- 不依赖其他 go-*；消费方：全部 demo-*（会话、验证码、限流、缓存；Required 基础设施）。
- 版本以 `git tag` / CHANGELOG 为准。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewClient(ctx, cfg Config) (Client, error)` | 单机 / Sentinel / Cluster；启动 `Ping` 指数退避重试 |
| `Client.Universal()` / `Client.Redis()` | `Universal()` 任何模式可用；`Redis()` 在 Cluster 模式返回 nil |
| `Client` 接口（client_iface.go） | 嵌入 `Cmdable`，便于 mock 与 miniredis 单测 |

约定：调用方单测推荐 **miniredis**（demo repository 的窄端口 stub 模式与此互补——库层给完整 Cmdable，业务层再收窄接口）。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（池/重试参数在 Config）；无 viper / 不读环境变量 / 无 `log.Fatal` / 无包级单例。
- Secure defaults：TLS 优先（`TLS: true` 用系统根证书，或配 `CA/Cert/Key`；设密码必须有 TLS，除非 `AllowInsecure`）；密码禁入日志/错误（`String`/`GoString`/`LogValue` 脱敏）。

## 改库规则

- `Client` 接口方法集变更影响 demo 全部 Redis 调用点，改前 grep；破坏性 → CHANGELOG + major。
- 行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)

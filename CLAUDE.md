# go-ftp AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-ftp`：基于 jlaffaye/ftp 的可测 FTP 客户端。
- 不依赖其他 go-*；消费方：demo API（`ftp.*` 可选配置）、demo-script。
- 已发布 v0.2.0。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewClient(cfg) (Client, error)` | 返回 `Client` 接口（conn 注入 ftp_mock_test 可测） |
| `upload.go` / `download.go` | 流式传输；可选 REST/SIZE 断点续传（resume.go） |
| `list.go` | `ListEach` / `WalkEach` 列举 |
| `entry.go` / `errors.go` | 目录项、错误分类 |

边界：**明文 FTP only（无 FTPS）**——doc.go 已声明，勿悄悄加 TLS 假装支持。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（host/凭证/超时）；无 viper / 不读环境变量 / 无 `Fatal` / 无单例。
- 每传输 I/O 带 `context.Context`；流式不整读内存；错误返回 `error`。
- 密码禁入日志/错误信息。

## 改库规则

- 公共 API 破坏性变更 → CHANGELOG + major；行为变更（续传/列举语义）→ CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：ftp mock（ftp_mock_test.go 模式）+ leak_test 防 goroutine 泄漏。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [examples/](examples/) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)

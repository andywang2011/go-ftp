---
name: go-ftp-dev
description: >-
  Modify, extend, or fix the go-ftp library (jlaffaye/ftp wrapper: upload,
  download, resume, list). Use when the user asks to change go-ftp itself or a
  defect is found. Not for writing demo upload handlers.
---

# go-ftp 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- 明文 FTP only（无 FTPS）是声明边界；续传（REST/SIZE）与列举语义变更 = 破坏性 → CHANGELOG + major。
- 无 viper/env/Fatal/单例；流式传输；密码禁入日志。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（ftp mock 注入；覆盖续传边界、列举、泄漏 leak_test）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 未越界宣称 TLS 支持
- [ ] mock 测试覆盖续传/列举
- [ ] CHANGELOG / example 已同步；已提醒打 tag

# KeenKind Kernel

[![Go checks](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml/badge.svg)](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml) · [Contributing · 贡献指南](CONTRIBUTING.md)

KeenKind Kernel 提供四个只依赖 Go 标准库的独立模块，覆盖本地 AI Agent 的通信、流式输出、文本定位和插件协议。

Go libraries for local AI agent hosts and plugins. All four packages use only the Go standard library. The desktop client, model services and full agent loop are outside this repository.

## Packages · 模块

| Package | Purpose | 用途 |
| --- | --- | --- |
| [rpc](rpc) | Read line-delimited JSON-RPC requests and serialize concurrent responses and events. | 逐行解析请求，防止并发写入时响应和事件相互交错。 |
| [stream](stream) | Emit the first delta immediately, then batch adjacent deltas by request and event type. Call Close to flush. | 首段即时输出，后续按请求和事件类型合并，达到 16 毫秒或 32 KiB 时发送。 |
| [textpos](textpos) | Convert UTF-8 byte offsets to one-based UTF-16 positions and back. Keep indexed bytes immutable. | 在字节偏移与编辑器行列坐标之间转换，支持中文和 Emoji。 |
| [pluginprotocol](pluginprotocol) | Serve tools over stdio with progress, cancellation and effect planning. The host enforces permissions. | 提供插件初始化、调用、进度、取消和文件影响声明。权限由宿主检查。 |

## Quick start · 快速开始

Use Go 1.22 or later. 在仓库根目录执行以下命令。

```sh
go test ./...
go vet ./...
go run ./cmd/textpos -offset 5
```

Enter `A😀B` and send EOF. The first two characters span five UTF-8 bytes and three UTF-16 code units. The result is `{"line":1,"column":4}`.

输入 `A😀B` 并结束输入，工具会返回第 1 行、第 4 列。字节偏移从 0 开始，行列从 1 开始。

## Example plugin · 插件示例

Run `go run ./examples/plugin-echo`. Send the following line on standard input and keep the stream open until the result arrives.

```json
{"jsonrpc":"2.0","id":1,"method":"tool.call","params":{"toolCallId":"call-1","toolName":"example.echo","input":{"text":"Hello"}}}
```

示例会先报告进度，再返回 `Hello`。查看 [插件实现](examples/plugin-echo/main.go) 了解如何注册工具和声明文件影响。

Run `go test -bench . -benchmem ./...` to benchmark the packages locally.

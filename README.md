# KeenKind Kernel

[![Go checks](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml/badge.svg)](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml) · [Contributing · 贡献指南](CONTRIBUTING.md)

[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

KeenKind Kernel is a collection of open-source Go libraries for developers building local AI agents, editor integrations and plugins. Each package works independently and uses only the Go standard library.

We built these libraries to solve everyday problems in the KeenKind desktop app. When a model streams a response, `stream` delivers the first piece immediately and groups later updates. When a tool reports a byte offset in a file, `textpos` converts it to the line and column an editor can display. You can use either package without running KeenKind or connecting to a model service.

## 开源介绍

KeenKind Kernel 是从 KeenKind 桌面客户端中提取的 Go 开源组件，面向开发本地 AI Agent、编辑器和插件的开发者。每个模块都可以单独使用，只依赖 Go 标准库。

我们希望开发者能直接复用客户端中处理通信和文本的代码。例如，接入流式回答时，可以用 `stream` 立即显示首段文字，再合并密集的后续更新。给编辑器标注代码位置时，可以用 `textpos` 把字节偏移转换成行列坐标，让中文和 Emoji 后面的标注也能准确定位。

首批开源范围包括以下四个模块、命令行工具、插件示例和测试。桌面界面、完整的 Agent 执行循环和商业服务不在本仓库内。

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

## License · 开源许可

The code in this repository is licensed under the [Apache License 2.0](LICENSE).

本仓库代码采用 [Apache License 2.0](LICENSE) 开源。欢迎通过 [贡献指南](CONTRIBUTING.md) 了解如何反馈问题、提交改进和分享性能测试结果。

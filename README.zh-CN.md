# KeenKind Kernel

[![Go checks](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml/badge.svg)](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml) [![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

[English](README.md) · 简体中文

**KeenKind Kernel 为 Go 开发者提供构建本地 AI 助手、编辑器扩展和工具插件的基础组件。**

这四个包来自 KeenKind 桌面客户端。你可以单独引入其中一个，也可以组合使用。它们只依赖 Go 标准库，无需安装 KeenKind 或配置模型密钥。

## 选择你需要的包

| 开发场景 | 包 | 工作方式 |
| --- | --- | --- |
| 在编辑器中标出工具报告的代码位置 | [textpos](textpos) | 在 UTF-8 字节偏移和 UTF-16 行列坐标之间双向转换，支持中文和 Emoji。 |
| 减少流式回答触发的界面刷新 | [stream](stream) | 立即发送首段文字，随后按请求和事件类型合并增量，每 16 毫秒或累计 32 KiB 时发送。结束时调用 `Close`。 |
| 让多个任务共用一个进程输出流 | [rpc](rpc) | 逐行读取 JSON-RPC 请求，按序写入响应和事件，避免并发写入破坏消息边界。 |
| 把已有工具封装成独立进程插件 | [pluginprotocol](pluginprotocol) | 通过标准输入输出处理工具调用、进度、取消和文件影响声明。宿主负责权限检查。 |

## 快速开始

使用 Go 1.22 或更高版本。在已有 Go 模块中安装需要的包。

```sh
go get github.com/XinYinLiHQ/keenkind-kernel/textpos@latest
```

把下面的代码保存为 `main.go`，运行 `go run main.go`。

```go
package main

import (
    "fmt"

    "github.com/XinYinLiHQ/keenkind-kernel/textpos"
)

func main() {
    index := textpos.New([]byte("A😀B"))
    pos := index.Position(5)
    fmt.Println(pos.Line, pos.Column) // 1 4
}
```

为什么 `B` 在第 4 列？`A` 和 `😀` 一共占 5 个 UTF-8 字节，却只占 3 个 UTF-16 代码单元。字节偏移从 0 开始，行列从 1 开始。索引会引用原始字节，使用期间请保持输入不变。

## 运行示例插件

在仓库根目录执行 `go run ./examples/plugin-echo`。粘贴下面一行并回车，保持输入流开启，直到收到结果。

```json
{"jsonrpc":"2.0","id":1,"method":"tool.call","params":{"toolCallId":"call-1","toolName":"example.echo","input":{"text":"Hello"}}}
```

[示例插件](examples/plugin-echo/main.go) 会先报告进度，再返回 `Hello`。你可以在自己的应用中接入模型、编排任务和设计界面。

## 开发与许可

运行 `go test ./...` 执行测试，运行 `go test -bench . -benchmem ./...` 测量性能。

[贡献指南](CONTRIBUTING.md) · [Apache License 2.0](LICENSE)

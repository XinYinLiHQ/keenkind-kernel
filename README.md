# KeenKind Kernel

[![Go checks](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml/badge.svg)](https://github.com/XinYinLiHQ/keenkind-kernel/actions/workflows/test.yml) [![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

English · [简体中文](README.zh-CN.md)

**KeenKind Kernel is a Go toolkit for building local AI assistants, editor extensions, and tool plugins.**

These four packages power parts of the KeenKind desktop app. Use one on its own or combine them in your agent host. They depend only on the Go standard library and run without the desktop app or a model API key.

## Choose a package

| If you want to… | Use | How it works |
| --- | --- | --- |
| Highlight code at a byte offset reported by a tool | [textpos](textpos) | Convert between UTF-8 byte offsets and UTF-16 editor positions, including text with emoji. |
| Reduce UI updates while streaming a reply | [stream](stream) | Deliver the first delta immediately, then group updates by request and event type for up to 16 ms or 32 KiB. Call `Close` to flush. |
| Share one output stream across concurrent tasks | [rpc](rpc) | Read line-delimited JSON-RPC requests and serialize responses and events to keep messages intact. |
| Expose a tool as a separate plugin process | [pluginprotocol](pluginprotocol) | Handle calls, progress, cancellation, and file effect declarations over stdio. The host enforces permissions. |

## Quick start

With Go 1.22 or later, install a single package in an existing Go module.

```sh
go get github.com/XinYinLiHQ/keenkind-kernel/textpos@latest
```

Save this as `main.go` and run `go run main.go`.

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

Why is `B` in column 4? `A` and `😀` take five UTF-8 bytes but only three UTF-16 code units. Byte offsets start at zero and positions start at one. The index borrows the input bytes, so keep them unchanged while using it.

## Run a plugin

From the repository root, run `go run ./examples/plugin-echo`. Paste this line, press Enter, and keep stdin open until the result arrives.

```json
{"jsonrpc":"2.0","id":1,"method":"tool.call","params":{"toolCallId":"call-1","toolName":"example.echo","input":{"text":"Hello"}}}
```

The [example plugin](examples/plugin-echo/main.go) reports progress before returning `Hello`. Your application supplies the model, agent loop, and user interface.

## Development

Run `go test ./...` for tests and `go test -bench . -benchmem ./...` for benchmarks.

[Contributing](CONTRIBUTING.md) · [Apache License 2.0](LICENSE)

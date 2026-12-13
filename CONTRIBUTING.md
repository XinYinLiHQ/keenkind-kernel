# Contributing to KeenKind Kernel

Issues and pull requests are welcome in English or Chinese. Include your Go version, operating system and a small example that reproduces the behavior. Use synthetic inputs and remove private data from logs.

Keep each change focused on one package where possible. For wire protocol changes, include an example request and explain how existing hosts handle it. For performance changes, share benchmark results for the same workload before and after the change.

Run `go fmt ./...`, `go vet ./...` and `go test ./...` before submitting. CI also runs `go test -race ./...` on Linux.

## 中文说明

欢迎用中文或英文反馈问题。请注明 Go 版本、操作系统和最小复现步骤，示例使用模拟数据。协议变更请附请求示例及兼容性说明，性能优化请提供同一工作负载下的前后对比。

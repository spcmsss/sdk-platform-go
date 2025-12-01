# SDK 集成指南

本文档说明如何在你的 Go 项目中集成 Takata Platform SDK。

## 方式一：本地开发集成（推荐用于开发阶段）

### 1. 添加本地路径引用

在你的项目的 `go.mod` 中添加：

```
replace github.com/takata/platform-sdk => /path/to/go_rpc/sdk/go
```

完整的 `go.mod` 示例：

```go
module my-project

go 1.25.4

require (
    github.com/takata/platform-sdk v0.0.0
)

replace github.com/takata/platform-sdk => /path/to/go_rpc/sdk/go
```

### 2. 在代码中使用

```go
import (
    "github.com/takata/platform-sdk"
    "github.com/takata/platform-sdk/takata_platform"
)

func main() {
    client, err := sdk.NewClient(sdk.ClientConfig{
        Address: "localhost:8080",
    })
    if err != nil {
        panic(err)
    }
    defer client.Close()
}
```

### 3. 执行 go mod tidy

```bash
go mod tidy
```

## 方式二：GitHub 发布集成（用于生产环境）

### 1. 发布 SDK 到 GitHub

参考 `PUBLISHING.md` 将 SDK 发布到 GitHub。

### 2. 在项目中引用

```bash
# 使用最新版本
go get -u github.com/yourusername/platform-sdk

# 或指定特定版本
go get github.com/yourusername/platform-sdk@v1.0.0
```

### 3. 在代码中使用

```go
import (
    "github.com/yourusername/platform-sdk"
)
```

## 方式三：私有 Go 模块（企业级）

如果你想保持 SDK 为私有，可以：

1. 将 SDK 发布到私有 GitHub 仓库
2. 配置 Go 认证：

```bash
# 配置 git 凭证
git config --global url."https://YOUR_TOKEN@github.com/".insteadOf "https://github.com/"

# 或在项目中使用 go env
go env -w GOPRIVATE=github.com/yourorg/*
```

3. 然后正常引用：

```bash
go get github.com/yourorg/platform-sdk
```

## 代码示例

### 示例 1：基础用法

```go
package main

import (
    "context"
    "log"
    
    "github.com/takata/platform-sdk"
    "github.com/takata/platform-sdk/takata_platform"
)

func main() {
    // 创建客户端
    client, err := sdk.NewClient(sdk.ClientConfig{
        Address: "localhost:8080",
    })
    if err != nil {
        log.Fatalf("Failed to create client: %v", err)
    }
    defer client.Close()
    
    // 调用服务
    ctx := context.Background()
    resp, err := client.DictData().GetDictData(ctx, &takata_platform.ParamReq{
        RequestId: "test-001",
    })
    if err != nil {
        log.Fatalf("Failed to call service: %v", err)
    }
    
    log.Printf("Response: %+v", resp)
}
```

### 示例 2：错误处理

```go
import (
    "google.golang.org/grpc/status"
)

resp, err := client.DictData().GetDictData(ctx, req)
if err != nil {
    st, ok := status.FromError(err)
    if ok {
        log.Printf("RPC Error Code: %v", st.Code())
        log.Printf("RPC Error Message: %s", st.Message())
        log.Printf("RPC Error Details: %v", st.Details())
    } else {
        log.Printf("Unknown Error: %v", err)
    }
}
```

### 示例 3：超时控制

```go
import "time"

// 为单个请求设置超时
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

resp, err := client.Platform().ListPlatform(ctx, req)
```

### 示例 4：多个服务调用

```go
// 字典数据
dictDataResp, _ := client.DictData().ListDictData(ctx, req)

// 平台信息
platformResp, _ := client.Platform().ListPlatform(ctx, req)

// 权限信息
authResp, _ := client.PlatformAuth().ListPlatformAuth(ctx, req)
```

## 常见问题

### Q: 如何切换服务器地址？

A: 通过 `ClientConfig` 指定不同的服务器地址：

```go
// 开发环境
devClient, _ := sdk.NewClient(sdk.ClientConfig{
    Address: "dev.example.com:8080",
})

// 生产环境
prodClient, _ := sdk.NewClient(sdk.ClientConfig{
    Address: "prod.example.com:8080",
})
```

### Q: 如何处理连接错误？

A: 使用 context 超时和错误检查：

```go
client, err := sdk.NewClient(sdk.ClientConfig{
    Address: "invalid-host:8080",
    Timeout: 5 * time.Second,
})
if err != nil {
    // 连接失败
    log.Printf("Connection failed: %v", err)
}
```

### Q: 可以并发调用吗？

A: 是的，`Client` 是线程安全的，可以在多个 goroutine 中并发使用：

```go
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        resp, _ := client.DictData().GetDictData(ctx, req)
        // 处理响应
    }(i)
}
wg.Wait()
```

### Q: 如何自定义拦截器？

A: 获取原始连接并使用 gRPC 标准机制：

```go
conn := client.GetConn()
// 你现在有了原始的 grpc.ClientConn
// 可以创建新的客户端实例并使用自定义拦截器
```

### Q: 如何启用 TLS？

A: 目前 SDK 的 TLS 支持还在开发中。你可以：

1. 贡献 PR 来添加 TLS 支持
2. 或者使用 `GetConn()` 获取原始连接并自行配置 TLS

## 版本管理

### 获取特定版本

```bash
go get github.com/takata/platform-sdk@v1.0.0
```

### 获取最新版本

```bash
go get -u github.com/takata/platform-sdk
```

### 查看可用版本

```bash
go list -m -versions github.com/takata/platform-sdk
```

## 依赖更新

### 检查更新

```bash
go list -u -m all | grep platform-sdk
```

### 更新到最新

```bash
go get -u github.com/takata/platform-sdk
go mod tidy
```

## 故障排除

### 问题：模块找不到

**原因**: 本地路径不存在或不正确

**解决方案**:
- 检查 `replace` 指令中的路径是否存在
- 使用绝对路径而不是相对路径
- 确保 SDK 目录包含 `go.mod` 文件

### 问题：连接拒绝

**原因**: 服务器没有运行或地址不正确

**解决方案**:
- 检查服务器是否启动
- 检查服务器地址和端口是否正确
- 检查防火墙设置

### 问题：超时错误

**原因**: 网络延迟或服务器响应慢

**解决方案**:
- 增加 `Timeout` 值
- 为单个请求设置更长的超时
- 检查网络连接

## 最佳实践

1. **使用全局客户端**: 在应用启动时创建一次客户端，在整个应用生命周期中复用
2. **设置合理超时**: 避免无限等待
3. **正确关闭**: 使用 `defer client.Close()` 释放资源
4. **错误处理**: 总是检查 gRPC 状态码和错误信息
5. **日志记录**: 记录重要的 API 调用和错误

## 下一步

- 查看 `QUICKSTART.md` 获取快速开始
- 查看 `USAGE.md` 获取详细文档
- 查看 `example_test.go` 获取更多示例

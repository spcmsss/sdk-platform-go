# Takata Platform SDK - Go 版本快速开始

## 安装

```bash
go get github.com/takata/platform-sdk
```

## 5 分钟快速开始

### 1. 导入 SDK

```go
import (
    "context"
    "github.com/takata/platform-sdk"
)
```

### 2. 创建客户端

```go
client, err := sdk.NewClient(sdk.ClientConfig{
    Address: "localhost:8080",
})
if err != nil {
    panic(err)
}
defer client.Close()
```

### 3. 调用服务

**获取字典数据：**
```go
resp, err := client.DictData().GetDictData(context.Background(), &pb.ParamReq{
    RequestId: "req-001",
    Version:   "1.0",
})
```

**获取字典列表：**
```go
resp, err := client.DictData().ListDictData(context.Background(), &pb.ParamReq{})
```

**创建平台：**
```go
resp, err := client.Platform().CreatePlatform(context.Background(), &pb.ParamReq{
    RequestId: "req-002",
    Data:      []byte(`{"name":"my-platform"}`),
})
```

## 常见任务

### 设置请求超时

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

resp, err := client.DictData().GetDictData(ctx, req)
```

### 处理错误

```go
resp, err := client.DictData().GetDictData(ctx, req)
if err != nil {
    // 处理 gRPC 错误
    st, ok := status.FromError(err)
    if ok {
        log.Printf("Error Code: %v", st.Code())
        log.Printf("Error Message: %s", st.Message())
    }
}
```

### 连接到远程服务器

```go
client, err := sdk.NewClient(sdk.ClientConfig{
    Address: "example.com:50051",  // 远程服务器地址
    Timeout: 10 * time.Second,     // 连接超时
})
```

### 调整消息大小限制

```go
client, err := sdk.NewClient(sdk.ClientConfig{
    Address:        "localhost:8080",
    MaxRecvMsgSize: 10 * 1024 * 1024, // 10MB
    MaxSendMsgSize: 10 * 1024 * 1024, // 10MB
})
```

## 完整示例

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/takata/platform-sdk"
    "github.com/takata/platform-sdk/takata_platform"
)

func main() {
    // 创建客户端
    client, err := sdk.NewClient(sdk.ClientConfig{
        Address: "localhost:8080",
        Timeout: 5 * time.Second,
    })
    if err != nil {
        log.Fatalf("Failed to create client: %v", err)
    }
    defer client.Close()

    // 调用 DictData 服务
    ctx := context.Background()
    resp, err := client.DictData().GetDictData(ctx, &takata_platform.ParamReq{
        RequestId: "req-001",
        Version:   "1.0",
    })
    if err != nil {
        log.Fatalf("Failed to call GetDictData: %v", err)
    }

    log.Printf("Response: Status=%s, Message=%s", resp.Status, resp.Msg)
}
```

## 支持的服务

| 服务 | 访问方法 | 说明 |
|------|---------|------|
| DictData | `client.DictData()` | 字典数据管理 |
| DictType | `client.DictType()` | 字典类型管理 |
| Platform | `client.Platform()` | 平台信息管理 |
| PlatformAuth | `client.PlatformAuth()` | 平台权限管理 |
| RpcService | `client.RpcService()` | 微服务管理 |
| RpcServiceGroup | `client.RpcServiceGroup()` | 服务分组管理 |
| RpcServiceMethod | `client.RpcServiceMethod()` | 服务方法管理 |
| RpcServiceMethodLog | `client.RpcServiceMethodLog()` | 方法调用日志 |

## 配置选项

```go
type ClientConfig struct {
    Address        string        // 必需：服务器地址 (localhost:8080)
    Timeout        time.Duration // 可选：连接超时 (默认 5s)
    UseTLS         bool          // 可选：是否使用 TLS (默认 false)
    CertFile       string        // 可选：TLS 证书文件路径
    MaxRecvMsgSize int           // 可选：最大接收消息大小 (默认 4MB)
    MaxSendMsgSize int           // 可选：最大发送消息大小 (默认 4MB)
}
```

## 下一步

- 查看 `USAGE.md` 获取更详细的文档
- 查看 `example_test.go` 获取更多示例
- 查看 `PROJECT_STRUCTURE.md` 了解项目结构
- 查看 `PUBLISHING.md` 学习如何发布这个 SDK

## 获得帮助

如有问题，请：
1. 检查错误消息和日志
2. 查看服务端是否正在运行
3. 确认网络连接和防火墙设置
4. 检查 gRPC 服务地址是否正确

## 许可证

MIT License

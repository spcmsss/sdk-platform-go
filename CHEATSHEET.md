# SDK 快速参考卡片

## 文件位置

```
d:\Program Files\go_rpc\sdk\go\
```

## 核心文件

| 文件 | 大小 | 说明 |
|------|------|------|
| `client.go` | 4.0KB | SDK 核心实现 |
| `example_test.go` | 1.5KB | 使用示例 |
| `takata_platform/` | 89KB | Protobuf 生成代码 |

## 文档文件

| 文件 | 用途 | 优先级 |
|------|------|--------|
| `QUICKSTART.md` | 5分钟快速入门 | ⭐⭐⭐ |
| `INTEGRATION_GUIDE.md` | 集成到现有项目 | ⭐⭐⭐ |
| `USAGE.md` | 详细 API 文档 | ⭐⭐ |
| `PROJECT_STRUCTURE.md` | 项目架构说明 | ⭐⭐ |
| `PUBLISHING.md` | 发布到 GitHub | ⭐⭐ |
| `doc.go` | 包文档 | ⭐ |

## 核心 API

### 创建客户端
```go
client, err := sdk.NewClient(sdk.ClientConfig{
    Address: "localhost:8080",
})
defer client.Close()
```

### 调用服务
```go
resp, err := client.DictData().GetDictData(ctx, req)
resp, err := client.Platform().ListPlatform(ctx, req)
resp, err := client.PlatformAuth().ListPlatformAuth(ctx, req)
```

### 支持的服务
- `client.DictData()` - 字典数据
- `client.DictType()` - 字典类型
- `client.Platform()` - 平台管理
- `client.PlatformAuth()` - 平台权限
- `client.RpcService()` - 微服务
- `client.RpcServiceGroup()` - 服务分组
- `client.RpcServiceMethod()` - 服务方法
- `client.RpcServiceMethodLog()` - 调用日志

## 配置选项

```go
sdk.ClientConfig{
    Address:        "localhost:8080",     // 必需
    Timeout:        5 * time.Second,      // 可选，默认5秒
    UseTLS:         false,                // 可选，默认false
    CertFile:       "",                   // 可选
    MaxRecvMsgSize: 4 * 1024 * 1024,    // 可选，默认4MB
    MaxSendMsgSize: 4 * 1024 * 1024,    // 可选，默认4MB
}
```

## 常用命令

### 构建
```bash
cd sdk/go
go build ./...
```

### 测试
```bash
go test -v ./...
```

### 发布
```bash
git tag v1.0.0
git push origin v1.0.0
```

### 本地集成（go.mod）
```
replace github.com/takata/platform-sdk => /path/to/sdk/go
```

## 依赖
- Go 1.25.4+
- google.golang.org/grpc v1.77.0
- google.golang.org/protobuf v1.36.10

## 状态检查

✅ 编译成功
✅ 所有依赖配置正确
✅ Protobuf 代码生成
✅ SDK 包装器实现
✅ 文档完整
✅ 许可证包含
✅ .gitignore 配置

## 下一步

1. 📖 阅读 `QUICKSTART.md`
2. 🚀 按照 `INTEGRATION_GUIDE.md` 集成
3. 📝 遵循 `PUBLISHING.md` 发布
4. 💻 在 `example_test.go` 中查看示例

## 联系方式

有问题？
- 查看文档中的常见问题部分
- 检查服务器是否正在运行
- 验证网络连接和防火墙

---
**SDK Version**: v1.0.0 (ready for release)
**Generated**: 2025-12-01
**License**: MIT

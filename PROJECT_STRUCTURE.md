# 项目结构说明

## SDK 目录结构

```
sdk/go/
├── client.go           # SDK 核心客户端实现
├── example_test.go     # 使用示例和测试
├── doc.go              # 包文档
├── go.mod              # Go 模块定义
├── go.sum              # 依赖锁定文件
├── takata_platform/    # Protobuf 生成的代码
│   ├── takata_platform.pb.go      # 数据结构定义
│   └── takata_platform_grpc.pb.go # gRPC 服务接口
├── LICENSE             # MIT 许可证
├── .gitignore          # Git 忽略规则
├── USAGE.md            # 使用指南
├── PUBLISHING.md       # 发布指南
└── README.md           # 项目说明
```

## 核心文件说明

### client.go
包含 SDK 的主要实现：
- `ClientConfig`: 客户端配置结构体
- `Client`: SDK 客户端类型
- `NewClient`: 创建新客户端的工厂函数
- 各个服务的访问器方法（如 `DictData()`, `Platform()` 等）

### takata_platform/
由 `protoc` 自动生成的包，包含：
- 所有的 Protobuf 消息类型（如 `ParamReq`, `ParamResp`）
- 所有的 gRPC 服务接口
- 所有的客户端实现

### doc.go
包文档和使用说明，会被 `godoc` 和 `pkg.go.dev` 展示。

### example_test.go
示例代码，展示如何使用 SDK 调用各个服务。

## 设计理念

1. **简化使用**: SDK 提供统一的 `Client` 接口，隐藏 gRPC 的复杂性
2. **灵活配置**: `ClientConfig` 支持超时、TLS、消息大小限制等选项
3. **原生支持**: 完全兼容标准的 gRPC 接口，如果需要可以直接使用 `GetConn()` 获取原始连接
4. **自动代码生成**: Protobuf 代码自动生成，易于维护

## 依赖关系

```
client.go
├── takata_platform/ (Protobuf 生成)
│   ├── google.golang.org/grpc
│   ├── google.golang.org/protobuf
│   └── ...其他依赖
└── google.golang.org/grpc
    └── google.golang.org/grpc/credentials
```

## 开发工作流

### 本地开发
```bash
# 1. 克隆或复制整个项目
cd sdk/go

# 2. 构建
go build ./...

# 3. 测试
go test -v ./...

# 4. 使用本地版本进行开发（在其他项目中）
# 在消费项目的 go.mod 中添加 replace 指令
# replace github.com/takata/platform-sdk => /path/to/sdk/go
```

### 发布新版本
```bash
# 1. 提交更改
git add .
git commit -m "Add new feature"

# 2. 创建标签
git tag v1.1.0

# 3. 推送
git push origin main
git push origin v1.1.0
```

## 与服务端的同步

当服务端的 `pb/takata_platform.proto` 更新时：

```bash
# 1. 从主项目复制新的 proto 文件
cp ../../pb/takata_platform.proto .

# 2. 重新生成 protobuf 代码
protoc --go_out=. --go-grpc_out=. takata_platform.proto

# 3. 这会更新 takata_platform/ 目录中的生成文件
# 4. 提交更改并创建新版本标签
```

## 测试

```bash
# 运行所有测试
go test -v ./...

# 运行特定测试
go test -v -run TestClientExample

# 显示覆盖率
go test -cover ./...
```

## 性能考虑

1. **连接复用**: SDK 维护单个 gRPC 连接，所有请求共享该连接
2. **消息大小**: 默认限制为 4MB，可通过 `ClientConfig` 调整
3. **超时设置**: 默认 5 秒连接超时，建议为单个请求设置更细粒度的超时

## 许可证

MIT License - 详见 LICENSE 文件

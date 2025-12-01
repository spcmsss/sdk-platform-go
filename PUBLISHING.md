# SDK 发布指南

这份指南说明如何将 Takata Platform SDK 发布到 GitHub 和 pkg.go.dev。

## 前置条件

1. 拥有一个 GitHub 账户
2. 安装了 Git
3. 拥有 Go 1.25.4 以上版本

## 步骤 1: 在 GitHub 上创建仓库

1. 访问 https://github.com/new
2. 创建仓库名称为 `platform-sdk` (或其他名称)
3. 选择 "Public" 仓库
4. 初始化 README 文件（可选）
5. 点击 "Create repository"

## 步骤 2: 修改模块名称（可选）

如果你改变了 GitHub 用户名或组织，更新 `go.mod`:

```bash
# 例如，如果你的 GitHub 用户名是 myusername
go mod edit -module=github.com/myusername/platform-sdk
```

## 步骤 3: 初始化 Git 仓库并推送代码

```bash
# 在 sdk/go 目录中执行
cd sdk/go

# 初始化 git（如果还没有）
git init
git add .
git commit -m "Initial commit: Takata Platform SDK for Go"

# 添加远程仓库（替换为你的实际 URL）
git remote add origin https://github.com/yourusername/platform-sdk.git

# 推送到 GitHub
git branch -M main
git push -u origin main
```

## 步骤 4: 创建发布标签

```bash
# 创建语义版本标签
git tag v1.0.0
git push origin v1.0.0
```

## 步骤 5: 验证 pkg.go.dev

1. 访问 https://pkg.go.dev/github.com/yourusername/platform-sdk
2. pkg.go.dev 会自动索引你的包（可能需要 5-10 分钟）

## 步骤 6: 使用 SDK

现在其他项目可以使用你的 SDK 了：

```bash
go get github.com/yourusername/platform-sdk@v1.0.0
```

或者使用最新版本：

```bash
go get -u github.com/yourusername/platform-sdk
```

## 版本管理

遵循语义化版本 (Semantic Versioning):

- **主版本号**: API 有不兼容的改变
- **次版本号**: 新增功能，向下兼容
- **修订号**: 修复 bug，向下兼容

例如：
- v1.0.0 - 初始发布
- v1.1.0 - 新增功能
- v1.0.1 - Bug 修复
- v2.0.0 - 重大改变

## 发布新版本

```bash
# 更新代码并提交
git add .
git commit -m "Add new feature or fix"

# 创建新标签
git tag v1.1.0
git push origin main
git push origin v1.1.0
```

## 常见问题

### Q: 如何获取特定版本？
A: 使用 `go get github.com/yourusername/platform-sdk@v1.0.0`

### Q: 如何获取最新版本？
A: 使用 `go get -u github.com/yourusername/platform-sdk`

### Q: pkg.go.dev 上看不到我的包？
A: 
1. 确保标签遵循 vX.Y.Z 格式
2. 确保 go.mod 中的 module 与 GitHub 地址匹配
3. 等待 5-10 分钟让 pkg.go.dev 重新索引

## 注意事项

1. 确保所有文件都有正确的许可证头
2. 保持 go.mod 和 go.sum 最新
3. 在发布前运行所有测试
4. 更新 CHANGELOG（如果有的话）

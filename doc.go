/*
Package sdk 提供了 Takata Platform 平台管理服务的 Go 语言 SDK。

该 SDK 包含以下服务接口：

  - DictData: 字典数据服务
  - DictType: 字典类型服务
  - Platform: 平台管理服务
  - PlatformAuth: 平台权限服务
  - RpcService: 微服务管理
  - RpcServiceGroup: 微服务分组
  - RpcServiceMethod: 微服务方法管理
  - RpcServiceMethodLog: 调用日志查询

基础用法：

	package main

	import (
		"context"
		"log"

		"github.com/takata/platform-sdk"
	)

	func main() {
		client, err := sdk.NewClient(sdk.ClientConfig{
			Address: "localhost:8080",
		})
		if err != nil {
			log.Fatal(err)
		}
		defer client.Close()

		// 使用 client 调用各种服务
	}
*/
package sdk

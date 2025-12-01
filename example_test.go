package sdk

import (
	"context"
	"fmt"
	"log"
	"testing"
	"time"

	tp "github.com/takata/platform-sdk/takata_platform"
)

// 示例：创建客户端并调用 DictData 服务
func ExampleClient_DictData() {
	// 创建客户端配置
	config := ClientConfig{
		Address: "localhost:8080",
		Timeout: 5 * time.Second,
	}

	// 创建客户端
	client, err := NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}
	defer client.Close()

	// 调用 GetDictData 接口
	ctx := context.Background()
	resp, err := client.DictData().GetDictData(ctx, &tp.ParamReq{
		RequestId: "req-001",
		Version:   "1.0",
	})
	if err != nil {
		log.Fatalf("调用接口失败: %v", err)
	}

	fmt.Printf("响应状态: %s\n", resp.Status)
	fmt.Printf("响应消息: %s\n", resp.Msg)
}

// 示例：调用 Platform 服务
func ExampleClient_Platform() {
	config := ClientConfig{
		Address: "localhost:8080",
	}

	client, err := NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	resp, err := client.Platform().ListPlatform(ctx, &tp.ParamReq{
		RequestId: "req-002",
	})
	if err != nil {
		log.Fatalf("调用接口失败: %v", err)
	}

	fmt.Printf("平台列表响应: %+v\n", resp)
}

func TestClientExample(t *testing.T) {
	// 注意：这只是一个示例，实际测试需要一个运行中的服务器
	t.Log("SDK 示例测试")
}

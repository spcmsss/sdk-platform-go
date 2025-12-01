package sdk

import (
	"context"
	"fmt"
	"time"

	tp "github.com/takata/platform-sdk/takata_platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ClientConfig SDK 客户端配置
type ClientConfig struct {
	// 服务器地址，格式: localhost:8080 或 127.0.0.1:8080
	Address string
	// 连接超时时间，默认 5 秒
	Timeout time.Duration
	// 是否使用 TLS，默认不使用
	UseTLS bool
	// TLS 证书路径（仅在 UseTLS=true 时有效）
	CertFile string
	// 最大接收消息大小，默认 4MB
	MaxRecvMsgSize int
	// 最大发送消息大小，默认 4MB
	MaxSendMsgSize int
}

// Client 平台服务 SDK 客户端
type Client struct {
	config              ClientConfig
	conn                *grpc.ClientConn
	dictData            tp.DictDataClient
	dictType            tp.DictTypeClient
	platform            tp.PlatformClient
	platformAuth        tp.PlatformAuthClient
	rpcService          tp.RpcServiceClient
	rpcServiceGroup     tp.RpcServiceGroupClient
	rpcServiceMethod    tp.RpcServiceMethodClient
	rpcServiceMethodLog tp.RpcServiceMethodLogClient
}

// NewClient 创建新的 SDK 客户端
func NewClient(config ClientConfig) (*Client, error) {
	// 设置默认值
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}
	if config.MaxRecvMsgSize == 0 {
		config.MaxRecvMsgSize = 4 * 1024 * 1024 // 4MB
	}
	if config.MaxSendMsgSize == 0 {
		config.MaxSendMsgSize = 4 * 1024 * 1024 // 4MB
	}

	// 创建连接选项
	opts := []grpc.DialOption{
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(config.MaxRecvMsgSize),
			grpc.MaxCallSendMsgSize(config.MaxSendMsgSize),
		),
	}

	// 配置 TLS 或不使用 TLS
	if config.UseTLS {
		// TODO: 实现 TLS 连接
		return nil, fmt.Errorf("TLS support not implemented yet")
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	// 建立连接
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, config.Address, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", config.Address, err)
	}

	// 创建客户端
	c := &Client{
		config:              config,
		conn:                conn,
		dictData:            tp.NewDictDataClient(conn),
		dictType:            tp.NewDictTypeClient(conn),
		platform:            tp.NewPlatformClient(conn),
		platformAuth:        tp.NewPlatformAuthClient(conn),
		rpcService:          tp.NewRpcServiceClient(conn),
		rpcServiceGroup:     tp.NewRpcServiceGroupClient(conn),
		rpcServiceMethod:    tp.NewRpcServiceMethodClient(conn),
		rpcServiceMethodLog: tp.NewRpcServiceMethodLogClient(conn),
	}

	return c, nil
}

// Close 关闭客户端连接
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// DictData 返回字典数据客户端
func (c *Client) DictData() tp.DictDataClient {
	return c.dictData
}

// DictType 返回字典类型客户端
func (c *Client) DictType() tp.DictTypeClient {
	return c.dictType
}

// Platform 返回平台客户端
func (c *Client) Platform() tp.PlatformClient {
	return c.platform
}

// PlatformAuth 返回平台权限客户端
func (c *Client) PlatformAuth() tp.PlatformAuthClient {
	return c.platformAuth
}

// RpcService 返回微服务客户端
func (c *Client) RpcService() tp.RpcServiceClient {
	return c.rpcService
}

// RpcServiceGroup 返回微服务分组客户端
func (c *Client) RpcServiceGroup() tp.RpcServiceGroupClient {
	return c.rpcServiceGroup
}

// RpcServiceMethod 返回微服务方法客户端
func (c *Client) RpcServiceMethod() tp.RpcServiceMethodClient {
	return c.rpcServiceMethod
}

// RpcServiceMethodLog 返回微服务调用日志客户端
func (c *Client) RpcServiceMethodLog() tp.RpcServiceMethodLogClient {
	return c.rpcServiceMethodLog
}

// GetConn 返回原始的 gRPC 连接（高级用法）
func (c *Client) GetConn() *grpc.ClientConn {
	return c.conn
}

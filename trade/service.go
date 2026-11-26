// Package trade 提供交易创建、查询、退款和关闭接口。
package trade

import "github.com/ldongpo/alipay-openapi-go/client"

// Service 使用通用客户端调用本包的接口，可供多个 goroutine 并发使用。
type Service struct {
	client *client.Client
}

// New 创建服务，c 必须是已初始化的通用客户端。
func New(c *client.Client) *Service {
	return &Service{client: c}
}

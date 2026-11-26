// Package notify 处理支付宝异步通知。
package notify

import "github.com/ldongpo/alipay-openapi-go/client"

// Service 使用通用客户端验证异步通知，可供多个 goroutine 并发使用。
type Service struct {
	client *client.Client
}

// New 创建服务，c 必须是已初始化的通用客户端。
func New(c *client.Client) *Service {
	return &Service{client: c}
}

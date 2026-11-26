// Package oauth 提供用户授权、应用授权和用户资料接口。
package oauth

import "github.com/ldongpo/alipay-openapi-go/client"

// Service 使用通用客户端调用本包的接口，可供多个 goroutine 并发使用。
type Service struct {
	client *client.Client
}

// New 创建服务，c 必须是已初始化的通用客户端。
func New(c *client.Client) *Service {
	return &Service{client: c}
}

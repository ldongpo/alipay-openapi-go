package endpoint

import (
	"context"
	"errors"

	"github.com/ldongpo/alipay-openapi-go/client"
)

// Call 执行有类型化响应的接口，并拒绝缺少业务响应的成功报文。
func Call[T any](ctx context.Context, c *client.Client, call client.Request) (*T, error) {
	var result *T
	if _, err := c.Do(ctx, call, &result); err != nil {
		return nil, err
	}
	if result == nil {
		return nil, errors.New("alipay: missing JSON response")
	}
	return result, nil
}

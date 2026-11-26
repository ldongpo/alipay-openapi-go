package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// UserInfoResponse 返回支付宝针对该用户授权返回的常用资料字段。
type UserInfoResponse struct {
	OpenID      string `json:"open_id"`
	UserID      string `json:"user_id"`
	NickName    string `json:"nick_name"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
	Province    string `json:"province"`
	City        string `json:"city"`
}

// UserInfo 调用 alipay.user.info.share 查询用户授权的资料。
func (s *Service) UserInfo(ctx context.Context, accessToken string, opts client.CallOptions) (*UserInfoResponse, error) {
	if accessToken == "" {
		return nil, errors.New("alipay: user access token is required")
	}
	return endpoint.Call[UserInfoResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/user/info/share",
		Query: url.Values{"auth_token": {accessToken}}, Options: opts,
	})
}

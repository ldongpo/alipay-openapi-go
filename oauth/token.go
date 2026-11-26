package oauth

import (
	"context"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// TokenRequest 是用户授权码或用户刷新令牌换取访问令牌的参数。
type TokenRequest struct {
	GrantType    string             `json:"grant_type"` // authorization_code 或 refresh_token。
	Code         string             `json:"code,omitempty"`
	RefreshToken string             `json:"refresh_token,omitempty"`
	Options      client.CallOptions `json:"-"`
}

// TokenResponse 是用户授权访问令牌和应用内用户标识。
type TokenResponse struct {
	AccessToken   string `json:"access_token"`
	RefreshToken  string `json:"refresh_token"`
	ExpiresIn     string `json:"expires_in"`    // 秒。
	ReExpiresIn   string `json:"re_expires_in"` // 刷新令牌有效期，单位为秒。
	OpenID        string `json:"open_id"`
	UnionID       string `json:"union_id"`
	UserID        string `json:"user_id"`
	AlipayUserID  string `json:"alipay_user_id"`
	AuthTokenType string `json:"auth_token_type"`
	AuthStart     string `json:"auth_start"`
}

// Token 调用 alipay.system.oauth.token 换取用户授权访问令牌。
func (s *Service) Token(ctx context.Context, req TokenRequest) (*TokenResponse, error) {
	return endpoint.Call[TokenResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/system/oauth/token", Body: req, Options: req.Options,
	})
}

// AppAuthTokenRequest 是第三方应用换取或刷新应用授权令牌的参数。
type AppAuthTokenRequest struct {
	GrantType    string             `json:"grant_type"`
	Code         string             `json:"code,omitempty"`
	RefreshToken string             `json:"refresh_token,omitempty"`
	Options      client.CallOptions `json:"-"`
}

// AppAuthTokenResponse 是服务商代商户调用接口所用的应用授权信息。
type AppAuthTokenResponse struct {
	AppAuthToken    string               `json:"app_auth_token"`
	AppRefreshToken string               `json:"app_refresh_token"`
	AuthAppID       string               `json:"auth_app_id"`
	ExpiresIn       string               `json:"expires_in"`
	ReExpiresIn     string               `json:"re_expires_in"`
	UserID          string               `json:"user_id"`
	Tokens          []AppAuthTokenDetail `json:"tokens,omitempty"`
}

// AppAuthToken 调用 alipay.open.auth.token.app 换取应用授权令牌。
func (s *Service) AppAuthToken(ctx context.Context, req AppAuthTokenRequest) (*AppAuthTokenResponse, error) {
	return endpoint.Call[AppAuthTokenResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/open/auth/token/app", Body: req, Options: req.Options,
	})
}

// AppAuthTokenDetail 是批量换取令牌时返回的单个授权应用信息。
type AppAuthTokenDetail struct {
	AppAuthToken    string `json:"app_auth_token"`
	AppRefreshToken string `json:"app_refresh_token"`
	AuthAppID       string `json:"auth_app_id"`
	ExpiresIn       string `json:"expires_in"`
	ReExpiresIn     string `json:"re_expires_in"`
	UserID          string `json:"user_id"`
}

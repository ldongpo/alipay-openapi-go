package oauth

import (
	"context"
	"encoding/json"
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

// UnmarshalJSON 兼容支付宝秒数的两种 JSON 表示，保留字符串字段供已有调用方使用。
func (r *TokenResponse) UnmarshalJSON(data []byte) error {
	type response TokenResponse
	return json.Unmarshal(data, &struct {
		*response
		ExpiresIn   *tokenSeconds `json:"expires_in"`
		ReExpiresIn *tokenSeconds `json:"re_expires_in"`
	}{
		response:    (*response)(r),
		ExpiresIn:   (*tokenSeconds)(&r.ExpiresIn),
		ReExpiresIn: (*tokenSeconds)(&r.ReExpiresIn),
	})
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

// UnmarshalJSON 兼容支付宝秒数的两种 JSON 表示，保留字符串字段供已有调用方使用。
func (r *AppAuthTokenResponse) UnmarshalJSON(data []byte) error {
	type response AppAuthTokenResponse
	return json.Unmarshal(data, &struct {
		*response
		ExpiresIn   *tokenSeconds `json:"expires_in"`
		ReExpiresIn *tokenSeconds `json:"re_expires_in"`
	}{
		response:    (*response)(r),
		ExpiresIn:   (*tokenSeconds)(&r.ExpiresIn),
		ReExpiresIn: (*tokenSeconds)(&r.ReExpiresIn),
	})
}

// AppAuthToken 调用 alipay.open.auth.token.app 换取或刷新应用授权令牌。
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

// UnmarshalJSON 兼容支付宝秒数的两种 JSON 表示，保留字符串字段供已有调用方使用。
func (r *AppAuthTokenDetail) UnmarshalJSON(data []byte) error {
	type response AppAuthTokenDetail
	return json.Unmarshal(data, &struct {
		*response
		ExpiresIn   *tokenSeconds `json:"expires_in"`
		ReExpiresIn *tokenSeconds `json:"re_expires_in"`
	}{
		response:    (*response)(r),
		ExpiresIn:   (*tokenSeconds)(&r.ExpiresIn),
		ReExpiresIn: (*tokenSeconds)(&r.ReExpiresIn),
	})
}

// tokenSeconds 接受 JSON 数字或字符串，不改变对外字段类型。
type tokenSeconds string

// UnmarshalJSON 保存数字的原始十进制文本，避免经过 float64 后损失精度。
func (s *tokenSeconds) UnmarshalJSON(data []byte) error {
	if data[0] == '-' || data[0] >= '0' && data[0] <= '9' {
		*s = tokenSeconds(data)
		return nil
	}
	return json.Unmarshal(data, (*string)(s))
}

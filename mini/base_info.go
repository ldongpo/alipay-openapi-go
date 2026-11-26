package mini

import (
	"context"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// BaseInfoResponse 是小程序基础信息查询的结果。
type BaseInfoResponse struct {
	AppName                  string   `json:"app_name"`
	AppEnglishName           string   `json:"app_english_name"`
	AppDesc                  string   `json:"app_desc"`
	AppLogo                  string   `json:"app_logo"`
	AppSlogan                string   `json:"app_slogan"`
	CategoryNames            string   `json:"category_names"`
	PackageNames             []string `json:"package_names"`
	SafeDomains              []string `json:"safe_domains"`
	ServiceEmail             string   `json:"service_email"`
	ServicePhone             string   `json:"service_phone"`
	RegistrationLimitRelease *bool    `json:"registration_limit_release,omitempty"`
}

// BaseInfo 调用 alipay.open.mini.baseinfo.query 查询当前或授权小程序的信息。
func (s *Service) BaseInfo(ctx context.Context, opts client.CallOptions) (*BaseInfoResponse, error) {
	return endpoint.Call[BaseInfoResponse](ctx, s.client, client.Request{
		Method: http.MethodGet, Path: "/v3/alipay/open/mini/baseinfo/query", Options: opts,
	})
}

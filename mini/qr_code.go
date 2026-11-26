package mini

import (
	"context"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// QRCodeRequest 是生成小程序推广二维码的参数。
type QRCodeRequest struct {
	URLParam   string             `json:"url_param"` // 小程序页面路径。
	QueryParam string             `json:"query_param"`
	Describe   string             `json:"describe"`
	Color      string             `json:"color,omitempty"`
	Size       string             `json:"size,omitempty"`
	Options    client.CallOptions `json:"-"`
}

// QRCodeResponse 返回小程序推广二维码地址。
type QRCodeResponse struct {
	QRCodeURL            string `json:"qr_code_url"`
	QRCodeURLCircleBlue  string `json:"qr_code_url_circle_blue"`
	QRCodeURLCircleWhite string `json:"qr_code_url_circle_white"`
}

// CreateQRCode 调用 alipay.open.app.qrcode.create 生成小程序推广二维码。
func (s *Service) CreateQRCode(ctx context.Context, req QRCodeRequest) (*QRCodeResponse, error) {
	return endpoint.Call[QRCodeResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/open/app/qrcode/create", Body: req, Options: req.Options,
	})
}

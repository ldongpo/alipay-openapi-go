package trade

import (
	"context"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// CloseRequest 按商户订单号或支付宝交易号关闭未支付交易。
type CloseRequest struct {
	OutTradeNo string             `json:"out_trade_no,omitempty"`
	TradeNo    string             `json:"trade_no,omitempty"`
	OperatorID string             `json:"operator_id,omitempty"`
	NotifyURL  string             `json:"notify_url,omitempty"`
	Options    client.CallOptions `json:"-"`
}

// CloseResponse 返回已关闭交易的支付宝交易号和商户订单号。
type CloseResponse struct {
	TradeNo    string `json:"trade_no"`
	OutTradeNo string `json:"out_trade_no"`
}

// Close 调用 alipay.trade.close 关闭交易。
func (s *Service) Close(ctx context.Context, req CloseRequest) (*CloseResponse, error) {
	return endpoint.Call[CloseResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/trade/close", Body: req, Options: req.Options,
	})
}

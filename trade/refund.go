package trade

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// RefundRequest 发起统一收单退款。RefundAmount 使用十进制金额字符串。
type RefundRequest struct {
	OutTradeNo     string             `json:"out_trade_no,omitempty"`
	TradeNo        string             `json:"trade_no,omitempty"`
	OutRequestNo   string             `json:"out_request_no,omitempty"` // 商户退款请求号，同一次退款重试沿用原值。
	RefundAmount   string             `json:"refund_amount"`
	RefundReason   string             `json:"refund_reason,omitempty"`
	RefundCurrency string             `json:"refund_currency,omitempty"`
	OperatorID     string             `json:"operator_id,omitempty"`
	StoreID        string             `json:"store_id,omitempty"`
	TerminalID     string             `json:"terminal_id,omitempty"`
	OrgPID         string             `json:"org_pid,omitempty"`
	QueryOptions   []string           `json:"query_options,omitempty"`
	GoodsDetail    []GoodsDetail      `json:"goods_detail,omitempty"`
	Options        client.CallOptions `json:"-"`
}

// RefundResponse 返回本次退款结果和资金变动信息。
type RefundResponse struct {
	TradeNo              string          `json:"trade_no"`
	OutTradeNo           string          `json:"out_trade_no"`
	RefundFee            string          `json:"refund_fee"`
	FundChange           string          `json:"fund_change"` // 网关使用 Y 或 N。
	GMTRefundPay         string          `json:"gmt_refund_pay"`
	RefundCurrency       string          `json:"refund_currency"`
	BuyerOpenID          string          `json:"buyer_open_id"`
	BuyerUserID          string          `json:"buyer_user_id"`
	RefundDetailItemList json.RawMessage `json:"refund_detail_item_list,omitempty"`
}

// Refund 调用 alipay.trade.refund 发起退款。
func (s *Service) Refund(ctx context.Context, req RefundRequest) (*RefundResponse, error) {
	return endpoint.Call[RefundResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/trade/refund", Body: req, Options: req.Options,
	})
}

// RefundQueryRequest 使用原交易标识和商户退款请求号查询退款。
type RefundQueryRequest struct {
	OutTradeNo   string             `json:"out_trade_no,omitempty"`
	TradeNo      string             `json:"trade_no,omitempty"`
	OutRequestNo string             `json:"out_request_no"`
	OrgPID       string             `json:"org_pid,omitempty"`
	QueryOptions []string           `json:"query_options,omitempty"`
	Options      client.CallOptions `json:"-"`
}

// RefundQueryResponse 返回已受理退款的状态及金额。
type RefundQueryResponse struct {
	TradeNo      string `json:"trade_no"`
	OutTradeNo   string `json:"out_trade_no"`
	OutRequestNo string `json:"out_request_no"`
	RefundStatus string `json:"refund_status"`
	RefundAmount string `json:"refund_amount"`
	TotalAmount  string `json:"total_amount"`
	GMTRefundPay string `json:"gmt_refund_pay"`
	RefundReason string `json:"refund_reason"`
	ErrorCode    string `json:"error_code"`
}

// RefundQuery 调用 alipay.trade.fastpay.refund.query 确认退款结果。
func (s *Service) RefundQuery(ctx context.Context, req RefundQueryRequest) (*RefundQueryResponse, error) {
	return endpoint.Call[RefundQueryResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/trade/fastpay/refund/query", Body: req, Options: req.Options,
	})
}

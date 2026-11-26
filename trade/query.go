package trade

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// QueryRequest 按商户订单号或支付宝交易号查询交易。
type QueryRequest struct {
	OutTradeNo   string             `json:"out_trade_no,omitempty"`
	TradeNo      string             `json:"trade_no,omitempty"`
	OrgPID       string             `json:"org_pid,omitempty"`
	QueryOptions []string           `json:"query_options,omitempty"`
	Options      client.CallOptions `json:"-"`
}

// QueryResponse 返回交易状态、金额和买家标识。
type QueryResponse struct {
	TradeNo        string          `json:"trade_no"`
	OutTradeNo     string          `json:"out_trade_no"`
	TradeStatus    string          `json:"trade_status"`
	Subject        string          `json:"subject"`
	Body           string          `json:"body"`
	TotalAmount    string          `json:"total_amount"`
	ReceiptAmount  string          `json:"receipt_amount"`
	BuyerPayAmount string          `json:"buyer_pay_amount"`
	BuyerOpenID    string          `json:"buyer_open_id"`
	BuyerUserID    string          `json:"buyer_user_id"`
	BuyerLogonID   string          `json:"buyer_logon_id"`
	OpenID         string          `json:"open_id"`
	SendPayDate    string          `json:"send_pay_date"`
	PassbackParams string          `json:"passback_params"`
	StoreID        string          `json:"store_id"`
	UnpaidReason   string          `json:"unpaid_reason"`
	FundBillList   json.RawMessage `json:"fund_bill_list,omitempty"`
}

// Query 调用 alipay.trade.query 查询原订单状态。
func (s *Service) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	return endpoint.Call[QueryResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/trade/query", Body: req, Options: req.Options,
	})
}

package trade

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/internal/endpoint"
)

// JSAPIPayProductCode 是支付宝小程序 JSAPI 支付的产品码。
const JSAPIPayProductCode = "JSAPI_PAY"

// CreateRequest 创建统一收单交易。金额字段以人民币元的十进制字符串传入。
type CreateRequest struct {
	OutTradeNo           string             `json:"out_trade_no"`
	TotalAmount          string             `json:"total_amount"`
	Subject              string             `json:"subject"`
	ProductCode          string             `json:"product_code,omitempty"`
	BuyerOpenID          string             `json:"buyer_open_id,omitempty"`
	BuyerID              string             `json:"buyer_id,omitempty"`
	BuyerLogonID         string             `json:"buyer_logon_id,omitempty"`
	OpAppID              string             `json:"op_app_id,omitempty"`
	OpBuyerOpenID        string             `json:"op_buyer_open_id,omitempty"`
	SellerID             string             `json:"seller_id,omitempty"`
	NotifyURL            string             `json:"notify_url,omitempty"`
	Body                 string             `json:"body,omitempty"`
	StoreID              string             `json:"store_id,omitempty"`
	AlipayStoreID        string             `json:"alipay_store_id,omitempty"`
	OperatorID           string             `json:"operator_id,omitempty"`
	TerminalID           string             `json:"terminal_id,omitempty"`
	MerchantOrderNo      string             `json:"merchant_order_no,omitempty"`
	PassbackParams       string             `json:"passback_params,omitempty"`
	TimeExpire           string             `json:"time_expire,omitempty"`
	TimeoutExpress       string             `json:"timeout_express,omitempty"`
	DiscountableAmount   string             `json:"discountable_amount,omitempty"`
	UndiscountableAmount string             `json:"undiscountable_amount,omitempty"`
	GoodsDetail          []GoodsDetail      `json:"goods_detail,omitempty"`
	SubMerchant          *SubMerchant       `json:"sub_merchant,omitempty"`
	ExtendParams         *ExtendParams      `json:"extend_params,omitempty"`
	SettleInfo           json.RawMessage    `json:"settle_info,omitempty"`
	Options              client.CallOptions `json:"-"`
}

// CreateResponse 返回支付宝交易号和商户订单号。
type CreateResponse struct {
	TradeNo    string `json:"trade_no"`
	OutTradeNo string `json:"out_trade_no"`
}

// Create 调用 alipay.trade.create 创建交易。小程序可将 TradeNo 交给 my.tradePay。
func (s *Service) Create(ctx context.Context, req CreateRequest) (*CreateResponse, error) {
	return endpoint.Call[CreateResponse](ctx, s.client, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/trade/create", Body: req, Options: req.Options,
	})
}

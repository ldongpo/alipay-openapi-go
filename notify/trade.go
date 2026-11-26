package notify

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"

	"github.com/ldongpo/alipay-openapi-go/internal/protocol"
)

// Success 是商户处理成功后回复 JSAPI 支付通知的正文。
const Success = "success"

// TradeNotification 是已验签的 JSAPI 支付结果。金额以人民币元的十进制字符串表示。
type TradeNotification struct {
	NotifyID       string
	NotifyTime     string
	NotifyType     string
	AppID          string
	AuthAppID      string
	TradeNo        string
	OutTradeNo     string
	TradeStatus    string
	SellerID       string
	BuyerID        string
	BuyerOpenID    string
	TotalAmount    string
	ReceiptAmount  string
	BuyerPayAmount string
	GMTPayment     string
	PassbackParams string
	Values         url.Values // 验签后的字段副本，包含产品扩展字段和签名元数据。
}

// ParseTrade 从原始 JSAPI POST 表单读取支付通知并验签。该方法会消费请求体。
func (s *Service) ParseTrade(req *http.Request) (*TradeNotification, error) {
	if req == nil || req.Method != http.MethodPost || req.Body == nil {
		return nil, errors.New("alipay: expected a POST trade notification")
	}
	mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/x-www-form-urlencoded" {
		return nil, errors.New("alipay: expected a URL-encoded trade notification")
	}
	body, err := protocol.ReadLimited(req.Body, s.client.MaxResponseBytes())
	if err != nil {
		return nil, fmt.Errorf("alipay: read trade notification: %w", err)
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, fmt.Errorf("alipay: parse trade notification: %w", err)
	}
	return s.DecodeTrade(form)
}

// DecodeTrade 验证已解析的 POST 表单和所属应用，适用于已经解析请求的框架。
func (s *Service) DecodeTrade(form url.Values) (*TradeNotification, error) {
	if err := s.VerifyTrade(form); err != nil {
		return nil, err
	}
	if form.Get("app_id") != s.client.AppID() {
		return nil, errors.New("alipay: trade notification app ID does not match the client")
	}
	values := make(url.Values, len(form))
	for key, items := range form {
		values[key] = append([]string(nil), items...)
	}
	return &TradeNotification{
		NotifyID: form.Get("notify_id"), NotifyTime: form.Get("notify_time"), NotifyType: form.Get("notify_type"),
		AppID: form.Get("app_id"), AuthAppID: form.Get("auth_app_id"), TradeNo: form.Get("trade_no"),
		OutTradeNo: form.Get("out_trade_no"), TradeStatus: form.Get("trade_status"), SellerID: form.Get("seller_id"),
		BuyerID: form.Get("buyer_id"), BuyerOpenID: form.Get("buyer_open_id"), TotalAmount: form.Get("total_amount"),
		ReceiptAmount: form.Get("receipt_amount"), BuyerPayAmount: form.Get("buyer_pay_amount"),
		GMTPayment: form.Get("gmt_payment"), PassbackParams: form.Get("passback_params"), Values: values,
	}, nil
}

// VerifyTrade 按 JSAPI 表单规则验签。form 必须只包含解析后的 POST 请求体字段。
func (s *Service) VerifyTrade(form url.Values) error {
	return s.client.VerifyForm(form)
}

package integration

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ldongpo/alipay-openapi-go"
)

// TestTradeNotification 核对表单排序、解码、业务应用校验及重复字段拒绝。
func TestTradeNotification(t *testing.T) {
	key := testKey(t)
	client := requireClient(t, alipay.Config{AppID: "app", PrivateKey: key, AlipayPublicKey: &key.PublicKey})
	values := url.Values{
		"app_id": {"app"}, "notify_id": {"first"}, "out_trade_no": {"Order 1"},
		"subject": {"会员 A+B"}, "total_amount": {"20.30"}, "trade_no": {"T1"},
		"trade_status": {"TRADE_SUCCESS"}, "sign_type": {"RSA2"}, "empty": {""},
	}
	const plaintext = "app_id=app&notify_id=first&out_trade_no=Order 1&subject=会员 A+B&total_amount=20.30&trade_no=T1&trade_status=TRADE_SUCCESS"
	values.Set("sign", testSign(key, plaintext))
	makeRequest := func(form url.Values) *http.Request {
		request := httptest.NewRequest(http.MethodPost, "/notify?out_trade_no=bad", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
		return request
	}
	notify, err := client.ParseTradeNotification(makeRequest(values))
	if err != nil {
		t.Fatal(err)
	}
	if notify.NotifyID != "first" || notify.OutTradeNo != "Order 1" || notify.TradeStatus != "TRADE_SUCCESS" ||
		notify.TotalAmount != "20.30" || notify.Values.Get("subject") != "会员 A+B" {
		t.Fatalf("unexpected notification: %+v", notify)
	}

	result, err := client.Notify().ParseTrade(makeRequest(values))
	if err != nil || result.TradeNo != notify.TradeNo {
		t.Fatalf("notify service returned %+v, %v", result, err)
	}

	values.Set("total_amount", "2")
	if _, err := client.ParseTradeNotification(makeRequest(values)); !errors.Is(err, alipay.ErrInvalidSignature) {
		t.Fatalf("tampering should fail verification: %v", err)
	}
	values.Set("total_amount", "20.30")
	values.Add("subject", "duplicate")
	if err := client.VerifyTradeNotification(values); !errors.Is(err, alipay.ErrInvalidSignature) {
		t.Fatalf("duplicate form parameter was accepted: %v", err)
	}
	values.Set("subject", "会员 A+B")
	values.Set("app_id", "different")
	values.Set("sign", testSign(key, strings.Replace(plaintext, "app_id=app", "app_id=different", 1)))
	if _, err := client.DecodeTradeNotification(values); err == nil {
		t.Fatal("notification for a different app was accepted")
	}
}

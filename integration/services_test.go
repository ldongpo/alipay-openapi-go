package integration

import (
	"context"
	"net/http"
	"testing"

	alipay "github.com/ldongpo/alipay-openapi-go"
	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/mini"
	"github.com/ldongpo/alipay-openapi-go/oauth"
	"github.com/ldongpo/alipay-openapi-go/trade"
)

// TestServices 验证服务可通过根包访问，也可独立复用同一个通用客户端。
func TestServices(t *testing.T) {
	key := testKey(t)
	config := client.Config{
		AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey,
		HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			var body string
			switch req.URL.Path {
			case "/v3/alipay/system/oauth/token":
				body = `{"access_token":"T"}`
			case "/v3/alipay/trade/query":
				body = `{"trade_status":"TRADE_SUCCESS"}`
			case "/v3/alipay/open/mini/baseinfo/query":
				body = `{"app_name":"小程序"}`
			default:
				t.Fatalf("unexpected endpoint %s", req.URL.Path)
			}
			return fakeResponse(http.StatusOK, signedHeaders(key, body), body), nil
		})},
	}

	ctx := context.Background()
	entry := requireClient(t, config)
	token, err := entry.OAuth().Token(ctx, oauth.TokenRequest{GrantType: "authorization_code", Code: "C"})
	if err != nil || token.AccessToken != "T" {
		t.Fatalf("unexpected OAuth response %+v, %v", token, err)
	}
	order, err := entry.Trade().Query(ctx, alipay.TradeQueryRequest{OutTradeNo: "X"})
	if err != nil || order.TradeStatus != "TRADE_SUCCESS" {
		t.Fatalf("unexpected trade response %+v, %v", order, err)
	}
	info, err := entry.Mini().BaseInfo(ctx, client.CallOptions{})
	if err != nil || info.AppName != "小程序" {
		t.Fatalf("unexpected mini app response %+v, %v", info, err)
	}

	core, err := client.New(config)
	if err != nil {
		t.Fatal(err)
	}
	order, err = trade.New(core).Query(ctx, trade.QueryRequest{OutTradeNo: "X"})
	if err != nil || order.TradeStatus != "TRADE_SUCCESS" {
		t.Fatalf("unexpected standalone trade response %+v, %v", order, err)
	}
	info, err = mini.New(core).BaseInfo(ctx, client.CallOptions{})
	if err != nil || info.AppName != "小程序" {
		t.Fatalf("unexpected standalone mini app response %+v, %v", info, err)
	}
}

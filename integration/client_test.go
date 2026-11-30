package integration

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ldongpo/alipay-openapi-go"
)

// testKey 为协议测试生成一次性 RSA 密钥。
func testKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// testSign 模拟支付宝对独立构造的报文签名。
func testSign(key *rsa.PrivateKey, content string) string {
	digest := sha256.Sum256([]byte(content))
	raw, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		panic(err)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

// signedHeaders 模拟官方的 V3 响应签名字段。
func signedHeaders(key *rsa.PrivateKey, body string) http.Header {
	const timestamp = "1795678000123"
	const nonce = "gateway-nonce"
	header := make(http.Header)
	header.Set("Alipay-Timestamp", timestamp)
	header.Set("Alipay-Nonce", nonce)
	header.Set("Alipay-Signature", testSign(key, timestamp+"\n"+nonce+"\n"+body+"\n"))
	return header
}

// requireClient 创建测试用客户端，并在配置错误时终止用例。
func requireClient(t *testing.T, config alipay.Config) *alipay.Client {
	t.Helper()
	client, err := alipay.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// TestDoSignedRoundTrip 核对签名涵盖真实发送的 URI、JSON 字节和应用授权令牌。
func TestDoSignedRoundTrip(t *testing.T) {
	merchant, gateway := testKey(t), testKey(t)
	const response = "{ \"trade_no\": \"123456789\", \"out_trade_no\": \"O123\" }\n"
	initialServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
			return
		}
		const expectedURI = "/v3/alipay/custom/%E9%97%A8%E5%BA%97?q=a%20b%2Bc&q=%E4%B8%AD%E6%96%87"
		if req.RequestURI != expectedURI || req.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", req.Method, req.RequestURI)
		}
		if string(body) != `{"out_trade_no":"O123","subject":"小程序订单"}` {
			t.Errorf("unexpected body %s", body)
		}
		if req.Header.Get("Alipay-App-Auth-Token") != "test-app-token" ||
			req.Header.Get("Alipay-Request-Id") != "caller-request-id" ||
			req.Header.Get("X-Scenario") != "test" {
			t.Error("expected per-request headers")
		}
		header, signature, found := strings.Cut(req.Header.Get("Authorization"), ",sign=")
		const expectedScheme = "ALIPAY-SHA256withRSA "
		if !found || !strings.HasPrefix(header, expectedScheme) {
			t.Error("expected V3 Authorization header")
			return
		}
		auth := strings.TrimPrefix(header, expectedScheme)
		fields := regexp.MustCompile(`^app_id=test-app,nonce=[0-9a-f-]{36},timestamp=(\d{13})$`).FindStringSubmatch(auth)
		if fields == nil {
			t.Errorf("invalid authorization fields %s", auth)
			return
		}
		if _, err := strconv.ParseInt(fields[1], 10, 64); err != nil {
			t.Error(err)
		}
		expected := auth + "\nPOST\n" + expectedURI + "\n" + string(body) + "\ntest-app-token\n"
		if want := testSign(merchant, expected); signature != want {
			t.Error("signature differs from official V3 wire format")
		}
		for name, values := range signedHeaders(gateway, response) {
			w.Header()[name] = values
		}
		w.Header().Set("Alipay-Request-Id", "server-request-id")
		w.Header().Set("Alipay-Trace-Id", "server-trace-id")
		_, _ = io.WriteString(w, response)
	}))
	defer initialServer.Close()
	client := requireClient(t, alipay.Config{
		AppID: "test-app", PrivateKey: merchant, AlipayPublicKey: &gateway.PublicKey,
		BaseURL: initialServer.URL, HTTPClient: initialServer.Client(),
	})
	var output alipay.TradeCreateResponse
	meta, err := client.Do(context.Background(), alipay.Request{
		Method: http.MethodPost, Path: "/v3/alipay/custom/%E9%97%A8%E5%BA%97",
		Query: url.Values{"q": {"a b+c", "中文"}}, Header: http.Header{"X-Scenario": {"test"}},
		Body:    map[string]string{"subject": "小程序订单", "out_trade_no": "O123"},
		Options: alipay.CallOptions{AppAuthToken: "test-app-token", RequestID: "caller-request-id"},
	}, &output)
	if err != nil {
		t.Fatal(err)
	}
	if !meta.Verified || meta.RequestID != "server-request-id" || meta.TraceID != "server-trace-id" ||
		output.TradeNo != "123456789" || output.OutTradeNo != "O123" {
		t.Fatalf("unexpected response: %+v %+v", meta, output)
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

// RoundTrip 执行测试自定义的 HTTP 传输。
func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// fakeResponse 构造不访问网络的 HTTP 响应。
func fakeResponse(status int, headers http.Header, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: headers, Body: io.NopCloser(strings.NewReader(body))}
}

// TestDoResponseErrors 核对有签名与无签名的错误，以及篡改响应和空响应的处理。
func TestDoResponseErrors(t *testing.T) {
	key := testKey(t)
	const goodBody = `{"value":"good"}`
	const failedBody = `{"code":"INVALID_PARAMETER","message":"failed","sub_code":"ORDER","sub_msg":"detail","trace_id":"trace-body"}`
	tests := []struct {
		name     string
		status   int
		body     string
		signBody string
		sign     bool
		want     error
		api      bool
		verified bool
	}{
		{name: "signed error", status: 400, body: failedBody, signBody: failedBody, sign: true, api: true, verified: true},
		{name: "unsigned gateway error", status: 503, body: "<html>Unavailable</html>", api: true},
		{name: "unsigned success", status: 200, body: goodBody, want: alipay.ErrInvalidSignature},
		{name: "tampered success", status: 200, body: `{"value":"bad"}`, signBody: goodBody, sign: true, want: alipay.ErrInvalidSignature},
		{name: "tampered error", status: 400, body: failedBody, signBody: goodBody, sign: true, want: alipay.ErrInvalidSignature},
		{name: "verified success", status: 200, body: goodBody, signBody: goodBody, sign: true, verified: true},
		{name: "204 no content", status: 204},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			header := make(http.Header)
			if tc.sign {
				header = signedHeaders(key, tc.signBody)
			}
			client := requireClient(t, alipay.Config{AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey,
				HTTPClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
					return fakeResponse(tc.status, header, tc.body), nil
				})},
			})
			var out map[string]string
			meta, err := client.Do(context.Background(), alipay.Request{Method: "GET", Path: "/v3/test"}, &out)
			var api *alipay.APIError
			if tc.api {
				if !errors.As(err, &api) || api.StatusCode != tc.status || api.Verified != tc.verified {
					t.Fatalf("expected API error, got %T %v", err, err)
				}
				if tc.status == 400 && (api.Code != "INVALID_PARAMETER" || api.SubCode != "ORDER" || api.SubMessage != "detail" || api.TraceID != "trace-body" || api.Message != "failed") {
					t.Fatalf("error fields missing: %+v", api)
				}
			} else if !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
			if meta == nil || meta.Verified != tc.verified {
				t.Fatalf("incorrect verification state: %+v", meta)
			}
			if !meta.BodyComplete || meta.Body() != tc.body || client.Body() != tc.body {
				t.Fatal("original response body was not retained")
			}
			if err != nil {
				var bodyError interface{ Body() string }
				if !errors.As(err, &bodyError) || bodyError.Body() != tc.body || strings.Contains(err.Error(), tc.body) {
					t.Fatal("response body must be available explicitly without appearing in the error text")
				}
			}
			if err != nil && out != nil {
				t.Errorf("untrusted response reached target: %+v", out)
			}
		})
	}
}

// TestDoLimitRedirectAndCredentials 检查超限、重定向、上下文与 URL 中的凭据。
func TestDoLimitRedirectAndCredentials(t *testing.T) {
	key := testKey(t)
	const secret = "token-not-for-errors"
	config := alipay.Config{AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey, MaxResponseBytes: 10}
	calls := 0
	config.HTTPClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.Query().Get("auth_token") == secret {
			return nil, context.DeadlineExceeded
		}
		switch req.URL.Path {
		case "/v3/oversize":
			return fakeResponse(http.StatusOK, nil, "01234567890"), nil
		default:
			return fakeResponse(http.StatusTemporaryRedirect, http.Header{"Location": {"https://outside.example/v3/target"}}, ""), nil
		}
	})}
	client := requireClient(t, config)
	meta, err := client.Do(context.Background(), alipay.Request{Method: "GET", Path: "/v3/oversize"}, nil)
	if !errors.Is(err, alipay.ErrBodyTooLarge) {
		t.Fatalf("expected size error, got %v", err)
	}
	if meta.BodyComplete || meta.Body() != "0123456789" || client.Body() != meta.Body() {
		t.Fatal("oversized response should preserve only the configured prefix")
	}
	_, err = client.Do(context.Background(), alipay.Request{Method: "GET", Path: "/v3/redirect"}, nil)
	var api *alipay.APIError
	if !errors.As(err, &api) || api.StatusCode != 307 || calls != 2 {
		t.Fatalf("redirect was not returned as an error: calls=%d, err=%v", calls, err)
	}
	_, err = client.UserInfo(context.Background(), secret, alipay.CallOptions{})
	if !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), secret) {
		t.Fatalf("transport error lost its cause or leaked credentials: %v", err)
	}
	for _, path := range []string{"https://outside.example/v3/target", "/v3/%2e%2e/target", "/v3/test?var=1"} {
		if _, err := client.Do(context.Background(), alipay.Request{Method: "GET", Path: path}, nil); err == nil {
			t.Errorf("expected path validation for %q", path)
		}
	}
	if calls != 3 {
		t.Errorf("invalid targets reached transport: %d calls", calls)
	}
}

// TestTypedDecodeResponseBody 保留字段类型变化时的原始响应，并在无响应的调用后清空客户端快照。
func TestTypedDecodeResponseBody(t *testing.T) {
	key := testKey(t)
	const raw = "{ \"app_auth_token\": \"secret-fixture\", \"user_id\": [123], \"new_field\":true }\n"
	transport := transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/v3/no-response" {
			return nil, context.DeadlineExceeded
		}
		return fakeResponse(http.StatusOK, signedHeaders(key, raw), raw), nil
	})
	client := requireClient(t, alipay.Config{AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey,
		HTTPClient: &http.Client{Transport: transport},
	})
	ctx := context.Background()
	_, err := client.AppAuthToken(ctx, alipay.AppAuthTokenRequest{GrantType: "refresh_token", RefreshToken: "test-refresh"})
	var typeError *json.UnmarshalTypeError
	if !errors.As(err, &typeError) || !strings.HasSuffix(typeError.Field, "user_id") {
		t.Fatalf("expected typed decoding failure, got %v", err)
	}
	var bodyError interface{ Body() string }
	if !errors.As(err, &bodyError) || bodyError.Body() != raw || client.Body() != raw {
		t.Fatal("typed decoding error did not retain the original body")
	}
	if strings.Contains(err.Error(), "secret-fixture") {
		t.Fatal("error text exposed the response body")
	}
	meta, err := client.Do(ctx, alipay.Request{Method: http.MethodGet, Path: "/v3/no-response"}, nil)
	if !errors.Is(err, context.DeadlineExceeded) || meta != nil || client.Body() != "" || bodyError.Body() != raw {
		t.Fatal("transport failure did not clear the latest body or mutated the earlier response")
	}
}

type interruptedBody struct{}

// Read 模拟平台发送一部分正文后断开连接。
func (interruptedBody) Read(p []byte) (int, error) {
	return copy(p, `{"partial":`), io.ErrUnexpectedEOF
}

// TestDoIncompleteResponseBody 核对响应读取中断后仍可取得已收到的正文前缀。
func TestDoIncompleteResponseBody(t *testing.T) {
	key := testKey(t)
	client := requireClient(t, alipay.Config{AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey,
		HTTPClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(interruptedBody{})}, nil
		})},
	})
	meta, err := client.Do(context.Background(), alipay.Request{Method: http.MethodGet, Path: "/v3/test"}, nil)
	var bodyError interface{ Body() string }
	if !errors.Is(err, io.ErrUnexpectedEOF) || !errors.As(err, &bodyError) {
		t.Fatalf("expected body read error, got %v", err)
	}
	if meta.BodyComplete || meta.Verified || meta.Body() != `{"partial":` || bodyError.Body() != meta.Body() || client.Body() != meta.Body() {
		t.Fatal("incomplete response prefix was lost or marked complete")
	}
}

// TestConcurrentResponseBody 确认并发请求能分别读取自己的完整响应。
func TestConcurrentResponseBody(t *testing.T) {
	key := testKey(t)
	client := requireClient(t, alipay.Config{AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey,
		HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			raw := fmt.Sprintf(`{"path":%q}`, req.URL.Path)
			return fakeResponse(http.StatusOK, signedHeaders(key, raw), raw), nil
		})},
	})
	paths := []string{"/v3/first", "/v3/second", "/v3/third", "/v3/fourth"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			meta, err := client.Do(context.Background(), alipay.Request{Method: http.MethodGet, Path: path}, nil)
			if err != nil || meta.Body() != fmt.Sprintf(`{"path":%q}`, path) {
				t.Fatalf("response does not match %s: %v", path, err)
			}
			if client.Body() == "" {
				t.Fatal("completed call should leave a body snapshot")
			}
		})
	}
}

// TestTypedEndpoints 验证类型化方法的路径、业务参数和身份选项。
func TestTypedEndpoints(t *testing.T) {
	key := testKey(t)
	type endpoint struct {
		method, path, expected, response string
		call                             func(*alipay.Client) error
	}
	ctx := context.Background()
	opts := alipay.CallOptions{AppAuthToken: "authorized"}
	cases := []endpoint{
		{"POST", "/v3/alipay/system/oauth/token", `"grant_type":"authorization_code"`, `{"access_token":"T","open_id":"O","expires_in":"3600","re_expires_in":2592000}`, func(c *alipay.Client) error {
			token, err := c.OAuthToken(ctx, alipay.OAuthTokenRequest{GrantType: "authorization_code", Code: "C", Options: opts})
			if err == nil && (token.AccessToken != "T" || token.OpenID != "O" || token.ExpiresIn != "3600" || token.ReExpiresIn != "2592000") {
				t.Errorf("unexpected token %+v", token)
			}
			return err
		}},
		{"POST", "/v3/alipay/open/auth/token/app", `"grant_type":"refresh_token"`, `{"app_auth_token":"A","app_refresh_token":"R","auth_app_id":"1001","expires_in":0,"re_expires_in":31536000,"tokens":[{"auth_app_id":"1002","expires_in":"3600","re_expires_in":9007199254740993}]}`, func(c *alipay.Client) error {
			token, err := c.AppAuthToken(ctx, alipay.AppAuthTokenRequest{GrantType: "refresh_token", RefreshToken: "previous", Options: opts})
			if err != nil {
				return err
			}
			if token.AppAuthToken != "A" || token.AppRefreshToken != "R" || token.AuthAppID != "1001" ||
				token.ExpiresIn != "0" || token.ReExpiresIn != "31536000" || len(token.Tokens) != 1 ||
				token.Tokens[0].AuthAppID != "1002" || token.Tokens[0].ExpiresIn != "3600" || token.Tokens[0].ReExpiresIn != "9007199254740993" {
				t.Errorf("应用授权响应字段错误: %+v", token)
			}
			return nil
		}},
		{"POST", "/v3/alipay/trade/create", `"total_amount":"1.02"`, `{"trade_no":"T"}`, func(c *alipay.Client) error {
			_, err := c.TradeCreate(ctx, alipay.TradeCreateRequest{OutTradeNo: "X", TotalAmount: "1.02", Subject: "订单", Options: opts})
			return err
		}},
		{"POST", "/v3/alipay/trade/query", `"out_trade_no":"X"`, `{"trade_status":"TRADE_SUCCESS"}`, func(c *alipay.Client) error {
			_, err := c.TradeQuery(ctx, alipay.TradeQueryRequest{OutTradeNo: "X", Options: opts})
			return err
		}},
		{"POST", "/v3/alipay/trade/refund", `"refund_amount":"1.00"`, `{"refund_fee":"1.00"}`, func(c *alipay.Client) error {
			_, err := c.TradeRefund(ctx, alipay.TradeRefundRequest{TradeNo: "T", RefundAmount: "1.00", Options: opts})
			return err
		}},
		{"POST", "/v3/alipay/trade/fastpay/refund/query", `"out_request_no":"R"`, `{"refund_status":"REFUND_SUCCESS"}`, func(c *alipay.Client) error {
			_, err := c.TradeRefundQuery(ctx, alipay.TradeRefundQueryRequest{TradeNo: "T", OutRequestNo: "R", Options: opts})
			return err
		}},
		{"POST", "/v3/alipay/trade/close", `"trade_no":"T"`, `{"trade_no":"T"}`, func(c *alipay.Client) error {
			_, err := c.TradeClose(ctx, alipay.TradeCloseRequest{TradeNo: "T", Options: opts})
			return err
		}},
		{"GET", "/v3/alipay/open/mini/baseinfo/query", "", `{"app_name":"小程序"}`, func(c *alipay.Client) error {
			_, err := c.MiniBaseInfo(ctx, opts)
			return err
		}},
		{"POST", "/v3/alipay/open/app/qrcode/create", `"url_param":"pages/index/index"`, `{"qr_code_url":"https://example.test/qr"}`, func(c *alipay.Client) error {
			_, err := c.MiniCreateQRCode(ctx, alipay.MiniQRCodeRequest{URLParam: "pages/index/index", Describe: "首页", Options: opts})
			return err
		}},
		{"POST", "/v3/alipay/open/app/mini/templatemessage/send", `"to_open_id":"O"`, "{}", func(c *alipay.Client) error {
			return c.MiniSendTemplateMessage(ctx, alipay.MiniTemplateMessageRequest{UserTemplateID: "M", Data: "{}", ToOpenID: "O", Options: opts})
		}},
		{"POST", "/v3/alipay/user/info/share?auth_token=test%2Btoken", "", `{"open_id":"O"}`, func(c *alipay.Client) error {
			_, err := c.UserInfo(ctx, "test+token", opts)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			client := requireClient(t, alipay.Config{AppID: "test", PrivateKey: key, AlipayPublicKey: &key.PublicKey,
				HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != tc.method || req.URL.RequestURI() != tc.path || req.Header.Get("alipay-app-auth-token") != "authorized" {
						return nil, fmt.Errorf("unexpected request %s %s", req.Method, req.URL.RequestURI())
					}
					if tc.expected != "" {
						body, err := io.ReadAll(req.Body)
						if err != nil {
							return nil, err
						}
						if !json.Valid(body) || !strings.Contains(string(body), tc.expected) || strings.Contains(string(body), "authorized") {
							t.Errorf("unexpected JSON body: %s", body)
						}
					} else if req.Body != nil && req.Body != http.NoBody {
						t.Error("request unexpectedly has a body")
					}
					return fakeResponse(http.StatusOK, signedHeaders(key, tc.response), tc.response), nil
				})},
			})
			if err := tc.call(client); err != nil {
				t.Fatal(err)
			}
		})
	}
}

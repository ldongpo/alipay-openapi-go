// Package client 提供支付宝 OpenAPI V3 的通用 HTTP 客户端。
package client

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ldongpo/alipay-openapi-go/internal/protocol"
)

const (
	// ProductionURL 是支付宝开放平台 V3 正式网关。
	ProductionURL = "https://openapi.alipay.com"
	// SandboxURL 是支付宝开放平台 V3 沙箱网关。
	SandboxURL = "https://openapi-sandbox.dl.alipaydev.com"

	defaultMaxResponseBytes = 16 << 20
)

// Config 配置一个应用的网关和加验签凭据。构造后请只读使用密钥及 HTTP 传输配置。
type Config struct {
	AppID            string
	PrivateKey       *rsa.PrivateKey
	AlipayPublicKey  *rsa.PublicKey     // 普通公钥模式
	Certificates     *CertificateConfig // 公钥证书模式
	BaseURL          string             // 默认 ProductionURL，填写 HTTPS 网关的源地址。
	HTTPClient       *http.Client       // 默认总超时 15 秒，复用传入客户端的 Transport。
	MaxResponseBytes int64              // 零值使用 16 MiB，覆盖 API 响应和请求体形式的通知。
}

// Client 是国内支付宝 OpenAPI V3 客户端，可供多个 goroutine 并发使用。
type Client struct {
	appID            string
	privateKey       *rsa.PrivateKey
	publicKey        *rsa.PublicKey
	appCertSN        string
	rootCertSN       string
	alipayCertKeys   map[string]*rsa.PublicKey
	baseURL          url.URL
	httpClient       *http.Client
	maxResponseBytes int64
	lastResponse     atomic.Pointer[Response]
}

// New 校验配置并创建客户端。普通公钥模式与证书模式二选一。
func New(config Config) (*Client, error) {
	if !tokenText(config.AppID) || strings.ContainsAny(config.AppID, ",=") {
		return nil, errors.New("alipay: invalid app ID")
	}
	if config.PrivateKey == nil || !validRSAKey(&config.PrivateKey.PublicKey) {
		return nil, errors.New("alipay: an RSA private key of at least 2048 bits is required")
	}
	if err := config.PrivateKey.Validate(); err != nil {
		return nil, fmt.Errorf("alipay: invalid private key: %w", err)
	}
	if (config.AlipayPublicKey == nil) == (config.Certificates == nil) {
		return nil, errors.New("alipay: configure either the Alipay public key or certificates")
	}
	if config.AlipayPublicKey != nil && !validRSAKey(config.AlipayPublicKey) {
		return nil, errors.New("alipay: the Alipay public key must be RSA and at least 2048 bits")
	}

	base := config.BaseURL
	if base == "" {
		base = ProductionURL
	}
	origin, err := url.Parse(base)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" ||
		origin.User != nil || origin.Opaque != "" || origin.RawQuery != "" || origin.ForceQuery ||
		strings.Contains(base, "#") || (origin.EscapedPath() != "" && origin.EscapedPath() != "/") {
		return nil, errors.New("alipay: base URL must be an HTTPS origin")
	}

	limit := config.MaxResponseBytes
	if limit < 0 || limit == math.MaxInt64 {
		return nil, errors.New("alipay: invalid response size limit")
	}
	if limit == 0 {
		limit = defaultMaxResponseBytes
	}
	httpClient := http.Client{Timeout: 15 * time.Second}
	if config.HTTPClient != nil {
		httpClient = *config.HTTPClient
	}
	// 签名绑定访问路径，重定向后需要重新构造和签名请求。
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	client := &Client{
		appID: config.AppID, privateKey: config.PrivateKey, publicKey: config.AlipayPublicKey,
		baseURL: *origin, httpClient: &httpClient, maxResponseBytes: limit,
	}
	if config.Certificates != nil {
		if err := client.configureCertificates(config.Certificates); err != nil {
			return nil, err
		}
	}
	return client, nil
}

// AppID 返回该客户端配置的支付宝应用 ID。
func (c *Client) AppID() string {
	return c.appID
}

// MaxResponseBytes 返回用于读取 API 响应和支付通知的字节上限。
func (c *Client) MaxResponseBytes() int64 {
	return c.maxResponseBytes
}

// Body 返回最近完成的 Do 调用读取的响应正文。并发调用时请使用单次调用的 Response.Body。
func (c *Client) Body() string {
	return c.lastResponse.Load().Body()
}

// CallOptions 是可用于通用和类型化调用的单次请求选项。
type CallOptions struct {
	AppAuthToken string // 代商户调用时传入其应用授权令牌。
	RequestID    string // 可选的 alipay-request-id 请求头。
}

// Request 描述一个 OpenAPI V3 JSON 请求。Path 使用以 /v3/ 开头的路径，查询参数通过 Query 传入。
type Request struct {
	Method  string
	Path    string
	Query   url.Values
	Header  http.Header // 可选的产品自定义请求头，协议签名字段由客户端设置。
	Body    any         // 使用 encoding/json 编码，nil 表示省略请求体。
	Options CallOptions
}

// Response 保留单次请求的 HTTP 元数据和响应正文。Verified 表示原始响应体已通过支付宝签名验证。
type Response struct {
	StatusCode   int
	Header       http.Header
	RequestID    string
	TraceID      string
	Verified     bool
	BodyComplete bool // 正文已完整读取。为 false 时 Body 至多包含已读取的前缀。
	rawBody      string
}

// Body 返回网关响应原文，保留空白、字段顺序和未识别字段。
func (r *Response) Body() string {
	if r == nil {
		return ""
	}
	return r.rawBody
}

// Do 执行请求并在验签后将成功响应解码到 out。传入 nil 可省略解码。
// HTTP 异常可以通过 errors.As 提取 *APIError，签名异常可以通过 errors.Is 识别。
// 收到 HTTP 响应后即保留正文，即使后续读取、验签或解码失败。
func (c *Client) Do(ctx context.Context, call Request, out any) (*Response, error) {
	var result *Response
	defer func() { c.lastResponse.Store(result) }()
	if ctx == nil {
		return nil, errors.New("alipay: nil context")
	}
	target, err := c.requestURL(call.Path, call.Query)
	if err != nil {
		return nil, err
	}
	if call.Method == "" {
		return nil, errors.New("alipay: HTTP method is required")
	}
	var payload []byte
	if call.Body != nil {
		payload, err = json.Marshal(call.Body)
		if err != nil {
			return nil, fmt.Errorf("alipay: encode request: %w", err)
		}
	}
	req, err := http.NewRequestWithContext(ctx, call.Method, target.String(), bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("alipay: build request: %w", err)
	}
	for name, values := range call.Header {
		switch strings.ToLower(name) {
		case "authorization", "alipay-app-auth-token", "alipay-request-id", "alipay-root-cert-sn",
			"host", "content-length", "transfer-encoding", "content-type":
			return nil, errors.New("alipay: custom header conflicts with a protocol header")
		}
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if err := c.authorize(req, payload, call.Options); err != nil {
		return nil, err
	}
	response, err := c.httpClient.Do(req)
	if err != nil {
		// url.Error 的 URL 可能包含接口要求在查询参数中传递的访问令牌。
		var requestError *url.Error
		if errors.As(err, &requestError) {
			err = requestError.Err
		}
		return nil, fmt.Errorf("alipay: send request: %w", err)
	}
	defer response.Body.Close()

	result = &Response{
		StatusCode: response.StatusCode,
		Header:     response.Header.Clone(),
		RequestID:  response.Header.Get("alipay-request-id"),
		TraceID:    response.Header.Get("alipay-trace-id"),
	}
	if result.RequestID == "" {
		result.RequestID = call.Options.RequestID
	}
	body, err := protocol.ReadLimited(response.Body, c.maxResponseBytes)
	result.rawBody = string(body)
	result.BodyComplete = err == nil
	if err != nil {
		return result, &responseError{fmt.Errorf("alipay: read response: %w", err), result}
	}
	success := response.StatusCode >= 200 && response.StatusCode < 300
	signed := hasResponseSignature(response.Header)
	if signed || (success && (response.StatusCode != http.StatusNoContent || len(body) != 0)) {
		if err := c.VerifyResponse(response.Header, body); err != nil {
			return result, &responseError{err, result}
		}
		result.Verified = true
	}
	if !success {
		return result, newAPIError(result, body)
	}
	if out != nil && len(body) != 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return result, &responseError{fmt.Errorf("alipay: decode response: %w", err), result}
		}
	}
	return result, nil
}

// requestURL 将调用路径和查询参数限定在配置的网关上。
func (c *Client) requestURL(path string, query url.Values) (url.URL, error) {
	rel, err := url.ParseRequestURI(path)
	if err != nil || !strings.HasPrefix(path, "/v3/") || !strings.HasPrefix(rel.Path, "/v3/") ||
		rel.IsAbs() || rel.Host != "" || strings.ContainsAny(path, "?#") {
		return url.URL{}, errors.New("alipay: path must begin with /v3/ and contain no query or fragment")
	}
	for _, part := range strings.Split(rel.Path, "/") {
		if part == "." || part == ".." {
			return url.URL{}, errors.New("alipay: dot segments are not allowed in the API path")
		}
	}
	target := c.baseURL
	target.Path, target.RawPath = rel.Path, rel.RawPath
	target.RawQuery = strings.ReplaceAll(query.Encode(), "+", "%20")
	return target, nil
}

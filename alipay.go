package alipay

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"net/http"
	"net/url"

	"github.com/ldongpo/alipay-openapi-go/client"
	"github.com/ldongpo/alipay-openapi-go/mini"
	"github.com/ldongpo/alipay-openapi-go/notify"
	"github.com/ldongpo/alipay-openapi-go/oauth"
	"github.com/ldongpo/alipay-openapi-go/trade"
)

const (
	// ProductionURL 是支付宝开放平台 V3 正式网关。
	ProductionURL = client.ProductionURL
	// SandboxURL 是支付宝开放平台 V3 沙箱网关。
	SandboxURL = client.SandboxURL

	JSAPIPayProductCode = trade.JSAPIPayProductCode
	NotificationSuccess = notify.Success
)

var (
	// ErrInvalidSignature 表示签名缺失、无法匹配支付宝公钥或验签失败。
	ErrInvalidSignature = client.ErrInvalidSignature
	// ErrBodyTooLarge 表示报文超过配置的读取上限。
	ErrBodyTooLarge = client.ErrBodyTooLarge
)

type (
	Config            = client.Config
	CertificateConfig = client.CertificateConfig
	CallOptions       = client.CallOptions
	Request           = client.Request
	Response          = client.Response
	APIError          = client.APIError

	OAuthTokenRequest    = oauth.TokenRequest
	OAuthTokenResponse   = oauth.TokenResponse
	AppAuthTokenRequest  = oauth.AppAuthTokenRequest
	AppAuthTokenResponse = oauth.AppAuthTokenResponse
	AppAuthTokenDetail   = oauth.AppAuthTokenDetail
	UserInfoResponse     = oauth.UserInfoResponse

	TradeCreateRequest       = trade.CreateRequest
	TradeCreateResponse      = trade.CreateResponse
	TradeQueryRequest        = trade.QueryRequest
	TradeQueryResponse       = trade.QueryResponse
	TradeRefundRequest       = trade.RefundRequest
	TradeRefundResponse      = trade.RefundResponse
	TradeRefundQueryRequest  = trade.RefundQueryRequest
	TradeRefundQueryResponse = trade.RefundQueryResponse
	TradeCloseRequest        = trade.CloseRequest
	TradeCloseResponse       = trade.CloseResponse
	GoodsDetail              = trade.GoodsDetail
	SubMerchant              = trade.SubMerchant
	ExtendParams             = trade.ExtendParams

	MiniBaseInfoResponse       = mini.BaseInfoResponse
	MiniQRCodeRequest          = mini.QRCodeRequest
	MiniQRCodeResponse         = mini.QRCodeResponse
	MiniTemplateMessageRequest = mini.TemplateMessageRequest

	TradeNotification = notify.TradeNotification
)

// Client 将通用调用和各业务服务绑定到同一应用配置，可供多个 goroutine 并发使用。
type Client struct {
	core   *client.Client
	oauth  *oauth.Service
	trade  *trade.Service
	mini   *mini.Service
	notify *notify.Service
}

// NewClient 校验配置并创建客户端。
func NewClient(config Config) (*Client, error) {
	core, err := client.New(config)
	if err != nil {
		return nil, err
	}
	return &Client{
		core:   core,
		oauth:  oauth.New(core),
		trade:  trade.New(core),
		mini:   mini.New(core),
		notify: notify.New(core),
	}, nil
}

// Do 执行 OpenAPI V3 JSON 请求，并对成功响应先验签再解码。
func (c *Client) Do(ctx context.Context, request Request, out any) (*Response, error) {
	return c.core.Do(ctx, request, out)
}

// Body 返回最近完成的通用或类型化 HTTP 调用读取的响应正文。
// 同一个客户端并发调用时，使用当前 Response.Body 或从错误链取得该次响应正文。
func (c *Client) Body() string {
	return c.core.Body()
}

// VerifyResponse 校验 V3 响应签名。body 必须是未修改的报文字节。
func (c *Client) VerifyResponse(header http.Header, body []byte) error {
	return c.core.VerifyResponse(header, body)
}

// OAuth 返回用户授权、应用授权和用户资料服务。
func (c *Client) OAuth() *oauth.Service {
	return c.oauth
}

// Trade 返回交易和退款服务。
func (c *Client) Trade() *trade.Service {
	return c.trade
}

// Mini 返回小程序服务。
func (c *Client) Mini() *mini.Service {
	return c.mini
}

// Notify 返回异步通知验签服务。
func (c *Client) Notify() *notify.Service {
	return c.notify
}

// OAuthToken 换取用户访问令牌。同 OAuth().Token。
func (c *Client) OAuthToken(ctx context.Context, req OAuthTokenRequest) (*OAuthTokenResponse, error) {
	return c.oauth.Token(ctx, req)
}

// AppAuthToken 换取应用授权令牌。同 OAuth().AppAuthToken。
func (c *Client) AppAuthToken(ctx context.Context, req AppAuthTokenRequest) (*AppAuthTokenResponse, error) {
	return c.oauth.AppAuthToken(ctx, req)
}

// UserInfo 查询用户授权资料。同 OAuth().UserInfo。
func (c *Client) UserInfo(ctx context.Context, accessToken string, opts CallOptions) (*UserInfoResponse, error) {
	return c.oauth.UserInfo(ctx, accessToken, opts)
}

// TradeCreate 创建交易。同 Trade().Create。
func (c *Client) TradeCreate(ctx context.Context, req TradeCreateRequest) (*TradeCreateResponse, error) {
	return c.trade.Create(ctx, req)
}

// TradeQuery 查询交易。同 Trade().Query。
func (c *Client) TradeQuery(ctx context.Context, req TradeQueryRequest) (*TradeQueryResponse, error) {
	return c.trade.Query(ctx, req)
}

// TradeRefund 发起退款。同 Trade().Refund。
func (c *Client) TradeRefund(ctx context.Context, req TradeRefundRequest) (*TradeRefundResponse, error) {
	return c.trade.Refund(ctx, req)
}

// TradeRefundQuery 查询退款。同 Trade().RefundQuery。
func (c *Client) TradeRefundQuery(ctx context.Context, req TradeRefundQueryRequest) (*TradeRefundQueryResponse, error) {
	return c.trade.RefundQuery(ctx, req)
}

// TradeClose 关闭交易。同 Trade().Close。
func (c *Client) TradeClose(ctx context.Context, req TradeCloseRequest) (*TradeCloseResponse, error) {
	return c.trade.Close(ctx, req)
}

// MiniBaseInfo 查询小程序基础信息。同 Mini().BaseInfo。
func (c *Client) MiniBaseInfo(ctx context.Context, opts CallOptions) (*MiniBaseInfoResponse, error) {
	return c.mini.BaseInfo(ctx, opts)
}

// MiniCreateQRCode 生成小程序二维码。同 Mini().CreateQRCode。
func (c *Client) MiniCreateQRCode(ctx context.Context, req MiniQRCodeRequest) (*MiniQRCodeResponse, error) {
	return c.mini.CreateQRCode(ctx, req)
}

// MiniSendTemplateMessage 发送小程序模板消息。同 Mini().SendTemplateMessage。
func (c *Client) MiniSendTemplateMessage(ctx context.Context, req MiniTemplateMessageRequest) error {
	return c.mini.SendTemplateMessage(ctx, req)
}

// ParseTradeNotification 读取并验证支付通知。同 Notify().ParseTrade。
func (c *Client) ParseTradeNotification(req *http.Request) (*TradeNotification, error) {
	return c.notify.ParseTrade(req)
}

// DecodeTradeNotification 验证已解析的支付通知及其所属应用。同 Notify().DecodeTrade。
func (c *Client) DecodeTradeNotification(form url.Values) (*TradeNotification, error) {
	return c.notify.DecodeTrade(form)
}

// VerifyTradeNotification 验证支付通知表单签名。同 Notify().VerifyTrade。
func (c *Client) VerifyTradeNotification(form url.Values) error {
	return c.notify.VerifyTrade(form)
}

// ParsePrivateKey 解析应用 RSA 私钥。
func ParsePrivateKey(data []byte) (*rsa.PrivateKey, error) {
	return client.ParsePrivateKey(data)
}

// ParsePublicKey 解析支付宝 RSA 公钥。
func ParsePublicKey(data []byte) (*rsa.PublicKey, error) {
	return client.ParsePublicKey(data)
}

// ParseCertificates 解析一组 X.509 证书。
func ParseCertificates(data []byte) ([]*x509.Certificate, error) {
	return client.ParseCertificates(data)
}

// CertificateSN 计算支付宝证书序列号。
func CertificateSN(certificate *x509.Certificate) (string, error) {
	return client.CertificateSN(certificate)
}

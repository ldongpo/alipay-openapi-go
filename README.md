# 支付宝 OpenAPI V3 Go SDK

国内支付宝开放平台 OpenAPI V3 的非官方 Go SDK。模块为 `github.com/ldongpo/alipay-openapi-go`，包名为 `alipay`。最低 Go 版本为 1.22，依赖 Go 标准库。

## v0.1.1

用户授权和应用授权响应的 `expires_in`、`re_expires_in` 兼容 JSON 数字和字符串，包括应用授权的 `tokens` 批量明细。Go 字段仍为 `string`，单位为秒。应用授权接口同时支持首次换码和 `refresh_token` 刷新。

## v0.1.0

以根包的 `alipay.NewClient` 创建客户端，各业务服务共享该客户端的应用配置和 HTTP 传输。

| 目录 | 职责 | 入口 |
| --- | --- | --- |
| `client/` | HTTP 调用、请求签名、响应验签、密钥与证书、错误解析 | `Client.Do` |
| `oauth/` | 用户授权、应用授权及用户资料 | `OAuth().Token`、`OAuth().AppAuthToken`、`OAuth().UserInfo` |
| `trade/` | 下单、查单、退款、查退款、关闭交易 | `Trade().Create`、`Trade().Query`、`Trade().Refund`、`Trade().RefundQuery`、`Trade().Close` |
| `mini/` | 小程序基础信息、推广二维码及模板消息 | `Mini().BaseInfo`、`Mini().CreateQRCode`、`Mini().SendTemplateMessage` |
| `notify/` | JSAPI 异步支付通知解析与验签 | `Notify().ParseTrade`、`Notify().DecodeTrade`、`Notify().VerifyTrade` |
| `internal/` | RSA2、报文大小限制和类型化响应处理 | SDK 内部共用 |
| `integration/` | 请求签名、响应验签、业务接口与通知回归测试 | `go test ./...` |

各业务子包也可以独立导入。例如，用 `client.New` 创建通用客户端后传给 `trade.New`，即可使用交易服务。根包同时保留 `TradeCreate`、`OAuthToken` 等便捷方法和原有请求类型。代商户调用时，通过每次调用的 `CallOptions.AppAuthToken` 传入对应商户的授权令牌。

本版通用客户端支持 V3 JSON 报文。接口内容 AES 加密、文件上传和下载需要对应的报文协议。

## 创建客户端

普通公钥模式使用应用私钥和支付宝公钥。两者可从本地文件或密钥管理服务读入。

```go
import "github.com/ldongpo/alipay-openapi-go"

func newClient(appID string, appPrivateKey, alipayPublicKey []byte) (*alipay.Client, error) {
    privateKey, err := alipay.ParsePrivateKey(appPrivateKey)
    if err != nil {
        return nil, err
    }
    publicKey, err := alipay.ParsePublicKey(alipayPublicKey)
    if err != nil {
        return nil, err
    }
    return alipay.NewClient(alipay.Config{
        AppID:           appID,
        PrivateKey:      privateKey,
        AlipayPublicKey: publicKey,
        BaseURL:         alipay.SandboxURL,
    })
}
```

正式环境使用 `alipay.ProductionURL`，也是 `BaseURL` 的默认值。公钥证书模式使用 `ParseCertificates` 读取应用公钥证书、支付宝公钥证书和支付宝根证书，再把三组证书填入 `Config.Certificates`。验签使用应用配置的支付宝公钥或证书，可同时配置多张支付宝公钥证书以支持轮换。

## 小程序授权和 JSAPI 支付

小程序通过 `my.getAuthCode` 取得用户授权码，服务端传入 `oauth.TokenRequest` 换取用户标识。JSAPI 下单时使用实际商户订单号、已授权的买家标识和通知地址。金额使用以元为单位的十进制字符串。示例中的 `oauth` 和 `trade` 来自 SDK 的同名子包。

```go
token, err := client.OAuth().Token(ctx, oauth.TokenRequest{
    GrantType: "authorization_code",
    Code:      authCode,
})
if err != nil {
    return err
}

order, err := client.Trade().Create(ctx, trade.CreateRequest{
    OutTradeNo:  orderNo,
    TotalAmount: "12.50",
    Subject:     "小程序订单",
    ProductCode: trade.JSAPIPayProductCode,
    BuyerOpenID: token.OpenID,
    NotifyURL:   notifyURL,
})
if err != nil {
    return err
}
// 将 order.TradeNo 返回给小程序，供 my.tradePay 使用。
```

接收支付结果时用 `client.Notify().ParseTrade(r)` 解析 POST 表单。SDK 会验证签名和 `app_id`。业务方核对订单号、金额、收款方及状态，完成幂等处理后再回复 `alipay.NotificationSuccess`。收到重复通知时，用同一笔交易的标识识别已完成的处理。下单或退款请求超时后，使用原订单号或原退款请求号查询结果。

## 通用调用和错误处理

```go
var result struct {
    AppName string `json:"app_name"`
}
meta, err := client.Do(ctx, alipay.Request{
    Method: http.MethodGet,
    Path:   "/v3/alipay/open/mini/baseinfo/query",
}, &result)
if err != nil {
    var apiErr *alipay.APIError
    if errors.As(err, &apiErr) {
        // 可通过 apiErr.StatusCode、Code、RequestID 和 TraceID 定位问题。
        // apiErr.Verified 表示远端错误字段已通过签名验证。
    }
    return err
}
// meta 提供 HTTP 状态码、请求 ID 和验签结果。
```

`Request.Query` 用于 URL 参数，`Request.Body` 接收可 JSON 编码的 Go 值，结果也可解码到 `*json.RawMessage`。HTTP 成功响应在解码前验签，HTTP 204 表示无业务响应内容。带签名的网关错误也会验签。签名错误可用 `errors.Is(err, alipay.ErrInvalidSignature)` 判断，网络错误保留原始错误链。

## 参考

- V3 请求签名、响应验签和公钥证书规则。 [官方 Java SDK](https://github.com/alipay/alipay-sdk-java-all/tree/master/v3) · [官方 PHP SDK](https://github.com/alipay/alipay-sdk-php-all/tree/master/v3)
- 方法、路径和请求响应字段。 [官方 V3 接口清单](https://github.com/alipay/alipay-sdk-java-all/blob/master/v3/README.md)
- JSAPI 支付结果的表单参数及验签。 [支付宝异步通知说明](https://opendocs.alipay.com/mini/080p65)
- 目录和业务分包参考。 [支付宝 Antom Go SDK](https://github.com/alipay/global-open-sdk-go/tree/master/com/alipay/api) · [Go 模块布局](https://go.dev/doc/modules/layout)

package client

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ldongpo/alipay-openapi-go/internal/protocol"
)

const (
	signScheme      = "ALIPAY-SHA256withRSA"
	signatureHeader = "alipay-signature"
	timestampHeader = "alipay-timestamp"
	nonceHeader     = "alipay-nonce"
	serialHeader    = "alipay-sn"
)

// authorize 添加 V3 签名和配套的应用授权、证书请求头。
func (c *Client) authorize(req *http.Request, body []byte, options CallOptions) error {
	if options.AppAuthToken != "" && !tokenText(options.AppAuthToken) {
		return errors.New("alipay: invalid app auth token")
	}
	if options.RequestID != "" && !tokenText(options.RequestID) {
		return errors.New("alipay: invalid request ID")
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return fmt.Errorf("alipay: generate nonce: %w", err)
	}
	random[6] = random[6]&0x0f | 0x40
	random[8] = random[8]&0x3f | 0x80
	raw := hex.EncodeToString(random[:])
	nonce := raw[:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:]
	auth := "app_id=" + c.appID
	if c.appCertSN != "" {
		auth += ",app_cert_sn=" + c.appCertSN
		req.Header.Set("alipay-root-cert-sn", c.rootCertSN)
	}
	auth += ",nonce=" + nonce + ",timestamp=" + strconv.FormatInt(time.Now().UnixMilli(), 10)
	content := auth + "\n" + req.Method + "\n" + req.URL.RequestURI() + "\n" + string(body) + "\n"
	if options.AppAuthToken != "" {
		req.Header.Set("alipay-app-auth-token", options.AppAuthToken)
		content += options.AppAuthToken + "\n"
	}
	if options.RequestID != "" {
		req.Header.Set("alipay-request-id", options.RequestID)
	}
	signature, err := protocol.SignRSA(c.privateKey, content)
	if err != nil {
		return fmt.Errorf("alipay: sign request: %w", err)
	}
	req.Header.Set("Authorization", signScheme+" "+auth+",sign="+signature)
	return nil
}

// VerifyResponse 验证支付宝 V3 的 HTTP 报文签名。body 必须是未修改的报文字节。
func (c *Client) VerifyResponse(header http.Header, body []byte) error {
	sign, ok := singleHeader(header, signatureHeader)
	timestamp, timestampOK := singleHeader(header, timestampHeader)
	nonce, nonceOK := singleHeader(header, nonceHeader)
	serial, serialOK := singleHeader(header, serialHeader)
	if !ok || !timestampOK || !nonceOK || !serialOK ||
		sign == "" || sign == "null" || !tokenText(timestamp) || !tokenText(nonce) {
		return fmt.Errorf("%w: missing or ambiguous V3 signature headers", ErrInvalidSignature)
	}
	key, err := c.verificationKey(serial)
	if err != nil {
		return err
	}
	return protocol.VerifyRSA(key, timestamp+"\n"+nonce+"\n"+string(body)+"\n", sign)
}

// singleHeader 提取唯一的字段值。缺失字段可由调用方根据协议判断。
func singleHeader(header http.Header, name string) (string, bool) {
	values := header.Values(name)
	if len(values) > 1 {
		return "", false
	}
	return header.Get(name), true
}

// hasResponseSignature 判断响应是否携带须验证的签名。
func hasResponseSignature(header http.Header) bool {
	value, unique := singleHeader(header, signatureHeader)
	return !unique || (value != "" && value != "null")
}

// verificationKey 按支付宝证书序列号选择验签密钥。
func (c *Client) verificationKey(serial string) (*rsa.PublicKey, error) {
	if c.publicKey != nil {
		return c.publicKey, nil
	}
	if key := c.alipayCertKeys[strings.ToLower(serial)]; key != nil {
		return key, nil
	}
	if serial == "" && len(c.alipayCertKeys) == 1 {
		for _, key := range c.alipayCertKeys {
			return key, nil
		}
	}
	return nil, fmt.Errorf("%w: unknown or missing Alipay certificate serial", ErrInvalidSignature)
}

// tokenText 校验用于 HTTP 凭据头的非空可打印 ASCII 值。
func tokenText(value string) bool {
	if value == "" {
		return false
	}
	for _, b := range []byte(value) {
		if b <= ' ' || b >= 127 {
			return false
		}
	}
	return true
}

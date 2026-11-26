package client

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/ldongpo/alipay-openapi-go/internal/protocol"
)

// VerifyForm 按支付宝 RSA2 表单规则验签。form 必须只包含解析后的 POST 请求体字段。
func (c *Client) VerifyForm(form url.Values) error {
	sign := form.Get("sign")
	signType := form.Get("sign_type")
	if sign == "" || (signType != "" && signType != "RSA2") {
		return fmt.Errorf("%w: missing signature or unsupported trade notification algorithm", ErrInvalidSignature)
	}

	names := make([]string, 0, len(form))
	for name, values := range form {
		if name == "" || strings.ContainsAny(name, "=&") || len(values) != 1 {
			return fmt.Errorf("%w: ambiguous trade notification field", ErrInvalidSignature)
		}
		if name != "sign" && name != "sign_type" && values[0] != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("%w: empty trade notification", ErrInvalidSignature)
	}
	sort.Strings(names)
	fields := make([]string, 0, len(names))
	for _, name := range names {
		fields = append(fields, name+"="+form[name][0])
	}
	key, err := c.verificationKey(form.Get("alipay_cert_sn"))
	if err != nil {
		return err
	}
	return protocol.VerifyRSA(key, strings.Join(fields, "&"), sign)
}

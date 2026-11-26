package mini

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ldongpo/alipay-openapi-go/client"
)

// TemplateMessageRequest 是小程序模板消息的发送参数。
type TemplateMessageRequest struct {
	UserTemplateID string             `json:"user_template_id"`
	Data           string             `json:"data"` // 模板变量的 JSON 文本，协议字段类型为字符串。
	FormID         string             `json:"form_id,omitempty"`
	ToOpenID       string             `json:"to_open_id,omitempty"`
	ToUserID       string             `json:"to_user_id,omitempty"`
	Page           string             `json:"page,omitempty"`
	Options        client.CallOptions `json:"-"`
}

// SendTemplateMessage 调用 alipay.open.app.mini.templatemessage.send，返回验签及调用结果。
func (s *Service) SendTemplateMessage(ctx context.Context, req TemplateMessageRequest) error {
	if !json.Valid([]byte(req.Data)) {
		return errors.New("alipay: template message data must contain valid JSON")
	}
	_, err := s.client.Do(ctx, client.Request{
		Method: http.MethodPost, Path: "/v3/alipay/open/app/mini/templatemessage/send", Body: req, Options: req.Options,
	}, nil)
	return err
}

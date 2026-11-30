package client

import (
	"encoding/json"
	"fmt"

	"github.com/ldongpo/alipay-openapi-go/internal/protocol"
)

var (
	// ErrInvalidSignature 表示签名缺失、无法匹配支付宝公钥或验签失败。
	ErrInvalidSignature = protocol.ErrInvalidSignature
	// ErrBodyTooLarge 表示报文超过配置的读取上限。
	ErrBodyTooLarge = protocol.ErrBodyTooLarge
)

// APIError 表示网关返回的非 2xx 响应。只有 Verified 为真时，响应字段才经过签名认证。
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	SubCode    string
	SubMessage string
	RequestID  string
	TraceID    string
	Verified   bool
	response   *Response
}

// Error 返回状态码和机器可读的错误码，详细消息可通过 Message 取得。
func (e *APIError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("alipay: HTTP %d", e.StatusCode)
	}
	return fmt.Sprintf("alipay: HTTP %d (%q)", e.StatusCode, e.Code)
}

// Body 返回本次 API 错误对应的响应原文，验签状态见 Verified。
func (e *APIError) Body() string {
	return e.response.Body()
}

// responseError 为读响应、验签或解码错误保留同一次请求的响应，供类型化方法调用者诊断。
type responseError struct {
	error
	response *Response
}

// Unwrap 保留原始错误链。
func (e *responseError) Unwrap() error {
	return e.error
}

// Body 返回该错误对应的响应正文。
func (e *responseError) Body() string {
	return e.response.Body()
}

// newAPIError 从 JSON 网关错误提取结构化字段，保留非 JSON 错误的 HTTP 信息。
func newAPIError(response *Response, body []byte) *APIError {
	result := &APIError{
		StatusCode: response.StatusCode, RequestID: response.RequestID,
		TraceID: response.TraceID, Verified: response.Verified, response: response,
	}
	var payload struct {
		Code       string `json:"code"`
		Message    string `json:"message"`
		Msg        string `json:"msg"`
		SubCode    string `json:"sub_code"`
		SubMessage string `json:"sub_msg"`
		TraceID    string `json:"trace_id"`
	}
	if json.Unmarshal(body, &payload) == nil {
		result.Code = payload.Code
		result.Message = payload.Message
		if result.Message == "" {
			result.Message = payload.Msg
		}
		result.SubCode = payload.SubCode
		result.SubMessage = payload.SubMessage
		if result.TraceID == "" {
			result.TraceID = payload.TraceID
		}
	}
	return result
}

package protocol

import (
	"errors"
	"io"
)

var ErrBodyTooLarge = errors.New("alipay: body exceeds configured limit")

// ReadLimited 在上限内读取报文，读取失败时保留已读取的前缀用于诊断。
// 调用方须先检查错误，再使用正文验签或解码。
func ReadLimited(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if int64(len(data)) > limit {
		return data[:limit], ErrBodyTooLarge
	}
	return data, err
}

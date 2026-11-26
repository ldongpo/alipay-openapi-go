package protocol

import (
	"errors"
	"io"
)

var ErrBodyTooLarge = errors.New("alipay: body exceeds configured limit")

// ReadLimited 读取完整报文，避免将截断数据传入验签逻辑。
func ReadLimited(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrBodyTooLarge
	}
	return data, nil
}

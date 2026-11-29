package oauth

import (
	"encoding/json"
	"testing"
)

// TestTokenExpiryCompatibility 核对历史字符串、缺项与 null，并拒绝非秒数字段的 JSON 类型。
func TestTokenExpiryCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, payload, expires, refresh string
	}{
		{"字符串", `{"expires_in":"3600","re_expires_in":"7200"}`, "3600", "7200"},
		{"缺项", `{"app_auth_token":"new-token"}`, "old-expires", "old-refresh"},
		{"空值", `{"expires_in":null,"re_expires_in":null}`, "old-expires", "old-refresh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := AppAuthTokenResponse{ExpiresIn: "old-expires", ReExpiresIn: "old-refresh"}
			if err := json.Unmarshal([]byte(tc.payload), &token); err != nil || token.ExpiresIn != tc.expires || token.ReExpiresIn != tc.refresh {
				t.Fatalf("令牌秒数不符: expires_in=%q re_expires_in=%q err=%v", token.ExpiresIn, token.ReExpiresIn, err)
			}
		})
	}
	for _, input := range []string{`{"expires_in":false}`, `{"re_expires_in":[]}`, `{"tokens":[{"re_expires_in":{}}]}`} {
		var token AppAuthTokenResponse
		if err := json.Unmarshal([]byte(input), &token); err == nil {
			t.Errorf("错误接受无效令牌秒数: %s", input)
		}
	}
}

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// runOpenAIWSHTTPBridgeErrorTurn 让 WS HTTP bridge 遇到一次上游非 2xx 错误，
// 返回写给客户端的唯一一帧错误事件。
func runOpenAIWSHTTPBridgeErrorTurn(t *testing.T, c *gin.Context, account *Account, status int, upstreamBody string, turn int) []byte {
	t.Helper()
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(upstreamBody)),
	}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	payload := []byte(`{"type":"response.create","model":"gpt-5","input":"hi"}`)
	var writes [][]byte

	result, err := svc.proxyOpenAIWSHTTPBridgeTurn(
		context.Background(), c, account, "sk-test", payload, len(payload),
		"gpt-5", "", "", "", "", turn,
		func(message []byte) error {
			writes = append(writes, append([]byte(nil), message...))
			return nil
		},
	)

	require.Nil(t, result)
	require.Error(t, err)
	var failoverErr *UpstreamFailoverError
	require.NotErrorAs(t, err, &failoverErr, "the error must be written to the client, not failed over")
	require.Len(t, writes, 1)
	require.Equal(t, "error", gjson.GetBytes(writes[0], "type").String())
	return writes[0]
}

func newOpenAIWSHTTPBridgeErrorTestContext() *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/responses", nil)
	return c
}

// 回归：WS HTTP bridge 与 HTTP 透传一致，invalid_encrypted_content 必须保留结构化
// code/param，客户端才能识别密文失效并丢弃失效的加密思考块；同时 message 要屏蔽
// 账号自定义 base_url 主机名。
func TestOpenAIWSHTTPBridgeErrorEventPreservesInvalidEncryptedContent(t *testing.T) {
	account := &Account{ID: 301, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Concurrency: 1, Credentials: map[string]any{
		"api_key":  "sk-bridge-secret-key",
		"base_url": "https://relay.internal.example",
	}}
	event := runOpenAIWSHTTPBridgeErrorTurn(t, newOpenAIWSHTTPBridgeErrorTestContext(), account, http.StatusBadRequest,
		`{"error":{"type":"invalid_request_error","code":"invalid_encrypted_content","param":"input[3].encrypted_content","message":"Encrypted content could not be verified by relay.internal.example","extra":{"leak":"x"}}}`,
		1,
	)

	require.Equal(t, int64(http.StatusBadRequest), gjson.GetBytes(event, "status").Int())
	require.Equal(t, "invalid_request_error", gjson.GetBytes(event, "error.type").String())
	require.Equal(t, "invalid_encrypted_content", gjson.GetBytes(event, "error.code").String())
	require.Equal(t, "input[3].encrypted_content", gjson.GetBytes(event, "error.param").String())
	message := gjson.GetBytes(event, "error.message").String()
	require.Contains(t, message, "[upstream]")
	require.NotContains(t, message, "relay.internal.example")
	require.False(t, gjson.GetBytes(event, "error.extra").Exists(), "only standard error fields may reach the client")
}

// 非 400 错误保持 upstream_error，但 message 同样要做账号凭据与主机名脱敏。
func TestOpenAIWSHTTPBridgeErrorEventRedactsAccountSecrets(t *testing.T) {
	account := &Account{ID: 302, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Concurrency: 1, Credentials: map[string]any{
		"api_key":  "sk-bridge-secret-key",
		"base_url": "https://relay.internal.example",
	}}
	event := runOpenAIWSHTTPBridgeErrorTurn(t, newOpenAIWSHTTPBridgeErrorTestContext(), account, http.StatusInternalServerError,
		`{"error":{"type":"server_error","code":"boom","message":"key sk-bridge-secret-key rejected by RELAY.internal.example"}}`,
		2,
	)

	require.Equal(t, "upstream_error", gjson.GetBytes(event, "error.type").String())
	require.False(t, gjson.GetBytes(event, "error.code").Exists())
	message := gjson.GetBytes(event, "error.message").String()
	require.NotContains(t, message, "sk-bridge-secret-key")
	require.NotContains(t, strings.ToLower(message), "relay.internal.example")
	require.Contains(t, message, "[redacted]")
	require.Contains(t, message, "[upstream]")
}

// 管理员错误透传规则在 WS HTTP bridge 上同样生效（状态码与自定义文案）。
func TestOpenAIWSHTTPBridgeErrorEventAppliesBoundErrorRule(t *testing.T) {
	responseCode := http.StatusTeapot
	customMessage := "bridge rule matched"
	ruleService := &ErrorPassthroughService{}
	ruleService.setLocalCache([]*model.ErrorPassthroughRule{{
		ID:             1,
		Name:           "ws-bridge-rule",
		Enabled:        true,
		Priority:       1,
		Platforms:      []string{PlatformOpenAI},
		ErrorCodes:     []int{http.StatusBadRequest},
		Keywords:       []string{"bad bridge"},
		MatchMode:      model.MatchModeAll,
		ResponseCode:   &responseCode,
		CustomMessage:  &customMessage,
		SkipMonitoring: true,
	}})
	c := newOpenAIWSHTTPBridgeErrorTestContext()
	BindErrorPassthroughService(c, ruleService)
	account := &Account{ID: 303, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Concurrency: 1}

	event := runOpenAIWSHTTPBridgeErrorTurn(t, c, account, http.StatusBadRequest,
		`{"error":{"type":"invalid_request_error","code":"x","message":"bad bridge request"}}`,
		1,
	)

	require.Equal(t, int64(http.StatusTeapot), gjson.GetBytes(event, "status").Int())
	require.JSONEq(t, `{"type":"upstream_error","message":"bridge rule matched"}`, gjson.GetBytes(event, "error").Raw)
	require.True(t, c.GetBool(OpsSkipPassthroughKey))
}

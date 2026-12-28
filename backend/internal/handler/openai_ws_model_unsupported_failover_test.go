package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// 首轮遇到账号不支持模型时换号；所有账号都不支持时，客户端必须收到上游诊断而非笼统的代理失败。
func TestOpenAIResponsesWebSocket_ModelUnsupportedFailover(t *testing.T) {
	const unsupported = `{"type":"error","status":400,"error":{"type":"invalid_request_error","message":"The 'gpt-5.1' model is not supported"}}`
	const completed = `{"type":"response.completed","response":{"id":"resp_ok","model":"gpt-5.1","usage":{"input_tokens":1,"output_tokens":1}}}`

	const imageUnsupported = `{"type":"error","status":400,"error":{"type":"invalid_request_error","message":"Image input is not supported yet"}}`

	for _, tc := range []struct {
		name   string
		first  string
		second string
	}{
		{name: "switches to healthy account", first: unsupported, second: completed},
		{name: "exhausted keeps upstream diagnostic", first: unsupported, second: unsupported},
		{name: "image input switches to healthy account", first: imageUnsupported, second: completed},
		{name: "image input exhausted keeps upstream diagnostic", first: imageUnsupported, second: imageUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			var hits [2]atomic.Int32
			accounts := make([]service.Account, 0, 2)
			for i, event := range []string{tc.first, tc.second} {
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					conn, err := coderws.Accept(w, r, nil)
					if err != nil {
						return
					}
					defer func() { _ = conn.CloseNow() }()
					ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
					defer cancel()
					if _, _, err := conn.Read(ctx); err != nil {
						return
					}
					hits[i].Add(1)
					_ = conn.Write(ctx, coderws.MessageText, []byte(event))
					_, _, _ = conn.Read(ctx)
				}))
				t.Cleanup(upstream.Close)
				accounts = append(accounts, service.Account{
					ID: int64(9921 + i), Name: fmt.Sprintf("ws-model-%d", i), Platform: service.PlatformOpenAI,
					Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, Concurrency: 1, Priority: i + 1,
					Credentials: map[string]any{"api_key": "sk-test", "base_url": upstream.URL},
					Extra: map[string]any{
						"openai_apikey_responses_websockets_v2_enabled": true,
						"openai_apikey_responses_websockets_v2_mode":    service.OpenAIWSIngressModeCtxPool,
					},
				})
			}

			cfg := &config.Config{RunMode: config.RunModeSimple}
			cfg.Default.RateMultiplier = 1
			cfg.Security.URLAllowlist.AllowInsecureHTTP = true
			cfg.Gateway.OpenAIWS.Enabled = true
			cfg.Gateway.OpenAIWS.APIKeyEnabled = true
			cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
			cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
			cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 3
			cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
			cfg.Gateway.OpenAIWS.WriteTimeoutSeconds = 3

			accountRepo := &openAIWSFailoverHandlerAccountRepoStub{accounts: accounts}
			billingCacheSvc := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billingCacheSvc.Stop)
			gatewaySvc := service.NewOpenAIGatewayService(
				accountRepo, nil, nil, nil, nil, nil, nil, cfg, nil, nil,
				service.NewBillingService(cfg, nil), service.NewRateLimitService(accountRepo, nil, cfg, nil, nil),
				billingCacheSvc, nil, &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil,
			)
			cache := &concurrencyCacheMock{
				acquireUserSlotFn:    func(context.Context, int64, int, string) (bool, error) { return true, nil },
				acquireAccountSlotFn: func(context.Context, int64, int, string) (bool, error) { return true, nil },
			}
			h := &OpenAIGatewayHandler{
				gatewayService:      gatewaySvc,
				billingCacheService: billingCacheSvc,
				apiKeyService:       &service.APIKeyService{},
				concurrencyHelper:   NewConcurrencyHelper(service.NewConcurrencyService(cache), SSEPingFormatNone, time.Second),
				maxAccountSwitches:  3,
			}
			groupID := int64(4212)
			router := gin.New()
			router.GET("/openai/v1/responses", func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{
					ID: 1812, GroupID: &groupID,
					User:  &service.User{ID: 1712, Status: service.StatusActive},
					Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI, Status: service.StatusActive},
				})
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1712, Concurrency: 1})
				h.ResponsesWebSocket(c)
			})
			server := httptest.NewServer(router)
			defer server.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			client, _, err := coderws.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/openai/v1/responses", nil)
			require.NoError(t, err)
			defer func() { _ = client.CloseNow() }()
			require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(`{"type":"response.create","model":"gpt-5.1","stream":false}`)))

			_, event, err := client.Read(ctx)
			require.NoError(t, err)
			require.Equal(t, int32(1), hits[0].Load())
			require.Equal(t, int32(1), hits[1].Load())
			if tc.second == completed {
				require.Equal(t, "resp_ok", gjson.GetBytes(event, "response.id").String())
				return
			}
			require.Equal(t, "error", gjson.GetBytes(event, "type").String())
			require.Equal(t, int64(http.StatusBadRequest), gjson.GetBytes(event, "status").Int())
			require.Equal(t, gjson.Get(tc.second, "error.message").String(), gjson.GetBytes(event, "error.message").String())
			_, _, err = client.Read(ctx)
			require.Equal(t, coderws.StatusPolicyViolation, coderws.CloseStatus(err))
		})
	}
}

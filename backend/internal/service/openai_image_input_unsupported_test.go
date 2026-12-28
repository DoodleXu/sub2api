//go:build unit

package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const imageInputUnsupportedBody = `{"error":{"message":"Image input is not supported yet","type":"invalid_request_error"}}`

func TestIsOpenAIImageInputUnsupportedError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"production message", 400, imageInputUnsupportedBody, true},
		{"model wording", 400, `{"error":{"message":"This model does not support image inputs."}}`, true},
		{"detail field", 400, `{"detail":"Image inputs are not supported"}`, true},
		{"other status", 500, imageInputUnsupportedBody, false},
		{"image format", 400, `{"error":{"message":"Unsupported image format. Supported: png, jpeg"}}`, false},
		{"image too large", 400, `{"error":{"message":"Image exceeds the maximum size"}}`, false},
		{"image generation", 400, `{"error":{"message":"Image generation is not supported"}}`, false},
		{"echoed user content", 400, `{"error":{"message":"Invalid value"},"input":"Image input is not supported"}`, false},
		{"empty", 400, ``, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isOpenAIImageInputUnsupportedError(tc.status, []byte(tc.body)))
		})
	}
}

// 图片 400 必须在写响应前换号；即使池模式把 400 配成可重试、账号配置了命中该信息的
// 临时停调规则，也不得同账号重试或冷却账号。
func TestOpenAIImageInputUnsupported_FailsOverWithoutPenalty(t *testing.T) {
	const image = `data:image/png;base64,iVBORw0KGgo=`
	forwardResponses := func(svc *OpenAIGatewayService, c *gin.Context, account *Account) error {
		_, err := svc.Forward(context.Background(), c, account,
			[]byte(`{"model":"gpt-5.5","stream":true,"input":[{"role":"user","content":[{"type":"input_image","image_url":"`+image+`"}]}]}`))
		return err
	}
	chatBody := []byte(`{"model":"gpt-5.5","stream":true,"messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"` + image + `"}}]}]}`)
	for _, tc := range []struct {
		name        string
		path        string
		passthrough bool
		responses   bool
		forward     func(*OpenAIGatewayService, *gin.Context, *Account) error
	}{
		{"responses", "/v1/responses", false, true, forwardResponses},
		{"responses passthrough", "/v1/responses", true, true, forwardResponses},
		{"chat completions", "/v1/chat/completions", false, true, func(svc *OpenAIGatewayService, c *gin.Context, account *Account) error {
			_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, chatBody, "", "")
			return err
		}},
		{"raw chat completions", "/v1/chat/completions", false, false, func(svc *OpenAIGatewayService, c *gin.Context, account *Account) error {
			_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, chatBody, "", "")
			return err
		}},
		{"messages", "/v1/messages", false, true, func(svc *OpenAIGatewayService, c *gin.Context, account *Account) error {
			_, err := svc.ForwardAsAnthropic(context.Background(), c, account,
				[]byte(`{"model":"gpt-5.5","max_tokens":16,"stream":true,"messages":[{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"iVBORw0KGgo="}}]}]}`), "", "")
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{}`))
			c.Request.Header.Set("Content-Type", "application/json")
			repo := &modelNotFoundAccountRepoStub{}
			svc := &OpenAIGatewayService{
				cfg:              &config.Config{},
				accountRepo:      repo,
				rateLimitService: &RateLimitService{accountRepo: repo},
				httpUpstream:     &httpUpstreamRecorder{resp: newOpenAIUpstreamErrorResponse(http.StatusBadRequest, imageInputUnsupportedBody)},
			}
			account := &Account{
				ID: 1471, Name: "text-only", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Concurrency: 1,
				Status: StatusActive, Schedulable: true,
				Credentials: map[string]any{
					"api_key": "sk-test", "base_url": "https://api.example.test",
					"pool_mode": true, "pool_mode_retry_status_codes": []any{float64(http.StatusBadRequest)},
					"temp_unschedulable_enabled": true,
					"temp_unschedulable_rules": []any{map[string]any{
						"error_code": float64(400), "keywords": []any{"image input"}, "duration_minutes": float64(10),
					}},
				},
				Extra: map[string]any{"openai_passthrough": tc.passthrough, "openai_responses_supported": tc.responses},
			}

			err := tc.forward(svc, c, account)

			var failoverErr *UpstreamFailoverError
			require.ErrorAs(t, err, &failoverErr)
			require.Equal(t, http.StatusBadRequest, failoverErr.StatusCode)
			require.Equal(t, OpenAIImageInputUnsupportedReason, failoverErr.Reason)
			require.True(t, failoverErr.ShouldRetryNextAccount())
			require.False(t, failoverErr.RetryableOnSameAccount)
			require.False(t, failoverErr.ShouldReportAccountScheduleFailure())
			require.Equal(t, "Image input is not supported yet", OpenAIImageInputUnsupportedClientMessage(failoverErr))
			require.False(t, c.Writer.Written(), "换号前不得向客户端写响应")
			require.Empty(t, repo.modelRateLimitCalls)
			require.False(t, svc.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusBadRequest, nil, []byte(imageInputUnsupportedBody), "gpt-5.5"))
		})
	}
}

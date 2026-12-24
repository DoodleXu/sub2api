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

const codexPlanGatedModelBody = `{"detail":"The 'gpt-6.1-sol' model is not supported when using Codex with a ChatGPT account."}`

// 回归：Codex 直连 /v1/responses 时，ChatGPT 账号套餐不支持所选模型必须换号并冷却该
// 账号的这个模型，不能把 400 直接写给客户端（Codex 会显示「此模型不可用」）。
// Chat Completions 与透传模式共享同一约束。
func TestCodexPlanGatedModelFailsOverToNextAccount(t *testing.T) {
	forwardResponses := func(svc *OpenAIGatewayService, c *gin.Context, account *Account) error {
		_, err := svc.Forward(context.Background(), c, account,
			[]byte(`{"model":"gpt-6.1-sol","input":[{"role":"user","content":"hi"}],"instructions":"test","stream":true}`))
		return err
	}
	forwardChat := func(svc *OpenAIGatewayService, c *gin.Context, account *Account) error {
		_, err := svc.ForwardAsChatCompletions(context.Background(), c, account,
			[]byte(`{"model":"gpt-6.1-sol","messages":[{"role":"user","content":"hi"}],"stream":true}`), "", "")
		return err
	}
	for _, tc := range []struct {
		name        string
		path        string
		passthrough bool
		forward     func(*OpenAIGatewayService, *gin.Context, *Account) error
	}{
		{name: "responses", path: "/v1/responses", forward: forwardResponses},
		{name: "responses passthrough", path: "/v1/responses", passthrough: true, forward: forwardResponses},
		{name: "chat completions", path: "/v1/chat/completions", forward: forwardChat},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{}`))
			c.Request.Header.Set("Content-Type", "application/json")

			repo := &modelNotFoundAccountRepoStub{}
			svc := &OpenAIGatewayService{
				cfg:              &config.Config{},
				accountRepo:      repo,
				rateLimitService: &RateLimitService{accountRepo: repo},
				httpUpstream:     &httpUpstreamRecorder{resp: newOpenAIUpstreamErrorResponse(http.StatusBadRequest, codexPlanGatedModelBody)},
			}
			account := &Account{
				ID: 7, Name: "plan-gated", Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1,
				Status: StatusActive, Schedulable: true,
				Credentials: map[string]any{"access_token": "test-token", "chatgpt_account_id": "acct"},
				Extra:       map[string]any{"openai_passthrough": tc.passthrough},
			}

			err := tc.forward(svc, c, account)

			var failoverErr *UpstreamFailoverError
			require.ErrorAs(t, err, &failoverErr)
			require.True(t, failoverErr.ShouldRetryNextAccount())
			require.False(t, failoverErr.RetryableOnSameAccount)
			require.Equal(t, http.StatusBadRequest, failoverErr.StatusCode)
			require.Contains(t, string(failoverErr.ResponseBody), "model is not supported when using Codex")
			require.False(t, c.Writer.Written(), "换号前不得向客户端写响应")
			require.Len(t, repo.modelRateLimitCalls, 1)
			require.Equal(t, "gpt-6.1-sol", repo.modelRateLimitCalls[0].scope)
			require.Equal(t, upstreamCodexPlanGatedModelReason, repo.modelRateLimitCalls[0].reason)
		})
	}
}

// 透传模式只对套餐限制换号，请求本身的 400 仍原样返回；API Key 上游不适用套餐判定。
func TestPassthroughPlanGatedFailoverScope(t *testing.T) {
	oauth := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	apiKey := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	gated := []byte(codexPlanGatedModelBody)

	require.True(t, shouldFailoverOpenAIPassthroughResponseV158(oauth, http.StatusBadRequest, gated))
	require.False(t, shouldFailoverOpenAIPassthroughResponseV158(apiKey, http.StatusBadRequest, gated))
	require.False(t, shouldFailoverOpenAIPassthroughResponseV158(nil, http.StatusBadRequest, gated))
	require.False(t, shouldFailoverOpenAIPassthroughResponseV158(oauth, http.StatusBadRequest, []byte(openAIInvalidFunctionParametersBody)))
}

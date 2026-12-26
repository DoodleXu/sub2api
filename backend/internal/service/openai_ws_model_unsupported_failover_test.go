//go:build unit

package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const (
	openAIWSPlanGatedErrorEvent  = `{"type":"error","status":400,"error":{"type":"invalid_request_error","message":"The 'gpt-6.1-sol' model is not supported when using Codex with a ChatGPT account."}}`
	openAIWSPlanGatedFailedEvent = `{"type":"response.failed","response":{"id":"resp_failed","error":{"code":"invalid_request_error","message":"The 'gpt-6.1-sol' model is not supported when using Codex with a ChatGPT account."}}}`
	openAIWSPlanGatedRequest     = `{"type":"response.create","model":"gpt-6.1-sol","stream":true,"instructions":"test","input":[{"role":"user","content":"hi"}]}`
)

func openAIWSPlanGatedAccount(mode string) *Account {
	extra := map[string]any{"openai_oauth_responses_websockets_v2_enabled": true}
	if mode != "" {
		extra["openai_oauth_responses_websockets_v2_mode"] = mode
	}
	return &Account{
		ID: 77, Name: "ws-plan-gated", Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1,
		Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"access_token": "test-token", "chatgpt_account_id": "acct"},
		Extra:       extra,
	}
}

func requireOpenAIWSPlanGatedFailover(t *testing.T, err error, repo *modelNotFoundAccountRepoStub) {
	t.Helper()
	var failoverErr *UpstreamFailoverError
	require.ErrorAs(t, err, &failoverErr)
	require.Equal(t, http.StatusBadRequest, failoverErr.StatusCode)
	require.True(t, failoverErr.ShouldRetryNextAccount())
	require.False(t, failoverErr.RetryableOnSameAccount)
	require.Contains(t, OpenAIModelUnsupportedClientMessage(failoverErr), "model is not supported when using Codex")
	requireOpenAIWSPlanGatedCooldown(t, repo)
}

func requireOpenAIWSPlanGatedCooldown(t *testing.T, repo *modelNotFoundAccountRepoStub) {
	t.Helper()
	require.Len(t, repo.modelRateLimitCalls, 1)
	require.Equal(t, int64(77), repo.modelRateLimitCalls[0].accountID)
	require.Equal(t, "gpt-6.1-sol", repo.modelRateLimitCalls[0].scope)
	require.Equal(t, upstreamCodexPlanGatedModelReason, repo.modelRateLimitCalls[0].reason)
}

func newOpenAIWSPlanGatedPoolService(t *testing.T, events ...string) (*OpenAIGatewayService, *modelNotFoundAccountRepoStub) {
	t.Helper()
	cfg := newOpenAIWSV2TestConfig()
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 8
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.WriteTimeoutSeconds = 3
	conn := &openAIWSCaptureConn{}
	for _, event := range events {
		conn.events = append(conn.events, []byte(event))
	}
	pool := newOpenAIWSConnPool(cfg)
	pool.setClientDialerForTest(&openAIWSCaptureDialer{conn: conn})
	repo := &modelNotFoundAccountRepoStub{}
	return &OpenAIGatewayService{
		accountRepo:      repo,
		rateLimitService: &RateLimitService{accountRepo: repo},
		httpUpstream:     &httpUpstreamRecorder{},
		cache:            &stubGatewayCache{},
		cfg:              cfg,
		openaiWSResolver: NewOpenAIWSProtocolResolver(cfg),
		toolCorrector:    NewCodexToolCorrector(),
		openaiWSPool:     pool,
	}, repo
}

// HTTP 入站、WSv2 上游：换号前不得写响应，也不得回退到同账号 HTTP。
func TestOpenAIWSPlanGatedModel_ForwardFailsOver(t *testing.T) {
	for name, event := range map[string]string{"error": openAIWSPlanGatedErrorEvent, "response.failed": openAIWSPlanGatedFailedEvent} {
		for _, stream := range []string{"true", "false"} {
			t.Run(name+"/stream="+stream, func(t *testing.T) {
				svc, repo := newOpenAIWSPlanGatedPoolService(t, event)
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)

				_, err := svc.Forward(context.Background(), c, openAIWSPlanGatedAccount(""),
					[]byte(`{"model":"gpt-6.1-sol","stream":`+stream+`,"instructions":"test","input":[{"role":"user","content":"hi"}]}`))

				requireOpenAIWSPlanGatedFailover(t, err, repo)
				require.False(t, c.Writer.Written())
				require.Nil(t, svc.httpUpstream.(*httpUpstreamRecorder).lastReq)
			})
		}
	}
}

func TestOpenAIWSPlanGatedModel_IngressFailsOver(t *testing.T) {
	t.Run("first turn", func(t *testing.T) {
		svc, repo := newOpenAIWSPlanGatedPoolService(t, openAIWSPlanGatedErrorEvent)
		server, serverErr := startPassthroughLifecycleServer(t, context.Background(), svc, openAIWSPlanGatedAccount(""))
		defer server.Close()
		client := dialPassthroughLifecycleClientWithPayload(t, server, openAIWSPlanGatedRequest)
		defer func() { _ = client.CloseNow() }()

		frame, readErr := readPassthroughLifecycleFrame(t, client, 3*time.Second)
		require.Error(t, readErr, "换号前不得下发错误: %s", frame)
		err := <-serverErr
		requireOpenAIWSPlanGatedFailover(t, err, repo)
		_, currentTurn := OpenAIWSCurrentTurnRetryPayload(err)
		require.False(t, currentTurn, "首轮应由 handler 用原始首帧换号")
	})

	t.Run("later turn", func(t *testing.T) {
		svc, repo := newOpenAIWSPlanGatedPoolService(t,
			`{"type":"response.completed","response":{"id":"resp_first","model":"gpt-6.1-sol","usage":{"input_tokens":1,"output_tokens":1}}}`,
			openAIWSPlanGatedErrorEvent,
		)
		server, serverErr := startPassthroughLifecycleServer(t, context.Background(), svc, openAIWSPlanGatedAccount(""))
		defer server.Close()
		client := dialPassthroughLifecycleClientWithPayload(t, server, openAIWSPlanGatedRequest)
		defer func() { _ = client.CloseNow() }()

		frame, readErr := readPassthroughLifecycleFrame(t, client, 3*time.Second)
		require.NoError(t, readErr)
		require.Equal(t, "response.completed", gjson.GetBytes(frame, "type").String())
		require.NoError(t, client.Write(context.Background(), coderws.MessageText, []byte(openAIWSPlanGatedRequest)))

		frame, readErr = readPassthroughLifecycleFrame(t, client, 3*time.Second)
		require.Error(t, readErr, "后续 turn 应断开重连: %s", frame)
		err := <-serverErr
		requireOpenAIWSPlanGatedFailover(t, err, repo)
		retryPayload, currentTurn := OpenAIWSCurrentTurnRetryPayload(err)
		require.True(t, currentTurn)
		require.Empty(t, retryPayload, "不得重放首帧")
	})
}

func TestOpenAIWSPlanGatedModel_PassthroughFailsOver(t *testing.T) {
	newService := func(upstream *stagedPassthroughConn) (*OpenAIGatewayService, *modelNotFoundAccountRepoStub) {
		cfg := passthroughLifecycleConfig()
		cfg.Gateway.OpenAIWS.OAuthEnabled = true
		svc := newPassthroughLifecycleService(cfg, upstream)
		repo := &modelNotFoundAccountRepoStub{}
		svc.accountRepo = repo
		svc.rateLimitService = &RateLimitService{accountRepo: repo}
		return svc, repo
	}

	t.Run("first turn", func(t *testing.T) {
		upstream := newStagedPassthroughConn()
		svc, repo := newService(upstream)
		server, serverErr := startPassthroughLifecycleServer(t, context.Background(), svc, openAIWSPlanGatedAccount(OpenAIWSIngressModePassthrough))
		defer server.Close()
		client := dialPassthroughLifecycleClientWithPayload(t, server, openAIWSPlanGatedRequest)
		defer func() { _ = client.CloseNow() }()
		requirePassthroughUpstreamWrite(t, upstream, time.Second)
		upstream.Send(openAIWSPlanGatedErrorEvent)

		select {
		case err := <-serverErr:
			requireOpenAIWSPlanGatedFailover(t, err, repo)
		case <-time.After(3 * time.Second):
			t.Fatal("passthrough did not fail over")
		}
	})

	t.Run("later turn", func(t *testing.T) {
		upstream := newStagedPassthroughConn()
		svc, repo := newService(upstream)
		server, serverErr := startPassthroughLifecycleServer(t, context.Background(), svc, openAIWSPlanGatedAccount(OpenAIWSIngressModePassthrough))
		defer server.Close()
		client := dialPassthroughLifecycleClientWithPayload(t, server, openAIWSPlanGatedRequest)
		defer func() { _ = client.CloseNow() }()
		requirePassthroughUpstreamWrite(t, upstream, time.Second)
		upstream.Send(`{"type":"response.completed","response":{"id":"resp_first","model":"gpt-6.1-sol","usage":{"input_tokens":1,"output_tokens":1}}}`)
		_, err := readPassthroughLifecycleFrame(t, client, time.Second)
		require.NoError(t, err)
		require.NoError(t, client.Write(context.Background(), coderws.MessageText, []byte(openAIWSPlanGatedRequest)))
		requirePassthroughUpstreamWrite(t, upstream, time.Second)
		upstream.Send(openAIWSPlanGatedErrorEvent)

		_, err = readPassthroughLifecycleFrame(t, client, time.Second)
		var closeErr coderws.CloseError
		require.ErrorAs(t, err, &closeErr)
		require.Equal(t, coderws.StatusTryAgainLater, closeErr.Code)
		require.Equal(t, OpenAIWSModelUnsupportedReconnectReason, closeErr.Reason)
		<-serverErr
		requireOpenAIWSPlanGatedCooldown(t, repo)
	})
}

func TestOpenAIWSModelUnsupportedFailoverScope(t *testing.T) {
	oauth := openAIWSPlanGatedAccount("")
	apiKey := &Account{ID: 78, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	for _, tc := range []struct {
		name         string
		account      *Account
		payload      string
		allowGeneric bool
		want         bool
	}{
		{"套餐限制", oauth, openAIWSPlanGatedErrorEvent, false, true},
		{"detail 形式", oauth, `{"type":"error","status":400,"detail":"The 'gpt-6.1-sol' model is not supported when using Codex with a ChatGPT account."}`, false, true},
		{"API Key 首轮", apiKey, `{"type":"error","error":{"code":"model_not_found","message":"nope"}}`, true, true},
		{"API Key 透传或后续 turn 原样返回", apiKey, `{"type":"error","error":{"code":"model_not_found","message":"nope"}}`, false, false},
		{"普通请求错误", oauth, `{"type":"error","status":400,"error":{"type":"invalid_request_error","message":"Invalid schema"}}`, true, false},
		{"状态码不是 400", oauth, `{"type":"error","status":500,"error":{"message":"model is not supported when using Codex"}}`, true, false},
		{"普通输出提到该文案", oauth, `{"type":"response.output_text.delta","delta":"model is not supported when using Codex"}`, true, false},
		{"错误事件回显该文案", oauth, `{"type":"error","input":"model is not supported when using Codex","error":{"message":"Invalid schema"}}`, true, false},
		{"安全策略拦截", oauth, `{"type":"error","error":{"code":"cyber_policy","message":"model is not supported when using Codex"}}`, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &modelNotFoundAccountRepoStub{}
			svc := &OpenAIGatewayService{accountRepo: repo, rateLimitService: &RateLimitService{accountRepo: repo}}
			got := svc.newOpenAIWSModelUnsupportedFailoverError(context.Background(), tc.account, nil, []byte(tc.payload), "gpt-6.1-sol", tc.allowGeneric)
			require.Equal(t, tc.want, got != nil)
			if !tc.want {
				require.Empty(t, repo.modelRateLimitCalls)
			}
		})
	}
}

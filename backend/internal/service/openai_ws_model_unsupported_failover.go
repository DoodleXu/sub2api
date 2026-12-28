package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/tidwall/gjson"
)

// OpenAIWSModelUnsupportedReconnectReason 是后续 turn 遇到套餐不支持模型时的关闭原因。
// 该账号的模型已进入冷却，客户端重连后会选到其他账号。
const OpenAIWSModelUnsupportedReconnectReason = "model unavailable on current upstream account; please reconnect"

const openAIWSRateLimitReconnectReason = "upstream rate limit exceeded; please reconnect"

// newOpenAIWSModelUnsupportedFailoverError 识别上游 WebSocket 事件中的“账号不支持该模型”或“不支持图片输入”，
// 与 HTTP 400 共用判定、冷却和换号语义。返回 nil 表示不属于此类错误。
//
// 只能在尚未向客户端写出当前 turn 的内容时调用。allowGeneric 为 false 时只接受 ChatGPT
// 账号的套餐限制：该错误会写入账号+模型冷却，重连才不会再次选中同一账号。
func (s *OpenAIGatewayService) newOpenAIWSModelUnsupportedFailoverError(
	ctx context.Context,
	account *Account,
	headers http.Header,
	payload []byte,
	canonicalModel string,
	allowGeneric bool,
) *UpstreamFailoverError {
	if s == nil || account == nil || len(payload) == 0 {
		return nil
	}
	eventType, _, _ := parseOpenAIWSEventEnvelope(payload)
	if eventType != "error" && normalizeOpenAIWSTerminalEvent(eventType) != "response.failed" {
		return nil
	}
	if hit, _, _ := detectOpenAICyberPolicy(payload); hit {
		return nil
	}
	for _, value := range gjson.GetManyBytes(payload,
		"status", "status_code", "error.status", "error.status_code",
		"response.error.status", "response.error.status_code",
	) {
		if status := int(value.Int()); status != 0 && status != http.StatusBadRequest {
			return nil
		}
	}

	code, errType, message := parseOpenAIWSErrorEventFields(payload)
	if message == "" {
		message = strings.TrimSpace(gjson.GetBytes(payload, "detail").String())
	}
	// 归一为 HTTP 错误体，避免误匹配事件中回显的其他字段，也让换号耗尽时能提取诊断信息。
	fields := map[string]string{"message": message}
	if code != "" {
		fields["code"] = code
	}
	if errType != "" {
		fields["type"] = errType
	}
	body, err := json.Marshal(map[string]any{"error": fields})
	if err != nil {
		return nil
	}

	planGated := isOpenAIOAuthAccount(account) && isOpenAICodexPlanGatedModelError(http.StatusBadRequest, body)
	generic := allowGeneric && account.IsOpenAICompatible() && isOpenAICompatibleModelNotFound400(body)
	// 不支持图片输入不会冷却账号，重连可能再次选中它，因此同样只在允许换号的首轮处理。
	imageUnsupported := allowGeneric && isOpenAIImageInputUnsupportedError(http.StatusBadRequest, body)
	if !planGated && !generic && !imageUnsupported {
		return nil
	}
	// 握手响应头不属于本次语义错误，不参与账号状态判定。
	shouldDisable := s.handleOpenAIAccountUpstreamError(ctx, account, http.StatusBadRequest, nil, body, canonicalModel)
	return s.newOpenAIAccountFailoverError(account, http.StatusBadRequest, headers, body, message, shouldDisable, false)
}

// OpenAIModelUnsupportedClientMessage 返回“账号不支持该模型”换号错误的上游诊断信息；
// 其他错误返回空字符串。
func OpenAIModelUnsupportedClientMessage(failoverErr *UpstreamFailoverError) string {
	if failoverErr == nil || failoverErr.StatusCode != http.StatusBadRequest {
		return ""
	}
	body := failoverErr.ResponseBody
	if !isOpenAICodexPlanGatedModelError(http.StatusBadRequest, body) && !isOpenAICompatibleModelNotFound400(body) {
		return ""
	}
	message := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(body)))
	if message == "" {
		message = "The requested model is not supported by the available upstream accounts"
	}
	return message
}

func openAIWSFailoverReconnectReason(failoverErr *UpstreamFailoverError) string {
	if OpenAIModelUnsupportedClientMessage(failoverErr) != "" {
		return OpenAIWSModelUnsupportedReconnectReason
	}
	return openAIWSRateLimitReconnectReason
}

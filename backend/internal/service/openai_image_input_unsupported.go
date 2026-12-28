package service

import (
	"net/http"
	"strings"
)

// OpenAIImageInputUnsupportedReason 标记“该上游账号不接受图片输入”触发的换号。
const OpenAIImageInputUnsupportedReason = GatewayFailureReason("openai_image_input_unsupported")

// 只收录明确表示“不支持图片输入”的措辞。图片格式、尺寸、数量或 URL 无效属于请求本身的
// 错误，换号无意义，不得加入。
var openAIImageInputUnsupportedPhrases = []string{
	"image input is not supported",
	"image inputs are not supported",
	"does not support image input",
	"doesn't support image input",
	"do not support image input",
}

// isOpenAIImageInputUnsupportedError 识别上游以 400 拒绝图片输入的错误。
//
// 同一模型在不同账号（尤其是第三方中转）上的图片能力可能不同，因此换号有意义；但这只说明
// 账号缺少一项能力，纯文本请求仍可用，不得据此冷却或停用账号。
// 只匹配错误信息字段，避免命中响应体中回显的用户内容。
func isOpenAIImageInputUnsupportedError(statusCode int, body []byte) bool {
	if statusCode != http.StatusBadRequest || len(body) == 0 {
		return false
	}
	message := strings.ToLower(strings.TrimSpace(extractUpstreamErrorMessage(body)))
	if message == "" {
		return false
	}
	for _, phrase := range openAIImageInputUnsupportedPhrases {
		if strings.Contains(message, phrase) {
			return true
		}
	}
	return false
}

// OpenAIImageInputUnsupportedClientMessage 返回“不支持图片输入”换号错误的上游诊断信息；
// 其他错误返回空字符串。
func OpenAIImageInputUnsupportedClientMessage(failoverErr *UpstreamFailoverError) string {
	if failoverErr == nil || !isOpenAIImageInputUnsupportedError(failoverErr.StatusCode, failoverErr.ResponseBody) {
		return ""
	}
	return sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(failoverErr.ResponseBody)))
}

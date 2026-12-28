package service

import (
	"net/http"
)

func shouldFailoverOpenAIPassthroughResponseV158(account *Account, statusCode int, responseBody []byte) bool {
	if isOpenAIContextWindowError("", responseBody) {
		return false
	}
	if isOpenAIRequestBodyTooLargeError(statusCode, "", responseBody) {
		return true
	}
	if isOpenAIImageInputUnsupportedError(statusCode, responseBody) {
		return true
	}
	// 套餐不支持该模型是账号级的确定性拒绝：同组其他账号可能支持，必须换号，
	// 与非透传路径一致。其余 400 属于请求本身的错误，继续原样透传。
	if isOpenAIOAuthAccount(account) && isOpenAICodexPlanGatedModelError(statusCode, responseBody) {
		return true
	}
	switch statusCode {
	case http.StatusTooManyRequests, 529:
		return true
	}
	if account == nil || account.Type != AccountTypeAPIKey {
		return false
	}
	if account.IsPoolMode() && account.IsPoolModeRetryableStatus(statusCode) {
		return true
	}
	switch statusCode {
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable,
		http.StatusGatewayTimeout, 520, 521, 522, 523, 524:
		return true
	default:
		return false
	}
}

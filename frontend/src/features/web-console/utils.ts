function endpointPath(base: string): string {
  const value = base.trim()
  if (!value) return ''
  try {
    return new URL(value, globalThis.location?.origin || 'http://localhost').pathname.replace(/\/+$/, '').toLowerCase()
  } catch {
    return value.replace(/^https?:\/\/[^/]+/i, '').replace(/\/+$/, '').toLowerCase()
  }
}

export function isWebConsoleOpenAICompatibleEndpoint(base: string): boolean {
  const path = endpointPath(base)
  return !(
    path.endsWith('/v1beta') ||
    path.includes('/v1beta/') ||
    path.endsWith('/antigravity/v1') ||
    path.includes('/antigravity/v1/') ||
    path.endsWith('/antigravity/v1beta') ||
    path.includes('/antigravity/v1beta/')
  )
}

function originOf(value: string): string {
  try {
    const parsed = new URL(value.trim())
    return parsed.protocol === 'http:' || parsed.protocol === 'https:' ? parsed.origin : ''
  } catch {
    return ''
  }
}

/**
 * 创作台会把用户选中的完整 API Key 以 Bearer 头发给所选端点。
 * 端点为站内相对路径，或与当前页面 / 对外 API 地址同源时视为本站；否则返回其主机名，供界面提示 Key 会被发往外部。
 */
export function webConsoleExternalEndpointHost(endpoint: string, trustedBases: Array<string | null | undefined> = []): string {
  const origin = originOf(endpoint)
  if (!origin) return ''
  const trusted = new Set(
    [globalThis.location?.origin || '', ...trustedBases.map((base) => originOf(base || ''))].filter(Boolean),
  )
  return trusted.has(origin) ? '' : new URL(origin).host
}

export function webConsoleErrorMessage(error: unknown): string {
  if (error instanceof Error && error.message) {
    if (/quota (has been )?exceeded|quota exceeded|insufficient_quota/i.test(error.message)) {
      return '当前额度已用尽，请切换 API Key 或稍后再试。'
    }
    return error.message
  }
  return '请求失败，请稍后重试。'
}

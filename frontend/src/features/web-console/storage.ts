import type { WebConsoleSession } from './types'

const STORAGE_KEY = 'sub2api-web-console-sessions-v1'
const PREFERENCES_KEY = 'sub2api-web-console-preferences-v1'
const MAX_SESSIONS = 50

function nowIso(): string {
  return new Date().toISOString()
}

function newId(prefix: string): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return `${prefix}-${crypto.randomUUID()}`
  }
  return `${prefix}-${Date.now()}-${Math.random().toString(16).slice(2)}`
}

export function createWebConsoleSession(): WebConsoleSession {
  const now = nowIso()
  return {
    id: newId('session'),
    title: '创建新会话',
    mode: 'image',
    messages: [],
    created_at: now,
    updated_at: now,
  }
}

export function createWebConsoleMessageId(): string {
  return newId('message')
}

export const ORPHANED_IMAGE_TASK_CONTENT = '生图任务未成功提交，请重新生成。'

export function loadWebConsoleSessions(): WebConsoleSession[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as Array<WebConsoleSession & { mode?: unknown }>
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter((item) => item?.mode === 'image' && typeof item.id === 'string' && Array.isArray(item.messages))
      .map(sanitizeSessionForStorage)
      .map(failOrphanedImageMessages)
      .slice(0, MAX_SESSIONS)
  } catch {
    return []
  }
}

/** 按保存规则排序截断，返回会被淘汰的会话，便于调用方同步清理其浏览器图片缓存。 */
export function webConsoleSessionsBeyondLimit(sessions: WebConsoleSession[]): WebConsoleSession[] {
  return [...sessions]
    .sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at))
    .slice(MAX_SESSIONS)
}

export function saveWebConsoleSessions(sessions: WebConsoleSession[]): boolean {
  const normalized = sessions
    .map((session) => ({
      ...sanitizeSessionForStorage(session),
      updated_at: session.updated_at || nowIso(),
    }))
    .sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at))
    .slice(0, MAX_SESSIONS)
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(normalized))
    return true
  } catch {
    // 配额耗尽或隐私模式禁止写入时，不能让提交/轮询流程因持久化异常中断。
    return false
  }
}

// 提交阶段失败（如额度不足、网络中断）的消息没有任务 ID，永远不会被轮询；
// 旧版本会把它们以 pending 状态落盘，导致刷新后一直转圈且无法重新生成。
function failOrphanedImageMessages(session: WebConsoleSession): WebConsoleSession {
  return {
    ...session,
    messages: session.messages.map((message) => {
      const inProgress = message.status === 'pending' || message.status === 'running' || message.status === 'processing'
      if (!message.imageRequest || !inProgress || message.imageTaskId) return message
      return { ...message, status: 'failed', content: ORPHANED_IMAGE_TASK_CONTENT }
    }),
  }
}

export interface WebConsolePreferences {
  endpoint?: string
  apiKeyId?: number
  model?: string
}

export function loadWebConsolePreferences(): WebConsolePreferences {
  try {
    const parsed = JSON.parse(localStorage.getItem(PREFERENCES_KEY) || '{}') as Record<string, unknown>
    return {
      endpoint: typeof parsed.endpoint === 'string' ? parsed.endpoint : undefined,
      apiKeyId: typeof parsed.apiKeyId === 'number' && Number.isInteger(parsed.apiKeyId) ? parsed.apiKeyId : undefined,
      model: typeof parsed.model === 'string' ? parsed.model : undefined,
    }
  } catch {
    return {}
  }
}

export function saveWebConsolePreferences(preferences: WebConsolePreferences): void {
  try {
    localStorage.setItem(PREFERENCES_KEY, JSON.stringify(preferences))
  } catch {
    // 偏好只是便利功能，写入失败时忽略。
  }
}

function sanitizeSessionForStorage(session: WebConsoleSession): WebConsoleSession {
  return {
    ...session,
    messages: session.messages.map((message) => {
      const sanitized = {
        ...message,
        images: message.images?.map((image) => ({
          ...image,
          url: image.cacheKey ? '' : image.url,
          unavailable: image.cacheKey ? false : image.unavailable,
        })),
      }
      if (!message.imageRequest) return sanitized
      return {
        ...sanitized,
        imageRequest: {
          ...message.imageRequest,
          referenceImages: message.imageRequest.referenceImages?.map(sanitizeImageReferenceForStorage) || [],
          maskImage: message.imageRequest.maskImage ? sanitizeImageReferenceForStorage(message.imageRequest.maskImage) : null,
          markupImage: message.imageRequest.markupImage ? sanitizeImageReferenceForStorage(message.imageRequest.markupImage) : null,
        },
      }
    }),
  }
}

function sanitizeImageReferenceForStorage(reference: { data_url: string; name?: string; cacheKey?: string }): { data_url: string; name?: string; cacheKey?: string } {
  return {
    name: reference.name,
    cacheKey: reference.cacheKey,
    data_url: '',
  }
}

export function titleFromPrompt(prompt: string, fallback: string): string {
  const compact = prompt.trim().replace(/\s+/g, ' ')
  if (!compact) return fallback
  return compact.length > 24 ? `${compact.slice(0, 24)}...` : compact
}

import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  ORPHANED_IMAGE_TASK_CONTENT,
  loadWebConsolePreferences,
  loadWebConsoleSessions,
  saveWebConsolePreferences,
  saveWebConsoleSessions,
  webConsoleSessionsBeyondLimit,
} from '../storage'
import type { WebConsoleSession } from '../types'

function imageSession(): WebConsoleSession {
  return {
    id: 'session-image',
    title: '海报会话',
    mode: 'image',
    messages: [{
      id: 'message-image',
      role: 'assistant',
      content: '生图任务已提交，正在生成图片。',
      imageRequest: {
        prompt: '把背景换成海边',
        mode: 'edit',
        model: 'gpt-5.5',
        options: {
          size: '',
          quality: '',
          background: '',
          outputFormat: 'png',
          count: 1,
        },
        referenceImages: [{
          name: 'source.png',
          data_url: 'data:image/png;base64,c291cmNlLWltYWdl',
          cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-image/reference/0?name=source.png',
        }],
        maskImage: {
          name: 'mask.png',
          data_url: 'data:image/png;base64,bWFzay1pbWFnZQ',
          cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-image/mask/0?name=mask.png',
        },
      },
      status: 'pending',
      created_at: '2026-06-21T00:00:00.000Z',
    }],
    created_at: '2026-06-21T00:00:00.000Z',
    updated_at: '2026-06-21T00:00:00.000Z',
  }
}

describe('web console storage', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('保存生图编辑会话时不持久化参考图和蒙版 data URL', () => {
    saveWebConsoleSessions([imageSession()])

    const raw = localStorage.getItem('sub2api-web-console-sessions-v1') || ''
    expect(raw).not.toContain('c291cmNlLWltYWdl')
    expect(raw).not.toContain('bWFzay1pbWFnZQ')

    const [restored] = loadWebConsoleSessions()
    const imageRequest = restored.messages[0].imageRequest
    expect(imageRequest?.mode).toBe('edit')
    expect(imageRequest?.referenceImages).toEqual([{
      name: 'source.png',
      data_url: '',
      cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-image/reference/0?name=source.png',
    }])
    expect(imageRequest?.maskImage).toEqual({
      name: 'mask.png',
      data_url: '',
      cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-image/mask/0?name=mask.png',
    })
  })

  it('加载旧数据时丢弃已移除的对话会话', () => {
    localStorage.setItem('sub2api-web-console-sessions-v1', JSON.stringify([
      imageSession(),
      {
        ...imageSession(),
        id: 'session-chat',
        title: '旧对话',
        mode: 'chat',
      },
    ]))

    const restored = loadWebConsoleSessions()

    expect(restored).toHaveLength(1)
    expect(restored[0].id).toBe('session-image')
  })

  it('加载时把没有任务 ID 的进行中消息转为失败态，已提交任务保持不变', () => {
    const orphan = imageSession()
    const submitted = imageSession()
    submitted.id = 'session-submitted'
    submitted.messages[0] = { ...submitted.messages[0], status: 'processing', imageTaskId: 'imgtask_1' }
    saveWebConsoleSessions([orphan, submitted])

    const restored = loadWebConsoleSessions()
    const restoredOrphan = restored.find((item) => item.id === 'session-image')!.messages[0]
    const restoredSubmitted = restored.find((item) => item.id === 'session-submitted')!.messages[0]
    expect(restoredOrphan.status).toBe('failed')
    expect(restoredOrphan.content).toBe(ORPHANED_IMAGE_TASK_CONTENT)
    expect(restoredSubmitted.status).toBe('processing')
    expect(restoredSubmitted.imageTaskId).toBe('imgtask_1')
  })

  it('本地存储写入失败时返回 false 而不是抛出异常', () => {
    // 直接替换全局 localStorage：CI 的 Node 24 下 spyOn 实例方法拦截不到 jsdom 的写入。
    const setItem = vi.fn(() => {
      throw new DOMException('quota', 'QuotaExceededError')
    })
    vi.stubGlobal('localStorage', { getItem: () => null, setItem, removeItem: vi.fn(), clear: vi.fn() })
    try {
      expect(saveWebConsoleSessions([imageSession()])).toBe(false)
      expect(() => saveWebConsolePreferences({ model: 'gpt-image-2' })).not.toThrow()
      expect(setItem).toHaveBeenCalled()
    } finally {
      vi.unstubAllGlobals()
    }
    expect(saveWebConsoleSessions([imageSession()])).toBe(true)
  })

  it('超过 50 个会话时返回按更新时间淘汰的旧会话', () => {
    const sessions = Array.from({ length: 52 }, (_, index) => ({
      ...imageSession(),
      id: `session-${index}`,
      updated_at: new Date(Date.UTC(2026, 0, 1, 0, index)).toISOString(),
    }))
    expect(webConsoleSessionsBeyondLimit(sessions).map((item) => item.id)).toEqual(['session-1', 'session-0'])
  })

  it('保存并恢复端点、API Key 与模型偏好，忽略非法字段', () => {
    saveWebConsolePreferences({ endpoint: '/', apiKeyId: 7, model: 'gpt-image-2.6-flare' })
    expect(loadWebConsolePreferences()).toEqual({ endpoint: '/', apiKeyId: 7, model: 'gpt-image-2.6-flare' })
    localStorage.setItem('sub2api-web-console-preferences-v1', JSON.stringify({ endpoint: 1, apiKeyId: '7', model: null }))
    expect(loadWebConsolePreferences()).toEqual({ endpoint: undefined, apiKeyId: undefined, model: undefined })
    localStorage.setItem('sub2api-web-console-preferences-v1', '{broken')
    expect(loadWebConsolePreferences()).toEqual({})
  })
})

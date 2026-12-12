import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import WebConsoleView from '../WebConsoleView.vue'
import { AsyncImageTaskAPIError } from '@/api/asyncImageTasks'
import { loadWebConsoleSessions, saveWebConsoleSessions } from '@/features/web-console/storage'
import type { WebConsoleSession } from '@/features/web-console/types'

const keysListMock = vi.hoisted(() => vi.fn())
const keysGetByIdMock = vi.hoisted(() => vi.fn())
const fetchPublicSettingsMock = vi.hoisted(() => vi.fn())
const createImageTaskMock = vi.hoisted(() => vi.fn())
const getImageTaskMock = vi.hoisted(() => vi.fn())
const listModelsMock = vi.hoisted(() => vi.fn())
const taskAssetsMock = vi.hoisted(() => vi.fn((task: { assets?: unknown[] }) => task.assets || []))
const appStore = vi.hoisted(() => ({
  cachedPublicSettings: {
    api_base_url: 'https://api.example.com',
    custom_endpoints: [],
    web_console_default_endpoint: '',
  },
  fetchPublicSettings: fetchPublicSettingsMock,
}))

vi.mock('@/features/web-console/utils', async (importOriginal) => ({
  webConsoleExternalEndpointHost: (await importOriginal<typeof import('@/features/web-console/utils')>()).webConsoleExternalEndpointHost,
  isWebConsoleOpenAICompatibleEndpoint: (endpoint: string) => {
    const path = new URL(endpoint, 'https://app.example.com').pathname.replace(/\/+$/, '').toLowerCase()
    return !(path.endsWith('/v1beta') || path.includes('/v1beta/') || path.endsWith('/antigravity/v1') || path.includes('/antigravity/v1/'))
  },
  webConsoleErrorMessage: (error: unknown) => error instanceof Error ? error.message : '请求失败，请稍后重试。',
}))

vi.mock('@/api', () => ({
  keysAPI: {
    list: keysListMock,
    getById: keysGetByIdMock,
  },
  asyncImageTasksAPI: {
    create: createImageTaskMock,
    get: getImageTaskMock,
    listModels: listModelsMock,
    taskAssets: taskAssetsMock,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/components/layout/AppLayout.vue', () => ({
  default: {
    template: '<main><slot /></main>',
  },
}))

vi.mock('@/components/icons/Icon.vue', () => ({
  default: {
    props: ['name'],
    template: '<span data-testid="icon">{{ name }}</span>',
  },
}))

vi.mock('@/components/common/Select.vue', () => ({
  default: {
    props: ['modelValue', 'options', 'ariaLabel', 'disabled'],
    emits: ['update:modelValue', 'change'],
    data() {
      return { isOpen: false }
    },
    computed: {
      selectedLabel() {
        const selected = this.options.find((option: { value: unknown }) => String(option.value) === String(this.modelValue))
        return selected?.label || this.options[0]?.label || ''
      },
    },
    methods: {
      selectOption(option: { value: unknown }) {
        this.$emit('update:modelValue', option.value)
        this.$emit('change', option.value)
        this.isOpen = false
      },
    },
    template: `
      <div>
        <button type="button" :aria-label="ariaLabel || 'Select option'" :disabled="disabled" @click="isOpen = !isOpen">
          {{ selectedLabel }}
        </button>
        <Teleport to="body">
          <div v-if="isOpen">
            <button
              v-for="option in options"
              :key="String(option.value)"
              type="button"
              role="option"
              @click="selectOption(option)"
            >
              {{ option.label }}
            </button>
          </div>
        </Teleport>
      </div>
    `,
  },
}))

function session(overrides: Partial<WebConsoleSession>): WebConsoleSession {
  return {
    id: 'session-image',
    title: '海报会话',
    mode: 'image',
    messages: [{
      id: 'message-1',
      role: 'user',
      content: '旧消息',
      created_at: '2026-05-28T00:00:00.000Z',
    }],
    created_at: '2026-05-28T00:00:00.000Z',
    updated_at: '2026-05-28T00:00:00.000Z',
    ...overrides,
  }
}

async function openSelect(wrapper: ReturnType<typeof mount>, ariaLabel: string): Promise<void> {
  await wrapper.get(`button[aria-label="${ariaLabel}"]`).trigger('click')
  await flushPromises()
}

function pngFile(name: string, width: number, height: number, colorType = 6): File {
  const bytes = new Uint8Array(45)
  bytes.set([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a], 0)
  const view = new DataView(bytes.buffer)
  view.setUint32(8, 13)
  bytes.set([0x49, 0x48, 0x44, 0x52], 12)
  view.setUint32(16, width)
  view.setUint32(20, height)
  bytes[24] = 8
  bytes[25] = colorType
  view.setUint32(33, 0)
  bytes.set([0x49, 0x45, 0x4e, 0x44], 37)
  return new File([bytes], name, { type: 'image/png' })
}

function selectOptionTexts(): string[] {
  return Array.from(document.body.querySelectorAll('[role="option"]')).map((option) => option.textContent?.trim() || '')
}

describe('WebConsoleView', () => {
  beforeEach(() => {
    localStorage.clear()
    appStore.cachedPublicSettings = {
      api_base_url: 'https://api.example.com',
      custom_endpoints: [],
      web_console_default_endpoint: '',
    }
    fetchPublicSettingsMock.mockResolvedValue(appStore.cachedPublicSettings)
    createImageTaskMock.mockReset()
    getImageTaskMock.mockReset()
    listModelsMock.mockReset()
    listModelsMock.mockRejectedValue(new Error('models unavailable'))
    keysGetByIdMock.mockReset()
    keysGetByIdMock.mockRejectedValue(new Error('API Key not found'))
    taskAssetsMock.mockClear()
    keysListMock.mockResolvedValue({
      items: [{
        id: 1,
        name: '测试 Key',
        key: 'sk-test',
        status: 'active',
        quota: 10,
        quota_used: 0,
        group: {
          name: '默认组',
          platform: 'openai',
          subscription_type: 'balance',
        },
      }],
    })
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('移动端提供会话切换、新建和删除入口', async () => {
    saveWebConsoleSessions([
      session({ id: 'session-avatar', title: '头像会话' }),
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [],
        updated_at: '2026-05-28T00:01:00.000Z',
      }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    const sessionSelect = wrapper.get('button[aria-label="切换会话"]')
    expect(sessionSelect.text()).toContain('海报会话')
    expect(wrapper.get('button[aria-label="新建会话"]').exists()).toBe(true)
    expect(wrapper.get('button[aria-label="删除当前会话"]').exists()).toBe(true)

    await openSelect(wrapper, '切换会话')
    expect(selectOptionTexts().join('\n')).toContain('海报会话')
    expect(selectOptionTexts().join('\n')).toContain('头像会话')
    await wrapper.get('button[aria-label="切换会话"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('尺寸')

    await openSelect(wrapper, '切换会话')
    const optionCountBefore = document.body.querySelectorAll('[role="option"]').length
    await wrapper.get('button[aria-label="切换会话"]').trigger('click')
    await wrapper.get('button[aria-label="新建会话"]').trigger('click')
    await flushPromises()
    await openSelect(wrapper, '切换会话')
    expect(document.body.querySelectorAll('[role="option"]')).toHaveLength(optionCountBefore + 1)
    await wrapper.get('button[aria-label="切换会话"]').trigger('click')

    await wrapper.get('button[aria-label="删除当前会话"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('旧消息')

    await openSelect(wrapper, '切换会话')
    const remainingSessions = selectOptionTexts().join('\n')
    expect(remainingSessions).not.toContain('创建新会话')
    expect(remainingSessions).toContain('海报会话')
    expect(remainingSessions).toContain('头像会话')
    await wrapper.get('button[aria-label="切换会话"]').trigger('click')
  })

  it('删除生图会话时仅移除本地 session，不调用已删除的归档任务接口', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '已生成 1 张图片。',
          images: [],
          imageTaskId: 101,
          imageRequest: {
            prompt: '画一张海报',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'completed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
        updated_at: '2026-05-28T00:01:00.000Z',
      }),
      session({ id: 'session-avatar', title: '头像会话' }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.get('button[aria-label="删除当前会话"]').trigger('click')
    await flushPromises()

    const stored = JSON.parse(localStorage.getItem('sub2api-web-console-sessions-v1') || '[]') as WebConsoleSession[]
    expect(stored.some((item) => item.id === 'session-image')).toBe(false)
    expect(stored.some((item) => item.id === 'session-avatar')).toBe(true)
  })

  it('默认只展示生图能力，不再提供对话模式', async () => {
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(wrapper.text()).toContain('开始一次生图')
    expect(wrapper.text()).toContain('生成')
    expect(wrapper.text()).not.toContain('对话')
    expect(wrapper.findAll('button').some((button) => button.text() === '发送')).toBe(false)
  })

  it('只展示 OpenAI-compatible 端点和 OpenAI / 复合分组 API Key', async () => {
    appStore.cachedPublicSettings = {
      api_base_url: 'https://api.example.com',
      custom_endpoints: [
        {
          name: 'Gemini',
          endpoint: 'https://api.example.com/v1beta',
          description: '',
        },
        {
          name: 'OpenAI v1',
          endpoint: 'https://openai.example.com/v1',
          description: '',
        },
      ],
      web_console_default_endpoint: '',
    }
    keysListMock.mockResolvedValue({
      items: [
        {
          id: 1,
          name: 'OpenAI Key',
          key: 'sk-openai',
          status: 'active',
          quota: 10,
          quota_used: 0,
          group: {
            name: 'OpenAI 组',
            platform: 'openai',
            subscription_type: 'balance',
          },
        },
        {
          id: 2,
          name: 'Anthropic Key',
          key: 'sk-anthropic',
          status: 'active',
          quota: 10,
          quota_used: 0,
          group: {
            name: 'Anthropic 组',
            platform: 'anthropic',
            subscription_type: 'balance',
          },
        },
        {
          id: 3,
          name: 'Composite Key',
          key: 'sk-composite',
          status: 'active',
          quota: 10,
          quota_used: 0,
          group: {
            name: '复合组',
            platform: 'composite',
            subscription_type: 'subscription',
          },
        },
      ],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await openSelect(wrapper, 'API Key / 额度')
    const keyOptions = selectOptionTexts().join('\n')
    expect(keyOptions).toContain('OpenAI Key')
    expect(keyOptions).toContain('Composite Key')
    expect(keyOptions).not.toContain('Anthropic Key')
    await wrapper.get('button[aria-label="API Key / 额度"]').trigger('click')

    await openSelect(wrapper, 'API 端点')
    const endpointOptions = selectOptionTexts().join('\n')
    expect(endpointOptions).toContain('主端点')
    expect(endpointOptions).toContain('OpenAI v1')
    expect(endpointOptions).not.toContain('Gemini')
    await wrapper.get('button[aria-label="API 端点"]').trigger('click')

    const keySelect = wrapper.get('button[aria-label="API Key / 额度"]')
    expect(keySelect.text()).toContain('OpenAI Key')
    expect(keySelect.text()).not.toContain('Anthropic Key')

    await openSelect(wrapper, '模型')
    const modelOptions = selectOptionTexts()
    expect(modelOptions).toEqual([
      'GPT Image 2.6 Sunburst（精细）',
      'GPT Image 2.6 Flare（快速）',
      'GPT Image 2.5 Sunburst（精细）',
      'GPT Image 2.5 Flare（快速）',
      'GPT Image 2',
      'GPT Image 1.5',
    ])
    expect(wrapper.get('button[aria-label="模型"]').text()).toBe('GPT Image 2')
    await wrapper.get('button[aria-label="模型"]').trigger('click')
  })

  it('复合分组 API Key 可以直接提交生图任务', async () => {
    keysListMock.mockResolvedValue({
      items: [{
        id: 5,
        name: 'Composite Key',
        key: 'sk-composite',
        status: 'active',
        quota: 10,
        quota_used: 0,
        group: {
          name: '复合组',
          platform: 'composite',
          subscription_type: 'subscription',
        },
      }],
    })
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_composite',
        task_id: 'imgtask_composite',
        status: 'processing',
      },
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    const keySelect = wrapper.get('button[aria-label="API Key / 额度"]')
    expect(keySelect.text()).toContain('Composite Key')
    expect(wrapper.text()).not.toContain('当前端点仅支持')

    await wrapper.get('textarea').setValue('画一只猫')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledTimes(1)
    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      api_key: 'sk-composite',
      model: 'gpt-image-2',
    }))
  })

  it('没有 OpenAI / 复合分组 API Key 时展示明确提示且不发起生图请求', async () => {
    appStore.cachedPublicSettings = {
      api_base_url: 'https://api.example.com',
      custom_endpoints: [],
      web_console_default_endpoint: '',
    }
    keysListMock.mockResolvedValue({
      items: [{
        id: 1,
        name: 'Anthropic Key',
        key: 'sk-anthropic',
        status: 'active',
        quota: 10,
        quota_used: 0,
        group: {
          name: 'Anthropic 组',
          platform: 'anthropic',
          subscription_type: 'balance',
        },
      }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    const keySelect = wrapper.get('button[aria-label="API Key / 额度"]')
    expect(keySelect.text()).toContain('当前端点无可用 API Key')
    expect(wrapper.text()).toContain('当前端点仅支持 OpenAI / 复合 分组的 API Key')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()

    await wrapper.get('textarea').setValue('你好')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('当前端点仅支持 OpenAI / 复合 分组的 API Key')
    expect(createImageTaskMock).not.toHaveBeenCalled()
  })

  it('管理员指定的自定义默认端点仍使用绝对 URL', async () => {
    appStore.cachedPublicSettings = {
      api_base_url: 'https://api.example.com',
      custom_endpoints: [{
        name: '备用线路',
        endpoint: 'https://backup.example.com/v1',
        description: '',
      }],
      web_console_default_endpoint: 'https://backup.example.com/v1',
    }
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_backup',
        task_id: 'imgtask_backup',
        status: 'processing',
      },
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(wrapper.get('button[aria-label="API 端点"]').text()).toContain('备用线路')
    expect(wrapper.get('[data-testid="external-endpoint-warning"]').text()).toContain('backup.example.com')
    await wrapper.get('textarea').setValue('画一张海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      endpoint: 'https://backup.example.com/v1',
    }))
  })

  it('通过任务接口提交图片生成请求', async () => {
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_101',
        task_id: 'imgtask_101',
        status: 'completed',
        assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_101',
      task_id: 'imgtask_101',
      status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(wrapper.text()).not.toContain('Images 原生接口')
    expect(wrapper.find('[data-testid="external-endpoint-warning"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('响应模式')
    await wrapper.get('textarea').setValue('画一只猫')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledTimes(1)
    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      api_key: 'sk-test',
      endpoint: '/',
      model: 'gpt-image-2',
      prompt: '画一只猫',
    }))
    expect(wrapper.find('a[title="打开图片"]').exists()).toBe(false)
  })

  it('生图完成后只拉取一次服务器资产并写入浏览器图片缓存', async () => {
    const cachePut = vi.fn()
    const cacheMatch = vi.fn().mockResolvedValue(null)
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: cacheMatch,
        put: cachePut,
      }),
    })
    vi.stubGlobal('fetch', vi.fn(async () => new Response(new Blob(['png'], { type: 'image/png' }), {
      status: 200,
      headers: { 'Content-Type': 'image/png' },
    })))
    const originalCreateObjectURL = URL.createObjectURL
    const originalRevokeObjectURL = URL.revokeObjectURL
    const createObjectURL = vi.fn(() => 'blob:web-console-image-1')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true })
    localStorage.setItem('auth_token', 'user-token')
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_104',
        task_id: 'imgtask_104',
        status: 'processing',
        assets: [],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_104',
      task_id: 'imgtask_104',
      status: 'completed',
      assets: [{
        id: 7,
        record_id: 42,
        asset_index: 0,
        mime_type: 'image/png',
        extension: '.png',
        bytes: 3,
        sha256: 'hash',
        url: 'https://bucket.example/images/imgtask_104-0.png?signature=test',
      }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.get('textarea').setValue('画一张海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await flushPromises()

    expect(fetch).toHaveBeenCalledWith('https://bucket.example/images/imgtask_104-0.png?signature=test')
    expect(cachePut).toHaveBeenCalledWith('/__sub2api_web_console_image_cache__/7?v=hash', expect.any(Response))
    expect(wrapper.find('img').attributes('src')).toBe('blob:web-console-image-1')
    const stored = JSON.parse(localStorage.getItem('sub2api-web-console-sessions-v1') || '[]') as WebConsoleSession[]
    const assistant = stored[0].messages.find((message) => message.role === 'assistant')
    expect(assistant?.images?.[0]).toEqual(expect.objectContaining({
      url: '',
      cacheKey: '/__sub2api_web_console_image_cache__/7?v=hash',
      assetId: 7,
    }))
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).not.toContain('signature=test')

    wrapper.unmount()
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:web-console-image-1')
    Object.defineProperty(URL, 'createObjectURL', { value: originalCreateObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: originalRevokeObjectURL, configurable: true })
  })

  it('对象存储未配置 CORS 时降级为预签名直链展示且不持久化签名', async () => {
    const signedURL = 'https://bucket.example/images/imgtask_107-0.png?signature=test'
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn().mockResolvedValue(null),
        put: vi.fn(),
      }),
    })
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    localStorage.setItem('auth_token', 'user-token')
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_107',
        task_id: 'imgtask_107',
        status: 'processing',
        assets: [],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_107',
      task_id: 'imgtask_107',
      status: 'completed',
      assets: [{
        id: 9,
        record_id: 44,
        asset_index: 0,
        mime_type: 'image/png',
        extension: '.png',
        bytes: 3,
        sha256: 'hash-cors',
        url: signedURL,
      }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.get('textarea').setValue('画一张跨域海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await flushPromises()

    expect(fetch).toHaveBeenCalledWith(signedURL)
    expect(wrapper.find('img').attributes('src')).toBe(signedURL)
    expect(wrapper.text()).toContain('已生成 1 张图片。')
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).not.toContain('signature=test')
  })

  it('重新进入创作台时从浏览器图片缓存恢复本地图片', async () => {
    const cachedResponse = () => new Response(new Blob(['cached-png'], { type: 'image/png' }), {
      status: 200,
      headers: { 'Content-Type': 'image/png' },
    })
    const cacheMatch = vi.fn().mockImplementation(() => Promise.resolve(cachedResponse()))
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: cacheMatch,
        put: vi.fn(),
      }),
    })
    vi.stubGlobal('fetch', vi.fn())
    const originalCreateObjectURL = URL.createObjectURL
    const originalRevokeObjectURL = URL.revokeObjectURL
    const createObjectURL = vi.fn(() => 'blob:web-console-cached-image')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true })
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '已生成 1 张图片。',
          created_at: '2026-05-28T00:00:00.000Z',
          status: 'completed',
          imageRequest: {
            prompt: '画一张海报',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          images: [{
            url: '',
            alt: '画一张海报',
            assetId: 7,
            cacheKey: '/__sub2api_web_console_image_cache__/7?v=hash',
            sha256: 'hash',
            mimeType: 'image/png',
            extension: '.png',
          }],
        }],
      }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(cacheMatch).toHaveBeenCalledWith('/__sub2api_web_console_image_cache__/7?v=hash')
    expect(fetch).not.toHaveBeenCalled()
    expect(getImageTaskMock).not.toHaveBeenCalled()
    expect(wrapper.find('img').attributes('src')).toBe('blob:web-console-cached-image')
    expect(wrapper.text()).toContain('已生成 1 张图片。')

    wrapper.unmount()
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:web-console-cached-image')
    Object.defineProperty(URL, 'createObjectURL', { value: originalCreateObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: originalRevokeObjectURL, configurable: true })
  })

  it('进入创作台时只恢复当前会话图片且切回不重复创建 blob URL', async () => {
    const cachedResponse = () => new Response(new Blob(['cached-png'], { type: 'image/png' }), {
      status: 200,
      headers: { 'Content-Type': 'image/png' },
    })
    const cacheMatch = vi.fn().mockImplementation((key: string) => Promise.resolve(
      key.includes('/7?') ? cachedResponse() : null
    ))
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: cacheMatch,
        put: vi.fn(),
      }),
    })
    const originalCreateObjectURL = URL.createObjectURL
    const originalRevokeObjectURL = URL.revokeObjectURL
    const createObjectURL = vi.fn(() => 'blob:web-console-current-image')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true })
    saveWebConsoleSessions([
      session({
        id: 'session-current',
        title: '当前海报',
        mode: 'image',
        updated_at: '2026-05-28T00:02:00.000Z',
        messages: [{
          id: 'message-current',
          role: 'assistant',
          content: '已生成 1 张图片。',
          created_at: '2026-05-28T00:00:00.000Z',
          status: 'completed',
          imageRequest: {
            prompt: '当前图片',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          images: [{
            url: '',
            alt: '当前图片',
            assetId: 7,
            cacheKey: '/__sub2api_web_console_image_cache__/7?v=hash',
          }],
        }],
      }),
      session({
        id: 'session-old',
        title: '旧海报',
        mode: 'image',
        updated_at: '2026-05-28T00:01:00.000Z',
        messages: [{
          id: 'message-old',
          role: 'assistant',
          content: '已生成 1 张图片。',
          created_at: '2026-05-28T00:00:00.000Z',
          status: 'completed',
          imageRequest: {
            prompt: '旧图片',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          images: [{
            url: '',
            alt: '旧图片',
            assetId: 8,
            cacheKey: '/__sub2api_web_console_image_cache__/8?v=hash',
          }],
        }],
      }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(cacheMatch).toHaveBeenCalledWith('/__sub2api_web_console_image_cache__/7?v=hash')
    expect(cacheMatch).not.toHaveBeenCalledWith('/__sub2api_web_console_image_cache__/8?v=hash')
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    expect(wrapper.find('img').attributes('src')).toBe('blob:web-console-current-image')

    await openSelect(wrapper, '切换会话')
    Array.from(document.body.querySelectorAll('[role="option"]'))
      .find((option) => option.textContent?.trim() === '旧海报')
      ?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()

    await openSelect(wrapper, '切换会话')
    Array.from(document.body.querySelectorAll('[role="option"]'))
      .find((option) => option.textContent?.trim() === '当前海报')
      ?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    await flushPromises()

    expect(createObjectURL).toHaveBeenCalledTimes(1)

    wrapper.unmount()
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:web-console-current-image')
    Object.defineProperty(URL, 'createObjectURL', { value: originalCreateObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: originalRevokeObjectURL, configurable: true })
  })

  it('浏览器图片缓存写入失败时仍展示当前生成结果', async () => {
    const cachePut = vi.fn().mockRejectedValue(new Error('quota exceeded'))
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn().mockResolvedValue(null),
        put: cachePut,
      }),
    })
    vi.stubGlobal('fetch', vi.fn(async () => new Response(new Blob(['png'], { type: 'image/png' }), {
      status: 200,
      headers: { 'Content-Type': 'image/png' },
    })))
    const originalCreateObjectURL = URL.createObjectURL
    const originalRevokeObjectURL = URL.revokeObjectURL
    Object.defineProperty(URL, 'createObjectURL', { value: vi.fn(() => 'blob:web-console-image-fail-open'), configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: vi.fn(), configurable: true })
    localStorage.setItem('auth_token', 'user-token')
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_106',
        task_id: 'imgtask_106',
        status: 'processing',
        assets: [],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_106',
      task_id: 'imgtask_106',
      status: 'completed',
      assets: [{
        id: 8,
        record_id: 43,
        asset_index: 0,
        mime_type: 'image/png',
        extension: '.png',
        bytes: 3,
        sha256: 'hash-2',
        url: 'https://bucket.example/images/imgtask_106-0.png?signature=test',
      }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.get('textarea').setValue('画一张海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await flushPromises()

    expect(cachePut).toHaveBeenCalled()
    expect(wrapper.find('img').attributes('src')).toBe('blob:web-console-image-fail-open')
    expect(wrapper.text()).toContain('已生成 1 张图片。')
    const stored = JSON.parse(localStorage.getItem('sub2api-web-console-sessions-v1') || '[]') as WebConsoleSession[]
    const assistant = stored[0].messages.find((message) => message.role === 'assistant')
    expect(assistant?.images?.[0]).toEqual(expect.objectContaining({
      url: '',
      cacheKey: '/__sub2api_web_console_image_cache__/8?v=hash-2',
      unavailable: false,
    }))

    wrapper.unmount()
    Object.defineProperty(URL, 'createObjectURL', { value: originalCreateObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: originalRevokeObjectURL, configurable: true })
  })

  it('编辑模式上传参考图和蒙版后通过 Responses 任务接口提交 reference_images 与 mask_image', async () => {
    const cachePut = vi.fn()
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn().mockResolvedValue(null),
        put: cachePut,
      }),
    })
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_101',
        task_id: 'imgtask_101',
        status: 'completed',
        assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_101',
      task_id: 'imgtask_101',
      status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.findAll('button').find((button) => button.text() === '编辑')!.trigger('click')
    const fileInputs = wrapper.findAll('input[type="file"]')
    const sourceFile = new File(['source-image'], 'source.png', { type: 'image/png' })
    Object.defineProperty(fileInputs[0].element, 'files', { value: [sourceFile], configurable: true })
    await fileInputs[0].trigger('change')
    await new Promise((resolve) => setTimeout(resolve, 0))
    await flushPromises()

    const firstMaskFile = pngFile('mask-old.png', 1024, 1024)
    Object.defineProperty(fileInputs[1].element, 'files', { value: [firstMaskFile], configurable: true })
    await fileInputs[1].trigger('change')
    await new Promise((resolve) => setTimeout(resolve, 0))
    await flushPromises()
    expect(wrapper.text()).toContain('mask-old.png')

    await wrapper.get('button[title="移除蒙版"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).not.toContain('mask-old.png')

    const maskFile = pngFile('mask.png', 1024, 1024)
    Object.defineProperty(fileInputs[1].element, 'files', { value: [maskFile], configurable: true })
    await fileInputs[1].trigger('change')
    // jsdom 的 FileReader 读取耗时随运行器负载变化：等蒙版真正载入后再提交，避免 CI 上偶发竞态。
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.text()).toContain('mask.png')
    })

    await wrapper.get('textarea').setValue('把背景换成海边')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      mode: 'edit',
      prompt: '把背景换成海边',
      reference_images: [expect.objectContaining({
        name: 'source.png',
        data_url: expect.stringMatching(/^data:image\/png;base64,/),
      })],
      mask_image: expect.objectContaining({
        name: 'mask.png',
        data_url: expect.stringMatching(/^data:image\/png;base64,/),
      }),
      options: expect.objectContaining({
        outputFormat: 'png',
        outputCompression: null,
      }),
    }))
    const saved = loadWebConsoleSessions()
    const savedAssistant = saved[0].messages.find((message) => message.role === 'assistant')
    expect(savedAssistant?.imageRequest?.mode).toBe('edit')
    expect(savedAssistant?.imageRequest?.referenceImages).toEqual([expect.objectContaining({
      name: 'source.png',
      data_url: '',
      cacheKey: expect.stringContaining('/edit-references/'),
    })])
    expect(savedAssistant?.imageRequest?.maskImage).toEqual(expect.objectContaining({
      name: 'mask.png',
      data_url: '',
      cacheKey: expect.stringContaining('/edit-references/'),
    }))
    expect(cachePut).toHaveBeenCalledWith(expect.stringContaining('/edit-references/'), expect.any(Response))
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).not.toContain('c291cmNlLWltYWdl')
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).not.toContain('iVBORw0KGgo')
  })

  it('刷新后可从浏览器缓存恢复编辑参考图并重新生成', async () => {
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn(async (cacheKey: string) => {
          if (cacheKey.includes('/reference/')) {
            // Node 20 Response.blob() produces a Node Blob, which jsdom FileReader
            // rejects. Cache storage in a browser returns a Blob from the same realm.
            return { blob: async () => new Blob(['source-image'], { type: 'image/png' }) }
          }
          if (cacheKey.includes('/mask/')) {
            return { blob: async () => new Blob(['mask-image'], { type: 'image/png' }) }
          }
          return null
        }),
        put: vi.fn(),
      }),
    })
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-refresh-retry',
          role: 'assistant',
          content: '生图失败：上游临时不可用',
          images: [],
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
              data_url: '',
              cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-refresh-retry/reference/0?name=source.png',
            }],
            maskImage: {
              name: 'mask.png',
              data_url: '',
              cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-refresh-retry/mask/0?name=mask.png',
            },
          },
          status: 'failed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_109',
        task_id: 'imgtask_109',
        status: 'completed',
        assets: [{ url: 'data:image/png;base64,ZmFrZS0z', asset_index: 0 }],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_109',
      task_id: 'imgtask_109',
      status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZS0z', asset_index: 0 }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.findAll('button').find((button) => button.text().includes('重新生成'))!.trigger('click')
    await new Promise((resolve) => setTimeout(resolve, 0))
    await flushPromises()
    await flushPromises()

    await vi.waitFor(() => {
      expect(createImageTaskMock, wrapper.text()).toHaveBeenCalledWith(expect.objectContaining({
        mode: 'edit',
        prompt: '把背景换成海边',
        reference_images: [expect.objectContaining({
          name: 'source.png',
          data_url: 'data:image/png;base64,c291cmNlLWltYWdl',
        })],
        mask_image: expect.objectContaining({
          name: 'mask.png',
          data_url: 'data:image/png;base64,bWFzay1pbWFnZQ==',
        }),
      }))
    })
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).not.toContain('c291cmNlLWltYWdl')
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).not.toContain('bWFzay1pbWFnZQ')
  })

  it('刷新后编辑参考图缓存失效时不创建重新生成任务', async () => {
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn().mockResolvedValue(null),
        put: vi.fn(),
      }),
    })
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-cache-miss',
          role: 'assistant',
          content: '生图失败：上游临时不可用',
          images: [],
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
              data_url: '',
              cacheKey: '/__sub2api_web_console_image_cache__/edit-references/session-image/message-cache-miss/reference/0?name=source.png',
            }],
            maskImage: null,
          },
          status: 'failed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.findAll('button').find((button) => button.text().includes('重新生成'))!.trigger('click')
    await new Promise((resolve) => setTimeout(resolve, 0))
    await flushPromises()

    expect(createImageTaskMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('该编辑请求的参考图缓存已失效，请重新添加参考图后再编辑。')
    expect(wrapper.text()).toContain('生图失败：上游临时不可用')
  })

  it('编辑模式没有参考图时阻止提交', async () => {
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.findAll('button').find((button) => button.text() === '编辑')!.trigger('click')
    await wrapper.get('textarea').setValue('只上传蒙版不应提交')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('编辑模式需要至少添加一张参考图。')
    expect(createImageTaskMock).not.toHaveBeenCalled()
  })

  it('生图任务失败时展示上游失败提示', async () => {
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_103',
        task_id: 'imgtask_103',
        status: 'processing',
        assets: [],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_103',
      task_id: 'imgtask_103',
      status: 'failed',
      assets: [],
      error: { message: '上游生图服务暂时不可用：upstream_error: policy rejected' },
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.get('textarea').setValue('画一张海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('生图失败：上游生图服务暂时不可用：upstream_error: policy rejected')
  })

  it('本地轮询失败但上游任务已完成时会恢复图片结果', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '生图失败：临时拉取失败',
          images: [],
          imageTaskId: 'imgtask_105',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: 'https://api.example.com',
          imageRequest: {
            prompt: '画一张海报',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'failed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_105',
      task_id: 'imgtask_105',
      status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(getImageTaskMock).toHaveBeenCalledWith('/', 'sk-test', 'imgtask_105', expect.any(AbortSignal))
    expect(wrapper.text()).toContain('已生成 1 张图片。')
    expect(wrapper.find('img').attributes('src')).toBe('data:image/png;base64,ZmFrZQ==')
  })

  it('浏览器图片缓存丢失时会通过上游任务重新获取桶内结果', async () => {
    const cachePut = vi.fn()
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn().mockResolvedValue(null),
        put: cachePut,
      }),
    })
    vi.stubGlobal('fetch', vi.fn(async () => new Response(new Blob(['png'], { type: 'image/png' }), {
      status: 200,
      headers: { 'Content-Type': 'image/png' },
    })))
    const originalCreateObjectURL = URL.createObjectURL
    const originalRevokeObjectURL = URL.revokeObjectURL
    Object.defineProperty(URL, 'createObjectURL', { value: vi.fn(() => 'blob:web-console-image-restored'), configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: vi.fn(), configurable: true })
    localStorage.setItem('auth_token', 'user-token')
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '已生成 1 张图片。',
          images: [{
            url: '',
            cacheKey: '/__sub2api_web_console_image_cache__/9?v=old-hash',
            assetId: 9,
            sha256: 'old-hash',
            mimeType: 'image/png',
            extension: '.png',
            unavailable: false,
          }],
          imageTaskId: 'imgtask_107',
          imageTaskApiKeyId: 1,
          imageRequest: {
            prompt: '画一张海报',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'completed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_107',
      task_id: 'imgtask_107',
      status: 'completed',
      assets: [{
        id: 9,
        record_id: 44,
        asset_index: 0,
        mime_type: 'image/png',
        extension: '.png',
        bytes: 3,
        sha256: 'new-hash',
        url: 'https://bucket.example/images/imgtask_107-0.png?signature=new',
      }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(getImageTaskMock).toHaveBeenCalledWith('/', 'sk-test', 'imgtask_107', expect.any(AbortSignal))
    expect(fetch).toHaveBeenCalledWith('https://bucket.example/images/imgtask_107-0.png?signature=new')
    expect(cachePut).toHaveBeenCalledWith('/__sub2api_web_console_image_cache__/9?v=new-hash', expect.any(Response))
    expect(wrapper.find('img').attributes('src')).toBe('blob:web-console-image-restored')
    expect(wrapper.text()).not.toContain('本地图片缓存不可用')

    wrapper.unmount()
    Object.defineProperty(URL, 'createObjectURL', { value: originalCreateObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: originalRevokeObjectURL, configurable: true })
  })

  it('按保存的 API Key ID 跨页恢复生图任务，不使用当前选中的 Key', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-paginated-key',
        title: '跨页 Key 任务',
        mode: 'image',
        messages: [{
          id: 'message-paginated-key',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_paginated_key',
          imageTaskApiKeyId: 2,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '用原 Key 恢复',
            model: 'gpt-image-2',
            options: { size: '', quality: '', background: '', outputFormat: 'png', count: 1 },
          },
          status: 'processing',
          created_at: '2026-08-03T00:00:00.000Z',
        }],
      }),
    ])
    const keyBase = {
      status: 'active',
      quota: 10,
      quota_used: 0,
      group: { name: 'OpenAI 组', platform: 'openai', subscription_type: 'balance' },
    }
    keysListMock.mockImplementation((page: number) => Promise.resolve(page === 1
      ? { items: [{ id: 1, name: '当前 Key', key: 'sk-current', ...keyBase }], page: 1, page_size: 100, pages: 2, total: 2 }
      : { items: [{ id: 2, name: '原 Key', key: 'sk-original', ...keyBase }], page: 2, page_size: 100, pages: 2, total: 2 }))
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_paginated_key',
      task_id: 'imgtask_paginated_key',
      status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(keysListMock).toHaveBeenCalledWith(2, 100, { status: 'active' })
    expect(keysGetByIdMock).not.toHaveBeenCalled()
    expect(getImageTaskMock).toHaveBeenCalledWith('/', 'sk-original', 'imgtask_paginated_key', expect.any(AbortSignal))
    expect(getImageTaskMock).not.toHaveBeenCalledWith('/', 'sk-current', 'imgtask_paginated_key', expect.anything())
    expect(wrapper.text()).toContain('已生成 1 张图片。')

    wrapper.unmount()
  })

  it('原 API Key 不可用时保留任务引用且不使用其他 Key 轮询', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-disabled-key',
        title: '已停用 Key 任务',
        mode: 'image',
        messages: [{
          id: 'message-disabled-key',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_disabled_key',
          imageTaskApiKeyId: 99,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '保留原任务',
            model: 'gpt-image-2',
            options: { size: '', quality: '', background: '', outputFormat: 'png', count: 1 },
          },
          status: 'processing',
          created_at: '2026-08-03T00:00:00.000Z',
        }],
      }),
    ])
    keysGetByIdMock.mockResolvedValue({
      id: 99,
      name: '原 Key',
      key: 'sk-disabled',
      status: 'inactive',
      quota: 10,
      quota_used: 0,
      group: { name: 'OpenAI 组', platform: 'openai', subscription_type: 'balance' },
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(keysGetByIdMock).toHaveBeenCalledWith(99)
    expect(getImageTaskMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('原 API Key #99 当前不可用')
    const stored = loadWebConsoleSessions()
    expect(stored[0].messages[0]).toEqual(expect.objectContaining({
      imageTaskId: 'imgtask_disabled_key',
      imageTaskApiKeyId: 99,
      imageTaskEndpoint: '/',
      status: 'processing',
    }))

    wrapper.unmount()
  })

  it('旧版数字任务不会再请求已移除的 fork 任务接口', async () => {
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({
        match: vi.fn().mockResolvedValue(null),
        put: vi.fn(),
      }),
    })
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '已生成 1 张图片。',
          images: [],
          imageTaskId: 108,
          imageRequest: {
            prompt: '画一张海报',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'completed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])
    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(getImageTaskMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('已生成 1 张图片。')

    wrapper.unmount()
  })

  it('任务已过期时停止轮询并清除本地失效任务引用', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-image-expired',
        title: '过期生图会话',
        mode: 'image',
        messages: [{
          id: 'message-image-expired',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_expired',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '一张过期的海报',
            model: 'gpt-image-2',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'processing',
          created_at: '2026-08-01T00:00:00.000Z',
        }],
      }),
    ])
    getImageTaskMock.mockRejectedValue(new AsyncImageTaskAPIError(
      'image task not found',
      404,
      'IMAGE_TASK_NOT_FOUND',
    ))

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await flushPromises()

    expect(getImageTaskMock).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('生图任务已过期或不存在，请重新生成。')
    const stored = JSON.parse(localStorage.getItem('sub2api-web-console-sessions-v1') || '[]') as WebConsoleSession[]
    expect(stored[0].messages[0]).toEqual(expect.objectContaining({
      status: 'failed',
      content: '生图任务已过期或不存在，请重新生成。',
    }))
    expect(stored[0].messages[0].imageTaskId).toBeUndefined()
    expect(stored[0].messages[0].imageTaskApiKeyId).toBeUndefined()
    expect(stored[0].messages[0].imageTaskEndpoint).toBeUndefined()

    wrapper.unmount()
  })

  it('临时限流仍会等待后重试并恢复已完成任务', async () => {
    vi.useFakeTimers()
    saveWebConsoleSessions([
      session({
        id: 'session-image-retry',
        title: '等待恢复的生图会话',
        mode: 'image',
        messages: [{
          id: 'message-image-retry',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_retry',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '一张等待恢复的海报',
            model: 'gpt-image-2',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'processing',
          created_at: '2026-08-02T00:00:00.000Z',
        }],
      }),
    ])
    getImageTaskMock
      .mockRejectedValueOnce(new AsyncImageTaskAPIError('rate limited', 429, 'RATE_LIMITED'))
      .mockResolvedValueOnce({
        id: 'imgtask_retry',
        task_id: 'imgtask_retry',
        status: 'completed',
        assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
      })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(getImageTaskMock).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('生图任务已提交，正在生成图片。')

    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()

    expect(getImageTaskMock).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('已生成 1 张图片。')
    expect(wrapper.find('img').attributes('src')).toBe('data:image/png;base64,ZmFrZQ==')

    wrapper.unmount()
  })

  it('离开创作台时取消在途轮询且不会在后台继续重试', async () => {
    vi.useFakeTimers()
    saveWebConsoleSessions([
      session({
        id: 'session-image-polling',
        title: '轮询中的生图会话',
        mode: 'image',
        messages: [{
          id: 'message-image-polling',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_polling',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '一张仍在生成的海报',
            model: 'gpt-image-2',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'processing',
          created_at: '2026-08-02T00:00:00.000Z',
        }],
      }),
    ])
    getImageTaskMock.mockRejectedValue(new TypeError('temporary network error'))

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(getImageTaskMock).toHaveBeenCalledTimes(1)
    const signal = getImageTaskMock.mock.calls[0]?.[3] as AbortSignal
    expect(signal.aborted).toBe(false)

    wrapper.unmount()
    expect(signal.aborted).toBe(true)
    await vi.advanceTimersByTimeAsync(10_000)

    expect(getImageTaskMock).toHaveBeenCalledTimes(1)
  })

  it('生成结果可以作为下一次编辑的参考图', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '已生成 1 张图片。',
          images: [{ url: 'data:image/png;base64,ZmFrZS1pbWFnZQ==', alt: '旧图' }],
          imageRequest: {
            prompt: '旧图',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'completed',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])
    createImageTaskMock.mockResolvedValue({
      task: {
        id: 'imgtask_102',
        task_id: 'imgtask_102',
        status: 'completed',
        assets: [{ url: 'data:image/png;base64,ZmFrZS0y', asset_index: 0 }],
      },
    })
    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_102',
      task_id: 'imgtask_102',
      status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZS0y', asset_index: 0 }],
    })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await wrapper.get('button[title="用作参考图"]').trigger('click')
    await flushPromises()
    await wrapper.get('textarea').setValue('改成夜景')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      mode: 'edit',
      prompt: '改成夜景',
      reference_images: [expect.objectContaining({
        data_url: 'data:image/png;base64,ZmFrZS1pbWFnZQ==',
      })],
    }))
  })

  it('生图任务完成前只展示居中动画且不展示重新生成按钮', async () => {
    saveWebConsoleSessions([
      session({
        id: 'session-image',
        title: '海报会话',
        mode: 'image',
        messages: [{
          id: 'message-image',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_running',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '画一只猫',
            model: 'gpt-5.5',
            options: {
              size: '',
              quality: '',
              background: '',
              outputFormat: 'png',
              count: 1,
            },
          },
          status: 'running',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(wrapper.get('[role="status"]').text()).toContain('生图任务已提交，正在生成图片。')
    expect(wrapper.findAll('button').some((button) => button.text().includes('重新生成'))).toBe(false)
    expect(createImageTaskMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('按所选 Key 的模型列表收敛可选模型，并为 2.6 提供构图复杂度与扩展质量档位', async () => {
    listModelsMock.mockResolvedValue(['gpt-5.5', 'gpt-image-2', 'gpt-image-2.6-flare', 'gpt-image-2.5-flare-2026-09-08'])
    createImageTaskMock.mockResolvedValue({ task: { id: 'imgtask_26', task_id: 'imgtask_26', status: 'processing' } })
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_26', task_id: 'imgtask_26', status: 'processing' })

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(listModelsMock).toHaveBeenCalledWith('/', 'sk-test', expect.any(AbortSignal))
    await openSelect(wrapper, '模型')
    expect(selectOptionTexts()).toEqual(['GPT Image 2.6 Flare（快速）', 'GPT Image 2', 'GPT Image 2.5 Flare 2026-09-08'])
    expect(wrapper.find('button[aria-label="构图复杂度"]').exists()).toBe(false)

    document.body.querySelectorAll<HTMLButtonElement>('[role="option"]')[0].click()
    await flushPromises()
    expect(wrapper.get('button[aria-label="构图复杂度"]').exists()).toBe(true)

    await openSelect(wrapper, '质量')
    expect(selectOptionTexts()).toEqual(['默认', '低', '中', '高', '超高', '最高', '自动'])
    Array.from(document.body.querySelectorAll<HTMLButtonElement>('[role="option"]')).find((option) => option.textContent?.trim() === '超高')!.click()
    await flushPromises()
    await openSelect(wrapper, '构图复杂度')
    Array.from(document.body.querySelectorAll<HTMLButtonElement>('[role="option"]')).find((option) => option.textContent?.trim() === '低')!.click()
    await flushPromises()

    await wrapper.get('textarea').setValue('一张复杂的信息图')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      model: 'gpt-image-2.6-flare',
      options: expect.objectContaining({ quality: 'xhigh', complexity: 'low' }),
    }))
    expect(JSON.parse(localStorage.getItem('sub2api-web-console-preferences-v1') || '{}')).toEqual(expect.objectContaining({
      model: 'gpt-image-2.6-flare',
      apiKeyId: 1,
    }))

    // 切回不支持扩展档位的模型时，xhigh 与 complexity 必须被清掉，不能继续发给上游。
    await openSelect(wrapper, '模型')
    Array.from(document.body.querySelectorAll<HTMLButtonElement>('[role="option"]')).find((option) => option.textContent?.trim() === 'GPT Image 2')!.click()
    await flushPromises()
    expect(wrapper.find('button[aria-label="构图复杂度"]').exists()).toBe(false)
    expect(wrapper.get('button[aria-label="质量"]').text()).toBe('默认')
    wrapper.unmount()
  })

  it('提交阶段失败时把助手消息标记为失败，而不是永久转圈', async () => {
    createImageTaskMock.mockRejectedValue(new Error('insufficient balance'))

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await wrapper.get('textarea').setValue('画一张海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[role="status"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('生图失败：insufficient balance')
    expect(wrapper.findAll('button').some((button) => button.text().includes('重新生成'))).toBe(true)
    const saved = loadWebConsoleSessions()
    expect(saved[0].messages.find((message) => message.role === 'assistant')?.status).toBe('failed')
  })

  it('刷新后把没有任务 ID 的遗留进行中消息恢复为可重新生成的失败态', async () => {
    saveWebConsoleSessions([
      session({
        messages: [{
          id: 'message-orphan',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageRequest: {
            prompt: '画一只猫',
            model: 'gpt-image-2',
            options: { size: '', quality: '', background: '', outputFormat: 'png', count: 1 },
          },
          status: 'pending',
          created_at: '2026-05-28T00:00:00.000Z',
        }],
      }),
    ])

    const wrapper = mount(WebConsoleView)
    await flushPromises()

    expect(wrapper.find('[role="status"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('生图任务未成功提交，请重新生成。')
    expect(wrapper.findAll('button').some((button) => button.text().includes('重新生成'))).toBe(true)
    expect(getImageTaskMock).not.toHaveBeenCalled()
  })

  it('删除仍在轮询的会话后，轮询醒来不会把会话写回列表', async () => {
    vi.useFakeTimers()
    const cacheDelete = vi.fn().mockResolvedValue(true)
    vi.stubGlobal('caches', {
      open: vi.fn().mockResolvedValue({ match: vi.fn().mockResolvedValue(null), put: vi.fn(), delete: cacheDelete }),
    })
    saveWebConsoleSessions([
      session({
        id: 'session-polling-delete',
        title: '待删除的轮询会话',
        updated_at: '2026-08-02T00:01:00.000Z',
        messages: [{
          id: 'message-polling-delete',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [{ url: '', cacheKey: '/__sub2api_web_console_image_cache__/old-asset?v=1' }],
          imageTaskId: 'imgtask_polling_delete',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '一张仍在生成的海报',
            model: 'gpt-image-2',
            options: { size: '', quality: '', background: '', outputFormat: 'png', count: 1 },
          },
          status: 'processing',
          created_at: '2026-08-02T00:00:00.000Z',
        }],
      }),
      session({ id: 'session-keep', title: '保留的会话' }),
    ])
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_polling_delete', task_id: 'imgtask_polling_delete', status: 'processing' })

    const wrapper = mount(WebConsoleView)
    await flushPromises()
    expect(getImageTaskMock).toHaveBeenCalledTimes(1)

    await wrapper.get('button[aria-label="删除当前会话"]').trigger('click')
    await flushPromises()
    expect(cacheDelete).toHaveBeenCalledWith('/__sub2api_web_console_image_cache__/old-asset?v=1')

    getImageTaskMock.mockResolvedValue({
      id: 'imgtask_polling_delete', task_id: 'imgtask_polling_delete', status: 'completed',
      assets: [{ url: 'data:image/png;base64,ZmFrZQ==', asset_index: 0 }],
    })
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()

    const stored = loadWebConsoleSessions()
    expect(stored.some((item) => item.id === 'session-polling-delete')).toBe(false)
    expect(stored.some((item) => item.id === 'session-keep')).toBe(true)
    wrapper.unmount()
  })

  it('处理中轮询不会每次都重写本地会话', async () => {
    vi.useFakeTimers()
    saveWebConsoleSessions([
      session({
        messages: [{
          id: 'message-processing',
          role: 'assistant',
          content: '生图任务已提交，正在生成图片。',
          images: [],
          imageTaskId: 'imgtask_processing',
          imageTaskApiKeyId: 1,
          imageTaskEndpoint: '/',
          imageRequest: {
            prompt: '一张仍在生成的海报',
            model: 'gpt-image-2',
            options: { size: '', quality: '', background: '', outputFormat: 'png', count: 1 },
          },
          status: 'processing',
          created_at: '2026-08-02T00:00:00.000Z',
        }],
      }),
    ])
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_processing', task_id: 'imgtask_processing', status: 'processing' })
    const wrapper = mount(WebConsoleView)
    await flushPromises()
    const storedBefore = localStorage.getItem('sub2api-web-console-sessions-v1')

    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()

    expect(getImageTaskMock.mock.calls.length).toBeGreaterThanOrEqual(3)
    // 状态未变化时不能刷新 updated_at / 重排会话，因此落盘内容应保持不变。
    expect(localStorage.getItem('sub2api-web-console-sessions-v1')).toBe(storedBefore)
    wrapper.unmount()
  })

  it('输入法组合输入时按回车不会提交', async () => {
    createImageTaskMock.mockResolvedValue({ task: { id: 'imgtask_ime', task_id: 'imgtask_ime', status: 'processing' } })
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_ime', task_id: 'imgtask_ime', status: 'processing' })
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    const textarea = wrapper.get('textarea')
    await textarea.setValue('画一只')
    await textarea.trigger('keydown', { key: 'Enter', isComposing: true })
    await textarea.trigger('keydown', { key: 'Enter', keyCode: 229 })
    await flushPromises()
    expect(createImageTaskMock).not.toHaveBeenCalled()

    await textarea.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(createImageTaskMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('压缩率允许设置为 0', async () => {
    createImageTaskMock.mockResolvedValue({ task: { id: 'imgtask_zero', task_id: 'imgtask_zero', status: 'processing' } })
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_zero', task_id: 'imgtask_zero', status: 'processing' })
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await openSelect(wrapper, '格式')
    Array.from(document.body.querySelectorAll<HTMLButtonElement>('[role="option"]')).find((option) => option.textContent?.trim() === 'JPEG')!.click()
    await flushPromises()
    const compression = wrapper.get('input[type="number"][max="100"]')
    await compression.setValue('0')
    await compression.trigger('change')
    await wrapper.get('textarea').setValue('压缩海报')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      options: expect.objectContaining({ outputFormat: 'jpeg', outputCompression: 0 }),
    }))
    wrapper.unmount()
  })

  it('拒绝没有透明通道的蒙版和不受支持的参考图格式', async () => {
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    const fileInputs = wrapper.findAll('input[type="file"]')
    Object.defineProperty(fileInputs[0].element, 'files', {
      value: [new File(['heic'], 'photo.heic', { type: 'image/heic' })],
      configurable: true,
    })
    await fileInputs[0].trigger('change')
    await flushPromises()
    expect(wrapper.text()).toContain('参考图仅支持 PNG、JPEG、WebP 格式')

    Object.defineProperty(fileInputs[1].element, 'files', { value: [pngFile('opaque-mask.png', 1024, 1024, 2)], configurable: true })
    await fileInputs[1].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.text()).toContain('蒙版必须带透明通道')
    })
    expect(wrapper.text()).not.toContain('opaque-mask.png')
  })

  it('蒙版尺寸与第一张参考图不一致时阻止提交', async () => {
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    const fileInputs = wrapper.findAll('input[type="file"]')
    Object.defineProperty(fileInputs[0].element, 'files', { value: [pngFile('source.png', 1024, 1536)], configurable: true })
    await fileInputs[0].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.find('img[alt="source.png"]').exists()).toBe(true)
    })
    Object.defineProperty(fileInputs[1].element, 'files', { value: [pngFile('mask.png', 1024, 1024)], configurable: true })
    await fileInputs[1].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.text()).toContain('mask.png')
    })

    await wrapper.get('textarea').setValue('只改背景')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('蒙版尺寸（1024x1024）必须与第一张参考图（1024x1536）一致。')
    expect(createImageTaskMock).not.toHaveBeenCalled()
  })

  it('2.6 提供 GIF 动图并提交收敛后的帧参数，切回不支持的模型时格式回落为 PNG', async () => {
    createImageTaskMock.mockResolvedValue({ task: { id: 'imgtask_gif', task_id: 'imgtask_gif', status: 'processing' } })
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_gif', task_id: 'imgtask_gif', status: 'processing' })
    const wrapper = mount(WebConsoleView)
    await flushPromises()

    await openSelect(wrapper, '格式')
    expect(selectOptionTexts()).toEqual(['PNG', 'JPEG', 'WebP'])
    await openSelect(wrapper, '格式')
    await chooseOption(wrapper, '模型', 'GPT Image 2.6 Flare（快速）')
    await openSelect(wrapper, '格式')
    expect(selectOptionTexts()).toEqual(['PNG', 'JPEG', 'WebP', 'GIF 动图（可能不可用）', 'SVG 矢量（可能不可用）'])
    clickOption('GIF 动图（可能不可用）')
    await flushPromises()

    expect(wrapper.find('[data-testid="gif-options"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="native-format-warning"]').text()).toContain('可能不可用')
    expect(wrapper.get('input[type="number"][max="100"]').attributes('disabled')).toBeDefined()
    const frameCount = wrapper.get('input[aria-label="GIF 帧数"]')
    await frameCount.setValue(40)
    await frameCount.trigger('change')
    const frameDuration = wrapper.get('input[aria-label="每帧时长"]')
    await frameDuration.setValue(255)
    await frameDuration.trigger('change')
    expect((frameCount.element as HTMLInputElement).value).toBe('16')
    expect((frameDuration.element as HTMLInputElement).value).toBe('260')

    await wrapper.get('textarea').setValue('一只眨眼的猫')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      model: 'gpt-image-2.6-flare',
      options: expect.objectContaining({ outputFormat: 'gif', frameCount: 16, frameDurationMs: 260, outputCompression: null }),
    }))

    await chooseOption(wrapper, '模型', 'GPT Image 2')
    expect(wrapper.get('button[aria-label="格式"]').text()).toBe('PNG')
    expect(wrapper.find('[data-testid="gif-options"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('SVG 只在生成模式出现且张数锁定为 1，切到编辑模式时回落为 PNG', async () => {
    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await chooseOption(wrapper, '模型', 'GPT Image 2.6 Sunburst（精细）')
    const count = wrapper.get('input[type="number"][min="1"]')
    await count.setValue(3)
    await count.trigger('change')
    await chooseOption(wrapper, '格式', 'SVG 矢量（可能不可用）')

    expect((count.element as HTMLInputElement).value).toBe('1')
    expect(count.attributes('disabled')).toBeDefined()

    await wrapper.findAll('button').find((button) => button.text() === '编辑')!.trigger('click')
    await flushPromises()
    expect(wrapper.get('button[aria-label="格式"]').text()).toBe('PNG')
    await openSelect(wrapper, '格式')
    expect(selectOptionTexts()).not.toContain('SVG 矢量（可能不可用）')
    expect(selectOptionTexts()).toContain('GIF 动图（可能不可用）')
    wrapper.unmount()
  })

  it('2.5/2.6 编辑时提交 markup 标注层，并与蒙版互斥', async () => {
    createImageTaskMock.mockResolvedValue({ task: { id: 'imgtask_markup', task_id: 'imgtask_markup', status: 'processing' } })
    getImageTaskMock.mockResolvedValue({ id: 'imgtask_markup', task_id: 'imgtask_markup', status: 'processing' })
    const wrapper = mount(WebConsoleView)
    await flushPromises()
    expect(wrapper.findAll('button').some((button) => button.text().includes('上传标注层'))).toBe(false)
    await chooseOption(wrapper, '模型', 'GPT Image 2.5 Sunburst（精细）')
    expect(wrapper.findAll('button').some((button) => button.text().includes('上传标注层'))).toBe(true)

    const fileInputs = wrapper.findAll('input[type="file"]')
    Object.defineProperty(fileInputs[0].element, 'files', { value: [pngFile('source.png', 1024, 1024)], configurable: true })
    await fileInputs[0].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.find('img[alt="source.png"]').exists()).toBe(true)
    })

    Object.defineProperty(fileInputs[2].element, 'files', { value: [pngFile('opaque-markup.png', 1024, 1024, 2)], configurable: true })
    await fileInputs[2].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.text()).toContain('标注层必须是含透明像素的 PNG')
    })

    Object.defineProperty(fileInputs[2].element, 'files', { value: [pngFile('markup.png', 1024, 1024)], configurable: true })
    await fileInputs[2].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.find('[data-testid="markup-preview"]').exists()).toBe(true)
    })

    Object.defineProperty(fileInputs[1].element, 'files', { value: [pngFile('mask.png', 1024, 1024)], configurable: true })
    await fileInputs[1].trigger('change')
    await flushPromises()
    expect(wrapper.text()).toContain('标注层不能与蒙版同时使用，请先移除标注层。')
    expect(wrapper.text()).not.toContain('mask.png')

    await wrapper.get('textarea').setValue('把圈出的杯子换成红色')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(createImageTaskMock).toHaveBeenCalledWith(expect.objectContaining({
      mode: 'edit',
      model: 'gpt-image-2.5-sunburst',
      mask_image: null,
      markup_image: expect.objectContaining({ name: 'markup.png', data_url: expect.stringMatching(/^data:image\/png;base64,/) }),
    }))
    const stored = JSON.parse(localStorage.getItem('sub2api-web-console-sessions-v1') || '[]') as WebConsoleSession[]
    const storedRequest = stored.flatMap((item) => item.messages).find((message) => message.imageRequest)?.imageRequest
    expect(storedRequest?.markupImage).toEqual(expect.objectContaining({ name: 'markup.png', data_url: '' }))
    wrapper.unmount()
  })

  it('GIF 与蒙版同时使用时在前端拦截', async () => {
    const wrapper = mount(WebConsoleView)
    await flushPromises()
    await chooseOption(wrapper, '模型', 'GPT Image 2.6 Flare（快速）')
    const fileInputs = wrapper.findAll('input[type="file"]')
    Object.defineProperty(fileInputs[0].element, 'files', { value: [pngFile('source.png', 1024, 1024)], configurable: true })
    await fileInputs[0].trigger('change')
    Object.defineProperty(fileInputs[1].element, 'files', { value: [pngFile('mask.png', 1024, 1024)], configurable: true })
    await fileInputs[1].trigger('change')
    await vi.waitFor(async () => {
      await flushPromises()
      expect(wrapper.text()).toContain('mask.png')
    })
    await chooseOption(wrapper, '格式', 'GIF 动图（可能不可用）')

    await wrapper.get('textarea').setValue('让背景动起来')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('GIF 动图不能与蒙版同时使用')
    expect(createImageTaskMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})

function clickOption(text: string): void {
  Array.from(document.body.querySelectorAll<HTMLButtonElement>('[role="option"]')).find((option) => option.textContent?.trim() === text)!.click()
}

async function chooseOption(wrapper: ReturnType<typeof mount>, ariaLabel: string, text: string): Promise<void> {
  await openSelect(wrapper, ariaLabel)
  clickOption(text)
  await flushPromises()
}

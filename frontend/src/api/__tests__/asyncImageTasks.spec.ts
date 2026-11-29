import { afterEach, describe, expect, it, vi } from 'vitest'

import { AsyncImageTaskAPIError, create, get, isTerminalAsyncImageTaskError, listModels, taskAssets } from '../asyncImageTasks'

describe('asyncImageTasksAPI', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('submits generation jobs to the upstream async image endpoint', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      id: 'imgtask_1', task_id: 'imgtask_1', status: 'processing',
    }), { status: 202, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)

    const { task } = await create({
      endpoint: 'https://api.example.com', api_key: 'sk-test', model: 'gpt-image-2', prompt: 'cat',
      options: { size: '1024x1024', quality: 'high', background: '', outputFormat: 'png', count: 1 },
    })

    expect(task.task_id).toBe('imgtask_1')
    expect(fetchMock).toHaveBeenCalledWith('https://api.example.com/v1/images/generations/async', expect.objectContaining({
      method: 'POST', headers: expect.objectContaining({ Authorization: 'Bearer sk-test' }),
    }))
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(String(init.body))).toEqual(expect.objectContaining({ size: '1024x1024' }))
  })

  it('maps console ratios to exact custom sizes for custom-size models and standard sizes otherwise', async () => {
    const fetchMock = vi.fn().mockImplementation(async () => new Response(JSON.stringify({
      id: 'imgtask_2', task_id: 'imgtask_2', status: 'processing',
    }), { status: 202, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)

    await create({
      endpoint: 'https://api.example.com/v1', api_key: 'sk-test', model: 'gpt-image-2', prompt: 'poster',
      options: { size: '', ratio: '16:9', quality: '', background: '', outputFormat: 'png', count: 1 },
    })
    await create({
      endpoint: 'https://api.example.com/v1', api_key: 'sk-test', model: 'gpt-image-1.5', prompt: 'poster',
      options: { size: '', ratio: '16:9', quality: '', background: '', outputFormat: 'png', count: 1 },
    })

    const bodies = fetchMock.mock.calls.map(([, init]) => JSON.parse(String((init as RequestInit).body)))
    expect(bodies[0]).toEqual(expect.objectContaining({ size: '1536x864' }))
    expect(bodies[1]).toEqual(expect.objectContaining({ size: '1536x1024' }))
  })

  it('sends complexity only for models that support it', async () => {
    const fetchMock = vi.fn().mockImplementation(async () => new Response(JSON.stringify({
      id: 'imgtask_3', task_id: 'imgtask_3', status: 'processing',
    }), { status: 202, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)
    const options = { size: '', quality: 'xhigh', complexity: 'low', background: '', outputFormat: 'png', count: 1 }

    await create({ endpoint: '/', api_key: 'sk-test', model: 'gpt-image-2.6-sunburst', prompt: 'poster', options })
    await create({ endpoint: '/', api_key: 'sk-test', model: 'gpt-image-2.5-flare', prompt: 'poster', options })
    await create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2.6-flare', prompt: 'edit', options,
      reference_images: [{ data_url: 'data:image/png;base64,aW1hZ2U=', name: 'ref.png' }],
    })

    const generate26 = JSON.parse(String((fetchMock.mock.calls[0][1] as RequestInit).body))
    const generate25 = JSON.parse(String((fetchMock.mock.calls[1][1] as RequestInit).body))
    const edit26 = (fetchMock.mock.calls[2][1] as RequestInit).body as FormData
    expect(generate26).toEqual(expect.objectContaining({ model: 'gpt-image-2.6-sunburst', quality: 'xhigh', complexity: 'low' }))
    expect(generate25).toEqual(expect.objectContaining({ model: 'gpt-image-2.5-flare', quality: 'xhigh' }))
    expect(generate25).not.toHaveProperty('complexity')
    expect(edit26.get('complexity')).toBe('low')
    expect(fetchMock.mock.calls[2][0]).toBe('/v1/images/edits/async')
  })

  it('lists model ids visible to the selected key', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      object: 'list', data: [{ id: 'gpt-image-2' }, { id: ' gpt-image-2.6-flare ' }, { id: '' }, {}],
    }), { status: 200, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)

    await expect(listModels('/', 'sk-test')).resolves.toEqual(['gpt-image-2', 'gpt-image-2.6-flare'])
    expect(fetchMock).toHaveBeenCalledWith('/v1/models', expect.objectContaining({
      headers: { Authorization: 'Bearer sk-test' }, cache: 'no-store',
    }))
  })

  it('uses relative /v1 paths for site-local image submission and polling', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      id: 'imgtask_site', task_id: 'imgtask_site', status: 'processing',
    }), { status: 202, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)

    await create({
      endpoint: '/', api_key: 'sk-test', model: 'gpt-image-2', prompt: 'poster',
      options: { size: '', quality: '', background: '', outputFormat: 'png', count: 1 },
    })
    await get('/', 'sk-test', 'imgtask_site')

    expect(fetchMock).toHaveBeenNthCalledWith(1, '/v1/images/generations/async', expect.objectContaining({ method: 'POST' }))
    expect(fetchMock).toHaveBeenNthCalledWith(2, '/v1/images/tasks/imgtask_site', expect.objectContaining({ cache: 'no-store' }))
  })

  it('polls with the same key and maps stored result URLs to console assets', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      id: 'imgtask_1', task_id: 'imgtask_1', status: 'completed',
      result: { data: [{ url: 'https://bucket.example/images/imgtask_1-0.png' }] },
    }), { status: 200, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)

    const task = await get('https://api.example.com/v1', 'sk-test', 'imgtask_1')
    expect(fetchMock).toHaveBeenCalledWith('https://api.example.com/v1/images/tasks/imgtask_1', expect.objectContaining({
      headers: { Authorization: 'Bearer sk-test' }, cache: 'no-store',
    }))
    expect(taskAssets(task)).toEqual([expect.objectContaining({
      id: 'imgtask_1-0', url: 'https://bucket.example/images/imgtask_1-0.png',
    })])
  })

  it('preserves task error status/code and forwards abort signals', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      error: { code: 'IMAGE_TASK_NOT_FOUND', message: 'image task not found' },
    }), { status: 404, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)
    const controller = new AbortController()

    const error = await get('/', 'sk-test', 'imgtask_missing', controller.signal).catch((reason) => reason)

    expect(error).toBeInstanceOf(AsyncImageTaskAPIError)
    expect(error).toEqual(expect.objectContaining({
      status: 404,
      code: 'IMAGE_TASK_NOT_FOUND',
      message: 'image task not found',
    }))
    expect(isTerminalAsyncImageTaskError(error)).toBe(true)
    expect(fetchMock).toHaveBeenCalledWith('/v1/images/tasks/imgtask_missing', expect.objectContaining({
      signal: controller.signal,
    }))
  })
})

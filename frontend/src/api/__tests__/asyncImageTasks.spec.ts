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

  it('sends GIF frame fields only with GIF output and never sends compression for GIF/SVG', async () => {
    const fetchMock = vi.fn().mockImplementation(async () => new Response(JSON.stringify({
      id: 'imgtask_gif', task_id: 'imgtask_gif', status: 'processing',
    }), { status: 202, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)
    const base = { size: '', quality: '', background: '', count: 1, outputCompression: 50, frameCount: 40, frameDurationMs: 255 }

    await create({ endpoint: '/', api_key: 'sk-test', model: 'gpt-image-2.6-flare', prompt: 'gif', options: { ...base, outputFormat: 'gif' } })
    await create({ endpoint: '/', api_key: 'sk-test', model: 'gpt-image-2.6-flare', prompt: 'webp', options: { ...base, outputFormat: 'webp' } })
    await create({ endpoint: '/', api_key: 'sk-test', model: 'gpt-image-2.6-sunburst', prompt: 'svg', options: { ...base, outputFormat: 'svg' } })
    await create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2.6-flare', prompt: 'animate', options: { ...base, outputFormat: 'gif' },
      reference_images: [{ data_url: 'data:image/png;base64,aW1hZ2U=', name: 'ref.png' }],
    })

    const [gif, webp, svg] = fetchMock.mock.calls.slice(0, 3).map(([, init]) => JSON.parse(String((init as RequestInit).body)))
    expect(gif).toEqual(expect.objectContaining({ output_format: 'gif', frame_count: 16, frame_duration_ms: 260, n: 1 }))
    expect(gif).not.toHaveProperty('output_compression')
    expect(webp).toEqual(expect.objectContaining({ output_format: 'webp', output_compression: 50 }))
    expect(webp).not.toHaveProperty('frame_count')
    expect(webp).not.toHaveProperty('frame_duration_ms')
    expect(svg).toEqual(expect.objectContaining({ output_format: 'svg', n: 1 }))
    expect(svg).not.toHaveProperty('output_compression')
    const gifEdit = (fetchMock.mock.calls[3][1] as RequestInit).body as FormData
    expect(fetchMock.mock.calls[3][0]).toBe('/v1/images/edits/async')
    expect(gifEdit.get('output_format')).toBe('gif')
    expect(gifEdit.get('frame_count')).toBe('16')
    expect(gifEdit.get('frame_duration_ms')).toBe('260')
    expect(gifEdit.get('output_compression')).toBeNull()
  })

  it('uploads markup as a multipart file and rejects conflicting combinations before fetching', async () => {
    const fetchMock = vi.fn().mockImplementation(async () => new Response(JSON.stringify({
      id: 'imgtask_markup', task_id: 'imgtask_markup', status: 'processing',
    }), { status: 202, headers: { 'Content-Type': 'application/json' } }))
    vi.stubGlobal('fetch', fetchMock)
    const options = { size: '', quality: '', background: '', outputFormat: 'png', count: 1 }
    const reference = { data_url: 'data:image/png;base64,aW1hZ2U=', name: 'ref.png' }
    const overlay = { data_url: 'data:image/png;base64,bWFyaw==', name: 'markup.png' }

    await create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2.5-sunburst', prompt: 'edit', options,
      reference_images: [reference], markup_image: overlay,
    })
    const form = (fetchMock.mock.calls[0][1] as RequestInit).body as FormData
    expect((form.get('markup') as File).name).toBe('markup.png')
    expect((form.get('markup') as File).type).toBe('image/png')
    expect(form.get('mask')).toBeNull()

    await expect(create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2.6-flare', prompt: 'edit', options,
      reference_images: [reference], markup_image: overlay, mask_image: overlay,
    })).rejects.toThrow('标注层不能与蒙版同时使用')
    await expect(create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2', prompt: 'edit', options,
      reference_images: [reference], markup_image: overlay,
    })).rejects.toThrow('不支持标注层')
    await expect(create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2.6-flare', prompt: 'edit', options: { ...options, outputFormat: 'svg' },
      reference_images: [reference],
    })).rejects.toThrow('编辑模式不能输出 SVG')
    await expect(create({
      endpoint: '/', api_key: 'sk-test', mode: 'edit', model: 'gpt-image-2.6-flare', prompt: 'edit', options: { ...options, outputFormat: 'gif' },
      reference_images: [reference], mask_image: overlay,
    })).rejects.toThrow('GIF 动图不能与蒙版同时使用')
    expect(fetchMock).toHaveBeenCalledTimes(1)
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

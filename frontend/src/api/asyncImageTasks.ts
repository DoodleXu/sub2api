import type { WebConsoleImageOptions, WebConsoleImageReference, WebConsoleImageTaskMode } from '@/features/web-console/types'
import { resolveWebConsoleImageSize, webConsoleImageModelCapabilities } from '@/features/web-console/imageModels'

export interface CreateAsyncImageTaskRequest {
  endpoint: string
  api_key: string
  mode?: WebConsoleImageTaskMode
  model: string
  prompt: string
  options: WebConsoleImageOptions
  reference_images?: WebConsoleImageReference[]
  mask_image?: WebConsoleImageReference | null
}

export interface AsyncImageTaskAsset {
  id: string
  asset_index: number
  mime_type: string
  extension: string
  bytes: number
  sha256: string
  url: string
}

export interface AsyncImageTask {
  id: string
  task_id: string
  status: 'processing' | 'completed' | 'failed'
  error?: { message?: string } | null
  result?: { data?: Array<{ url?: string; revised_prompt?: string }> } | null
}

export class AsyncImageTaskAPIError extends Error {
  readonly status: number
  readonly code: string

  constructor(message: string, status: number, code = '') {
    super(message)
    this.name = 'AsyncImageTaskAPIError'
    this.status = status
    this.code = code
  }
}

export function isTerminalAsyncImageTaskError(error: unknown): error is AsyncImageTaskAPIError {
  if (!(error instanceof AsyncImageTaskAPIError)) return false
  if (error.status < 400 || error.status >= 500) return false
  return ![408, 425, 429].includes(error.status)
}

function endpointURL(base: string, path: string): string {
  const normalized = base.trim().replace(/\/+$/, '')
  if (normalized.endsWith('/v1')) return `${normalized}${path}`
  return `${normalized}/v1${path}`
}

async function decodeResponse(response: Response): Promise<any> {
  const body = await response.json().catch(() => null)
  if (response.ok) return body
  const message = body?.error?.message || body?.message || `HTTP ${response.status}`
  const code = body?.error?.code || body?.code || ''
  throw new AsyncImageTaskAPIError(String(message), response.status, String(code))
}

function dataURLFile(reference: WebConsoleImageReference, fallbackName: string): File {
  const match = reference.data_url.match(/^data:([^;,]+);base64,(.*)$/)
  if (!match) throw new Error('参考图数据无效，请重新添加。')
  const binary = atob(match[2])
  const bytes = new Uint8Array(binary.length)
  for (let index = 0; index < binary.length; index++) bytes[index] = binary.charCodeAt(index)
  return new File([bytes], reference.name || fallbackName, { type: match[1] })
}

function appendOptions(form: FormData, model: string, options: WebConsoleImageOptions): void {
  const size = resolveWebConsoleImageSize(model, options)
  if (size) form.append('size', size)
  if (options.quality) form.append('quality', options.quality)
  if (options.complexity && webConsoleImageModelCapabilities(model).complexity) form.append('complexity', options.complexity)
  if (options.background) form.append('background', options.background)
  if (options.outputFormat) form.append('output_format', options.outputFormat)
  if (options.outputCompression != null && options.outputFormat !== 'png') {
    form.append('output_compression', String(options.outputCompression))
  }
  if (options.inputFidelity) form.append('input_fidelity', options.inputFidelity)
  form.append('n', String(Math.min(Math.max(Math.trunc(options.count || 1), 1), 4)))
}

export async function create(request: CreateAsyncImageTaskRequest): Promise<{ task: AsyncImageTask }> {
  const headers = { Authorization: `Bearer ${request.api_key}` }
  let response: Response
  if ((request.mode || 'generate') === 'edit') {
    const references = request.reference_images || []
    if (references.length === 0) throw new Error('编辑模式需要至少一张参考图。')
    const form = new FormData()
    form.append('model', request.model)
    form.append('prompt', request.prompt)
    appendOptions(form, request.model, request.options)
    references.forEach((reference, index) => form.append('image', dataURLFile(reference, `reference-${index}.png`)))
    if (request.mask_image) form.append('mask', dataURLFile(request.mask_image, 'mask.png'))
    response = await fetch(endpointURL(request.endpoint, '/images/edits/async'), { method: 'POST', headers, body: form })
  } else {
    const options = request.options
    const payload: Record<string, unknown> = {
      model: request.model,
      prompt: request.prompt,
      n: Math.min(Math.max(Math.trunc(options.count || 1), 1), 4),
    }
    const size = resolveWebConsoleImageSize(request.model, options)
    if (size) payload.size = size
    if (options.quality) payload.quality = options.quality
    if (options.complexity && webConsoleImageModelCapabilities(request.model).complexity) payload.complexity = options.complexity
    if (options.background) payload.background = options.background
    if (options.outputFormat) payload.output_format = options.outputFormat
    if (options.outputCompression != null && options.outputFormat !== 'png') payload.output_compression = options.outputCompression
    response = await fetch(endpointURL(request.endpoint, '/images/generations/async'), {
      method: 'POST',
      headers: { ...headers, 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
  }
  const task = await decodeResponse(response) as AsyncImageTask
  return { task }
}

export async function get(endpoint: string, apiKey: string, id: string, signal?: AbortSignal): Promise<AsyncImageTask> {
  const response = await fetch(endpointURL(endpoint, `/images/tasks/${encodeURIComponent(id)}`), {
    headers: { Authorization: `Bearer ${apiKey}` },
    cache: 'no-store',
    signal,
  })
  return decodeResponse(response) as Promise<AsyncImageTask>
}

/** 读取该 API Key 实际可见的模型 ID（已应用分组白名单与账号映射）。 */
export async function listModels(endpoint: string, apiKey: string, signal?: AbortSignal): Promise<string[]> {
  const response = await fetch(endpointURL(endpoint, '/models'), {
    headers: { Authorization: `Bearer ${apiKey}` },
    cache: 'no-store',
    signal,
  })
  const body = await decodeResponse(response)
  const items: unknown[] = Array.isArray(body?.data) ? body.data : []
  return items.flatMap((item) => {
    const id = (item as { id?: unknown } | null)?.id
    return typeof id === 'string' && id.trim() ? [id.trim()] : []
  })
}

export function taskAssets(task: AsyncImageTask): AsyncImageTaskAsset[] {
  return (task.result?.data || []).flatMap((item, index) => item.url ? [{
    id: `${task.task_id}-${index}`,
    asset_index: index,
    mime_type: '',
    extension: '',
    bytes: 0,
    sha256: '',
    url: item.url,
  }] : [])
}

export const asyncImageTasksAPI = { create, get, listModels, taskAssets }

export default asyncImageTasksAPI

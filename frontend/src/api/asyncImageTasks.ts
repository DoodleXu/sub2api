import type { WebConsoleImageOptions, WebConsoleImageReference, WebConsoleImageTaskMode } from '@/features/web-console/types'
import {
  clampWebConsoleGifFrameCount,
  clampWebConsoleGifFrameDuration,
  resolveWebConsoleImageSize,
  webConsoleImageFormatSupportsCompression,
  webConsoleImageModelCapabilities,
  webConsoleImageRequestConflict,
} from '@/features/web-console/imageModels'

export interface CreateAsyncImageTaskRequest {
  endpoint: string
  api_key: string
  mode?: WebConsoleImageTaskMode
  model: string
  prompt: string
  options: WebConsoleImageOptions
  reference_images?: WebConsoleImageReference[]
  mask_image?: WebConsoleImageReference | null
  markup_image?: WebConsoleImageReference | null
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

// JSON 与 multipart 共用同一套字段组装，避免两条路径的取值规则漂移。
function imageOptionFields(model: string, options: WebConsoleImageOptions, mode: WebConsoleImageTaskMode): Record<string, string | number> {
  const capabilities = webConsoleImageModelCapabilities(model)
  const fields: Record<string, string | number> = {}
  const size = resolveWebConsoleImageSize(model, options)
  if (size) fields.size = size
  if (options.quality) fields.quality = options.quality
  if (options.complexity && capabilities.complexity) fields.complexity = options.complexity
  if (options.background) fields.background = options.background
  if (options.outputFormat) fields.output_format = options.outputFormat
  if (options.outputCompression != null && webConsoleImageFormatSupportsCompression(options.outputFormat)) {
    fields.output_compression = options.outputCompression
  }
  // frame_count / frame_duration_ms 只能配合 GIF 输出，其他格式一律不发。
  if (options.outputFormat === 'gif' && capabilities.gifOutput) {
    if (options.frameCount != null) fields.frame_count = clampWebConsoleGifFrameCount(options.frameCount)
    if (options.frameDurationMs != null) fields.frame_duration_ms = clampWebConsoleGifFrameDuration(options.frameDurationMs)
  }
  if (mode === 'edit' && options.inputFidelity) fields.input_fidelity = options.inputFidelity
  // SVG 要求 n=1。
  fields.n = options.outputFormat === 'svg' ? 1 : Math.min(Math.max(Math.trunc(options.count || 1), 1), 4)
  return fields
}

export async function create(request: CreateAsyncImageTaskRequest): Promise<{ task: AsyncImageTask }> {
  const headers = { Authorization: `Bearer ${request.api_key}` }
  const mode = request.mode || 'generate'
  const conflict = webConsoleImageRequestConflict(request.model, {
    mode,
    outputFormat: request.options.outputFormat,
    count: request.options.count,
    hasMask: mode === 'edit' && Boolean(request.mask_image),
    hasMarkup: Boolean(request.markup_image),
  })
  if (conflict) throw new Error(conflict)
  const fields = imageOptionFields(request.model, request.options, mode)
  let response: Response
  if (mode === 'edit') {
    const references = request.reference_images || []
    if (references.length === 0) throw new Error('编辑模式需要至少一张参考图。')
    const form = new FormData()
    form.append('model', request.model)
    form.append('prompt', request.prompt)
    for (const [key, value] of Object.entries(fields)) form.append(key, String(value))
    references.forEach((reference, index) => form.append('image', dataURLFile(reference, `reference-${index}.png`)))
    if (request.mask_image) form.append('mask', dataURLFile(request.mask_image, 'mask.png'))
    if (request.markup_image) form.append('markup', dataURLFile(request.markup_image, 'markup.png'))
    response = await fetch(endpointURL(request.endpoint, '/images/edits/async'), { method: 'POST', headers, body: form })
  } else {
    const payload: Record<string, unknown> = { model: request.model, prompt: request.prompt, ...fields }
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

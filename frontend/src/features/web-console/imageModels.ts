import type { WebConsoleImageOptions, WebConsoleImageTaskMode } from './types'

// 创作台图片模型能力目录。能力口径来自 OpenAI Images 官方文档：
// - gpt-image-2：quality 至 high/auto，支持自定义尺寸，透明背景为预览能力；
// - gpt-image-2.5 / 2.6（Sunburst、Flare）：quality 额外支持 xhigh/max，支持自定义尺寸，支持 markup 标注层编辑；
// - gpt-image-2.6：额外支持 complexity（low/medium/high，省略时模型默认 high）、GIF 动图与 SVG 矢量输出
//   （文档只对 2.6 声明 GIF/SVG，2.5 不提供）；
// - gpt-image-1.5：仅标准尺寸，quality 至 high；
// - gpt-image-1 已于 2026-10-23 下线，不再提供给创作台。
// 后端网关对这些字段只透传，不做取值校验，因此前端必须按模型收敛可选项，避免把上游必然拒绝的组合发出去。

export type WebConsoleImageModelFamily = 'gpt-image-2.6' | 'gpt-image-2.5' | 'gpt-image-2' | 'gpt-image-1.5'

export interface WebConsoleImageModelCapabilities {
  family: WebConsoleImageModelFamily
  qualities: string[]
  customSize: boolean
  complexity: boolean
  transparentBackground: boolean
  gifOutput: boolean
  svgOutput: boolean
  markup: boolean
}

// 与通用 Select 组件的选项结构兼容（含索引签名），但不反向依赖组件模块。
export interface WebConsoleSelectOption {
  value: string
  label: string
  [key: string]: unknown
}

export type WebConsoleImageModelOption = WebConsoleSelectOption

const STANDARD_QUALITIES = ['low', 'medium', 'high', 'auto']
const EXTENDED_QUALITIES = ['low', 'medium', 'high', 'xhigh', 'max', 'auto']

const FAMILY_CAPABILITIES: Record<WebConsoleImageModelFamily, WebConsoleImageModelCapabilities> = {
  'gpt-image-2.6': {
    family: 'gpt-image-2.6',
    qualities: EXTENDED_QUALITIES,
    customSize: true,
    complexity: true,
    // 官方文档未声明 2.6 的透明背景支持，保守不提供。
    transparentBackground: false,
    gifOutput: true,
    svgOutput: true,
    markup: true,
  },
  'gpt-image-2.5': {
    family: 'gpt-image-2.5',
    qualities: EXTENDED_QUALITIES,
    customSize: true,
    complexity: false,
    transparentBackground: true,
    gifOutput: false,
    svgOutput: false,
    markup: true,
  },
  'gpt-image-2': {
    family: 'gpt-image-2',
    qualities: STANDARD_QUALITIES,
    customSize: true,
    complexity: false,
    transparentBackground: true,
    gifOutput: false,
    svgOutput: false,
    markup: false,
  },
  'gpt-image-1.5': {
    family: 'gpt-image-1.5',
    qualities: STANDARD_QUALITIES,
    customSize: false,
    complexity: false,
    transparentBackground: true,
    gifOutput: false,
    svgOutput: false,
    markup: false,
  },
}

export const DEFAULT_WEB_CONSOLE_IMAGE_MODEL = 'gpt-image-2'

// 展示顺序即推荐顺序；默认模型保持 gpt-image-2，避免升级后静默切换用户的成本与分组白名单口径。
export const WEB_CONSOLE_IMAGE_MODELS: WebConsoleImageModelOption[] = [
  { value: 'gpt-image-2.6-sunburst', label: 'GPT Image 2.6 Sunburst（精细）' },
  { value: 'gpt-image-2.6-flare', label: 'GPT Image 2.6 Flare（快速）' },
  { value: 'gpt-image-2.5-sunburst', label: 'GPT Image 2.5 Sunburst（精细）' },
  { value: 'gpt-image-2.5-flare', label: 'GPT Image 2.5 Flare（快速）' },
  { value: 'gpt-image-2', label: 'GPT Image 2' },
  { value: 'gpt-image-1.5', label: 'GPT Image 1.5' },
]

const SNAPSHOT_SUFFIX = '(?:-\\d{4}-\\d{2}-\\d{2})?'
const FAMILY_PATTERNS: Array<[WebConsoleImageModelFamily, RegExp]> = [
  ['gpt-image-2.6', new RegExp(`^gpt-image-2\\.6-(?:flare|sunburst)${SNAPSHOT_SUFFIX}$`)],
  ['gpt-image-2.5', new RegExp(`^gpt-image-2\\.5-(?:flare|sunburst)${SNAPSHOT_SUFFIX}$`)],
  ['gpt-image-2', new RegExp(`^gpt-image-2${SNAPSHOT_SUFFIX}$`)],
  ['gpt-image-1.5', new RegExp(`^gpt-image-1\\.5${SNAPSHOT_SUFFIX}$`)],
]

export function webConsoleImageModelFamily(model: string): WebConsoleImageModelFamily | null {
  const id = model.trim().toLowerCase()
  for (const [family, pattern] of FAMILY_PATTERNS) {
    if (pattern.test(id)) return family
  }
  return null
}

export function webConsoleImageModelCapabilities(model: string): WebConsoleImageModelCapabilities {
  const family = webConsoleImageModelFamily(model)
  // 未知模型按最保守的标准能力处理，不放出扩展档位。
  return family ? FAMILY_CAPABILITIES[family] : { ...FAMILY_CAPABILITIES['gpt-image-1.5'], transparentBackground: false }
}

function snapshotLabel(id: string): string {
  const base = WEB_CONSOLE_IMAGE_MODELS.find((item) => id.startsWith(`${item.value}-`))
  const date = id.match(/(\d{4}-\d{2}-\d{2})$/)?.[1]
  return base && date ? `${base.label.replace(/（.*）$/, '')} ${date}` : id
}

/**
 * 根据 API Key 的 /v1/models 返回收敛模型列表：
 * - 列表里出现已知图片模型（含日期快照）时，只展示这些模型，避免选到分组白名单外的模型；
 * - 拿不到列表或列表里没有任何已知图片模型（如 Codex manifest 固定目录）时，回退完整目录。
 */
export function webConsoleImageModelOptions(listedModelIDs?: string[] | null): WebConsoleImageModelOption[] {
  if (!listedModelIDs?.length) return [...WEB_CONSOLE_IMAGE_MODELS]
  const listed = new Set(listedModelIDs.map((id) => id.trim().toLowerCase()).filter(Boolean))
  const options = WEB_CONSOLE_IMAGE_MODELS.filter((item) => listed.has(item.value))
  for (const id of Array.from(listed).sort()) {
    if (options.some((item) => item.value === id) || !webConsoleImageModelFamily(id)) continue
    options.push({ value: id, label: snapshotLabel(id) })
  }
  return options.length > 0 ? options : [...WEB_CONSOLE_IMAGE_MODELS]
}

export function pickWebConsoleImageModel(options: WebConsoleImageModelOption[], preferred?: string): string {
  if (preferred && options.some((item) => item.value === preferred)) return preferred
  if (options.some((item) => item.value === DEFAULT_WEB_CONSOLE_IMAGE_MODEL)) return DEFAULT_WEB_CONSOLE_IMAGE_MODEL
  return options[0]?.value || DEFAULT_WEB_CONSOLE_IMAGE_MODEL
}

const QUALITY_LABELS: Record<string, string> = {
  low: '低',
  medium: '中',
  high: '高',
  xhigh: '超高',
  max: '最高',
  auto: '自动',
}

export function webConsoleImageQualityOptions(model: string): WebConsoleSelectOption[] {
  return [
    { value: '', label: '默认' },
    ...webConsoleImageModelCapabilities(model).qualities.map((value) => ({ value, label: QUALITY_LABELS[value] || value })),
  ]
}

export function webConsoleImageComplexityOptions(): WebConsoleSelectOption[] {
  return [
    { value: '', label: '默认（高）' },
    { value: 'low', label: '低' },
    { value: 'medium', label: '中' },
    { value: 'high', label: '高' },
  ]
}

export function webConsoleImageBackgroundOptions(model: string): WebConsoleSelectOption[] {
  const options: WebConsoleSelectOption[] = [
    { value: '', label: '默认' },
    { value: 'auto', label: '自动' },
    { value: 'opaque', label: '不透明' },
  ]
  if (webConsoleImageModelCapabilities(model).transparentBackground) {
    options.push({ value: 'transparent', label: '透明（PNG/WebP）' })
  }
  return options
}

const STANDARD_SIZES = ['1024x1024', '1536x1024', '1024x1536']
const CUSTOM_SIZES = ['2048x2048', '2048x1152', '1152x2048', '3840x2160', '2160x3840']

export function webConsoleImageSizeOptions(model: string): WebConsoleSelectOption[] {
  const sizes = webConsoleImageModelCapabilities(model).customSize ? [...STANDARD_SIZES, ...CUSTOM_SIZES] : STANDARD_SIZES
  return [
    { value: '', label: '默认' },
    ...sizes.map((value) => ({ value, label: value.replace('x', ' x ') })),
  ]
}

export const WEB_CONSOLE_IMAGE_RATIOS = ['1:1', '4:5', '5:4', '3:4', '4:3', '2:3', '3:2', '9:16', '16:9', '9:21', '21:9']

// 官方自定义尺寸约束：边长为 16 的倍数、最长边不超过 3840、长短边比不超过 3:1、总像素 655,360 ~ 8,294,400。
const CUSTOM_SIZE_MIN_PIXELS = 655_360
const CUSTOM_SIZE_MAX_PIXELS = 8_294_400
const CUSTOM_SIZE_MAX_EDGE = 3840
// 比例换算的目标面积约等于 1536x1024，且最长边不超过 2048，保持与原先映射相同的 2K 计费档位。
const RATIO_TARGET_PIXELS = 1536 * 1024
const RATIO_MAX_EDGE = 2048

function gcd(a: number, b: number): number {
  return b === 0 ? a : gcd(b, a % b)
}

function parseRatio(ratio?: string): [number, number] | null {
  const match = ratio?.trim().match(/^(\d+):(\d+)$/)
  if (!match) return null
  const width = Number(match[1])
  const height = Number(match[2])
  if (!width || !height) return null
  return [width, height]
}

export function isValidWebConsoleCustomImageSize(size: string): boolean {
  const match = size.trim().match(/^(\d+)x(\d+)$/)
  if (!match) return false
  const width = Number(match[1])
  const height = Number(match[2])
  if (width % 16 !== 0 || height % 16 !== 0) return false
  if (Math.max(width, height) > CUSTOM_SIZE_MAX_EDGE) return false
  if (Math.max(width, height) / Math.min(width, height) > 3) return false
  const pixels = width * height
  return pixels >= CUSTOM_SIZE_MIN_PIXELS && pixels <= CUSTOM_SIZE_MAX_PIXELS
}

function customSizeForRatio(ratioWidth: number, ratioHeight: number): string {
  if (ratioWidth === ratioHeight) return '1024x1024'
  const divisor = gcd(ratioWidth, ratioHeight)
  const unitWidth = (ratioWidth / divisor) * 16
  const unitHeight = (ratioHeight / divisor) * 16
  let scale = Math.max(1, Math.floor(Math.sqrt(RATIO_TARGET_PIXELS / (unitWidth * unitHeight))))
  while (scale > 1 && Math.max(unitWidth, unitHeight) * scale > RATIO_MAX_EDGE) scale--
  while (unitWidth * unitHeight * scale * scale < CUSTOM_SIZE_MIN_PIXELS) scale++
  return `${unitWidth * scale}x${unitHeight * scale}`
}

function standardSizeForRatio(ratioWidth: number, ratioHeight: number): string {
  if (ratioWidth === ratioHeight) return '1024x1024'
  return ratioWidth > ratioHeight ? '1536x1024' : '1024x1536'
}

/**
 * 显式尺寸优先；未选尺寸但选了比例时，支持自定义尺寸的模型换算出精确比例的尺寸，
 * 只支持标准尺寸的模型映射到最接近的横/竖/方图。
 */
export function resolveWebConsoleImageSize(model: string, options: Pick<WebConsoleImageOptions, 'size' | 'ratio'>): string {
  if (options.size) return options.size
  const ratio = parseRatio(options.ratio)
  if (!ratio) return ''
  if (Math.max(...ratio) / Math.min(...ratio) > 3) return ''
  return webConsoleImageModelCapabilities(model).customSize
    ? customSizeForRatio(ratio[0], ratio[1])
    : standardSizeForRatio(ratio[0], ratio[1])
}

// GIF 动图参数（官方文档）：frame_count 2–16，默认 9；frame_duration_ms 20–2000，按 10ms 取整，默认 200。
export const WEB_CONSOLE_GIF_FRAME_COUNT = { min: 2, max: 16, default: 9 } as const
export const WEB_CONSOLE_GIF_FRAME_DURATION_MS = { min: 20, max: 2000, step: 10, default: 200 } as const

function clampNumber(value: unknown, min: number, max: number, fallback: number): number {
  const parsed = typeof value === 'number' ? value : Number(String(value ?? '').trim() || Number.NaN)
  if (!Number.isFinite(parsed)) return fallback
  return Math.min(Math.max(parsed, min), max)
}

export function clampWebConsoleGifFrameCount(value: unknown): number {
  const { min, max } = WEB_CONSOLE_GIF_FRAME_COUNT
  return Math.trunc(clampNumber(value, min, max, WEB_CONSOLE_GIF_FRAME_COUNT.default))
}

export function clampWebConsoleGifFrameDuration(value: unknown): number {
  const { min, max, step } = WEB_CONSOLE_GIF_FRAME_DURATION_MS
  const clamped = clampNumber(value, min, max, WEB_CONSOLE_GIF_FRAME_DURATION_MS.default)
  return Math.min(Math.max(Math.round(clamped / step) * step, min), max)
}

/** GIF 与 SVG 都不支持自定义 output_compression；PNG 是无损格式，同样不发送。 */
export function webConsoleImageFormatSupportsCompression(outputFormat: string): boolean {
  return !['png', 'gif', 'svg'].includes(outputFormat)
}

/**
 * 输出格式按模型、背景与任务模式收敛：
 * - 透明背景只能输出 PNG / WebP；
 * - GIF、SVG 仅对声明支持的模型开放，且依赖上游账号权限，标注“可能不可用”；
 * - 编辑端点不能产出 SVG。
 */
export function webConsoleImageOutputFormatOptions(
  model: string,
  context: { background?: string; mode?: WebConsoleImageTaskMode } = {},
): WebConsoleSelectOption[] {
  const capabilities = webConsoleImageModelCapabilities(model)
  const transparent = context.background === 'transparent'
  const options: WebConsoleSelectOption[] = [{ value: 'png', label: 'PNG' }]
  if (!transparent) options.push({ value: 'jpeg', label: 'JPEG' })
  options.push({ value: 'webp', label: 'WebP' })
  if (!transparent && capabilities.gifOutput) options.push({ value: 'gif', label: 'GIF 动图（可能不可用）' })
  if (!transparent && capabilities.svgOutput && (context.mode || 'generate') === 'generate') {
    options.push({ value: 'svg', label: 'SVG 矢量（可能不可用）' })
  }
  return options
}

export interface WebConsoleImageRequestShape {
  mode?: WebConsoleImageTaskMode
  outputFormat: string
  count: number
  hasMask: boolean
  hasMarkup: boolean
}

/**
 * 提交前的互斥校验，返回第一条冲突的中文提示，无冲突返回空串。
 * 网关只透传这些字段，上游拒绝时任务仍可能已排队，因此必须在前端拦截。
 */
export function webConsoleImageRequestConflict(model: string, request: WebConsoleImageRequestShape): string {
  const capabilities = webConsoleImageModelCapabilities(model)
  const edit = (request.mode || 'generate') === 'edit'
  if (request.outputFormat === 'gif') {
    if (!capabilities.gifOutput) return '当前模型不支持 GIF 动图输出，请切换到 GPT Image 2.6 或改用其他格式。'
    if (request.hasMask) return 'GIF 动图不能与蒙版同时使用，请移除蒙版或改用其他格式。'
  }
  if (request.outputFormat === 'svg') {
    if (!capabilities.svgOutput) return '当前模型不支持 SVG 输出，请切换到 GPT Image 2.6 或改用其他格式。'
    if (edit) return '编辑模式不能输出 SVG，请切换到生成模式或改用其他格式。'
    if (request.count > 1) return 'SVG 输出每次只能生成 1 张。'
  }
  if (request.hasMarkup) {
    if (!edit) return '标注层只能用于编辑模式。'
    if (!capabilities.markup) return '当前模型不支持标注层，请切换到 GPT Image 2.5 / 2.6 或移除标注层。'
    if (request.hasMask) return '标注层不能与蒙版同时使用，请移除其中一个。'
  }
  return ''
}

/** 切换模型后，把当前选项收敛到新模型支持的取值，返回需要重置的字段。 */
export function sanitizeWebConsoleImageOptionsForModel(
  model: string,
  options: { size: string; quality: string; background: string; complexity: string; outputFormat: string; mode?: WebConsoleImageTaskMode },
): { size: string; quality: string; background: string; complexity: string; outputFormat: string } {
  const has = (list: WebConsoleSelectOption[], value: string) => list.some((item) => item.value === value)
  const background = has(webConsoleImageBackgroundOptions(model), options.background) ? options.background : ''
  const formats = webConsoleImageOutputFormatOptions(model, { background, mode: options.mode })
  return {
    size: has(webConsoleImageSizeOptions(model), options.size) ? options.size : '',
    quality: has(webConsoleImageQualityOptions(model), options.quality) ? options.quality : '',
    background,
    complexity: webConsoleImageModelCapabilities(model).complexity ? options.complexity : '',
    // 新模型或新背景不支持的格式（透明背景下的 JPEG、非 2.6 的 GIF/SVG、编辑模式下的 SVG）回落为 PNG。
    outputFormat: has(formats, options.outputFormat) ? options.outputFormat : 'png',
  }
}

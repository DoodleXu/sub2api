import { describe, expect, it } from 'vitest'

import {
  DEFAULT_WEB_CONSOLE_IMAGE_MODEL,
  WEB_CONSOLE_GIF_FRAME_COUNT,
  WEB_CONSOLE_GIF_FRAME_DURATION_MS,
  WEB_CONSOLE_IMAGE_RATIOS,
  clampWebConsoleGifFrameCount,
  clampWebConsoleGifFrameDuration,
  isValidWebConsoleCustomImageSize,
  pickWebConsoleImageModel,
  resolveWebConsoleImageSize,
  sanitizeWebConsoleImageOptionsForModel,
  webConsoleImageBackgroundOptions,
  webConsoleImageFormatSupportsCompression,
  webConsoleImageModelCapabilities,
  webConsoleImageModelFamily,
  webConsoleImageModelOptions,
  webConsoleImageOutputFormatOptions,
  webConsoleImageQualityOptions,
  webConsoleImageRequestConflict,
  webConsoleImageSizeOptions,
} from '../imageModels'
import { pngImageInfo } from '../pngInfo'

const values = (options: Array<{ value: string }>) => options.map((option) => option.value)

describe('web console image model catalog', () => {
  it('recognises 2.5 / 2.6 families including dated snapshots and drops retired gpt-image-1', () => {
    expect(webConsoleImageModelFamily('gpt-image-2.6-sunburst')).toBe('gpt-image-2.6')
    expect(webConsoleImageModelFamily('GPT-Image-2.6-Flare')).toBe('gpt-image-2.6')
    expect(webConsoleImageModelFamily('gpt-image-2.5-flare-2026-09-08')).toBe('gpt-image-2.5')
    expect(webConsoleImageModelFamily('gpt-image-2-2026-04-21')).toBe('gpt-image-2')
    expect(webConsoleImageModelFamily('gpt-image-1.5')).toBe('gpt-image-1.5')
    expect(webConsoleImageModelFamily('gpt-image-1')).toBeNull()
    expect(webConsoleImageModelFamily('gpt-image-2-codex')).toBeNull()
    expect(values(webConsoleImageModelOptions())).not.toContain('gpt-image-1')
    expect(DEFAULT_WEB_CONSOLE_IMAGE_MODEL).toBe('gpt-image-2')
  })

  it('exposes model-specific quality, complexity, background and size options', () => {
    expect(values(webConsoleImageQualityOptions('gpt-image-2.6-flare'))).toEqual(['', 'low', 'medium', 'high', 'xhigh', 'max', 'auto'])
    expect(values(webConsoleImageQualityOptions('gpt-image-2.5-sunburst'))).toContain('max')
    expect(values(webConsoleImageQualityOptions('gpt-image-2'))).toEqual(['', 'low', 'medium', 'high', 'auto'])
    expect(webConsoleImageModelCapabilities('gpt-image-2.6-sunburst').complexity).toBe(true)
    expect(webConsoleImageModelCapabilities('gpt-image-2.5-sunburst').complexity).toBe(false)
    expect(values(webConsoleImageBackgroundOptions('gpt-image-2.5-flare'))).toContain('transparent')
    expect(values(webConsoleImageBackgroundOptions('gpt-image-2.6-flare'))).not.toContain('transparent')
    expect(values(webConsoleImageSizeOptions('gpt-image-1.5'))).toEqual(['', '1024x1024', '1536x1024', '1024x1536'])
    expect(values(webConsoleImageSizeOptions('gpt-image-2.6-flare'))).toContain('3840x2160')
  })

  it('narrows the catalog to models listed for the key and falls back when nothing matches', () => {
    expect(values(webConsoleImageModelOptions(['gpt-5.5', 'gpt-image-2.6-sunburst', 'gpt-image-1']))).toEqual(['gpt-image-2.6-sunburst'])
    expect(values(webConsoleImageModelOptions(['gpt-5.5']))).toEqual(values(webConsoleImageModelOptions()))
    expect(values(webConsoleImageModelOptions(null))).toEqual(values(webConsoleImageModelOptions()))
    const options = webConsoleImageModelOptions(['gpt-image-2.6-flare', 'gpt-image-2.5-flare'])
    expect(pickWebConsoleImageModel(options, 'gpt-image-2.5-flare')).toBe('gpt-image-2.5-flare')
    expect(pickWebConsoleImageModel(options, 'gpt-image-2')).toBe('gpt-image-2.6-flare')
    expect(pickWebConsoleImageModel(webConsoleImageModelOptions(), undefined)).toBe('gpt-image-2')
  })

  it('converts every console ratio to an exact, valid custom size within the 2K billing tier', () => {
    for (const ratio of WEB_CONSOLE_IMAGE_RATIOS) {
      const size = resolveWebConsoleImageSize('gpt-image-2.6-sunburst', { size: '', ratio })
      const [width, height] = size.split('x').map(Number)
      const [ratioWidth, ratioHeight] = ratio.split(':').map(Number)
      expect(isValidWebConsoleCustomImageSize(size), `${ratio} -> ${size}`).toBe(true)
      expect(width * ratioHeight).toBe(height * ratioWidth)
      expect(Math.max(width, height)).toBeLessThanOrEqual(2048)
    }
    expect(resolveWebConsoleImageSize('gpt-image-2', { size: '', ratio: '16:9' })).toBe('1536x864')
    expect(resolveWebConsoleImageSize('gpt-image-2', { size: '', ratio: '1:1' })).toBe('1024x1024')
    expect(resolveWebConsoleImageSize('gpt-image-1.5', { size: '', ratio: '21:9' })).toBe('1536x1024')
    expect(resolveWebConsoleImageSize('gpt-image-1.5', { size: '', ratio: '9:16' })).toBe('1024x1536')
    expect(resolveWebConsoleImageSize('gpt-image-2', { size: '2048x2048', ratio: '16:9' })).toBe('2048x2048')
    expect(resolveWebConsoleImageSize('gpt-image-2', { size: '', ratio: '' })).toBe('')
  })

  it('validates custom size constraints from the Images API', () => {
    expect(isValidWebConsoleCustomImageSize('3840x2160')).toBe(true)
    expect(isValidWebConsoleCustomImageSize('3856x2160')).toBe(false)
    expect(isValidWebConsoleCustomImageSize('1000x1000')).toBe(false)
    expect(isValidWebConsoleCustomImageSize('3072x768')).toBe(false)
    expect(isValidWebConsoleCustomImageSize('512x512')).toBe(false)
  })

  it('sanitises options that the newly selected model cannot accept', () => {
    expect(sanitizeWebConsoleImageOptionsForModel('gpt-image-2', {
      size: '3840x2160', quality: 'xhigh', background: 'transparent', complexity: 'low', outputFormat: 'jpeg',
    })).toEqual({ size: '3840x2160', quality: '', background: 'transparent', complexity: '', outputFormat: 'png' })
    expect(sanitizeWebConsoleImageOptionsForModel('gpt-image-1.5', {
      size: '3840x2160', quality: 'high', background: 'opaque', complexity: '', outputFormat: 'webp',
    })).toEqual({ size: '', quality: 'high', background: 'opaque', complexity: '', outputFormat: 'webp' })
    expect(sanitizeWebConsoleImageOptionsForModel('gpt-image-2.6-flare', {
      size: '', quality: 'max', background: 'transparent', complexity: 'medium', outputFormat: 'jpeg',
    })).toEqual({ size: '', quality: 'max', background: '', complexity: 'medium', outputFormat: 'jpeg' })
    // GIF/SVG 只对 2.6 开放；编辑模式下 SVG 不可用。
    expect(sanitizeWebConsoleImageOptionsForModel('gpt-image-2.5-flare', {
      size: '', quality: '', background: '', complexity: '', outputFormat: 'gif',
    }).outputFormat).toBe('png')
    expect(sanitizeWebConsoleImageOptionsForModel('gpt-image-2.6-flare', {
      size: '', quality: '', background: '', complexity: '', outputFormat: 'svg', mode: 'edit',
    }).outputFormat).toBe('png')
    expect(sanitizeWebConsoleImageOptionsForModel('gpt-image-2.6-sunburst', {
      size: '', quality: '', background: '', complexity: '', outputFormat: 'gif', mode: 'edit',
    }).outputFormat).toBe('gif')
  })
})

describe('web console native GIF / SVG / markup capabilities', () => {
  it('flags GIF/SVG for 2.6 only and markup for 2.5/2.6', () => {
    const flags = (model: string) => {
      const { gifOutput, svgOutput, markup } = webConsoleImageModelCapabilities(model)
      return { gifOutput, svgOutput, markup }
    }
    expect(flags('gpt-image-2.6-flare-2026-11-01')).toEqual({ gifOutput: true, svgOutput: true, markup: true })
    expect(flags('gpt-image-2.5-sunburst')).toEqual({ gifOutput: false, svgOutput: false, markup: true })
    expect(flags('gpt-image-2')).toEqual({ gifOutput: false, svgOutput: false, markup: false })
    expect(flags('gpt-image-1.5')).toEqual({ gifOutput: false, svgOutput: false, markup: false })
    expect(flags('unknown-image-model')).toEqual({ gifOutput: false, svgOutput: false, markup: false })
  })

  it('offers formats by model, background and task mode', () => {
    expect(values(webConsoleImageOutputFormatOptions('gpt-image-2'))).toEqual(['png', 'jpeg', 'webp'])
    expect(values(webConsoleImageOutputFormatOptions('gpt-image-2.6-flare'))).toEqual(['png', 'jpeg', 'webp', 'gif', 'svg'])
    expect(values(webConsoleImageOutputFormatOptions('gpt-image-2.6-flare', { mode: 'edit' }))).toEqual(['png', 'jpeg', 'webp', 'gif'])
    expect(values(webConsoleImageOutputFormatOptions('gpt-image-2', { background: 'transparent' }))).toEqual(['png', 'webp'])
    expect(webConsoleImageOutputFormatOptions('gpt-image-2.6-flare').filter((item) => ['gif', 'svg'].includes(item.value))
      .every((item) => item.label.includes('可能不可用'))).toBe(true)
  })

  it('clamps GIF frame parameters to the documented ranges', () => {
    expect(clampWebConsoleGifFrameCount(1)).toBe(2)
    expect(clampWebConsoleGifFrameCount(40)).toBe(16)
    expect(clampWebConsoleGifFrameCount(7.8)).toBe(7)
    expect(clampWebConsoleGifFrameCount('')).toBe(WEB_CONSOLE_GIF_FRAME_COUNT.default)
    expect(clampWebConsoleGifFrameDuration(5)).toBe(20)
    expect(clampWebConsoleGifFrameDuration(255)).toBe(260)
    expect(clampWebConsoleGifFrameDuration(99999)).toBe(2000)
    expect(clampWebConsoleGifFrameDuration(Number.NaN)).toBe(WEB_CONSOLE_GIF_FRAME_DURATION_MS.default)
  })

  it('reports compression support per format', () => {
    expect(['png', 'gif', 'svg'].map(webConsoleImageFormatSupportsCompression)).toEqual([false, false, false])
    expect(['jpeg', 'webp'].map(webConsoleImageFormatSupportsCompression)).toEqual([true, true])
  })

  it('detects mutually exclusive request combinations', () => {
    const base = { mode: 'generate' as 'generate' | 'edit', outputFormat: 'png', count: 1, hasMask: false, hasMarkup: false }
    const conflict = (model: string, overrides: Partial<typeof base>) => webConsoleImageRequestConflict(model, { ...base, ...overrides })
    expect(conflict('gpt-image-2.6-flare', { outputFormat: 'gif' })).toBe('')
    expect(conflict('gpt-image-2.6-flare', { outputFormat: 'gif', mode: 'edit' })).toBe('')
    expect(conflict('gpt-image-2.5-flare', { outputFormat: 'gif' })).toContain('不支持 GIF')
    expect(conflict('gpt-image-2.6-flare', { outputFormat: 'gif', mode: 'edit', hasMask: true })).toContain('GIF 动图不能与蒙版同时使用')
    expect(conflict('gpt-image-2', { outputFormat: 'svg' })).toContain('不支持 SVG')
    expect(conflict('gpt-image-2.6-sunburst', { outputFormat: 'svg', mode: 'edit' })).toContain('编辑模式不能输出 SVG')
    expect(conflict('gpt-image-2.6-sunburst', { outputFormat: 'svg', count: 2 })).toContain('只能生成 1 张')
    expect(conflict('gpt-image-2.5-sunburst', { mode: 'edit', hasMarkup: true })).toBe('')
    expect(conflict('gpt-image-2.5-sunburst', { hasMarkup: true })).toContain('只能用于编辑模式')
    expect(conflict('gpt-image-2', { mode: 'edit', hasMarkup: true })).toContain('不支持标注层')
    expect(conflict('gpt-image-2.6-flare', { mode: 'edit', hasMarkup: true, hasMask: true })).toContain('标注层不能与蒙版同时使用')
  })
})

function pngBytes(width: number, height: number, colorType: number, extraChunk?: string): Uint8Array {
  const chunks: number[] = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]
  const pushChunk = (type: string, data: number[]) => {
    chunks.push((data.length >>> 24) & 255, (data.length >>> 16) & 255, (data.length >>> 8) & 255, data.length & 255)
    chunks.push(...Array.from(type, (char) => char.charCodeAt(0)), ...data, 0, 0, 0, 0)
  }
  const u32 = (value: number) => [(value >>> 24) & 255, (value >>> 16) & 255, (value >>> 8) & 255, value & 255]
  pushChunk('IHDR', [...u32(width), ...u32(height), 8, colorType, 0, 0, 0])
  if (extraChunk) pushChunk(extraChunk, [0])
  pushChunk('IDAT', [0])
  pushChunk('IEND', [])
  return new Uint8Array(chunks)
}

describe('pngImageInfo', () => {
  it('reads dimensions and alpha from IHDR colour type or tRNS', () => {
    expect(pngImageInfo(pngBytes(1024, 1536, 6))).toEqual({ width: 1024, height: 1536, hasAlpha: true })
    expect(pngImageInfo(pngBytes(64, 64, 2))).toEqual({ width: 64, height: 64, hasAlpha: false })
    expect(pngImageInfo(pngBytes(64, 64, 3, 'tRNS'))).toEqual({ width: 64, height: 64, hasAlpha: true })
  })

  it('rejects non-PNG data', () => {
    expect(pngImageInfo(new TextEncoder().encode('not a png at all, definitely not'))).toBeNull()
    expect(pngImageInfo(new Uint8Array())).toBeNull()
  })
})

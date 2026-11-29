export interface PngImageInfo {
  width: number
  height: number
  hasAlpha: boolean
}

const PNG_SIGNATURE = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]
// IHDR color type 4 = 灰度 + alpha，6 = RGBA。
const ALPHA_COLOR_TYPES = new Set([4, 6])

function readUint32(bytes: Uint8Array, offset: number): number {
  return ((bytes[offset] << 24) | (bytes[offset + 1] << 16) | (bytes[offset + 2] << 8) | bytes[offset + 3]) >>> 0
}

function chunkType(bytes: Uint8Array, offset: number): string {
  return String.fromCharCode(bytes[offset], bytes[offset + 1], bytes[offset + 2], bytes[offset + 3])
}

/**
 * 只解析 PNG 头部：IHDR 的宽高与颜色类型，以及 IDAT 之前是否存在 tRNS 透明块。
 * 不是 PNG 或头部损坏时返回 null，调用方据此跳过校验或提示格式错误。
 */
export function pngImageInfo(bytes: Uint8Array): PngImageInfo | null {
  if (bytes.length < 33 || PNG_SIGNATURE.some((value, index) => bytes[index] !== value)) return null
  if (chunkType(bytes, 12) !== 'IHDR') return null
  const width = readUint32(bytes, 16)
  const height = readUint32(bytes, 20)
  if (!width || !height) return null
  let hasAlpha = ALPHA_COLOR_TYPES.has(bytes[25])
  let offset = 8
  while (!hasAlpha && offset + 8 <= bytes.length) {
    const length = readUint32(bytes, offset)
    const type = chunkType(bytes, offset + 4)
    if (type === 'tRNS') hasAlpha = true
    if (type === 'IDAT' || type === 'IEND') break
    offset += 12 + length
  }
  return { width, height, hasAlpha }
}

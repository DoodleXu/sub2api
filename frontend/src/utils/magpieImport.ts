import type { GroupPlatform } from '@/types'

/** Base URLs Magpie accepts, keyed by the import link's parameter names. */
export interface MagpieImportEndpoints {
  chat?: string
  responses?: string
  anthropic?: string
  gemini?: string
}

export interface MagpieImportDeeplinkInput {
  baseUrl: string
  platform?: GroupPlatform | null
  /** Whether an OpenAI or composite group lets OpenAI accounts serve /v1/messages. */
  allowMessagesDispatch?: boolean
  siteName: string
  keyId: number
  keyName: string
  apiKey: string
}

/** TypeSafe groups only serve /v1/systemone, which Magpie cannot be pointed at. */
export function supportsMagpieImport(platform: GroupPlatform | undefined | null): boolean {
  return platform !== 'typesafe'
}

function toBaseRoot(baseUrl: string): string {
  return baseUrl.trim().replace(/\/+$/, '').replace(/\/v1$/, '').replace(/\/+$/, '')
}

/**
 * Only the protocols a group serves are listed; Magpie translates for clients
 * that speak another one. It expects `/v1` on the OpenAI URLs, `/v1beta` on the
 * Gemini one, and the bare root for Anthropic.
 */
export function resolveMagpieImportEndpoints(
  platform: GroupPlatform | undefined | null,
  baseUrl: string,
  allowMessagesDispatch = false
): MagpieImportEndpoints {
  const root = toBaseRoot(baseUrl)
  const openai = { chat: `${root}/v1`, responses: `${root}/v1` }

  switch (platform || 'anthropic') {
    case 'anthropic':
      return { anthropic: root }
    case 'openai':
    case 'composite':
      // Without the switch, both answer 403 to OpenAI models on /v1/messages.
      return allowMessagesDispatch ? { ...openai, anthropic: root } : openai
    case 'gemini':
      return { gemini: `${root}/v1beta` }
    case 'antigravity':
      return {
        anthropic: `${root}/antigravity`,
        gemini: `${root}/antigravity/v1beta`
      }
    default:
      return { ...openai, anthropic: root }
  }
}

/**
 * Magpie derives the id from the name when absent: that fails for names without
 * ASCII letters or digits (e.g. Chinese site names), and equal ids overwrite each
 * other. Host + key id keeps keys apart while re-importing a key updates it.
 */
function buildProviderId(baseUrl: string, keyId: number): string {
  const host = toBaseRoot(baseUrl)
    .replace(/^[a-z]+:\/\//i, '')
    .split('/')[0]
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return `${host || 'sub2api'}-${keyId}`
}

/** Import link format: https://usemagpie.ai/docs/import */
export function buildMagpieImportDeeplink(input: MagpieImportDeeplinkInput): string {
  const endpoints = resolveMagpieImportEndpoints(
    input.platform,
    input.baseUrl,
    input.allowMessagesDispatch
  )
  const params = new URLSearchParams({
    id: buildProviderId(input.baseUrl, input.keyId),
    name: [input.siteName.trim(), input.keyName.trim()].filter(Boolean).join(' - '),
    ...endpoints,
    key: input.apiKey
  })
  return `magpie://import?${params.toString()}`
}

import { describe, expect, it } from 'vitest'
import {
  buildMagpieImportDeeplink,
  resolveMagpieImportEndpoints,
  supportsMagpieImport
} from '@/utils/magpieImport'

const root = 'https://api.example.com'
const openai = { chat: `${root}/v1`, responses: `${root}/v1` }

describe('magpieImport utils', () => {
  it.each([
    [null, { anthropic: root }],
    ['anthropic', { anthropic: root }],
    ['openai', openai],
    ['grok', { ...openai, anthropic: root }],
    ['deepseek', { ...openai, anthropic: root }],
    ['composite', openai],
    ['gemini', { gemini: `${root}/v1beta` }],
    ['antigravity', {
      anthropic: `${root}/antigravity`,
      gemini: `${root}/antigravity/v1beta`
    }]
  ])('resolves the endpoints of %s groups', (platform, expected) => {
    expect(resolveMagpieImportEndpoints(platform, root)).toEqual(expected)
  })

  it.each([`${root}/`, `${root}/v1`, `${root}/v1/`])('normalizes base URL %s', (baseUrl) => {
    expect(resolveMagpieImportEndpoints('openai', baseUrl)).toEqual(openai)
    expect(resolveMagpieImportEndpoints('anthropic', baseUrl)).toEqual({ anthropic: root })
  })

  it.each(['openai', 'composite'])('adds the Anthropic endpoint to %s groups that dispatch messages', (platform) => {
    expect(resolveMagpieImportEndpoints(platform, root, true)).toEqual({
      ...openai,
      anthropic: root
    })
  })

  it('builds an import link with an id that is ASCII and unique per key', () => {
    const link = buildMagpieImportDeeplink({
      baseUrl: 'https://api.example.com:8443/v1',
      platform: 'openai',
      siteName: ' 我的站 ',
      keyId: 42,
      keyName: '主力 & 备用',
      apiKey: 'sk-a+b&c'
    })

    expect(link.startsWith('magpie://import?')).toBe(true)
    expect(Object.fromEntries(new URL(link).searchParams)).toEqual({
      id: 'api-example-com-8443-42',
      name: '我的站 - 主力 & 备用',
      chat: 'https://api.example.com:8443/v1',
      responses: 'https://api.example.com:8443/v1',
      key: 'sk-a+b&c'
    })
  })

  it('excludes only TypeSafe groups', () => {
    expect(supportsMagpieImport('typesafe')).toBe(false)
    expect(supportsMagpieImport('openai')).toBe(true)
    expect(supportsMagpieImport(null)).toBe(true)
  })
})

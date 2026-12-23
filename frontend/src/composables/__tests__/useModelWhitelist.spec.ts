import { describe, expect, it, vi } from 'vitest'

vi.mock('@/api/admin/accounts', () => ({
  getAntigravityDefaultModelMapping: vi.fn()
}))

import {
  ASYNC_MODEL_DEFAULT_UPSTREAM_MAP,
  DEFAULT_ASYNC_IMAGE_MODELS,
  DEFAULT_ASYNC_IMAGE_MODEL_MAPPINGS,
  NEWTOKEN_SEEDANCE_MODEL_MAPPINGS,
  OAIREGBOX_MUSE_IMAGE_MODELS,
  OAIREGBOX_MUSE_IMAGE_MODEL_MAPPINGS,
  OAIREGBOX_MUSE_MODEL_MAPPINGS,
  OAIREGBOX_MUSE_VIDEO_MODELS,
  SEEDANCE_MODEL_RESOLUTIONS,
  buildModelMappingObject,
  canonicalizeAsyncModelName,
  claudeModels,
  getAsyncImageModelsByAdapter,
  getAsyncModelsByPlatformAndAdapter,
  getAsyncVideoModelsByAdapter,
  getDefaultAsyncUpstreamMapByAdapter,
  getDefaultAsyncUpstreamMapByPlatformAndAdapter,
  getDefaultAsyncUpstreamModel,
  getModelsByPlatform,
  getPresetMappingsByPlatform,
  getSeedanceModelResolutions,
  normalizeAsyncImageUpstreamAdapter,
  normalizeAsyncUpstreamAdapter,
  normalizeAsyncVideoUpstreamAdapter,
  seedanceAsyncVideoModels,
  splitModelMappingObject
} from '../useModelWhitelist'
import { BUILTIN_PLATFORM_CATALOG, resetPlatformCatalog, setPlatformCatalog } from '@/constants/platformCatalog'

describe('useModelWhitelist', () => {
  it('Kimi Coding Plan model options include exact K3.1 IDs', () => {
    for (const platform of ['kimi', 'moonshot']) {
      const models = getModelsByPlatform(platform)
      expect(models).toContain('k3.1-pro')
      expect(models).toContain('k3.1-pro-highspeed')
      expect(models).not.toContain('k3.1')
    }
  })

  // ollama_cloud 与后端同源静态表（backend/internal/service/ollama_cloud_models.go
  // DefaultOllamaCloudModelIDs()，/v1/models 实测目录）——集合必须与后端一致，
  // 两侧各有测试钉住（对侧：ollama_cloud_models_test.go），改任一侧须同步另一侧。
  const ollamaCloudBackendCatalog = [
    'nemotron-3-super',
    'glm-5.3',
    'gpt-oss:120b',
    'glm-5.3-flash',
    'kimi-k2.6',
    'kimi-k3',
    'deepseek-v4.1-flash',
    'minimax-m2.7',
    'mistral-large-3:675b',
    'glm-5.1',
    'glm-5.2',
    'gpt-oss:20b',
    'qwen3.5:397b',
    'kimi-k2.7-code',
    'nemotron-3-nano:30b',
    'minimax-m3',
    'gemma4:31b',
    'nemotron-3-ultra',
    'deepseek-v4-flash:0731',
    'deepseek-v4-pro:0813'
  ]

  it('ollama_cloud 模型列表与后端 DefaultOllamaCloudModelIDs 同一集合', () => {
    const models = getModelsByPlatform('ollama_cloud')

    expect(models).toEqual(ollamaCloudBackendCatalog)
  })

  it('ollama_cloud 模型列表不是 Claude 列表且不含 claude 模型', () => {
    const models = getModelsByPlatform('ollama_cloud')

    expect(models).not.toBe(claudeModels)
    expect(models).not.toEqual(claudeModels)
    for (const model of models) {
      expect(model).not.toContain('claude')
    }
  })

  it('平台清单中没有内置模型列表的多协议供应商不预填白名单', () => {
    setPlatformCatalog({
      ...BUILTIN_PLATFORM_CATALOG,
      platforms: [
        ...BUILTIN_PLATFORM_CATALOG.platforms,
        {
          id: 'acme_router',
          display_name: 'Acme Router',
          gateway: 'openai',
          cn_provider: false,
          multi_protocol: {
            default_mode: 'standard',
            routing: 'by_model',
            modes: [{ mode: 'standard', base_urls: { chat_completions: 'https://api.acme-router.example/v1' } }]
          }
        }
      ]
    })
    try {
      expect(getModelsByPlatform('acme_router')).toEqual([])
      expect(getModelsByPlatform('kimi').length).toBeGreaterThan(0)
      // 非多协议供应商的未知平台维持原有回退。
      expect(getModelsByPlatform('bedrock')).toEqual(getModelsByPlatform('anthropic'))
    } finally {
      resetPlatformCatalog()
    }
  })

  it('openai 模型列表包含 GPT-5.4 官方快照', () => {
    const models = getModelsByPlatform('openai')

    expect(models).toContain('gpt-5.4')
    expect(models).toContain('gpt-5.4-mini')
    expect(models).toContain('gpt-5.4-2026-03-05')
    expect(models).toContain('codex-auto-review')
    expect(models).toContain('gpt-5.6')
    expect(models).toContain('gpt-6')
    expect(models).toContain('gpt-6-astra')
    expect(models).toContain('gpt-6.3-astra')
    expect(models).toContain('gpt-6.2-sol')
    expect(models).toContain('gpt-6.2-astra')
    expect(models).toContain('gpt-6.1-sol')
    expect(models).toContain('gpt-6.1-terra')
    expect(models).toContain('gpt-6-sol')
    expect(models).toContain('gpt-6-luna')
    expect(models).toContain('gpt-image-2.6-flare')
    expect(models).toContain('gpt-image-2.6-sunburst')
  })

  it('openai 预设映射包含 GPT-6 别名和 Astra', () => {
    expect(getPresetMappingsByPlatform('openai')).toEqual(expect.arrayContaining([
      expect.objectContaining({ label: 'GPT-6.3 Astra', from: 'gpt-6.3-astra', to: 'gpt-6.3-astra' }),
      expect.objectContaining({ label: 'GPT-6.2 Sol', from: 'gpt-6.2-sol', to: 'gpt-6.2-sol' }),
      expect.objectContaining({ label: 'GPT-6.2 Astra', from: 'gpt-6.2-astra', to: 'gpt-6.2-astra' }),
      expect.objectContaining({ label: 'GPT-6.1 Sol', from: 'gpt-6.1-sol', to: 'gpt-6.1-sol' }),
      expect.objectContaining({ label: 'GPT-6.1 Terra', from: 'gpt-6.1-terra', to: 'gpt-6.1-terra' }),
      expect.objectContaining({ label: 'GPT-6', from: 'gpt-6', to: 'gpt-6' }),
      expect.objectContaining({ label: 'GPT-6 Astra', from: 'gpt-6-astra', to: 'gpt-6-astra' })
    ]))
  })

  it('openai 模型列表不再暴露已下线的 ChatGPT 登录 Codex 模型', () => {
    const models = getModelsByPlatform('openai')

    expect(models).not.toContain('gpt-5')
    expect(models).not.toContain('gpt-5.1')
    expect(models).not.toContain('gpt-5.1-codex')
    expect(models).not.toContain('gpt-5.1-codex-max')
    expect(models).not.toContain('gpt-5.1-codex-mini')
    expect(models).not.toContain('gpt-5.2-codex')
  })

  it('antigravity 模型列表包含图片模型兼容项', () => {
    const models = getModelsByPlatform('antigravity')

    expect(models).toContain('gemini-2.5-flash-image')
    expect(models).toContain('gemini-3.1-flash-image')
    expect(models).toContain('gemini-3-pro-image')
  })

  it('Claude 模型列表包含新发布的 Claude 模型', () => {
    expect(getModelsByPlatform('claude')).toContain('claude-fable-5-1')
    expect(getModelsByPlatform('antigravity')).toContain('claude-fable-5-1')
    expect(getModelsByPlatform('claude')).toContain('claude-fable-5')
    expect(getModelsByPlatform('antigravity')).toContain('claude-fable-5')
    expect(getModelsByPlatform('claude')).toContain('claude-opus-5-5')
    expect(getModelsByPlatform('antigravity')).not.toContain('claude-opus-5-5')
    expect(getModelsByPlatform('claude')).toContain('claude-sonnet-5-5')
    expect(getModelsByPlatform('antigravity')).not.toContain('claude-sonnet-5-5')
    expect(getModelsByPlatform('claude')).toContain('claude-opus-4-8')
    expect(getModelsByPlatform('antigravity')).toContain('claude-opus-4-8')
  })

  it.each([
    ['claude-fable-5-2', 'Fable 5.2'],
    ['claude-mythos-5-2', 'Mythos 5.2']
  ])('preserves %s in Anthropic whitelists and presets without inventing provider mappings', (model, label) => {
    for (const platform of ['claude', 'anthropic']) {
      const models = getModelsByPlatform(platform)
      expect(models).toContain(model)
      expect(buildModelMappingObject('whitelist', models, [])?.[model]).toBe(model)
      expect(getPresetMappingsByPlatform(platform)).toEqual(expect.arrayContaining([
        expect.objectContaining({ label, from: model, to: model })
      ]))
    }
    expect(getPresetMappingsByPlatform('bedrock')).toEqual(expect.arrayContaining([
      expect.objectContaining({ label, from: model, to: `anthropic.${model}` })
    ]))
    expect(getModelsByPlatform('antigravity')).not.toContain(model)
    expect(getPresetMappingsByPlatform('antigravity').some(mapping => mapping.from === model)).toBe(false)
  })

  it('Claude Sonnet 5.5 预设使用各平台的官方模型 ID', () => {
    expect(getPresetMappingsByPlatform('claude')).toEqual(expect.arrayContaining([
      expect.objectContaining({ label: 'Sonnet 5.5', from: 'claude-sonnet-5-5', to: 'claude-sonnet-5-5' })
    ]))
    expect(getPresetMappingsByPlatform('bedrock')).toEqual(expect.arrayContaining([
      expect.objectContaining({ label: 'Sonnet 5.5', from: 'claude-sonnet-5-5', to: 'global.anthropic.claude-sonnet-5-5' })
    ]))
  })

  it('Claude 默认白名单保存后允许 Haiku 5.5，预设使用同一模型 ID', () => {
    const models: string[] = getModelsByPlatform('anthropic')
    const mapping: Record<string, string> | null = buildModelMappingObject('whitelist', models, [])

    expect(mapping?.['claude-haiku-5-5']).toBe('claude-haiku-5-5')
    expect(getPresetMappingsByPlatform('anthropic')).toEqual(expect.arrayContaining([
      expect.objectContaining({ label: 'Haiku 5.5', from: 'claude-haiku-5-5', to: 'claude-haiku-5-5' })
    ]))
  })

  it('xAI 模型列表包含 Grok 4.5 官方模型和别名', () => {
    const models = getModelsByPlatform('grok')

    expect(models).toContain('grok-4.6')
    expect(models).toContain('grok-4.6-latest')
    expect(models).toContain('grok-4.5')
    expect(models).toContain('grok-4.5-latest')
    expect(models).toContain('grok-build-latest')
    expect(models).toContain('grok-imagine-image-2.0')
    expect(models).toContain('grok-imagine-video-1.5')
  })

  it('combined 模式支持 Grok 4.5 官方别名映射', () => {
    const mapping = buildModelMappingObject(
      'combined',
      ['grok-4.5'],
      [
        { from: 'grok-latest', to: 'grok-4.5' },
        { from: 'grok-4.5-latest', to: 'grok-4.5' },
        { from: 'grok-build-latest', to: 'grok-4.5' }
      ]
    )

    expect(mapping).toEqual({
      'grok-4.5': 'grok-4.5',
      'grok-latest': 'grok-4.5',
      'grok-4.5-latest': 'grok-4.5',
      'grok-build-latest': 'grok-4.5'
    })
  })

  it('grok 模型列表包含 Composer 默认项和兼容别名', () => {
    const models = getModelsByPlatform('grok')

    expect(models).toContain('grok-composer-2.5-fast')
    expect(models).not.toContain('grok-composer')
    expect(models).toContain('composer-2.5')
  })

  it('gemini 模型列表包含原生生图模型', () => {
    const models = getModelsByPlatform('gemini')

    expect(models).toContain('gemini-3.1-flash-image')
    expect(models).toContain('gemini-3-pro-image')
    expect(models.indexOf('gemini-3.1-flash-image')).toBeLessThan(models.indexOf('gemini-3-flash'))
    expect(models.indexOf('gemini-3-pro-image')).toBeLessThan(models.indexOf('gemini-3.5-flash'))
  })

  it('gemini 模型列表不含已停用的 2.x 模型与 Antigravity 档位别名', () => {
    const models = getModelsByPlatform('gemini')

    for (const model of ['gemini-2.0-flash', 'gemini-2.5-flash', 'gemini-2.5-pro', 'gemini-2.5-flash-image', 'gemini-3-pro-preview']) {
      expect(models).not.toContain(model)
    }
    for (const model of ['gemini-3.1-pro', 'gemini-3.1-pro-high', 'gemini-3.1-pro-low']) {
      expect(models).not.toContain(model)
    }
    expect(models).toContain('gemini-3.8-flash')
  })

  it('antigravity 模型列表会把新的 Gemini 图片模型排在前面', () => {
    const models = getModelsByPlatform('antigravity')

    expect(models.indexOf('gemini-3.1-flash-image')).toBeLessThan(models.indexOf('gemini-2.5-flash'))
    expect(models.indexOf('gemini-2.5-flash-image')).toBeLessThan(models.indexOf('gemini-2.5-flash-lite'))
  })

  it('antigravity 模型列表包含 Gemini 3.1 Pro 通用别名', () => {
    const models = getModelsByPlatform('antigravity')

    expect(models).toContain('gemini-3.1-pro')
  })

  it('Gemini 4 Carbon exposes the official API model without invented aliases', () => {
    const models = getModelsByPlatform('gemini')
    expect(models).toContain('gemini-4-carbon')
    expect(models).not.toContain('gemini-4-carbon-preview')
    expect(getModelsByPlatform('antigravity')).toContain('gemini-4-carbon')
    expect(getPresetMappingsByPlatform('antigravity')).toEqual(expect.arrayContaining([
      expect.objectContaining({ from: 'gemini-4-carbon', to: 'gemini-4-carbon' })
    ]))
    expect(buildModelMappingObject('whitelist', ['gemini-4-carbon'], [])).toEqual({
      'gemini-4-carbon': 'gemini-4-carbon'
    })
  })

  it('Gemini 4 Argon 在 gemini 与 antigravity 平台使用对应真实模型 ID 与预设映射', () => {
    expect(getModelsByPlatform('gemini')).toContain('gemini-4-argon')
    const agModels = getModelsByPlatform('antigravity')
    expect(agModels).not.toContain('gemini-4-argon')
    expect(agModels).toContain('gemini-4-argon-high')
    expect(agModels).toContain('gemini-4-argon-medium')
    expect(agModels).toContain('gemini-4-argon-low')
    expect(getPresetMappingsByPlatform('antigravity')).toEqual(expect.arrayContaining([
      expect.objectContaining({ from: 'gemini-4-argon', to: 'gemini-4-argon-high' }),
      expect.objectContaining({ from: 'gemini-4-argon-high', to: 'gemini-4-argon-high' }),
      expect.objectContaining({ from: 'gemini-4-argon-medium', to: 'gemini-4-argon-medium' }),
      expect.objectContaining({ from: 'gemini-4-argon-low', to: 'gemini-4-argon-low' })
    ]))
  })

  it('whitelist 模式会忽略通配符条目', () => {
    const mapping = buildModelMappingObject('whitelist', ['claude-*', 'gemini-3.1-flash-image'], [])
    expect(mapping).toEqual({
      'gemini-3.1-flash-image': 'gemini-3.1-flash-image'
    })
  })

  it('whitelist 模式会保留 GPT-5.4 官方快照的精确映射', () => {
    const mapping = buildModelMappingObject('whitelist', ['gpt-5.4-2026-03-05'], [])

    expect(mapping).toEqual({
      'gpt-5.4-2026-03-05': 'gpt-5.4-2026-03-05'
    })
  })

  it('whitelist keeps GPT-5.4 mini exact mappings', () => {
    const mapping = buildModelMappingObject('whitelist', ['gpt-5.4-mini'], [])

    expect(mapping).toEqual({
      'gpt-5.4-mini': 'gpt-5.4-mini'
    })
  })

  it('combined 模式会同时保留白名单身份映射和模型映射', () => {
    const mapping = buildModelMappingObject(
      'combined',
      ['gpt-5.4', 'claude-*'],
      [
        { from: 'gpt-latest', to: 'gpt-5.4' },
        { from: 'gpt-5.4', to: 'gpt-5.4-mini' }
      ]
    )

    expect(mapping).toEqual({
      'gpt-5.4': 'gpt-5.4-mini',
      'gpt-latest': 'gpt-5.4'
    })
  })

  it('combined mode retains a mapping when a whitelist entry has the same source', () => {
    expect(buildModelMappingObject('combined', ['gpt-latest'], [{ from: 'gpt-latest', to: 'deepseek-chat' }])).toEqual({
      'gpt-latest': 'deepseek-chat'
    })
  })

  it('split mapping keeps only identity entries in the whitelist after reopening', () => {
    expect(splitModelMappingObject({ 'gpt-latest': 'deepseek-chat', 'gpt-5.4': 'gpt-5.4' })).toEqual({
      allowedModels: ['gpt-5.4'],
      modelMappings: [{ from: 'gpt-latest', to: 'deepseek-chat' }]
    })
  })

  it('splitModelMappingObject 会把身份映射还原成白名单，其余保留为映射', () => {
    const parsed = splitModelMappingObject({
      'gpt-5.4': 'gpt-5.4',
      'gpt-latest': 'gpt-5.4',
      ' ': 'gpt-empty',
      broken: 123
    })

    expect(parsed).toEqual({
      allowedModels: ['gpt-5.4'],
      modelMappings: [{ from: 'gpt-latest', to: 'gpt-5.4' }]
    })
  })

  it('异步多模态平台分别返回对应的 13 款标准公开模型目录、默认上游映射与别名标准化工具', () => {
    expect(getModelsByPlatform('async_video')).toEqual([
      'seedance-2.6-flash',
      'seedance-2.6',
      'seedance-2.5',
      'seedance-2.5-flash',
      'seedance-2.0',
      'seedance-2.0-fast',
      'seedance-2.0-mini',
      'happywan',
      'happywan-prime',
      'muse-video-2.0'
    ])
    expect(getModelsByPlatform('async_audio')).toEqual(['seed-audio-1.5'])
    expect(getModelsByPlatform('async_image')).toEqual(['seedream-5.5', 'muse-image-2.0'])

    expect(ASYNC_MODEL_DEFAULT_UPSTREAM_MAP).toEqual({
      'seedance-2.6-flash': 'sdj-2.6-flash',
      'seedance-2.6': 'sdj-2.6',
      'seedance-2.5': 'sdj-2.5',
      'seedance-2.5-flash': 'sdj-2.5-flash',
      'seedance-2.0': 'sdj-2.0',
      'seedance-2.0-fast': 'sdj-2.0-fast',
      'seedance-2.0-mini': 'sdj-2.0-mini',
      happywan: 'happywan',
      'happywan-prime': 'happywan-prime',
      'muse-video-2.0': 'muse-video-2.0',
      'seed-audio-1.5': 'seed-audio-1.5',
      'seedream-5.5': 'seedream-5.5',
      'muse-image-2.0': 'muse-image-2.0'
    })

    expect(canonicalizeAsyncModelName('sdj-2.0')).toBe('seedance-2.0')
    expect(canonicalizeAsyncModelName(' SDJ-2.6-FLASH ')).toBe('seedance-2.6-flash')
    expect(canonicalizeAsyncModelName('seedance-2.0-fast')).toBe('seedance-2.0-fast')
    expect(canonicalizeAsyncModelName('happywan')).toBe('happywan')
    expect(canonicalizeAsyncModelName('muse-video-2.0')).toBe('muse-video-2.0')
    expect(canonicalizeAsyncModelName('musevideo-2.0')).toBe('muse-video-2.0')
    expect(canonicalizeAsyncModelName(' MUSE_VIDEO_2.0 ')).toBe('muse-video-2.0')
    expect(canonicalizeAsyncModelName('muse-image-2.0')).toBe('muse-image-2.0')
    expect(canonicalizeAsyncModelName('muse-image-2')).toBe('muse-image-2.0')
    expect(canonicalizeAsyncModelName(' MUSE-IMAGE-2 ')).toBe('muse-image-2.0')
    expect(canonicalizeAsyncModelName('muse_image_2.0')).toBe('muse-image-2.0')
    expect(canonicalizeAsyncModelName('custom-video-v1')).toBe('custom-video-v1')

    expect(getDefaultAsyncUpstreamModel('seedance-2.0')).toBe('sdj-2.0')
    expect(getDefaultAsyncUpstreamModel('sdj-2.0-fast')).toBe('sdj-2.0-fast')
    expect(getDefaultAsyncUpstreamModel('happywan')).toBe('happywan')
    expect(getDefaultAsyncUpstreamModel('muse-video-2.0')).toBe('muse-video-2.0')
    expect(getDefaultAsyncUpstreamModel('musevideo-2.0')).toBe('muse-video-2.0')
    expect(getDefaultAsyncUpstreamModel('muse-image-2.0')).toBe('muse-image-2.0')
    expect(getDefaultAsyncUpstreamModel('muse-image-2')).toBe('muse-image-2.0')

    const videoPresets = getPresetMappingsByPlatform('async_video')
    expect(videoPresets).toHaveLength(10)
    expect(videoPresets).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ from: 'seedance-2.6', to: 'sdj-2.6' }),
        expect.objectContaining({ from: 'seedance-2.0-fast', to: 'sdj-2.0-fast' }),
        expect.objectContaining({ from: 'happywan', to: 'happywan' }),
        expect.objectContaining({ from: 'muse-video-2.0', to: 'muse-video-2.0' })
      ])
    )
    expect(getPresetMappingsByPlatform('async_audio')).toEqual([
      expect.objectContaining({ from: 'seed-audio-1.5', to: 'seed-audio-1.5' })
    ])
    expect(getPresetMappingsByPlatform('async_image')).toEqual([
      expect.objectContaining({ from: 'seedream-5.5', to: 'seedream-5.5' }),
      expect.objectContaining({ from: 'muse-image-2.0', to: 'muse-image-2.0' })
    ])
  })

  it('NewToken 适配器提供 7 款 Seedance 官方模型映射、适配器归一化及 doubao-seedance-* 反向标准化', () => {
    expect(seedanceAsyncVideoModels).toEqual([
      'seedance-2.6-flash',
      'seedance-2.6',
      'seedance-2.5',
      'seedance-2.5-flash',
      'seedance-2.0',
      'seedance-2.0-fast',
      'seedance-2.0-mini'
    ])

    expect(NEWTOKEN_SEEDANCE_MODEL_MAPPINGS).toEqual({
      'seedance-2.0': 'doubao-seedance-2-0-260128',
      'seedance-2.0-fast': 'doubao-seedance-2-0-fast-260128',
      'seedance-2.0-mini': 'doubao-seedance-2-0-mini-260615',
      'seedance-2.5': 'doubao-seedance-2-5-260628',
      'seedance-2.5-flash': 'doubao-seedance-2-5-flash-261115',
      'seedance-2.6': 'doubao-seedance-2-6-261215',
      'seedance-2.6-flash': 'doubao-seedance-2-6-flash-261215'
    })

    // 适配器枚举归一化：newtoken 保留，其余（含历史 maitoken / default / 空值）统一归一为 default
    expect(normalizeAsyncVideoUpstreamAdapter('newtoken')).toBe('newtoken')
    expect(normalizeAsyncVideoUpstreamAdapter(' NEWTOKEN ')).toBe('newtoken')
    expect(normalizeAsyncVideoUpstreamAdapter('default')).toBe('default')
    expect(normalizeAsyncVideoUpstreamAdapter('maitoken')).toBe('default')
    expect(normalizeAsyncVideoUpstreamAdapter('')).toBe('default')
    expect(normalizeAsyncVideoUpstreamAdapter(undefined)).toBe('default')

    // 按适配器获取预设模型列表
    expect(getAsyncVideoModelsByAdapter('default')).toHaveLength(10)
    expect(getAsyncVideoModelsByAdapter('newtoken')).toEqual(seedanceAsyncVideoModels)

    // doubao-seedance-* 官方 ID 归一化回标准公开名 seedance-*
    for (const [canonical, official] of Object.entries(NEWTOKEN_SEEDANCE_MODEL_MAPPINGS)) {
      expect(canonicalizeAsyncModelName(official)).toBe(canonical)
      expect(canonicalizeAsyncModelName(` ${official.toUpperCase()} `)).toBe(canonical)
      expect(getDefaultAsyncUpstreamModel(canonical, 'newtoken')).toBe(official)
      expect(getDefaultAsyncUpstreamModel(official, 'newtoken')).toBe(official)
    }

    expect(getDefaultAsyncUpstreamModel('seedance-2.6', 'default')).toBe('sdj-2.6')
    expect(getDefaultAsyncUpstreamModel('seedance-2.6', 'newtoken')).toBe('doubao-seedance-2-6-261215')
    expect(getDefaultAsyncUpstreamMapByAdapter('newtoken')).toEqual(NEWTOKEN_SEEDANCE_MODEL_MAPPINGS)
    expect(getDefaultAsyncUpstreamMapByAdapter('default')).toEqual(ASYNC_MODEL_DEFAULT_UPSTREAM_MAP)

    // Seedance 分辨率表（含 seedance-2.6-flash 支持 480p / 720p / 1080p，不支持 4k）
    expect(SEEDANCE_MODEL_RESOLUTIONS['seedance-2.6-flash']).toEqual(['480p', '720p', '1080p'])
    expect(getSeedanceModelResolutions('seedance-2.6-flash')).toEqual(['480p', '720p', '1080p'])
    expect(getSeedanceModelResolutions('sdj-2.6-flash')).toEqual(['480p', '720p', '1080p'])
    expect(getSeedanceModelResolutions('doubao-seedance-2-6-flash-261215')).toEqual(['480p', '720p', '1080p'])
  })

  it('Oairegbox 适配器仅暴露 muse-video-2.0 模型映射、适配器归一化及默认上游映射', () => {
    expect(OAIREGBOX_MUSE_VIDEO_MODELS).toEqual(['muse-video-2.0'])
    expect(OAIREGBOX_MUSE_MODEL_MAPPINGS).toEqual({
      'muse-video-2.0': 'muse-video-2.0'
    })

    // 适配器枚举归一化：oairegbox 与 newtoken 各自保留，其余归一为 default
    expect(normalizeAsyncVideoUpstreamAdapter('oairegbox')).toBe('oairegbox')
    expect(normalizeAsyncVideoUpstreamAdapter(' OAIREGBOX ')).toBe('oairegbox')
    expect(normalizeAsyncVideoUpstreamAdapter('newtoken')).toBe('newtoken')
    expect(normalizeAsyncVideoUpstreamAdapter('unknown-adapter')).toBe('default')
    expect(normalizeAsyncVideoUpstreamAdapter(null)).toBe('default')

    // 按适配器获取预设模型列表与默认映射
    expect(getAsyncVideoModelsByAdapter('oairegbox')).toEqual(['muse-video-2.0'])
    expect(getAsyncVideoModelsByAdapter(' OAIREGBOX ')).toEqual(['muse-video-2.0'])
    expect(getDefaultAsyncUpstreamModel('muse-video-2.0', 'oairegbox')).toBe('muse-video-2.0')
    expect(getDefaultAsyncUpstreamModel('musevideo-2.0', 'oairegbox')).toBe('muse-video-2.0')
    expect(getDefaultAsyncUpstreamModel(' MUSE_VIDEO_2.0 ', 'oairegbox')).toBe('muse-video-2.0')
    expect(getDefaultAsyncUpstreamMapByAdapter('oairegbox')).toEqual({
      'muse-video-2.0': 'muse-video-2.0'
    })
  })

  it('async_image 平台按适配器区分 default（seedream-5.5）与 oairegbox（muse-image-2.0）模型与映射', () => {
    expect(DEFAULT_ASYNC_IMAGE_MODELS).toEqual(['seedream-5.5'])
    expect(DEFAULT_ASYNC_IMAGE_MODEL_MAPPINGS).toEqual({ 'seedream-5.5': 'seedream-5.5' })
    expect(OAIREGBOX_MUSE_IMAGE_MODELS).toEqual(['muse-image-2.0'])
    expect(OAIREGBOX_MUSE_IMAGE_MODEL_MAPPINGS).toEqual({ 'muse-image-2.0': 'muse-image-2.0' })

    expect(normalizeAsyncImageUpstreamAdapter('oairegbox')).toBe('oairegbox')
    expect(normalizeAsyncImageUpstreamAdapter(' OAIREGBOX ')).toBe('oairegbox')
    expect(normalizeAsyncImageUpstreamAdapter('default')).toBe('default')
    expect(normalizeAsyncImageUpstreamAdapter('newtoken')).toBe('default')
    expect(normalizeAsyncImageUpstreamAdapter(undefined)).toBe('default')

    expect(normalizeAsyncUpstreamAdapter('async_image', 'oairegbox')).toBe('oairegbox')
    expect(normalizeAsyncUpstreamAdapter('async_image', 'newtoken')).toBe('default')
    expect(normalizeAsyncUpstreamAdapter('async_video', 'newtoken')).toBe('newtoken')
    expect(normalizeAsyncUpstreamAdapter('async_audio', 'oairegbox')).toBe('default')

    expect(getAsyncImageModelsByAdapter('default')).toEqual(['seedream-5.5'])
    expect(getAsyncImageModelsByAdapter('oairegbox')).toEqual(['muse-image-2.0'])
    expect(getAsyncModelsByPlatformAndAdapter('async_image', 'default')).toEqual(['seedream-5.5'])
    expect(getAsyncModelsByPlatformAndAdapter('async_image', 'oairegbox')).toEqual(['muse-image-2.0'])
    expect(getAsyncModelsByPlatformAndAdapter('async_video', 'oairegbox')).toEqual(['muse-video-2.0'])
    expect(getAsyncModelsByPlatformAndAdapter('async_audio', 'default')).toEqual(['seed-audio-1.5'])

    expect(getDefaultAsyncUpstreamModel('muse-image-2.0', 'oairegbox')).toBe('muse-image-2.0')
    expect(getDefaultAsyncUpstreamModel('muse-image-2', 'oairegbox')).toBe('muse-image-2.0')
    expect(getDefaultAsyncUpstreamMapByPlatformAndAdapter('async_image', 'default')).toEqual({
      'seedream-5.5': 'seedream-5.5'
    })
    expect(getDefaultAsyncUpstreamMapByPlatformAndAdapter('async_image', 'oairegbox')).toEqual({
      'muse-image-2.0': 'muse-image-2.0'
    })
  })
})

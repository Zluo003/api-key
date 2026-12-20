import { describe, expect, it, vi, afterEach } from 'vitest'
import { baseCompile } from '@intlify/message-compiler'
import apiDocsViewSource from '@/views/user/ApiDocsView.vue?raw'
import { SEED_AUDIO_VOICES, SEED_AUDIO_VOICE_COUNT } from '../seedAudioVoices'
import {
  ASYNC_MODEL_DOCS,
  ASYNC_MODEL_IDS,
  canonicalizeAsyncModelId,
  downloadModelDocMarkdown,
  extractLiveModelGroupPrices,
  generateModelDocMarkdown,
  getAsyncModelDoc,
  type LiveModelGroupPrice,
} from '../asyncModelDocs'
import zhApiDocs from '@/i18n/locales/zh/apiDocs'
import enApiDocs from '@/i18n/locales/en/apiDocs'

const EXPECTED_VIDEO_MODELS = [
  'seedance-2.6-flash',
  'seedance-2.6',
  'seedance-2.5',
  'seedance-2.5-flash',
  'seedance-2.0',
  'seedance-2.0-fast',
  'seedance-2.0-mini',
  'happywan',
  'happywan-prime',
]

function flattenKeys(node: unknown, prefix = ''): string[] {
  if (node === null || typeof node !== 'object' || Array.isArray(node)) {
    return prefix ? [prefix] : []
  }
  return Object.entries(node as Record<string, unknown>).flatMap(([key, child]) =>
    flattenKeys(child, prefix ? `${prefix}.${key}` : key)
  )
}

function collectI18nCompileErrors(node: unknown, path: string, out: string[]): void {
  if (typeof node === 'string') {
    baseCompile(node, {
      onError: (err) => out.push(`${path}: ${err.message}`),
    })
    return
  }
  if (node && typeof node === 'object') {
    for (const [k, v] of Object.entries(node as Record<string, unknown>)) {
      collectI18nCompileErrors(v, path ? `${path}.${k}` : k, out)
    }
  }
}

describe('seedAudioVoices & asyncModelDocs catalog', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('contains all 143 unique official Seed Audio 1.5 voices without omissions', () => {
    expect(SEED_AUDIO_VOICE_COUNT).toBe(143)
    expect(SEED_AUDIO_VOICES).toHaveLength(143)
    const uniqueIds = new Set(SEED_AUDIO_VOICES.map((v) => v.voice_id))
    expect(uniqueIds.size).toBe(143)
    expect(SEED_AUDIO_VOICES[0]).toEqual({
      name: '动漫海绵',
      voice_id: '6954271730848240136',
      gender: '—',
      age: '—',
      language: '—',
      style: '—',
    })
    expect(SEED_AUDIO_VOICES[142]).toEqual({
      name: '天真妹妹',
      voice_id: '7597003244434362926',
      gender: '女',
      age: '青年',
      language: '普通话',
      style: '多情感',
    })
  })

  it('covers all 11 async models with canonical public model IDs (9 video + 1 audio + 1 image)', () => {
    expect(ASYNC_MODEL_DOCS).toHaveLength(11)
    expect(ASYNC_MODEL_IDS).toEqual([
      ...EXPECTED_VIDEO_MODELS,
      'seed-audio-1.5',
      'seedream-5.5',
    ])

    const videoDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'video')
    const audioDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'audio')
    const imageDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'image')
    expect(videoDocs).toHaveLength(9)
    expect(audioDocs).toHaveLength(1)
    expect(imageDocs).toHaveLength(1)

    // Canonicalization maps legacy sdj-* aliases to seedance-*
    expect(canonicalizeAsyncModelId('sdj-2.6-flash')).toBe('seedance-2.6-flash')
    expect(canonicalizeAsyncModelId('sdj-2.5')).toBe('seedance-2.5')
    expect(getAsyncModelDoc('SDJ-2.0-MINI')?.id).toBe('seedance-2.0-mini')
  })

  it('enforces unified /v1/videos protocol and canonical names across all 9 video models', () => {
    const baseUrl = 'https://gateway.example.com'
    for (const modelId of EXPECTED_VIDEO_MODELS) {
      const doc = getAsyncModelDoc(modelId)
      expect(doc, `missing doc for ${modelId}`).toBeDefined()
      if (!doc) continue

      const endpointPaths = doc.endpoints.map((ep) => `${ep.method} ${ep.path}`)
      expect(endpointPaths).toContain('POST /v1/media/upload-presign')
      expect(endpointPaths).toContain('POST /v1/videos')
      expect(endpointPaths).toContain('GET /v1/videos/{task_id}')
      expect(endpointPaths).toContain('GET /v1/videos/{task_id}/content')

      const createEp = doc.endpoints.find((ep) => ep.path === '/v1/videos')
      expect(createEp?.compatPaths).toContain('/v1/video/generations')
      expect(createEp?.compatPaths).toContain('/api/v3/contents/generations/tasks')

      expect(doc.scenarios.length).toBeGreaterThanOrEqual(3)
      for (const sc of doc.scenarios) {
        const curl = sc.buildCurl(baseUrl)
        const py = sc.buildPython(baseUrl)
        expect(curl).toContain(`${baseUrl}/v1/videos`)
        expect(curl).toContain(`"model": "${modelId}"`)
        expect(curl).not.toContain('sdj-')
        expect(py).toContain(`"model": "${modelId}"`)
        expect(py).not.toContain('sdj-')
      }

      if (modelId.startsWith('happywan')) {
        expect(doc.billingRule).toBe('output_plus_input')
        expect(doc.resolutions).toEqual(['480p', '720p', '1080p'])
        expect(doc.durationRange).toBe('4~45s')
        expect(doc.supportsAutoDuration).toBe(false)
        expect(doc.adaptiveRatioRequiresVideo).toBe(true)
        expect(doc.assetLimits.maxImages).toBe(50)
        expect(doc.assetLimits.audioCannotBeAlone).toBe(true)
      } else {
        expect(doc.billingRule).toBe('output_only')
      }
    }

    // Specific video model differences
    expect(getAsyncModelDoc('seedance-2.5')?.supportsDraft).toBe(true)
    expect(getAsyncModelDoc('seedance-2.5')?.scenarios.some((s) => s.id === 'draft-upgrade')).toBe(true)

    const sd25Flash = getAsyncModelDoc('seedance-2.5-flash')
    expect(sd25Flash?.allowedTaskTypes).toEqual(['auto', 'edit'])
    expect(sd25Flash?.supportsDraft).toBe(false)
    expect(sd25Flash?.scenarios.some((s) => s.id === 'extend')).toBe(false)
    expect(sd25Flash?.assetLimits.withVideoLimits).toEqual({ maxImages: 10, maxVideos: 5, maxAudios: 5 })

    for (const id of ['seedance-2.0', 'seedance-2.0-fast', 'seedance-2.0-mini']) {
      const d = getAsyncModelDoc(id)
      expect(d?.forbidTaskType).toBe(true)
      expect(d?.durationRange).toBe('4~15s')
      expect(d?.scenarios.some((s) => s.id === 'edit' || s.id === 'extend')).toBe(false)
    }
  })

  it('captures Seedream 5.5 layer decomposition and pixel tier constraints accurately', () => {
    const doc = getAsyncModelDoc('seedream-5.5')!
    expect(doc.mediaType).toBe('image')
    expect(doc.supportsLayerDecomposition).toBe(true)
    expect(doc.assetLimits.maxImages).toBe(14)
    expect(doc.endpoints.map((e) => e.path)).toContain('/v1/images/tasks')
    expect(doc.endpoints.map((e) => e.path)).toContain('/v1/images/{task_id}/content')
    expect(doc.scenarios.some((s) => s.id === 'layer-decomposition')).toBe(true)
    expect(doc.layerMetadataFields?.map((f) => f.field)).toContain('images[].layer.z_index')
    expect(doc.layerMetadataFields?.map((f) => f.field)).toContain('images[].layer.bounding_box.normalized')

    const md = generateModelDocMarkdown(doc, { baseUrl: 'https://api.test.local' })
    expect(md).toContain('provider_options')
    expect(md).toContain('layer_max_count')
    expect(md).toContain('921,600')
    expect(md).toContain('4,624,220')
    expect(md).toContain('ratio')
    expect(md).toContain('https://api.test.local/v1/images/tasks')
  })

  it('generates complete Markdown with baseUrl, OSS <=50MB upload, live group pricing, code blocks, and 143 voices', () => {
    const videoDoc = getAsyncModelDoc('seedance-2.6')!
    const liveGroups: LiveModelGroupPrice[] = [
      {
        groupId: 10,
        groupName: 'VIP视频组',
        platform: 'async_video',
        rateMultiplier: 1.0,
        userRateMultiplier: 0.8,
        effectiveRate: 0.8,
        pricingConfigured: true,
        mediaType: 'video',
        resolutions: ['720p', '1080p', '4k'],
        asyncPricing: {
          video: {
            video_input_duration_rule: 'output_only',
            resolution_prices: {
              '720p': { without_video_input_price_per_sec: 0.1, with_video_input_price_per_sec: 0.2 },
              '1080p': { without_video_input_price_per_sec: 0.5, with_video_input_price_per_sec: 1.0 },
              '4k': { without_video_input_price_per_sec: 1.0, with_video_input_price_per_sec: 2.0 },
            },
          },
        },
      },
    ]

    const videoMd = generateModelDocMarkdown(videoDoc, {
      baseUrl: 'https://gw.sub2api.dev/',
      liveGroupPrices: liveGroups,
      locale: 'zh',
    })
    expect(videoMd).toContain('https://gw.sub2api.dev/v1/videos')
    expect(videoMd).toContain('/v1/media/upload-presign')
    expect(videoMd).toContain('50 MB')
    expect(videoMd).toContain('VIP视频组')
    expect(videoMd).toContain('¥0.08') // 0.1 * 0.8
    expect(videoMd).toContain('¥0.16') // 0.2 * 0.8
    expect(videoMd).toContain('¥1.60') // 2.0 * 0.8
    expect(videoMd).toContain('```bash')
    expect(videoMd).toContain('```python')
    expect(videoMd).not.toContain('可用账号')
    expect(videoMd).not.toContain('Active Accounts')
    expect(videoMd).not.toContain('阿里云')
    expect(videoMd).not.toContain('Alibaba')
    expect(videoMd).not.toMatch(/\bOSS\b/)

    const audioDoc = getAsyncModelDoc('seed-audio-1.5')!
    const audioMd = generateModelDocMarkdown(audioDoc, {
      baseUrl: 'https://gw.sub2api.dev',
      locale: 'en',
    })
    expect(audioMd).toContain('143 Voices')
    expect(audioMd).toContain('6954271730848240136')
    expect(audioMd).toContain('7597003244434362926')
    expect(audioMd).toContain('text-reading')
    expect(audioMd).toContain('omni-dubbing')
    expect(audioMd).not.toContain('Alibaba')
    expect(audioMd).not.toMatch(/\bOSS\b/)

    // seedream-5.5 Markdown 导出包含图层拆解单价（每层/张）按生效倍率折算与人民币 ¥ 单位
    const imageDoc = getAsyncModelDoc('seedream-5.5')!
    const imageGroups: LiveModelGroupPrice[] = [
      {
        groupId: 30,
        groupName: '官方图片组',
        platform: 'async_image',
        rateMultiplier: 1.0,
        userRateMultiplier: 0.5,
        effectiveRate: 0.5,
        pricingConfigured: true,
        mediaType: 'image',
        asyncPricing: {
          image: {
            reference_image_price: 0.02,
            price_1k: 0.08,
            price_2k: 0.16,
            layer_price: 0.06,
            default_price: 0.1,
          },
        },
      },
    ]
    const imageMdZh = generateModelDocMarkdown(imageDoc, {
      baseUrl: 'https://gw.sub2api.dev',
      liveGroupPrices: imageGroups,
      locale: 'zh',
    })
    expect(imageMdZh).toContain('| 计费项 | 实付单价（¥） |')
    expect(imageMdZh).toContain('| 输入参考图（每张） | ¥0.01 |')
    expect(imageMdZh).toContain('| 1K / 1.5K 输出档位（≤ 2,601,123 px） | ¥0.04 |')
    expect(imageMdZh).toContain('| 2K 输出档位（≤ 4,624,220 px） | ¥0.08 |')
    expect(imageMdZh).toContain('| 图层拆解（每层/张） | ¥0.03 |')
    expect(imageMdZh).toContain('| 默认输出单价 | ¥0.05 |')

    const imageMdEn = generateModelDocMarkdown(imageDoc, {
      baseUrl: 'https://gw.sub2api.dev',
      liveGroupPrices: [
        {
          ...imageGroups[0],
          asyncPricing: {
            image: {
              layer_price: 0,
            },
          },
        },
      ],
      locale: 'en',
    })
    expect(imageMdEn).toContain('| Billing Item | Effective Unit Price (¥) |')
    expect(imageMdEn).toContain('| Layer Decomposition (per layer / image) | ¥0.00 |')
  })

  it('never exposes internal infrastructure, account counts, delivery modes, or upstream aliases in any exported Markdown', () => {
    const forbidden = [
      '可用账号',
      'Active Accounts',
      'account_count',
      '阿里云',
      'Alibaba Cloud',
      'x-oss-',
      'STS',
      'RoleARN',
      '跟随全局',
      '透传',
      'delivery_mode',
      'oss_mirror',
      'passthrough',
      'sdj-',
      'mai-token',
      '即梦',
    ]
    for (const doc of ASYNC_MODEL_DOCS) {
      for (const locale of ['zh', 'en'] as const) {
        const md = generateModelDocMarkdown(doc, {
          baseUrl: 'https://api.example.com',
          locale,
          liveGroupPrices: [
            {
              groupId: 1,
              groupName: 'standard-group',
              platform: doc.platform,
              rateMultiplier: 1,
              effectiveRate: 1,
              pricingConfigured: false,
              mediaType: doc.mediaType,
            },
          ],
        })
        for (const token of forbidden) {
          expect(md, `${doc.id} (${locale}) leaked "${token}"`).not.toContain(token)
        }
        expect(md, `${doc.id} (${locale}) leaked OSS`).not.toMatch(/\bOSS\b/)
      }
    }
  })

  it('extracts live group pricing safely from Model Plaza responses', () => {
    const extracted = extractLiveModelGroupPrices({
      description: '',
      groups: [
        {
          id: 7,
          name: '官方视频分组',
          platform: 'async_video',
          rate_multiplier: 1.2,
          user_rate_multiplier: 1.0,
          models: [
            {
              name: 'sdj-2.5',
              platform: 'async_video',
              media_type: 'video',
              account_count: 2,
              pricing_configured: true,
              resolutions: ['480p', '720p', '1080p', '4k'],
              async_pricing: {
                video: {
                  video_input_duration_rule: 'output_only',
                  resolution_prices: {
                    '720p': { without_video_input_price_per_sec: 0.25, with_video_input_price_per_sec: 0.4 },
                  },
                },
              },
            },
          ],
        },
        {
          id: 8,
          name: '官方图片分组',
          platform: 'async_image',
          rate_multiplier: 1.0,
          user_rate_multiplier: 0.8,
          models: [
            {
              name: 'seedream-5.5',
              platform: 'async_image',
              media_type: 'image',
              pricing_configured: true,
              async_pricing: {
                image: {
                  reference_image_price: 0.01,
                  price_1k: 0.04,
                  price_2k: 0.08,
                  layer_price: 0.03,
                  default_price: 0.05,
                },
              },
            },
          ],
        },
      ],
    })

    expect(extracted['seedance-2.5']).toHaveLength(1)
    expect(extracted['seedance-2.5'][0].groupName).toBe('官方视频分组')
    expect(extracted['seedance-2.5'][0].effectiveRate).toBe(1.0)
    expect('accountCount' in extracted['seedance-2.5'][0]).toBe(false)
    expect(extracted['seedance-2.5'][0].asyncPricing?.video?.resolution_prices?.['720p']?.without_video_input_price_per_sec).toBe(0.25)
    expect(extracted['seedream-5.5']).toHaveLength(1)
    expect(extracted['seedream-5.5'][0].effectiveRate).toBe(0.8)
    expect(extracted['seedream-5.5'][0].asyncPricing?.image).toEqual({
      reference_image_price: 0.01,
      price_1k: 0.04,
      price_2k: 0.08,
      layer_price: 0.03,
      default_price: 0.05,
    })
    expect(extractLiveModelGroupPrices(null)).toEqual({})
  })

  it('triggers browser .md download with <model>-api-doc.md filename and revokes object URL', () => {
    const createObjectURL = vi.fn().mockReturnValue('blob:mock-doc-url')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true, writable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true, writable: true })

    const clickSpy = vi.fn()
    const createdLinks: HTMLAnchorElement[] = []
    const origCreateElement = document.createElement.bind(document)
    vi.spyOn(document, 'createElement').mockImplementation(((tagName: string) => {
      const el = origCreateElement(tagName)
      if (tagName.toLowerCase() === 'a') {
        el.click = clickSpy
        createdLinks.push(el as HTMLAnchorElement)
      }
      return el
    }) as typeof document.createElement)

    const doc = getAsyncModelDoc('happywan-prime')!
    const result = downloadModelDocMarkdown(doc, { baseUrl: 'https://demo.example.com' })

    expect(result.filename).toBe('happywan-prime-api-doc.md')
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    const blobArg = createObjectURL.mock.calls[0][0] as Blob
    expect(blobArg).toBeInstanceOf(Blob)
    expect(blobArg.type).toBe('text/markdown;charset=utf-8')
    expect(createdLinks).toHaveLength(1)
    expect(createdLinks[0].download).toBe('happywan-prime-api-doc.md')
    expect(createdLinks[0].href).toBe('blob:mock-doc-url')
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-doc-url')
  })

  it('keeps zh and en apiDocs i18n schemas 100% aligned, compilable, and covering all ApiDocsView keys', () => {
    const zhKeys = flattenKeys(zhApiDocs).sort()
    const enKeys = flattenKeys(enApiDocs).sort()
    expect(zhKeys).toEqual(enKeys)
    expect(zhKeys.length).toBeGreaterThan(30)

    const zhSet = new Set(zhKeys)
    const enSet = new Set(enKeys)
    const usedKeys = new Set<string>()
    for (const match of apiDocsViewSource.matchAll(/(?:\bi18n\.t|\$t|\bt)\s*\(\s*(['"])([^'"\r\n]+)\1/g)) {
      if (!match[2].endsWith('.')) usedKeys.add(match[2])
    }
    const missingZh = [...usedKeys].filter((k) => !zhSet.has(k))
    const missingEn = [...usedKeys].filter((k) => !enSet.has(k))
    expect(missingZh).toEqual([])
    expect(missingEn).toEqual([])

    const errors: string[] = []
    collectI18nCompileErrors(zhApiDocs, 'zh', errors)
    collectI18nCompileErrors(enApiDocs, 'en', errors)
    expect(errors).toEqual([])
  })
})

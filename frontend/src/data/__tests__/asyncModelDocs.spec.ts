import { describe, expect, it, vi, afterEach } from 'vitest'
import { baseCompile } from '@intlify/message-compiler'
import apiDocsViewSource from '@/views/user/ApiDocsView.vue?raw'
import { SEED_AUDIO_VOICES, SEED_AUDIO_VOICE_COUNT } from '../seedAudioVoices'
import {
  ASYNC_MODEL_DOCS,
  ASYNC_MODEL_IDS,
  GPT_IMAGE_MODEL_FAMILY,
  PUBLIC_REFERENCE_URL_NOTES,
  UNIFIED_TASK_ENVELOPE_ROWS,
  VOLCENGINE_SEEDANCE_MODEL_FAMILY,
  VOLCENGINE_SEEDANCE_OFFICIAL_IDS,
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
  'muse-video-2.0',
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

  it('covers all 15 model docs (10 async video + 1 volcengine official + 1 async audio + 2 async image + 1 sync gpt-image)', () => {
    expect(ASYNC_MODEL_DOCS).toHaveLength(15)
    expect(ASYNC_MODEL_IDS).toEqual([
      ...EXPECTED_VIDEO_MODELS,
      'seedance-volcengine-official',
      'seed-audio-1.5',
      'seedream-5.5',
      'muse-image-2.0',
      'gpt-image',
    ])

    const videoDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'video')
    const volcDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'volcengine_official')
    const audioDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'audio')
    const imageDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'image')
    const syncImageDocs = ASYNC_MODEL_DOCS.filter((d) => d.mediaType === 'sync_image')
    expect(videoDocs).toHaveLength(10)
    expect(volcDocs).toHaveLength(1)
    expect(audioDocs).toHaveLength(1)
    expect(imageDocs).toHaveLength(2)
    expect(syncImageDocs).toHaveLength(1)

    // Canonicalization maps legacy sdj-* aliases to seedance-*, muse aliases to muse-video-2.0 / muse-image-2.0, and gpt-image-* to gpt-image
    expect(canonicalizeAsyncModelId('sdj-2.6-flash')).toBe('seedance-2.6-flash')
    expect(canonicalizeAsyncModelId('sdj-2.5')).toBe('seedance-2.5')
    expect(getAsyncModelDoc('SDJ-2.0-MINI')?.id).toBe('seedance-2.0-mini')
    expect(getAsyncModelDoc('seedance-volcengine-official')?.mediaType).toBe('volcengine_official')
    expect(getAsyncModelDoc('volcengine')?.id).toBe('seedance-volcengine-official')
    expect(getAsyncModelDoc('ark')?.id).toBe('seedance-volcengine-official')
    expect(canonicalizeAsyncModelId('musevideo-2.0')).toBe('muse-video-2.0')
    expect(getAsyncModelDoc('MUSE_VIDEO_2.0')?.id).toBe('muse-video-2.0')
    expect(canonicalizeAsyncModelId('muse-image-2')).toBe('muse-image-2.0')
    expect(getAsyncModelDoc('MUSE-IMAGE-2')?.id).toBe('muse-image-2.0')
    expect(canonicalizeAsyncModelId('gpt-image-2.6-sunburst')).toBe('gpt-image')
    expect(getAsyncModelDoc('gpt-image-2-2026-04-21')?.id).toBe('gpt-image')
    expect(getAsyncModelDoc('gpt-image-future-preview')?.id).toBe('gpt-image')
  })

  it('exports PUBLIC_REFERENCE_URL_NOTES and strictly forbids upload-presign / presign / OSS / direct-upload across all 15 models', () => {
    expect(PUBLIC_REFERENCE_URL_NOTES).toHaveLength(4)
    const notesZh = PUBLIC_REFERENCE_URL_NOTES.map((n) => n.zh).join('\n')
    const notesEn = PUBLIC_REFERENCE_URL_NOTES.map((n) => n.en).join('\n')
    expect(notesZh).toContain('HTTP/HTTPS')
    expect(notesZh).toContain('GET / HEAD')
    expect(notesZh).toContain('localhost')
    expect(notesZh).toContain('asset://')
    expect(notesEn).toContain('HTTP/HTTPS')
    expect(notesEn).toContain('GET / HEAD')
    expect(notesEn).toContain('localhost')
    expect(notesEn).toContain('asset://')

    const baseUrl = 'https://gw.example.com'
    const forbiddenSubstrings = ['upload-presign', 'uploads/presign', 'presign', '直传']
    const ossWordRegex = /\boss\b/i

    for (const doc of ASYNC_MODEL_DOCS) {
      // Check all endpoints
      for (const ep of doc.endpoints) {
        const epText = [
          ep.method,
          ep.path,
          ...(ep.compatPaths ?? []),
          ep.purpose.zh,
          ep.purpose.en,
          ep.description.zh,
          ep.description.en,
        ].join('\n')
        for (const token of forbiddenSubstrings) {
          expect(epText.toLowerCase(), `${doc.id} endpoint leaked "${token}"`).not.toContain(token)
        }
        expect(ossWordRegex.test(epText), `${doc.id} endpoint leaked OSS`).toBe(false)
      }

      // Check all scenarios (metadata + cURL + Python + TypeScript)
      for (const sc of doc.scenarios) {
        const scText = [
          sc.id,
          sc.title.zh,
          sc.title.en,
          sc.description.zh,
          sc.description.en,
          ...(sc.notes ?? []).flatMap((n) => [n.zh, n.en]),
          sc.buildCurl(baseUrl),
          sc.buildPython(baseUrl),
          sc.buildTypeScript?.(baseUrl) ?? '',
        ].join('\n')
        for (const token of forbiddenSubstrings) {
          expect(scText.toLowerCase(), `${doc.id}/${sc.id} scenario leaked "${token}"`).not.toContain(token)
        }
        expect(ossWordRegex.test(scText), `${doc.id}/${sc.id} scenario leaked OSS`).toBe(false)
      }

      // Check both zh and en exported Markdown
      for (const locale of ['zh', 'en'] as const) {
        const md = generateModelDocMarkdown(doc, { baseUrl, locale })
        for (const token of forbiddenSubstrings) {
          expect(md.toLowerCase(), `${doc.id} (${locale}) md leaked "${token}"`).not.toContain(token)
        }
        expect(ossWordRegex.test(md), `${doc.id} (${locale}) md leaked OSS`).toBe(false)

        if (doc.isSync) {
          expect(md).not.toContain('参考素材公网 URL 接入要求')
          expect(md).not.toContain('Public Reference Media URL Requirements')
        } else {
          expect(md).toContain(locale === 'en' ? 'Public Reference Media URL Requirements' : '参考素材公网 URL 接入要求')
        }
      }
    }

    // Check zh/en apiDocs i18n bundles as well
    const serializedI18n = `${JSON.stringify(zhApiDocs)}\n${JSON.stringify(enApiDocs)}`
    for (const token of [...forbiddenSubstrings, '预签名']) {
      expect(serializedI18n.toLowerCase(), `apiDocs i18n leaked "${token}"`).not.toContain(token)
    }
    expect(ossWordRegex.test(serializedI18n), 'apiDocs i18n leaked OSS').toBe(false)
  })

  it('enforces unified /v1/videos protocol, Idempotency-Key, usage fields, and non-cancellable policy across all 10 video models', () => {
    const baseUrl = 'https://gateway.example.com'
    for (const modelId of EXPECTED_VIDEO_MODELS) {
      const doc = getAsyncModelDoc(modelId)
      expect(doc, `missing doc for ${modelId}`).toBeDefined()
      if (!doc) continue

      expect(doc.supportsIdempotency).toBe(true)
      const endpointPaths = doc.endpoints.map((ep) => `${ep.method} ${ep.path}`)
      expect(endpointPaths).toEqual([
        'POST /v1/videos',
        'GET /v1/videos/{task_id}',
        'GET /v1/videos/{task_id}/content',
      ])

      const createEp = doc.endpoints.find((ep) => ep.path === '/v1/videos')
      expect(createEp?.compatPaths).toEqual(['/v1/video/generations'])
      expect(createEp?.compatPaths).not.toContain('/api/v3/contents/generations/tasks')

      const getEp = doc.endpoints.find((ep) => ep.path === '/v1/videos/{task_id}')
      expect(getEp?.compatPaths).not.toContain('/api/v3/contents/generations/tasks/{task_id}')

      if (modelId.startsWith('seedance-')) {
        expect(doc.protocolNote.zh).toContain('Seedance-官转')
        expect(doc.protocolNote.zh).toContain('火山官方协议')
        expect(doc.protocolNote.zh).toContain('/api/v3/contents/generations/tasks')
        expect(doc.protocolNote.en).toContain('Volcengine Official Protocol')
        expect(doc.protocolNote.en).toContain('/api/v3/contents/generations/tasks')
      } else {
        expect(doc.protocolNote.zh).not.toContain('/api/v3/contents/generations/tasks')
        expect(doc.protocolNote.en).not.toContain('/api/v3/contents/generations/tasks')
      }

      const queryJson = JSON.parse(doc.queryResponseExample)
      expect(queryJson.usage.output_video_duration).toBeTypeOf('number')
      expect(queryJson.usage.billing_seconds).toBeTypeOf('number')
      expect(queryJson.usage.seconds).toBeTypeOf('number')
      expect(queryJson.usage.video_count).toBe(1)
      expect(queryJson.usage.billing_rule).toBe(doc.billingRule)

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
        expect(queryJson.usage.input_video_duration).toBeTypeOf('number')
      } else {
        expect(doc.billingRule).toBe('output_only')
      }
    }

    // Specific video model differences
    const sd26Flash = getAsyncModelDoc('seedance-2.6-flash')!
    expect(sd26Flash.resolutions).toEqual(['480p', '720p', '1080p'])
    expect(sd26Flash.resolutions).not.toContain('4k')
    expect(sd26Flash.defaultResolution).toBe('720p')
    expect(sd26Flash.badge.zh).toContain('480p~1080p')
    expect(sd26Flash.badge.en).toContain('480p-1080p')
    expect(sd26Flash.summary.zh).toContain('480p / 720p / 1080p')
    expect(sd26Flash.summary.en).toContain('480p/720p/1080p')
    const sd26FlashResSpec = sd26Flash.specs.find((s) => s.label.en === 'Resolutions')
    expect(sd26FlashResSpec?.value.zh).toBe('480p、720p（默认）、1080p')
    expect(sd26FlashResSpec?.value.en).toBe('480p, 720p (default), 1080p')
    const sd26FlashResParam = sd26Flash.requestParams.find((p) => p.name === 'resolution')
    expect(sd26FlashResParam?.defaultValue).toBe('720p')
    expect(sd26FlashResParam?.description.zh).toContain('480p / 720p / 1080p')
    expect(sd26FlashResParam?.description.en).toContain('480p / 720p / 1080p')
    expect(generateModelDocMarkdown(sd26Flash, { baseUrl, locale: 'zh' })).toContain('480p / 720p / 1080p')
    expect(generateModelDocMarkdown(sd26Flash, { baseUrl, locale: 'en' })).toContain('480p / 720p / 1080p')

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

    // Muse Video 2.0 exact specs & unified protocol guarantees
    const muse = getAsyncModelDoc('muse-video-2.0')!
    expect(muse).toBeDefined()
    expect(muse.displayName).toBe('Muse Video 2.0')
    expect(muse.platform).toBe('async_video')
    expect(muse.resolutions).toEqual(['720p'])
    expect(muse.defaultResolution).toBe('720p')
    expect(muse.durationRange).toBe('4~30s')
    expect(muse.supportsAutoDuration).toBe(false)
    expect(muse.ratios).toEqual(['16:9', '9:16', '1:1', '4:3', '3:4', 'adaptive'])
    expect(muse.ratios).not.toContain('21:9')
    // Ensure all other 9 video models still retain 21:9 support
    for (const otherId of EXPECTED_VIDEO_MODELS.filter((id) => id !== 'muse-video-2.0')) {
      expect(getAsyncModelDoc(otherId)?.ratios, otherId).toContain('21:9')
    }
    expect(muse.supportsAdaptiveRatio).toBe(true)
    expect(muse.adaptiveRatioRequiresVideo).toBe(false)
    expect(muse.supportsAutoRatio).toBe(false)
    expect(muse.omitRatioWithFirstLastFrame).toBe(true)
    expect(muse.forbidTaskType).toBe(true)
    expect(muse.supportsDraft).toBe(false)
    expect(muse.billingRule).toBe('output_only')
    expect(muse.assetLimits.maxImages).toBe(20)
    expect(muse.assetLimits.maxVideos).toBe(5)
    expect(muse.assetLimits.maxAudios).toBe(5)
    expect(muse.assetLimits.maxTotal).toBe(30)
    expect(muse.protocolNote.zh).toContain('全部 10 款异步视频模型')
    expect(muse.protocolNote.en).toContain('All 10 async video models')
    expect(muse.scenarios.map((s) => s.id)).toEqual(['t2v', 'first-last-frame', 'reference'])

    // First & last frame scenario on muse-video-2.0 omits ratio across cURL / Python / TypeScript
    const museFlf = muse.scenarios.find((s) => s.id === 'first-last-frame')!
    expect(museFlf.buildCurl(baseUrl)).not.toContain('"ratio"')
    expect(museFlf.buildPython(baseUrl)).not.toContain('"ratio"')
    expect(museFlf.buildTypeScript!(baseUrl)).not.toContain('ratio:')

    // Markdown export for muse-video-2.0 (zh & en)
    const museLiveGroups: LiveModelGroupPrice[] = [
      {
        groupId: 18,
        groupName: 'Muse 视频专线',
        platform: 'async_video',
        rateMultiplier: 1.0,
        effectiveRate: 1.0,
        pricingConfigured: true,
        mediaType: 'video',
        resolutions: ['720p'],
        asyncPricing: {
          video: {
            video_input_duration_rule: 'output_only',
            resolution_prices: {
              '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 },
            },
          },
        },
      },
    ]
    const museMdZh = generateModelDocMarkdown(muse, {
      baseUrl,
      liveGroupPrices: museLiveGroups,
      locale: 'zh',
    })
    expect(museMdZh).toContain('Muse Video 2.0 (`muse-video-2.0`)')
    expect(museMdZh).toContain('全部 10 款异步视频模型')
    expect(museMdZh).toContain('异步视频（10 款模型）')
    expect(museMdZh).toContain('4～30 秒整数')
    expect(museMdZh).not.toContain('4~60s')
    expect(museMdZh).not.toContain('4～60')
    expect(museMdZh).not.toContain('智能体拼接')
    expect(museMdZh).toContain('传入首尾帧时不传 ratio')
    expect(museMdZh).toContain('参考图最多 20 张、参考视频最多 5 条、参考音频最多 5 条，参考素材总数最多 30 个')
    expect(museMdZh).toContain('16:9、9:16、1:1、4:3、3:4，以及 adaptive')
    expect(museMdZh).not.toContain('21:9')
    expect(museMdZh).toContain('Muse 视频专线')
    expect(museMdZh).toContain('¥0.07')
    expect(museMdZh).toContain('参考素材公网 URL 接入要求')
    expect(museMdZh).not.toContain('/v1/media/upload-presign')
    expect(museMdZh).toContain('GET /v1/tasks/{task_id}')

    const museMdEn = generateModelDocMarkdown(muse, {
      baseUrl,
      liveGroupPrices: museLiveGroups,
      locale: 'en',
    })
    expect(museMdEn).toContain('All 10 async video models')
    expect(museMdEn).toContain('Async Video (10 models)')
    expect(museMdEn).toContain('4-30s integer')
    expect(museMdEn).not.toContain('4~60s')
    expect(museMdEn).not.toContain('4-60s')
    expect(museMdEn).not.toContain('agent stitching')
    expect(museMdEn).toContain('omit ratio when passing first/last frames')
    expect(museMdEn).toContain('16:9, 9:16, 1:1, 4:3, 3:4, plus adaptive')
    expect(museMdEn).not.toContain('21:9')
    expect(museMdEn).toContain('max 30 total reference assets')
    expect(museMdEn).toContain('¥0.07')
  })

  it('documents no-premature-timeout policy and extended polling guidance across all 10 async video models (zh & en)', () => {
    const baseUrl = 'https://gateway.example.com'
    for (const modelId of EXPECTED_VIDEO_MODELS) {
      const doc = getAsyncModelDoc(modelId)!
      expect(doc, `missing video doc ${modelId}`).toBeDefined()

      expect(doc.protocolNote.zh).toContain('网关不主动中断正在生成的视频任务')
      expect(doc.protocolNote.zh).toContain('不会提前判定超时')
      expect(doc.protocolNote.zh).toContain('100% 全额退还预扣额度')
      expect(doc.protocolNote.en).toContain('never proactively aborts or prematurely times out in-flight video tasks')
      expect(doc.protocolNote.en).toContain('100% automatic refund')

      const timeoutSpec = doc.specs.find((s) => s.label.zh === '任务超时与轮询策略')
      expect(timeoutSpec, `${modelId} missing timeout spec row`).toBeDefined()
      expect(timeoutSpec?.value.zh).toContain('不会提前判定超时')
      expect(timeoutSpec?.value.zh).toContain('2 小时')
      expect(timeoutSpec?.value.zh).toContain('持续轮询直至终态')
      expect(timeoutSpec?.value.en).toContain('never proactively aborts or prematurely times out')
      expect(timeoutSpec?.value.en).toContain('2 hours')

      const mdZh = generateModelDocMarkdown(doc, { baseUrl, locale: 'zh' })
      expect(mdZh).toContain('网关不主动中断正在生成的视频任务')
      expect(mdZh).toContain('不会提前判定超时')
      expect(mdZh).toContain('100% 全额退还预扣额度')
      expect(mdZh).toContain('2 小时')
      expect(mdZh).toContain('持续轮询直至终态')

      const mdEn = generateModelDocMarkdown(doc, { baseUrl, locale: 'en' })
      expect(mdEn).toContain('never proactively aborts or prematurely times out in-flight video tasks')
      expect(mdEn).toContain('100% automatic refund')
      expect(mdEn).toContain('2 hours')
      expect(mdEn).toContain('poll continuously until terminal status')
    }

    // Non-video async docs should NOT inherit the video-specific no-premature-timeout notice
    for (const nonVideoId of ['seedream-5.5', 'muse-image-2.0', 'seed-audio-1.5']) {
      const mdZh = generateModelDocMarkdown(getAsyncModelDoc(nonVideoId)!, { baseUrl, locale: 'zh' })
      expect(mdZh).not.toContain('网关不主动中断正在生成的视频任务')
    }
  })

  it('captures Muse Image 2.0 unified async image protocol, 7 ratios, 20 ref images, n=1~4, per-image pricing, and zero oairegbox leakage', () => {
    const doc = getAsyncModelDoc('muse-image-2.0')!
    expect(doc).toBeDefined()
    expect(doc.displayName).toBe('Muse Image 2.0')
    expect(doc.mediaType).toBe('image')
    expect(doc.platform).toBe('async_image')
    expect(doc.billingRule).toBe('image_per_image')
    expect(doc.supportsIdempotency).toBe(true)
    expect(doc.supportsLayerDecomposition).toBe(false)
    expect(doc.assetLimits.maxImages).toBe(20)
    expect(doc.ratios).toEqual(['1:1', '16:9', '9:16', '4:3', '3:4', '3:2', '2:3'])

    const paths = doc.endpoints.map((e) => e.path)
    expect(paths).toEqual(['/v1/images/tasks', '/v1/images/tasks/{task_id}', '/v1/images/{task_id}/content'])
    const submitEp = doc.endpoints.find((e) => e.path === '/v1/images/tasks')
    expect(submitEp?.compatPaths).toEqual(['/v1/images/generations', '/v1/images/edits'])
    const queryEp = doc.endpoints.find((e) => e.path === '/v1/images/tasks/{task_id}')
    expect(queryEp?.compatPaths).toContain('/v1/tasks/{task_id}')

    const paramNames = doc.requestParams.map((p) => p.name)
    expect(paramNames).toEqual(
      expect.arrayContaining([
        'model',
        'prompt',
        'aspect_ratio',
        'reference_images',
        'n',
        'output_format',
        'negative_prompt',
        'seed',
        'callback_url',
      ])
    )
    expect(doc.layerMetadataFields).toBeUndefined()

    const queryJson = JSON.parse(doc.queryResponseExample)
    expect(queryJson.model).toBe('muse-image-2.0')
    expect('usage' in queryJson).toBe(false)

    const baseUrl = 'https://gw.example.com'

    const liveGroups: LiveModelGroupPrice[] = [
      {
        groupId: 35,
        groupName: 'Muse 图片专线',
        platform: 'async_image',
        rateMultiplier: 1.0,
        effectiveRate: 1.0,
        pricingConfigured: true,
        mediaType: 'image',
        asyncPricing: {
          image: {
            default_price: 0.03,
            reference_image_price: 0,
          },
        },
      },
    ]

    const mdZh = generateModelDocMarkdown(doc, { baseUrl, liveGroupPrices: liveGroups, locale: 'zh' })
    expect(mdZh).toContain('Muse Image 2.0 (`muse-image-2.0`)')
    expect(mdZh).toContain('| 按张单价（每张成图） | ¥0.03 |')
    expect(mdZh).toContain('| 输入参考图（每张） | 免费（¥0.00） |')
    expect(mdZh).not.toContain('1K / 1.5K 输出档位')
    expect(mdZh).not.toContain('2K 输出档位')
    expect(mdZh).not.toContain('图层拆解（每层/张）')
    expect(mdZh).toContain('output_format')
    expect(mdZh).toContain('negative_prompt')
    expect(mdZh).toContain('seed')
    expect(mdZh).toContain('20')
    expect(mdZh.toLowerCase()).not.toContain('oairegbox')

    const mdEn = generateModelDocMarkdown(doc, { baseUrl, liveGroupPrices: liveGroups, locale: 'en' })
    expect(mdEn).toContain('| Per-Image Output Price (per image) | ¥0.03 |')
    expect(mdEn).toContain('| Reference Image (per input image) | Free (¥0.00) |')
    expect(mdEn).not.toContain('1K / 1.5K Output Tier')
    expect(mdEn.toLowerCase()).not.toContain('oairegbox')
  })

  it('captures Seedream 5.5 exact /v1/images/{task_id}/content path, HTTP 202, no usage field, Idempotency-Key, and layer decomposition', () => {
    const doc = getAsyncModelDoc('seedream-5.5')!
    expect(doc.mediaType).toBe('image')
    expect(doc.supportsIdempotency).toBe(true)
    expect(doc.supportsLayerDecomposition).toBe(true)
    expect(doc.assetLimits.maxImages).toBe(14)
    expect(doc.endpoints.map((e) => e.path)).toContain('/v1/images/tasks')
    expect(doc.endpoints.map((e) => e.path)).toContain('/v1/images/{task_id}/content')
    expect(doc.endpoints.map((e) => e.path)).not.toContain('/v1/images/tasks/{task_id}/content')
    expect(doc.requestParams.map((p) => p.name)).toContain('callback_url')

    // Query response must NOT fabricate a usage object and must include created_at / completed_at
    const queryJson = JSON.parse(doc.queryResponseExample)
    expect('usage' in queryJson).toBe(false)
    expect(queryJson.created_at).toBeTypeOf('number')
    expect(queryJson.completed_at).toBeTypeOf('number')
    expect(doc.layerMetadataFields?.map((f) => f.field)).toContain('images[].layer.z_index')
    expect(doc.layerMetadataFields?.map((f) => f.field)).toContain('images[].layer.bounding_box.normalized')

    const md = generateModelDocMarkdown(doc, { baseUrl: 'https://api.test.local' })
    expect(md).toContain('HTTP 202 Accepted')
    expect(md).toContain('https://api.test.local/v1/images/{task_id}/content')
    expect(md).toContain('不返回 usage')
    expect(md).toContain('Idempotency-Key')
    expect(md).toContain('GET /v1/tasks/{task_id}')
    expect(md).toContain('参考素材公网 URL 接入要求')
    expect(md).not.toContain('form_fields')
    expect(md).toContain('provider_options')
    expect(md).toContain('layer_max_count')
  })

  it('captures Seed Audio 1.5 exact 8 request fields, {code, data} envelope, data.created, and no public voices GET API', () => {
    const doc = getAsyncModelDoc('seed-audio-1.5')!
    expect(doc.mediaType).toBe('audio')
    expect(doc.supportsIdempotency).toBe(true)
    expect(doc.requestParams.map((p) => p.name)).toEqual([
      'model',
      'scenario',
      'prompt',
      'voice_id',
      'image_urls',
      'audio_urls',
      'video_urls',
      'callback_url',
    ])

    const submitJson = JSON.parse(doc.submitResponseExample)
    expect(submitJson.code).toBe(200)
    expect(submitJson.data[0].status).toBe('submitted')
    expect(submitJson.data[0].task_id).toBeTruthy()

    const queryJson = JSON.parse(doc.queryResponseExample)
    expect(queryJson.code).toBe(200)
    expect(queryJson.data.created).toBeTypeOf('number')
    expect('created_at' in queryJson.data).toBe(false)
    expect(queryJson.data.usage.billing_seconds).toBe(14)

    const mdZh = generateModelDocMarkdown(doc, { baseUrl: 'https://gw.sub2api.dev', locale: 'zh' })
    expect(mdZh).toContain('data.created')
    expect(mdZh).toContain('暂未提供公开的音色列表 GET API')
    expect(mdZh).toContain('确切 8 个')
    expect(mdZh).toContain('405 task_cancel_not_supported')
    expect(mdZh).toContain('参考素材公网 URL 接入要求')
    expect(mdZh).not.toContain('form_fields')
    expect(mdZh).toContain('143')
    expect(mdZh).toContain('6954271730848240136')
  })

  it('provides complete OpenAI gpt-image sync documentation with live pricing, keepalive/disconnect notices, and .md export', () => {
    const doc = getAsyncModelDoc('gpt-image')!
    expect(doc).toBeDefined()
    expect(doc.mediaType).toBe('sync_image')
    expect(doc.isSync).toBe(true)
    expect(doc.platform).toBe('openai')
    expect(doc.modelFamily).toEqual([...GPT_IMAGE_MODEL_FAMILY])
    expect(doc.endpoints.map((e) => `${e.method} ${e.path}`)).toEqual([
      'POST /v1/images/generations',
      'POST /v1/images/edits',
      'GET /v1/models',
    ])

    const liveGroups: LiveModelGroupPrice[] = [
      {
        groupId: 99,
        groupName: 'OpenAI 生图分组',
        platform: 'openai',
        rateMultiplier: 1.0,
        effectiveRate: 1.0,
        imageRateIndependent: true,
        imageRateMultiplier: 0.8,
        pricingConfigured: true,
        mediaType: 'sync_image',
        syncImageModels: [
          {
            modelName: 'gpt-image-2.6-sunburst',
            billingMode: 'image',
            effectiveRate: 0.8,
            usesIndependentImageRate: true,
            tiers: [
              { label: '1K', price: 0.2 },
              { label: '2K', price: 0.3 },
              { label: '4K', price: 0.5 },
            ],
          },
          {
            modelName: 'gpt-image-2',
            billingMode: 'token',
            effectiveRate: 1.0,
            usesIndependentImageRate: false,
            inputPrice: 0.000005,
            imageOutputPrice: 0.00004,
          },
        ],
      },
    ]

    const mdZh = generateModelDocMarkdown(doc, {
      baseUrl: 'https://gw.sub2api.dev',
      liveGroupPrices: liveGroups,
      locale: 'zh',
    })
    expect(mdZh).toContain('https://gw.sub2api.dev/v1/images/generations')
    expect(mdZh).toContain('https://gw.sub2api.dev/v1/images/edits')
    expect(mdZh).toContain('gpt-image-2.6-sunburst')
    expect(mdZh).toContain('gpt-image-2')
    expect(mdZh).toContain('file_id')
    expect(mdZh).toContain('X-Codex-Image-Turn-Id')
    expect(mdZh).toContain('image_generation.partial_image')
    expect(mdZh).toContain('OpenAI 生图分组')
    expect(mdZh).toContain('¥0.16/张') // 0.2 * 0.8
    expect(mdZh).toContain('¥0.40/张') // 0.5 * 0.8
    expect(mdZh).toContain('¥40.00/1M') // 0.00004 * 1M
    // Sync doc should NOT embed async OSS presign workflow
    expect(mdZh).not.toContain('/v1/media/upload-presign')

    const mdEn = generateModelDocMarkdown(doc, {
      baseUrl: 'https://gw.sub2api.dev',
      liveGroupPrices: liveGroups,
      locale: 'en',
    })
    expect(mdEn).toContain('Non-Streaming Whitespace Keepalive')
    expect(mdEn).toContain('Client Disconnect Does NOT Cancel Upstream Generation or Billing')
    expect(mdEn).toContain('¥0.16/img')
  })

  it('generates complete Markdown with baseUrl, public reference URL guidelines, unified /v1/tasks/{task_id} envelopes, and live pricing', () => {
    expect(UNIFIED_TASK_ENVELOPE_ROWS).toHaveLength(3)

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
    expect(videoMd).toContain('参考素材公网 URL 接入要求')
    expect(videoMd).toContain('HTTP/HTTPS')
    expect(videoMd).not.toContain('/v1/media/upload-presign')
    expect(videoMd).not.toContain('form_fields')
    expect(videoMd).not.toContain('Allowed Origins')
    expect(videoMd).toContain('GET /v1/tasks/{task_id}')
    expect(videoMd).toContain('405 task_cancel_not_supported')
    expect(videoMd).toContain('VIP视频组')
    expect(videoMd).toContain('¥0.08') // 0.1 * 0.8
    expect(videoMd).toContain('¥0.16') // 0.2 * 0.8
    expect(videoMd).toContain('¥1.60') // 2.0 * 0.8
    expect(videoMd).toContain('```bash')
    expect(videoMd).toContain('```python')
    expect(videoMd).toContain('```typescript')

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

  it('never exposes internal account counts, cloud credentials, delivery config keys, or internal upstream aliases in any exported Markdown', () => {
    const forbidden = [
      '可用账号',
      'Active Accounts',
      'account_count',
      '阿里云',
      'Alibaba Cloud',
      'STS',
      'RoleARN',
      '跟随全局',
      'delivery_mode',
      'oss_mirror',
      'passthrough',
      'sdj-',
      'mai-token',
      'oairegbox',
      'Oairegbox',
      '即梦',
      'upload-presign',
      'uploads/presign',
      '直传',
    ]
    const forbiddenCaseInsensitive = [
      'newtoken',
      'maitoken',
      'mai-token',
      'oairegbox',
      'upstream_adapter',
      'presign',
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
        const lowerMd = md.toLowerCase()
        for (const token of forbiddenCaseInsensitive) {
          expect(lowerMd, `${doc.id} (${locale}) leaked "${token}"`).not.toContain(token)
        }
      }
    }

    // Also enforce red-line check on i18n bundles
    const serializedI18n = `${JSON.stringify(zhApiDocs)}\n${JSON.stringify(enApiDocs)}`.toLowerCase()
    for (const token of forbiddenCaseInsensitive) {
      expect(serializedI18n, `i18n leaked "${token}"`).not.toContain(token)
    }
  })

  it('extracts live group pricing safely for async models and OpenAI sync gpt-image models from Model Plaza responses', () => {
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
        {
          id: 9,
          name: 'OpenAI 官转分组',
          platform: 'openai',
          rate_multiplier: 1.0,
          user_rate_multiplier: 0.9,
          image_rate_independent: true,
          image_rate_multiplier: 0.5,
          is_exclusive: true,
          models: [
            {
              name: 'gpt-image-2.6-sunburst',
              platform: 'openai',
              account_count: 5,
              pricing: {
                billing_mode: 'image',
                per_request_price: null,
                intervals: [
                  { min_tokens: 0, max_tokens: null, tier_label: '1K', per_request_price: 0.2 },
                  { min_tokens: 0, max_tokens: null, tier_label: '2K', per_request_price: 0.3 },
                ],
              },
            },
            {
              name: 'gpt-image-2',
              platform: 'openai',
              pricing: {
                billing_mode: 'token',
                input_price: 0.000005,
                image_output_price: 0.00004,
                intervals: [],
              },
            },
            {
              name: 'gpt-5',
              platform: 'openai',
              pricing: { billing_mode: 'token', input_price: 0.00001, output_price: 0.00003, intervals: [] },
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

    expect(extracted['gpt-image']).toHaveLength(1)
    const syncGroup = extracted['gpt-image'][0]
    expect(syncGroup.groupName).toBe('OpenAI 官转分组')
    expect(syncGroup.isExclusive).toBe(true)
    expect(syncGroup.pricingConfigured).toBe(true)
    expect(syncGroup.syncImageModels).toHaveLength(2)
    const sunburst = syncGroup.syncImageModels?.find((m) => m.modelName === 'gpt-image-2.6-sunburst')
    expect(sunburst?.usesIndependentImageRate).toBe(true)
    expect(sunburst?.effectiveRate).toBe(0.5)
    expect(sunburst?.tiers).toEqual([
      { label: '1K', price: 0.2 },
      { label: '2K', price: 0.3 },
    ])
    const gptImg2 = syncGroup.syncImageModels?.find((m) => m.modelName === 'gpt-image-2')
    expect(gptImg2?.usesIndependentImageRate).toBe(false)
    expect(gptImg2?.effectiveRate).toBe(0.9)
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

    const doc = getAsyncModelDoc('gpt-image')!
    const result = downloadModelDocMarkdown(doc, { baseUrl: 'https://demo.example.com' })

    expect(result.filename).toBe('gpt-image-api-doc.md')
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    const blobArg = createObjectURL.mock.calls[0][0] as Blob
    expect(blobArg).toBeInstanceOf(Blob)
    expect(blobArg.type).toBe('text/markdown;charset=utf-8')
    expect(createdLinks).toHaveLength(1)
    expect(createdLinks[0].download).toBe('gpt-image-api-doc.md')
    expect(createdLinks[0].href).toBe('blob:mock-doc-url')
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-doc-url')
  })

  it('keeps zh and en apiDocs i18n schemas 100% aligned, compilable, and covering all ApiDocsView keys', () => {
    const zhKeys = flattenKeys(zhApiDocs).sort()
    const enKeys = flattenKeys(enApiDocs).sort()
    expect(zhKeys).toEqual(enKeys)
    expect(zhKeys.length).toBeGreaterThan(50)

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

  it('documents per-token billing & usage.total_tokens across all 7 Seedance docs and renders per-token live pricing in ZH/EN Markdown without exposing upstream adapters', () => {
    const seedanceModels = [
      ['seedance-2.0', 'doubao-seedance-2-0-260128'],
      ['seedance-2.0-fast', 'doubao-seedance-2-0-fast-260128'],
      ['seedance-2.0-mini', 'doubao-seedance-2-0-mini-260615'],
      ['seedance-2.5', 'doubao-seedance-2-5-260628'],
      ['seedance-2.5-flash', 'doubao-seedance-2-5-flash-261115'],
      ['seedance-2.6', 'doubao-seedance-2-6-261215'],
      ['seedance-2.6-flash', 'doubao-seedance-2-6-flash-261215'],
    ] as const

    // 统一响应包络说明包含 total_tokens? / completion_tokens?
    const videoEnvelope = UNIFIED_TASK_ENVELOPE_ROWS[0]
    expect(videoEnvelope.usageNote.zh).toContain('total_tokens?')
    expect(videoEnvelope.usageNote.zh).toContain('completion_tokens?')
    expect(videoEnvelope.usageNote.en).toContain('total_tokens?')
    expect(videoEnvelope.usageNote.en).toContain('completion_tokens?')

    for (const [canonical, officialAlias] of seedanceModels) {
      expect(canonicalizeAsyncModelId(officialAlias)).toBe(canonical)
      const doc = getAsyncModelDoc(officialAlias)
      expect(doc?.id).toBe(canonical)

      const billingTextZh = doc!.billingDetails.map((d) => d.zh).join('\n')
      const billingTextEn = doc!.billingDetails.map((d) => d.en).join('\n')
      expect(billingTextZh).toContain('usage.total_tokens')
      expect(billingTextZh).toContain('百万 Token')
      expect(billingTextEn).toContain('usage.total_tokens')
      expect(billingTextEn).toContain('1M Tokens')

      const respNotesZh = (doc!.responseNotes ?? []).map((n) => n.zh).join('\n')
      const respNotesEn = (doc!.responseNotes ?? []).map((n) => n.en).join('\n')
      expect(respNotesZh).toContain('usage.total_tokens')
      expect(respNotesZh).toContain('usage.completion_tokens')
      expect(respNotesZh).toContain('"per_token"')
      expect(respNotesEn).toContain('total_tokens')
      expect(respNotesEn).toContain('completion_tokens')
      expect(respNotesEn).toContain('"per_token"')
    }

    // 提取模型广场按 Token 定价并验证中英文 Markdown 导出
    const extracted = extractLiveModelGroupPrices({
      groups: [
        {
          id: 55,
          name: 'Seedance Token 分组',
          platform: 'async_video',
          rate_multiplier: 1.0,
          user_rate_multiplier: 0.5,
          models: [
            {
              name: 'seedance-2.5',
              platform: 'async_video',
              media_type: 'video',
              pricing_configured: true,
              resolutions: ['480p', '720p', '1080p', '4k'],
              async_pricing: {
                video: {
                  billing_mode: 'per_token',
                  without_video_input_price_per_million_tokens: 70,
                  with_video_input_price_per_million_tokens: 42,
                  resolution_prices: {
                    '720p': {
                      without_video_input_price_per_million_tokens: 70,
                      with_video_input_price_per_million_tokens: 42,
                    },
                    '4k': {
                      without_video_input_price_per_million_tokens: 31,
                      with_video_input_price_per_million_tokens: 19,
                    },
                  },
                },
              },
            },
          ],
        },
      ],
    })

    const liveGroups: LiveModelGroupPrice[] = extracted['seedance-2.5']
    expect(liveGroups).toHaveLength(1)
    expect(liveGroups[0].asyncPricing?.video?.billing_mode).toBe('per_token')
    expect(liveGroups[0].asyncPricing?.video?.without_video_input_price_per_million_tokens).toBe(70)
    expect(liveGroups[0].asyncPricing?.video?.resolution_prices?.['4k']?.with_video_input_price_per_million_tokens).toBe(19)

    const doc25 = getAsyncModelDoc('seedance-2.5')!
    const mdZh = generateModelDocMarkdown(doc25, {
      baseUrl: 'https://gw.example.com',
      locale: 'zh',
      liveGroupPrices: liveGroups,
    })
    const livePricingSectionZh = mdZh.slice(
      mdZh.indexOf('## 二、当前可用分组与实时价格'),
      mdZh.indexOf('## 三、')
    )
    expect(livePricingSectionZh).toContain('按 Token 计费')
    expect(livePricingSectionZh).toContain('| 分辨率 | 无参考视频（¥ / 百万 Tokens） | 含参考视频（¥ / 百万 Tokens） |')
    expect(livePricingSectionZh).toContain('| `480p` | ¥35.00 / 百万 Tokens | ¥21.00 / 百万 Tokens |')
    expect(livePricingSectionZh).toContain('| `4k` | ¥15.50 / 百万 Tokens | ¥9.50 / 百万 Tokens |')
    expect(livePricingSectionZh).not.toContain('¥/秒')
    expect(mdZh.toLowerCase()).not.toContain('newtoken')
    expect(mdZh.toLowerCase()).not.toContain('maitoken')

    const mdEn = generateModelDocMarkdown(doc25, {
      baseUrl: 'https://gw.example.com',
      locale: 'en',
      liveGroupPrices: liveGroups,
    })
    const livePricingSectionEn = mdEn.slice(
      mdEn.indexOf('## 2. Live Group Availability & Pricing'),
      mdEn.indexOf('## 3.')
    )
    expect(livePricingSectionEn).toContain('Per Token')
    expect(livePricingSectionEn).toContain('| Resolution | Without Ref Video (¥ / 1M Tokens) | With Ref Video (¥ / 1M Tokens) |')
    expect(livePricingSectionEn).toContain('| `720p` | ¥35.00 / 1M Tokens | ¥21.00 / 1M Tokens |')
    expect(livePricingSectionEn).toContain('| `4k` | ¥15.50 / 1M Tokens | ¥9.50 / 1M Tokens |')
    expect(livePricingSectionEn).not.toContain('¥/sec')
    expect(mdEn.toLowerCase()).not.toContain('newtoken')
    expect(mdEn.toLowerCase()).not.toContain('maitoken')
  })

  it('provides complete Seedance Volcengine Official Protocol doc, 7 models, exact endpoints/status/params, smart group filtering, and zero leakage', () => {
    const doc = getAsyncModelDoc('seedance-volcengine-official')!
    expect(doc).toBeDefined()
    expect(doc.mediaType).toBe('volcengine_official')
    expect(doc.platform).toBe('async_video')
    expect(doc.supportsIdempotency).toBe(true)
    expect(doc.exportFilename).toBe('seedance-volcengine-official-api-docs.md')
    expect(doc.modelFamily).toEqual([
      'seedance-2.6-flash',
      'seedance-2.6',
      'seedance-2.5',
      'seedance-2.5-flash',
      'seedance-2.0',
      'seedance-2.0-fast',
      'seedance-2.0-mini',
    ])
    expect(doc.modelFamily).toEqual([...VOLCENGINE_SEEDANCE_MODEL_FAMILY])
    expect(doc.modelFamily).toHaveLength(7)
    // Aliases keep all 7 doubao-seedance-* compatibility IDs plus search keywords
    for (const aliasToken of [...VOLCENGINE_SEEDANCE_OFFICIAL_IDS, 'volcengine', 'ark', '官转', '火山']) {
      expect(doc.aliases, `missing alias "${aliasToken}"`).toContain(aliasToken)
    }

    // 7 Seedance canonical <-> official model mappings
    expect(doc.modelMappingTable?.map((r) => [r.canonicalModelId, r.officialModelId])).toEqual([
      ['seedance-2.6-flash', 'doubao-seedance-2-6-flash-261215'],
      ['seedance-2.6', 'doubao-seedance-2-6-261215'],
      ['seedance-2.5', 'doubao-seedance-2-5-260628'],
      ['seedance-2.5-flash', 'doubao-seedance-2-5-flash-261115'],
      ['seedance-2.0', 'doubao-seedance-2-0-260128'],
      ['seedance-2.0-fast', 'doubao-seedance-2-0-fast-260128'],
      ['seedance-2.0-mini', 'doubao-seedance-2-0-mini-260615'],
    ])
    expect(
      doc.modelMappingTable?.find((r) => r.canonicalModelId === 'seedance-2.6-flash')?.resolutions
    ).toBe('480p / 720p / 1080p')

    // Exact 5 endpoints (no upload-presign)
    expect(doc.endpoints.map((ep) => `${ep.method} ${ep.path}`)).toEqual([
      'POST /api/v3/contents/generations/tasks',
      'GET /api/v3/contents/generations/tasks/{task_id}',
      'GET /api/v3/contents/generations/tasks',
      'DELETE /api/v3/contents/generations/tasks/{task_id}',
      'GET /v1/videos/{task_id}/content',
    ])
    const createEp = doc.endpoints.find((ep) => ep.method === 'POST' && ep.path === '/api/v3/contents/generations/tasks')
    expect(createEp?.compatPaths).toEqual(['/v3/contents/generations/tasks', '/v1/contents/generations/tasks'])

    // Exact status machine: queued / running / succeeded / failed (never processing)
    expect(doc.statusMachine.map((s) => s.status)).toEqual(['queued', 'running', 'succeeded', 'failed'])

    // Full request parameter coverage
    expect(doc.requestParams.map((p) => p.name)).toEqual(
      expect.arrayContaining([
        'model',
        'content',
        'resolution',
        'duration',
        'ratio',
        'draft',
        'omni_reference_task_type',
        'generate_audio',
        'watermark',
        'seed',
        'return_last_frame',
        'output_format',
        'priority',
        'execution_expires_after',
        'tools',
        'safety_identifier',
      ])
    )

    // 4 complete cURL / Python / TypeScript scenarios using standard model IDs (seedance-2.6 / seedance-2.5)
    expect(doc.scenarios).toHaveLength(4)
    const baseUrl = 'https://gw.volc.example.com'
    for (const sc of doc.scenarios) {
      const curl = sc.buildCurl(baseUrl)
      const py = sc.buildPython(baseUrl)
      const ts = sc.buildTypeScript?.(baseUrl) ?? ''
      expect(curl).toContain(baseUrl)
      expect(py).toContain(baseUrl)
      expect(ts).toContain(baseUrl)
      // Request payloads use canonical seedance-* IDs, never doubao-seedance-* as the payload "model"
      expect(curl).not.toMatch(/\\?"model\\?"\s*:\s*\\?"doubao-seedance-/)
      expect(py).not.toMatch(/"model"\s*:\s*"doubao-seedance-/)
      expect(ts).not.toMatch(/model:\s*'doubao-seedance-/)
    }

    const t2vScenario = doc.scenarios.find((s) => s.id === 'volc-t2v')!
    expect(t2vScenario.buildCurl(baseUrl)).toContain('"model": "seedance-2.6"')
    expect(t2vScenario.buildPython(baseUrl)).toContain('"model": "seedance-2.6"')
    expect(t2vScenario.buildTypeScript!(baseUrl)).toContain("model: 'seedance-2.6'")

    const multimodalScenario = doc.scenarios.find((s) => s.id === 'volc-multimodal')!
    expect(multimodalScenario.buildCurl(baseUrl)).toContain('"model": "seedance-2.6"')
    expect(multimodalScenario.buildCurl(baseUrl)).toContain('https://cdn.example.com/refs/character.png')
    expect(multimodalScenario.buildCurl(baseUrl)).toContain('asset://')
    expect(multimodalScenario.buildPython(baseUrl)).toContain('"model": "seedance-2.6"')
    expect(multimodalScenario.buildPython(baseUrl)).toContain('https://cdn.example.com/refs/character.png')
    expect(multimodalScenario.buildTypeScript!(baseUrl)).toContain("model: 'seedance-2.6'")
    expect(multimodalScenario.buildTypeScript!(baseUrl)).toContain('https://cdn.example.com/refs/character.png')

    const draftScenario = doc.scenarios.find((s) => s.id === 'volc-draft-upgrade')!
    expect(draftScenario.buildCurl(baseUrl)).toContain('"model": "seedance-2.5"')
    expect(draftScenario.buildCurl(baseUrl)).toContain('\\"model\\": \\"seedance-2.5\\"')
    expect(draftScenario.buildPython(baseUrl)).toContain('"model": "seedance-2.5"')
    expect(draftScenario.buildTypeScript!(baseUrl)).toContain("model: 'seedance-2.5'")

    const listScenario = doc.scenarios.find((s) => s.id === 'volc-poll-and-list')!
    expect(listScenario.buildCurl(baseUrl)).toContain('filter[Model]=seedance-2.6')
    expect(listScenario.buildPython(baseUrl)).toContain('"filter[Model]": "seedance-2.6"')
    expect(listScenario.buildTypeScript!(baseUrl)).toContain("'filter[Model]': 'seedance-2.6'")

    // Real JSON response structures
    const submitJson = JSON.parse(doc.submitResponseExample)
    expect(submitJson).toMatchObject({ model: 'seedance-2.6', status: 'queued', progress: 0 })
    const queryJson = JSON.parse(doc.queryResponseExample)
    expect(queryJson.object).toBe('video')
    expect(queryJson.status).toBe('succeeded')
    expect(queryJson.content.video_url).toBeTruthy()
    expect(queryJson.content.last_frame_url).toBeTruthy()
    expect(queryJson.usage.total_tokens).toBeTypeOf('number')
    expect(queryJson.usage.billing_rule).toBe('per_token')
    const listJson = JSON.parse(doc.extraResponseExamples![0].json)
    expect(Array.isArray(listJson.items)).toBe(true)
    expect(listJson.total).toBe(1)
    expect(listJson.page_num).toBe(1)
    expect(listJson.page_size).toBe(10)

    // Smart Model Plaza extraction: prioritizes 官转 / official / per_token groups over regular per-second groups
    const preferredExtracted = extractLiveModelGroupPrices({
      groups: [
        {
          id: 101,
          name: '普通按秒视频组',
          platform: 'async_video',
          rate_multiplier: 1.0,
          models: [
            {
              name: 'seedance-2.6',
              platform: 'async_video',
              pricing_configured: true,
              resolutions: ['720p', '1080p'],
              async_pricing: {
                video: {
                  billing_mode: 'per_second',
                  resolution_prices: {
                    '720p': { without_video_input_price_per_sec: 0.2, with_video_input_price_per_sec: 0.3 },
                  },
                },
              },
            },
          ],
        },
        {
          id: 102,
          name: 'Seedance-官转',
          platform: 'async_video',
          rate_multiplier: 1.0,
          user_rate_multiplier: 0.8,
          models: [
            {
              name: 'doubao-seedance-2-6-261215',
              platform: 'async_video',
              account_count: 9,
              pricing_configured: true,
              resolutions: ['720p', '1080p', '4k'],
              async_pricing: {
                video: {
                  billing_mode: 'per_token',
                  resolution_prices: {
                    '720p': {
                      without_video_input_price_per_million_tokens: 70,
                      with_video_input_price_per_million_tokens: 42,
                    },
                    '1080p': {
                      without_video_input_price_per_million_tokens: 77,
                      with_video_input_price_per_million_tokens: 46,
                    },
                  },
                },
              },
            },
            {
              name: 'seedance-2.5',
              platform: 'async_video',
              pricing_configured: true,
              resolutions: ['480p', '720p'],
              async_pricing: {
                video: {
                  billing_mode: 'per_token',
                  without_video_input_price_per_million_tokens: 50,
                  with_video_input_price_per_million_tokens: 30,
                },
              },
            },
          ],
        },
      ],
    })
    const officialLiveGroups = preferredExtracted['seedance-volcengine-official']
    expect(officialLiveGroups).toHaveLength(1)
    expect(officialLiveGroups[0].groupName).toBe('Seedance-官转')
    expect(officialLiveGroups[0].isVolcengineFallbackGroup).toBe(false)
    expect(officialLiveGroups[0].volcengineModels?.map((m) => m.canonicalModelId)).toEqual([
      'seedance-2.6',
      'seedance-2.5',
    ])

    // Fallback when no 官转/official/per_token group exists
    const fallbackExtracted = extractLiveModelGroupPrices({
      groups: [
        {
          id: 201,
          name: '普通视频组',
          platform: 'async_video',
          rate_multiplier: 1.0,
          models: [
            {
              name: 'seedance-2.0',
              platform: 'async_video',
              pricing_configured: true,
              resolutions: ['480p', '720p'],
              async_pricing: {
                video: {
                  billing_mode: 'per_second',
                  resolution_prices: {
                    '720p': { without_video_input_price_per_sec: 0.15, with_video_input_price_per_sec: 0.2 },
                  },
                },
              },
            },
          ],
        },
      ],
    })
    expect(fallbackExtracted['seedance-volcengine-official']).toHaveLength(1)
    expect(fallbackExtracted['seedance-volcengine-official'][0].isVolcengineFallbackGroup).toBe(true)

    // Markdown export (zh & en)
    const mdZh = generateModelDocMarkdown(doc, {
      baseUrl,
      liveGroupPrices: officialLiveGroups,
      locale: 'zh',
    })
    expect(mdZh).toContain('Seedance-官转')
    expect(mdZh).toContain('双协议')
    expect(mdZh).toContain('/v1/videos')
    expect(mdZh).toContain('/api/v3/contents/generations/tasks')
    expect(mdZh).toContain('GET https://gw.volc.example.com/api/v3/contents/generations/tasks`')
    expect(mdZh).toContain('protocol_not_supported')
    expect(mdZh).toContain('task_cancel_not_supported')
    expect(mdZh).toContain('running')
    expect(mdZh).toContain('succeeded')
    expect(mdZh).not.toContain('| `processing` |')
    expect(mdZh).toContain('asset://')
    expect(mdZh).toContain('¥56.00 / 百万 Tokens') // 70 * 0.8
    expect(mdZh).toContain('¥33.60 / 百万 Tokens') // 42 * 0.8
    expect(mdZh).toContain('覆盖标准模型 ID（7 款）')
    expect(mdZh).toContain('| 标准模型 ID（推荐） | 兼容火山官方 ID（别名） |')
    expect(mdZh).toContain('| `seedance-2.6-flash` | `doubao-seedance-2-6-flash-261215` | 480p / 720p / 1080p |')
    expect(mdZh).toContain('| `seedance-2.6` | `doubao-seedance-2-6-261215` |')
    expect(mdZh).toContain('| `seedance-2.6`<br>（兼容 `doubao-seedance-2-6-261215`） |')
    for (const stdId of VOLCENGINE_SEEDANCE_MODEL_FAMILY) {
      expect(mdZh).toContain(stdId)
    }
    for (const officialId of VOLCENGINE_SEEDANCE_OFFICIAL_IDS) {
      expect(mdZh).toContain(officialId)
    }

    const mdEn = generateModelDocMarkdown(doc, {
      baseUrl,
      liveGroupPrices: officialLiveGroups,
      locale: 'en',
    })
    expect(mdEn).toContain('Seedance-官转')
    expect(mdEn).toContain('Dual-Protocol')
    expect(mdEn).toContain('protocol_not_supported')
    expect(mdEn).toContain('¥56.00 / 1M Tokens')
    expect(mdEn).toContain('Standard Model IDs (7)')
    expect(mdEn).toContain('| Standard Model ID (Recommended) | Compatible Volcengine Official ID (Alias) |')
    expect(mdEn).toContain('| `seedance-2.6-flash` | `doubao-seedance-2-6-flash-261215` | 480p / 720p / 1080p |')
    expect(mdEn).toContain('| `seedance-2.6` | `doubao-seedance-2-6-261215` |')
    expect(mdEn).toContain('| `seedance-2.6`<br>(compatible `doubao-seedance-2-6-261215`) |')
    for (const officialId of VOLCENGINE_SEEDANCE_OFFICIAL_IDS) {
      expect(mdEn).toContain(officialId)
    }
    for (const token of ['newtoken', 'maitoken', 'mai-token', 'oairegbox', 'upstream_adapter', '阿里云']) {
      expect(mdZh.toLowerCase()).not.toContain(token)
      expect(mdEn.toLowerCase()).not.toContain(token)
    }

    // Download filename uses seedance-volcengine-official-api-docs.md
    const createObjectURL = vi.fn().mockReturnValue('blob:volc-doc-url')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true, writable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true, writable: true })
    const clickSpy = vi.fn()
    const origCreateElement = document.createElement.bind(document)
    vi.spyOn(document, 'createElement').mockImplementation(((tagName: string) => {
      const el = origCreateElement(tagName)
      if (tagName.toLowerCase() === 'a') el.click = clickSpy
      return el
    }) as typeof document.createElement)
    const dl = downloadModelDocMarkdown(doc, { baseUrl, liveGroupPrices: officialLiveGroups, locale: 'zh' })
    expect(dl.filename).toBe('seedance-volcengine-official-api-docs.md')
    expect(clickSpy).toHaveBeenCalledTimes(1)
  })
})

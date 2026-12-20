import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, reactive } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createI18n } from 'vue-i18n'
import ApiDocsView from '../ApiDocsView.vue'
import zhApiDocs from '@/i18n/locales/zh/apiDocs'
import enApiDocs from '@/i18n/locales/en/apiDocs'
import {
  ASYNC_MODEL_IDS,
  VOLCENGINE_SEEDANCE_MODEL_FAMILY,
  VOLCENGINE_SEEDANCE_OFFICIAL_IDS,
} from '@/data/asyncModelDocs'

const mocks = vi.hoisted(() => ({
  getModelPlaza: vi.fn(),
  copyToClipboard: vi.fn().mockResolvedValue(true),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  fetchPublicSettings: vi.fn(),
}))

const mockAppStoreState = reactive<{
  cachedPublicSettings: { api_base_url?: string } | null
  apiBaseUrl: string
}>({
  cachedPublicSettings: { api_base_url: 'https://api.system.example.com/' },
  apiBaseUrl: 'https://api.system.example.com/',
})

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: mocks.getModelPlaza,
  modelPlazaAPI: { getModelPlaza: mocks.getModelPlaza },
  default: { getModelPlaza: mocks.getModelPlaza },
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: mocks.copyToClipboard,
  }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    get cachedPublicSettings() {
      return mockAppStoreState.cachedPublicSettings
    },
    get apiBaseUrl() {
      return mockAppStoreState.apiBaseUrl
    },
    fetchPublicSettings: mocks.fetchPublicSettings,
    showSuccess: mocks.showSuccess,
    showError: mocks.showError,
  }),
}))

const AppLayoutStub = defineComponent({
  setup(_, { slots }) {
    return () => h('div', { class: 'app-layout-stub' }, slots.default?.())
  },
})

const IconStub = defineComponent({
  props: {
    name: { type: String, default: '' },
    size: { type: String, default: 'md' },
  },
  setup(props) {
    return () => h('span', { class: `icon-stub icon-${props.name}` })
  },
})

function buildSamplePlazaResponse() {
  return {
    description: '',
    groups: [
      {
        id: 11,
        name: '官方异步视频组',
        description: '高速视频专线',
        platform: 'async_video',
        subscription_type: 'standard',
        rate_multiplier: 1.0,
        user_rate_multiplier: 0.9,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1.0,
        is_exclusive: false,
        image_rate_independent: false,
        image_rate_multiplier: 1.0,
        video_rate_independent: false,
        video_rate_multiplier: 1.0,
        long_context_pricing_enabled: false,
        models: [
          {
            name: 'seedance-2.6',
            platform: 'async_video',
            pricing: null,
            official_pricing: null,
            media_type: 'video',
            has_doc: true,
            pricing_configured: true,
            resolutions: ['720p', '1080p', '4k'],
            async_pricing: {
              video: {
                video_input_duration_rule: 'output_only',
                resolution_prices: {
                  '720p': { without_video_input_price_per_sec: 0.2, with_video_input_price_per_sec: 0.3 },
                  '1080p': { without_video_input_price_per_sec: 0.5, with_video_input_price_per_sec: 0.8 },
                  '4k': { without_video_input_price_per_sec: 1.0, with_video_input_price_per_sec: 1.5 },
                },
              },
            },
          },
        ],
      },
      {
        id: 12,
        name: '官方音频组',
        description: '',
        platform: 'async_audio',
        subscription_type: 'standard',
        rate_multiplier: 1.0,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1.0,
        is_exclusive: false,
        image_rate_independent: false,
        image_rate_multiplier: 1.0,
        video_rate_independent: false,
        video_rate_multiplier: 1.0,
        long_context_pricing_enabled: false,
        models: [
          {
            name: 'seed-audio-1.5',
            platform: 'async_audio',
            pricing: null,
            official_pricing: null,
            media_type: 'audio',
            has_doc: true,
            pricing_configured: true,
            async_pricing: {
              audio: {
                without_video_input_price_per_sec: 0.05,
                with_video_input_price_per_sec: 0.08,
              },
            },
          },
        ],
      },
      {
        id: 13,
        name: 'OpenAI 同步生图组',
        description: 'OpenAI gpt-image 官方渠道',
        platform: 'openai',
        subscription_type: 'standard',
        rate_multiplier: 1.0,
        user_rate_multiplier: 1.0,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1.0,
        is_exclusive: false,
        image_rate_independent: true,
        image_rate_multiplier: 0.8,
        video_rate_independent: false,
        video_rate_multiplier: 1.0,
        long_context_pricing_enabled: false,
        models: [
          {
            name: 'gpt-image-2.6-sunburst',
            platform: 'openai',
            pricing: {
              billing_mode: 'image',
              input_price: null,
              output_price: null,
              cache_write_price: null,
              cache_read_price: null,
              image_input_price: null,
              image_output_price: null,
              per_request_price: null,
              intervals: [
                {
                  min_tokens: 0,
                  max_tokens: null,
                  tier_label: '1K',
                  input_price: null,
                  output_price: null,
                  cache_write_price: null,
                  cache_read_price: null,
                  per_request_price: 0.2,
                },
                {
                  min_tokens: 0,
                  max_tokens: null,
                  tier_label: '2K',
                  input_price: null,
                  output_price: null,
                  cache_write_price: null,
                  cache_read_price: null,
                  per_request_price: 0.3,
                },
              ],
            },
            official_pricing: null,
          },
          {
            name: 'gpt-image-2',
            platform: 'openai',
            pricing: {
              billing_mode: 'image',
              input_price: null,
              output_price: null,
              cache_write_price: null,
              cache_read_price: null,
              image_input_price: null,
              image_output_price: null,
              per_request_price: 0.15,
              intervals: [],
            },
            official_pricing: null,
          },
        ],
      },
    ],
  }
}

async function mountApiDocsView(initialPath = '/api-docs') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/api-docs', name: 'ApiDocs', component: ApiDocsView },
      { path: '/api-docs/:model', name: 'ApiDocsModel', component: ApiDocsView },
      { path: '/model-plaza', name: 'ModelPlaza', component: { template: '<div />' } },
    ],
  })

  await router.push(initialPath)
  await router.isReady()

  const i18n = createI18n({
    legacy: false,
    locale: 'zh',
    messages: {
      zh: { ...zhApiDocs },
      en: { ...enApiDocs },
    },
  })

  const wrapper = mount(ApiDocsView, {
    global: {
      plugins: [router, i18n],
      stubs: {
        AppLayout: AppLayoutStub,
        Icon: IconStub,
      },
    },
  })

  await flushPromises()
  return { wrapper, router }
}

describe('ApiDocsView.vue', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockAppStoreState.cachedPublicSettings = { api_base_url: 'https://api.system.example.com/' }
    mockAppStoreState.apiBaseUrl = 'https://api.system.example.com/'
    mocks.fetchPublicSettings.mockResolvedValue({ api_base_url: '' })
    mocks.getModelPlaza.mockResolvedValue(buildSamplePlazaResponse())
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('lists all 15 models (10 async video + 1 volcengine official + 1 audio + 2 image + 1 sync gpt-image) in sidebar and switches docs while syncing route', async () => {
    const { wrapper, router } = await mountApiDocsView('/api-docs')

    expect(wrapper.get('[data-testid="api-docs-total-count"]').text()).toBe('15')
    for (const modelId of ASYNC_MODEL_IDS) {
      expect(wrapper.find(`[data-testid="api-docs-nav-${modelId}"]`).exists()).toBe(true)
    }

    // Enabled badges rendered for models present in Model Plaza
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-seedance-2.6"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-seedance-volcengine-official"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-seed-audio-1.5"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-gpt-image"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-seedream-5.5"]').exists()).toBe(false)

    // Switch to seedance-2.6 and verify live group pricing card
    await wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/api-docs/seedance-2.6')
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seedance-2.6')
    const pricingCard = wrapper.find('[data-testid="api-docs-live-pricing"]').text()
    expect(pricingCard).toContain('官方异步视频组')
    expect(pricingCard).toContain('0.9x')
    expect(pricingCard).toContain('¥0.18') // 0.2 * 0.9
    expect(pricingCard).toContain('¥1.35') // 1.5 * 0.9
    expect(pricingCard).not.toContain('可用账号')
    expect(pricingCard).not.toContain('active accounts')
    expect(wrapper.text()).not.toContain('阿里云')
    expect(wrapper.text()).not.toContain('sdj-')

    // Switch to seedream-5.5 and verify /v1/images/{task_id}/content, no usage note, and Idempotency-Key
    await wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/api-docs/seedream-5.5')
    expect(wrapper.find('[data-testid="api-docs-idempotency-hint"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('layer_max_count')
    expect(wrapper.text()).toContain('/v1/images/{task_id}/content')
    expect(wrapper.text()).toContain('不返回 usage')
    expect(wrapper.find('[data-testid="api-docs-voices-section"]').exists()).toBe(false)
  })

  it('renders integrated OSS direct-upload workflow, PUT/POST form_fields examples, MIME table, CORS rules, and unified /v1/tasks envelope table', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.6')

    const ossSection = wrapper.get('[data-testid="api-docs-oss-workflow"]')
    expect(ossSection.text()).toContain('一体化推荐接入流程')
    expect(ossSection.get('[data-testid="api-docs-oss-code-block"]').text()).toContain('/v1/media/upload-presign')
    expect(ossSection.get('[data-testid="api-docs-oss-code-block"]').text()).toContain('/v1/videos')

    // Switch integrated code to TypeScript / Browser
    await wrapper.get('[data-testid="api-docs-oss-lang-ts"]').trigger('click')
    const tsCode = ossSection.get('[data-testid="api-docs-oss-code-block"]').text()
    expect(tsCode).toContain('uploadReferenceFile')
    expect(tsCode).toContain('file_size: file.size')
    expect(tsCode).toContain('form_fields')

    // Verify presign params table & MIME allowlist & CORS rules
    expect(wrapper.get('[data-testid="api-docs-oss-params-table"]').text()).toContain('52428800')
    expect(wrapper.get('[data-testid="api-docs-oss-params-table"]').text()).toContain('不兼容 size_bytes')
    expect(wrapper.get('[data-testid="api-docs-oss-mime-table"]').text()).toContain('video/quicktime')
    expect(wrapper.get('[data-testid="api-docs-oss-cors-table"]').text()).toContain('Allowed Origins')

    // Switch presign response example from PUT to POST (form_fields)
    expect(wrapper.get('[data-testid="api-docs-oss-resp-block"]').text()).toContain('"method": "PUT"')
    await wrapper.get('[data-testid="api-docs-oss-resp-post"]').trigger('click')
    const postBlock = wrapper.get('[data-testid="api-docs-oss-resp-block"]').text()
    expect(postBlock).toContain('"method": "POST"')
    expect(postBlock).toContain('"form_fields"')

    // Verify unified task query /v1/tasks envelope table & boundaries
    const envelopeTable = wrapper.get('[data-testid="api-docs-unified-envelope-table"]').text()
    expect(envelopeTable).toContain('GET /v1/videos/{task_id}')
    expect(envelopeTable).toContain('GET /v1/images/tasks/{task_id}')
    expect(envelopeTable).toContain('GET /v1/audio/tasks/{task_id}')
    expect(envelopeTable).toContain('data.created')
    expect(wrapper.get('[data-testid="api-docs-gateway-boundaries"]').text()).toContain('405 task_cancel_not_supported')
  })

  it('renders OpenAI gpt-image sync documentation with live CNY group pricing, gateway notices, and .md export', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs/gpt-image-2.6-sunburst')

    expect(wrapper.get('[data-testid="api-docs-model-id"]').text()).toBe('gpt-image')
    expect(wrapper.get('[data-testid="api-docs-model-title"]').text()).toBe('OpenAI GPT Image (gpt-image)')
    // Sync doc hides async OSS upload workflow & unified async task envelope table
    expect(wrapper.find('[data-testid="api-docs-oss-workflow"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-unified-envelope-table"]').exists()).toBe(false)

    // Live Model Plaza pricing for OpenAI gpt-image* in CNY (¥), with independent image rate 0.8x
    const syncTable = wrapper.get('[data-testid="api-docs-sync-image-pricing-table"]')
    expect(syncTable.get('[data-testid="api-docs-sync-model-row-gpt-image-2.6-sunburst"]').text()).toContain('¥0.16/张')
    expect(syncTable.get('[data-testid="api-docs-sync-model-row-gpt-image-2.6-sunburst"]').text()).toContain('¥0.24/张')
    expect(syncTable.get('[data-testid="api-docs-sync-model-row-gpt-image-2"]').text()).toContain('¥0.12/张')
    expect(wrapper.text()).not.toContain('可用账号')

    // Gateway notices (keepalive, disconnect billing, 1K/2K/4K, file_id forbidden)
    const boundaries = wrapper.get('[data-testid="api-docs-gateway-boundaries"]').text()
    expect(boundaries).toContain('X-Codex-Image-Turn-Id')
    expect(boundaries).toContain('file_id')
    expect(boundaries).toContain('900')

    // Copy Markdown includes live sync pricing & endpoints
    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const copiedMd = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(copiedMd).toContain('/v1/images/generations')
    expect(copiedMd).toContain('/v1/images/edits')
    expect(copiedMd).toContain('OpenAI 同步生图组')
    expect(copiedMd).toContain('¥0.16/张')
  })

  it('supports direct route param /api-docs/:model and query ?model=', async () => {
    const byParam = await mountApiDocsView('/api-docs/happywan-prime')
    expect(byParam.wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('happywan-prime')
    expect(byParam.wrapper.find('[data-testid="api-docs-model-title"]').text()).toBe('HappyWan Prime')

    const byQuery = await mountApiDocsView('/api-docs?model=seed-audio-1.5')
    expect(byQuery.wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seed-audio-1.5')
    expect(byQuery.wrapper.find('[data-testid="api-docs-voices-section"]').exists()).toBe(true)
    expect(byQuery.wrapper.find('[data-testid="api-docs-idempotency-hint"]').exists()).toBe(true)

    // Direct route & alias resolution for muse-video-2.0
    const museByParam = await mountApiDocsView('/api-docs/muse-video-2.0')
    expect(museByParam.wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('muse-video-2.0')
    expect(museByParam.wrapper.find('[data-testid="api-docs-model-title"]').text()).toBe('Muse Video 2.0')
    expect(museByParam.wrapper.text()).toContain('全部 10 款异步视频模型')
    expect(museByParam.wrapper.text()).toContain('4～30 秒整数')
    expect(museByParam.wrapper.text()).not.toContain('4~60s')
    expect(museByParam.wrapper.text()).not.toContain('4～60')
    expect(museByParam.wrapper.text()).toContain('网关不主动中断正在生成的视频任务')
    expect(museByParam.wrapper.text()).toContain('传入首尾帧时不传 ratio')
    expect(museByParam.wrapper.text()).toContain('16:9、9:16、1:1、4:3、3:4，以及 adaptive')
    expect(museByParam.wrapper.text()).not.toContain('21:9')

    const museByAlias = await mountApiDocsView('/api-docs/musevideo-2.0')
    expect(museByAlias.wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('muse-video-2.0')
  })

  it('renders muse-video-2.0 live CNY pricing, unified /v1/videos examples, and exports muse-video-2.0-api-doc.md without internal leakage', async () => {
    const resp = buildSamplePlazaResponse()
    resp.groups[0].models.push({
      name: 'muse-video-2.0',
      platform: 'async_video',
      pricing: null,
      official_pricing: null,
      media_type: 'video',
      has_doc: true,
      pricing_configured: true,
      resolutions: ['720p'],
      async_pricing: {
        video: {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 },
          },
        },
      },
    })
    mocks.getModelPlaza.mockResolvedValueOnce(resp)

    const { wrapper } = await mountApiDocsView('/api-docs/muse-video-2.0')

    expect(wrapper.find('[data-testid="api-docs-enabled-badge-muse-video-2.0"]').exists()).toBe(true)
    const pricingText = wrapper.get('[data-testid="api-docs-live-pricing"]').text()
    expect(pricingText).toContain('官方异步视频组')
    expect(pricingText).toContain('720p')
    expect(pricingText).toContain('¥0.063') // 0.07 * 0.9
    expect(pricingText).not.toContain('可用账号')

    const createObjectURL = vi.fn().mockReturnValue('blob:muse-doc-url')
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

    await wrapper.get('[data-testid="api-docs-download-md-btn"]').trigger('click')
    expect(createdLinks).toHaveLength(1)
    expect(createdLinks[0].download).toBe('muse-video-2.0-api-doc.md')
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:muse-doc-url')
    expect(mocks.showSuccess).toHaveBeenCalledWith('已下载 muse-video-2.0-api-doc.md')

    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const copiedMd = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(copiedMd).toContain('Muse Video 2.0 (`muse-video-2.0`)')
    expect(copiedMd).toContain('4～30 秒整数')
    expect(copiedMd).not.toContain('4~60s')
    expect(copiedMd).toContain('网关不主动中断正在生成的视频任务')
    expect(copiedMd).toContain('16:9、9:16、1:1、4:3、3:4，以及 adaptive')
    expect(copiedMd).not.toContain('21:9')
    expect(copiedMd).toContain('/v1/videos')
    expect(copiedMd).toContain('/v1/media/upload-presign')
    expect(copiedMd).toContain('¥0.063')
    expect(copiedMd).not.toContain('可用账号')
  })

  it('uses read-only system api_base_url (stripping trailing slash) in UI and .md export, with no editable Base URL input', async () => {
    const createObjectURL = vi.fn().mockReturnValue('blob:api-doc-download')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true, writable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true, writable: true })

    mockAppStoreState.cachedPublicSettings = { api_base_url: '  https://gateway.prod.example.com///  ' }
    mockAppStoreState.apiBaseUrl = '  https://gateway.prod.example.com///  '

    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.6')

    expect(wrapper.find('[data-testid="api-docs-base-url-input"]').exists()).toBe(false)
    expect(wrapper.find('input#api-docs-base-url').exists()).toBe(false)

    expect(wrapper.get('[data-testid="api-docs-base-url-value"]').text()).toBe(
      'https://gateway.prod.example.com'
    )
    expect(wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain(
      'https://gateway.prod.example.com/v1/videos'
    )

    await wrapper.get('[data-testid="api-docs-copy-base-url"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(
      'https://gateway.prod.example.com',
      'API 端点地址已复制'
    )
    mocks.copyToClipboard.mockClear()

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

    await wrapper.find('[data-testid="api-docs-download-md-btn"]').trigger('click')
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    expect(createdLinks).toHaveLength(1)
    expect(createdLinks[0].download).toBe('seedance-2.6-api-doc.md')
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:api-doc-download')
    expect(mocks.showSuccess).toHaveBeenCalledWith('已下载 seedance-2.6-api-doc.md')

    await wrapper.find('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledTimes(1)
    const copiedMarkdown = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(copiedMarkdown).toContain('https://gateway.prod.example.com/v1/videos')
    expect(copiedMarkdown).toContain('官方异步视频组')
    expect(copiedMarkdown).toContain('form_fields')
    expect(copiedMarkdown).not.toContain('可用账号')
    expect(copiedMarkdown).not.toContain('阿里云')
  })

  it('fetches public settings when uncached and falls back to window.location.origin when api_base_url is empty', async () => {
    mockAppStoreState.cachedPublicSettings = null
    mockAppStoreState.apiBaseUrl = ''
    mocks.fetchPublicSettings.mockResolvedValueOnce({ api_base_url: 'https://fetched.api.example.com/' })

    const first = await mountApiDocsView('/api-docs/seedance-2.6')
    expect(mocks.fetchPublicSettings).toHaveBeenCalledTimes(1)
    expect(first.wrapper.get('[data-testid="api-docs-base-url-value"]').text()).toBe(
      'https://fetched.api.example.com'
    )
    expect(first.wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain(
      'https://fetched.api.example.com/v1/videos'
    )

    mockAppStoreState.cachedPublicSettings = { api_base_url: '   ' }
    mockAppStoreState.apiBaseUrl = ''

    const second = await mountApiDocsView('/api-docs/seedance-2.6')
    const expectedOrigin = window.location.origin.replace(/\/+$/, '')
    expect(second.wrapper.get('[data-testid="api-docs-base-url-value"]').text()).toBe(expectedOrigin)
    expect(second.wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain(
      `${expectedOrigin}/v1/videos`
    )

    await second.wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const copiedMd = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(copiedMd).toContain(`${expectedOrigin}/v1/videos`)
  })

  it('renders searchable 143 voices table for seed-audio-1.5 and copies voice_id', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs/seed-audio-1.5')

    expect(wrapper.find('[data-testid="api-docs-voices-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-voices-count"]').text()).toContain('143 / 143')

    await wrapper.find('[data-testid="api-docs-voice-search"]').setValue('桃花庵主')
    expect(wrapper.find('[data-testid="api-docs-voices-count"]').text()).toContain('1 / 143')
    expect(wrapper.find('[data-testid="api-docs-voice-row-7595496872207192627"]').exists()).toBe(true)

    await wrapper.find('[data-testid="copy-voice-7595496872207192627"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(
      '7595496872207192627',
      '音色 ID 已复制：7595496872207192627'
    )

    await wrapper.find('[data-testid="api-docs-voice-search"]').setValue('')
    await wrapper.find('[data-testid="api-docs-voice-gender-filter"]').setValue('女')
    await wrapper.find('[data-testid="api-docs-voice-style-filter"]').setValue('广告口播')
    expect(wrapper.find('[data-testid="api-docs-voice-row-7595874585833116170"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-voice-row-7595496872207192627"]').exists()).toBe(false)
  })

  it('gracefully degrades when Model Plaza API returns 404 without raising errors and switches code languages', async () => {
    mocks.getModelPlaza.mockRejectedValueOnce({ response: { status: 404 } })
    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.5')

    expect(mocks.showError).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="api-docs-live-pricing"]').text()).toContain('模型广场')
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seedance-2.5')

    await wrapper.find('[data-testid="api-docs-lang-python"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-code-block"]').text()).toContain('import requests')

    await wrapper.find('[data-testid="api-docs-lang-ts"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-code-block"]').text()).toContain('fetch(')
  })

  it('renders scrollable sidebar card layout with fixed header and overflow-y-auto model list', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs')

    const sidebar = wrapper.find('[data-testid="api-docs-sidebar"]')
    expect(sidebar.classes()).toContain('lg:sticky')
    expect(sidebar.classes()).toContain('lg:top-20')

    const card = wrapper.find('[data-testid="api-docs-sidebar-card"]')
    expect(card.classes()).toContain('flex')
    expect(card.classes()).toContain('flex-col')
    expect(card.classes()).toContain('overflow-hidden')
    expect(card.classes()).toContain('max-h-[60vh]')
    expect(card.classes()).toContain('lg:max-h-[calc(100vh-7.5rem)]')

    const list = wrapper.find('[data-testid="api-docs-sidebar-list"]')
    expect(list.classes()).toContain('min-h-0')
    expect(list.classes()).toContain('flex-1')
    expect(list.classes()).toContain('overflow-y-auto')
    expect(list.classes()).toContain('overscroll-contain')
  })

  it('supports independent group collapse/expand and collapse-all/expand-all toggle across all 5 groups', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs')

    const videoToggle = wrapper.find('[data-testid="api-docs-group-toggle-video"]')
    const volcToggle = wrapper.find('[data-testid="api-docs-group-toggle-volcengine_official"]')
    const audioToggle = wrapper.find('[data-testid="api-docs-group-toggle-audio"]')
    const imageToggle = wrapper.find('[data-testid="api-docs-group-toggle-image"]')
    const syncImageToggle = wrapper.find('[data-testid="api-docs-group-toggle-sync_image"]')
    const toggleAllBtn = wrapper.find('[data-testid="api-docs-toggle-all-groups"]')

    expect(videoToggle.attributes('aria-expanded')).toBe('true')
    expect(volcToggle.attributes('aria-expanded')).toBe('true')
    expect(audioToggle.attributes('aria-expanded')).toBe('true')
    expect(imageToggle.attributes('aria-expanded')).toBe('true')
    expect(syncImageToggle.attributes('aria-expanded')).toBe('true')
    expect(toggleAllBtn.text()).toContain('全部折叠')

    // Collapse only sync_image group
    await syncImageToggle.trigger('click')
    expect(syncImageToggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(false)
    expect(videoToggle.attributes('aria-expanded')).toBe('true')

    // Re-expand sync_image group
    await syncImageToggle.trigger('click')
    expect(syncImageToggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(true)

    // Collapse all 5 groups
    await toggleAllBtn.trigger('click')
    expect(videoToggle.attributes('aria-expanded')).toBe('false')
    expect(volcToggle.attributes('aria-expanded')).toBe('false')
    expect(audioToggle.attributes('aria-expanded')).toBe('false')
    expect(imageToggle.attributes('aria-expanded')).toBe('false')
    expect(syncImageToggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-volcengine-official"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(false)
    expect(toggleAllBtn.text()).toContain('全部展开')

    // Expand all 5 groups
    await toggleAllBtn.trigger('click')
    expect(videoToggle.attributes('aria-expanded')).toBe('true')
    expect(volcToggle.attributes('aria-expanded')).toBe('true')
    expect(audioToggle.attributes('aria-expanded')).toBe('true')
    expect(imageToggle.attributes('aria-expanded')).toBe('true')
    expect(syncImageToggle.attributes('aria-expanded')).toBe('true')
    for (const modelId of ASYNC_MODEL_IDS) {
      expect(wrapper.find(`[data-testid="api-docs-nav-${modelId}"]`).exists()).toBe(true)
    }
    expect(toggleAllBtn.text()).toContain('全部折叠')
  })

  it('auto-expands matching groups while searching (including gpt-image family) and restores collapsed state on clear', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs')

    await wrapper.find('[data-testid="api-docs-group-toggle-video"]').trigger('click')
    await wrapper.find('[data-testid="api-docs-group-toggle-sync_image"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(false)

    // Search for a specific gpt-image variant -> sync_image group auto-expands
    const searchInput = wrapper.find('[data-testid="api-docs-model-search"]')
    await searchInput.setValue('sunburst')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-sync_image"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(true)

    // Clear search -> restores previous collapsed state
    await wrapper.find('[data-testid="api-docs-model-search-clear"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-video"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-sync_image"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(false)
  })

  it('auto-expands the target model group when navigating via route param or query', async () => {
    const { wrapper, router } = await mountApiDocsView('/api-docs/seedance-2.6')

    await wrapper.find('[data-testid="api-docs-toggle-all-groups"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-sync_image"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(false)

    // Navigate via route param to gpt-image -> sync_image group automatically expands
    await router.push('/api-docs/gpt-image')
    await flushPromises()
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('gpt-image')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-sync_image"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-gpt-image"]').exists()).toBe(true)

    // Navigate via query param to seed-audio-1.5 -> audio group automatically expands
    await router.push('/api-docs?model=seed-audio-1.5')
    await flushPromises()
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seed-audio-1.5')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-audio"]').attributes('aria-expanded')).toBe('true')
  })

  it('displays both public and authorized exclusive groups with exclusive badge and no account counts', async () => {
    const multiGroupResp = buildSamplePlazaResponse()
    multiGroupResp.groups.push({
      id: 21,
      name: 'VIP 专属视频组',
      description: '授权专属通道',
      platform: 'async_video',
      subscription_type: 'standard',
      rate_multiplier: 1.0,
      user_rate_multiplier: 0.7,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1.0,
      is_exclusive: true,
      image_rate_independent: false,
      image_rate_multiplier: 1.0,
      video_rate_independent: false,
      video_rate_multiplier: 1.0,
      long_context_pricing_enabled: false,
      models: [
        {
          name: 'seedance-2.6',
          platform: 'async_video',
          pricing: null,
          official_pricing: null,
          media_type: 'video',
          has_doc: true,
          pricing_configured: true,
          resolutions: ['720p', '1080p'],
          async_pricing: {
            video: {
              video_input_duration_rule: 'output_only',
              resolution_prices: {
                '720p': { without_video_input_price_per_sec: 0.2, with_video_input_price_per_sec: 0.3 },
                '1080p': { without_video_input_price_per_sec: 0.5, with_video_input_price_per_sec: 0.8 },
              },
            },
          },
        },
      ],
    })
    mocks.getModelPlaza.mockResolvedValueOnce(multiGroupResp)

    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.6')

    const pricingCard = wrapper.get('[data-testid="api-docs-live-pricing"]')
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-11"]').exists()).toBe(true)
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-21"]').exists()).toBe(true)
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-exclusive-11"]').exists()).toBe(false)
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-exclusive-21"]').exists()).toBe(true)
    expect(pricingCard.text()).toContain('官方异步视频组')
    expect(pricingCard.text()).toContain('VIP 专属视频组')
    expect(pricingCard.text()).toContain('¥0.14') // 0.2 * 0.7
    expect(pricingCard.text()).not.toContain('可用账号')

    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const md = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(md).toContain('官方异步视频组')
    expect(md).toContain('VIP 专属视频组')
    expect(md).toContain('专属')
    expect(md).not.toContain('可用账号')
  })

  it('displays seedream-5.5 live layer_price in CNY (¥) in both UI card and exported Markdown', async () => {
    const resp = buildSamplePlazaResponse()
    resp.groups.push({
      id: 31,
      name: '官方图片组',
      description: 'Seedream 图片与图层拆解',
      platform: 'async_image',
      subscription_type: 'standard',
      rate_multiplier: 1.0,
      user_rate_multiplier: 0.5,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1.0,
      is_exclusive: false,
      image_rate_independent: false,
      image_rate_multiplier: 1.0,
      video_rate_independent: false,
      video_rate_multiplier: 1.0,
      long_context_pricing_enabled: false,
      models: [
        {
          name: 'seedream-5.5',
          platform: 'async_image',
          pricing: null,
          official_pricing: null,
          media_type: 'image',
          has_doc: true,
          pricing_configured: true,
          async_pricing: {
            image: {
              reference_image_price: 0.02,
              price_1k: 0.08,
              price_2k: 0.16,
              layer_price: 0.06,
              default_price: 0.1,
            },
          },
        },
      ],
    })
    mocks.getModelPlaza.mockResolvedValueOnce(resp)

    const { wrapper } = await mountApiDocsView('/api-docs/seedream-5.5')
    const layerRow = wrapper.get('[data-testid="api-docs-image-layer-price-row"]')
    expect(layerRow.text()).toContain('图层拆解（每层/张）')
    expect(layerRow.text()).toContain('¥0.03') // 0.06 * 0.5

    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const md = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(md).toContain('| 图层拆解（每层/张） | ¥0.03 |')
  })

  it('renders per_token video group pricing with ¥/百万 Tokens, Per Token rule badge, Markdown export, and zero upstream adapter exposure', async () => {
    const resp = buildSamplePlazaResponse()
    resp.groups = [
      {
        id: 41,
        name: '官方 Token 计费视频组',
        description: 'Seedance Token 计费专线',
        platform: 'async_video',
        subscription_type: 'standard',
        rate_multiplier: 1.0,
        user_rate_multiplier: 0.5,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1.0,
        is_exclusive: false,
        image_rate_independent: false,
        image_rate_multiplier: 1.0,
        video_rate_independent: false,
        video_rate_multiplier: 1.0,
        long_context_pricing_enabled: false,
        models: [
          {
            name: 'seedance-2.6',
            platform: 'async_video',
            pricing: null,
            official_pricing: null,
            media_type: 'video',
            has_doc: true,
            pricing_configured: true,
            resolutions: ['720p', '1080p', '4k'],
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
                  '1080p': {
                    without_video_input_price_per_million_tokens: 77,
                    with_video_input_price_per_million_tokens: 46,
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
    ]
    mocks.getModelPlaza.mockResolvedValueOnce(resp)

    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.6')
    const pricingCard = wrapper.get('[data-testid="api-docs-live-pricing"]')
    const cardText = pricingCard.text()

    expect(pricingCard.get('[data-testid="api-docs-video-billing-rule"]').text()).toBe('按 Token 计费')
    expect(cardText).toContain('无参考视频（¥/百万 Tokens）')
    expect(cardText).toContain('含参考视频（¥/百万 Tokens）')
    expect(cardText).toContain('¥35.00 / 百万 Tokens') // 70 * 0.5
    expect(cardText).toContain('¥21.00 / 百万 Tokens') // 42 * 0.5
    expect(cardText).toContain('¥38.50 / 百万 Tokens') // 77 * 0.5
    expect(cardText).toContain('¥15.50 / 百万 Tokens') // 31 * 0.5
    expect(cardText).not.toContain('/ s')
    expect(cardText).not.toContain('¥/秒')
    expect(wrapper.text().toLowerCase()).not.toContain('newtoken')
    expect(wrapper.text().toLowerCase()).not.toContain('maitoken')

    // 复制 Markdown 同样按 Token 渲染且实时价格区不出现 ¥/秒 或上游适配器名
    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const md = mocks.copyToClipboard.mock.calls[0][0] as string
    const livePricingSection = md.slice(
      md.indexOf('## 二、当前可用分组与实时价格'),
      md.indexOf('## 三、')
    )
    expect(livePricingSection).toContain('按 Token 计费')
    expect(livePricingSection).toContain('¥ / 百万 Tokens')
    expect(livePricingSection).toContain('¥35.00 / 百万 Tokens')
    expect(livePricingSection).toContain('¥15.50 / 百万 Tokens')
    expect(livePricingSection).not.toContain('¥/秒')
    expect(md.toLowerCase()).not.toContain('newtoken')
    expect(md.toLowerCase()).not.toContain('maitoken')
  })

  it('renders muse-image-2.0 via route & alias with flat per-image pricing, downloads muse-image-2.0-api-doc.md, and hides 1K/2K/layer & oairegbox', async () => {
    const resp = buildSamplePlazaResponse()
    resp.groups.push({
      id: 51,
      name: 'Muse 异步图片组',
      description: 'Muse Image 2.0 按张计费',
      platform: 'async_image',
      subscription_type: 'standard',
      rate_multiplier: 1.0,
      user_rate_multiplier: 1.0,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1.0,
      is_exclusive: false,
      image_rate_independent: false,
      image_rate_multiplier: 1.0,
      video_rate_independent: false,
      video_rate_multiplier: 1.0,
      long_context_pricing_enabled: false,
      models: [
        {
          name: 'muse-image-2.0',
          platform: 'async_image',
          pricing: null,
          official_pricing: null,
          media_type: 'image',
          has_doc: true,
          pricing_configured: true,
          async_pricing: {
            image: {
              default_price: 0.03,
              reference_image_price: 0,
            },
          },
        },
      ],
    })
    mocks.getModelPlaza.mockResolvedValueOnce(resp)

    // 通过别名路由 /api-docs/muse-image-2 访问应自动解析至 muse-image-2.0
    const { wrapper } = await mountApiDocsView('/api-docs/muse-image-2')
    expect(wrapper.get('[data-testid="api-docs-model-id"]').text()).toBe('muse-image-2.0')
    expect(wrapper.get('[data-testid="api-docs-model-title"]').text()).toBe('Muse Image 2.0')
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-muse-image-2.0"]').exists()).toBe(true)

    const pricingCard = wrapper.get('[data-testid="api-docs-live-pricing"]')
    expect(pricingCard.get('[data-testid="api-docs-image-per-image-rule"]').text()).toBe('按实际生成张数计费')
    expect(pricingCard.get('[data-testid="api-docs-image-per-image-price-row"]').text()).toContain('¥0.03')
    expect(pricingCard.get('[data-testid="api-docs-image-ref-price-row"]').text()).toContain('免费（¥0.00）')
    expect(pricingCard.find('[data-testid="api-docs-image-layer-price-row"]').exists()).toBe(false)
    expect(pricingCard.text()).not.toContain('1K / 1.5K 档')
    expect(pricingCard.text()).not.toContain('2K 档')

    // 检查页面文案规范且不泄露 oairegbox
    expect(wrapper.text()).toContain('/v1/images/tasks')
    expect(wrapper.text()).toContain('/v1/images/{task_id}/content')
    expect(wrapper.text()).toContain('output_format')
    expect(wrapper.text()).toContain('negative_prompt')
    expect(wrapper.text().toLowerCase()).not.toContain('oairegbox')

    // 一键下载 muse-image-2.0-api-doc.md 与复制 Markdown
    const createObjectURL = vi.fn().mockReturnValue('blob:muse-img-doc-url')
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

    await wrapper.get('[data-testid="api-docs-download-md-btn"]').trigger('click')
    expect(createdLinks).toHaveLength(1)
    expect(createdLinks[0].download).toBe('muse-image-2.0-api-doc.md')
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:muse-img-doc-url')

    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const copiedMd = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(copiedMd).toContain('Muse Image 2.0 (`muse-image-2.0`)')
    expect(copiedMd).toContain('| 按张单价（每张成图） | ¥0.03 |')
    expect(copiedMd).toContain('/v1/media/upload-presign')
    expect(copiedMd.toLowerCase()).not.toContain('oairegbox')
  })

  it('renders Seedance Volcengine Official Protocol banner, 7-model mapping, prioritized official Token pricing, search=seedance link, and .md download without leakage', async () => {
    const resp = buildSamplePlazaResponse()
    resp.groups.push({
      id: 66,
      name: 'Seedance-官转',
      description: 'Seedance 火山官转高速分组',
      platform: 'async_video',
      subscription_type: 'standard',
      rate_multiplier: 1.0,
      user_rate_multiplier: 0.5,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1.0,
      is_exclusive: false,
      image_rate_independent: false,
      image_rate_multiplier: 1.0,
      video_rate_independent: false,
      video_rate_multiplier: 1.0,
      long_context_pricing_enabled: false,
      models: [
        {
          name: 'doubao-seedance-2-6-261215',
          platform: 'async_video',
          pricing: null,
          official_pricing: null,
          media_type: 'video',
          has_doc: true,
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
                '4k': {
                  without_video_input_price_per_million_tokens: 31,
                  with_video_input_price_per_million_tokens: 19,
                },
              },
            },
          },
        },
        {
          name: 'seedance-2.5',
          platform: 'async_video',
          pricing: null,
          official_pricing: null,
          media_type: 'video',
          has_doc: true,
          pricing_configured: true,
          resolutions: ['480p', '720p'],
          async_pricing: {
            video: {
              billing_mode: 'per_token',
              without_video_input_price_per_million_tokens: 60,
              with_video_input_price_per_million_tokens: 36,
            },
          },
        },
      ],
    })
    mocks.getModelPlaza.mockResolvedValueOnce(resp)

    const { wrapper, router } = await mountApiDocsView('/api-docs')

    // Search by official alias "doubao-seedance-2-6-261215" and keyword "官转" both find seedance-volcengine-official
    const searchInput = wrapper.get('[data-testid="api-docs-model-search"]')
    await searchInput.setValue('doubao-seedance-2-6-261215')
    expect(wrapper.find('[data-testid="api-docs-group-volcengine_official"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-volcengine-official"]').exists()).toBe(true)

    await searchInput.setValue('官转')
    expect(wrapper.find('[data-testid="api-docs-group-volcengine_official"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-volcengine-official"]').exists()).toBe(true)

    await wrapper.get('[data-testid="api-docs-nav-seedance-volcengine-official"]').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/api-docs/seedance-volcengine-official')
    expect(wrapper.get('[data-testid="api-docs-model-title"]').text()).toBe('Seedance 火山官方协议')

    // Top model family chips show 7 standard seedance-* IDs + compatibility hint
    const modelFamilyBar = wrapper.get('[data-testid="api-docs-model-family"]')
    expect(modelFamilyBar.text()).toContain('覆盖标准模型 ID（7 款）')
    expect(modelFamilyBar.text()).toContain(
      '实际可用以 GET /v1/models 与模型广场为准；兼容直接传入火山官方模型 ID（doubao-seedance-*）以便原生火山 SDK 零改动迁移'
    )
    const chipLabels = modelFamilyBar.findAll('button').map((btn) => btn.text().trim())
    expect(chipLabels).toEqual([...VOLCENGINE_SEEDANCE_MODEL_FAMILY])

    // Dedicated highlight banner
    const banner = wrapper.get('[data-testid="api-docs-volcengine-banner"]')
    expect(banner.text()).toContain('仅限 Seedance-官转系列分组')
    expect(banner.text()).toContain('双协议支持')
    expect(banner.text()).toContain('protocol_not_supported')
    expect(banner.text()).toContain('/v1/videos')
    expect(banner.text()).toContain('/api/v3/contents/generations/tasks')

    // Model Plaza link passes search=seedance
    const plazaHref = wrapper.get('[data-testid="api-docs-plaza-link"]').attributes('href') ?? ''
    expect(plazaHref).toContain('search=seedance')

    // 7-model mapping table: column 1 is Standard Model ID (Recommended), column 2 is Compatible Volcengine Official ID (Alias)
    const mappingTable = wrapper.get('[data-testid="api-docs-model-mapping-table"]')
    const mappingHeaders = mappingTable.findAll('thead th').map((th) => th.text().trim())
    expect(mappingHeaders[0]).toBe('标准模型 ID（推荐）')
    expect(mappingHeaders[1]).toBe('兼容火山官方 ID（别名）')
    const firstMappingRowCells = mappingTable.findAll('tbody tr')[0].findAll('td')
    expect(firstMappingRowCells[0].text().trim()).toBe('seedance-2.6-flash')
    expect(firstMappingRowCells[1].text().trim()).toBe('doubao-seedance-2-6-flash-261215')
    for (const officialId of VOLCENGINE_SEEDANCE_OFFICIAL_IDS) {
      expect(mappingTable.text()).toContain(officialId)
    }

    // Code example uses standard model ID (seedance-2.6)
    expect(wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain('"model": "seedance-2.6"')
    await wrapper.get('[data-testid="api-docs-scenario-volc-draft-upgrade"]').trigger('click')
    expect(wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain('"model": "seedance-2.5"')
    await wrapper.get('[data-testid="api-docs-scenario-volc-poll-and-list"]').trigger('click')
    expect(wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain('filter[Model]=seedance-2.6')

    // Prioritized live group pricing shows Seedance-官转 Token table with standard model ID prominent + compatible alias subline
    const pricingCard = wrapper.get('[data-testid="api-docs-live-pricing"]')
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-66"]').exists()).toBe(true)
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-11"]').exists()).toBe(false)
    expect(pricingCard.find('[data-testid="api-docs-volcengine-fallback-notice"]').exists()).toBe(false)

    const volcTable = pricingCard.get('[data-testid="api-docs-volcengine-pricing-table"]')
    const row26 = volcTable.get('[data-testid="api-docs-volcengine-model-row-seedance-2.6"]')
    expect(row26.get('[data-testid="api-docs-volcengine-price-copy-seedance-2.6"]').text().trim()).toBe('seedance-2.6')
    expect(row26.text()).toContain('兼容 doubao-seedance-2-6-261215')
    expect(row26.text()).toContain('按百万 Token')
    expect(row26.text()).toContain('¥35.00 / 百万 Tokens') // 70 * 0.5
    expect(row26.text()).toContain('¥21.00 / 百万 Tokens') // 42 * 0.5
    expect(row26.text()).toContain('¥15.50 / 百万 Tokens') // 31 * 0.5
    expect(volcTable.get('[data-testid="api-docs-volcengine-model-row-seedance-2.5"]').text()).toContain('¥30.00 / 百万 Tokens')

    await row26.get('[data-testid="api-docs-volcengine-price-copy-seedance-2.6"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith('seedance-2.6', '模型 ID 已复制：seedance-2.6')
    mocks.copyToClipboard.mockClear()

    // Red-line check on full rendered page text
    const fullTextLower = wrapper.text().toLowerCase()
    for (const forbidden of ['newtoken', 'maitoken', 'mai-token', 'oairegbox', 'upstream_adapter']) {
      expect(fullTextLower).not.toContain(forbidden)
    }
    expect(wrapper.text()).not.toContain('可用账号')
    expect(wrapper.text()).not.toContain('阿里云')

    // Download .md triggers seedance-volcengine-official-api-docs.md
    const createObjectURL = vi.fn().mockReturnValue('blob:volc-official-doc-url')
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

    await wrapper.get('[data-testid="api-docs-download-md-btn"]').trigger('click')
    expect(createdLinks).toHaveLength(1)
    expect(createdLinks[0].download).toBe('seedance-volcengine-official-api-docs.md')
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:volc-official-doc-url')
    expect(mocks.showSuccess).toHaveBeenCalledWith('已下载 seedance-volcengine-official-api-docs.md')

    // Copy Markdown includes system effectiveBaseUrl, banner, 7 standard & official IDs, and live Token pricing without leakage
    await wrapper.get('[data-testid="api-docs-copy-md-btn"]').trigger('click')
    const copiedMd = mocks.copyToClipboard.mock.calls[0][0] as string
    expect(copiedMd).toContain('https://api.system.example.com/api/v3/contents/generations/tasks')
    expect(copiedMd).toContain('覆盖标准模型 ID（7 款）')
    expect(copiedMd).toContain('| `seedance-2.6`<br>（兼容 `doubao-seedance-2-6-261215`） |')
    expect(copiedMd).toContain('Seedance-官转')
    expect(copiedMd).toContain('¥35.00 / 百万 Tokens')
    expect(copiedMd).toContain('protocol_not_supported')
    for (const officialId of VOLCENGINE_SEEDANCE_OFFICIAL_IDS) {
      expect(copiedMd).toContain(officialId)
    }
    for (const forbidden of ['newtoken', 'maitoken', 'mai-token', 'oairegbox', 'upstream_adapter', '阿里云']) {
      expect(copiedMd.toLowerCase()).not.toContain(forbidden)
    }
  })

  it('falls back to visible Seedance group pricing with gentle scope notice when no official/per_token group is visible', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs/seedance-volcengine-official')

    const pricingCard = wrapper.get('[data-testid="api-docs-live-pricing"]')
    expect(pricingCard.find('[data-testid="api-docs-pricing-group-11"]').exists()).toBe(true)
    expect(pricingCard.get('[data-testid="api-docs-volcengine-fallback-notice"]').text()).toContain('Seedance-官转')
    const row26 = pricingCard.get('[data-testid="api-docs-volcengine-model-row-seedance-2.6"]')
    expect(row26.get('[data-testid="api-docs-volcengine-price-copy-seedance-2.6"]').text().trim()).toBe('seedance-2.6')
    expect(row26.text()).toContain('兼容 doubao-seedance-2-6-261215')
    expect(row26.text()).toContain('¥0.18 / 秒')
  })
})

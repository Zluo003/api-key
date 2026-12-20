import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, reactive } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createI18n } from 'vue-i18n'
import ApiDocsView from '../ApiDocsView.vue'
import zhApiDocs from '@/i18n/locales/zh/apiDocs'
import enApiDocs from '@/i18n/locales/en/apiDocs'
import { ASYNC_MODEL_IDS } from '@/data/asyncModelDocs'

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

  it('lists all 11 async models in sidebar and switches docs while syncing route', async () => {
    const { wrapper, router } = await mountApiDocsView('/api-docs')

    for (const modelId of ASYNC_MODEL_IDS) {
      expect(wrapper.find(`[data-testid="api-docs-nav-${modelId}"]`).exists()).toBe(true)
    }

    // Enabled badges rendered for models present in Model Plaza
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-seedance-2.6"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-enabled-badge-seed-audio-1.5"]').exists()).toBe(true)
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
    expect(wrapper.text()).not.toMatch(/\bOSS\b/)
    expect(wrapper.text()).not.toContain('sdj-')

    // Switch to seedream-5.5 and verify layer decomposition docs
    await wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/api-docs/seedream-5.5')
    expect(wrapper.text()).toContain('layer_max_count')
    expect(wrapper.find('[data-testid="api-docs-voices-section"]').exists()).toBe(false)
  })

  it('supports direct route param /api-docs/:model and query ?model=', async () => {
    const byParam = await mountApiDocsView('/api-docs/happywan-prime')
    expect(byParam.wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('happywan-prime')
    expect(byParam.wrapper.find('[data-testid="api-docs-model-title"]').text()).toBe('HappyWan Prime')

    const byQuery = await mountApiDocsView('/api-docs?model=seed-audio-1.5')
    expect(byQuery.wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seed-audio-1.5')
    expect(byQuery.wrapper.find('[data-testid="api-docs-voices-section"]').exists()).toBe(true)
  })

  it('uses read-only system api_base_url (stripping trailing slash) in UI and .md export, with no editable Base URL input', async () => {
    const createObjectURL = vi.fn().mockReturnValue('blob:api-doc-download')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true, writable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true, writable: true })

    mockAppStoreState.cachedPublicSettings = { api_base_url: '  https://gateway.prod.example.com///  ' }
    mockAppStoreState.apiBaseUrl = '  https://gateway.prod.example.com///  '

    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.6')

    // No editable Base URL <input> exists on the page
    expect(wrapper.find('[data-testid="api-docs-base-url-input"]').exists()).toBe(false)
    expect(wrapper.find('input#api-docs-base-url').exists()).toBe(false)

    // Read-only Base URL display uses trimmed system api_base_url without trailing slashes
    expect(wrapper.get('[data-testid="api-docs-base-url-value"]').text()).toBe(
      'https://gateway.prod.example.com'
    )
    expect(wrapper.get('[data-testid="api-docs-code-block"]').text()).toContain(
      'https://gateway.prod.example.com/v1/videos'
    )

    // Copy read-only Base URL button works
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
    expect(copiedMarkdown).not.toContain('可用账号')
    expect(copiedMarkdown).not.toContain('阿里云')
  })

  it('fetches public settings when uncached and falls back to window.location.origin when api_base_url is empty', async () => {
    // 1) Uncached public settings -> triggers fetchPublicSettings and uses returned api_base_url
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

    // 2) Configured api_base_url is empty -> falls back to window.location.origin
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

    // Search by voice name
    await wrapper.find('[data-testid="api-docs-voice-search"]').setValue('桃花庵主')
    expect(wrapper.find('[data-testid="api-docs-voices-count"]').text()).toContain('1 / 143')
    expect(wrapper.find('[data-testid="api-docs-voice-row-7595496872207192627"]').exists()).toBe(true)

    await wrapper.find('[data-testid="copy-voice-7595496872207192627"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(
      '7595496872207192627',
      '音色 ID 已复制：7595496872207192627'
    )

    // Filter by gender + style
    await wrapper.find('[data-testid="api-docs-voice-search"]').setValue('')
    await wrapper.find('[data-testid="api-docs-voice-gender-filter"]').setValue('女')
    await wrapper.find('[data-testid="api-docs-voice-style-filter"]').setValue('广告口播')
    expect(wrapper.find('[data-testid="api-docs-voice-row-7595874585833116170"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-voice-row-7595496872207192627"]').exists()).toBe(false)
  })

  it('gracefully degrades when Model Plaza API returns 404 without raising errors', async () => {
    mocks.getModelPlaza.mockRejectedValueOnce({ response: { status: 404 } })
    const { wrapper } = await mountApiDocsView('/api-docs/seedance-2.5')

    expect(mocks.showError).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="api-docs-live-pricing"]').text()).toContain('模型广场')
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seedance-2.5')

    // Switching language tab to Python updates code block
    await wrapper.find('[data-testid="api-docs-lang-python"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-code-block"]').text()).toContain('import requests')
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

  it('supports independent group collapse/expand and collapse-all/expand-all toggle', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs')

    const videoToggle = wrapper.find('[data-testid="api-docs-group-toggle-video"]')
    const audioToggle = wrapper.find('[data-testid="api-docs-group-toggle-audio"]')
    const imageToggle = wrapper.find('[data-testid="api-docs-group-toggle-image"]')
    const toggleAllBtn = wrapper.find('[data-testid="api-docs-toggle-all-groups"]')

    expect(videoToggle.attributes('aria-expanded')).toBe('true')
    expect(audioToggle.attributes('aria-expanded')).toBe('true')
    expect(imageToggle.attributes('aria-expanded')).toBe('true')
    expect(toggleAllBtn.text()).toContain('全部折叠')

    // Collapse only video group
    await videoToggle.trigger('click')
    expect(videoToggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-group-items-video"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(false)
    expect(audioToggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seed-audio-1.5"]').exists()).toBe(true)
    expect(imageToggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(true)

    // Re-expand video group
    await videoToggle.trigger('click')
    expect(videoToggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(true)

    // Collapse all groups
    await toggleAllBtn.trigger('click')
    expect(videoToggle.attributes('aria-expanded')).toBe('false')
    expect(audioToggle.attributes('aria-expanded')).toBe('false')
    expect(imageToggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seed-audio-1.5"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(false)
    expect(toggleAllBtn.text()).toContain('全部展开')

    // Expand all groups
    await toggleAllBtn.trigger('click')
    expect(videoToggle.attributes('aria-expanded')).toBe('true')
    expect(audioToggle.attributes('aria-expanded')).toBe('true')
    expect(imageToggle.attributes('aria-expanded')).toBe('true')
    for (const modelId of ASYNC_MODEL_IDS) {
      expect(wrapper.find(`[data-testid="api-docs-nav-${modelId}"]`).exists()).toBe(true)
    }
    expect(toggleAllBtn.text()).toContain('全部折叠')
  })

  it('auto-expands matching groups while searching and restores previous collapsed state when cleared', async () => {
    const { wrapper } = await mountApiDocsView('/api-docs')

    // Collapse video and image groups, leave audio expanded
    await wrapper.find('[data-testid="api-docs-group-toggle-video"]').trigger('click')
    await wrapper.find('[data-testid="api-docs-group-toggle-image"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seed-audio-1.5"]').exists()).toBe(true)

    // Search for a video model -> video group auto-expands immediately
    const searchInput = wrapper.find('[data-testid="api-docs-model-search"]')
    await searchInput.setValue('seedance-2.6')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-video"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(true)

    // Search for image model -> image group auto-expands immediately
    await searchInput.setValue('seedream')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-image"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(true)

    // Clear search -> restores previous collapsed state (video & image collapsed, audio expanded)
    await wrapper.find('[data-testid="api-docs-model-search-clear"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-video"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-image"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-audio"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seedance-2.6"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="api-docs-nav-seed-audio-1.5"]').exists()).toBe(true)
  })

  it('auto-expands the target model group when navigating via route param or query', async () => {
    const { wrapper, router } = await mountApiDocsView('/api-docs/seedance-2.6')

    // Collapse all groups first
    await wrapper.find('[data-testid="api-docs-toggle-all-groups"]').trigger('click')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-image"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-audio"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(false)

    // Navigate via route param to seedream-5.5 -> image group automatically expands
    await router.push('/api-docs/seedream-5.5')
    await flushPromises()
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seedream-5.5')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-image"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seedream-5.5"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="api-docs-group-toggle-audio"]').attributes('aria-expanded')).toBe('false')

    // Navigate via query param to seed-audio-1.5 -> audio group automatically expands
    await router.push('/api-docs?model=seed-audio-1.5')
    await flushPromises()
    expect(wrapper.find('[data-testid="api-docs-model-id"]').text()).toBe('seed-audio-1.5')
    expect(wrapper.find('[data-testid="api-docs-group-toggle-audio"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="api-docs-nav-seed-audio-1.5"]').exists()).toBe(true)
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
})

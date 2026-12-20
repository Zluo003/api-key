import { describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { routeLocationKey } from 'vue-router'
import ModelPlazaContent from '../ModelPlazaContent.vue'
import type { ModelPlazaResponse } from '@/api/modelPlaza'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isAuthenticated: true })
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ cachedPublicSettings: null })
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn().mockResolvedValue(true) })
}))

function sampleResponse(): ModelPlazaResponse {
  return {
    description: '',
    groups: [
      {
        id: 1,
        name: 'Claude 组',
        description: '',
        platform: 'anthropic',
        subscription_type: 'standard',
        rate_multiplier: 1,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1,
        is_exclusive: false,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        video_rate_independent: false,
        video_rate_multiplier: 1,
        long_context_pricing_enabled: true,
        models: [
          {
            name: 'claude-sonnet-4',
            platform: 'anthropic',
            pricing: {
              billing_mode: 'token',
              input_price: 3e-6,
              output_price: 1.5e-5,
              cache_write_price: null,
              cache_read_price: null,
              image_input_price: null,
              image_output_price: null,
              per_request_price: null,
              intervals: []
            },
            official_pricing: null
          }
        ]
      },
      {
        id: 2,
        name: '异步视频组',
        description: '支持 10 款视频模型',
        platform: 'async_video',
        subscription_type: 'standard',
        rate_multiplier: 0.8,
        peak_rate_enabled: false,
        peak_start: '',
        peak_end: '',
        peak_rate_multiplier: 1,
        is_exclusive: false,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        video_rate_independent: false,
        video_rate_multiplier: 1,
        long_context_pricing_enabled: true,
        models: [
          {
            name: 'seedance-2.6',
            platform: 'async_video',
            pricing: null,
            official_pricing: null,
            media_type: 'video',
            billing_mode: 'async_video',
            resolutions: ['720p', '1080p', '4k'],
            duration_range: '4~30s',
            has_doc: true,
            pricing_configured: true,
            async_pricing: {
              video: {
                video_input_duration_rule: 'output_only',
                resolution_prices: {
                  '720p': { without_video_input_price_per_sec: 0.1, with_video_input_price_per_sec: 0.15 }
                }
              }
            }
          }
        ]
      }
    ]
  }
}

describe('ModelPlazaContent', () => {
  it('平台筛选栏展示可读平台名（Anthropic / 异步视频），不显示原始 async_video', () => {
    const wrapper = mount(ModelPlazaContent, {
      props: {
        response: sampleResponse(),
        loading: false,
        embedded: true
      },
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          Icon: true,
          PlatformIcon: true
        }
      }
    })

    const buttons = wrapper.findAll('button')
    const buttonTexts = buttons.map((b) => b.text().trim())
    expect(buttonTexts).toContain('Anthropic')
    expect(buttonTexts).toContain('modelPlaza.platforms.async_video')
    expect(buttonTexts).not.toContain('async_video')
    expect(buttonTexts).not.toContain('anthropic')
    wrapper.unmount()
  })

  it('支持通过路由 ?search= 参数初始化搜索词，直接定位目标异步模型及其分组实时价格与文档链接', async () => {
    const mockRoute = reactive({
      path: '/model-plaza',
      query: { embedded: '1', search: 'seedance-2.6' }
    })

    const wrapper = mount(ModelPlazaContent, {
      props: {
        response: sampleResponse(),
        loading: false,
        embedded: true
      },
      global: {
        provide: {
          [routeLocationKey as symbol]: mockRoute
        },
        stubs: {
          RouterLink: RouterLinkStub,
          Icon: true,
          PlatformIcon: true
        }
      }
    })

    const input = wrapper.get('input[type="text"]')
    expect((input.element as HTMLInputElement).value).toBe('seedance-2.6')
    expect(wrapper.text()).toContain('seedance-2.6')
    expect(wrapper.text()).toContain('¥0.08')
    expect(wrapper.text()).toContain('¥0.12')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')
    expect(wrapper.find('[data-testid="plaza-group-account-count"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-account-count"]').exists()).toBe(false)
    expect(wrapper.findComponent(RouterLinkStub).props('to')).toBe('/api-docs/seedance-2.6')

    // 路由 ?search= 更新时同步过滤
    mockRoute.query = { embedded: '1', search: 'claude' }
    await wrapper.vm.$nextTick()
    expect((input.element as HTMLInputElement).value).toBe('claude')
    expect(wrapper.text()).toContain('claude-sonnet-4')
    expect(wrapper.text()).not.toContain('seedance-2.6')

    wrapper.unmount()
  })

  it('支持通过 initialSearch prop 初始化搜索词', () => {
    const wrapper = mount(ModelPlazaContent, {
      props: {
        response: sampleResponse(),
        loading: false,
        initialSearch: 'seedance'
      },
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          Icon: true,
          PlatformIcon: true
        }
      }
    })

    expect((wrapper.get('input[type="text"]').element as HTMLInputElement).value).toBe('seedance')
    expect(wrapper.text()).toContain('seedance-2.6')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')
    wrapper.unmount()
  })

  it('渲染可点击分组标签栏（含全部分组与已授权专属分组角标），支持切换单分组与恢复全部，并与平台/搜索联动', async () => {
    const resp = sampleResponse()
    resp.groups.push({
      id: 3,
      name: 'VIP 专属绘图组',
      description: '仅授权用户可见的专属分组',
      platform: 'openai',
      subscription_type: 'standard',
      rate_multiplier: 1.0,
      user_rate_multiplier: 0.5,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1,
      is_exclusive: true,
      image_rate_independent: false,
      image_rate_multiplier: 1,
      video_rate_independent: false,
      video_rate_multiplier: 1,
      long_context_pricing_enabled: true,
      models: [
        {
          name: 'gpt-image-1.5',
          platform: 'openai',
          pricing: {
            billing_mode: 'image',
            input_price: null,
            output_price: null,
            cache_write_price: null,
            cache_read_price: null,
            image_input_price: null,
            image_output_price: null,
            per_request_price: 0.08,
            intervals: []
          },
          official_pricing: null
        }
      ]
    })

    const wrapper = mount(ModelPlazaContent, {
      props: {
        response: resp,
        loading: false,
        embedded: true
      },
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          Icon: true,
          PlatformIcon: true
        }
      }
    })

    // 分组标签栏存在，包含「全部分组」和 3 个可见分组
    expect(wrapper.find('[data-testid="plaza-group-tabs"]').exists()).toBe(true)
    const allTab = wrapper.get('[data-testid="plaza-group-tab-all"]')
    expect(allTab.text()).toContain('modelPlaza.filters.allGroups')
    expect(allTab.attributes('aria-selected')).toBe('true')

    // 专属分组标签带清爽专属角标，公共分组不带，且不包含账号数
    const publicTab = wrapper.get('[data-testid="plaza-group-tab-1"]')
    const exclusiveTab = wrapper.get('[data-testid="plaza-group-tab-3"]')
    expect(publicTab.find('[data-testid="plaza-group-tab-exclusive"]').exists()).toBe(false)
    expect(exclusiveTab.find('[data-testid="plaza-group-tab-exclusive"]').exists()).toBe(true)
    expect(exclusiveTab.text()).toContain('VIP 专属绘图组')
    expect(wrapper.text()).not.toContain('可用账号')

    // 初始展示全部分组模型
    expect(wrapper.text()).toContain('claude-sonnet-4')
    expect(wrapper.text()).toContain('seedance-2.6')
    expect(wrapper.text()).toContain('gpt-image-1.5')

    // 点击专属分组标签 -> 只展示该专属分组及其模型和折后价格（0.08 * 0.5 = 0.04）
    await exclusiveTab.trigger('click')
    expect(exclusiveTab.attributes('aria-selected')).toBe('true')
    expect(wrapper.text()).toContain('gpt-image-1.5')
    expect(wrapper.text()).toContain('¥0.04')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')
    expect(wrapper.text()).not.toContain('seedance-2.6')

    // 在选中 Anthropic 平台后再直接点击异步视频分组标签，应自动释放冲突平台约束并切换成功
    const anthropicBtn = wrapper.findAll('button').find((b) => b.text().trim() === 'Anthropic')
    expect(anthropicBtn).toBeDefined()
    await anthropicBtn!.trigger('click')
    expect(wrapper.text()).toContain('claude-sonnet-4')
    expect(wrapper.text()).not.toContain('seedance-2.6')

    const asyncVideoTab = wrapper.get('[data-testid="plaza-group-tab-2"]')
    await asyncVideoTab.trigger('click')
    expect(asyncVideoTab.attributes('aria-selected')).toBe('true')
    expect(wrapper.text()).toContain('seedance-2.6')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')

    // 点击「全部分组」恢复全部展示，并与搜索词联动
    await allTab.trigger('click')
    expect(allTab.attributes('aria-selected')).toBe('true')
    expect(wrapper.text()).toContain('claude-sonnet-4')
    expect(wrapper.text()).toContain('seedance-2.6')
    expect(wrapper.text()).toContain('gpt-image-1.5')

    await wrapper.get('input[type="text"]').setValue('gpt-image')
    expect(wrapper.text()).toContain('gpt-image-1.5')
    expect(wrapper.text()).not.toContain('claude-sonnet-4')
    expect(wrapper.text()).not.toContain('seedance-2.6')

    wrapper.unmount()
  })
})

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import type { Account, AdminGroup } from '@/types'
import {
  SEEDANCE_MODEL_RESOLUTIONS,
  getSeedanceModelResolutions
} from '@/composables/useModelWhitelist'
import AsyncAccountModal from '../AsyncAccountModal.vue'

const { createAccountMock, updateAccountMock, showSuccessMock, showErrorMock, showWarningMock } =
  vi.hoisted(() => ({
    createAccountMock: vi.fn(),
    updateAccountMock: vi.fn(),
    showSuccessMock: vi.fn(),
    showErrorMock: vi.fn(),
    showWarningMock: vi.fn()
  }))

const DEFAULT_ALL_SEEDANCE_RESOLUTIONS: Record<string, string[]> = {
  'seedance-2.6-flash': ['480p', '720p', '1080p'],
  'seedance-2.6': ['720p', '1080p', '4k'],
  'seedance-2.5': ['480p', '720p', '1080p', '4k'],
  'seedance-2.5-flash': ['480p', '720p'],
  'seedance-2.0': ['480p', '720p', '1080p', '4k'],
  'seedance-2.0-fast': ['480p', '720p'],
  'seedance-2.0-mini': ['480p', '720p']
}

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: {
      create: createAccountMock,
      update: updateAccountMock
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess: showSuccessMock,
    showError: showErrorMock,
    showWarning: showWarningMock
  })
}))

const BaseDialogStub = defineComponent({
  props: {
    show: { type: Boolean, default: false },
    title: { type: String, default: '' }
  },
  emits: ['close'],
  template: '<div v-if="show" class="base-dialog-stub"><slot /><slot name="footer" /></div>'
})

const ProxySelectorStub = defineComponent({
  props: {
    modelValue: { type: Number, default: null },
    proxies: { type: Array, default: () => [] }
  },
  emits: ['update:modelValue'],
  template: '<div class="proxy-selector-stub" />'
})

const GroupSelectorStub = defineComponent({
  props: {
    modelValue: { type: Array, default: () => [] },
    groups: { type: Array, default: () => [] },
    platform: { type: String, default: '' }
  },
  emits: ['update:modelValue'],
  template: '<div class="group-selector-stub" :data-platform="platform" />'
})

const sampleGroups: AdminGroup[] = [
  {
    id: 11,
    name: 'Video Pool',
    description: null,
    platform: 'async_video',
    rate_multiplier: 1,
    is_exclusive: false,
    status: 'active',
    subscription_type: 'standard',
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    image_price_1k: null,
    image_price_2k: null,
    image_price_4k: null,
    claude_code_only: false,
    fallback_group_id: null,
    fallback_group_id_on_invalid_request: null,
    model_routing: null,
    model_routing_enabled: false,
    mcp_xml_inject: false,
    supported_model_scopes: null,
    allow_messages_dispatch: false,
    default_mapped_model: '',
    messages_dispatch_model_config: {
      opus_mapped_model: '',
      sonnet_mapped_model: '',
      haiku_mapped_model: '',
      exact_model_mappings: {}
    },
    sort_order: 1,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z'
  },
  {
    id: 12,
    name: 'Audio Pool',
    description: null,
    platform: 'async_audio',
    rate_multiplier: 1,
    is_exclusive: false,
    status: 'active',
    subscription_type: 'standard',
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    image_price_1k: null,
    image_price_2k: null,
    image_price_4k: null,
    claude_code_only: false,
    fallback_group_id: null,
    fallback_group_id_on_invalid_request: null,
    model_routing: null,
    model_routing_enabled: false,
    mcp_xml_inject: false,
    supported_model_scopes: null,
    allow_messages_dispatch: false,
    default_mapped_model: '',
    messages_dispatch_model_config: {
      opus_mapped_model: '',
      sonnet_mapped_model: '',
      haiku_mapped_model: '',
      exact_model_mappings: {}
    },
    sort_order: 2,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z'
  }
]

function mountModal(propsOverride: Record<string, unknown> = {}) {
  return mount(AsyncAccountModal, {
    props: {
      show: true,
      account: null,
      initialPlatform: 'async_video',
      proxies: [],
      groups: sampleGroups,
      ...propsOverride
    },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        ProxySelector: ProxySelectorStub,
        GroupSelector: GroupSelectorStub,
        PlatformIcon: true,
        Icon: true
      }
    }
  })
}

describe('AsyncAccountModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    createAccountMock.mockResolvedValue({ id: 101 })
    updateAccountMock.mockResolvedValue({ id: 202 })
  })

  it('creates an async_video account without pricing form and submits only artifact_delivery_mode', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    // 价格配置已迁移至分组：账号弹窗不展示价格表单，展示迁移提示卡片
    expect(wrapper.find('[data-testid="async-video-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-audio-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-image-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-pricing-moved-hint"]').exists()).toBe(true)

    // 默认预填 Base URL 和 10 款标准公开视频模型名（带 → sdj-* 上游提示）
    const baseUrlInput = wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement
    expect(baseUrlInput.value).toBe('https://api.mai-token.com')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(10)
    expect((wrapper.get('[data-testid="async-model-checkbox-seedance-2.6-flash"]').element as HTMLInputElement).checked).toBe(true)
    expect((wrapper.get('[data-testid="async-model-checkbox-seedance-2.0"]').element as HTMLInputElement).checked).toBe(true)
    expect((wrapper.get('[data-testid="async-model-checkbox-seedance-2.0-fast"]').element as HTMLInputElement).checked).toBe(true)
    expect((wrapper.get('[data-testid="async-model-checkbox-happywan-prime"]').element as HTMLInputElement).checked).toBe(true)
    expect((wrapper.get('[data-testid="async-model-checkbox-muse-video-2.0"]').element as HTMLInputElement).checked).toBe(true)
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.0"]').text()).toContain('sdj-2.0')
    expect(wrapper.find('[data-testid="async-model-upstream-hint-happywan"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-model-upstream-hint-muse-video-2.0"]').exists()).toBe(false)

    await wrapper.get('[data-testid="async-account-name"]').setValue('Video Main #1')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-video-secret')
    await wrapper.get('[data-testid="delivery-mode-passthrough"]').setValue(true)

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const payload = createAccountMock.mock.calls[0][0]
    expect(payload.platform).toBe('async_video')
    expect(payload.type).toBe('apikey')
    expect(payload.name).toBe('Video Main #1')
    expect(payload.credentials.base_url).toBe('https://api.mai-token.com')
    expect(payload.credentials.api_key).toBe('sk-video-secret')
    expect(payload.credentials.model_mapping).toEqual({
      'seedance-2.6-flash': 'sdj-2.6-flash',
      'seedance-2.6': 'sdj-2.6',
      'seedance-2.5': 'sdj-2.5',
      'seedance-2.5-flash': 'sdj-2.5-flash',
      'seedance-2.0': 'sdj-2.0',
      'seedance-2.0-fast': 'sdj-2.0-fast',
      'seedance-2.0-mini': 'sdj-2.0-mini',
      happywan: 'happywan',
      'happywan-prime': 'happywan-prime',
      'muse-video-2.0': 'muse-video-2.0'
    })
    expect(payload.extra.async_config).toEqual({
      upstream_adapter: 'default',
      artifact_delivery_mode: 'passthrough',
      model_resolutions: DEFAULT_ALL_SEEDANCE_RESOLUTIONS
    })
    expect(wrapper.emitted('created')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('switches across async_audio and async_image categories without pricing sections and submits credentials + artifact_delivery_mode', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    // 切换为音频账号（不展示视频上游适配器选择器）
    await wrapper.get('[data-testid="async-platform-option-async_audio"]').trigger('click')
    expect(wrapper.find('[data-testid="async-video-upstream-adapter"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-audio-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-video-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-pricing-moved-hint"]').exists()).toBe(true)
    expect(wrapper.get('.group-selector-stub').attributes('data-platform')).toBe('async_audio')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)

    await wrapper.get('[data-testid="async-account-name"]').setValue('Audio Node')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-audio-key')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0]).toMatchObject({
      platform: 'async_audio',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.mai-token.com',
        api_key: 'sk-audio-key',
        model_mapping: { 'seed-audio-1.5': 'seed-audio-1.5' }
      },
      extra: {
        async_config: {
          artifact_delivery_mode: 'follow_global'
        }
      }
    })
    expect(Object.keys(createAccountMock.mock.calls[0][0].extra.async_config)).toEqual([
      'artifact_delivery_mode'
    ])

    // 再切换为图片账号并测试提交（展示图片上游适配器选择器，默认选中 default -> seedream-5.5）
    createAccountMock.mockClear()
    await wrapper.get('[data-testid="async-platform-option-async_image"]').trigger('click')
    expect(wrapper.find('[data-testid="async-video-upstream-adapter"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-image-upstream-adapter"]').exists()).toBe(true)
    expect(
      wrapper.get('[data-testid="async-image-upstream-adapter-default"]').attributes('aria-pressed')
    ).toBe('true')
    expect(wrapper.find('[data-testid="async-image-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-pricing-moved-hint"]').exists()).toBe(true)
    expect(wrapper.get('.group-selector-stub').attributes('data-platform')).toBe('async_image')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)

    await wrapper.get('[data-testid="async-account-name"]').setValue('Image Node')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-image-key')
    await wrapper.get('[data-testid="delivery-mode-passthrough"]').setValue(true)

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0]).toMatchObject({
      platform: 'async_image',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.mai-token.com',
        api_key: 'sk-image-key',
        model_mapping: { 'seedream-5.5': 'seedream-5.5' }
      },
      extra: {
        async_config: {
          upstream_adapter: 'default',
          artifact_delivery_mode: 'passthrough'
        }
      }
    })
    expect(Object.keys(createAccountMock.mock.calls[0][0].extra.async_config).sort()).toEqual([
      'artifact_delivery_mode',
      'upstream_adapter'
    ])
  })

  it('hydrates an existing async_video account on edit, strips legacy pricing from async_config payload, and preserves API key and unrelated extra fields', async () => {
    const existingAccount: Account = {
      id: 202,
      name: 'Existing HappyWan',
      notes: 'prod node',
      platform: 'async_video',
      type: 'apikey',
      credentials: {
        base_url: 'https://upstream.example.com',
        model_mapping: {
          happywan: 'happywan',
          'happywan-prime': 'happywan-prime'
        }
      },
      credentials_status: {
        has_api_key: true
      },
      extra: {
        custom_tag: 'keep-me',
        async_config: {
          artifact_delivery_mode: 'passthrough',
          video_pricing: {
            without_video_input_price_per_sec: 0.4,
            with_video_input_price_per_sec: 0.8,
            video_input_duration_rule: 'output_plus_input',
            resolution_prices: {
              '1080p': {
                without_video_input_price_per_sec: 1.1,
                with_video_input_price_per_sec: 2.2
              }
            }
          }
        }
      },
      proxy_id: null,
      concurrency: 6,
      priority: 10,
      rate_multiplier: 1.2,
      status: 'active',
      error_message: null,
      last_used_at: null,
      expires_at: null,
      auto_pause_on_expired: false,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      schedulable: true,
      group_ids: [11]
    }

    const wrapper = mountModal({ account: existingAccount })

    expect(wrapper.find('[data-testid="async-platform-readonly"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-video-pricing-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-pricing-moved-hint"]').exists()).toBe(true)
    expect((wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement).value).toBe('https://upstream.example.com')
    expect((wrapper.get('[data-testid="delivery-mode-passthrough"]').element as HTMLInputElement).checked).toBe(true)

    // 留空 API Key，只修改交付模式为 follow_global
    await wrapper.get('[data-testid="delivery-mode-follow-global"]').setValue(true)
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(updateAccountMock).toHaveBeenCalledTimes(1)
    expect(updateAccountMock.mock.calls[0][0]).toBe(202)
    const updatePayload = updateAccountMock.mock.calls[0][1]
    expect(updatePayload.credentials).toEqual({
      base_url: 'https://upstream.example.com',
      model_mapping: {
        happywan: 'happywan',
        'happywan-prime': 'happywan-prime'
      }
    })
    expect('api_key' in updatePayload.credentials).toBe(false)
    expect(updatePayload.extra).toEqual({
      custom_tag: 'keep-me',
      async_config: {
        upstream_adapter: 'default',
        artifact_delivery_mode: 'follow_global'
      }
    })
    expect(wrapper.emitted('updated')).toHaveLength(1)
  })

  it('normalizes legacy sdj-* keys to canonical seedance-* checkboxes on edit and saves standard-to-upstream mapping', async () => {
    const legacyAccount: Account = {
      id: 303,
      name: 'Legacy SDJ Account',
      notes: null,
      platform: 'async_video',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.mai-token.com',
        model_mapping: {
          'sdj-2.0': 'sdj-2.0',
          'sdj-2.0-fast': 'sdj-2.0-fast'
        }
      },
      credentials_status: {
        has_api_key: true
      },
      extra: {
        async_config: {
          artifact_delivery_mode: 'follow_global'
        }
      },
      proxy_id: null,
      concurrency: 5,
      priority: 50,
      rate_multiplier: 1,
      status: 'active',
      error_message: null,
      last_used_at: null,
      expires_at: null,
      auto_pause_on_expired: false,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      schedulable: true,
      group_ids: [11]
    }

    const wrapper = mountModal({ account: legacyAccount })

    // 旧 sdj-* 键自动识别并回显勾选对应的 seedance-* 标准名
    expect((wrapper.get('[data-testid="async-model-checkbox-seedance-2.0"]').element as HTMLInputElement).checked).toBe(true)
    expect((wrapper.get('[data-testid="async-model-checkbox-seedance-2.0-fast"]').element as HTMLInputElement).checked).toBe(true)
    expect((wrapper.get('[data-testid="async-model-checkbox-seedance-2.6"]').element as HTMLInputElement).checked).toBe(false)

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(updateAccountMock).toHaveBeenCalledTimes(1)
    expect(updateAccountMock.mock.calls[0][1].credentials.model_mapping).toEqual({
      'seedance-2.0': 'sdj-2.0',
      'seedance-2.0-fast': 'sdj-2.0-fast'
    })
  })

  it('creates a newtoken async_video account with 7 Seedance official mappings, baseUrl smart reset, token-billing hint, and custom advanced mapping override', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    expect(wrapper.find('[data-testid="async-video-upstream-adapter"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-newtoken-token-billing-hint"]').exists()).toBe(false)

    // 从 default（Maitoken）切换为 newtoken（NewToken）：清空默认 api.mai-token.com 并切换 placeholder
    await wrapper.get('[data-testid="async-video-upstream-adapter-newtoken"]').trigger('click')
    const baseUrlInput = wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement
    expect(baseUrlInput.value).toBe('')
    expect(baseUrlInput.placeholder).toBe('https://api.newtoken.club')
    expect(wrapper.find('[data-testid="async-newtoken-token-billing-hint"]').exists()).toBe(true)

    // 切回 default 且 baseUrl 为空时自动恢复默认 api.mai-token.com
    await wrapper.get('[data-testid="async-video-upstream-adapter-default"]').trigger('click')
    expect(baseUrlInput.value).toBe('https://api.mai-token.com')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(10)

    // 再次切换为 newtoken：预设模型聚焦为 7 款 Seedance，提示官方 doubao-seedance-* 映射
    await wrapper.get('[data-testid="async-video-upstream-adapter-newtoken"]').trigger('click')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(7)
    expect(wrapper.find('[data-testid="async-model-checkbox-happywan"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-model-checkbox-muse-video-2.0"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.0"]').text()).toContain(
      'doubao-seedance-2-0-260128'
    )
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.6"]').text()).toContain(
      'doubao-seedance-2-6-261215'
    )

    // 展开高级模型映射并自定义其中一款模型的上游 ID
    await wrapper.get('[data-testid="async-advanced-mapping-toggle"]').trigger('click')
    await wrapper
      .get('[data-testid="async-upstream-mapping-input-seedance-2.0"]')
      .setValue('doubao-seedance-2-0-custom')
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.0"]').text()).toContain(
      'doubao-seedance-2-0-custom'
    )

    await wrapper.get('[data-testid="async-account-name"]').setValue('NewToken Seedance #1')
    await wrapper.get('[data-testid="async-account-base-url"]').setValue('https://api.newtoken.club')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-newtoken-secret')

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const payload = createAccountMock.mock.calls[0][0]
    expect(payload.credentials.base_url).toBe('https://api.newtoken.club')
    expect(payload.credentials.model_mapping).toEqual({
      'seedance-2.6-flash': 'doubao-seedance-2-6-flash-261215',
      'seedance-2.6': 'doubao-seedance-2-6-261215',
      'seedance-2.5': 'doubao-seedance-2-5-260628',
      'seedance-2.5-flash': 'doubao-seedance-2-5-flash-261115',
      'seedance-2.0': 'doubao-seedance-2-0-custom',
      'seedance-2.0-fast': 'doubao-seedance-2-0-fast-260128',
      'seedance-2.0-mini': 'doubao-seedance-2-0-mini-260615'
    })
    expect(payload.extra.async_config).toEqual({
      upstream_adapter: 'newtoken',
      artifact_delivery_mode: 'follow_global',
      model_resolutions: DEFAULT_ALL_SEEDANCE_RESOLUTIONS
    })
  })

  it('hydrates existing newtoken account and syncs model mappings with notice when switching adapter on edit', async () => {
    const newtokenAccount: Account = {
      id: 404,
      name: 'Existing NewToken Account',
      notes: null,
      platform: 'async_video',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.newtoken.club',
        model_mapping: {
          'doubao-seedance-2-6-261215': 'doubao-seedance-2-6-261215',
          'seedance-2.5': 'doubao-seedance-2-5-260628'
        }
      },
      credentials_status: {
        has_api_key: true
      },
      extra: {
        async_config: {
          upstream_adapter: 'newtoken',
          artifact_delivery_mode: 'passthrough'
        }
      },
      proxy_id: null,
      concurrency: 10,
      priority: 50,
      rate_multiplier: 1,
      status: 'active',
      error_message: null,
      last_used_at: null,
      expires_at: null,
      auto_pause_on_expired: false,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      schedulable: true,
      group_ids: [11]
    }

    const wrapper = mountModal({ account: newtokenAccount })

    // 正确回显 newtoken 适配器与 7 款 Seedance 预设，自动归一化 doubao-seedance-*
    expect(
      wrapper.get('[data-testid="async-video-upstream-adapter-newtoken"]').attributes('aria-pressed')
    ).toBe('true')
    expect(wrapper.find('[data-testid="async-newtoken-token-billing-hint"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-adapter-switched-hint"]').exists()).toBe(false)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-seedance-2.6"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-seedance-2.5"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.6"]').text()).toContain(
      'doubao-seedance-2-6-261215'
    )

    // 编辑态切换适配器至 default：给出映射同步提示并将选中模型映射更新为 sdj-*
    await wrapper.get('[data-testid="async-video-upstream-adapter-default"]').trigger('click')
    expect(wrapper.find('[data-testid="async-adapter-switched-hint"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.6"]').text()).toContain(
      'sdj-2.6'
    )
    expect(wrapper.get('[data-testid="async-model-upstream-hint-seedance-2.5"]').text()).toContain(
      'sdj-2.5'
    )

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(updateAccountMock).toHaveBeenCalledTimes(1)
    const updatePayload = updateAccountMock.mock.calls[0][1]
    expect(updatePayload.extra.async_config).toEqual({
      upstream_adapter: 'default',
      artifact_delivery_mode: 'passthrough',
      model_resolutions: {
        'seedance-2.6': ['720p', '1080p', '4k'],
        'seedance-2.5': ['480p', '720p', '1080p', '4k']
      }
    })
    expect(updatePayload.credentials.model_mapping).toEqual({
      'seedance-2.6': 'sdj-2.6',
      'seedance-2.5': 'sdj-2.5'
    })
  })

  it('creates an oairegbox async_video account with muse-video-2.0 focus, smart baseUrl switching, and muse hint', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    const adapterSection = wrapper.get('[data-testid="async-video-upstream-adapter"]')
    expect(adapterSection.findAll('[data-testid^="async-video-upstream-adapter-"]')).toHaveLength(3)
    expect(wrapper.find('[data-testid="async-oairegbox-muse-hint"]').exists()).toBe(false)

    const baseUrlInput = wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement
    expect(baseUrlInput.value).toBe('https://api.mai-token.com')

    // 1. 从 default 切换为 oairegbox：自动切换 Base URL/placeholder、聚焦并勾选 muse-video-2.0、展示提示条
    await wrapper.get('[data-testid="async-video-upstream-adapter-oairegbox"]').trigger('click')
    expect(
      wrapper.get('[data-testid="async-video-upstream-adapter-oairegbox"]').attributes('aria-pressed')
    ).toBe('true')
    expect(baseUrlInput.value).toBe('https://api.oairegbox.cc')
    expect(baseUrlInput.placeholder).toBe('https://api.oairegbox.cc')
    expect(wrapper.find('[data-testid="async-oairegbox-muse-hint"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-newtoken-token-billing-hint"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-muse-video-2.0"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(wrapper.find('[data-testid="async-model-checkbox-seedance-2.0"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-model-upstream-hint-muse-video-2.0"]').exists()).toBe(false)

    // 2. 切回 default：若仍为 https://api.oairegbox.cc 则恢复 https://api.mai-token.com 与全量 10 款预设模型
    await wrapper.get('[data-testid="async-video-upstream-adapter-default"]').trigger('click')
    expect(baseUrlInput.value).toBe('https://api.mai-token.com')
    expect(baseUrlInput.placeholder).toBe('https://api.mai-token.com')
    expect(wrapper.find('[data-testid="async-oairegbox-muse-hint"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(10)

    // 3. 从 newtoken（带默认 https://api.newtoken.club）切到 oairegbox：自动切换为 https://api.oairegbox.cc 并聚焦 muse-video-2.0
    await wrapper.get('[data-testid="async-video-upstream-adapter-newtoken"]').trigger('click')
    await wrapper.get('[data-testid="async-account-base-url"]').setValue('https://api.newtoken.club')
    await wrapper.get('[data-testid="async-video-upstream-adapter-oairegbox"]').trigger('click')
    expect(baseUrlInput.value).toBe('https://api.oairegbox.cc')
    expect(baseUrlInput.placeholder).toBe('https://api.oairegbox.cc')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-muse-video-2.0"]').element as HTMLInputElement).checked
    ).toBe(true)

    // 4. 提交创建：保存 upstream_adapter: 'oairegbox' 与 muse-video-2.0 -> muse-video-2.0 映射
    await wrapper.get('[data-testid="async-account-name"]').setValue('Oairegbox Muse #1')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-oairegbox-secret')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const payload = createAccountMock.mock.calls[0][0]
    expect(payload.platform).toBe('async_video')
    expect(payload.type).toBe('apikey')
    expect(payload.name).toBe('Oairegbox Muse #1')
    expect(payload.credentials).toEqual({
      base_url: 'https://api.oairegbox.cc',
      api_key: 'sk-oairegbox-secret',
      model_mapping: {
        'muse-video-2.0': 'muse-video-2.0'
      }
    })
    expect(payload.extra.async_config).toEqual({
      upstream_adapter: 'oairegbox',
      artifact_delivery_mode: 'follow_global'
    })
  })

  it('preserves custom baseUrl when switching to oairegbox in create mode', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    await wrapper.get('[data-testid="async-account-base-url"]').setValue('https://custom-proxy.example.com')
    await wrapper.get('[data-testid="async-video-upstream-adapter-oairegbox"]').trigger('click')
    const baseUrlInput = wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement
    expect(baseUrlInput.value).toBe('https://custom-proxy.example.com')
    expect(baseUrlInput.placeholder).toBe('https://api.oairegbox.cc')
  })

  it('hydrates existing oairegbox account on edit and saves upstream_adapter oairegbox', async () => {
    const oairegboxAccount: Account = {
      id: 505,
      name: 'Existing Oairegbox Muse',
      notes: 'muse pool',
      platform: 'async_video',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.oairegbox.cc',
        model_mapping: {
          'muse-video-2.0': 'muse-video-2.0'
        }
      },
      credentials_status: {
        has_api_key: true
      },
      extra: {
        async_config: {
          upstream_adapter: 'oairegbox',
          artifact_delivery_mode: 'passthrough'
        }
      },
      proxy_id: null,
      concurrency: 8,
      priority: 30,
      rate_multiplier: 1,
      status: 'active',
      error_message: null,
      last_used_at: null,
      expires_at: null,
      auto_pause_on_expired: false,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      schedulable: true,
      group_ids: [11]
    }

    const wrapper = mountModal({ account: oairegboxAccount })

    expect(
      wrapper.get('[data-testid="async-video-upstream-adapter-oairegbox"]').attributes('aria-pressed')
    ).toBe('true')
    expect(wrapper.find('[data-testid="async-oairegbox-muse-hint"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-newtoken-token-billing-hint"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-adapter-switched-hint"]').exists()).toBe(false)
    const baseUrlInput = wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement
    expect(baseUrlInput.value).toBe('https://api.oairegbox.cc')
    expect(baseUrlInput.placeholder).toBe('https://api.oairegbox.cc')
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-muse-video-2.0"]').element as HTMLInputElement).checked
    ).toBe(true)

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(updateAccountMock).toHaveBeenCalledTimes(1)
    expect(updateAccountMock.mock.calls[0][0]).toBe(505)
    const updatePayload = updateAccountMock.mock.calls[0][1]
    expect(updatePayload.credentials).toEqual({
      base_url: 'https://api.oairegbox.cc',
      model_mapping: {
        'muse-video-2.0': 'muse-video-2.0'
      }
    })
    expect(updatePayload.extra.async_config).toEqual({
      upstream_adapter: 'oairegbox',
      artifact_delivery_mode: 'passthrough'
    })
  })

  it('creates an oairegbox async_image account with muse-image-2.0 focus, smart baseUrl switching, custom URL preservation, and muse image hint', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_image' })

    const adapterSection = wrapper.get('[data-testid="async-image-upstream-adapter"]')
    expect(adapterSection.findAll('[data-testid^="async-image-upstream-adapter-"]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="async-oairegbox-muse-image-hint"]').exists()).toBe(false)

    const baseUrlInput = wrapper.get('[data-testid="async-account-base-url"]').element as HTMLInputElement
    expect(baseUrlInput.value).toBe('https://api.mai-token.com')
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-seedream-5.5"]').element as HTMLInputElement).checked
    ).toBe(true)

    // 1. 切换为 oairegbox：聚焦 muse-image-2.0、自动切换 Base URL 为 https://api.oairegbox.cc、展示提示条
    await wrapper.get('[data-testid="async-image-upstream-adapter-oairegbox"]').trigger('click')
    expect(
      wrapper.get('[data-testid="async-image-upstream-adapter-oairegbox"]').attributes('aria-pressed')
    ).toBe('true')
    expect(baseUrlInput.value).toBe('https://api.oairegbox.cc')
    expect(baseUrlInput.placeholder).toBe('https://api.oairegbox.cc')
    expect(wrapper.find('[data-testid="async-oairegbox-muse-image-hint"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-muse-image-2.0"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(wrapper.find('[data-testid="async-model-checkbox-seedream-5.5"]').exists()).toBe(false)

    // 2. 切回 default：恢复 seedream-5.5 与 https://api.mai-token.com
    await wrapper.get('[data-testid="async-image-upstream-adapter-default"]').trigger('click')
    expect(baseUrlInput.value).toBe('https://api.mai-token.com')
    expect(baseUrlInput.placeholder).toBe('https://api.mai-token.com')
    expect(wrapper.find('[data-testid="async-oairegbox-muse-image-hint"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid^="async-model-checkbox-"]')).toHaveLength(1)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-seedream-5.5"]').element as HTMLInputElement).checked
    ).toBe(true)

    // 3. 自定义 Base URL 不被切换覆盖
    await wrapper.get('[data-testid="async-account-base-url"]').setValue('https://custom-img-proxy.example.com')
    await wrapper.get('[data-testid="async-image-upstream-adapter-oairegbox"]').trigger('click')
    expect(baseUrlInput.value).toBe('https://custom-img-proxy.example.com')
    expect(baseUrlInput.placeholder).toBe('https://api.oairegbox.cc')

    // 4. 提交创建：保存 upstream_adapter: 'oairegbox' 与 muse-image-2.0 -> muse-image-2.0
    await wrapper.get('[data-testid="async-account-base-url"]').setValue('https://api.oairegbox.cc')
    await wrapper.get('[data-testid="async-account-name"]').setValue('Oairegbox Muse Image #1')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-muse-img-secret')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    const payload = createAccountMock.mock.calls[0][0]
    expect(payload.platform).toBe('async_image')
    expect(payload.credentials).toEqual({
      base_url: 'https://api.oairegbox.cc',
      api_key: 'sk-muse-img-secret',
      model_mapping: {
        'muse-image-2.0': 'muse-image-2.0'
      }
    })
    expect(payload.extra.async_config).toEqual({
      upstream_adapter: 'oairegbox',
      artifact_delivery_mode: 'follow_global'
    })
  })

  it('hydrates existing oairegbox async_image account on edit and saves upstream_adapter oairegbox', async () => {
    const oairegboxImageAccount: Account = {
      id: 606,
      name: 'Existing Muse Image',
      notes: 'muse image pool',
      platform: 'async_image',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.oairegbox.cc',
        model_mapping: {
          'muse-image-2': 'muse-image-2.0'
        }
      },
      credentials_status: {
        has_api_key: true
      },
      extra: {
        async_config: {
          upstream_adapter: 'oairegbox',
          artifact_delivery_mode: 'passthrough'
        }
      },
      proxy_id: null,
      concurrency: 10,
      priority: 40,
      rate_multiplier: 1,
      status: 'active',
      error_message: null,
      last_used_at: null,
      expires_at: null,
      auto_pause_on_expired: false,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      schedulable: true,
      group_ids: [13]
    }

    const wrapper = mountModal({ account: oairegboxImageAccount })

    expect(wrapper.find('[data-testid="async-image-upstream-adapter"]').exists()).toBe(true)
    expect(
      wrapper.get('[data-testid="async-image-upstream-adapter-oairegbox"]').attributes('aria-pressed')
    ).toBe('true')
    expect(wrapper.find('[data-testid="async-oairegbox-muse-image-hint"]').exists()).toBe(true)
    expect(
      (wrapper.get('[data-testid="async-model-checkbox-muse-image-2.0"]').element as HTMLInputElement).checked
    ).toBe(true)

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(updateAccountMock).toHaveBeenCalledTimes(1)
    expect(updateAccountMock.mock.calls[0][0]).toBe(606)
    const updatePayload = updateAccountMock.mock.calls[0][1]
    expect(updatePayload.credentials).toEqual({
      base_url: 'https://api.oairegbox.cc',
      model_mapping: {
        'muse-image-2.0': 'muse-image-2.0'
      }
    })
    expect(updatePayload.extra.async_config).toEqual({
      upstream_adapter: 'oairegbox',
      artifact_delivery_mode: 'passthrough'
    })
  })

  it('exposes accurate SEEDANCE_MODEL_RESOLUTIONS catalog and alias-aware helper', () => {
    expect(SEEDANCE_MODEL_RESOLUTIONS).toEqual(DEFAULT_ALL_SEEDANCE_RESOLUTIONS)
    expect(getSeedanceModelResolutions('seedance-2.6-flash')).toEqual(['480p', '720p', '1080p'])
    expect(getSeedanceModelResolutions('doubao-seedance-2-6-flash-261215')).toEqual(['480p', '720p', '1080p'])
    expect(getSeedanceModelResolutions('sdj-2.6-flash')).toEqual(['480p', '720p', '1080p'])
    expect(getSeedanceModelResolutions('seedance-2.6')).toEqual(['720p', '1080p', '4k'])
    expect(getSeedanceModelResolutions('doubao-seedance-2-6-261215')).toEqual(['720p', '1080p', '4k'])
    expect(getSeedanceModelResolutions('sdj-2.5-flash')).toEqual(['480p', '720p'])
    expect(getSeedanceModelResolutions('muse-video-2.0')).toEqual([])
    expect(getSeedanceModelResolutions('happywan')).toEqual([])
  })

  it('configures per-model Seedance resolutions on default and newtoken video accounts and submits exact model_resolutions', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    // 默认 adapter 展示 7 款 Seedance 分辨率行
    expect(wrapper.find('[data-testid="async-seedance-resolutions-panel"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid^="async-seedance-resolution-row-"]')).toHaveLength(7)

    // 单独为 default 账号调整 seedance-2.6（取消 4k -> 仅 720p/1080p）与 seedance-2.0（仅 720p）
    await wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-4k"]').trigger('click')
    await wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.0-480p"]').trigger('click')
    await wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.0-1080p"]').trigger('click')
    await wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.0-4k"]').trigger('click')

    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-4k"]').attributes('aria-pressed')
    ).toBe('false')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-720p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-1080p"]').attributes('aria-pressed')
    ).toBe('true')

    await wrapper.get('[data-testid="async-account-name"]').setValue('Seedance Default Custom Res')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-default-res')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0].extra.async_config.model_resolutions).toEqual({
      'seedance-2.6-flash': ['480p', '720p', '1080p'],
      'seedance-2.6': ['720p', '1080p'],
      'seedance-2.5': ['480p', '720p', '1080p', '4k'],
      'seedance-2.5-flash': ['480p', '720p'],
      'seedance-2.0': ['720p'],
      'seedance-2.0-fast': ['480p', '720p'],
      'seedance-2.0-mini': ['480p', '720p']
    })

    // 切换到 newtoken 适配器同样支持独立配置分辨率并精准提交
    createAccountMock.mockClear()
    await wrapper.get('[data-testid="async-video-upstream-adapter-newtoken"]').trigger('click')
    expect(wrapper.find('[data-testid="async-seedance-resolutions-panel"]').exists()).toBe(true)
    await wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.5-4k"]').trigger('click')
    await wrapper.get('[data-testid="async-account-base-url"]').setValue('https://api.newtoken.club')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0].extra.async_config).toEqual({
      upstream_adapter: 'newtoken',
      artifact_delivery_mode: 'follow_global',
      model_resolutions: {
        'seedance-2.6-flash': ['480p', '720p', '1080p'],
        'seedance-2.6': ['720p', '1080p'],
        'seedance-2.5': ['480p', '720p', '1080p'],
        'seedance-2.5-flash': ['480p', '720p'],
        'seedance-2.0': ['720p'],
        'seedance-2.0-fast': ['480p', '720p'],
        'seedance-2.0-mini': ['480p', '720p']
      }
    })
  })

  it('applies 720p-only and select-all quick actions across all selected Seedance models', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    await wrapper.get('[data-testid="async-seedance-resolutions-720p-only"]').trigger('click')
    for (const model of Object.keys(DEFAULT_ALL_SEEDANCE_RESOLUTIONS)) {
      for (const res of DEFAULT_ALL_SEEDANCE_RESOLUTIONS[model]) {
        const expected = res === '720p' ? 'true' : 'false'
        expect(
          wrapper
            .get(`[data-testid="async-seedance-resolution-toggle-${model}-${res}"]`)
            .attributes('aria-pressed')
        ).toBe(expected)
      }
    }

    await wrapper.get('[data-testid="async-account-name"]').setValue('Seedance 720p Pool')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-720p-only')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0].extra.async_config.model_resolutions).toEqual({
      'seedance-2.6-flash': ['720p'],
      'seedance-2.6': ['720p'],
      'seedance-2.5': ['720p'],
      'seedance-2.5-flash': ['720p'],
      'seedance-2.0': ['720p'],
      'seedance-2.0-fast': ['720p'],
      'seedance-2.0-mini': ['720p']
    })

    // 点击全部启用恢复全部规格分辨率
    createAccountMock.mockClear()
    await wrapper.get('[data-testid="async-seedance-resolutions-select-all"]').trigger('click')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0].extra.async_config.model_resolutions).toEqual(
      DEFAULT_ALL_SEEDANCE_RESOLUTIONS
    )
  })

  it('prevents unchecking the last remaining resolution for a Seedance model and resets newly re-checked models to full resolutions', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    // 一键仅 720p 后，每个模型都只剩 1 个分辨率
    await wrapper.get('[data-testid="async-seedance-resolutions-720p-only"]').trigger('click')

    // 尝试取消 seedance-2.6-flash 唯一剩余的 720p：应被阻止并给出提示
    const lastBtn = wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-flash-720p"]')
    await lastBtn.trigger('click')

    expect(lastBtn.attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="async-seedance-resolutions-min-hint"]').exists()).toBe(true)
    expect(showWarningMock).toHaveBeenCalledWith(
      'admin.accounts.asyncAccount.seedanceResolutions.minOneRequired'
    )

    // 取消勾选 seedance-2.6 模型后，对应分辨率行消失；再次勾选时恢复为全部分辨率，其余模型仍维持仅 720p
    await wrapper.get('[data-testid="async-model-checkbox-seedance-2.6"]').setValue(false)
    expect(wrapper.find('[data-testid="async-seedance-resolution-row-seedance-2.6"]').exists()).toBe(false)

    await wrapper.get('[data-testid="async-model-checkbox-seedance-2.6"]').setValue(true)
    expect(wrapper.find('[data-testid="async-seedance-resolution-row-seedance-2.6"]').exists()).toBe(true)
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-720p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-1080p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-4k"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-flash-1080p"]').attributes('aria-pressed')
    ).toBe('false')
  })

  it('hydrates existing model_resolutions with alias keys, invalid resolution filtering, and full-selection fallback for unconfigured Seedance models', async () => {
    const existingAccount: Account = {
      id: 707,
      name: 'Partial Resolution Seedance Account',
      notes: null,
      platform: 'async_video',
      type: 'apikey',
      credentials: {
        base_url: 'https://api.newtoken.club',
        model_mapping: {
          'seedance-2.6': 'doubao-seedance-2-6-261215',
          'seedance-2.6-flash': 'doubao-seedance-2-6-flash-261215',
          'seedance-2.0': 'doubao-seedance-2-0-260128',
          'seedance-2.5': 'doubao-seedance-2-5-260628'
        }
      },
      credentials_status: {
        has_api_key: true
      },
      extra: {
        async_config: {
          upstream_adapter: 'newtoken',
          artifact_delivery_mode: 'follow_global',
          model_resolutions: {
            // 火山官方别名 + 乱序大写 + 非法分辨率 480p（seedance-2.6 不支持 480p）
            'doubao-seedance-2-6-261215': ['1080P', '480p', '720p'],
            // 旧 sdj 别名
            'sdj-2.0': ['720p'],
            // 全是非法分辨率时应回落全选（seedance-2.6-flash 支持 480p/720p/1080p，不支持 4k/8k）
            'seedance-2.6-flash': ['4k', '8k'],
            // 未选中的模型不应进入提交结果
            'seedance-2.0-mini': ['480p']
          }
        }
      },
      proxy_id: null,
      concurrency: 10,
      priority: 50,
      rate_multiplier: 1,
      status: 'active',
      error_message: null,
      last_used_at: null,
      expires_at: null,
      auto_pause_on_expired: false,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
      schedulable: true,
      group_ids: [11]
    }

    const wrapper = mountModal({ account: existingAccount })

    expect(wrapper.find('[data-testid="async-seedance-resolutions-panel"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid^="async-seedance-resolution-row-"]')).toHaveLength(4)

    // seedance-2.6 回显 720p + 1080p，不勾选 4k
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-720p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-1080p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-4k"]').attributes('aria-pressed')
    ).toBe('false')

    // seedance-2.0 回显仅 720p
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.0-720p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.0-480p"]').attributes('aria-pressed')
    ).toBe('false')

    // seedance-2.6-flash（全非法回落）与 seedance-2.5（未配置回落）默认全选
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-flash-480p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-flash-720p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.6-flash-1080p"]').attributes('aria-pressed')
    ).toBe('true')
    expect(
      wrapper.find('[data-testid="async-seedance-resolution-toggle-seedance-2.6-flash-4k"]').exists()
    ).toBe(false)
    expect(
      wrapper.get('[data-testid="async-seedance-resolution-toggle-seedance-2.5-4k"]').attributes('aria-pressed')
    ).toBe('true')

    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(updateAccountMock).toHaveBeenCalledTimes(1)
    expect(updateAccountMock.mock.calls[0][1].extra.async_config).toEqual({
      upstream_adapter: 'newtoken',
      artifact_delivery_mode: 'follow_global',
      model_resolutions: {
        'seedance-2.6': ['720p', '1080p'],
        'seedance-2.6-flash': ['480p', '720p', '1080p'],
        'seedance-2.0': ['720p'],
        'seedance-2.5': ['480p', '720p', '1080p', '4k']
      }
    })
  })

  it('hides Seedance resolution panel and omits model_resolutions when switching to oairegbox (muse-video-2.0 only)', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    expect(wrapper.find('[data-testid="async-seedance-resolutions-panel"]').exists()).toBe(true)

    await wrapper.get('[data-testid="async-video-upstream-adapter-oairegbox"]').trigger('click')
    expect(wrapper.find('[data-testid="async-seedance-resolutions-panel"]').exists()).toBe(false)

    await wrapper.get('[data-testid="async-account-name"]').setValue('Muse Only Video')
    await wrapper.get('[data-testid="async-account-api-key"]').setValue('sk-muse-only')
    await wrapper.get('#async-account-form').trigger('submit')
    await flushPromises()

    expect(createAccountMock).toHaveBeenCalledTimes(1)
    expect(createAccountMock.mock.calls[0][0].extra.async_config).toEqual({
      upstream_adapter: 'oairegbox',
      artifact_delivery_mode: 'follow_global'
    })
    expect('model_resolutions' in createAccountMock.mock.calls[0][0].extra.async_config).toBe(false)

    // 切回 default 后重新展示并默认全选
    await wrapper.get('[data-testid="async-video-upstream-adapter-default"]').trigger('click')
    expect(wrapper.find('[data-testid="async-seedance-resolutions-panel"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid^="async-seedance-resolution-row-"]')).toHaveLength(7)
  })
})

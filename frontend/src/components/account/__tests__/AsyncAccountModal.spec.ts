import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import type { Account, AdminGroup } from '@/types'
import AsyncAccountModal from '../AsyncAccountModal.vue'

const { createAccountMock, updateAccountMock, showSuccessMock, showErrorMock } = vi.hoisted(() => ({
  createAccountMock: vi.fn(),
  updateAccountMock: vi.fn(),
  showSuccessMock: vi.fn(),
  showErrorMock: vi.fn()
}))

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
    showError: showErrorMock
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
      artifact_delivery_mode: 'passthrough'
    })
    expect(wrapper.emitted('created')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('switches across async_audio and async_image categories without pricing sections and submits credentials + artifact_delivery_mode', async () => {
    const wrapper = mountModal({ initialPlatform: 'async_video' })

    // 切换为音频账号
    await wrapper.get('[data-testid="async-platform-option-async_audio"]').trigger('click')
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

    // 再切换为图片账号并测试提交
    createAccountMock.mockClear()
    await wrapper.get('[data-testid="async-platform-option-async_image"]').trigger('click')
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
          artifact_delivery_mode: 'passthrough'
        }
      }
    })
    expect(Object.keys(createAccountMock.mock.calls[0][0].extra.async_config)).toEqual([
      'artifact_delivery_mode'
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
})

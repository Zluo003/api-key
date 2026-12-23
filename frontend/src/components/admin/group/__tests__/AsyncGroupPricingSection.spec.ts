import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import type {
  AsyncGroupAccountModelItem,
  AsyncGroupPricingConfig,
  AsyncMediaPlatform
} from '@/types'
import AsyncGroupPricingSection from '../AsyncGroupPricingSection.vue'
import {
  MUSE_IMAGE_20_IMAGE_PRICING_PRESET,
  SEEDANCE_OFFICIAL_TOKEN_PRICING_PRESETS,
  getImageModelReferencePreset,
  getVideoModelSupportedResolutions,
  getVideoModelTokenPricingPreset,
  isFlatPerImageModel,
  sanitizeAsyncGroupPricingConfig,
  validateAsyncGroupPricingConfig
} from '../asyncGroupPricing'

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

interface MountOptions {
  modelValue?: AsyncGroupPricingConfig | null
  groupId?: number | null
  syncedModels?: AsyncGroupAccountModelItem[]
  syncedAccountCount?: number
  loadingSyncedModels?: boolean
  syncError?: string | null
}

function mountSection(platform: AsyncMediaPlatform, options: MountOptions = {}) {
  return mount(AsyncGroupPricingSection, {
    props: {
      platform,
      modelValue: options.modelValue ?? null,
      groupId: options.groupId ?? null,
      syncedModels: options.syncedModels ?? [],
      syncedAccountCount: options.syncedAccountCount ?? 0,
      loadingSyncedModels: options.loadingSyncedModels ?? false,
      syncError: options.syncError ?? null
    },
    global: {
      stubs: {
        Icon: true
      }
    }
  })
}

function getLatestEmittedConfig(
  wrapper: ReturnType<typeof mountSection>
): AsyncGroupPricingConfig {
  const events = wrapper.emitted('update:modelValue')
  expect(events && events.length > 0).toBe(true)
  return events![events!.length - 1][0] as AsyncGroupPricingConfig
}

describe('AsyncGroupPricingSection', () => {
  it('renders per-model independent pricing without global default form in create mode and enforces model-specific resolution tiers', async () => {
    const wrapper = mountSection('async_video')

    expect(wrapper.find('[data-testid="async-group-video-pricing-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-no-accounts-hint"]').exists()).toBe(true)
    // 不再渲染整组统一默认价表单
    expect(wrapper.find('[data-testid="async-group-video-without-input-price"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-group-legacy-global-pricing"]').exists()).toBe(false)

    // 校验标准模型下拉列表包含 10 款标准名（+ 1 个空 placeholder option）
    const options = wrapper.findAll('[data-testid="async-group-preset-model-select"] option')
    expect(options).toHaveLength(11)
    const optionValues = options.slice(1).map((opt) => (opt.element as HTMLOptionElement).value)
    expect(optionValues).toEqual([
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

    // 添加 seedance-2.6：仅展示 720p / 1080p / 4k（不展示 480p）
    await wrapper.get('[data-testid="async-group-preset-model-select"]').setValue('seedance-2.6')
    await wrapper.get('[data-testid="async-group-add-preset-model"]').trigger('click')
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-res-row-480p"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-res-row-720p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-res-row-1080p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-res-row-4k"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.6"]').attributes('data-status')).toBe('unconfigured')

    // 点击卡片内 Seedance 2.6 预设按钮 -> 状态变为已定价
    await wrapper.get('[data-testid="async-group-model-seedance-2.6-preset-seedance-26"]').trigger('click')
    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.6"]').attributes('data-status')).toBe('configured')

    // 添加 seedance-2.6-flash：展示 480p / 720p / 1080p（不展示 4k）
    await wrapper.get('[data-testid="async-group-preset-model-select"]').setValue('seedance-2.6-flash')
    await wrapper.get('[data-testid="async-group-add-preset-model"]').trigger('click')
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-480p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-720p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-1080p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-4k"]').exists()).toBe(false)
    await wrapper.get('[data-testid="async-group-model-seedance-2.6-flash-preset-seedance-26-flash"]').trigger('click')
    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.6-flash"]').attributes('data-status')).toBe('configured')

    // 添加 happywan：仅展示 480p / 720p / 1080p，自动预选 output_plus_input
    await wrapper.get('[data-testid="async-group-preset-model-select"]').setValue('happywan')
    await wrapper.get('[data-testid="async-group-add-preset-model"]').trigger('click')
    expect(wrapper.find('[data-testid="async-group-model-happywan-res-row-480p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-happywan-res-row-720p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-happywan-res-row-1080p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-happywan-res-row-4k"]').exists()).toBe(false)
    expect(
      (wrapper.get('[data-testid="async-group-model-happywan-rule-output-plus-input"]').element as HTMLInputElement).checked
    ).toBe(true)
    // 仅为 happywan 填 720p 单价 -> 部分未定价
    await wrapper.get('[data-testid="async-group-model-happywan-res-720p-without"]').setValue('0.45')
    await wrapper.get('[data-testid="async-group-model-happywan-res-720p-with"]').setValue('0.9')
    expect(wrapper.get('[data-testid="async-group-model-status-happywan"]').attributes('data-status')).toBe('partial')

    // 添加 muse-video-2.0：仅展示 720p，自动预选 output_only，点击快捷预设一键填 ¥0.07/秒
    await wrapper.get('[data-testid="async-group-preset-model-select"]').setValue('muse-video-2.0')
    await wrapper.get('[data-testid="async-group-add-preset-model"]').trigger('click')
    expect(wrapper.find('[data-testid="async-group-model-muse-video-2.0-res-row-480p"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-group-model-muse-video-2.0-res-row-720p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-muse-video-2.0-res-row-1080p"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-group-model-muse-video-2.0-res-row-4k"]').exists()).toBe(false)
    expect(
      (wrapper.get('[data-testid="async-group-model-muse-video-2.0-rule-output-only"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(wrapper.get('[data-testid="async-group-model-status-muse-video-2.0"]').attributes('data-status')).toBe('unconfigured')
    await wrapper.get('[data-testid="async-group-model-muse-video-2.0-preset-muse-video-20"]').trigger('click')
    expect(wrapper.get('[data-testid="async-group-model-status-muse-video-2.0"]').attributes('data-status')).toBe('configured')

    // 添加未填价的自定义模型 -> 不污染 video_model_prices
    await wrapper.get('[data-testid="async-group-custom-model-input"]').setValue('custom-video-v1')
    await wrapper.get('[data-testid="async-group-add-custom-model"]').trigger('click')

    const latest = getLatestEmittedConfig(wrapper)
    expect(latest.video_pricing).toBeUndefined()
    expect(latest.video_model_prices).toEqual({
      'seedance-2.6': {
        without_video_input_price_per_sec: 0.338,
        with_video_input_price_per_sec: 0.494,
        video_input_duration_rule: 'output_only',
        resolution_prices: {
          '720p': { without_video_input_price_per_sec: 0.338, with_video_input_price_per_sec: 0.494 },
          '1080p': { without_video_input_price_per_sec: 1.235, with_video_input_price_per_sec: 2.47 },
          '4k': { without_video_input_price_per_sec: 1.95, with_video_input_price_per_sec: 3.9 }
        }
      },
      'seedance-2.6-flash': {
        without_video_input_price_per_sec: 0.078,
        with_video_input_price_per_sec: 0.156,
        video_input_duration_rule: 'output_only',
        resolution_prices: {
          '720p': { without_video_input_price_per_sec: 0.078, with_video_input_price_per_sec: 0.156 },
          '1080p': { without_video_input_price_per_sec: 0.351, with_video_input_price_per_sec: 0.689 }
        }
      },
      happywan: {
        video_input_duration_rule: 'output_plus_input',
        resolution_prices: {
          '720p': { without_video_input_price_per_sec: 0.45, with_video_input_price_per_sec: 0.9 }
        }
      },
      'muse-video-2.0': {
        without_video_input_price_per_sec: 0.07,
        with_video_input_price_per_sec: 0.07,
        video_input_duration_rule: 'output_only',
        resolution_prices: {
          '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 }
        }
      }
    })
    expect(latest.video_model_prices).not.toHaveProperty('custom-video-v1')

    // 移除 happywan 后从 payload 清除
    await wrapper.get('[data-testid="async-group-remove-model-happywan"]').trigger('click')
    expect(getLatestEmittedConfig(wrapper).video_model_prices).not.toHaveProperty('happywan')
  })

  it('auto-renders synced account model cards with account badges, exact resolutions, unmatched historical markers, and refresh trigger', async () => {
    const syncedModels: AsyncGroupAccountModelItem[] = [
      {
        model: 'seedance-2.0',
        upstream_model: 'sdj-2.0',
        account_count: 2,
        account_names: ['Video Acc A', 'Video Acc B'],
        resolutions: ['480p', '720p', '1080p', '4k'],
        default_duration_rule: 'output_only'
      },
      {
        model: 'seedance-2.0-fast',
        upstream_model: 'sdj-2.0-fast',
        account_count: 1,
        account_names: ['Video Acc A'],
        resolutions: ['480p', '720p'],
        default_duration_rule: 'output_only'
      }
    ]

    const initialConfig: AsyncGroupPricingConfig = {
      video_model_prices: {
        // 历史遗留 sdj-2.0 应标准化为 seedance-2.0
        'sdj-2.0': {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '480p': { without_video_input_price_per_sec: 0.1, with_video_input_price_per_sec: 0.2 },
            '720p': { without_video_input_price_per_sec: 0.2, with_video_input_price_per_sec: 0.4 },
            '1080p': { without_video_input_price_per_sec: 0.5, with_video_input_price_per_sec: 1.0 },
            '4k': { without_video_input_price_per_sec: 1.2, with_video_input_price_per_sec: 2.4 }
          }
        },
        // 当前账号已不包含的历史定价模型
        happywan: {
          video_input_duration_rule: 'output_plus_input',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.3, with_video_input_price_per_sec: 0.6 }
          }
        }
      }
    }

    const wrapper = mountSection('async_video', {
      groupId: 88,
      modelValue: initialConfig,
      syncedModels,
      syncedAccountCount: 2
    })

    // 同步状态条与未定价计数徽章
    expect(wrapper.get('[data-testid="async-group-sync-summary"]').text()).toContain('"accountCount":2')
    expect(wrapper.get('[data-testid="async-group-sync-summary"]').text()).toContain('"modelCount":2')
    expect(wrapper.get('[data-testid="async-group-unpriced-warning"]').text()).toContain('"count":1')

    // 账号数徽章 + tooltip 账号名
    const accBadge20 = wrapper.get('[data-testid="async-group-model-accounts-seedance-2.0"]')
    expect(accBadge20.text()).toContain('"count":2')
    expect(accBadge20.attributes('title')).toBe('Video Acc A, Video Acc B')
    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.0"]').attributes('data-status')).toBe('configured')

    // seedance-2.0-fast 仅展示 480p / 720p，且状态为未配置价格
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-480p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-720p"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-1080p"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-4k"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.0-fast"]').attributes('data-status')).toBe('unconfigured')

    // 历史模型 happywan 保留展示并标注「当前账号未包含」+ 移除按钮
    expect(wrapper.find('[data-testid="async-group-model-unmatched-happywan"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="async-group-remove-model-happywan"]').exists()).toBe(true)
    // 同步模型卡片本身没有移除按钮
    expect(wrapper.find('[data-testid="async-group-remove-model-seedance-2.0-fast"]').exists()).toBe(false)

    // 点击重新同步按钮触发 refresh-models 事件
    await wrapper.get('[data-testid="async-group-refresh-models-btn"]').trigger('click')
    expect(wrapper.emitted('refresh-models')).toHaveLength(1)

    // 为 seedance-2.0-fast 填写 480p 和 720p 单价（含显式 0 值）
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-480p-without"]').setValue('0')
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-480p-with"]').setValue('0.05')
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-720p-without"]').setValue('0.08')
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-720p-with"]').setValue('0.16')

    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.0-fast"]').attributes('data-status')).toBe('configured')
    expect(wrapper.find('[data-testid="async-group-all-priced-badge"]').exists()).toBe(true)

    const emitted = getLatestEmittedConfig(wrapper)
    expect(emitted.video_pricing).toBeUndefined()
    expect(emitted.video_model_prices?.['seedance-2.0-fast']).toEqual({
      video_input_duration_rule: 'output_only',
      resolution_prices: {
        '480p': { without_video_input_price_per_sec: 0, with_video_input_price_per_sec: 0.05 },
        '720p': { without_video_input_price_per_sec: 0.08, with_video_input_price_per_sec: 0.16 }
      }
    })
  })

  it('shows collapsible deprecated legacy global fallback pricing when present and lets admin clear it cleanly', async () => {
    const wrapper = mountSection('async_video', {
      groupId: 91,
      modelValue: {
        video_pricing: {
          without_video_input_price_per_sec: 0.35,
          with_video_input_price_per_sec: 0.6,
          video_input_duration_rule: 'output_only'
        },
        video_model_prices: {
          'seedance-2.6': {
            video_input_duration_rule: 'output_only',
            resolution_prices: {
              '720p': { without_video_input_price_per_sec: 0.338, with_video_input_price_per_sec: 0.494 }
            }
          }
        }
      }
    })

    expect(wrapper.find('[data-testid="async-group-legacy-global-pricing"]').exists()).toBe(true)
    await wrapper.get('[data-testid="async-group-clear-legacy-global-pricing"]').trigger('click')
    expect(wrapper.find('[data-testid="async-group-legacy-global-pricing"]').exists()).toBe(false)

    expect(getLatestEmittedConfig(wrapper)).toEqual({
      video_model_prices: {
        'seedance-2.6': {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.338, with_video_input_price_per_sec: 0.494 }
          }
        }
      }
    })
  })

  it('configures async_audio and async_image synced per-model pricing without generating global defaults', async () => {
    const audioWrapper = mountSection('async_audio', {
      groupId: 50,
      syncedAccountCount: 1,
      syncedModels: [
        {
          model: 'seed-audio-1.5',
          upstream_model: 'seed-audio-1.5',
          account_count: 1,
          account_names: ['Audio Acc #1']
        }
      ]
    })

    expect(audioWrapper.get('[data-testid="async-group-model-status-seed-audio-1.5"]').attributes('data-status')).toBe('unconfigured')
    await audioWrapper.get('[data-testid="async-group-audio-model-seed-audio-1.5-without"]').setValue('0.04')
    await audioWrapper.get('[data-testid="async-group-audio-model-seed-audio-1.5-with"]').setValue('0.12')
    expect(audioWrapper.get('[data-testid="async-group-model-status-seed-audio-1.5"]').attributes('data-status')).toBe('configured')
    expect(getLatestEmittedConfig(audioWrapper)).toEqual({
      audio_model_prices: {
        'seed-audio-1.5': {
          without_video_input_price_per_sec: 0.04,
          with_video_input_price_per_sec: 0.12
        }
      }
    })

    const imageWrapper = mountSection('async_image', {
      groupId: 60,
      syncedAccountCount: 2,
      syncedModels: [
        {
          model: 'seedream-5.5',
          upstream_model: 'seedream-5.5',
          account_count: 2,
          account_names: ['Image Acc #1', 'Image Acc #2']
        }
      ]
    })

    await imageWrapper.get('[data-testid="async-group-image-model-seedream-5.5-reference"]').setValue('0.01')
    await imageWrapper.get('[data-testid="async-group-image-model-seedream-5.5-1k"]').setValue('0.04')
    await imageWrapper.get('[data-testid="async-group-image-model-seedream-5.5-2k"]').setValue('0.12')
    await imageWrapper.get('[data-testid="async-group-image-model-seedream-5.5-default"]').setValue('0.05')
    await imageWrapper.get('[data-testid="async-group-image-model-seedream-5.5-layer"]').setValue('0.03')

    expect(getLatestEmittedConfig(imageWrapper)).toEqual({
      image_model_prices: {
        'seedream-5.5': {
          reference_image_price: 0.01,
          price_1k: 0.04,
          price_2k: 0.12,
          layer_price: 0.03,
          default_price: 0.05
        }
      }
    })
  })

  it('supports layer_price hydration (including explicit 0), status transitions, clear, legacy fallback, and negative validation', async () => {
    const wrapper = mountSection('async_image', {
      groupId: 61,
      syncedAccountCount: 1,
      syncedModels: [
        {
          model: 'seedream-5.5',
          upstream_model: 'seedream-5.5',
          account_count: 1,
          account_names: ['Image Acc #1']
        }
      ],
      modelValue: {
        image_pricing: {
          layer_price: 0.02
        },
        image_model_prices: {
          'seedream-5.5': {
            layer_price: 0
          }
        }
      }
    })

    // 仅配置 layer_price（含显式 0）：非 unconfigured（为 partial），且正确回显 '0'
    expect(wrapper.get('[data-testid="async-group-model-status-seedream-5.5"]').attributes('data-status')).toBe('partial')
    expect((wrapper.get('[data-testid="async-group-image-model-seedream-5.5-layer"]').element as HTMLInputElement).value).toBe('0')

    // 历史兜底区块仅因 layer_price 存在也会展示并正确回显
    expect(wrapper.find('[data-testid="async-group-legacy-global-pricing"]').exists()).toBe(true)
    expect((wrapper.get('[data-testid="async-group-legacy-image-layer"]').element as HTMLInputElement).value).toBe('0.02')

    const vm = wrapper.vm as unknown as { validate: () => boolean }
    expect(vm.validate()).toBe(true)

    // 负数 layer_price 拦截（模型卡片 & 历史兜底）
    await wrapper.get('[data-testid="async-group-image-model-seedream-5.5-layer"]').setValue('-0.01')
    expect(vm.validate()).toBe(false)
    await wrapper.get('[data-testid="async-group-image-model-seedream-5.5-layer"]').setValue('0')
    expect(vm.validate()).toBe(true)

    await wrapper.get('[data-testid="async-group-legacy-image-layer"]').setValue('-1')
    expect(vm.validate()).toBe(false)
    await wrapper.get('[data-testid="async-group-legacy-image-layer"]').setValue('0.02')
    expect(vm.validate()).toBe(true)

    // 清空模型定价会同步清空 layer_price，状态回到 unconfigured
    await wrapper.get('[data-testid="async-group-model-seedream-5.5-clear"]').trigger('click')
    expect(wrapper.get('[data-testid="async-group-model-status-seedream-5.5"]').attributes('data-status')).toBe('unconfigured')
    expect((wrapper.get('[data-testid="async-group-image-model-seedream-5.5-layer"]').element as HTMLInputElement).value).toBe('')
    expect(getLatestEmittedConfig(wrapper)).toEqual({
      image_pricing: {
        layer_price: 0.02
      }
    })

    // 一键清空历史兜底价会同步清除 legacy layer_price
    await wrapper.get('[data-testid="async-group-clear-legacy-global-pricing"]').trigger('click')
    expect(wrapper.find('[data-testid="async-group-legacy-global-pricing"]').exists()).toBe(false)
    expect(getLatestEmittedConfig(wrapper)).toEqual({})
  })

  it('validates negative inputs and sanitizes pricing helpers accurately', async () => {
    const wrapper = mountSection('async_video', {
      groupId: 70,
      syncedAccountCount: 1,
      syncedModels: [
        {
          model: 'seedance-2.0-fast',
          upstream_model: 'sdj-2.0-fast',
          account_count: 1,
          account_names: ['Acc 1'],
          resolutions: ['480p', '720p']
        }
      ]
    })

    const vm = wrapper.vm as unknown as { validate: () => boolean }
    expect(vm.validate()).toBe(true)

    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-720p-without"]').setValue('-0.5')
    expect(vm.validate()).toBe(false)

    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-720p-without"]').setValue('0')
    expect(vm.validate()).toBe(true)

    expect(getVideoModelSupportedResolutions('seedance-2.6')).toEqual(['720p', '1080p', '4k'])
    expect(getVideoModelSupportedResolutions('seedance-2.6-flash')).toEqual(['480p', '720p', '1080p'])
    expect(getVideoModelSupportedResolutions('seedance-2.0-fast')).toEqual(['480p', '720p'])
    expect(getVideoModelSupportedResolutions('happywan')).toEqual(['480p', '720p', '1080p'])
    expect(getVideoModelSupportedResolutions('muse-video-2.0')).toEqual(['720p'])
    expect(getVideoModelSupportedResolutions('custom-model')).toEqual(['480p', '720p', '1080p', '4k'])

    expect(
      sanitizeAsyncGroupPricingConfig('async_video', {
        video_model_prices: {
          'sdj-2.6': {
            video_input_duration_rule: 'output_only',
            resolution_prices: {
              '720p': { without_video_input_price_per_sec: 0.338 }
            }
          },
          'musevideo-2.0': {
            video_input_duration_rule: 'output_only',
            resolution_prices: {
              '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 }
            }
          },
          // 没有任何价格字段的条目应被清洗掉
          'seedance-2.0': {
            video_input_duration_rule: 'output_only'
          }
        },
        audio_pricing: {
          without_video_input_price_per_sec: 0.1
        }
      })
    ).toEqual({
      video_model_prices: {
        'seedance-2.6': {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.338 }
          }
        },
        'muse-video-2.0': {
          video_input_duration_rule: 'output_only',
          resolution_prices: {
            '720p': { without_video_input_price_per_sec: 0.07, with_video_input_price_per_sec: 0.07 }
          }
        }
      }
    })

    expect(
      sanitizeAsyncGroupPricingConfig('async_image', {
        image_pricing: {
          layer_price: 0
        },
        image_model_prices: {
          'seedream-5.5': {
            price_1k: 0.04,
            layer_price: 0
          }
        }
      })
    ).toEqual({
      image_pricing: {
        layer_price: 0
      },
      image_model_prices: {
        'seedream-5.5': {
          price_1k: 0.04,
          layer_price: 0
        }
      }
    })

    expect(
      validateAsyncGroupPricingConfig('async_image', {
        image_model_prices: {
          'seedream-5.5': {
            reference_image_price: -1,
            price_1k: 0.04
          }
        }
      })
    ).toBe(false)

    expect(
      validateAsyncGroupPricingConfig('async_image', {
        image_model_prices: {
          'seedream-5.5': {
            layer_price: -0.05
          }
        }
      })
    ).toBe(false)

    expect(
      validateAsyncGroupPricingConfig('async_image', {
        image_pricing: {
          layer_price: -0.1
        }
      })
    ).toBe(false)

    expect(
      validateAsyncGroupPricingConfig('async_image', {
        image_model_prices: {
          'seedream-5.5': {
            layer_price: 0
          }
        }
      })
    ).toBe(true)
  })

  it('supports per_token video billing mode, hides duration rules, fills exact official Seedance token presets, and isolates per_token from per_second payloads', async () => {
    const wrapper = mountSection('async_video')

    // 添加全部 7 款 Seedance 模型，逐个切换为按 Token 计费并点击「一键填入官方 Token 价」
    const seedanceModels = [
      'seedance-2.0',
      'seedance-2.0-fast',
      'seedance-2.0-mini',
      'seedance-2.5',
      'seedance-2.5-flash',
      'seedance-2.6',
      'seedance-2.6-flash'
    ] as const

    for (const model of seedanceModels) {
      await wrapper.get('[data-testid="async-group-preset-model-select"]').setValue(model)
      await wrapper.get('[data-testid="async-group-add-preset-model"]').trigger('click')
      const card = wrapper.get(`[data-testid="async-group-model-card-${model}"]`)

      // 默认按秒计费时显示时长规则，不显示 Token 输入框
      expect(card.find(`[data-testid="async-group-model-${model}-rule-output-only"]`).exists()).toBe(true)
      expect(card.find(`[data-testid="async-group-model-${model}-token-without"]`).exists()).toBe(false)

      // 切换为按 Token 计费：隐藏时长规则，展示默认单价、分辨率覆盖与官方 Token 价快捷按钮
      await card.get('[data-testid="video-billing-mode-per-token"]').trigger('click')
      expect(card.find(`[data-testid="async-group-model-${model}-rule-output-only"]`).exists()).toBe(false)
      expect(card.find(`[data-testid="async-group-model-${model}-rule-output-plus-input"]`).exists()).toBe(false)
      expect(card.find(`[data-testid="async-group-model-${model}-token-without"]`).exists()).toBe(true)
      expect(card.find(`[data-testid="async-group-model-${model}-token-with"]`).exists()).toBe(true)
      if (model === 'seedance-2.6-flash') {
        expect(card.find('[data-testid="async-group-model-seedance-2.6-flash-token-res-row-480p"]').exists()).toBe(true)
        expect(card.find('[data-testid="async-group-model-seedance-2.6-flash-token-res-row-720p"]').exists()).toBe(true)
        expect(card.find('[data-testid="async-group-model-seedance-2.6-flash-token-res-row-1080p"]').exists()).toBe(true)
        expect(card.find('[data-testid="async-group-model-seedance-2.6-flash-token-res-row-4k"]').exists()).toBe(false)
      }

      await card.get(`[data-testid="async-group-model-${model}-preset-official-token"]`).trigger('click')
      expect(card.get(`[data-testid="async-group-model-status-${model}"]`).attributes('data-status')).toBe('configured')
    }

    const latest = getLatestEmittedConfig(wrapper)
    expect(latest.video_model_prices).toEqual({
      'seedance-2.0': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 46,
        with_video_input_price_per_million_tokens: 28,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 46,
            with_video_input_price_per_million_tokens: 28
          }
        }
      },
      'seedance-2.0-fast': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 37,
        with_video_input_price_per_million_tokens: 22,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 37,
            with_video_input_price_per_million_tokens: 22
          }
        }
      },
      'seedance-2.0-mini': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 23,
        with_video_input_price_per_million_tokens: 14,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 23,
            with_video_input_price_per_million_tokens: 14
          }
        }
      },
      'seedance-2.5': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 70,
        with_video_input_price_per_million_tokens: 42,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 70,
            with_video_input_price_per_million_tokens: 42
          },
          '4k': {
            without_video_input_price_per_million_tokens: 31,
            with_video_input_price_per_million_tokens: 19
          }
        }
      },
      'seedance-2.5-flash': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 46,
        with_video_input_price_per_million_tokens: 28,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 46,
            with_video_input_price_per_million_tokens: 28
          }
        }
      },
      'seedance-2.6': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 70,
        with_video_input_price_per_million_tokens: 42,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 70,
            with_video_input_price_per_million_tokens: 42
          },
          '1080p': {
            without_video_input_price_per_million_tokens: 77,
            with_video_input_price_per_million_tokens: 46
          },
          '4k': {
            without_video_input_price_per_million_tokens: 31,
            with_video_input_price_per_million_tokens: 19
          }
        }
      },
      'seedance-2.6-flash': {
        billing_mode: 'per_token',
        without_video_input_price_per_million_tokens: 28,
        with_video_input_price_per_million_tokens: 17,
        resolution_prices: {
          '720p': {
            without_video_input_price_per_million_tokens: 28,
            with_video_input_price_per_million_tokens: 17
          },
          '1080p': {
            without_video_input_price_per_million_tokens: 25,
            with_video_input_price_per_million_tokens: 15
          }
        }
      }
    })

    // 非 Seedance 模型无官方 Token 预设按钮
    expect(getVideoModelTokenPricingPreset('happywan')).toBeNull()
    expect(Object.keys(SEEDANCE_OFFICIAL_TOKEN_PRICING_PRESETS)).toHaveLength(7)
  })

  it('hydrates per_token video pricing, validates negative token prices, and prevents cross-mode pollution when switching modes', async () => {
    const wrapper = mountSection('async_video', {
      groupId: 95,
      modelValue: {
        video_model_prices: {
          'doubao-seedance-2-6-261215': {
            billing_mode: 'per_token',
            without_video_input_price_per_million_tokens: 70,
            with_video_input_price_per_million_tokens: 42,
            resolution_prices: {
              '1080p': {
                without_video_input_price_per_million_tokens: 77,
                with_video_input_price_per_million_tokens: 46
              }
            }
          }
        }
      }
    })

    const card = wrapper.get('[data-testid="async-group-model-card-seedance-2.6"]')
    expect(card.get('[data-testid="video-billing-mode-per-token"]').attributes('aria-pressed')).toBe('true')
    expect((card.get('[data-testid="async-group-model-seedance-2.6-token-without"]').element as HTMLInputElement).value).toBe('70')
    expect((card.get('[data-testid="async-group-model-seedance-2.6-token-res-1080p-with"]').element as HTMLInputElement).value).toBe('46')

    const vm = wrapper.vm as unknown as { validate: () => boolean }
    expect(vm.validate()).toBe(true)

    await card.get('[data-testid="async-group-model-seedance-2.6-token-res-1080p-with"]').setValue('-5')
    expect(vm.validate()).toBe(false)
    await card.get('[data-testid="async-group-model-seedance-2.6-token-res-1080p-with"]').setValue('46')
    expect(vm.validate()).toBe(true)

    // 切换回按秒计费并填入按秒单价：序列化中绝不残留 billing_mode: 'per_token' 或 *_per_million_tokens
    await card.get('[data-testid="video-billing-mode-per-second"]').trigger('click')
    await card.get('[data-testid="async-group-model-seedance-2.6-res-720p-without"]').setValue('0.35')
    await card.get('[data-testid="async-group-model-seedance-2.6-res-720p-with"]').setValue('0.5')

    const switchedConfig = getLatestEmittedConfig(wrapper)
    expect(switchedConfig.video_model_prices?.['seedance-2.6']).toEqual({
      video_input_duration_rule: 'output_only',
      resolution_prices: {
        '720p': { without_video_input_price_per_sec: 0.35, with_video_input_price_per_sec: 0.5 }
      }
    })

    // sanitizeAsyncGroupPricingConfig 严格隔离 per_token 字段，剥离误混入的 per_sec / duration_rule
    expect(
      sanitizeAsyncGroupPricingConfig('async_video', {
        video_model_prices: {
          'seedance-2.5': {
            billing_mode: 'per_token',
            without_video_input_price_per_sec: 0.5,
            video_input_duration_rule: 'output_only',
            without_video_input_price_per_million_tokens: 70,
            with_video_input_price_per_million_tokens: 42,
            resolution_prices: {
              '4k': {
                without_video_input_price_per_sec: 1.5,
                without_video_input_price_per_million_tokens: 31,
                with_video_input_price_per_million_tokens: 19
              }
            }
          }
        }
      })
    ).toEqual({
      video_model_prices: {
        'seedance-2.5': {
          billing_mode: 'per_token',
          without_video_input_price_per_million_tokens: 70,
          with_video_input_price_per_million_tokens: 42,
          resolution_prices: {
            '4k': {
              without_video_input_price_per_million_tokens: 31,
              with_video_input_price_per_million_tokens: 19
            }
          }
        }
      }
    })

    expect(
      validateAsyncGroupPricingConfig('async_video', {
        video_model_prices: {
          'seedance-2.5': {
            billing_mode: 'per_token',
            without_video_input_price_per_million_tokens: -1
          }
        }
      })
    ).toBe(false)
  })

  it('renders flat per-image pricing card for muse-image-2.0 with ¥0.03 preset, hides 1K/2K/layer fields, and keeps seedream-5.5 intact', async () => {
    expect(isFlatPerImageModel('muse-image-2.0')).toBe(true)
    expect(isFlatPerImageModel('muse-image-2')).toBe(true)
    expect(isFlatPerImageModel('seedream-5.5')).toBe(false)
    expect(getImageModelReferencePreset('muse-image-2.0')).toEqual({
      key: 'museImage20',
      pricing: MUSE_IMAGE_20_IMAGE_PRICING_PRESET
    })
    expect(getImageModelReferencePreset('seedream-5.5')).toBeNull()

    const wrapper = mountSection('async_image', {
      groupId: 68,
      syncedAccountCount: 2,
      syncedModels: [
        {
          model: 'seedream-5.5',
          upstream_model: 'seedream-5.5',
          account_count: 1,
          account_names: ['Seedream Node']
        },
        {
          model: 'muse-image-2.0',
          upstream_model: 'muse-image-2.0',
          account_count: 1,
          account_names: ['Muse Image Node']
        }
      ]
    })

    // seedream-5.5 完整保留参考图 / 1K / 2K / 默认 / 图层拆解 5 字段，无 Muse 预设按钮
    const seedreamCard = wrapper.get('[data-testid="async-group-model-card-seedream-5.5"]')
    expect(seedreamCard.find('[data-testid="async-group-image-model-seedream-5.5-1k"]').exists()).toBe(true)
    expect(seedreamCard.find('[data-testid="async-group-image-model-seedream-5.5-2k"]').exists()).toBe(true)
    expect(seedreamCard.find('[data-testid="async-group-image-model-seedream-5.5-layer"]').exists()).toBe(true)
    expect(seedreamCard.find('[data-testid="async-group-model-seedream-5.5-preset-muse-image-20"]').exists()).toBe(false)

    // muse-image-2.0 仅展示按张单价与可选参考图单价，隐藏 1K / 2K / 图层拆解字段
    const museCard = wrapper.get('[data-testid="async-group-model-card-muse-image-2.0"]')
    expect(museCard.find('[data-testid="async-group-image-model-muse-image-2.0-default"]').exists()).toBe(true)
    expect(museCard.find('[data-testid="async-group-image-model-muse-image-2.0-reference"]').exists()).toBe(true)
    expect(museCard.find('[data-testid="async-group-image-model-muse-image-2.0-1k"]').exists()).toBe(false)
    expect(museCard.find('[data-testid="async-group-image-model-muse-image-2.0-2k"]').exists()).toBe(false)
    expect(museCard.find('[data-testid="async-group-image-model-muse-image-2.0-layer"]').exists()).toBe(false)
    expect(museCard.get('[data-testid="async-group-model-status-muse-image-2.0"]').attributes('data-status')).toBe('unconfigured')

    // 点击一键预设填充 default_price: 0.03, reference_image_price: 0
    await museCard.get('[data-testid="async-group-model-muse-image-2.0-preset-muse-image-20"]').trigger('click')
    expect(museCard.get('[data-testid="async-group-model-status-muse-image-2.0"]').attributes('data-status')).toBe('configured')
    expect(
      (museCard.get('[data-testid="async-group-image-model-muse-image-2.0-default"]').element as HTMLInputElement).value
    ).toBe('0.03')
    expect(
      (museCard.get('[data-testid="async-group-image-model-muse-image-2.0-reference"]').element as HTMLInputElement).value
    ).toBe('0')

    expect(getLatestEmittedConfig(wrapper)).toEqual({
      image_model_prices: {
        'muse-image-2.0': {
          default_price: 0.03,
          reference_image_price: 0
        }
      }
    })

    // sanitize 会归一化 muse-image-2 -> muse-image-2.0 并过滤不适用的 1K/2K/layer 字段
    expect(
      sanitizeAsyncGroupPricingConfig('async_image', {
        image_model_prices: {
          'muse-image-2': {
            default_price: 0.03,
            reference_image_price: 0,
            price_1k: 0.04,
            price_2k: 0.08,
            layer_price: 0.02
          }
        }
      })
    ).toEqual({
      image_model_prices: {
        'muse-image-2.0': {
          default_price: 0.03,
          reference_image_price: 0
        }
      }
    })
  })
})

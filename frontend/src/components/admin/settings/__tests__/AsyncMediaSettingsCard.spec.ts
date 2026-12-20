import { describe, expect, it, beforeEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import AsyncMediaSettingsCard from '../AsyncMediaSettingsCard.vue'
import zhSettings from '@/i18n/locales/zh/admin/settings'
import enSettings from '@/i18n/locales/en/admin/settings'
import zhCommon from '@/i18n/locales/zh/common'
import enCommon from '@/i18n/locales/en/common'
import type { AsyncMediaSettingsDTO } from '@/api/admin/asyncTasks'

const mocks = vi.hoisted(() => ({
  getAsyncMediaSettings: vi.fn(),
  updateAsyncMediaSettings: vi.fn(),
  testAsyncMediaOSS: vi.fn(),
  stepUpRun: vi.fn((fn: () => unknown) => fn()),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin/asyncTasks', () => ({
  getAsyncMediaSettings: mocks.getAsyncMediaSettings,
  updateAsyncMediaSettings: mocks.updateAsyncMediaSettings,
  testAsyncMediaOSS: mocks.testAsyncMediaOSS,
}))

vi.mock('@/composables/useStepUp', () => ({
  useStepUp: () => ({ run: mocks.stepUpRun }),
  isStepUpCancelled: () => false,
  isStepUpBlocked: () => false,
  stepUpBlockReason: () => '',
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showSuccess: mocks.showSuccess,
    showError: mocks.showError,
  }),
}))

vi.mock('@/components/auth/TotpStepUpDialog.vue', () => ({
  default: { template: '<div data-testid="totp-step-up-stub" />' },
}))

const ToggleStub = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :checked="modelValue" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}

function createSampleDTO(overrides: Partial<AsyncMediaSettingsDTO> = {}): AsyncMediaSettingsDTO {
  return {
    global_artifact_delivery_mode: 'passthrough',
    oss_enabled: true,
    oss_region: 'cn-hangzhou',
    oss_endpoint_masked: 'oss-cn-h***aliyuncs.com',
    oss_endpoint_configured: true,
    oss_bucket_masked: 'my-m***bkt',
    oss_bucket_configured: true,
    oss_access_key_id_configured: true,
    oss_access_key_secret_configured: true,
    oss_sts_role_arn_configured: true,
    oss_sts_endpoint: 'sts.cn-hangzhou.aliyuncs.com',
    oss_custom_domain: 'https://media.example.com',
    oss_public_base_url: 'https://cdn.example.com',
    oss_upload_prefix: 'async-inputs',
    oss_artifact_prefix: 'async-artifacts',
    oss_presign_expiry_seconds: 600,
    oss_max_upload_bytes: 50 * 1024 * 1024,
    oss_require_sts: true,
    encryption_key_configured: true,
    ...overrides,
  }
}

function mountCard() {
  const i18n = createI18n({
    legacy: false,
    locale: 'zh',
    messages: {
      zh: {
        common: zhCommon.common,
        admin: { settings: zhSettings.settings },
        stepUp: { notEnabled: '请先开启 TOTP', adminApiKeyForbidden: '禁止使用管理员密钥' },
      },
      en: {
        common: enCommon.common,
        admin: { settings: enSettings.settings },
        stepUp: { notEnabled: 'Enable TOTP first', adminApiKeyForbidden: 'Admin API key forbidden' },
      },
    },
  })

  return mount(AsyncMediaSettingsCard, {
    global: {
      plugins: [i18n],
      stubs: {
        Icon: true,
        Toggle: ToggleStub,
      },
    },
  })
}

describe('AsyncMediaSettingsCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.getAsyncMediaSettings.mockResolvedValue(createSampleDTO())
  })

  it('loads masked settings, keeps secret fields blank as password inputs, and displays masked hints', async () => {
    const wrapper = mountCard()
    await flushPromises()

    expect(mocks.getAsyncMediaSettings).toHaveBeenCalledOnce()
    expect(wrapper.text()).toContain('oss-cn-h***aliyuncs.com')
    expect(wrapper.text()).toContain('my-m***bkt')

    for (const testId of [
      'async-media-endpoint',
      'async-media-bucket',
      'async-media-ak',
      'async-media-sk',
      'async-media-sts-role-arn',
    ]) {
      const input = wrapper.get(`[data-testid="${testId}"]`)
      expect(input.attributes('type')).toBe('password')
      expect((input.element as HTMLInputElement).value).toBe('')
    }

    expect(wrapper.find('[data-testid="async-media-encryption-warning"]').exists()).toBe(false)
  })

  it('shows encryption warning when encryption_key_configured is false', async () => {
    mocks.getAsyncMediaSettings.mockResolvedValueOnce(
      createSampleDTO({ encryption_key_configured: false })
    )
    const wrapper = mountCard()
    await flushPromises()

    expect(wrapper.find('[data-testid="async-media-encryption-warning"]').exists()).toBe(true)
  })

  it('blocks saving when max upload size exceeds 50 MB hard cap', async () => {
    const wrapper = mountCard()
    await flushPromises()

    await wrapper.get('[data-testid="async-media-max-upload-mb"]').setValue('60')
    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).not.toHaveBeenCalled()
    expect(mocks.showError).toHaveBeenCalledWith(expect.stringContaining('50 MB'))
  })

  it('saves via useStepUp with blank secrets preserved and supports clear_oss_sts_role_arn', async () => {
    const updatedDTO = createSampleDTO({
      global_artifact_delivery_mode: 'oss_mirror',
      oss_sts_role_arn_configured: false,
      oss_max_upload_bytes: 30 * 1024 * 1024,
    })
    mocks.updateAsyncMediaSettings.mockResolvedValueOnce(updatedDTO)

    const wrapper = mountCard()
    await flushPromises()

    await wrapper.get('[data-testid="delivery-mode-oss_mirror"] input[type="radio"]').setValue(true)
    await wrapper.get('[data-testid="async-media-max-upload-mb"]').setValue('30')
    await wrapper.get('[data-testid="async-media-clear-sts-checkbox"]').setValue(true)
    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.stepUpRun).toHaveBeenCalledOnce()
    expect(mocks.updateAsyncMediaSettings).toHaveBeenCalledWith(
      expect.objectContaining({
        global_artifact_delivery_mode: 'oss_mirror',
        oss_endpoint: '',
        oss_bucket: '',
        oss_access_key_id: '',
        oss_access_key_secret: '',
        oss_sts_role_arn: '',
        clear_oss_sts_role_arn: true,
        oss_max_upload_bytes: 30 * 1024 * 1024,
      })
    )
    expect(mocks.showSuccess).toHaveBeenCalledOnce()
  })

  it('tests OSS connectivity and renders sts_verified badge', async () => {
    mocks.testAsyncMediaOSS.mockResolvedValueOnce({
      ok: true,
      sts_verified: true,
      message: 'OSS & STS connection healthy',
    })

    const wrapper = mountCard()
    await flushPromises()

    await wrapper.get('[data-testid="async-media-test-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.testAsyncMediaOSS).toHaveBeenCalledOnce()
    const resultEl = wrapper.get('[data-testid="async-media-test-result"]')
    expect(resultEl.text()).toContain('OSS & STS connection healthy')
    expect(resultEl.text()).toContain('STS 临时凭证验证通过')
  })
})

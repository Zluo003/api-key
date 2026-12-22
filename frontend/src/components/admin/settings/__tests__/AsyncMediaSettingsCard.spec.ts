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
    oss_direct_upload_enabled: false,
    oss_region: 'cn-hangzhou',
    oss_endpoint: 'https://oss-cn-hangzhou.aliyuncs.com',
    oss_endpoint_masked: 'oss-cn-h***aliyuncs.com',
    oss_endpoint_configured: true,
    oss_bucket: 'my-media-bkt',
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
    oss_accelerate_endpoint: 'https://oss-accelerate-overseas.aliyuncs.com',
    oss_accelerate_endpoint_configured: true,
    oss_accelerate_endpoint_masked: 'oss-acce***aliyuncs.com',
    oss_accelerate_custom_domain: 'https://accel-media.example.com',
    oss_accelerate_public_base_url: 'https://accel-cdn.example.com',
    oss_accelerate_user_upload: true,
    oss_accelerate_user_download: false,
    oss_accelerate_upstream_download: true,
    oss_accelerate_server_fetch: false,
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

  it('shows endpoints and bucket as plain text inputs, keeps credentials blank as password inputs, and displays acceleration state', async () => {
    const wrapper = mountCard()
    await flushPromises()

    expect(mocks.getAsyncMediaSettings).toHaveBeenCalledOnce()

    const endpointInput = wrapper.get('[data-testid="async-media-endpoint"]')
    expect(endpointInput.attributes('type')).toBe('text')
    expect((endpointInput.element as HTMLInputElement).value).toBe(
      'https://oss-cn-hangzhou.aliyuncs.com'
    )

    const bucketInput = wrapper.get('[data-testid="async-media-bucket"]')
    expect(bucketInput.attributes('type')).toBe('text')
    expect(bucketInput.attributes('autocomplete')).toBeUndefined()
    expect((bucketInput.element as HTMLInputElement).value).toBe('my-media-bkt')
    expect(bucketInput.attributes('placeholder')).toBe('例如 my-async-media-bucket')
    expect(wrapper.find('[data-testid="async-media-bucket-masked"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('my-m***bkt')

    const accelerateEndpointInput = wrapper.get('[data-testid="async-media-accelerate-endpoint"]')
    expect(accelerateEndpointInput.attributes('type')).toBe('text')
    expect((accelerateEndpointInput.element as HTMLInputElement).value).toBe(
      'https://oss-accelerate-overseas.aliyuncs.com'
    )

    expect(wrapper.find('[data-testid="async-media-accelerate-custom-domain"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="async-media-accelerate-public-base-url"]').exists()).toBe(
      false
    )

    expect(
      (
        wrapper.get('[data-testid="async-media-accelerate-user-upload-toggle"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(true)
    expect(
      (
        wrapper.get('[data-testid="async-media-accelerate-user-download-toggle"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(false)
    expect(
      (
        wrapper.get('[data-testid="async-media-accelerate-upstream-download-toggle"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(true)
    expect(
      (
        wrapper.get('[data-testid="async-media-accelerate-server-fetch-toggle"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(false)
    expect(wrapper.get('[data-testid="async-media-accelerate-status-badge"]').text()).toContain(
      '2 / 4'
    )

    for (const testId of ['async-media-ak', 'async-media-sk', 'async-media-sts-role-arn']) {
      const input = wrapper.get(`[data-testid="${testId}"]`)
      expect(input.attributes('type')).toBe('password')
      expect(input.attributes('autocomplete')).toBe('new-password')
      expect((input.element as HTMLInputElement).value).toBe('')
    }

    expect(wrapper.find('[data-testid="async-media-encryption-warning"]').exists()).toBe(false)
  })

  it('falls back to masked bucket hint and configured placeholder when server omits plaintext bucket', async () => {
    mocks.getAsyncMediaSettings.mockResolvedValueOnce(
      createSampleDTO({
        oss_bucket: undefined,
        oss_bucket_configured: true,
        oss_bucket_masked: 'my-m***bkt',
      })
    )

    const wrapper = mountCard()
    await flushPromises()

    const bucketInput = wrapper.get('[data-testid="async-media-bucket"]')
    expect(bucketInput.attributes('type')).toBe('text')
    expect((bucketInput.element as HTMLInputElement).value).toBe('')
    expect(bucketInput.attributes('placeholder')).toBe('已配置（加密存储），留空保持不变')
    expect(wrapper.get('[data-testid="async-media-bucket-masked"]').text()).toContain('my-m***bkt')
  })

  it('edits plaintext bucket and submits updated oss_bucket while keeping secrets isolated', async () => {
    const updatedDTO = createSampleDTO({
      oss_bucket: 'prod-async-bucket-02',
      oss_bucket_masked: 'prod***02',
    })
    mocks.updateAsyncMediaSettings.mockResolvedValueOnce(updatedDTO)

    const wrapper = mountCard()
    await flushPromises()

    const bucketInput = wrapper.get('[data-testid="async-media-bucket"]')
    expect((bucketInput.element as HTMLInputElement).value).toBe('my-media-bkt')

    await bucketInput.setValue('  prod-async-bucket-02  ')
    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).toHaveBeenCalledWith(
      expect.objectContaining({
        oss_bucket: 'prod-async-bucket-02',
        oss_access_key_id: '',
        oss_access_key_secret: '',
        oss_sts_role_arn: '',
      })
    )
    expect((wrapper.get('[data-testid="async-media-bucket"]').element as HTMLInputElement).value).toBe(
      'prod-async-bucket-02'
    )
    expect(wrapper.find('[data-testid="async-media-bucket-masked"]').exists()).toBe(false)

    for (const testId of ['async-media-ak', 'async-media-sk', 'async-media-sts-role-arn']) {
      const input = wrapper.get(`[data-testid="${testId}"]`)
      expect(input.attributes('type')).toBe('password')
      expect((input.element as HTMLInputElement).value).toBe('')
    }
  })

  it('falls back to masked accelerate endpoint hint when server omits plaintext endpoint', async () => {
    mocks.getAsyncMediaSettings.mockResolvedValueOnce(
      createSampleDTO({
        oss_accelerate_endpoint: '',
        oss_accelerate_endpoint_configured: true,
        oss_accelerate_endpoint_masked: 'oss-acce***aliyuncs.com',
      })
    )

    const wrapper = mountCard()
    await flushPromises()

    expect(wrapper.get('[data-testid="async-media-accelerate-endpoint-masked"]').text()).toContain(
      'oss-acce***aliyuncs.com'
    )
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
        oss_direct_upload_enabled: false,
        oss_endpoint: 'https://oss-cn-hangzhou.aliyuncs.com',
        oss_bucket: 'my-media-bkt',
        oss_access_key_id: '',
        oss_access_key_secret: '',
        oss_sts_role_arn: '',
        clear_oss_sts_role_arn: true,
        oss_max_upload_bytes: 30 * 1024 * 1024,
        oss_accelerate_endpoint: 'https://oss-accelerate-overseas.aliyuncs.com',
        clear_oss_accelerate_endpoint: false,
        oss_accelerate_user_upload: true,
        oss_accelerate_user_download: false,
        oss_accelerate_upstream_download: true,
        oss_accelerate_server_fetch: false,
      })
    )
    const submittedPayload = mocks.updateAsyncMediaSettings.mock.calls[0][0]
    expect(submittedPayload).not.toHaveProperty('oss_accelerate_custom_domain')
    expect(submittedPayload).not.toHaveProperty('oss_accelerate_public_base_url')
    expect(mocks.showSuccess).toHaveBeenCalledOnce()
  })

  it('toggles individual transfer acceleration switches and fills official endpoint presets', async () => {
    const updatedDTO = createSampleDTO({
      oss_accelerate_endpoint: 'https://oss-accelerate.aliyuncs.com',
      oss_accelerate_user_upload: false,
      oss_accelerate_user_download: true,
      oss_accelerate_upstream_download: false,
      oss_accelerate_server_fetch: true,
    })
    mocks.updateAsyncMediaSettings.mockResolvedValueOnce(updatedDTO)

    const wrapper = mountCard()
    await flushPromises()

    // Toggle all 4 switches independently
    await wrapper.get('[data-testid="async-media-accelerate-user-upload-toggle"]').setValue(false)
    await wrapper.get('[data-testid="async-media-accelerate-user-download-toggle"]').setValue(true)
    await wrapper
      .get('[data-testid="async-media-accelerate-upstream-download-toggle"]')
      .setValue(false)
    await wrapper.get('[data-testid="async-media-accelerate-server-fetch-toggle"]').setValue(true)

    // Test preset buttons (overseas then global; also ensure preset clears checkbox)
    await wrapper.get('[data-testid="async-media-clear-accelerate-endpoint-checkbox"]').setValue(true)
    await wrapper.get('[data-testid="async-media-accelerate-preset-overseas"]').trigger('click')
    expect(
      (
        wrapper.get('[data-testid="async-media-accelerate-endpoint"]').element as HTMLInputElement
      ).value
    ).toBe('https://oss-accelerate-overseas.aliyuncs.com')
    expect(
      (
        wrapper.get('[data-testid="async-media-clear-accelerate-endpoint-checkbox"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(false)

    await wrapper.get('[data-testid="async-media-accelerate-preset-global"]').trigger('click')
    expect(
      (
        wrapper.get('[data-testid="async-media-accelerate-endpoint"]').element as HTMLInputElement
      ).value
    ).toBe('https://oss-accelerate.aliyuncs.com')

    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).toHaveBeenCalledWith(
      expect.objectContaining({
        oss_accelerate_endpoint: 'https://oss-accelerate.aliyuncs.com',
        clear_oss_accelerate_endpoint: false,
        oss_accelerate_user_upload: false,
        oss_accelerate_user_download: true,
        oss_accelerate_upstream_download: false,
        oss_accelerate_server_fetch: true,
      })
    )
    const submittedPayload = mocks.updateAsyncMediaSettings.mock.calls[0][0]
    expect(submittedPayload).not.toHaveProperty('oss_accelerate_custom_domain')
    expect(submittedPayload).not.toHaveProperty('oss_accelerate_public_base_url')
  })

  it('sends clear_oss_accelerate_endpoint when clear checkbox is checked or plaintext endpoint is erased', async () => {
    mocks.updateAsyncMediaSettings.mockResolvedValue(
      createSampleDTO({
        oss_accelerate_endpoint: '',
        oss_accelerate_endpoint_configured: false,
        oss_accelerate_endpoint_masked: '',
      })
    )

    const wrapper = mountCard()
    await flushPromises()

    // Case 1: explicit clear checkbox
    await wrapper.get('[data-testid="async-media-clear-accelerate-endpoint-checkbox"]').setValue(true)
    expect(
      wrapper.get('[data-testid="async-media-accelerate-endpoint"]').attributes('disabled')
    ).toBeDefined()

    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({
        oss_accelerate_endpoint: '',
        clear_oss_accelerate_endpoint: true,
      })
    )

    // Case 2: manually clearing plaintext endpoint input
    mocks.getAsyncMediaSettings.mockResolvedValueOnce(createSampleDTO())
    const wrapper2 = mountCard()
    await flushPromises()

    await wrapper2.get('[data-testid="async-media-accelerate-endpoint"]').setValue('')
    await wrapper2.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({
        oss_accelerate_endpoint: '',
        clear_oss_accelerate_endpoint: true,
      })
    )
  })

  it('tests OSS connectivity with acceleration payload and renders sts_verified and accelerate_verified badges', async () => {
    mocks.testAsyncMediaOSS.mockResolvedValueOnce({
      ok: true,
      sts_verified: true,
      accelerate_verified: true,
      message: 'OSS & STS connection healthy',
    })

    const wrapper = mountCard()
    await flushPromises()

    await wrapper.get('[data-testid="async-media-accelerate-server-fetch-toggle"]').setValue(true)
    await wrapper.get('[data-testid="async-media-test-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.testAsyncMediaOSS).toHaveBeenCalledWith(
      expect.objectContaining({
        oss_endpoint: 'https://oss-cn-hangzhou.aliyuncs.com',
        oss_bucket: 'my-media-bkt',
        oss_accelerate_endpoint: 'https://oss-accelerate-overseas.aliyuncs.com',
        clear_oss_accelerate_endpoint: false,
        oss_accelerate_user_upload: true,
        oss_accelerate_user_download: false,
        oss_accelerate_upstream_download: true,
        oss_accelerate_server_fetch: true,
      })
    )
    const testPayload = mocks.testAsyncMediaOSS.mock.calls[0][0]
    expect(testPayload).not.toHaveProperty('oss_accelerate_custom_domain')
    expect(testPayload).not.toHaveProperty('oss_accelerate_public_base_url')
    const resultEl = wrapper.get('[data-testid="async-media-test-result"]')
    expect(resultEl.text()).toContain('OSS & STS connection healthy')
    expect(resultEl.text()).toContain('STS 临时凭证验证通过')
    expect(wrapper.get('[data-testid="async-media-test-accelerate-badge"]').text()).toContain(
      '传输加速连通性验证通过'
    )
  })

  it('hides accelerate_verified badge when accelerate_verified is falsy', async () => {
    mocks.testAsyncMediaOSS.mockResolvedValueOnce({
      ok: true,
      sts_verified: false,
      accelerate_verified: false,
      message: 'OSS connection healthy',
    })

    const wrapper = mountCard()
    await flushPromises()

    await wrapper.get('[data-testid="async-media-test-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="async-media-test-accelerate-badge"]').exists()).toBe(false)
  })

  it('defaults oss_direct_upload_enabled to false with anti-abuse guidance while preserving direct upload parameter fields', async () => {
    const wrapper = mountCard()
    await flushPromises()

    const section = wrapper.get('[data-testid="async-media-oss-direct-upload-section"]')
    const toggle = wrapper.get('[data-testid="async-media-oss-direct-upload-toggle"]')
    const badge = wrapper.get('[data-testid="async-media-oss-direct-upload-status-badge"]')

    expect((toggle.element as HTMLInputElement).checked).toBe(false)
    expect(badge.text()).toContain('默认关闭（推荐防滥用）')
    expect(section.text()).toContain('/v1/media/upload-presign')
    expect(section.text()).toContain('/v1/uploads/presign')
    expect(section.text()).toContain('403')
    expect(section.text()).toContain('oss_mirror')

    // Direct upload parameters remain visible and populated even while direct upload is disabled
    expect(
      (wrapper.get('[data-testid="async-media-upload-prefix"]').element as HTMLInputElement).value
    ).toBe('async-inputs')
    expect(
      (wrapper.get('[data-testid="async-media-presign-expiry"]').element as HTMLInputElement).value
    ).toBe('600')
    expect(
      (wrapper.get('[data-testid="async-media-max-upload-mb"]').element as HTMLInputElement).value
    ).toBe('50')
    expect(wrapper.find('[data-testid="async-media-upload-prefix-inactive-hint"]').exists()).toBe(
      true
    )
    expect(wrapper.find('[data-testid="async-media-presign-expiry-inactive-hint"]').exists()).toBe(
      true
    )
    expect(wrapper.find('[data-testid="async-media-max-upload-mb-inactive-hint"]').exists()).toBe(
      true
    )
  })

  it('echoes oss_direct_upload_enabled when server returns true and defaults to false when omitted', async () => {
    mocks.getAsyncMediaSettings.mockResolvedValueOnce(
      createSampleDTO({ oss_direct_upload_enabled: true })
    )

    const wrapper = mountCard()
    await flushPromises()

    expect(
      (
        wrapper.get('[data-testid="async-media-oss-direct-upload-toggle"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(true)
    expect(
      wrapper.get('[data-testid="async-media-oss-direct-upload-status-badge"]').text()
    ).toContain('已开启')
    expect(wrapper.find('[data-testid="async-media-upload-prefix-inactive-hint"]').exists()).toBe(
      false
    )
    expect(wrapper.find('[data-testid="async-media-presign-expiry-inactive-hint"]').exists()).toBe(
      false
    )
    expect(wrapper.find('[data-testid="async-media-max-upload-mb-inactive-hint"]').exists()).toBe(
      false
    )

    // Legacy backend response without oss_direct_upload_enabled falls back safely to false
    const legacyDTO = createSampleDTO()
    delete (legacyDTO as Partial<AsyncMediaSettingsDTO>).oss_direct_upload_enabled
    mocks.getAsyncMediaSettings.mockResolvedValueOnce(legacyDTO)

    const legacyWrapper = mountCard()
    await flushPromises()
    expect(
      (
        legacyWrapper.get('[data-testid="async-media-oss-direct-upload-toggle"]')
          .element as HTMLInputElement
      ).checked
    ).toBe(false)
  })

  it('toggles oss_direct_upload_enabled on and off and submits accurate boolean payload', async () => {
    mocks.updateAsyncMediaSettings
      .mockResolvedValueOnce(createSampleDTO({ oss_direct_upload_enabled: true }))
      .mockResolvedValueOnce(createSampleDTO({ oss_direct_upload_enabled: false }))

    const wrapper = mountCard()
    await flushPromises()

    // Turn ON and save
    await wrapper.get('[data-testid="async-media-oss-direct-upload-toggle"]').setValue(true)
    expect(
      wrapper.get('[data-testid="async-media-oss-direct-upload-status-badge"]').text()
    ).toContain('已开启')

    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).toHaveBeenNthCalledWith(
      1,
      expect.objectContaining({
        oss_direct_upload_enabled: true,
        oss_upload_prefix: 'async-inputs',
        oss_presign_expiry_seconds: 600,
        oss_max_upload_bytes: 50 * 1024 * 1024,
      })
    )

    // Turn OFF and save
    await wrapper.get('[data-testid="async-media-oss-direct-upload-toggle"]').setValue(false)
    expect(
      wrapper.get('[data-testid="async-media-oss-direct-upload-status-badge"]').text()
    ).toContain('默认关闭（推荐防滥用）')

    await wrapper.get('[data-testid="async-media-save-btn"]').trigger('click')
    await flushPromises()

    expect(mocks.updateAsyncMediaSettings).toHaveBeenNthCalledWith(
      2,
      expect.objectContaining({
        oss_direct_upload_enabled: false,
        oss_upload_prefix: 'async-inputs',
        oss_presign_expiry_seconds: 600,
        oss_max_upload_bytes: 50 * 1024 * 1024,
      })
    )
  })
})

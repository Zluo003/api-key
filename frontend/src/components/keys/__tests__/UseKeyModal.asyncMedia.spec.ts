import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import UseKeyModal from '../UseKeyModal.vue'
import zhAccounts from '@/i18n/locales/zh/admin/accounts'
import enAccounts from '@/i18n/locales/en/admin/accounts'

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: vi.fn().mockResolvedValue(true)
  })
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

const BaseDialogStub = defineComponent({
  props: {
    show: { type: Boolean, default: false }
  },
  emits: ['close'],
  template: '<div v-if="show"><slot /><slot name="footer" /></div>'
})

function mountUseKey(platform: 'async_video' | 'async_audio' | 'async_image') {
  return mount(UseKeyModal, {
    props: {
      show: true,
      apiKey: 'sk-async-demo',
      baseUrl: 'https://gateway.example.com',
      platform
    },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        Icon: true
      }
    }
  })
}

function assertNoOssOrPresignLeakage(text: string, label: string) {
  const lower = text.toLowerCase()
  expect(lower, `${label} leaked upload-presign`).not.toContain('upload-presign')
  expect(lower, `${label} leaked uploads/presign`).not.toContain('uploads/presign')
  expect(lower, `${label} leaked presign`).not.toContain('presign')
  expect(text, `${label} leaked 直传`).not.toContain('直传')
  expect(/\boss\b/i.test(text), `${label} leaked OSS`).toBe(false)
}

describe('UseKeyModal async multimodal guides', () => {
  it('renders 2-step submit + poll examples with public HTTPS URL for async_video and no upload-presign', () => {
    const wrapper = mountUseKey('async_video')
    const text = wrapper.text()
    expect(wrapper.findAll('pre')).toHaveLength(2)
    expect(text).toContain('admin.accounts.asyncKeyGuide.stepSubmitPath')
    expect(text).toContain('admin.accounts.asyncKeyGuide.stepQueryPath')
    expect(text).not.toContain('admin.accounts.asyncKeyGuide.stepUploadPath')
    expect(text).toContain('https://gateway.example.com/v1/videos')
    expect(text).toContain('https://cdn.example.com/first-frame.jpg')
    expect(text).toContain('seedance-2.6')
    expect(text).not.toContain('sdj-')
    expect(text).toContain('https://gateway.example.com/v1/videos/<task_id>/content')
    expect(text).not.toContain('ANTHROPIC_BASE_URL')
    assertNoOssOrPresignLeakage(text, 'async_video cURL')
  })

  it('renders 2-step submit + poll examples with public HTTPS URL for async_audio and no upload-presign', () => {
    const wrapper = mountUseKey('async_audio')
    const text = wrapper.text()
    expect(wrapper.findAll('pre')).toHaveLength(2)
    expect(text).toContain('admin.accounts.asyncKeyGuide.stepSubmitPath')
    expect(text).toContain('admin.accounts.asyncKeyGuide.stepQueryPath')
    expect(text).toContain('https://gateway.example.com/v1/audio/generations')
    expect(text).toContain('https://cdn.example.com/reference-video.mp4')
    expect(text).toContain('seed-audio-1.5')
    expect(text).toContain('https://gateway.example.com/v1/audio/tasks/<task_id>/content')
    assertNoOssOrPresignLeakage(text, 'async_audio cURL')
  })

  it('renders 2-step submit + poll examples with public HTTPS URL for async_image and switches to PowerShell without upload-presign', async () => {
    const wrapper = mountUseKey('async_image')
    expect(wrapper.findAll('pre')).toHaveLength(2)
    expect(wrapper.text()).toContain('https://gateway.example.com/v1/images/tasks')
    expect(wrapper.text()).toContain('https://cdn.example.com/reference.png')
    expect(wrapper.text()).toContain('seedream-5.5')
    assertNoOssOrPresignLeakage(wrapper.text(), 'async_image cURL')

    const psButton = wrapper.findAll('button').find((btn) => btn.text().includes('PowerShell'))
    expect(psButton).toBeDefined()
    await psButton!.trigger('click')
    expect(wrapper.findAll('pre')).toHaveLength(2)
    expect(wrapper.text()).toContain('Invoke-RestMethod')
    expect(wrapper.text()).toContain('https://cdn.example.com/reference.png')
    assertNoOssOrPresignLeakage(wrapper.text(), 'async_image PowerShell')
  })

  it('keeps zh and en asyncKeyGuide i18n copy aligned to 2 steps with zero OSS/presign wording', () => {
    const zhGuide = zhAccounts.accounts.asyncKeyGuide
    const enGuide = enAccounts.accounts.asyncKeyGuide

    expect(Object.keys(zhGuide).sort()).toEqual(Object.keys(enGuide).sort())
    expect('stepUploadPath' in zhGuide).toBe(false)
    expect('uploadPresignHint' in zhGuide).toBe(false)
    expect(zhGuide.stepSubmitPath).toContain('Step 1')
    expect(zhGuide.stepQueryPath).toContain('Step 2')
    expect(enGuide.stepSubmitPath).toContain('Step 1')
    expect(enGuide.stepQueryPath).toContain('Step 2')

    assertNoOssOrPresignLeakage(JSON.stringify(zhGuide), 'zh asyncKeyGuide')
    assertNoOssOrPresignLeakage(JSON.stringify(enGuide), 'en asyncKeyGuide')
  })
})

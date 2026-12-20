import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import UseKeyModal from '../UseKeyModal.vue'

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

describe('UseKeyModal async multimodal guides', () => {
  it('renders upload-presign and /v1/videos examples for async_video', () => {
    const wrapper = mountUseKey('async_video')
    const text = wrapper.text()
    expect(text).toContain('https://gateway.example.com/v1/media/upload-presign')
    expect(text).toContain('"upload_mode": "put"')
    expect(text).toContain('https://gateway.example.com/v1/videos')
    expect(text).toContain('seedance-2.6')
    expect(text).not.toContain('sdj-')
    expect(text).toContain('https://gateway.example.com/v1/videos/<task_id>/content')
    expect(text).not.toContain('ANTHROPIC_BASE_URL')
  })

  it('renders upload-presign and /v1/audio/generations examples for async_audio', () => {
    const wrapper = mountUseKey('async_audio')
    const text = wrapper.text()
    expect(text).toContain('https://gateway.example.com/v1/media/upload-presign')
    expect(text).toContain('https://gateway.example.com/v1/audio/generations')
    expect(text).toContain('seed-audio-1.5')
    expect(text).toContain('https://gateway.example.com/v1/audio/tasks/<task_id>/content')
  })

  it('renders upload-presign and /v1/images/tasks examples for async_image and switches to PowerShell', async () => {
    const wrapper = mountUseKey('async_image')
    expect(wrapper.text()).toContain('https://gateway.example.com/v1/images/tasks')
    expect(wrapper.text()).toContain('seedream-5.5')

    const psButton = wrapper.findAll('button').find((btn) => btn.text().includes('PowerShell'))
    expect(psButton).toBeDefined()
    await psButton!.trigger('click')
    expect(wrapper.text()).toContain('Invoke-RestMethod')
    expect(wrapper.text()).toContain('https://gateway.example.com/v1/media/upload-presign')
  })
})

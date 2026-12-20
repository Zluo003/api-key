import { describe, expect, it, beforeEach, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { createI18n } from 'vue-i18n'
import UserAsyncTasksView from '../AsyncTasksView.vue'
import zhAsyncTasks from '@/i18n/locales/zh/asyncTasks'
import enAsyncTasks from '@/i18n/locales/en/asyncTasks'
import zhCommon from '@/i18n/locales/zh/common'
import enCommon from '@/i18n/locales/en/common'
import type { AsyncMediaTaskItem } from '@/api/asyncTasks'

const mocks = vi.hoisted(() => ({
  listUserAsyncTasks: vi.fn(),
  getUserAsyncTask: vi.fn(),
  syncUserAsyncTask: vi.fn(),
  copyToClipboard: vi.fn().mockResolvedValue(true),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/asyncTasks', async () => {
  const actual = await vi.importActual<typeof import('@/api/asyncTasks')>('@/api/asyncTasks')
  const asyncTasksAPI = {
    ...actual.asyncTasksAPI,
    list: mocks.listUserAsyncTasks,
    getByTaskId: mocks.getUserAsyncTask,
    sync: mocks.syncUserAsyncTask,
  }
  return {
    ...actual,
    listUserAsyncTasks: mocks.listUserAsyncTasks,
    getUserAsyncTask: mocks.getUserAsyncTask,
    syncUserAsyncTask: mocks.syncUserAsyncTask,
    asyncTasksAPI,
    default: asyncTasksAPI,
  }
})

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: mocks.copyToClipboard,
  }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess: mocks.showSuccess,
    showError: mocks.showError,
  }),
}))

const AppLayoutStub = defineComponent({
  setup(_, { slots }) {
    return () => h('div', { class: 'app-layout-stub' }, slots.default?.())
  },
})

const TablePageLayoutStub = defineComponent({
  setup(_, { slots }) {
    return () =>
      h('div', { class: 'table-page-layout-stub' }, [
        slots.filters?.(),
        slots.table?.(),
        slots.pagination?.(),
      ])
  },
})

const DataTableStub = defineComponent({
  props: {
    columns: { type: Array, default: () => [] },
    data: { type: Array, default: () => [] },
  },
  setup(props, { slots }) {
    return () =>
      h('div', { class: 'data-table-stub' }, [
        ...(props.data as Array<Record<string, unknown>>).map((row) =>
          h(
            'div',
            { class: 'data-table-row' },
            (props.columns as Array<{ key: string }>).map((col) =>
              slots[`cell-${col.key}`]?.({ row, value: row[col.key] })
            )
          )
        ),
      ])
  },
})

const BaseDialogStub = defineComponent({
  props: {
    show: { type: Boolean, default: false },
    title: { type: String, default: '' },
  },
  emits: ['close'],
  setup(props, { slots }) {
    return () =>
      props.show
        ? h('div', { class: 'base-dialog-stub' }, [slots.default?.(), slots.footer?.()])
        : null
  },
})

function buildUserTask(): AsyncMediaTaskItem {
  return {
    id: 201,
    task_id: 'user_audio_001',
    media_type: 'audio',
    platform: 'async_audio',
    model: 'seed-audio-1.5',
    status: 'completed',
    progress: 100,
    user_id: 99,
    api_key_id: 22,
    group_id: 5,
    has_video_input: false,
    requested_duration_seconds: 12,
    input_video_duration_seconds: 0,
    actual_duration_seconds: 11.4,
    billing_seconds: 12,
    billing_rule: 'audio_ceil_sec',
    unit_price: 0.01,
    rate_multiplier: 1,
    hold_amount: 0.12,
    actual_cost: 0.12,
    billing_status: 'settled',
    delivery_mode: 'oss_mirror',
    artifacts: [
      {
        url: 'https://cdn.example.com/audio/user_audio_001.mp3',
        kind: 'audio',
        label: 'Generated Audio',
        duration: 11.4,
      },
    ],
    // Even if upstream_artifacts is present in mock data, user view must never show it.
    upstream_artifacts: [
      {
        url: 'https://secret.upstream.internal/audio.mp3',
        kind: 'audio',
      },
    ],
    created_at: '2026-12-19T11:00:00Z',
    updated_at: '2026-12-19T11:01:00Z',
    completed_at: '2026-12-19T11:01:00Z',
  }
}

function mountView() {
  const i18n = createI18n({
    legacy: false,
    locale: 'zh',
    messages: {
      zh: { ...zhCommon, ...zhAsyncTasks },
      en: { ...enCommon, ...enAsyncTasks },
    },
  })

  return mount(UserAsyncTasksView, {
    global: {
      plugins: [i18n],
      stubs: {
        RouterLink: RouterLinkStub,
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
        DataTable: DataTableStub,
        BaseDialog: BaseDialogStub,
        Pagination: true,
        SearchInput: true,
        Select: true,
        Icon: true,
      },
    },
  })
}

describe('User AsyncTasksView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    const item = buildUserTask()
    mocks.listUserAsyncTasks.mockResolvedValue({
      items: [item],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    mocks.getUserAsyncTask.mockResolvedValue(item)
  })

  it('lists user tasks, filters by media tab, syncs status, and hides admin-only upstream links in detail modal', async () => {
    const synced = { ...buildUserTask(), progress: 100 }
    mocks.syncUserAsyncTask.mockResolvedValueOnce(synced)

    const wrapper = mountView()
    await flushPromises()

    expect(mocks.listUserAsyncTasks).toHaveBeenCalledOnce()
    expect(wrapper.text()).toContain('user_audio_001')
    expect(wrapper.text()).toContain('seed-audio-1.5')

    // Copy artifact URL
    await wrapper.get('[data-testid="user-row-copy-artifact-btn"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(
      'https://cdn.example.com/audio/user_audio_001.mp3',
      expect.any(String)
    )

    // Sync task
    await wrapper.get('[data-testid="user-row-sync-btn"]').trigger('click')
    await flushPromises()
    expect(mocks.syncUserAsyncTask).toHaveBeenCalledWith('user_audio_001')

    // Open detail modal and ensure admin-only upstream artifacts and delivery_mode are NOT rendered
    await wrapper.get('[data-testid="user-row-detail-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('https://cdn.example.com/audio/user_audio_001.mp3')
    expect(wrapper.find('[data-testid="upstream-artifacts-details"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="detail-delivery-mode-badge"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('https://secret.upstream.internal/audio.mp3')
    expect(wrapper.text()).not.toContain('OSS 转存')
    expect(wrapper.text()).not.toContain('oss_mirror')

    // Switch media tab
    await wrapper.get('[data-testid="user-async-tab-audio"]').trigger('click')
    await flushPromises()
    expect(mocks.listUserAsyncTasks).toHaveBeenLastCalledWith(
      expect.objectContaining({ media_type: 'audio', page: 1 }),
      expect.any(Object)
    )
  })

  it('renders API docs link without web reference upload button or modal and exposes muse-video-2.0 & muse-image-2.0 in model filter', async () => {
    const wrapper = mountView()
    await flushPromises()

    const docsLink = wrapper.find('[data-testid="user-async-api-docs-link"]')
    expect(docsLink.exists()).toBe(true)
    expect(docsLink.findComponent(RouterLinkStub).exists() || docsLink.attributes('to')).toBeTruthy()

    expect(wrapper.find('[data-testid="user-open-direct-upload-btn"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="direct-upload-file-input"]').exists()).toBe(false)

    const selects = wrapper.findAllComponents({ name: 'Select' })
    const modelSelect = selects.find((s) =>
      ((s.props('options') as Array<{ value: string }>) || []).some((opt) => opt.value === 'seedance-2.6')
    )
    expect(modelSelect).toBeDefined()
    const optionValues = ((modelSelect!.props('options') as Array<{ value: string }>) || []).map(
      (opt) => opt.value
    )
    expect(optionValues).toContain('muse-video-2.0')
    expect(optionValues).toContain('muse-image-2.0')
    expect(wrapper.text().toLowerCase()).not.toContain('oairegbox')
  })

  it('displays formatted token usage and actual cost for per_token tasks without exposing internal adapter info', async () => {
    const tokenTask: AsyncMediaTaskItem = {
      id: 202,
      task_id: 'user_token_video_002',
      media_type: 'video',
      platform: 'async_video',
      model: 'seedance-2.5',
      status: 'completed',
      progress: 100,
      user_id: 99,
      api_key_id: 22,
      group_id: 5,
      has_video_input: false,
      requested_duration_seconds: 5,
      input_video_duration_seconds: 0,
      actual_duration_seconds: 5,
      billing_seconds: 0,
      total_tokens: 93366,
      billing_rule: 'per_token',
      unit_price: 70,
      rate_multiplier: 1,
      hold_amount: 7.7,
      actual_cost: 6.5356,
      billing_status: 'settled',
      artifacts: [
        {
          url: 'https://cdn.example.com/video/user_token_video_002.mp4',
          kind: 'video',
          duration: 5,
        },
      ],
      created_at: '2026-12-20T11:00:00Z',
      updated_at: '2026-12-20T11:02:00Z',
      completed_at: '2026-12-20T11:02:00Z',
    }

    mocks.listUserAsyncTasks.mockResolvedValueOnce({
      items: [tokenTask],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    mocks.getUserAsyncTask.mockResolvedValueOnce(tokenTask)

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="billing-tokens-usage"]').text()).toContain('93,366 tokens')
    expect(wrapper.text()).toContain('¥6.5356')
    expect(wrapper.text().toLowerCase()).not.toContain('newtoken')
    expect(wrapper.text().toLowerCase()).not.toContain('maitoken')

    await wrapper.get('[data-testid="user-row-detail-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-testid="detail-total-tokens"]').text()).toContain('93,366 tokens')
    expect(wrapper.text()).toContain('按 Token 计费')
    expect(wrapper.text()).toContain('/ 百万 Tokens')
  })
})

import { describe, expect, it, beforeEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { createI18n } from 'vue-i18n'
import AdminAsyncTasksView from '../AsyncTasksView.vue'
import zhAsyncTasks from '@/i18n/locales/zh/asyncTasks'
import enAsyncTasks from '@/i18n/locales/en/asyncTasks'
import zhCommon from '@/i18n/locales/zh/common'
import enCommon from '@/i18n/locales/en/common'
import type { AsyncMediaTaskItem } from '@/api/asyncTasks'

const mocks = vi.hoisted(() => ({
  list: vi.fn(),
  getByTaskId: vi.fn(),
  syncTask: vi.fn(),
  copyToClipboard: vi.fn().mockResolvedValue(true),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin/asyncTasks', () => {
  const adminAsyncTasksAPI = {
    list: mocks.list,
    getByTaskId: mocks.getByTaskId,
    syncTask: mocks.syncTask,
  }
  return {
    adminAsyncTasksAPI,
    default: adminAsyncTasksAPI,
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
    loading: { type: Boolean, default: false },
  },
  setup(props, { slots }) {
    return () =>
      h('div', { class: 'data-table-stub' }, [
        ...(props.data as Array<Record<string, unknown>>).map((row) =>
          h(
            'div',
            { class: 'data-table-row', 'data-task-id': String(row.task_id ?? '') },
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
        ? h('div', { class: 'base-dialog-stub', 'data-dialog-title': props.title }, [
            slots.default?.(),
            slots.footer?.(),
          ])
        : null
  },
})

function buildSampleTasks(): AsyncMediaTaskItem[] {
  return [
    {
      id: 101,
      task_id: 'task_video_001',
      media_type: 'video',
      platform: 'async_video',
      model: 'seedance-2.6',
      status: 'in_progress',
      progress: 65,
      user_id: 7,
      user_email: 'creator@example.com',
      api_key_id: 12,
      group_id: 3,
      group_name: 'video-prod',
      account_id: 42,
      account_name: 'seedance-acc-1',
      has_video_input: true,
      requested_duration_seconds: 5,
      input_video_duration_seconds: 3,
      actual_duration_seconds: 5,
      billing_seconds: 8,
      billing_rule: 'output_plus_input',
      unit_price: 0.12,
      rate_multiplier: 1.5,
      hold_amount: 1.44,
      actual_cost: 1.44,
      billing_status: 'held',
      delivery_mode: 'oss_mirror',
      request_summary: { prompt: 'A cinematic ocean wave', resolution: '1080p' },
      artifacts: [
        {
          url: 'https://cdn.example.com/async-artifacts/task_video_001.mp4',
          kind: 'video',
          label: 'Output Video',
          size: '1920x1080',
          duration: 5,
        },
      ],
      upstream_artifacts: [
        {
          url: 'https://upstream.provider.internal/raw/task_video_001.mp4',
          kind: 'video',
          label: 'Upstream Raw',
        },
      ],
      created_at: '2026-12-19T10:00:00Z',
      updated_at: '2026-12-19T10:01:00Z',
    },
    {
      id: 102,
      task_id: 'task_img_layers_002',
      media_type: 'image',
      platform: 'async_image',
      model: 'seedream-5.5',
      status: 'completed',
      progress: 100,
      user_id: 8,
      user_email: 'designer@example.com',
      api_key_id: 15,
      group_id: 4,
      group_name: 'image-prod',
      account_id: 43,
      account_name: 'seedream-acc-1',
      has_video_input: false,
      requested_duration_seconds: 0,
      input_video_duration_seconds: 0,
      actual_duration_seconds: 0,
      billing_seconds: 0,
      billing_rule: 'image_tier',
      unit_price: 0.08,
      rate_multiplier: 1,
      hold_amount: 0.08,
      actual_cost: 0.08,
      billing_status: 'settled',
      delivery_mode: 'passthrough',
      artifacts: [
        {
          url: 'https://cdn.example.com/layers/bg.png',
          kind: 'image',
          label: 'Layer 0',
          size: '2048x2048',
          layer: { z_index: 0, background: 'opaque' },
        },
        {
          url: 'https://cdn.example.com/layers/fg.png',
          kind: 'image',
          size: '2048x2048',
          layer: { name: 'Subject Layer', z_index: 1, background: 'transparent' },
        },
        {
          url: 'https://cdn.example.com/layers/legacy-bg.png',
          kind: 'image',
          label: 'Legacy Bool BG',
          size: '1024x1024',
          layer: { z_index: 2, background: true },
        },
        {
          url: 'https://cdn.example.com/layers/legacy-fg.png',
          kind: 'image',
          label: 'Legacy Bool FG',
          size: '1024x1024',
          layer: { z_index: 3, background: false },
        },
      ],
      created_at: '2026-12-19T10:05:00Z',
      updated_at: '2026-12-19T10:06:00Z',
      completed_at: '2026-12-19T10:06:00Z',
    },
  ]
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

  return mount(AdminAsyncTasksView, {
    global: {
      plugins: [i18n],
      stubs: {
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

describe('Admin AsyncTasksView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    const items = buildSampleTasks()
    mocks.list.mockResolvedValue({
      items,
      total: items.length,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    mocks.getByTaskId.mockImplementation(async (taskId: string) => {
      const found = items.find((item) => item.task_id === taskId)
      return found ?? items[0]!
    })
  })

  it('loads tasks, filters by media tab & user_id, copies artifact URL, and syncs task status', async () => {
    const updatedTask: AsyncMediaTaskItem = {
      ...buildSampleTasks()[0]!,
      status: 'completed',
      progress: 100,
      billing_status: 'settled',
    }
    mocks.syncTask.mockResolvedValueOnce(updatedTask)

    const wrapper = mountView()
    await flushPromises()

    expect(mocks.list).toHaveBeenCalledWith(
      expect.objectContaining({ page: 1, page_size: 20 }),
      expect.any(Object)
    )
    expect(wrapper.text()).toContain('task_video_001')
    expect(wrapper.text()).toContain('task_img_layers_002')

    // Copy first artifact URL
    const copyBtns = wrapper.findAll('[data-testid="row-copy-artifact-btn"]')
    await copyBtns[0]!.trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(
      'https://cdn.example.com/async-artifacts/task_video_001.mp4',
      expect.any(String)
    )

    // Sync task status
    const syncBtns = wrapper.findAll('[data-testid="row-sync-btn"]')
    await syncBtns[0]!.trigger('click')
    await flushPromises()
    expect(mocks.syncTask).toHaveBeenCalledWith('task_video_001')
    expect(mocks.showSuccess).toHaveBeenCalled()

    // Filter by video tab and user_id
    await wrapper.get('[data-testid="admin-async-tab-video"]').trigger('click')
    await flushPromises()
    expect(mocks.list).toHaveBeenLastCalledWith(
      expect.objectContaining({ media_type: 'video', page: 1 }),
      expect.any(Object)
    )

    const userInput = wrapper.get('[data-testid="admin-filter-user-id"]')
    await userInput.setValue('7')
    await userInput.trigger('change')
    await flushPromises()
    expect(mocks.list).toHaveBeenLastCalledWith(
      expect.objectContaining({ media_type: 'video', user_id: '7' }),
      expect.any(Object)
    )
  })

  it('opens detail modal showing billing breakdown, seedream-5.5 layer info, and admin-only upstream raw links', async () => {
    const wrapper = mountView()
    await flushPromises()

    const detailBtns = wrapper.findAll('[data-testid="row-detail-btn"]')
    // Open video task detail -> verify billing breakdown and upstream artifacts collapsible section
    await detailBtns[0]!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('输出时长 + 参考视频输入时长')
    expect(wrapper.text()).toContain('8 秒')
    expect(wrapper.find('[data-testid="detail-delivery-mode-badge"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="upstream-artifacts-details"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('https://upstream.provider.internal/raw/task_video_001.mp4')

    // Open seedream-5.5 layer task detail -> verify string ('opaque'/'transparent'), boolean, and layer.name fallback
    await detailBtns[1]!.trigger('click')
    await flushPromises()

    const cards = wrapper.findAll('[data-testid="artifact-card"]')
    expect(cards).toHaveLength(4)
    expect(cards[0]!.text()).toContain('图层拆解')
    expect(cards[0]!.text()).toContain('图层 Z=0')
    expect(cards[0]!.text()).toContain('背景层')
    expect(cards[0]!.text()).toContain('2048x2048')

    expect(cards[1]!.text()).toContain('Subject Layer')
    expect(cards[1]!.text()).toContain('图层 Z=1')
    expect(cards[1]!.text()).toContain('前景层')

    expect(cards[2]!.text()).toContain('图层 Z=2')
    expect(cards[2]!.text()).toContain('背景层')

    expect(cards[3]!.text()).toContain('图层 Z=3')
    expect(cards[3]!.text()).toContain('前景层')
  })

  it('does not render web direct upload button or upload modal and exposes muse-video-2.0 & muse-image-2.0 in model filter', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="admin-open-direct-upload-btn"]').exists()).toBe(false)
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
  })

  it('displays formatted token usage and actual cost for per_token video tasks in table and detail modal', async () => {
    const tokenTask: AsyncMediaTaskItem = {
      id: 103,
      task_id: 'task_token_video_003',
      media_type: 'video',
      platform: 'async_video',
      model: 'seedance-2.6',
      status: 'completed',
      progress: 100,
      user_id: 9,
      user_email: 'studio@example.com',
      api_key_id: 18,
      group_id: 6,
      group_name: 'video-token-prod',
      account_id: 50,
      account_name: 'seedance-official-1',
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
      delivery_mode: 'passthrough',
      artifacts: [
        {
          url: 'https://cdn.example.com/async-artifacts/task_token_video_003.mp4',
          kind: 'video',
          duration: 5,
        },
      ],
      created_at: '2026-12-20T10:00:00Z',
      updated_at: '2026-12-20T10:02:00Z',
      completed_at: '2026-12-20T10:02:00Z',
    }

    mocks.list.mockResolvedValueOnce({
      items: [tokenTask],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    mocks.getByTaskId.mockResolvedValueOnce(tokenTask)

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="billing-tokens-usage"]').text()).toContain('93,366 tokens')
    expect(wrapper.text()).toContain('¥6.5356')

    await wrapper.get('[data-testid="row-detail-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-testid="detail-total-tokens"]').text()).toContain('93,366 tokens')
    expect(wrapper.text()).toContain('按 Token 计费')
    expect(wrapper.text()).toContain('¥70.0000')
    expect(wrapper.text()).toContain('/ 百万 Tokens')
  })
})

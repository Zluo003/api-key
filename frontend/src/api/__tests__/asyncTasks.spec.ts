import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  ASYNC_MEDIA_MAX_UPLOAD_BYTES,
  asyncTasksAPI,
  getUserAsyncTask,
  listUserAsyncTasks,
  syncUserAsyncTask,
} from '@/api/asyncTasks'
import {
  adminAsyncTasksAPI,
  getAsyncMediaSettings,
  testAsyncMediaOSS,
  updateAsyncMediaSettings,
} from '@/api/admin/asyncTasks'

const apiClientMocks = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: apiClientMocks,
}))

describe('asyncTasks API', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('calls user async task list, detail, and sync endpoints with cleaned params and abort signal', async () => {
    const controller = new AbortController()
    apiClientMocks.get.mockResolvedValue({
      data: { items: [], total: 0, page: 1, page_size: 20, pages: 0 },
    })
    apiClientMocks.post.mockResolvedValue({ data: { task_id: 'task-1', status: 'completed' } })

    await listUserAsyncTasks(
      { page: 1, page_size: 20, media_type: 'video', status: '', model: '', task_id: undefined },
      { signal: controller.signal }
    )
    expect(apiClientMocks.get).toHaveBeenCalledWith('/async-tasks', {
      params: { page: 1, page_size: 20, media_type: 'video' },
      signal: controller.signal,
    })

    await getUserAsyncTask('task/1')
    expect(apiClientMocks.get).toHaveBeenCalledWith('/async-tasks/task%2F1')

    await syncUserAsyncTask('task/1')
    expect(apiClientMocks.post).toHaveBeenCalledWith('/async-tasks/task%2F1/sync')

    expect(asyncTasksAPI.list).toBe(listUserAsyncTasks)
    expect(asyncTasksAPI.getByTaskId).toBe(getUserAsyncTask)
    expect(asyncTasksAPI.sync).toBe(syncUserAsyncTask)
    expect('presignMediaUpload' in asyncTasksAPI).toBe(false)
    expect('uploadFileDirectToOSS' in asyncTasksAPI).toBe(false)
    expect(ASYNC_MEDIA_MAX_UPLOAD_BYTES).toBe(50 * 1024 * 1024)
  })

  it('calls admin async task and OSS settings endpoints', async () => {
    apiClientMocks.get.mockResolvedValue({
      data: { items: [], total: 0, page: 2, page_size: 20, pages: 1 },
    })
    apiClientMocks.post.mockResolvedValue({ data: { task_id: 'task-2' } })
    apiClientMocks.put.mockResolvedValue({ data: { global_artifact_delivery_mode: 'oss_mirror' } })

    await adminAsyncTasksAPI.list({ page: 2, user_id: 9, media_type: '' })
    expect(apiClientMocks.get).toHaveBeenCalledWith('/admin/async-tasks', {
      params: { page: 2, user_id: 9 },
      signal: undefined,
    })

    await adminAsyncTasksAPI.getByTaskId('task/2')
    expect(apiClientMocks.get).toHaveBeenCalledWith('/admin/async-tasks/task%2F2')

    await adminAsyncTasksAPI.syncTask('task/2')
    expect(apiClientMocks.post).toHaveBeenCalledWith('/admin/async-tasks/task%2F2/sync')

    apiClientMocks.get.mockResolvedValueOnce({
      data: {
        global_artifact_delivery_mode: 'oss_mirror',
        oss_enabled: true,
        oss_direct_upload_enabled: false,
      },
    })
    const settings = await getAsyncMediaSettings()
    expect(apiClientMocks.get).toHaveBeenCalledWith('/admin/settings/async-media')
    expect(settings.oss_direct_upload_enabled).toBe(false)

    await updateAsyncMediaSettings({
      global_artifact_delivery_mode: 'oss_mirror',
      oss_enabled: true,
      oss_direct_upload_enabled: false,
      oss_region: 'cn-beijing',
      oss_presign_expiry_seconds: 600,
      oss_max_upload_bytes: ASYNC_MEDIA_MAX_UPLOAD_BYTES,
      oss_require_sts: false,
    })
    expect(apiClientMocks.put).toHaveBeenCalledWith('/admin/settings/async-media', {
      global_artifact_delivery_mode: 'oss_mirror',
      oss_enabled: true,
      oss_direct_upload_enabled: false,
      oss_region: 'cn-beijing',
      oss_presign_expiry_seconds: 600,
      oss_max_upload_bytes: ASYNC_MEDIA_MAX_UPLOAD_BYTES,
      oss_require_sts: false,
    })

    await updateAsyncMediaSettings({
      global_artifact_delivery_mode: 'oss_mirror',
      oss_enabled: true,
      oss_direct_upload_enabled: true,
      oss_region: 'cn-beijing',
      oss_presign_expiry_seconds: 600,
      oss_max_upload_bytes: ASYNC_MEDIA_MAX_UPLOAD_BYTES,
      oss_require_sts: true,
    })
    expect(apiClientMocks.put).toHaveBeenLastCalledWith('/admin/settings/async-media', {
      global_artifact_delivery_mode: 'oss_mirror',
      oss_enabled: true,
      oss_direct_upload_enabled: true,
      oss_region: 'cn-beijing',
      oss_presign_expiry_seconds: 600,
      oss_max_upload_bytes: ASYNC_MEDIA_MAX_UPLOAD_BYTES,
      oss_require_sts: true,
    })

    await testAsyncMediaOSS({ oss_region: 'cn-beijing' })
    expect(apiClientMocks.post).toHaveBeenCalledWith('/admin/settings/async-media/test-oss', {
      oss_region: 'cn-beijing',
    })
  })
})

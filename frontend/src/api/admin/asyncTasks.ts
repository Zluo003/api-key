/**
 * Admin Async Media Tasks & Global Async Media / Aliyun OSS Settings API
 */

import { apiClient } from '../client'
import type { PaginatedResponse } from '@/types'
import type {
  AsyncMediaTaskItem,
  AsyncMediaTaskListParams,
} from '../asyncTasks'

export type GlobalArtifactDeliveryMode = 'passthrough' | 'oss_mirror' | 'proxy'

export interface AdminAsyncMediaTaskListParams extends AsyncMediaTaskListParams {
  user_id?: number | string
  account_id?: number | string
  group_id?: number | string
}

export interface AsyncMediaSettingsDTO {
  global_artifact_delivery_mode: GlobalArtifactDeliveryMode
  oss_enabled: boolean
  oss_direct_upload_enabled: boolean
  oss_region: string
  oss_endpoint: string
  oss_endpoint_masked: string
  oss_endpoint_configured: boolean
  oss_bucket?: string
  oss_bucket_masked: string
  oss_bucket_configured: boolean
  oss_access_key_id_configured: boolean
  oss_access_key_secret_configured: boolean
  oss_sts_role_arn_configured: boolean
  oss_sts_endpoint: string
  oss_custom_domain: string
  oss_public_base_url: string
  oss_upload_prefix: string
  oss_artifact_prefix: string
  oss_presign_expiry_seconds: number
  oss_max_upload_bytes: number
  oss_require_sts: boolean
  oss_accelerate_endpoint: string
  oss_accelerate_endpoint_configured: boolean
  oss_accelerate_endpoint_masked: string
  oss_accelerate_custom_domain: string
  oss_accelerate_public_base_url: string
  oss_accelerate_user_upload: boolean
  oss_accelerate_user_download: boolean
  oss_accelerate_upstream_download: boolean
  oss_accelerate_server_fetch: boolean
  encryption_key_configured: boolean
}

export interface UpdateAsyncMediaSettingsPayload {
  global_artifact_delivery_mode: GlobalArtifactDeliveryMode
  oss_enabled: boolean
  oss_direct_upload_enabled?: boolean
  oss_region: string
  oss_endpoint?: string
  oss_bucket?: string
  oss_access_key_id?: string
  oss_access_key_secret?: string
  oss_sts_role_arn?: string
  clear_oss_sts_role_arn?: boolean
  oss_sts_endpoint?: string
  oss_custom_domain?: string
  oss_public_base_url?: string
  oss_upload_prefix?: string
  oss_artifact_prefix?: string
  oss_presign_expiry_seconds: number
  oss_max_upload_bytes: number
  oss_require_sts: boolean
  oss_accelerate_endpoint?: string
  clear_oss_accelerate_endpoint?: boolean
  oss_accelerate_custom_domain?: string
  oss_accelerate_public_base_url?: string
  oss_accelerate_user_upload?: boolean
  oss_accelerate_user_download?: boolean
  oss_accelerate_upstream_download?: boolean
  oss_accelerate_server_fetch?: boolean
}

export interface TestAsyncMediaOSSResponse {
  ok: boolean
  sts_verified: boolean
  accelerate_verified?: boolean
  message: string
}

function cleanParams<T extends object>(params?: T): Record<string, unknown> {
  const cleaned: Record<string, unknown> = {}
  if (!params) return cleaned
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') {
      cleaned[key] = value
    }
  }
  return cleaned
}

/**
 * List all async media tasks (Admin view).
 */
export async function list(
  params?: AdminAsyncMediaTaskListParams,
  options?: { signal?: AbortSignal }
): Promise<PaginatedResponse<AsyncMediaTaskItem>> {
  const { data } = await apiClient.get<PaginatedResponse<AsyncMediaTaskItem>>(
    '/admin/async-tasks',
    {
      params: cleanParams(params),
      signal: options?.signal,
    }
  )
  return data
}

/**
 * Get single async media task detail (Admin view).
 */
export async function getByTaskId(taskId: string): Promise<AsyncMediaTaskItem> {
  const { data } = await apiClient.get<AsyncMediaTaskItem>(
    `/admin/async-tasks/${encodeURIComponent(taskId)}`
  )
  return data
}

/**
 * Trigger manual upstream status refresh and billing settlement for an async task.
 */
export async function syncTask(taskId: string): Promise<AsyncMediaTaskItem> {
  const { data } = await apiClient.post<AsyncMediaTaskItem>(
    `/admin/async-tasks/${encodeURIComponent(taskId)}/sync`
  )
  return data
}

/**
 * Fetch masked global async media delivery & Aliyun OSS configuration.
 */
export async function getAsyncMediaSettings(): Promise<AsyncMediaSettingsDTO> {
  const { data } = await apiClient.get<AsyncMediaSettingsDTO>('/admin/settings/async-media')
  return data
}

/**
 * Update global async media delivery & Aliyun OSS configuration.
 * Protected by TOTP step-up verification on the backend.
 */
export async function updateAsyncMediaSettings(
  payload: UpdateAsyncMediaSettingsPayload
): Promise<AsyncMediaSettingsDTO> {
  const { data } = await apiClient.put<AsyncMediaSettingsDTO>(
    '/admin/settings/async-media',
    payload
  )
  return data
}

/**
 * Test Aliyun OSS (and optional STS AssumeRole) connectivity.
 */
export async function testAsyncMediaOSS(
  payload?: Partial<UpdateAsyncMediaSettingsPayload>
): Promise<TestAsyncMediaOSSResponse> {
  const { data } = await apiClient.post<TestAsyncMediaOSSResponse>(
    '/admin/settings/async-media/test-oss',
    payload || {}
  )
  return data
}

export const adminAsyncTasksAPI = {
  list,
  getByTaskId,
  syncTask,
  getAsyncMediaSettings,
  updateAsyncMediaSettings,
  testAsyncMediaOSS,
}

export default adminAsyncTasksAPI

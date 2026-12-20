/**
 * User Async Media Tasks API
 * Handles querying and manually syncing user async multimodal generation tasks.
 */

import { apiClient } from './client'
import type { PaginatedResponse } from '@/types'

// Shared 50 MB hard cap used by admin OSS settings for gateway direct uploads.
export const ASYNC_MEDIA_MAX_UPLOAD_BYTES = 50 * 1024 * 1024 // 50 MB hard limit (52,428,800 bytes)

export type AsyncMediaType = 'video' | 'audio' | 'image'
export type AsyncMediaTaskStatus = 'queued' | 'in_progress' | 'completed' | 'failed'
export type AsyncMediaTaskBillingRule =
  | 'output_only'
  | 'output_plus_input'
  | 'per_token'
  | 'audio_ceil_sec'
  | 'image_tier'
  | (string & {})

export interface AsyncMediaArtifactLayer {
  name?: string
  label?: string
  z_index?: number
  background?: boolean | 'opaque' | 'transparent' | string
  width?: number
  height?: number
  [key: string]: unknown
}

export interface AsyncMediaArtifact {
  url: string
  kind: string
  label?: string
  size?: string
  duration?: number
  layer?: AsyncMediaArtifactLayer | Record<string, unknown>
}

export interface AsyncMediaTaskItem {
  id: number
  task_id: string
  media_type: AsyncMediaType
  platform: string
  model: string
  status: AsyncMediaTaskStatus
  progress: number
  user_id: number
  user_email?: string
  api_key_id: number
  group_id: number
  group_name?: string
  account_id?: number | null
  account_name?: string
  has_video_input: boolean
  requested_duration_seconds: number
  input_video_duration_seconds: number
  actual_duration_seconds: number
  billing_seconds: number
  total_tokens?: number
  billing_rule: AsyncMediaTaskBillingRule
  unit_price: number
  rate_multiplier: number
  hold_amount: number
  actual_cost: number
  billing_status: string
  delivery_mode?: string
  request_summary?: Record<string, unknown> | null
  artifacts: AsyncMediaArtifact[]
  upstream_artifacts?: AsyncMediaArtifact[]
  error_code?: string
  error_message?: string
  created_at: string
  updated_at: string
  completed_at?: string | null
}

export interface AsyncMediaTaskListParams {
  page?: number
  page_size?: number
  media_type?: AsyncMediaType | ''
  status?: AsyncMediaTaskStatus | ''
  model?: string
  task_id?: string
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
 * List current user's async media generation tasks.
 */
export async function listUserAsyncTasks(
  params?: AsyncMediaTaskListParams,
  options?: { signal?: AbortSignal }
): Promise<PaginatedResponse<AsyncMediaTaskItem>> {
  const { data } = await apiClient.get<PaginatedResponse<AsyncMediaTaskItem>>('/async-tasks', {
    params: cleanParams(params),
    signal: options?.signal,
  })
  return data
}

/**
 * Get single async task detail owned by current user.
 */
export async function getUserAsyncTask(taskId: string): Promise<AsyncMediaTaskItem> {
  const { data } = await apiClient.get<AsyncMediaTaskItem>(
    `/async-tasks/${encodeURIComponent(taskId)}`
  )
  return data
}

/**
 * Trigger manual upstream status refresh and billing settlement for a user task.
 */
export async function syncUserAsyncTask(taskId: string): Promise<AsyncMediaTaskItem> {
  const { data } = await apiClient.post<AsyncMediaTaskItem>(
    `/async-tasks/${encodeURIComponent(taskId)}/sync`
  )
  return data
}

export const asyncTasksAPI = {
  list: listUserAsyncTasks,
  getByTaskId: getUserAsyncTask,
  sync: syncUserAsyncTask,
}

export default asyncTasksAPI

<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="space-y-3">
          <!-- Top Row: Media Type Tabs + Action Buttons -->
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="inline-flex rounded-xl bg-gray-100 p-1 dark:bg-dark-800" role="tablist">
              <button
                v-for="tab in mediaTabs"
                :key="tab.value"
                type="button"
                role="tab"
                :aria-selected="filters.media_type === tab.value"
                :data-testid="`admin-async-tab-${tab.value || 'all'}`"
                :class="[
                  'rounded-lg px-3.5 py-1.5 text-sm font-medium transition-all',
                  filters.media_type === tab.value
                    ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-700 dark:text-primary-400'
                    : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'
                ]"
                @click="selectMediaTab(tab.value)"
              >
                {{ tab.label }}
              </button>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="btn btn-secondary"
                :disabled="loading"
                @click="resetFilters"
              >
                {{ t('asyncTasks.actions.resetFilters') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary"
                :disabled="loading"
                :title="t('common.refresh')"
                @click="loadTasks"
              >
                <Icon name="refresh" size="md" :class="{ 'animate-spin': loading }" />
              </button>
            </div>
          </div>

          <!-- Second Row: Detailed Filters -->
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-6">
            <SearchInput
              v-model="filters.task_id"
              :placeholder="t('asyncTasks.filters.searchTaskId')"
              @search="applyFilters"
            />
            <Select
              v-model="filters.status"
              :options="statusOptions"
              :placeholder="t('asyncTasks.filters.statusPlaceholder')"
              @change="applyFilters"
            />
            <Select
              v-model="filters.model"
              :options="modelOptions"
              searchable
              creatable
              clearable
              :placeholder="t('asyncTasks.filters.modelPlaceholder')"
              @change="applyFilters"
            />
            <input
              v-model="filters.user_id"
              type="text"
              inputmode="numeric"
              class="input"
              data-testid="admin-filter-user-id"
              :placeholder="t('asyncTasks.filters.userIdPlaceholder')"
              @keyup.enter="applyFilters"
              @change="applyFilters"
            />
            <input
              v-model="filters.account_id"
              type="text"
              inputmode="numeric"
              class="input"
              data-testid="admin-filter-account-id"
              :placeholder="t('asyncTasks.filters.accountIdPlaceholder')"
              @keyup.enter="applyFilters"
              @change="applyFilters"
            />
            <input
              v-model="filters.group_id"
              type="text"
              inputmode="numeric"
              class="input"
              data-testid="admin-filter-group-id"
              :placeholder="t('asyncTasks.filters.groupIdPlaceholder')"
              @keyup.enter="applyFilters"
              @change="applyFilters"
            />
          </div>
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="tasks"
          :loading="loading"
          row-key="task_id"
        >
          <template #empty>
            <div class="flex flex-col items-center py-8 text-center">
              <Icon name="inbox" size="xl" class="mb-3 h-10 w-10 text-gray-400 dark:text-dark-500" />
              <p class="text-base font-medium text-gray-900 dark:text-white">
                {{ t('asyncTasks.table.emptyTitle') }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('asyncTasks.table.emptyHint') }}
              </p>
            </div>
          </template>

          <template #cell-task_id="{ row }">
            <div class="flex items-center gap-1.5">
              <button
                type="button"
                class="max-w-[180px] truncate font-mono text-xs font-medium text-primary-600 hover:underline dark:text-primary-400"
                :title="row.task_id"
                @click="openDetail(row)"
              >
                {{ row.task_id }}
              </button>
              <button
                type="button"
                class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-700 dark:hover:text-gray-200"
                :title="t('asyncTasks.actions.copyTaskId')"
                @click="copyText(row.task_id, t('asyncTasks.messages.taskIdCopied'))"
              >
                <Icon name="copy" size="xs" />
              </button>
            </div>
          </template>

          <template #cell-media_model="{ row }">
            <div class="flex flex-col gap-1">
              <div class="flex items-center gap-1.5">
                <span :class="['inline-flex rounded px-1.5 py-0.5 text-[11px] font-semibold', mediaTypeBadgeClass(row.media_type)]">
                  {{ t(`asyncTasks.mediaTypes.${row.media_type}`) }}
                </span>
                <span class="font-mono text-xs font-medium text-gray-900 dark:text-white">
                  {{ row.model }}
                </span>
              </div>
              <div class="flex items-center gap-1.5 text-[11px] text-gray-500 dark:text-gray-400">
                <span>{{ deliveryModeLabel(row.delivery_mode) }}</span>
                <span
                  v-if="row.has_video_input"
                  class="rounded bg-amber-50 px-1 py-0.5 text-[10px] font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                >
                  {{ t('asyncTasks.table.withVideoInput') }}
                </span>
              </div>
            </div>
          </template>

          <template #cell-status="{ row }">
            <div class="space-y-1">
              <span :class="['inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium', statusBadgeClass(row.status)]">
                <span :class="['h-1.5 w-1.5 rounded-full', statusDotClass(row.status)]" />
                {{ t(`asyncTasks.statuses.${row.status}`) }}
              </span>
              <div v-if="row.status === 'queued' || row.status === 'in_progress'" class="w-24">
                <div class="h-1.5 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                  <div
                    class="h-full rounded-full bg-primary-500"
                    :style="{ width: `${clampProgress(row.progress)}%` }"
                  />
                </div>
                <div class="mt-0.5 font-mono text-[10px] text-gray-500 dark:text-gray-400">
                  {{ clampProgress(row.progress) }}%
                </div>
              </div>
            </div>
          </template>

          <template #cell-owner="{ row }">
            <div class="space-y-0.5 text-xs">
              <div class="truncate text-gray-900 dark:text-white" :title="row.user_email || `#${row.user_id}`">
                <span class="text-gray-400">{{ t('asyncTasks.table.userLabel') }}:</span>
                {{ row.user_email || `#${row.user_id}` }}
              </div>
              <div class="truncate text-gray-600 dark:text-gray-300">
                <span class="text-gray-400">{{ t('asyncTasks.table.groupLabel') }}:</span>
                {{ row.group_name || `#${row.group_id}` }}
              </div>
              <div v-if="row.account_id || row.account_name" class="truncate text-gray-500 dark:text-gray-400">
                <span class="text-gray-400">{{ t('asyncTasks.table.accountLabel') }}:</span>
                {{ row.account_name || `#${row.account_id}` }}
              </div>
            </div>
          </template>

          <template #cell-billing="{ row }">
            <div class="space-y-0.5 text-xs">
              <div class="font-mono font-semibold text-gray-900 dark:text-white">
                {{ t('asyncTasks.table.actualPrefix') }} ¥{{ formatMoney(row.actual_cost) }}
              </div>
              <div class="flex flex-wrap items-center gap-1.5 text-[11px] text-gray-500 dark:text-gray-400">
                <span class="font-mono">{{ t('asyncTasks.table.holdPrefix') }} ¥{{ formatMoney(row.hold_amount) }}</span>
                <span
                  v-if="hasTokenBilling(row)"
                  class="font-mono text-indigo-600 dark:text-indigo-400"
                  data-testid="billing-tokens-usage"
                >
                  · {{ formatTokenUsageLabel(row) }}
                </span>
                <span v-else-if="row.billing_seconds > 0" class="font-mono">
                  · {{ t('asyncTasks.table.secondsUnit', { seconds: row.billing_seconds }) }}
                </span>
                <span class="rounded bg-gray-100 px-1 py-0.5 text-[10px] dark:bg-dark-700">
                  {{ billingStatusLabel(row.billing_status) }}
                </span>
              </div>
            </div>
          </template>

          <template #cell-artifacts="{ row }">
            <div v-if="row.artifacts && row.artifacts.length > 0" class="flex flex-wrap items-center gap-1.5">
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                data-testid="row-copy-artifact-btn"
                :title="row.artifacts[0].url"
                @click="copyText(row.artifacts[0].url, t('asyncTasks.messages.urlCopied'))"
              >
                <Icon name="copy" size="xs" class="mr-1" />
                {{ t('asyncTasks.actions.copyFirstUrl') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                data-testid="row-preview-btn"
                @click="openDetail(row)"
              >
                <Icon name="eye" size="xs" class="mr-1" />
                {{ t('asyncTasks.table.artifactCount', { count: row.artifacts.length }) }}
              </button>
            </div>
            <span v-else class="text-xs text-gray-400 dark:text-gray-500">
              {{ t('asyncTasks.table.noArtifacts') }}
            </span>
          </template>

          <template #cell-created_at="{ value }">
            <span class="whitespace-nowrap text-xs text-gray-600 dark:text-gray-300">
              {{ formatDateTime(value) || '-' }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div class="flex items-center gap-1.5">
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                data-testid="row-detail-btn"
                @click="openDetail(row)"
              >
                <Icon name="eye" size="xs" class="mr-1" />
                {{ t('asyncTasks.actions.viewDetail') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                data-testid="row-sync-btn"
                :disabled="syncingTaskIds.has(row.task_id)"
                @click="handleSyncTask(row.task_id)"
              >
                <Icon
                  name="refresh"
                  size="xs"
                  class="mr-1"
                  :class="{ 'animate-spin': syncingTaskIds.has(row.task_id) }"
                />
                {{ t('asyncTasks.actions.syncStatus') }}
              </button>
            </div>
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>

    <AsyncTaskDetailModal
      :show="showDetailModal"
      :task="selectedTask"
      :is-admin="true"
      :syncing="selectedTask ? syncingTaskIds.has(selectedTask.task_id) : false"
      @close="showDetailModal = false"
      @sync="handleSyncTask"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import AsyncTaskDetailModal from '@/components/common/AsyncTaskDetailModal.vue'
import type { Column } from '@/components/common/types'
import { adminAsyncTasksAPI } from '@/api/admin/asyncTasks'
import type {
  AsyncMediaTaskItem,
  AsyncMediaTaskStatus,
  AsyncMediaType,
} from '@/api/asyncTasks'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { getPersistedPageSize, setPersistedPageSize } from '@/composables/usePersistedPageSize'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'

import {
  asyncAudioModels,
  asyncImageModels,
  asyncVideoModels
} from '@/composables/useModelWhitelist'

const ASYNC_MODEL_PRESETS = [
  ...asyncVideoModels,
  ...asyncAudioModels,
  ...asyncImageModels,
]

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const loading = ref(false)
const tasks = ref<AsyncMediaTaskItem[]>([])
const selectedTask = ref<AsyncMediaTaskItem | null>(null)
const showDetailModal = ref(false)
const syncingTaskIds = ref<Set<string>>(new Set())
let abortController: AbortController | null = null

const filters = reactive<{
  media_type: AsyncMediaType | ''
  status: AsyncMediaTaskStatus | ''
  model: string
  task_id: string
  user_id: string
  account_id: string
  group_id: string
}>({
  media_type: '',
  status: '',
  model: '',
  task_id: '',
  user_id: '',
  account_id: '',
  group_id: '',
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0,
})

const mediaTabs = computed<Array<{ value: AsyncMediaType | ''; label: string }>>(() => [
  { value: '', label: t('asyncTasks.tabs.all') },
  { value: 'video', label: t('asyncTasks.tabs.video') },
  { value: 'audio', label: t('asyncTasks.tabs.audio') },
  { value: 'image', label: t('asyncTasks.tabs.image') },
])

const statusOptions = computed(() => [
  { value: '', label: t('asyncTasks.statuses.all') },
  { value: 'queued', label: t('asyncTasks.statuses.queued') },
  { value: 'in_progress', label: t('asyncTasks.statuses.in_progress') },
  { value: 'completed', label: t('asyncTasks.statuses.completed') },
  { value: 'failed', label: t('asyncTasks.statuses.failed') },
])

const modelOptions = computed(() => [
  { value: '', label: t('asyncTasks.filters.allModels') },
  ...ASYNC_MODEL_PRESETS.map((model) => ({ value: model, label: model })),
])

const columns = computed<Column[]>(() => [
  { key: 'task_id', label: t('asyncTasks.columns.taskId') },
  { key: 'media_model', label: t('asyncTasks.columns.mediaAndModel') },
  { key: 'status', label: t('asyncTasks.columns.status') },
  { key: 'owner', label: t('asyncTasks.columns.owner') },
  { key: 'billing', label: t('asyncTasks.columns.billing') },
  { key: 'artifacts', label: t('asyncTasks.columns.artifacts') },
  { key: 'created_at', label: t('asyncTasks.columns.createdAt') },
  { key: 'actions', label: t('asyncTasks.columns.actions') },
])

async function loadTasks() {
  abortController?.abort()
  abortController = new AbortController()
  loading.value = true

  try {
    const resp = await adminAsyncTasksAPI.list(
      {
        page: pagination.page,
        page_size: pagination.page_size,
        media_type: filters.media_type || undefined,
        status: filters.status || undefined,
        model: filters.model.trim() || undefined,
        task_id: filters.task_id.trim() || undefined,
        user_id: filters.user_id.trim() || undefined,
        account_id: filters.account_id.trim() || undefined,
        group_id: filters.group_id.trim() || undefined,
      },
      { signal: abortController.signal }
    )
    tasks.value = Array.isArray(resp.items) ? resp.items : []
    pagination.total = resp.total ?? 0
    pagination.pages = resp.pages ?? 0
  } catch (err: unknown) {
    if ((err as { code?: string })?.code === 'ERR_CANCELED') return
    appStore.showError(extractApiErrorMessage(err, t('asyncTasks.messages.loadFailed')))
  } finally {
    loading.value = false
  }
}

function selectMediaTab(tab: AsyncMediaType | '') {
  filters.media_type = tab
  pagination.page = 1
  void loadTasks()
}

function applyFilters() {
  pagination.page = 1
  void loadTasks()
}

function resetFilters() {
  filters.media_type = ''
  filters.status = ''
  filters.model = ''
  filters.task_id = ''
  filters.user_id = ''
  filters.account_id = ''
  filters.group_id = ''
  pagination.page = 1
  void loadTasks()
}

function handlePageChange(nextPage: number) {
  pagination.page = nextPage
  void loadTasks()
}

function handlePageSizeChange(nextSize: number) {
  pagination.page_size = nextSize
  setPersistedPageSize(nextSize)
  pagination.page = 1
  void loadTasks()
}

async function openDetail(row: AsyncMediaTaskItem) {
  selectedTask.value = row
  showDetailModal.value = true
  try {
    const fresh = await adminAsyncTasksAPI.getByTaskId(row.task_id)
    replaceTaskInList(fresh)
    if (selectedTask.value?.task_id === fresh.task_id) {
      selectedTask.value = fresh
    }
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('asyncTasks.messages.detailLoadFailed')))
  }
}

function replaceTaskInList(updated: AsyncMediaTaskItem) {
  const index = tasks.value.findIndex((item) => item.task_id === updated.task_id)
  if (index >= 0) {
    tasks.value[index] = updated
  }
}

async function handleSyncTask(taskId: string) {
  if (syncingTaskIds.value.has(taskId)) return
  const next = new Set(syncingTaskIds.value)
  next.add(taskId)
  syncingTaskIds.value = next

  try {
    const updated = await adminAsyncTasksAPI.syncTask(taskId)
    replaceTaskInList(updated)
    if (selectedTask.value?.task_id === updated.task_id) {
      selectedTask.value = updated
    }
    appStore.showSuccess(t('asyncTasks.messages.syncSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('asyncTasks.messages.syncFailed')))
  } finally {
    const after = new Set(syncingTaskIds.value)
    after.delete(taskId)
    syncingTaskIds.value = after
  }
}

function clampProgress(value: number): number {
  const num = Number(value ?? 0)
  if (!Number.isFinite(num)) return 0
  return Math.max(0, Math.min(100, Math.round(num)))
}

function formatMoney(value: number | null | undefined): string {
  const num = Number(value ?? 0)
  return Number.isFinite(num) ? num.toFixed(4) : '0.0000'
}

function resolveTotalTokens(row: AsyncMediaTaskItem): number {
  if (typeof row.total_tokens === 'number' && Number.isFinite(row.total_tokens) && row.total_tokens > 0) {
    return Math.round(row.total_tokens)
  }
  const summaryTokens = Number(row.request_summary?.total_tokens)
  if (Number.isFinite(summaryTokens) && summaryTokens > 0) {
    return Math.round(summaryTokens)
  }
  return 0
}

function hasTokenBilling(row: AsyncMediaTaskItem): boolean {
  return row.billing_rule === 'per_token' || resolveTotalTokens(row) > 0
}

function formatTokenUsageLabel(row: AsyncMediaTaskItem): string {
  const tokens = resolveTotalTokens(row)
  if (tokens > 0) {
    return t('asyncTasks.table.tokensUnit', {
      tokens: new Intl.NumberFormat('en-US').format(tokens),
    })
  }
  return t('asyncTasks.billingRules.per_token')
}

function mediaTypeBadgeClass(type: AsyncMediaType): string {
  switch (type) {
    case 'video':
      return 'bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-300'
    case 'audio':
      return 'bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
    case 'image':
      return 'bg-pink-100 text-pink-700 dark:bg-pink-900/30 dark:text-pink-300'
    default:
      return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
  }
}

function statusBadgeClass(status: AsyncMediaTaskStatus): string {
  switch (status) {
    case 'completed':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    case 'failed':
      return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
    case 'in_progress':
      return 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300'
    default:
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  }
}

function statusDotClass(status: AsyncMediaTaskStatus): string {
  switch (status) {
    case 'completed':
      return 'bg-emerald-500'
    case 'failed':
      return 'bg-red-500'
    case 'in_progress':
      return 'bg-blue-500 animate-pulse'
    default:
      return 'bg-amber-500'
  }
}

function billingStatusLabel(status: string): string {
  if (status === 'held' || status === 'settled' || status === 'refunded' || status === 'none') {
    return t(`asyncTasks.billingStatuses.${status}`)
  }
  return status || '-'
}

function deliveryModeLabel(mode: string): string {
  if (
    mode === 'follow_global' ||
    mode === 'passthrough' ||
    mode === 'oss_mirror' ||
    mode === 'proxy'
  ) {
    return t(`asyncTasks.deliveryModes.${mode}`)
  }
  return mode || '-'
}

async function copyText(text: string, message: string) {
  await copyToClipboard(text, message)
}

onMounted(() => {
  void loadTasks()
})

onUnmounted(() => {
  abortController?.abort()
})
</script>

<template>
  <BaseDialog
    :show="show"
    :title="t('asyncTasks.detail.title')"
    width="extra-wide"
    @close="handleClose"
  >
    <div v-if="task" class="space-y-5">
      <!-- Top Summary Header -->
      <div class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/60">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 space-y-1.5">
            <div class="flex flex-wrap items-center gap-2">
              <span :class="['inline-flex items-center rounded-md px-2 py-0.5 text-xs font-semibold', mediaTypeBadgeClass(task.media_type)]">
                {{ t(`asyncTasks.mediaTypes.${task.media_type}`) }}
              </span>
              <span class="rounded-md bg-gray-200/80 px-2 py-0.5 font-mono text-xs font-medium text-gray-800 dark:bg-dark-700 dark:text-gray-200">
                {{ task.model }}
              </span>
              <span :class="['inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-semibold', statusBadgeClass(task.status)]">
                <span :class="['h-1.5 w-1.5 rounded-full', statusDotClass(task.status)]" />
                {{ t(`asyncTasks.statuses.${task.status}`) }}
                <span v-if="task.status === 'in_progress' || task.status === 'queued'" class="font-mono">
                  ({{ normalizedProgress }}%)
                </span>
              </span>
              <span
                v-if="isAdmin && task.delivery_mode"
                data-testid="detail-delivery-mode-badge"
                class="inline-flex items-center rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
              >
                {{ deliveryModeLabel(task.delivery_mode) }}
              </span>
            </div>
            <div class="flex flex-wrap items-center gap-2 text-xs text-gray-600 dark:text-gray-300">
              <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.taskId') }}:</span>
              <code class="rounded bg-white px-2 py-0.5 font-mono text-xs text-gray-900 ring-1 ring-gray-200 dark:bg-dark-900 dark:text-gray-100 dark:ring-dark-600">
                {{ task.task_id }}
              </code>
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20"
                @click="copyText(task.task_id, t('asyncTasks.messages.taskIdCopied'))"
              >
                <Icon name="copy" size="xs" />
                {{ t('asyncTasks.actions.copyTaskId') }}
              </button>
            </div>
          </div>

          <button
            type="button"
            class="btn btn-secondary btn-sm shrink-0"
            data-testid="detail-sync-btn"
            :disabled="syncing"
            @click="emit('sync', task.task_id)"
          >
            <Icon name="refresh" size="sm" class="mr-1.5" :class="{ 'animate-spin': syncing }" />
            {{ syncing ? t('asyncTasks.actions.syncing') : t('asyncTasks.actions.syncStatus') }}
          </button>
        </div>

        <!-- Progress Bar (active states) -->
        <div v-if="task.status === 'queued' || task.status === 'in_progress'" class="mt-3">
          <div class="mb-1 flex items-center justify-between text-xs text-gray-500 dark:text-gray-400">
            <span>{{ t('asyncTasks.detail.progress') }}</span>
            <span class="font-mono">{{ normalizedProgress }}%</span>
          </div>
          <div class="h-2 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
            <div
              class="h-full rounded-full bg-primary-500 transition-all duration-300"
              :style="{ width: `${normalizedProgress}%` }"
            />
          </div>
        </div>

        <!-- Metadata Grid -->
        <div class="mt-4 grid grid-cols-2 gap-3 border-t border-gray-200/80 pt-3 text-xs dark:border-dark-700 sm:grid-cols-4">
          <div>
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.platform') }}</div>
            <div class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">{{ task.platform || '-' }}</div>
          </div>
          <div>
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.createdAt') }}</div>
            <div class="mt-0.5 font-medium text-gray-900 dark:text-white">{{ formatTimeValue(task.created_at) }}</div>
          </div>
          <div>
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.updatedAt') }}</div>
            <div class="mt-0.5 font-medium text-gray-900 dark:text-white">{{ formatTimeValue(task.updated_at) }}</div>
          </div>
          <div>
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.completedAt') }}</div>
            <div class="mt-0.5 font-medium text-gray-900 dark:text-white">{{ formatTimeValue(task.completed_at) }}</div>
          </div>

          <template v-if="isAdmin">
            <div>
              <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.user') }}</div>
              <div class="mt-0.5 truncate font-medium text-gray-900 dark:text-white" :title="task.user_email || `#${task.user_id}`">
                {{ task.user_email ? `${task.user_email} (#${task.user_id})` : `#${task.user_id}` }}
              </div>
            </div>
            <div>
              <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.group') }}</div>
              <div class="mt-0.5 truncate font-medium text-gray-900 dark:text-white">
                {{ task.group_name ? `${task.group_name} (#${task.group_id})` : `#${task.group_id}` }}
              </div>
            </div>
            <div>
              <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.account') }}</div>
              <div class="mt-0.5 truncate font-medium text-gray-900 dark:text-white">
                {{ task.account_name ? `${task.account_name} (#${task.account_id})` : task.account_id ? `#${task.account_id}` : '-' }}
              </div>
            </div>
            <div>
              <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.apiKeyId') }}</div>
              <div class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">#{{ task.api_key_id }}</div>
            </div>
          </template>
        </div>
      </div>

      <!-- Error Details -->
      <div
        v-if="task.error_code || task.error_message"
        class="rounded-xl border border-red-200 bg-red-50 p-4 dark:border-red-900/50 dark:bg-red-900/20"
      >
        <div class="flex items-center gap-2 text-sm font-semibold text-red-700 dark:text-red-300">
          <Icon name="exclamationCircle" size="sm" />
          <span>{{ t('asyncTasks.detail.errorSectionTitle') }}</span>
          <span v-if="task.error_code" class="rounded bg-red-100 px-1.5 py-0.5 font-mono text-xs dark:bg-red-900/50">
            {{ task.error_code }}
          </span>
        </div>
        <p v-if="task.error_message" class="mt-1.5 whitespace-pre-wrap break-words text-xs text-red-700 dark:text-red-200">
          {{ task.error_message }}
        </p>
      </div>

      <!-- Billing Breakdown -->
      <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-900/40">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('asyncTasks.detail.billingSectionTitle') }}
          </h4>
          <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium', billingStatusBadgeClass(task.billing_status)]">
            {{ billingStatusLabel(task.billing_status) }}
          </span>
        </div>

        <div class="grid grid-cols-2 gap-3 text-xs sm:grid-cols-4">
          <div class="rounded-lg bg-gray-50 p-2.5 dark:bg-dark-800">
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.holdAmount') }}</div>
            <div class="mt-1 font-mono text-sm font-semibold text-gray-900 dark:text-white">
              ¥{{ formatMoney(task.hold_amount) }}
            </div>
          </div>
          <div class="rounded-lg bg-gray-50 p-2.5 dark:bg-dark-800">
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.actualCost') }}</div>
            <div class="mt-1 font-mono text-sm font-semibold text-primary-600 dark:text-primary-400">
              ¥{{ formatMoney(task.actual_cost) }}
            </div>
          </div>
          <div class="rounded-lg bg-gray-50 p-2.5 dark:bg-dark-800">
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.unitPrice') }}</div>
            <div class="mt-1 font-mono text-sm font-semibold text-gray-900 dark:text-white">
              ¥{{ formatMoney(task.unit_price) }}<span
                v-if="task.billing_rule === 'per_token'"
                class="ml-1 font-sans text-[11px] font-normal text-gray-500 dark:text-gray-400"
              >{{ t('asyncTasks.detail.perMillionTokensUnit') }}</span>
            </div>
          </div>
          <div class="rounded-lg bg-gray-50 p-2.5 dark:bg-dark-800">
            <div class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.rateMultiplier') }}</div>
            <div class="mt-1 font-mono text-sm font-semibold text-gray-900 dark:text-white">
              {{ task.rate_multiplier }}x
            </div>
          </div>
        </div>

        <div
          v-if="showDurationBreakdown"
          class="mt-3 grid grid-cols-2 gap-3 border-t border-gray-100 pt-3 text-xs dark:border-dark-700 sm:grid-cols-3"
        >
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.hasVideoInput') }}:</span>
            <span class="ml-1.5 font-medium text-gray-900 dark:text-white">
              {{ task.has_video_input ? t('asyncTasks.detail.hasVideoInputYes') : t('asyncTasks.detail.hasVideoInputNo') }}
            </span>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.requestedDuration') }}:</span>
            <span class="ml-1.5 font-mono font-medium text-gray-900 dark:text-white">
              {{ formatSeconds(task.requested_duration_seconds) }}
            </span>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.actualDuration') }}:</span>
            <span class="ml-1.5 font-mono font-medium text-gray-900 dark:text-white">
              {{ formatSeconds(task.actual_duration_seconds) }}
            </span>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.inputVideoDuration') }}:</span>
            <span class="ml-1.5 font-mono font-medium text-gray-900 dark:text-white">
              {{ formatSeconds(task.input_video_duration_seconds) }}
            </span>
          </div>
          <div v-if="resolvedTaskTokens > 0 || task.billing_rule === 'per_token'" data-testid="detail-total-tokens">
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.totalTokens') }}:</span>
            <span class="ml-1.5 font-mono font-semibold text-indigo-600 dark:text-indigo-400">
              {{
                resolvedTaskTokens > 0
                  ? t('asyncTasks.table.tokensUnit', { tokens: formatTokenCount(resolvedTaskTokens) })
                  : '-'
              }}
            </span>
          </div>
          <div v-else>
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.billingSeconds') }}:</span>
            <span class="ml-1.5 font-mono font-semibold text-primary-600 dark:text-primary-400">
              {{ formatSeconds(task.billing_seconds) }}
            </span>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('asyncTasks.detail.billingRule') }}:</span>
            <span class="ml-1.5 font-medium text-gray-900 dark:text-white">
              {{ billingRuleLabel(task.billing_rule) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Generated Artifacts -->
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('asyncTasks.detail.artifactsSectionTitle', { count: artifacts.length }) }}
          </h4>
        </div>

        <div
          v-if="artifacts.length === 0"
          class="rounded-xl border border-dashed border-gray-200 py-8 text-center text-sm text-gray-500 dark:border-dark-700 dark:text-gray-400"
        >
          {{ t('asyncTasks.detail.noArtifactsYet') }}
        </div>

        <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div
            v-for="(artifact, idx) in artifacts"
            :key="`${artifact.url}-${idx}`"
            data-testid="artifact-card"
            class="flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm dark:border-dark-700 dark:bg-dark-800"
          >
            <!-- Preview Media -->
            <div class="relative flex min-h-[160px] items-center justify-center bg-gray-950/5 p-2 dark:bg-black/40">
              <video
                v-if="isVideoArtifact(artifact) && safeUrl(artifact.url)"
                :src="safeUrl(artifact.url)"
                controls
                preload="metadata"
                class="max-h-64 w-full rounded-lg bg-black"
              />
              <div
                v-else-if="isAudioArtifact(artifact) && safeUrl(artifact.url)"
                class="w-full px-3 py-6"
              >
                <audio :src="safeUrl(artifact.url)" controls class="w-full" />
              </div>
              <button
                v-else-if="isImageArtifact(artifact) && safeUrl(artifact.url)"
                type="button"
                class="group relative flex w-full items-center justify-center overflow-hidden rounded-lg"
                @click="lightboxUrl = safeUrl(artifact.url)"
              >
                <img
                  :src="safeUrl(artifact.url)"
                  :alt="artifact.label || `#${idx + 1}`"
                  class="max-h-64 w-full object-contain"
                />
                <span class="pointer-events-none absolute inset-0 flex items-center justify-center bg-black/0 transition-colors group-hover:bg-black/25">
                  <Icon name="eye" size="lg" class="text-white opacity-0 transition-opacity group-hover:opacity-100" />
                </span>
              </button>
              <div v-else class="py-8 text-xs text-gray-400">
                {{ artifact.kind || task.media_type }}
              </div>
            </div>

            <!-- Artifact Metadata + Layer Info + URL Actions -->
            <div class="flex flex-1 flex-col justify-between gap-2.5 p-3">
              <div class="space-y-1.5">
                <div class="flex flex-wrap items-center gap-1.5 text-xs">
                  <span class="font-semibold text-gray-900 dark:text-white">
                    {{ resolvedArtifactLabel(artifact, idx) }}
                  </span>
                  <span
                    v-if="artifact.kind"
                    class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-600 dark:bg-dark-700 dark:text-gray-300"
                  >
                    {{ artifact.kind }}
                  </span>
                  <!-- Seedream 5.5 Layer Metadata -->
                  <template v-if="artifact.layer">
                    <span class="rounded bg-violet-100 px-1.5 py-0.5 text-[11px] font-medium text-violet-700 dark:bg-violet-900/30 dark:text-violet-300">
                      {{ t('asyncTasks.detail.layerDecompositionBadge') }}
                    </span>
                    <span
                      v-if="layerZIndex(artifact.layer) !== null"
                      class="rounded bg-blue-100 px-1.5 py-0.5 font-mono text-[11px] font-medium text-blue-700 dark:bg-blue-900/30 dark:text-blue-300"
                    >
                      {{ t('asyncTasks.detail.layerIndex', { index: layerZIndex(artifact.layer) }) }}
                    </span>
                    <span
                      v-if="layerBackgroundFlag(artifact.layer) !== null"
                      :class="[
                        'rounded px-1.5 py-0.5 text-[11px] font-medium',
                        layerBackgroundFlag(artifact.layer)
                          ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300'
                          : 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                      ]"
                    >
                      {{
                        layerBackgroundFlag(artifact.layer)
                          ? t('asyncTasks.detail.layerBackground')
                          : t('asyncTasks.detail.layerForeground')
                      }}
                    </span>
                  </template>
                  <span
                    v-if="resolvedArtifactSize(artifact)"
                    class="text-[11px] text-gray-500 dark:text-gray-400"
                  >
                    {{ t('asyncTasks.detail.artifactSize', { size: resolvedArtifactSize(artifact) }) }}
                  </span>
                  <span
                    v-if="typeof artifact.duration === 'number' && artifact.duration > 0"
                    class="text-[11px] text-gray-500 dark:text-gray-400"
                  >
                    {{ t('asyncTasks.detail.artifactDuration', { duration: artifact.duration }) }}
                  </span>
                </div>

                <div
                  class="truncate rounded bg-gray-50 px-2 py-1 font-mono text-[11px] text-gray-600 dark:bg-dark-900 dark:text-gray-300"
                  :title="artifact.url"
                >
                  {{ artifact.url }}
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  class="btn btn-secondary btn-xs"
                  data-testid="artifact-copy-btn"
                  @click="copyText(artifact.url, t('asyncTasks.messages.urlCopied'))"
                >
                  <Icon name="copy" size="xs" class="mr-1" />
                  {{ t('asyncTasks.actions.copyUrl') }}
                </button>
                <a
                  v-if="safeUrl(artifact.url)"
                  :href="safeUrl(artifact.url)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="btn btn-secondary btn-xs"
                >
                  <Icon name="externalLink" size="xs" class="mr-1" />
                  {{ t('asyncTasks.actions.openInNewTab') }}
                </a>
                <a
                  v-if="safeUrl(artifact.url)"
                  :href="safeUrl(artifact.url)"
                  download
                  target="_blank"
                  rel="noopener noreferrer"
                  class="btn btn-secondary btn-xs"
                >
                  <Icon name="download" size="xs" class="mr-1" />
                  {{ t('asyncTasks.actions.download') }}
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Admin-Only Collapsible Upstream Raw Artifacts -->
      <details
        v-if="isAdmin && upstreamArtifacts.length > 0"
        data-testid="upstream-artifacts-details"
        class="rounded-xl border border-amber-200 bg-amber-50/50 p-4 dark:border-amber-800/60 dark:bg-amber-900/10"
      >
        <summary class="cursor-pointer text-sm font-medium text-amber-900 dark:text-amber-200">
          {{ t('asyncTasks.detail.upstreamArtifactsToggle', { count: upstreamArtifacts.length }) }}
        </summary>
        <p class="mt-2 text-xs text-amber-800/90 dark:text-amber-300/90">
          {{ t('asyncTasks.detail.upstreamArtifactsHint') }}
        </p>
        <div class="mt-3 space-y-2">
          <div
            v-for="(item, idx) in upstreamArtifacts"
            :key="`upstream-${idx}-${item.url}`"
            class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200/70 bg-white px-3 py-2 text-xs dark:border-dark-700 dark:bg-dark-800"
          >
            <div class="min-w-0 flex-1">
              <div class="font-medium text-gray-800 dark:text-gray-200">
                {{ item.label || item.kind || `#${idx + 1}` }}
              </div>
              <div class="truncate font-mono text-[11px] text-gray-500 dark:text-gray-400" :title="item.url">
                {{ item.url }}
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
              <button
                type="button"
                class="btn btn-secondary btn-xs"
                @click="copyText(item.url, t('asyncTasks.messages.urlCopied'))"
              >
                {{ t('asyncTasks.actions.copyUrl') }}
              </button>
              <a
                v-if="safeUrl(item.url)"
                :href="safeUrl(item.url)"
                target="_blank"
                rel="noopener noreferrer"
                class="btn btn-secondary btn-xs"
              >
                {{ t('asyncTasks.actions.openInNewTab') }}
              </a>
            </div>
          </div>
        </div>
      </details>

      <!-- Request Summary -->
      <details class="rounded-xl border border-gray-200 bg-gray-50/60 p-4 dark:border-dark-700 dark:bg-dark-800/40">
        <summary class="cursor-pointer text-sm font-medium text-gray-800 dark:text-gray-200">
          {{ t('asyncTasks.detail.requestSummaryTitle') }}
        </summary>
        <pre
          v-if="formattedRequestSummary"
          class="mt-3 max-h-60 overflow-auto rounded-lg bg-gray-900 p-3 font-mono text-xs text-gray-100"
        >{{ formattedRequestSummary }}</pre>
        <p v-else class="mt-2 text-xs text-gray-500 dark:text-gray-400">
          {{ t('asyncTasks.detail.noRequestSummary') }}
        </p>
      </details>
    </div>

    <template #footer>
      <div class="flex items-center justify-end gap-3">
        <button type="button" class="btn btn-secondary" @click="handleClose">
          {{ t('common.close') }}
        </button>
      </div>
    </template>
  </BaseDialog>

  <!-- Fullscreen Image Lightbox -->
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="lightboxUrl"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-black/80 p-4"
        @click.self="lightboxUrl = ''"
      >
        <button
          type="button"
          class="absolute right-4 top-4 rounded-full bg-black/60 p-2 text-white transition-colors hover:bg-black/80"
          :aria-label="t('common.close')"
          @click="lightboxUrl = ''"
        >
          <Icon name="x" size="lg" />
        </button>
        <img
          :src="lightboxUrl"
          :alt="t('asyncTasks.detail.lightboxAlt')"
          class="max-h-[90vh] max-w-[90vw] rounded-lg object-contain shadow-2xl"
        />
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { formatDateTime } from '@/utils/format'
import { sanitizeUrl } from '@/utils/url'
import type {
  AsyncMediaArtifact,
  AsyncMediaTaskItem,
  AsyncMediaTaskStatus,
  AsyncMediaType,
} from '@/api/asyncTasks'

const props = withDefaults(
  defineProps<{
    show: boolean
    task: AsyncMediaTaskItem | null
    isAdmin?: boolean
    syncing?: boolean
  }>(),
  {
    isAdmin: false,
    syncing: false,
  }
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'sync', taskId: string): void
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const lightboxUrl = ref('')

watch(
  () => props.show,
  (visible) => {
    if (!visible) {
      lightboxUrl.value = ''
    }
  }
)

const artifacts = computed<AsyncMediaArtifact[]>(() =>
  Array.isArray(props.task?.artifacts) ? props.task.artifacts : []
)

const upstreamArtifacts = computed<AsyncMediaArtifact[]>(() =>
  Array.isArray(props.task?.upstream_artifacts) ? props.task.upstream_artifacts : []
)

const normalizedProgress = computed(() => {
  const raw = Number(props.task?.progress ?? 0)
  if (!Number.isFinite(raw)) return 0
  return Math.max(0, Math.min(100, Math.round(raw)))
})

const resolvedTaskTokens = computed(() => {
  const task = props.task
  if (!task) return 0
  if (typeof task.total_tokens === 'number' && Number.isFinite(task.total_tokens) && task.total_tokens > 0) {
    return Math.round(task.total_tokens)
  }
  const summaryTokens = Number(task.request_summary?.total_tokens)
  if (Number.isFinite(summaryTokens) && summaryTokens > 0) {
    return Math.round(summaryTokens)
  }
  return 0
})

const showDurationBreakdown = computed(() => {
  const task = props.task
  if (!task) return false
  return (
    task.media_type === 'video' ||
    task.media_type === 'audio' ||
    task.billing_seconds > 0 ||
    task.actual_duration_seconds > 0 ||
    task.requested_duration_seconds > 0 ||
    task.input_video_duration_seconds > 0 ||
    resolvedTaskTokens.value > 0 ||
    task.billing_rule === 'per_token'
  )
})

const formattedRequestSummary = computed(() => {
  const summary = props.task?.request_summary
  if (!summary || Object.keys(summary).length === 0) return ''
  try {
    return JSON.stringify(summary, null, 2)
  } catch {
    return ''
  }
})

function safeUrl(url: string | undefined): string {
  if (!url) return ''
  return sanitizeUrl(url, { allowRelative: true })
}

function isVideoArtifact(art: AsyncMediaArtifact): boolean {
  const kind = (art.kind || '').toLowerCase()
  if (kind.includes('video')) return true
  if (kind.includes('image') || kind.includes('layer') || kind.includes('audio') || kind.includes('cover') || kind.includes('thumb')) {
    return false
  }
  return props.task?.media_type === 'video'
}

function isAudioArtifact(art: AsyncMediaArtifact): boolean {
  const kind = (art.kind || '').toLowerCase()
  if (kind.includes('audio')) return true
  if (kind.includes('image') || kind.includes('layer') || kind.includes('video')) return false
  return props.task?.media_type === 'audio'
}

function isImageArtifact(art: AsyncMediaArtifact): boolean {
  const kind = (art.kind || '').toLowerCase()
  if (kind.includes('image') || kind.includes('layer') || kind.includes('cover') || kind.includes('thumb')) {
    return true
  }
  if (kind.includes('video') || kind.includes('audio')) return false
  return props.task?.media_type === 'image'
}

function layerZIndex(layer: Record<string, unknown>): number | null {
  const value = layer.z_index
  return typeof value === 'number' && Number.isFinite(value) ? value : null
}

function layerBackgroundFlag(layer: Record<string, unknown>): boolean | null {
  const value = layer.background
  if (typeof value === 'boolean') return value
  if (typeof value === 'string') {
    const normalized = value.trim().toLowerCase()
    if (normalized === 'opaque' || normalized === 'true' || normalized === 'background') {
      return true
    }
    if (normalized === 'transparent' || normalized === 'false' || normalized === 'foreground') {
      return false
    }
  }
  return null
}

function resolvedArtifactLabel(art: AsyncMediaArtifact, idx: number): string {
  if (art.label && art.label.trim()) return art.label
  if (art.layer) {
    const layerLabel = art.layer.label
    if (typeof layerLabel === 'string' && layerLabel.trim()) return layerLabel
    const layerName = art.layer.name
    if (typeof layerName === 'string' && layerName.trim()) return layerName
  }
  return `#${idx + 1}`
}

function resolvedArtifactSize(art: AsyncMediaArtifact): string {
  if (art.size) return art.size
  if (art.layer && typeof art.layer.width === 'number' && typeof art.layer.height === 'number') {
    return `${art.layer.width}×${art.layer.height}`
  }
  return ''
}

function formatMoney(value: number | null | undefined): string {
  const num = Number(value ?? 0)
  if (!Number.isFinite(num)) return '0.0000'
  return num.toFixed(4)
}

function formatTokenCount(value: number): string {
  return new Intl.NumberFormat('en-US').format(value)
}

function formatSeconds(value: number | null | undefined): string {
  const num = Number(value ?? 0)
  if (!Number.isFinite(num)) return '-'
  return t('asyncTasks.table.secondsUnit', { seconds: Number(num.toFixed(2)) })
}

function formatTimeValue(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || value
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

function billingStatusBadgeClass(status: string): string {
  switch (status) {
    case 'settled':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    case 'held':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
    case 'refunded':
      return 'bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  }
}

function billingStatusLabel(status: string): string {
  if (status === 'held' || status === 'settled' || status === 'refunded' || status === 'none') {
    return t(`asyncTasks.billingStatuses.${status}`)
  }
  return status || '-'
}

function billingRuleLabel(rule: string): string {
  if (
    rule === 'output_only' ||
    rule === 'output_plus_input' ||
    rule === 'per_token' ||
    rule === 'audio_ceil_sec' ||
    rule === 'image_tier'
  ) {
    return t(`asyncTasks.billingRules.${rule}`)
  }
  return rule || '-'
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
  return mode
}

async function copyText(text: string, message: string) {
  await copyToClipboard(text, message)
}

function handleClose() {
  lightboxUrl.value = ''
  emit('close')
}
</script>

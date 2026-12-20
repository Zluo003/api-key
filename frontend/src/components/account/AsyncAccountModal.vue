<template>
  <BaseDialog
    :show="show"
    :title="isEditMode ? t('admin.accounts.asyncAccount.editTitle') : t('admin.accounts.asyncAccount.createTitle')"
    width="wide"
    @close="handleClose"
  >
    <form
      id="async-account-form"
      class="space-y-5"
      @submit.prevent="handleSubmit"
    >
      <!-- Async Media Category Selector -->
      <div>
        <label class="input-label">{{ t('admin.accounts.asyncAccount.mediaCategory') }}</label>
        <div
          v-if="!isEditMode"
          class="mt-2 grid grid-cols-1 gap-3 sm:grid-cols-3"
          data-testid="async-platform-selector"
        >
          <button
            v-for="item in asyncPlatformCards"
            :key="item.platform"
            type="button"
            :data-testid="`async-platform-option-${item.platform}`"
            :class="[
              'flex items-center gap-3 rounded-xl border-2 p-3 text-left transition-all',
              form.platform === item.platform
                ? item.activeCardClass
                : 'border-gray-200 hover:border-gray-300 dark:border-dark-600 dark:hover:border-dark-500'
            ]"
            @click="selectPlatform(item.platform)"
          >
            <div
              :class="[
                'flex h-9 w-9 shrink-0 items-center justify-center rounded-lg',
                form.platform === item.platform
                  ? item.activeIconClass
                  : 'bg-gray-100 text-gray-500 dark:bg-dark-600 dark:text-gray-400'
              ]"
            >
              <PlatformIcon :platform="item.platform" size="md" />
            </div>
            <div class="min-w-0">
              <div class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ item.label }}
              </div>
              <div class="truncate text-xs text-gray-500 dark:text-gray-400">
                {{ item.subtitle }}
              </div>
            </div>
          </button>
        </div>
        <div
          v-else
          class="mt-2 inline-flex items-center gap-2 rounded-lg border px-3 py-2 text-sm font-medium"
          :class="platformBadgeClass(form.platform)"
          data-testid="async-platform-readonly"
        >
          <PlatformIcon :platform="form.platform" size="sm" />
          <span>{{ currentPlatformLabel }}</span>
        </div>
      </div>

      <!-- Basic Credentials & Metadata -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label class="input-label">{{ t('admin.accounts.accountName') }}</label>
          <input
            v-model="form.name"
            type="text"
            required
            class="input"
            data-testid="async-account-name"
            :placeholder="t('admin.accounts.asyncAccount.namePlaceholder')"
          />
        </div>
        <div>
          <label class="input-label">{{ t('admin.accounts.baseUrl') }}</label>
          <input
            v-model="form.baseUrl"
            type="url"
            required
            class="input font-mono text-sm"
            data-testid="async-account-base-url"
            placeholder="https://api.mai-token.com"
          />
          <p class="input-hint">{{ t('admin.accounts.asyncAccount.baseUrlHint') }}</p>
        </div>
      </div>

      <div>
        <label class="input-label">{{ t('admin.accounts.apiKey') }}</label>
        <input
          v-model="form.apiKey"
          type="password"
          autocomplete="new-password"
          :required="!isEditMode"
          class="input font-mono text-sm"
          data-testid="async-account-api-key"
          :placeholder="apiKeyPlaceholder"
        />
        <p v-if="isEditMode" class="input-hint">
          {{ t('admin.accounts.asyncAccount.apiKeyEditHint') }}
        </p>
      </div>

      <div>
        <label class="input-label">{{ t('admin.accounts.notes') }}</label>
        <textarea
          v-model="form.notes"
          rows="2"
          class="input"
          data-testid="async-account-notes"
          :placeholder="t('admin.accounts.notesPlaceholder')"
        ></textarea>
      </div>

      <!-- Supported Models Quick Multi-Select -->
      <div class="rounded-xl border border-gray-200 p-4 dark:border-dark-600">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.accounts.asyncAccount.supportedModels') }}
            </h4>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('admin.accounts.asyncAccount.supportedModelsHint') }}
            </p>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="text-xs font-medium text-primary-600 hover:underline dark:text-primary-400"
              @click="selectAllPresetModels"
            >
              {{ t('common.selectAll') }}
            </button>
            <span class="text-gray-300 dark:text-dark-600">|</span>
            <button
              type="button"
              class="text-xs font-medium text-gray-500 hover:text-gray-700 hover:underline dark:text-gray-400 dark:hover:text-gray-200"
              @click="clearSelectedModels"
            >
              {{ t('common.clear') }}
            </button>
          </div>
        </div>

        <div class="mt-3 flex flex-wrap gap-2" data-testid="async-model-presets">
          <label
            v-for="model in presetModels"
            :key="model"
            :class="[
              'inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-2.5 py-1.5 font-mono text-xs font-medium transition-colors',
              selectedModels.includes(model)
                ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
            ]"
          >
            <input
              type="checkbox"
              class="h-3.5 w-3.5 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="selectedModels.includes(model)"
              :data-testid="`async-model-checkbox-${model}`"
              @change="toggleModel(model, ($event.target as HTMLInputElement).checked)"
            />
            <span>{{ model }}</span>
            <span
              v-if="getUpstreamHint(model)"
              class="text-[11px] font-normal text-gray-400 dark:text-gray-500"
              :data-testid="`async-model-upstream-hint-${model}`"
            >
              → {{ getUpstreamHint(model) }}
            </span>
          </label>
        </div>

        <!-- Extra custom models -->
        <div v-if="customSelectedModels.length > 0" class="mt-2 flex flex-wrap gap-1.5">
          <span
            v-for="model in customSelectedModels"
            :key="model"
            class="inline-flex items-center gap-1 rounded-md bg-gray-100 px-2 py-1 font-mono text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200"
          >
            <span>{{ model }}</span>
            <button
              type="button"
              class="text-gray-400 hover:text-red-500"
              @click="removeModel(model)"
            >
              <Icon name="x" size="xs" />
            </button>
          </span>
        </div>

        <div class="mt-3 flex gap-2">
          <input
            v-model="customModelDraft"
            type="text"
            class="input flex-1 font-mono text-xs"
            :placeholder="t('admin.accounts.asyncAccount.customModelPlaceholder')"
            @keydown.enter.prevent="addCustomModel"
          />
          <button
            type="button"
            class="btn btn-secondary btn-sm shrink-0"
            :disabled="!customModelDraft.trim()"
            @click="addCustomModel"
          >
            {{ t('common.add') }}
          </button>
        </div>
      </div>

      <!-- Pricing Moved to Async Group Notice -->
      <div
        class="flex items-start gap-2.5 rounded-xl border border-sky-200/80 bg-sky-50/50 px-3.5 py-3 text-xs text-sky-900 dark:border-sky-900/40 dark:bg-sky-950/20 dark:text-sky-200"
        data-testid="async-pricing-moved-hint"
      >
        <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-sky-600 dark:text-sky-400" />
        <div>
          <div class="font-medium text-sky-950 dark:text-sky-100">
            {{ t('admin.accounts.asyncAccount.pricingMovedTitle') }}
          </div>
          <p class="mt-0.5 text-sky-800/90 dark:text-sky-200/90">
            {{ t('admin.accounts.asyncAccount.pricingMovedHint') }}
          </p>
        </div>
      </div>

      <!-- Upstream Artifact Delivery Mode -->
      <div class="rounded-xl border border-gray-200 p-4 dark:border-dark-600">
        <label class="input-label">
          {{ t('admin.accounts.asyncAccount.artifactDelivery.title') }}
        </label>
        <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.accounts.asyncAccount.artifactDelivery.description') }}
        </p>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label
            :class="[
              'flex cursor-pointer items-start gap-2.5 rounded-lg border p-3 transition-colors',
              form.artifactDeliveryMode === 'follow_global'
                ? 'border-primary-500 bg-primary-50/40 dark:bg-primary-900/20'
                : 'border-gray-200 hover:border-gray-300 dark:border-dark-600'
            ]"
          >
            <input
              v-model="form.artifactDeliveryMode"
              type="radio"
              value="follow_global"
              class="mt-0.5 text-primary-600 focus:ring-primary-500"
              data-testid="delivery-mode-follow-global"
            />
            <div>
              <div class="text-sm font-medium text-gray-900 dark:text-white">
                {{ t('admin.accounts.asyncAccount.artifactDelivery.followGlobal') }}
              </div>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.accounts.asyncAccount.artifactDelivery.followGlobalHint') }}
              </p>
            </div>
          </label>
          <label
            :class="[
              'flex cursor-pointer items-start gap-2.5 rounded-lg border p-3 transition-colors',
              form.artifactDeliveryMode === 'passthrough'
                ? 'border-primary-500 bg-primary-50/40 dark:bg-primary-900/20'
                : 'border-gray-200 hover:border-gray-300 dark:border-dark-600'
            ]"
          >
            <input
              v-model="form.artifactDeliveryMode"
              type="radio"
              value="passthrough"
              class="mt-0.5 text-primary-600 focus:ring-primary-500"
              data-testid="delivery-mode-passthrough"
            />
            <div>
              <div class="text-sm font-medium text-gray-900 dark:text-white">
                {{ t('admin.accounts.asyncAccount.artifactDelivery.passthrough') }}
              </div>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.accounts.asyncAccount.artifactDelivery.passthroughHint') }}
              </p>
            </div>
          </label>
        </div>
      </div>

      <!-- Proxy, Concurrency, Priority, Multiplier -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label class="input-label">{{ t('admin.accounts.proxy') }}</label>
          <ProxySelector v-model="form.proxyId" :proxies="proxies" />
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="input-label">{{ t('admin.accounts.concurrency') }}</label>
            <input
              v-model.number="form.concurrency"
              type="number"
              min="1"
              class="input"
              data-testid="async-account-concurrency"
            />
          </div>
          <div>
            <label class="input-label">{{ t('admin.accounts.priority') }}</label>
            <input
              v-model.number="form.priority"
              type="number"
              min="1"
              class="input"
              data-testid="async-account-priority"
            />
          </div>
          <div>
            <label class="input-label">{{ t('admin.accounts.billingRateMultiplier') }}</label>
            <input
              v-model.number="form.rateMultiplier"
              type="number"
              min="0"
              step="0.01"
              class="input"
              data-testid="async-account-rate-multiplier"
            />
          </div>
        </div>
      </div>

      <!-- Group Binding (strictly same-type async groups) -->
      <GroupSelector
        v-model="form.groupIds"
        :groups="groups"
        :platform="form.platform"
      />
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="submitting"
          @click="handleClose"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="async-account-form"
          class="btn btn-primary"
          :disabled="submitting"
          data-testid="async-account-submit"
        >
          <svg
            v-if="submitting"
            class="-ml-1 mr-2 h-4 w-4 animate-spin"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
          </svg>
          {{
            submitting
              ? t('common.saving')
              : isEditMode
                ? t('common.update')
                : t('common.create')
          }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import BaseDialog from '@/components/common/BaseDialog.vue'
import GroupSelector from '@/components/common/GroupSelector.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import ProxySelector from '@/components/common/ProxySelector.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  ASYNC_MODEL_DEFAULT_UPSTREAM_MAP,
  buildModelMappingObject,
  canonicalizeAsyncModelName,
  getDefaultAsyncUpstreamModel,
  getModelsByPlatform,
  type ModelMappingEntry
} from '@/composables/useModelWhitelist'
import { isAsyncMediaPlatform } from '@/constants/platforms'
import { platformBadgeClass } from '@/utils/platformColors'
import { extractApiErrorMessage } from '@/utils/apiError'
import type {
  Account,
  AdminGroup,
  AsyncAccountConfig,
  AsyncArtifactDeliveryMode,
  AsyncMediaPlatform,
  CreateAccountRequest,
  Proxy,
  UpdateAccountRequest
} from '@/types'

const DEFAULT_ASYNC_BASE_URL = 'https://api.mai-token.com'

interface Props {
  show: boolean
  account?: Account | null
  initialPlatform?: AsyncMediaPlatform
  proxies: Proxy[]
  groups: AdminGroup[]
}

const props = withDefaults(defineProps<Props>(), {
  account: null,
  initialPlatform: 'async_video'
})

const emit = defineEmits<{
  close: []
  created: []
  updated: [account: Account]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const isEditMode = computed(() => !!props.account)
const submitting = ref(false)
const customModelDraft = ref('')
const preservedExtraMappings = ref<ModelMappingEntry[]>([])
const customUpstreamOverrides = ref<Record<string, string>>({})

const form = reactive<{
  platform: AsyncMediaPlatform
  name: string
  notes: string
  baseUrl: string
  apiKey: string
  proxyId: number | null
  concurrency: number
  priority: number
  rateMultiplier: number
  groupIds: number[]
  artifactDeliveryMode: AsyncArtifactDeliveryMode
}>({
  platform: 'async_video',
  name: '',
  notes: '',
  baseUrl: DEFAULT_ASYNC_BASE_URL,
  apiKey: '',
  proxyId: null,
  concurrency: 10,
  priority: 50,
  rateMultiplier: 1,
  groupIds: [],
  artifactDeliveryMode: 'follow_global'
})

const selectedModels = ref<string[]>([])

const asyncPlatformCards = computed(() => [
  {
    platform: 'async_video' as AsyncMediaPlatform,
    label: t('admin.accounts.platforms.async_video'),
    subtitle: t('admin.accounts.asyncAccount.videoSubtitle'),
    activeCardClass: 'border-fuchsia-500 bg-fuchsia-50 dark:bg-fuchsia-900/20',
    activeIconClass: 'bg-fuchsia-500 text-white'
  },
  {
    platform: 'async_audio' as AsyncMediaPlatform,
    label: t('admin.accounts.platforms.async_audio'),
    subtitle: t('admin.accounts.asyncAccount.audioSubtitle'),
    activeCardClass: 'border-lime-500 bg-lime-50 dark:bg-lime-900/20',
    activeIconClass: 'bg-lime-600 text-white'
  },
  {
    platform: 'async_image' as AsyncMediaPlatform,
    label: t('admin.accounts.platforms.async_image'),
    subtitle: t('admin.accounts.asyncAccount.imageSubtitle'),
    activeCardClass: 'border-yellow-500 bg-yellow-50 dark:bg-yellow-900/20',
    activeIconClass: 'bg-yellow-500 text-white'
  }
])

const currentPlatformLabel = computed(() => t(`admin.accounts.platforms.${form.platform}`))

const presetModels = computed(() => getModelsByPlatform(form.platform))

const customSelectedModels = computed(() => {
  const presetSet = new Set(presetModels.value)
  return selectedModels.value.filter((model) => !presetSet.has(model))
})

const apiKeyPlaceholder = computed(() => {
  if (!isEditMode.value) {
    return t('admin.accounts.asyncAccount.apiKeyPlaceholder')
  }
  const hasKey =
    props.account?.credentials_status?.has_api_key ?? Boolean(props.account?.credentials?.api_key)
  return hasKey
    ? t('admin.accounts.asyncAccount.apiKeyConfiguredPlaceholder')
    : t('admin.accounts.asyncAccount.apiKeyPlaceholder')
})

function normalizeNonNegativeNumber(value: unknown, fallback = 0): number {
  const num = Number(value)
  return Number.isFinite(num) && num >= 0 ? num : fallback
}

function selectPlatform(platform: AsyncMediaPlatform): void {
  if (isEditMode.value || form.platform === platform) return
  form.platform = platform
  selectedModels.value = [...getModelsByPlatform(platform)]
  form.groupIds = form.groupIds.filter((id) => {
    const group = props.groups.find((g) => g.id === id)
    return group?.platform === platform
  })
}

function selectAllPresetModels(): void {
  const next = new Set(selectedModels.value)
  for (const model of presetModels.value) {
    next.add(model)
  }
  selectedModels.value = Array.from(next)
}

function clearSelectedModels(): void {
  selectedModels.value = []
}

function toggleModel(model: string, checked: boolean): void {
  if (checked) {
    if (!selectedModels.value.includes(model)) {
      selectedModels.value = [...selectedModels.value, model]
    }
  } else {
    selectedModels.value = selectedModels.value.filter((item) => item !== model)
  }
}

function removeModel(model: string): void {
  selectedModels.value = selectedModels.value.filter((item) => item !== model)
}

function getUpstreamHint(model: string): string | null {
  const upstream = customUpstreamOverrides.value[model] ?? getDefaultAsyncUpstreamModel(model)
  return upstream && upstream !== model ? upstream : null
}

function addCustomModel(): void {
  const trimmed = customModelDraft.value.trim()
  if (!trimmed) return
  const canonical = canonicalizeAsyncModelName(trimmed)
  if (canonical && !selectedModels.value.includes(canonical)) {
    selectedModels.value = [...selectedModels.value, canonical]
  }
  customModelDraft.value = ''
}

function resetCreateForm(platform: AsyncMediaPlatform): void {
  form.platform = platform
  form.name = ''
  form.notes = ''
  form.baseUrl = DEFAULT_ASYNC_BASE_URL
  form.apiKey = ''
  form.proxyId = null
  form.concurrency = 10
  form.priority = 50
  form.rateMultiplier = 1
  form.groupIds = []
  form.artifactDeliveryMode = 'follow_global'
  selectedModels.value = [...getModelsByPlatform(platform)]
  preservedExtraMappings.value = []
  customUpstreamOverrides.value = {}
  customModelDraft.value = ''
}

function hydrateFromAccount(account: Account): void {
  const platform: AsyncMediaPlatform = isAsyncMediaPlatform(account.platform)
    ? account.platform
    : props.initialPlatform
  resetCreateForm(platform)

  form.name = account.name || ''
  form.notes = account.notes || ''
  const credentials = (account.credentials || {}) as Record<string, unknown>
  form.baseUrl = typeof credentials.base_url === 'string' && credentials.base_url.trim()
    ? credentials.base_url.trim()
    : DEFAULT_ASYNC_BASE_URL
  form.apiKey = ''
  form.proxyId = account.proxy_id ?? null
  form.concurrency = account.concurrency || 10
  form.priority = account.priority || 50
  form.rateMultiplier = account.rate_multiplier ?? 1
  form.groupIds = account.group_ids
    ? [...account.group_ids]
    : (account.groups?.map((g) => g.id) ?? [])

  const rawMapping = credentials.model_mapping as Record<string, unknown> | undefined
  const selectedSet = new Set<string>()
  const extraMappings: ModelMappingEntry[] = []
  const upstreamOverrides: Record<string, string> = {}
  const presetSet = new Set(getModelsByPlatform(platform))

  if (rawMapping && typeof rawMapping === 'object') {
    for (const [rawFrom, rawTo] of Object.entries(rawMapping)) {
      if (typeof rawTo !== 'string') continue
      const from = rawFrom.trim()
      const to = rawTo.trim()
      if (!from || !to) continue

      const canonicalFrom = canonicalizeAsyncModelName(from)
      const defaultUpstream = ASYNC_MODEL_DEFAULT_UPSTREAM_MAP[canonicalFrom]

      if (defaultUpstream && presetSet.has(canonicalFrom)) {
        selectedSet.add(canonicalFrom)
        if (to !== defaultUpstream && to !== canonicalFrom) {
          upstreamOverrides[canonicalFrom] = to
        }
        continue
      }

      if (from === to) {
        selectedSet.add(canonicalFrom)
        continue
      }

      extraMappings.push({ from, to })
    }
  }

  selectedModels.value = Array.from(selectedSet)
  preservedExtraMappings.value = extraMappings
  customUpstreamOverrides.value = upstreamOverrides

  const asyncConfig = (account.extra?.async_config ?? {}) as Partial<AsyncAccountConfig>
  form.artifactDeliveryMode = asyncConfig.artifact_delivery_mode === 'passthrough'
    ? 'passthrough'
    : 'follow_global'
}

watch(
  () => [props.show, props.account, props.initialPlatform] as const,
  ([isOpen, account, initialPlatform]) => {
    if (!isOpen) return
    if (account) {
      hydrateFromAccount(account)
    } else {
      resetCreateForm(initialPlatform)
    }
  },
  { immediate: true }
)

function buildAsyncConfig(): AsyncAccountConfig {
  return {
    artifact_delivery_mode: form.artifactDeliveryMode
  }
}

function buildCredentials(existingCredentials?: Record<string, unknown>): Record<string, unknown> {
  const credentials: Record<string, unknown> = existingCredentials ? { ...existingCredentials } : {}
  credentials.base_url = form.baseUrl.trim() || DEFAULT_ASYNC_BASE_URL

  const trimmedKey = form.apiKey.trim()
  if (trimmedKey) {
    credentials.api_key = trimmedKey
  } else if (isEditMode.value && !credentials.api_key) {
    delete credentials.api_key
  }

  const selectedEntries: ModelMappingEntry[] = []
  for (const rawModel of selectedModels.value) {
    const canonical = canonicalizeAsyncModelName(rawModel)
    if (!canonical || canonical.includes('*')) continue
    const upstream =
      customUpstreamOverrides.value[canonical] ?? getDefaultAsyncUpstreamModel(canonical)
    selectedEntries.push({ from: canonical, to: upstream || canonical })
  }

  const combinedEntries: ModelMappingEntry[] = [
    ...selectedEntries,
    ...preservedExtraMappings.value
  ]
  const mapping = buildModelMappingObject('mapping', [], combinedEntries)
  if (mapping) {
    credentials.model_mapping = mapping
  } else {
    delete credentials.model_mapping
  }

  return credentials
}

function validateForm(): string | null {
  if (!form.name.trim()) {
    return t('admin.accounts.asyncAccount.validation.nameRequired')
  }
  const baseUrl = form.baseUrl.trim()
  if (!baseUrl) {
    return t('admin.accounts.asyncAccount.validation.baseUrlRequired')
  }
  try {
    const parsed = new URL(baseUrl)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return t('admin.accounts.asyncAccount.validation.baseUrlInvalid')
    }
  } catch {
    return t('admin.accounts.asyncAccount.validation.baseUrlInvalid')
  }
  const hasExistingApiKey = isEditMode.value && (
    props.account?.credentials_status?.has_api_key ?? Boolean(props.account?.credentials?.api_key)
  )
  if (!form.apiKey.trim() && !hasExistingApiKey) {
    return t('admin.accounts.asyncAccount.validation.apiKeyRequired')
  }

  return null
}

async function handleSubmit(): Promise<void> {
  const validationError = validateForm()
  if (validationError) {
    appStore.showError(validationError)
    return
  }

  submitting.value = true
  try {
    const asyncConfig = buildAsyncConfig()
    if (isEditMode.value && props.account) {
      const nextExtra: Record<string, unknown> = {
        ...(props.account.extra || {}),
        async_config: asyncConfig
      }
      const payload: UpdateAccountRequest = {
        name: form.name.trim(),
        notes: form.notes.trim() || null,
        credentials: buildCredentials(props.account.credentials),
        extra: nextExtra,
        proxy_id: form.proxyId,
        concurrency: Math.max(1, Math.floor(Number(form.concurrency) || 1)),
        priority: Math.max(1, Math.floor(Number(form.priority) || 1)),
        rate_multiplier: normalizeNonNegativeNumber(form.rateMultiplier, 1),
        group_ids: [...form.groupIds]
      }
      const updated = await adminAPI.accounts.update(props.account.id, payload)
      appStore.showSuccess(t('admin.accounts.accountUpdated'))
      emit('updated', updated)
      emit('close')
    } else {
      const payload: CreateAccountRequest = {
        name: form.name.trim(),
        notes: form.notes.trim() || null,
        platform: form.platform,
        type: 'apikey',
        credentials: buildCredentials(),
        extra: {
          async_config: asyncConfig
        },
        proxy_id: form.proxyId,
        concurrency: Math.max(1, Math.floor(Number(form.concurrency) || 1)),
        priority: Math.max(1, Math.floor(Number(form.priority) || 1)),
        rate_multiplier: normalizeNonNegativeNumber(form.rateMultiplier, 1),
        group_ids: [...form.groupIds]
      }
      await adminAPI.accounts.create(payload)
      appStore.showSuccess(t('admin.accounts.accountCreated'))
      emit('created')
      emit('close')
    }
  } catch (error: unknown) {
    appStore.showError(
      extractApiErrorMessage(
        error,
        isEditMode.value ? t('admin.accounts.failedToUpdate') : t('admin.accounts.failedToCreate')
      )
    )
  } finally {
    submitting.value = false
  }
}

function handleClose(): void {
  if (submitting.value) return
  emit('close')
}
</script>

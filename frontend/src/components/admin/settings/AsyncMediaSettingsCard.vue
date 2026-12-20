<template>
  <div class="card" data-testid="async-media-settings-card">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
        {{ t('admin.settings.asyncMedia.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('admin.settings.asyncMedia.description') }}
      </p>
    </div>

    <div class="space-y-6 p-6">
      <!-- Loading -->
      <div v-if="loading" class="flex items-center gap-2 text-sm text-gray-500 dark:text-gray-400">
        <div class="h-4 w-4 animate-spin rounded-full border-b-2 border-primary-600"></div>
        <span>{{ t('common.loading') }}</span>
      </div>

      <template v-else>
        <!-- Persistent Encryption Key Warning -->
        <div
          v-if="!meta.encryption_key_configured"
          data-testid="async-media-encryption-warning"
          class="rounded-lg border border-amber-200 bg-amber-50 p-3.5 text-xs text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-200"
        >
          <div class="flex items-start gap-2">
            <Icon name="exclamationTriangle" size="sm" class="mt-0.5 shrink-0 text-amber-500" />
            <span>{{ t('admin.settings.asyncMedia.encryptionKeyWarning') }}</span>
          </div>
        </div>

        <!-- Section 1: Global Artifact Delivery Mode -->
        <div class="space-y-3">
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.settings.asyncMedia.deliverySectionTitle') }}
            </h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('admin.settings.asyncMedia.deliverySectionDesc') }}
            </p>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
            <label
              v-for="option in deliveryModeOptions"
              :key="option.value"
              :data-testid="`delivery-mode-${option.value}`"
              :class="[
                'flex cursor-pointer flex-col gap-1 rounded-xl border p-3.5 transition-colors',
                form.global_artifact_delivery_mode === option.value
                  ? 'border-primary-500 bg-primary-50/70 dark:bg-primary-900/20'
                  : 'border-gray-200 hover:border-gray-300 dark:border-dark-600 dark:hover:border-dark-500'
              ]"
            >
              <div class="flex items-center gap-2">
                <input
                  v-model="form.global_artifact_delivery_mode"
                  type="radio"
                  :value="option.value"
                  class="text-primary-600 focus:ring-primary-500"
                />
                <span class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ option.label }}
                </span>
              </div>
              <p class="pl-6 text-xs leading-relaxed text-gray-500 dark:text-gray-400">
                {{ option.desc }}
              </p>
            </label>
          </div>
        </div>

        <!-- Section 2: Aliyun OSS Zero-Leak Direct Upload & Storage -->
        <div class="space-y-4 border-t border-gray-100 pt-5 dark:border-dark-700">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('admin.settings.asyncMedia.ossSectionTitle') }}
              </h3>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.ossEnabledHint') }}
              </p>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.settings.asyncMedia.ossEnabled') }}
              </span>
              <Toggle v-model="form.oss_enabled" data-testid="async-media-oss-enabled-toggle" />
            </div>
          </div>

          <!-- Zero-Leak Security Recommendation Banner -->
          <div class="rounded-xl border border-blue-200 bg-blue-50/70 p-3.5 text-xs dark:border-blue-800/60 dark:bg-blue-900/20">
            <div class="flex items-start gap-2.5">
              <Icon name="shield" size="sm" class="mt-0.5 shrink-0 text-blue-600 dark:text-blue-400" />
              <div class="space-y-0.5">
                <div class="font-semibold text-blue-900 dark:text-blue-200">
                  {{ t('admin.settings.asyncMedia.securityBannerTitle') }}
                </div>
                <p class="leading-relaxed text-blue-800/90 dark:text-blue-300/90">
                  {{ t('admin.settings.asyncMedia.securityBannerDesc') }}
                </p>
              </div>
            </div>
          </div>

          <!-- Enforce STS Toggle -->
          <div class="flex items-center justify-between rounded-lg border border-gray-200 bg-gray-50/60 px-4 py-3 dark:border-dark-700 dark:bg-dark-800/50">
            <div class="pr-4">
              <div class="text-sm font-medium text-gray-900 dark:text-white">
                {{ t('admin.settings.asyncMedia.requireSts') }}
              </div>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.requireStsHint') }}
              </p>
            </div>
            <Toggle v-model="form.oss_require_sts" data-testid="async-media-require-sts-toggle" />
          </div>

          <!-- OSS Credentials & Endpoints Grid -->
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <!-- Region -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.region') }}</label>
              <input
                v-model="form.oss_region"
                type="text"
                class="input font-mono text-sm"
                data-testid="async-media-region"
                :placeholder="t('admin.settings.asyncMedia.regionPlaceholder')"
              />
            </div>

            <!-- Endpoint (Encrypted / Masked) -->
            <div>
              <div class="mb-1 flex items-center justify-between gap-2">
                <label class="input-label mb-0">{{ t('admin.settings.asyncMedia.endpoint') }}</label>
                <span :class="statusBadgeClass(meta.oss_endpoint_configured)">
                  {{
                    meta.oss_endpoint_configured
                      ? t('admin.settings.asyncMedia.configuredBadge')
                      : t('admin.settings.asyncMedia.unconfiguredBadge')
                  }}
                </span>
              </div>
              <input
                v-model="form.oss_endpoint"
                type="password"
                autocomplete="new-password"
                class="input font-mono text-sm"
                data-testid="async-media-endpoint"
                :placeholder="
                  meta.oss_endpoint_configured
                    ? t('admin.settings.asyncMedia.secretPlaceholderConfigured')
                    : t('admin.settings.asyncMedia.endpointPlaceholder')
                "
              />
              <p v-if="meta.oss_endpoint_configured && meta.oss_endpoint_masked" class="mt-1 font-mono text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.endpointMaskedHint', { masked: meta.oss_endpoint_masked }) }}
              </p>
            </div>

            <!-- Bucket (Encrypted / Masked) -->
            <div>
              <div class="mb-1 flex items-center justify-between gap-2">
                <label class="input-label mb-0">{{ t('admin.settings.asyncMedia.bucket') }}</label>
                <span :class="statusBadgeClass(meta.oss_bucket_configured)">
                  {{
                    meta.oss_bucket_configured
                      ? t('admin.settings.asyncMedia.configuredBadge')
                      : t('admin.settings.asyncMedia.unconfiguredBadge')
                  }}
                </span>
              </div>
              <input
                v-model="form.oss_bucket"
                type="password"
                autocomplete="new-password"
                class="input font-mono text-sm"
                data-testid="async-media-bucket"
                :placeholder="
                  meta.oss_bucket_configured
                    ? t('admin.settings.asyncMedia.secretPlaceholderConfigured')
                    : t('admin.settings.asyncMedia.bucketPlaceholder')
                "
              />
              <p v-if="meta.oss_bucket_configured && meta.oss_bucket_masked" class="mt-1 font-mono text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.bucketMaskedHint', { masked: meta.oss_bucket_masked }) }}
              </p>
            </div>

            <!-- AccessKey ID (Encrypted) -->
            <div>
              <div class="mb-1 flex items-center justify-between gap-2">
                <label class="input-label mb-0">{{ t('admin.settings.asyncMedia.accessKeyId') }}</label>
                <span :class="statusBadgeClass(meta.oss_access_key_id_configured)">
                  {{
                    meta.oss_access_key_id_configured
                      ? t('admin.settings.asyncMedia.configuredBadge')
                      : t('admin.settings.asyncMedia.unconfiguredBadge')
                  }}
                </span>
              </div>
              <input
                v-model="form.oss_access_key_id"
                type="password"
                autocomplete="new-password"
                class="input font-mono text-sm"
                data-testid="async-media-ak"
                :placeholder="
                  meta.oss_access_key_id_configured
                    ? t('admin.settings.asyncMedia.secretPlaceholderConfigured')
                    : t('admin.settings.asyncMedia.secretPlaceholderUnconfigured')
                "
              />
            </div>

            <!-- AccessKey Secret (Encrypted) -->
            <div>
              <div class="mb-1 flex items-center justify-between gap-2">
                <label class="input-label mb-0">{{ t('admin.settings.asyncMedia.accessKeySecret') }}</label>
                <span :class="statusBadgeClass(meta.oss_access_key_secret_configured)">
                  {{
                    meta.oss_access_key_secret_configured
                      ? t('admin.settings.asyncMedia.configuredBadge')
                      : t('admin.settings.asyncMedia.unconfiguredBadge')
                  }}
                </span>
              </div>
              <input
                v-model="form.oss_access_key_secret"
                type="password"
                autocomplete="new-password"
                class="input font-mono text-sm"
                data-testid="async-media-sk"
                :placeholder="
                  meta.oss_access_key_secret_configured
                    ? t('admin.settings.asyncMedia.secretPlaceholderConfigured')
                    : t('admin.settings.asyncMedia.secretPlaceholderUnconfigured')
                "
              />
            </div>

            <!-- STS RoleARN (Encrypted + Optional Clear) -->
            <div>
              <div class="mb-1 flex items-center justify-between gap-2">
                <label class="input-label mb-0">{{ t('admin.settings.asyncMedia.stsRoleArn') }}</label>
                <span :class="statusBadgeClass(meta.oss_sts_role_arn_configured)">
                  {{
                    meta.oss_sts_role_arn_configured
                      ? t('admin.settings.asyncMedia.configuredBadge')
                      : t('admin.settings.asyncMedia.unconfiguredBadge')
                  }}
                </span>
              </div>
              <input
                v-model="form.oss_sts_role_arn"
                type="password"
                autocomplete="new-password"
                class="input font-mono text-sm"
                data-testid="async-media-sts-role-arn"
                :disabled="form.clear_oss_sts_role_arn"
                :placeholder="
                  meta.oss_sts_role_arn_configured
                    ? t('admin.settings.asyncMedia.secretPlaceholderConfigured')
                    : t('admin.settings.asyncMedia.stsRoleArnPlaceholder')
                "
              />
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.stsRoleArnHint') }}
              </p>
              <label
                v-if="meta.oss_sts_role_arn_configured"
                class="mt-1.5 inline-flex items-center gap-1.5 text-xs text-red-600 dark:text-red-400"
              >
                <input
                  v-model="form.clear_oss_sts_role_arn"
                  type="checkbox"
                  data-testid="async-media-clear-sts-checkbox"
                  class="rounded border-gray-300 text-red-600 focus:ring-red-500"
                />
                <span>{{ t('admin.settings.asyncMedia.clearStsRoleArn') }}</span>
              </label>
            </div>

            <!-- STS Endpoint -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.stsEndpoint') }}</label>
              <input
                v-model="form.oss_sts_endpoint"
                type="text"
                class="input font-mono text-sm"
                :placeholder="t('admin.settings.asyncMedia.stsEndpointPlaceholder')"
              />
            </div>

            <!-- Custom Domain (CNAME) -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.customDomain') }}</label>
              <input
                v-model="form.oss_custom_domain"
                type="url"
                class="input font-mono text-sm"
                data-testid="async-media-custom-domain"
                :placeholder="t('admin.settings.asyncMedia.customDomainPlaceholder')"
              />
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.customDomainHint') }}
              </p>
            </div>

            <!-- Public Base URL -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.publicBaseUrl') }}</label>
              <input
                v-model="form.oss_public_base_url"
                type="url"
                class="input font-mono text-sm"
                :placeholder="t('admin.settings.asyncMedia.publicBaseUrlPlaceholder')"
              />
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.publicBaseUrlHint') }}
              </p>
            </div>

            <!-- Upload Prefix -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.uploadPrefix') }}</label>
              <input
                v-model="form.oss_upload_prefix"
                type="text"
                class="input font-mono text-sm"
                :placeholder="t('admin.settings.asyncMedia.uploadPrefixPlaceholder')"
              />
            </div>

            <!-- Artifact Prefix -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.artifactPrefix') }}</label>
              <input
                v-model="form.oss_artifact_prefix"
                type="text"
                class="input font-mono text-sm"
                :placeholder="t('admin.settings.asyncMedia.artifactPrefixPlaceholder')"
              />
            </div>

            <!-- Presign Expiry -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.presignExpirySeconds') }}</label>
              <input
                v-model.number="form.oss_presign_expiry_seconds"
                type="number"
                min="60"
                max="1800"
                step="1"
                class="input font-mono text-sm"
                data-testid="async-media-presign-expiry"
              />
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.presignExpiryHint') }}
              </p>
            </div>

            <!-- Max Upload Size (MB, Hard Capped at 50 MB) -->
            <div>
              <label class="input-label">{{ t('admin.settings.asyncMedia.maxUploadMb') }}</label>
              <input
                v-model.number="maxUploadMb"
                type="number"
                min="1"
                max="50"
                step="1"
                class="input font-mono text-sm"
                data-testid="async-media-max-upload-mb"
              />
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.settings.asyncMedia.maxUploadMbHint') }}
              </p>
            </div>
          </div>

          <!-- Test Result Alert -->
          <div
            v-if="testResult"
            data-testid="async-media-test-result"
            :class="[
              'rounded-lg border px-3.5 py-2.5 text-xs',
              testResult.ok
                ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/60 dark:bg-emerald-900/20 dark:text-emerald-200'
                : 'border-red-200 bg-red-50 text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300'
            ]"
          >
            <div class="flex flex-wrap items-center gap-2 font-medium">
              <Icon :name="testResult.ok ? 'checkCircle' : 'exclamationCircle'" size="sm" />
              <span>{{ testResult.message || (testResult.ok ? t('admin.settings.asyncMedia.testSuccess') : t('admin.settings.asyncMedia.testFailed')) }}</span>
              <span
                v-if="testResult.ok"
                class="rounded-full px-2 py-0.5 text-[11px]"
                :class="
                  testResult.sts_verified
                    ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-200'
                    : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
                "
              >
                {{
                  testResult.sts_verified
                    ? t('admin.settings.asyncMedia.testStsVerified')
                    : t('admin.settings.asyncMedia.testStsNotUsed')
                }}
              </span>
            </div>
          </div>

          <!-- Card Footer Buttons -->
          <div class="flex flex-wrap items-center justify-end gap-2 border-t border-gray-100 pt-4 dark:border-dark-700">
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              data-testid="async-media-test-btn"
              :disabled="testing || saving"
              @click="handleTestOSS"
            >
              <Icon v-if="testing" name="refresh" size="sm" class="mr-1.5 animate-spin" />
              {{ testing ? t('admin.settings.asyncMedia.testingOss') : t('admin.settings.asyncMedia.testOss') }}
            </button>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              data-testid="async-media-save-btn"
              :disabled="saving || testing"
              @click="handleSave"
            >
              <Icon v-if="saving" name="refresh" size="sm" class="mr-1.5 animate-spin" />
              {{ saving ? t('admin.settings.asyncMedia.saving') : t('admin.settings.asyncMedia.save') }}
            </button>
          </div>
        </div>
      </template>
    </div>

    <TotpStepUpDialog :controller="stepUp" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useAppStore } from '@/stores'
import {
  useStepUp,
  isStepUpBlocked,
  isStepUpCancelled,
  stepUpBlockReason,
} from '@/composables/useStepUp'
import { extractApiErrorMessage } from '@/utils/apiError'
import { ASYNC_MEDIA_MAX_UPLOAD_BYTES } from '@/api/asyncTasks'
import {
  getAsyncMediaSettings,
  updateAsyncMediaSettings,
  testAsyncMediaOSS,
  type AsyncMediaSettingsDTO,
  type GlobalArtifactDeliveryMode,
  type TestAsyncMediaOSSResponse,
  type UpdateAsyncMediaSettingsPayload,
} from '@/api/admin/asyncTasks'

const MAX_UPLOAD_MB = 50
const BYTES_PER_MB = 1024 * 1024

const { t } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()

const loading = ref(true)
const saving = ref(false)
const testing = ref(false)
const testResult = ref<TestAsyncMediaOSSResponse | null>(null)
const maxUploadMb = ref(MAX_UPLOAD_MB)

const meta = reactive({
  oss_endpoint_masked: '',
  oss_endpoint_configured: false,
  oss_bucket_masked: '',
  oss_bucket_configured: false,
  oss_access_key_id_configured: false,
  oss_access_key_secret_configured: false,
  oss_sts_role_arn_configured: false,
  encryption_key_configured: true,
})

const form = reactive({
  global_artifact_delivery_mode: 'passthrough' as GlobalArtifactDeliveryMode,
  oss_enabled: false,
  oss_region: '',
  oss_endpoint: '',
  oss_bucket: '',
  oss_access_key_id: '',
  oss_access_key_secret: '',
  oss_sts_role_arn: '',
  clear_oss_sts_role_arn: false,
  oss_sts_endpoint: '',
  oss_custom_domain: '',
  oss_public_base_url: '',
  oss_upload_prefix: 'async-inputs',
  oss_artifact_prefix: 'async-artifacts',
  oss_presign_expiry_seconds: 600,
  oss_require_sts: false,
})

const deliveryModeOptions = computed<
  Array<{ value: GlobalArtifactDeliveryMode; label: string; desc: string }>
>(() => [
  {
    value: 'passthrough',
    label: t('admin.settings.asyncMedia.deliveryModes.passthrough'),
    desc: t('admin.settings.asyncMedia.deliveryModes.passthroughDesc'),
  },
  {
    value: 'oss_mirror',
    label: t('admin.settings.asyncMedia.deliveryModes.oss_mirror'),
    desc: t('admin.settings.asyncMedia.deliveryModes.oss_mirrorDesc'),
  },
  {
    value: 'proxy',
    label: t('admin.settings.asyncMedia.deliveryModes.proxy'),
    desc: t('admin.settings.asyncMedia.deliveryModes.proxyDesc'),
  },
])

function statusBadgeClass(configured: boolean): string {
  return configured
    ? 'rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    : 'rounded-full bg-gray-100 px-2 py-0.5 text-[10px] font-medium text-gray-500 dark:bg-dark-700 dark:text-gray-400'
}

function applyDTO(dto: AsyncMediaSettingsDTO) {
  form.global_artifact_delivery_mode = dto.global_artifact_delivery_mode || 'passthrough'
  form.oss_enabled = Boolean(dto.oss_enabled)
  form.oss_region = dto.oss_region || ''
  form.oss_sts_endpoint = dto.oss_sts_endpoint || ''
  form.oss_custom_domain = dto.oss_custom_domain || ''
  form.oss_public_base_url = dto.oss_public_base_url || ''
  form.oss_upload_prefix = dto.oss_upload_prefix || 'async-inputs'
  form.oss_artifact_prefix = dto.oss_artifact_prefix || 'async-artifacts'
  form.oss_presign_expiry_seconds = dto.oss_presign_expiry_seconds || 600
  form.oss_require_sts = Boolean(dto.oss_require_sts)

  // Always keep secret inputs blank after load/save so empty preserves stored ciphertext.
  form.oss_endpoint = ''
  form.oss_bucket = ''
  form.oss_access_key_id = ''
  form.oss_access_key_secret = ''
  form.oss_sts_role_arn = ''
  form.clear_oss_sts_role_arn = false

  const rawBytes = Number(dto.oss_max_upload_bytes || ASYNC_MEDIA_MAX_UPLOAD_BYTES)
  const clampedBytes = Math.min(ASYNC_MEDIA_MAX_UPLOAD_BYTES, Math.max(BYTES_PER_MB, rawBytes))
  maxUploadMb.value = Math.max(1, Math.min(MAX_UPLOAD_MB, Math.round(clampedBytes / BYTES_PER_MB)))

  meta.oss_endpoint_masked = dto.oss_endpoint_masked || ''
  meta.oss_endpoint_configured = Boolean(dto.oss_endpoint_configured)
  meta.oss_bucket_masked = dto.oss_bucket_masked || ''
  meta.oss_bucket_configured = Boolean(dto.oss_bucket_configured)
  meta.oss_access_key_id_configured = Boolean(dto.oss_access_key_id_configured)
  meta.oss_access_key_secret_configured = Boolean(dto.oss_access_key_secret_configured)
  meta.oss_sts_role_arn_configured = Boolean(dto.oss_sts_role_arn_configured)
  meta.encryption_key_configured = dto.encryption_key_configured !== false
}

function validateForm(): string | null {
  const mb = Number(maxUploadMb.value)
  if (!Number.isFinite(mb) || mb < 1 || mb > MAX_UPLOAD_MB) {
    return t('admin.settings.asyncMedia.maxUploadRangeError')
  }
  const expiry = Number(form.oss_presign_expiry_seconds)
  if (!Number.isFinite(expiry) || expiry < 60 || expiry > 1800) {
    return t('admin.settings.asyncMedia.presignExpiryRangeError')
  }
  return null
}

function buildPayload(): UpdateAsyncMediaSettingsPayload {
  const maxBytes = Math.min(
    ASYNC_MEDIA_MAX_UPLOAD_BYTES,
    Math.max(BYTES_PER_MB, Math.round(Number(maxUploadMb.value) * BYTES_PER_MB))
  )
  return {
    global_artifact_delivery_mode: form.global_artifact_delivery_mode,
    oss_enabled: form.oss_enabled,
    oss_region: form.oss_region.trim(),
    oss_endpoint: form.oss_endpoint.trim(),
    oss_bucket: form.oss_bucket.trim(),
    oss_access_key_id: form.oss_access_key_id.trim(),
    oss_access_key_secret: form.oss_access_key_secret.trim(),
    oss_sts_role_arn: form.clear_oss_sts_role_arn ? '' : form.oss_sts_role_arn.trim(),
    clear_oss_sts_role_arn: form.clear_oss_sts_role_arn,
    oss_sts_endpoint: form.oss_sts_endpoint.trim(),
    oss_custom_domain: form.oss_custom_domain.trim(),
    oss_public_base_url: form.oss_public_base_url.trim(),
    oss_upload_prefix: form.oss_upload_prefix.trim() || 'async-inputs',
    oss_artifact_prefix: form.oss_artifact_prefix.trim() || 'async-artifacts',
    oss_presign_expiry_seconds: Math.round(Number(form.oss_presign_expiry_seconds)),
    oss_max_upload_bytes: maxBytes,
    oss_require_sts: form.oss_require_sts,
  }
}

async function loadSettings() {
  loading.value = true
  try {
    const dto = await getAsyncMediaSettings()
    applyDTO(dto)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('admin.settings.asyncMedia.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  const validationError = validateForm()
  if (validationError) {
    appStore.showError(validationError)
    return
  }

  saving.value = true
  try {
    const updated = await stepUp.run(() => updateAsyncMediaSettings(buildPayload()))
    applyDTO(updated)
    appStore.showSuccess(t('admin.settings.asyncMedia.saved'))
  } catch (err: unknown) {
    if (isStepUpCancelled(err)) {
      return
    }
    if (isStepUpBlocked(err)) {
      appStore.showError(
        stepUpBlockReason(err) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
          ? t('stepUp.adminApiKeyForbidden')
          : t('stepUp.notEnabled')
      )
      return
    }
    appStore.showError(extractApiErrorMessage(err, t('admin.settings.asyncMedia.saveFailed')))
  } finally {
    saving.value = false
  }
}

async function handleTestOSS() {
  const validationError = validateForm()
  if (validationError) {
    appStore.showError(validationError)
    return
  }

  testing.value = true
  testResult.value = null
  try {
    const result = await testAsyncMediaOSS(buildPayload())
    testResult.value = result
    if (result.ok) {
      appStore.showSuccess(result.message || t('admin.settings.asyncMedia.testSuccess'))
    } else {
      appStore.showError(result.message || t('admin.settings.asyncMedia.testFailed'))
    }
  } catch (err: unknown) {
    const message = extractApiErrorMessage(err, t('admin.settings.asyncMedia.testFailed'))
    testResult.value = { ok: false, sts_verified: false, message }
    appStore.showError(message)
  } finally {
    testing.value = false
  }
}

onMounted(() => {
  void loadSettings()
})
</script>

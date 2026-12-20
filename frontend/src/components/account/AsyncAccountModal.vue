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

      <!-- Upstream Adapter Selector (async_video & async_image) -->
      <div
        v-if="showUpstreamAdapterSelector"
        class="rounded-xl border border-gray-200 p-4 dark:border-dark-600"
        :data-testid="upstreamAdapterContainerTestId"
      >
        <label class="input-label">
          {{ t('admin.accounts.asyncAccount.upstreamAdapter.title') }}
        </label>
        <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">
          {{ upstreamAdapterDescription }}
        </p>
        <div
          :class="[
            'grid grid-cols-1 gap-3',
            activeAdapterOptions.length === 3 ? 'sm:grid-cols-3' : 'sm:grid-cols-2'
          ]"
        >
          <button
            v-for="option in activeAdapterOptions"
            :key="option.value"
            type="button"
            :data-testid="`${upstreamAdapterContainerTestId}-${option.value}`"
            :aria-pressed="form.upstreamAdapter === option.value"
            :class="[
              'flex items-start gap-2.5 rounded-xl border-2 p-3 text-left transition-all',
              form.upstreamAdapter === option.value
                ? option.activeCardClass
                : 'border-gray-200 hover:border-gray-300 dark:border-dark-600 dark:hover:border-dark-500'
            ]"
            @click="selectUpstreamAdapter(option.value)"
          >
            <span
              :class="[
                'mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-full border-2',
                form.upstreamAdapter === option.value
                  ? option.activeDotBorderClass
                  : 'border-gray-300 dark:border-dark-500'
              ]"
            >
              <span
                v-if="form.upstreamAdapter === option.value"
                :class="['h-2 w-2 rounded-full', option.activeDotBgClass]"
              />
            </span>
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="break-words text-sm font-semibold text-gray-900 dark:text-white">
                  {{ option.title }}
                </span>
                <span
                  class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] font-medium text-gray-600 dark:bg-dark-700 dark:text-gray-300"
                >
                  {{ option.value }}
                </span>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ option.description }}
              </p>
            </div>
          </button>
        </div>

        <!-- NewToken Token Billing Reminder (async_video) -->
        <div
          v-if="form.platform === 'async_video' && form.upstreamAdapter === 'newtoken'"
          class="mt-3 flex items-start gap-2 rounded-lg border border-indigo-200/80 bg-indigo-50/70 px-3 py-2 text-xs text-indigo-900 dark:border-indigo-900/40 dark:bg-indigo-950/30 dark:text-indigo-200"
          data-testid="async-newtoken-token-billing-hint"
        >
          <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-indigo-600 dark:text-indigo-400" />
          <span>{{ t('admin.accounts.asyncAccount.upstreamAdapter.newtokenTokenBillingHint') }}</span>
        </div>

        <!-- Oairegbox Muse Video 2.0 Reminder (async_video) -->
        <div
          v-if="form.platform === 'async_video' && form.upstreamAdapter === 'oairegbox'"
          class="mt-3 flex items-start gap-2 rounded-lg border border-emerald-200/80 bg-emerald-50/70 px-3 py-2 text-xs text-emerald-900 dark:border-emerald-900/40 dark:bg-emerald-950/30 dark:text-emerald-200"
          data-testid="async-oairegbox-muse-hint"
        >
          <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
          <span>{{ t('admin.accounts.asyncAccount.upstreamAdapter.oairegboxMuseHint') }}</span>
        </div>

        <!-- Oairegbox Muse Image 2.0 Reminder (async_image) -->
        <div
          v-if="form.platform === 'async_image' && form.upstreamAdapter === 'oairegbox'"
          class="mt-3 flex items-start gap-2 rounded-lg border border-emerald-200/80 bg-emerald-50/70 px-3 py-2 text-xs text-emerald-900 dark:border-emerald-900/40 dark:bg-emerald-950/30 dark:text-emerald-200"
          data-testid="async-oairegbox-muse-image-hint"
        >
          <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
          <span>{{ t('admin.accounts.asyncAccount.upstreamAdapter.oairegboxMuseImageHint') }}</span>
        </div>

        <!-- Edit-mode Adapter Switch Mapping Sync Notice -->
        <div
          v-if="adapterSwitchedNotice"
          class="mt-2.5 flex items-start gap-2 rounded-lg border border-amber-200/80 bg-amber-50/70 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200"
          data-testid="async-adapter-switched-hint"
        >
          <Icon name="exclamationTriangle" size="sm" class="mt-0.5 shrink-0 text-amber-600 dark:text-amber-400" />
          <span>{{ t('admin.accounts.asyncAccount.upstreamAdapter.mappingSyncedHint') }}</span>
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
            :placeholder="baseUrlPlaceholder"
          />
          <p class="input-hint">{{ baseUrlHint }}</p>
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

        <!-- Seedance Per-Model Enabled Resolutions -->
        <div
          v-if="showSeedanceResolutionsPanel"
          class="mt-3 rounded-lg border border-gray-200/90 bg-gray-50/70 p-3 dark:border-dark-600 dark:bg-dark-900/40"
          data-testid="async-seedance-resolutions-panel"
        >
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <h5 class="text-xs font-semibold text-gray-900 dark:text-white">
                {{ t('admin.accounts.asyncAccount.seedanceResolutions.title') }}
              </h5>
              <p class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.accounts.asyncAccount.seedanceResolutions.description') }}
              </p>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
              <button
                type="button"
                class="rounded-md border border-gray-200 bg-white px-2 py-1 text-[11px] font-medium text-gray-700 transition-colors hover:border-primary-400 hover:text-primary-600 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 dark:hover:border-primary-500 dark:hover:text-primary-300"
                data-testid="async-seedance-resolutions-select-all"
                @click="selectAllSeedanceResolutions"
              >
                {{ t('admin.accounts.asyncAccount.seedanceResolutions.selectAll') }}
              </button>
              <button
                type="button"
                class="rounded-md border border-gray-200 bg-white px-2 py-1 text-[11px] font-medium text-gray-700 transition-colors hover:border-primary-400 hover:text-primary-600 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 dark:hover:border-primary-500 dark:hover:text-primary-300"
                data-testid="async-seedance-resolutions-720p-only"
                @click="select720pOnlySeedanceResolutions"
              >
                {{ t('admin.accounts.asyncAccount.seedanceResolutions.only720p') }}
              </button>
            </div>
          </div>

          <div
            v-if="resolutionMinGuardHint"
            class="mt-2 flex items-center gap-1.5 rounded-md border border-amber-200/80 bg-amber-50/80 px-2.5 py-1.5 text-[11px] text-amber-800 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200"
            data-testid="async-seedance-resolutions-min-hint"
          >
            <Icon name="exclamationTriangle" size="xs" class="shrink-0 text-amber-600 dark:text-amber-400" />
            <span>{{ resolutionMinGuardHint }}</span>
          </div>

          <div
            class="mt-2.5 divide-y divide-gray-200/70 rounded-md border border-gray-200/70 bg-white dark:divide-dark-700 dark:border-dark-700 dark:bg-dark-800/70"
          >
            <div
              v-for="model in selectedSeedanceModels"
              :key="model"
              class="flex flex-wrap items-center justify-between gap-2 px-3 py-2"
              :data-testid="`async-seedance-resolution-row-${model}`"
            >
              <span class="font-mono text-xs font-medium text-gray-800 dark:text-gray-100">
                {{ model }}
              </span>
              <div class="flex flex-wrap items-center gap-1.5">
                <button
                  v-for="res in getSeedanceModelResolutions(model)"
                  :key="res"
                  type="button"
                  :data-testid="`async-seedance-resolution-toggle-${model}-${res}`"
                  :aria-pressed="isSeedanceResolutionEnabled(model, res)"
                  :title="
                    isLastEnabledSeedanceResolution(model, res)
                      ? t('admin.accounts.asyncAccount.seedanceResolutions.minOneRequired')
                      : undefined
                  "
                  :class="[
                    'inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-medium transition-colors',
                    isSeedanceResolutionEnabled(model, res)
                      ? 'border-primary-500 bg-primary-50 text-primary-700 hover:bg-primary-100 dark:border-primary-500/70 dark:bg-primary-900/30 dark:text-primary-300 dark:hover:bg-primary-900/50'
                      : 'border-gray-200 bg-gray-50 text-gray-400 hover:border-gray-300 hover:text-gray-600 dark:border-dark-600 dark:bg-dark-900/60 dark:text-gray-500 dark:hover:border-dark-500 dark:hover:text-gray-300'
                  ]"
                  @click="toggleSeedanceResolution(model, res)"
                >
                  <span
                    :class="[
                      'h-1.5 w-1.5 rounded-full',
                      isSeedanceResolutionEnabled(model, res)
                        ? 'bg-primary-500 dark:bg-primary-400'
                        : 'bg-gray-300 dark:bg-dark-600'
                    ]"
                  />
                  <span>{{ res }}</span>
                </button>
              </div>
            </div>
          </div>

          <p class="mt-2 text-[11px] text-gray-500 dark:text-gray-400">
            {{ t('admin.accounts.asyncAccount.seedanceResolutions.disableModelHint') }}
          </p>
        </div>

        <!-- Collapsible Advanced Model Mapping -->
        <div
          v-if="selectedModels.length > 0"
          class="mt-3 rounded-lg border border-gray-200/80 bg-gray-50/60 dark:border-dark-600 dark:bg-dark-900/40"
        >
          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-xs font-medium text-gray-700 hover:text-gray-900 dark:text-gray-300 dark:hover:text-white"
            data-testid="async-advanced-mapping-toggle"
            @click="advancedMappingExpanded = !advancedMappingExpanded"
          >
            <span class="flex items-center gap-1.5">
              <span>{{ t('admin.accounts.asyncAccount.advancedMapping.title') }}</span>
              <span
                v-if="customOverrideCount > 0"
                class="rounded-full bg-primary-100 px-1.5 py-0.5 text-[10px] font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
              >
                {{ t('admin.accounts.asyncAccount.advancedMapping.customCount', { count: customOverrideCount }) }}
              </span>
            </span>
            <Icon
              name="chevronDown"
              size="xs"
              class="shrink-0 text-gray-400 transition-transform duration-200"
              :class="{ 'rotate-180': advancedMappingExpanded }"
            />
          </button>
          <div
            v-show="advancedMappingExpanded"
            class="space-y-2 border-t border-gray-200/70 px-3 py-2.5 dark:border-dark-600"
            data-testid="async-advanced-mapping-panel"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <p class="text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.accounts.asyncAccount.advancedMapping.hint') }}
              </p>
              <button
                v-if="customOverrideCount > 0"
                type="button"
                class="text-[11px] font-medium text-primary-600 hover:underline dark:text-primary-400"
                data-testid="async-reset-default-mappings-btn"
                @click="resetCustomUpstreamOverrides"
              >
                {{ t('admin.accounts.asyncAccount.advancedMapping.resetDefault') }}
              </button>
            </div>
            <div class="space-y-1.5">
              <div
                v-for="model in selectedModels"
                :key="model"
                class="grid grid-cols-1 items-center gap-2 sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1.4fr)]"
              >
                <span class="truncate font-mono text-xs font-medium text-gray-700 dark:text-gray-200">
                  {{ model }}
                </span>
                <span class="hidden text-xs text-gray-400 sm:inline">→</span>
                <input
                  type="text"
                  class="input py-1 font-mono text-xs"
                  :value="getEffectiveUpstreamModel(model)"
                  :placeholder="getDefaultUpstreamForModel(model)"
                  :data-testid="`async-upstream-mapping-input-${model}`"
                  @input="setCustomUpstreamOverride(model, ($event.target as HTMLInputElement).value)"
                />
              </div>
            </div>
          </div>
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
  DEFAULT_ASYNC_IMAGE_MODELS,
  OAIREGBOX_MUSE_IMAGE_MODELS,
  OAIREGBOX_MUSE_VIDEO_MODELS,
  asyncImageModels,
  asyncVideoModels,
  buildModelMappingObject,
  canonicalizeAsyncModelName,
  getAsyncModelsByPlatformAndAdapter,
  getDefaultAsyncUpstreamModel,
  getModelsByPlatform,
  getSeedanceModelResolutions,
  normalizeAsyncUpstreamAdapter,
  seedanceAsyncVideoModels,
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
  AsyncUpstreamAdapter,
  CreateAccountRequest,
  Proxy,
  UpdateAccountRequest
} from '@/types'

const DEFAULT_ASYNC_BASE_URL = 'https://api.mai-token.com'
const NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER = 'https://api.newtoken.club'
const OAIREGBOX_ASYNC_BASE_URL = 'https://api.oairegbox.cc'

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
const advancedMappingExpanded = ref(false)
const hydratedUpstreamAdapter = ref<AsyncUpstreamAdapter>('default')
const adapterSwitchedNotice = ref(false)

const form = reactive<{
  platform: AsyncMediaPlatform
  upstreamAdapter: AsyncUpstreamAdapter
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
  upstreamAdapter: 'default',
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
const modelResolutions = ref<Record<string, string[]>>({})
const resolutionMinGuardHint = ref('')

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

const showUpstreamAdapterSelector = computed(
  () => form.platform === 'async_video' || form.platform === 'async_image'
)

const upstreamAdapterContainerTestId = computed(() =>
  form.platform === 'async_image'
    ? 'async-image-upstream-adapter'
    : 'async-video-upstream-adapter'
)

const upstreamAdapterDescription = computed(() =>
  form.platform === 'async_image'
    ? t('admin.accounts.asyncAccount.upstreamAdapter.imageDescription')
    : t('admin.accounts.asyncAccount.upstreamAdapter.description')
)

const videoAdapterOptions = computed(() => [
  {
    value: 'default' as AsyncUpstreamAdapter,
    title: t('admin.accounts.asyncAccount.upstreamAdapter.defaultTitle'),
    description: t('admin.accounts.asyncAccount.upstreamAdapter.defaultDesc'),
    activeCardClass: 'border-fuchsia-500 bg-fuchsia-50/50 dark:bg-fuchsia-950/20',
    activeDotBorderClass: 'border-fuchsia-600 dark:border-fuchsia-400',
    activeDotBgClass: 'bg-fuchsia-600 dark:bg-fuchsia-400'
  },
  {
    value: 'newtoken' as AsyncUpstreamAdapter,
    title: t('admin.accounts.asyncAccount.upstreamAdapter.newtokenTitle'),
    description: t('admin.accounts.asyncAccount.upstreamAdapter.newtokenDesc'),
    activeCardClass: 'border-indigo-500 bg-indigo-50/60 dark:bg-indigo-950/25',
    activeDotBorderClass: 'border-indigo-600 dark:border-indigo-400',
    activeDotBgClass: 'bg-indigo-600 dark:bg-indigo-400'
  },
  {
    value: 'oairegbox' as AsyncUpstreamAdapter,
    title: t('admin.accounts.asyncAccount.upstreamAdapter.oairegboxTitle'),
    description: t('admin.accounts.asyncAccount.upstreamAdapter.oairegboxDesc'),
    activeCardClass: 'border-emerald-500 bg-emerald-50/60 dark:bg-emerald-950/25',
    activeDotBorderClass: 'border-emerald-600 dark:border-emerald-400',
    activeDotBgClass: 'bg-emerald-600 dark:bg-emerald-400'
  }
])

const imageAdapterOptions = computed(() => [
  {
    value: 'default' as AsyncUpstreamAdapter,
    title: t('admin.accounts.asyncAccount.upstreamAdapter.imageDefaultTitle'),
    description: t('admin.accounts.asyncAccount.upstreamAdapter.imageDefaultDesc'),
    activeCardClass: 'border-yellow-500 bg-yellow-50/60 dark:bg-yellow-950/20',
    activeDotBorderClass: 'border-yellow-600 dark:border-yellow-400',
    activeDotBgClass: 'bg-yellow-600 dark:bg-yellow-400'
  },
  {
    value: 'oairegbox' as AsyncUpstreamAdapter,
    title: t('admin.accounts.asyncAccount.upstreamAdapter.imageOairegboxTitle'),
    description: t('admin.accounts.asyncAccount.upstreamAdapter.imageOairegboxDesc'),
    activeCardClass: 'border-emerald-500 bg-emerald-50/60 dark:bg-emerald-950/25',
    activeDotBorderClass: 'border-emerald-600 dark:border-emerald-400',
    activeDotBgClass: 'bg-emerald-600 dark:bg-emerald-400'
  }
])

const activeAdapterOptions = computed(() =>
  form.platform === 'async_image' ? imageAdapterOptions.value : videoAdapterOptions.value
)

const baseUrlPlaceholder = computed(() => {
  if (form.platform === 'async_video') {
    if (form.upstreamAdapter === 'newtoken') return NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER
    if (form.upstreamAdapter === 'oairegbox') return OAIREGBOX_ASYNC_BASE_URL
  }
  if (form.platform === 'async_image' && form.upstreamAdapter === 'oairegbox') {
    return OAIREGBOX_ASYNC_BASE_URL
  }
  return DEFAULT_ASYNC_BASE_URL
})

const baseUrlHint = computed(() => {
  if (form.platform === 'async_video') {
    if (form.upstreamAdapter === 'newtoken') {
      return t('admin.accounts.asyncAccount.newtokenBaseUrlHint')
    }
    if (form.upstreamAdapter === 'oairegbox') {
      return t('admin.accounts.asyncAccount.oairegboxBaseUrlHint')
    }
  }
  if (form.platform === 'async_image' && form.upstreamAdapter === 'oairegbox') {
    return t('admin.accounts.asyncAccount.oairegboxImageBaseUrlHint')
  }
  return t('admin.accounts.asyncAccount.baseUrlHint')
})

const currentPlatformLabel = computed(() => t(`admin.accounts.platforms.${form.platform}`))

const activeUpstreamAdapter = computed<AsyncUpstreamAdapter>(() =>
  form.platform === 'async_video' || form.platform === 'async_image'
    ? form.upstreamAdapter
    : 'default'
)

const presetModels = computed(() =>
  getAsyncModelsByPlatformAndAdapter(form.platform, activeUpstreamAdapter.value)
)

const customOverrideCount = computed(() => Object.keys(customUpstreamOverrides.value).length)

const customSelectedModels = computed(() => {
  const presetSet = new Set(presetModels.value)
  return selectedModels.value.filter((model) => !presetSet.has(model))
})

const selectedSeedanceModels = computed(() => {
  if (form.platform !== 'async_video') return []
  const seen = new Set<string>()
  const result: string[] = []
  for (const rawModel of selectedModels.value) {
    const canonical = canonicalizeAsyncModelName(rawModel)
    if (!canonical || seen.has(canonical)) continue
    if (getSeedanceModelResolutions(canonical).length > 0) {
      seen.add(canonical)
      result.push(canonical)
    }
  }
  return result
})

const showSeedanceResolutionsPanel = computed(
  () => form.platform === 'async_video' && selectedSeedanceModels.value.length > 0
)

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

function normalizeResolutionValue(raw: string): string {
  const normalized = raw.trim().toLowerCase()
  switch (normalized) {
    case '480':
    case '480p':
    case 'sd':
      return '480p'
    case '720':
    case '720p':
    case 'hd':
      return '720p'
    case '1080':
    case '1080p':
    case 'fhd':
    case 'full_hd':
    case 'full-hd':
      return '1080p'
    case '4k':
    case '2160':
    case '2160p':
    case 'uhd':
      return '4k'
    default:
      return normalized
  }
}

function normalizeModelResolutionsForModel(model: string, rawList: unknown): string[] | null {
  const allowed = getSeedanceModelResolutions(model)
  if (allowed.length === 0) return null
  if (!Array.isArray(rawList)) return null
  const chosenSet = new Set<string>()
  for (const item of rawList) {
    if (typeof item !== 'string') continue
    const normalized = normalizeResolutionValue(item)
    if (normalized) {
      chosenSet.add(normalized)
    }
  }
  const ordered = allowed.filter((res) => chosenSet.has(res))
  return ordered.length > 0 ? ordered : null
}

function syncModelResolutionsWithSelectedModels(): void {
  if (form.platform !== 'async_video') {
    modelResolutions.value = {}
    return
  }
  const next: Record<string, string[]> = {}
  for (const model of selectedSeedanceModels.value) {
    const allowed = getSeedanceModelResolutions(model)
    if (allowed.length === 0) continue
    const existing = normalizeModelResolutionsForModel(model, modelResolutions.value[model])
    next[model] = existing ?? [...allowed]
  }
  modelResolutions.value = next
}

function getEnabledSeedanceResolutions(model: string): string[] {
  const allowed = getSeedanceModelResolutions(model)
  if (allowed.length === 0) return []
  const current = normalizeModelResolutionsForModel(model, modelResolutions.value[model])
  return current ?? [...allowed]
}

function isSeedanceResolutionEnabled(model: string, resolution: string): boolean {
  return getEnabledSeedanceResolutions(model).includes(resolution)
}

function isLastEnabledSeedanceResolution(model: string, resolution: string): boolean {
  const enabled = getEnabledSeedanceResolutions(model)
  return enabled.length === 1 && enabled[0] === resolution
}

function toggleSeedanceResolution(model: string, resolution: string): void {
  const allowed = getSeedanceModelResolutions(model)
  if (!allowed.includes(resolution)) return

  const current = getEnabledSeedanceResolutions(model)
  const exists = current.includes(resolution)

  if (exists) {
    if (current.length <= 1) {
      const guardMessage = t('admin.accounts.asyncAccount.seedanceResolutions.minOneRequired')
      resolutionMinGuardHint.value = guardMessage
      appStore.showWarning?.(guardMessage)
      return
    }
    resolutionMinGuardHint.value = ''
    const nextList = allowed.filter((res) => res !== resolution && current.includes(res))
    modelResolutions.value = {
      ...modelResolutions.value,
      [model]: nextList
    }
    return
  }

  resolutionMinGuardHint.value = ''
  const nextSet = new Set([...current, resolution])
  modelResolutions.value = {
    ...modelResolutions.value,
    [model]: allowed.filter((res) => nextSet.has(res))
  }
}

function selectAllSeedanceResolutions(): void {
  resolutionMinGuardHint.value = ''
  const next: Record<string, string[]> = {}
  for (const model of selectedSeedanceModels.value) {
    const allowed = getSeedanceModelResolutions(model)
    if (allowed.length > 0) {
      next[model] = [...allowed]
    }
  }
  modelResolutions.value = next
}

function select720pOnlySeedanceResolutions(): void {
  resolutionMinGuardHint.value = ''
  const next: Record<string, string[]> = {}
  for (const model of selectedSeedanceModels.value) {
    const allowed = getSeedanceModelResolutions(model)
    if (allowed.length === 0) continue
    next[model] = allowed.includes('720p') ? ['720p'] : [allowed[0]]
  }
  modelResolutions.value = next
}

function selectPlatform(platform: AsyncMediaPlatform): void {
  if (isEditMode.value || form.platform === platform) return
  form.platform = platform
  form.upstreamAdapter = 'default'
  const trimmedBaseUrl = form.baseUrl.trim()
  if (
    !trimmedBaseUrl ||
    trimmedBaseUrl === OAIREGBOX_ASYNC_BASE_URL ||
    trimmedBaseUrl === NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER
  ) {
    form.baseUrl = DEFAULT_ASYNC_BASE_URL
  }
  adapterSwitchedNotice.value = false
  customUpstreamOverrides.value = {}
  advancedMappingExpanded.value = false
  modelResolutions.value = {}
  resolutionMinGuardHint.value = ''
  selectedModels.value = [...getAsyncModelsByPlatformAndAdapter(platform, 'default')]
  syncModelResolutionsWithSelectedModels()
  form.groupIds = form.groupIds.filter((id) => {
    const group = props.groups.find((g) => g.id === id)
    return group?.platform === platform
  })
}

const SEEDANCE_MODEL_SET = new Set(seedanceAsyncVideoModels)
const NON_SEEDANCE_BUILTIN_VIDEO_SET = new Set(
  asyncVideoModels.filter((model) => !SEEDANCE_MODEL_SET.has(model))
)
const OAIREGBOX_MODEL_SET = new Set(OAIREGBOX_MUSE_VIDEO_MODELS)
const NON_OAIREGBOX_BUILTIN_VIDEO_SET = new Set(
  asyncVideoModels.filter((model) => !OAIREGBOX_MODEL_SET.has(model))
)
const DEFAULT_IMAGE_MODEL_SET = new Set(DEFAULT_ASYNC_IMAGE_MODELS)
const NON_DEFAULT_BUILTIN_IMAGE_SET = new Set(
  asyncImageModels.filter((model) => !DEFAULT_IMAGE_MODEL_SET.has(model))
)
const OAIREGBOX_IMAGE_MODEL_SET = new Set(OAIREGBOX_MUSE_IMAGE_MODELS)
const NON_OAIREGBOX_BUILTIN_IMAGE_SET = new Set(
  asyncImageModels.filter((model) => !OAIREGBOX_IMAGE_MODEL_SET.has(model))
)

function selectUpstreamAdapter(adapter: AsyncUpstreamAdapter): void {
  if (form.platform === 'async_image') {
    const normalizedImageAdapter = adapter === 'oairegbox' ? 'oairegbox' : 'default'
    if (form.upstreamAdapter === normalizedImageAdapter) return
    form.upstreamAdapter = normalizedImageAdapter
    customUpstreamOverrides.value = {}
    const trimmedBaseUrl = form.baseUrl.trim()

    if (normalizedImageAdapter === 'oairegbox') {
      if (
        !isEditMode.value &&
        (!trimmedBaseUrl ||
          trimmedBaseUrl === DEFAULT_ASYNC_BASE_URL ||
          trimmedBaseUrl === NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER)
      ) {
        form.baseUrl = OAIREGBOX_ASYNC_BASE_URL
      }
      const filtered = selectedModels.value.filter(
        (model) => !NON_OAIREGBOX_BUILTIN_IMAGE_SET.has(model)
      )
      selectedModels.value = Array.from(new Set([...OAIREGBOX_MUSE_IMAGE_MODELS, ...filtered]))
    } else {
      if (
        !isEditMode.value &&
        (!trimmedBaseUrl ||
          trimmedBaseUrl === OAIREGBOX_ASYNC_BASE_URL ||
          trimmedBaseUrl === NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER)
      ) {
        form.baseUrl = DEFAULT_ASYNC_BASE_URL
      }
      const filtered = selectedModels.value.filter(
        (model) => !NON_DEFAULT_BUILTIN_IMAGE_SET.has(model)
      )
      selectedModels.value = Array.from(new Set([...DEFAULT_ASYNC_IMAGE_MODELS, ...filtered]))
    }

    if (isEditMode.value) {
      adapterSwitchedNotice.value = normalizedImageAdapter !== hydratedUpstreamAdapter.value
    }
    return
  }

  if (form.platform !== 'async_video' || form.upstreamAdapter === adapter) return
  form.upstreamAdapter = adapter
  // 切换适配器时同步刷新默认上游映射（清除旧适配器映射，允许管理员继续在高级映射中自定义）
  customUpstreamOverrides.value = {}
  const trimmedBaseUrl = form.baseUrl.trim()

  if (adapter === 'newtoken') {
    if (
      !isEditMode.value &&
      (trimmedBaseUrl === DEFAULT_ASYNC_BASE_URL || trimmedBaseUrl === OAIREGBOX_ASYNC_BASE_URL)
    ) {
      form.baseUrl = ''
    }
    const filtered = selectedModels.value.filter(
      (model) => !NON_SEEDANCE_BUILTIN_VIDEO_SET.has(model)
    )
    selectedModels.value = filtered.length > 0 ? filtered : [...seedanceAsyncVideoModels]
  } else if (adapter === 'oairegbox') {
    if (
      !isEditMode.value &&
      (!trimmedBaseUrl ||
        trimmedBaseUrl === DEFAULT_ASYNC_BASE_URL ||
        trimmedBaseUrl === NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER)
    ) {
      form.baseUrl = OAIREGBOX_ASYNC_BASE_URL
    }
    const filtered = selectedModels.value.filter(
      (model) => !NON_OAIREGBOX_BUILTIN_VIDEO_SET.has(model)
    )
    selectedModels.value = Array.from(new Set([...OAIREGBOX_MUSE_VIDEO_MODELS, ...filtered]))
  } else {
    if (
      !isEditMode.value &&
      (!trimmedBaseUrl ||
        trimmedBaseUrl === OAIREGBOX_ASYNC_BASE_URL ||
        trimmedBaseUrl === NEWTOKEN_ASYNC_BASE_URL_PLACEHOLDER)
    ) {
      form.baseUrl = DEFAULT_ASYNC_BASE_URL
    }
    if (!isEditMode.value) {
      const onlyFullSeedance =
        selectedModels.value.length === seedanceAsyncVideoModels.length &&
        selectedModels.value.every((model) => SEEDANCE_MODEL_SET.has(model))
      const onlyFullOairegbox =
        selectedModels.value.length === OAIREGBOX_MUSE_VIDEO_MODELS.length &&
        selectedModels.value.every((model) => OAIREGBOX_MODEL_SET.has(model))
      if (onlyFullSeedance || onlyFullOairegbox) {
        selectedModels.value = [...asyncVideoModels]
      }
    }
  }

  resolutionMinGuardHint.value = ''
  syncModelResolutionsWithSelectedModels()

  if (isEditMode.value) {
    adapterSwitchedNotice.value = adapter !== hydratedUpstreamAdapter.value
  }
}

function selectAllPresetModels(): void {
  const next = new Set(selectedModels.value)
  for (const model of presetModels.value) {
    next.add(model)
  }
  selectedModels.value = Array.from(next)
  resolutionMinGuardHint.value = ''
  syncModelResolutionsWithSelectedModels()
}

function clearSelectedModels(): void {
  selectedModels.value = []
  resolutionMinGuardHint.value = ''
  syncModelResolutionsWithSelectedModels()
}

function toggleModel(model: string, checked: boolean): void {
  if (checked) {
    if (!selectedModels.value.includes(model)) {
      selectedModels.value = [...selectedModels.value, model]
    }
  } else {
    selectedModels.value = selectedModels.value.filter((item) => item !== model)
  }
  resolutionMinGuardHint.value = ''
  syncModelResolutionsWithSelectedModels()
}

function removeModel(model: string): void {
  selectedModels.value = selectedModels.value.filter((item) => item !== model)
  resolutionMinGuardHint.value = ''
  syncModelResolutionsWithSelectedModels()
}

function getDefaultUpstreamForModel(model: string): string {
  return getDefaultAsyncUpstreamModel(model, activeUpstreamAdapter.value)
}

function getEffectiveUpstreamModel(model: string): string {
  return customUpstreamOverrides.value[model] ?? getDefaultUpstreamForModel(model)
}

function setCustomUpstreamOverride(model: string, rawUpstream: string): void {
  const trimmed = rawUpstream.trim()
  const defaultUpstream = getDefaultUpstreamForModel(model)
  if (!trimmed || trimmed === defaultUpstream) {
    const next = { ...customUpstreamOverrides.value }
    delete next[model]
    customUpstreamOverrides.value = next
    return
  }
  customUpstreamOverrides.value = {
    ...customUpstreamOverrides.value,
    [model]: trimmed
  }
}

function resetCustomUpstreamOverrides(): void {
  customUpstreamOverrides.value = {}
}

function getUpstreamHint(model: string): string | null {
  const upstream = getEffectiveUpstreamModel(model)
  return upstream && upstream !== model ? upstream : null
}

function addCustomModel(): void {
  const trimmed = customModelDraft.value.trim()
  if (!trimmed) return
  const canonical = canonicalizeAsyncModelName(trimmed)
  if (canonical && !selectedModels.value.includes(canonical)) {
    selectedModels.value = [...selectedModels.value, canonical]
    resolutionMinGuardHint.value = ''
    syncModelResolutionsWithSelectedModels()
  }
  customModelDraft.value = ''
}

function resetCreateForm(platform: AsyncMediaPlatform): void {
  form.platform = platform
  form.upstreamAdapter = 'default'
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
  modelResolutions.value = {}
  resolutionMinGuardHint.value = ''
  selectedModels.value = [...getAsyncModelsByPlatformAndAdapter(platform, 'default')]
  syncModelResolutionsWithSelectedModels()
  preservedExtraMappings.value = []
  customUpstreamOverrides.value = {}
  advancedMappingExpanded.value = false
  hydratedUpstreamAdapter.value = 'default'
  adapterSwitchedNotice.value = false
  customModelDraft.value = ''
}

function hydrateFromAccount(account: Account): void {
  const platform: AsyncMediaPlatform = isAsyncMediaPlatform(account.platform)
    ? account.platform
    : props.initialPlatform
  resetCreateForm(platform)

  const asyncConfig = (account.extra?.async_config ?? {}) as Partial<AsyncAccountConfig>
  const adapter: AsyncUpstreamAdapter = normalizeAsyncUpstreamAdapter(
    platform,
    asyncConfig.upstream_adapter
  )
  form.upstreamAdapter = adapter
  hydratedUpstreamAdapter.value = adapter
  form.artifactDeliveryMode = asyncConfig.artifact_delivery_mode === 'passthrough'
    ? 'passthrough'
    : 'follow_global'

  form.name = account.name || ''
  form.notes = account.notes || ''
  const credentials = (account.credentials || {}) as Record<string, unknown>
  form.baseUrl = typeof credentials.base_url === 'string' && credentials.base_url.trim()
    ? credentials.base_url.trim()
    : adapter === 'oairegbox'
      ? OAIREGBOX_ASYNC_BASE_URL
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
      const defaultUpstream = getDefaultAsyncUpstreamModel(canonicalFrom, adapter)

      if (presetSet.has(canonicalFrom)) {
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
  advancedMappingExpanded.value = Object.keys(upstreamOverrides).length > 0

  const hydratedResolutions: Record<string, string[]> = {}
  const rawModelResolutions = asyncConfig.model_resolutions
  if (
    platform === 'async_video' &&
    rawModelResolutions &&
    typeof rawModelResolutions === 'object'
  ) {
    for (const [rawKey, rawValues] of Object.entries(rawModelResolutions)) {
      const canonicalKey = canonicalizeAsyncModelName(rawKey)
      if (!canonicalKey) continue
      const normalized = normalizeModelResolutionsForModel(canonicalKey, rawValues)
      if (!normalized) continue
      if (rawKey.trim().toLowerCase() === canonicalKey || !hydratedResolutions[canonicalKey]) {
        hydratedResolutions[canonicalKey] = normalized
      }
    }
  }
  modelResolutions.value = hydratedResolutions
  resolutionMinGuardHint.value = ''
  syncModelResolutionsWithSelectedModels()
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

function buildSeedanceModelResolutions(): Record<string, string[]> | undefined {
  if (form.platform !== 'async_video' || selectedSeedanceModels.value.length === 0) {
    return undefined
  }
  const result: Record<string, string[]> = {}
  for (const model of selectedSeedanceModels.value) {
    const allowed = getSeedanceModelResolutions(model)
    if (allowed.length === 0) continue
    const enabled = getEnabledSeedanceResolutions(model)
    result[model] = enabled.length > 0 ? [...enabled] : [...allowed]
  }
  return Object.keys(result).length > 0 ? result : undefined
}

function buildAsyncConfig(): AsyncAccountConfig {
  if (form.platform === 'async_video') {
    const config: AsyncAccountConfig = {
      upstream_adapter: form.upstreamAdapter,
      artifact_delivery_mode: form.artifactDeliveryMode
    }
    const resolutions = buildSeedanceModelResolutions()
    if (resolutions) {
      config.model_resolutions = resolutions
    }
    return config
  }
  if (form.platform === 'async_image') {
    return {
      upstream_adapter: form.upstreamAdapter,
      artifact_delivery_mode: form.artifactDeliveryMode
    }
  }
  return {
    artifact_delivery_mode: form.artifactDeliveryMode
  }
}

function buildCredentials(existingCredentials?: Record<string, unknown>): Record<string, unknown> {
  const credentials: Record<string, unknown> = existingCredentials ? { ...existingCredentials } : {}
  const fallbackBaseUrl =
    (form.platform === 'async_video' || form.platform === 'async_image') &&
    form.upstreamAdapter === 'oairegbox'
      ? OAIREGBOX_ASYNC_BASE_URL
      : DEFAULT_ASYNC_BASE_URL
  credentials.base_url = form.baseUrl.trim() || fallbackBaseUrl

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
      customUpstreamOverrides.value[canonical]?.trim() ||
      getDefaultAsyncUpstreamModel(canonical, activeUpstreamAdapter.value)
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

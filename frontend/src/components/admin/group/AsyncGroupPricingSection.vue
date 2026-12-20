<template>
  <div
    :class="[
      'space-y-4 rounded-xl border p-4',
      sectionThemeClass
    ]"
    :data-testid="sectionTestId"
  >
    <!-- Header -->
    <div>
      <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
        {{ sectionTitle }}
      </h4>
      <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
        {{ sectionDescription }}
      </p>
    </div>

    <!-- Sync Status Bar (Edit Group Mode) -->
    <div
      v-if="isEditGroupMode"
      class="space-y-2 rounded-lg border border-gray-200 bg-white/90 px-3.5 py-2.5 dark:border-dark-600 dark:bg-dark-800/90"
      data-testid="async-group-sync-bar"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span
            v-if="loadingSyncedModels"
            class="inline-flex items-center gap-1.5 font-medium text-gray-600 dark:text-gray-300"
            data-testid="async-group-sync-loading"
          >
            <Icon name="refresh" size="xs" class="animate-spin text-primary-500" />
            <span>{{ t('admin.groups.asyncPricing.sync.loading') }}</span>
          </span>
          <template v-else-if="syncedAccountCount > 0">
            <span
              class="font-medium text-gray-800 dark:text-gray-100"
              data-testid="async-group-sync-summary"
            >
              {{
                t('admin.groups.asyncPricing.sync.syncedSummary', {
                  accountCount: syncedAccountCount,
                  modelCount: syncedModels.length
                })
              }}
            </span>
            <span
              v-if="unpricedSyncedCount > 0"
              class="inline-flex items-center gap-1 rounded-full border border-orange-300 bg-orange-50 px-2 py-0.5 text-[11px] font-semibold text-orange-700 dark:border-orange-800 dark:bg-orange-950/50 dark:text-orange-300"
              data-testid="async-group-unpriced-warning"
            >
              <Icon name="exclamationTriangle" size="xs" />
              <span>
                {{
                  t('admin.groups.asyncPricing.sync.unpricedCountBadge', {
                    count: unpricedSyncedCount
                  })
                }}
              </span>
            </span>
            <span
              v-else-if="syncedModels.length > 0"
              class="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300"
              data-testid="async-group-all-priced-badge"
            >
              <Icon name="checkCircle" size="xs" />
              <span>{{ t('admin.groups.asyncPricing.sync.allPricedBadge') }}</span>
            </span>
          </template>
          <span
            v-else
            class="text-gray-600 dark:text-gray-300"
            data-testid="async-group-no-accounts-hint"
          >
            {{ t('admin.groups.asyncPricing.sync.noAccountsEditHint') }}
          </span>
        </div>

        <button
          type="button"
          class="btn btn-secondary btn-xs inline-flex shrink-0 items-center gap-1.5"
          :disabled="loadingSyncedModels"
          data-testid="async-group-refresh-models-btn"
          @click="emit('refresh-models')"
        >
          <Icon name="refresh" size="xs" :class="{ 'animate-spin': loadingSyncedModels }" />
          <span>{{ t('admin.groups.asyncPricing.sync.refreshButton') }}</span>
        </button>
      </div>

      <div
        v-if="syncError"
        class="flex items-start gap-2 rounded-md border border-red-200 bg-red-50 px-2.5 py-2 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/30 dark:text-red-300"
        data-testid="async-group-sync-error"
      >
        <Icon name="exclamationCircle" size="xs" class="mt-0.5 shrink-0" />
        <span>{{ syncError }}</span>
      </div>
    </div>

    <!-- Guidance Banner (Create Group Mode) -->
    <div
      v-else
      class="flex items-start gap-2 rounded-lg border border-sky-200/80 bg-sky-50/70 px-3 py-2.5 text-xs text-sky-900 dark:border-sky-900/40 dark:bg-sky-950/20 dark:text-sky-200"
      data-testid="async-group-no-accounts-hint"
    >
      <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-sky-600 dark:text-sky-400" />
      <span>{{ t('admin.groups.asyncPricing.sync.noAccountsCreateHint') }}</span>
    </div>

    <!-- Platform Billing Rule Notice for Audio / Image -->
    <div
      v-if="platform === 'async_audio'"
      class="flex items-start gap-2 rounded-lg bg-lime-100/60 px-3 py-2 text-xs text-lime-800 dark:bg-lime-900/20 dark:text-lime-300"
    >
      <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0" />
      <span>{{ t('admin.groups.asyncPricing.audio.ceilHint') }}</span>
    </div>
    <div
      v-else-if="platform === 'async_image'"
      class="flex items-start gap-2 rounded-lg bg-yellow-100/60 px-3 py-2 text-xs text-yellow-900 dark:bg-yellow-900/20 dark:text-yellow-200"
    >
      <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0" />
      <span>{{ t('admin.groups.asyncPricing.image.tierHint') }}</span>
    </div>

    <!-- Main Per-Model Pricing List -->
    <div class="space-y-3">
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs font-semibold uppercase tracking-wide text-gray-600 dark:text-gray-300">
          {{ t('admin.groups.asyncPricing.modelOverrides.listTitle') }}
        </span>
        <span
          v-if="totalModelRowCount > 0"
          :class="['rounded-full px-2 py-0.5 text-xs font-medium', countBadgeClass]"
        >
          {{
            t('admin.groups.asyncPricing.modelOverrides.configuredCount', {
              count: totalModelRowCount
            })
          }}
        </span>
      </div>

      <!-- Empty State -->
      <p
        v-if="totalModelRowCount === 0"
        class="rounded-lg border border-dashed border-gray-300 bg-white/70 px-3 py-4 text-center text-xs text-gray-500 dark:border-dark-600 dark:bg-dark-800/50 dark:text-gray-400"
        data-testid="async-group-models-empty"
      >
        {{ t('admin.groups.asyncPricing.modelOverrides.emptyHint') }}
      </p>

      <!-- Async Video Per-Model Cards -->
      <div v-else-if="platform === 'async_video'" class="space-y-3">
        <div
          v-for="row in videoModelRows"
          :key="row.key"
          :class="[
            'space-y-3 rounded-lg border p-3.5 transition-colors',
            cardBorderClass(getVideoRowStatus(row))
          ]"
          :data-testid="`async-group-model-card-${row.model}`"
        >
          <!-- Card Header -->
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="inline-flex items-center gap-1 rounded-md bg-fuchsia-100 px-2.5 py-1 font-mono text-xs font-semibold text-fuchsia-800 dark:bg-fuchsia-900/40 dark:text-fuchsia-200">
                <span>{{ row.model }}</span>
                <span
                  v-if="row.upstreamModel && row.upstreamModel !== row.model"
                  class="font-normal text-fuchsia-600/80 dark:text-fuchsia-300/70"
                >
                  → {{ row.upstreamModel }}
                </span>
              </span>

              <!-- Account count badge -->
              <span
                v-if="row.synced"
                class="inline-flex items-center rounded-full bg-sky-100 px-2 py-0.5 text-[11px] font-medium text-sky-700 dark:bg-sky-900/40 dark:text-sky-300"
                :title="row.accountNames.join(', ')"
                :data-testid="`async-group-model-accounts-${row.model}`"
              >
                {{
                  t('admin.groups.asyncPricing.sync.accountCountBadge', {
                    count: row.accountCount
                  })
                }}
              </span>

              <!-- Historical model not present in current group accounts -->
              <span
                v-else-if="showNotInAccountsBadge"
                class="inline-flex items-center rounded-full bg-gray-200 px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-300"
                :data-testid="`async-group-model-unmatched-${row.model}`"
              >
                {{ t('admin.groups.asyncPricing.sync.notInAccountsBadge') }}
              </span>

              <!-- Pricing completeness status badge -->
              <span
                :class="statusBadgeClass(getVideoRowStatus(row))"
                :data-testid="`async-group-model-status-${row.model}`"
                :data-status="getVideoRowStatus(row)"
              >
                {{ statusBadgeLabel(getVideoRowStatus(row)) }}
              </span>
            </div>

            <!-- Card Actions -->
            <div class="flex flex-wrap items-center gap-1.5">
              <template v-if="row.billingMode === 'per_token'">
                <button
                  v-if="getVideoModelTokenPricingPreset(row.model)"
                  type="button"
                  class="btn btn-secondary btn-xs"
                  :data-testid="`async-group-model-${row.model}-preset-official-token`"
                  @click="applyModelOfficialTokenPreset(row)"
                >
                  {{ t('admin.groups.asyncPricing.video.presetOfficialTokenPrice') }}
                </button>
              </template>
              <template v-else>
                <button
                  v-if="getVideoModelReferencePreset(row.model)?.key === 'seedance26'"
                  type="button"
                  class="btn btn-secondary btn-xs"
                  :data-testid="`async-group-model-${row.model}-preset-seedance-26`"
                  @click="applyModelVideoPreset(row, 'seedance26')"
                >
                  {{ t('admin.groups.asyncPricing.video.presetSeedance26') }}
                </button>
                <button
                  v-else-if="getVideoModelReferencePreset(row.model)?.key === 'seedance26Flash'"
                  type="button"
                  class="btn btn-secondary btn-xs"
                  :data-testid="`async-group-model-${row.model}-preset-seedance-26-flash`"
                  @click="applyModelVideoPreset(row, 'seedance26Flash')"
                >
                  {{ t('admin.groups.asyncPricing.video.presetSeedance26Flash') }}
                </button>
                <button
                  v-else-if="getVideoModelReferencePreset(row.model)?.key === 'museVideo20'"
                  type="button"
                  class="btn btn-secondary btn-xs"
                  :data-testid="`async-group-model-${row.model}-preset-muse-video-20`"
                  @click="applyModelVideoPreset(row, 'museVideo20')"
                >
                  {{ t('admin.groups.asyncPricing.video.presetMuseVideo20') }}
                </button>
              </template>
              <button
                v-if="getVideoRowStatus(row) !== 'unconfigured'"
                type="button"
                class="btn btn-secondary btn-xs text-gray-500"
                :data-testid="`async-group-model-${row.model}-clear`"
                @click="clearVideoModelPricing(row)"
              >
                {{ t('admin.groups.asyncPricing.video.clearModelPricing') }}
              </button>
              <button
                v-if="!row.synced"
                type="button"
                class="rounded px-2 py-1 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                :data-testid="`async-group-remove-model-${row.model}`"
                @click="removeVideoModelOverride(row.key)"
              >
                {{ t('admin.groups.asyncPricing.modelOverrides.remove') }}
              </button>
            </div>
          </div>

          <!-- Account names note -->
          <p
            v-if="row.synced && row.accountNames.length > 0"
            class="truncate text-[11px] text-gray-500 dark:text-gray-400"
            :title="row.accountNames.join(', ')"
          >
            {{
              t('admin.groups.asyncPricing.sync.supportedByAccounts', {
                names: row.accountNames.join(', ')
              })
            }}
          </p>

          <!-- Per-model Billing Mode Switcher -->
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-gray-200/80 bg-gray-50/70 px-2.5 py-2 dark:border-dark-700 dark:bg-dark-900/40">
            <span class="text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('admin.groups.asyncPricing.video.billingModeLabel') }}
            </span>
            <div class="inline-flex rounded-lg bg-gray-200/70 p-0.5 dark:bg-dark-700/80">
              <button
                type="button"
                data-testid="video-billing-mode-per-second"
                :data-model="row.model"
                :aria-pressed="row.billingMode === 'per_second'"
                :class="[
                  'rounded-md px-2.5 py-1 text-xs font-medium transition-all',
                  row.billingMode === 'per_second'
                    ? 'bg-white text-fuchsia-700 shadow-sm dark:bg-dark-800 dark:text-fuchsia-300'
                    : 'text-gray-600 hover:text-gray-900 dark:text-gray-300 dark:hover:text-white'
                ]"
                @click="setVideoBillingMode(row, 'per_second')"
              >
                {{ t('admin.groups.asyncPricing.video.billingModePerSecond') }}
              </button>
              <button
                type="button"
                data-testid="video-billing-mode-per-token"
                :data-model="row.model"
                :aria-pressed="row.billingMode === 'per_token'"
                :class="[
                  'rounded-md px-2.5 py-1 text-xs font-medium transition-all',
                  row.billingMode === 'per_token'
                    ? 'bg-white text-indigo-700 shadow-sm dark:bg-dark-800 dark:text-indigo-300'
                    : 'text-gray-600 hover:text-gray-900 dark:text-gray-300 dark:hover:text-white'
                ]"
                @click="setVideoBillingMode(row, 'per_token')"
              >
                {{ t('admin.groups.asyncPricing.video.billingModePerToken') }}
              </button>
            </div>
          </div>

          <!-- Per-Token Billing Mode Inputs -->
          <template v-if="row.billingMode === 'per_token'">
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="input-label text-xs">
                  {{ t('admin.groups.asyncPricing.video.withoutVideoInputTokenPrice') }}
                </label>
                <input
                  v-model="row.tokenWithout"
                  type="number"
                  min="0"
                  step="0.01"
                  class="input py-1.5 font-mono text-xs"
                  :data-testid="`async-group-model-${row.model}-token-without`"
                  :placeholder="t('admin.groups.asyncPricing.video.enterTokenPricePlaceholder')"
                  @input="emitCurrentConfig"
                />
              </div>
              <div>
                <label class="input-label text-xs">
                  {{ t('admin.groups.asyncPricing.video.withVideoInputTokenPrice') }}
                </label>
                <input
                  v-model="row.tokenWith"
                  type="number"
                  min="0"
                  step="0.01"
                  class="input py-1.5 font-mono text-xs"
                  :data-testid="`async-group-model-${row.model}-token-with`"
                  :placeholder="t('admin.groups.asyncPricing.video.enterTokenPricePlaceholder')"
                  @input="emitCurrentConfig"
                />
              </div>
            </div>

            <!-- Per-model resolution token price overrides -->
            <div class="rounded-md border border-indigo-200/70 bg-indigo-50/30 p-2.5 dark:border-indigo-900/40 dark:bg-indigo-950/15">
              <div class="mb-2 text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('admin.groups.asyncPricing.modelOverrides.resolutionTokenTableTitle') }}
              </div>
              <div class="overflow-x-auto">
                <table class="w-full text-xs">
                  <thead>
                    <tr class="border-b border-gray-200/80 text-left text-gray-500 dark:border-dark-700 dark:text-gray-400">
                      <th class="w-16 pb-1.5 pr-2">
                        {{ t('admin.groups.asyncPricing.video.resolution') }}
                      </th>
                      <th class="pb-1.5 pr-2">
                        {{ t('admin.groups.asyncPricing.video.withoutVideoInputTokenShort') }}
                      </th>
                      <th class="pb-1.5">
                        {{ t('admin.groups.asyncPricing.video.withVideoInputTokenShort') }}
                      </th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                    <tr
                      v-for="res in row.supportedResolutions"
                      :key="res"
                      :data-testid="`async-group-model-${row.model}-token-res-row-${res}`"
                    >
                      <td class="py-1.5 pr-2">
                        <span class="inline-flex rounded bg-indigo-100/80 px-1.5 py-0.5 font-mono text-[11px] font-semibold uppercase text-indigo-800 dark:bg-indigo-900/40 dark:text-indigo-200">
                          {{ res }}
                        </span>
                      </td>
                      <td class="py-1.5 pr-2">
                        <input
                          v-model="row.tokenResolutions[res].without"
                          type="number"
                          min="0"
                          step="0.01"
                          class="input py-1 font-mono text-xs"
                          :data-testid="`async-group-model-${row.model}-token-res-${res}-without`"
                          :placeholder="formatModelFallbackPlaceholder(row.tokenWithout)"
                          @input="emitCurrentConfig"
                        />
                      </td>
                      <td class="py-1.5">
                        <input
                          v-model="row.tokenResolutions[res].with"
                          type="number"
                          min="0"
                          step="0.01"
                          class="input py-1 font-mono text-xs"
                          :data-testid="`async-group-model-${row.model}-token-res-${res}-with`"
                          :placeholder="formatModelFallbackPlaceholder(row.tokenWith)"
                          @input="emitCurrentConfig"
                        />
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </template>

          <!-- Per-Second Billing Mode Inputs -->
          <template v-else>
          <!-- Per-model duration rule -->
          <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <label
              :class="[
                'flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-2 text-xs transition-colors',
                row.rule === 'output_only'
                  ? 'border-fuchsia-500 bg-fuchsia-50/40 dark:bg-fuchsia-950/20'
                  : 'border-gray-200 bg-gray-50/50 dark:border-dark-600 dark:bg-dark-900/30'
              ]"
            >
              <input
                v-model="row.rule"
                type="radio"
                :name="`${instanceId}-video-model-rule-${row.key}`"
                value="output_only"
                class="text-fuchsia-600 focus:ring-fuchsia-500"
                :data-testid="`async-group-model-${row.model}-rule-output-only`"
                @change="emitCurrentConfig"
              />
              <span class="font-medium text-gray-800 dark:text-gray-200">
                {{ t('admin.groups.asyncPricing.video.ruleOutputOnly') }}
              </span>
            </label>
            <label
              :class="[
                'flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-2 text-xs transition-colors',
                row.rule === 'output_plus_input'
                  ? 'border-fuchsia-500 bg-fuchsia-50/40 dark:bg-fuchsia-950/20'
                  : 'border-gray-200 bg-gray-50/50 dark:border-dark-600 dark:bg-dark-900/30'
              ]"
            >
              <input
                v-model="row.rule"
                type="radio"
                :name="`${instanceId}-video-model-rule-${row.key}`"
                value="output_plus_input"
                class="text-fuchsia-600 focus:ring-fuchsia-500"
                :data-testid="`async-group-model-${row.model}-rule-output-plus-input`"
                @change="emitCurrentConfig"
              />
              <span class="font-medium text-gray-800 dark:text-gray-200">
                {{ t('admin.groups.asyncPricing.video.ruleOutputPlusInput') }}
              </span>
            </label>
          </div>

          <!-- Per-model supported resolution pricing table -->
          <div class="rounded-md border border-gray-200/80 bg-gray-50/50 p-2.5 dark:border-dark-700 dark:bg-dark-900/40">
            <div class="mb-2 text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('admin.groups.asyncPricing.modelOverrides.resolutionTableTitle') }}
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-xs">
                <thead>
                  <tr class="border-b border-gray-200/80 text-left text-gray-500 dark:border-dark-700 dark:text-gray-400">
                    <th class="w-16 pb-1.5 pr-2">
                      {{ t('admin.groups.asyncPricing.video.resolution') }}
                    </th>
                    <th class="pb-1.5 pr-2">
                      {{ t('admin.groups.asyncPricing.video.withoutVideoInputShort') }}
                    </th>
                    <th class="pb-1.5">
                      {{ t('admin.groups.asyncPricing.video.withVideoInputShort') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                  <tr
                    v-for="res in row.supportedResolutions"
                    :key="res"
                    :data-testid="`async-group-model-${row.model}-res-row-${res}`"
                  >
                    <td class="py-1.5 pr-2">
                      <span class="inline-flex rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] font-semibold uppercase text-gray-700 dark:bg-dark-700 dark:text-gray-200">
                        {{ res }}
                      </span>
                    </td>
                    <td class="py-1.5 pr-2">
                      <input
                        v-model="row.resolutions[res].without"
                        type="number"
                        min="0"
                        step="0.0001"
                        class="input py-1 font-mono text-xs"
                        :data-testid="`async-group-model-${row.model}-res-${res}-without`"
                        :placeholder="formatModelFallbackPlaceholder(row.without)"
                        @input="emitCurrentConfig"
                      />
                    </td>
                    <td class="py-1.5">
                      <input
                        v-model="row.resolutions[res].with"
                        type="number"
                        min="0"
                        step="0.0001"
                        class="input py-1 font-mono text-xs"
                        :data-testid="`async-group-model-${row.model}-res-${res}-with`"
                        :placeholder="formatModelFallbackPlaceholder(row.with)"
                        @input="emitCurrentConfig"
                      />
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Optional collapsible per-model fallback price (scoped strictly to this model) -->
          <div class="rounded-md border border-gray-200/70 bg-white dark:border-dark-700 dark:bg-dark-800/70">
            <button
              type="button"
              class="flex w-full items-center justify-between gap-2 px-2.5 py-1.5 text-left text-xs text-gray-600 hover:text-gray-900 dark:text-gray-300 dark:hover:text-white"
              :data-testid="`async-group-model-${row.model}-toggle-fallback`"
              @click="row.fallbackExpanded = !row.fallbackExpanded"
            >
              <span class="flex flex-wrap items-center gap-1.5">
                <span>{{ t('admin.groups.asyncPricing.video.fallbackTitle') }}</span>
                <span
                  v-if="row.without !== '' || row.with !== ''"
                  class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-700 dark:bg-dark-700 dark:text-gray-200"
                >
                  {{ row.without !== '' ? row.without : '-' }} / {{ row.with !== '' ? row.with : '-' }}
                </span>
              </span>
              <Icon
                name="chevronDown"
                size="xs"
                class="shrink-0 text-gray-400 transition-transform duration-200"
                :class="{ 'rotate-180': row.fallbackExpanded }"
              />
            </button>
            <div
              v-show="row.fallbackExpanded"
              class="space-y-2 border-t border-gray-100 px-2.5 py-2.5 dark:border-dark-700"
            >
              <p class="text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.groups.asyncPricing.video.fallbackHint') }}
              </p>
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label class="input-label text-xs">
                    {{ t('admin.groups.asyncPricing.video.fallbackWithoutLabel') }}
                  </label>
                  <input
                    v-model="row.without"
                    type="number"
                    min="0"
                    step="0.0001"
                    class="input py-1.5 font-mono text-xs"
                    :data-testid="`async-group-model-${row.model}-without`"
                    :placeholder="t('admin.groups.asyncPricing.video.enterPricePlaceholder')"
                    @input="emitCurrentConfig"
                  />
                </div>
                <div>
                  <label class="input-label text-xs">
                    {{ t('admin.groups.asyncPricing.video.fallbackWithLabel') }}
                  </label>
                  <input
                    v-model="row.with"
                    type="number"
                    min="0"
                    step="0.0001"
                    class="input py-1.5 font-mono text-xs"
                    :data-testid="`async-group-model-${row.model}-with`"
                    :placeholder="t('admin.groups.asyncPricing.video.enterPricePlaceholder')"
                    @input="emitCurrentConfig"
                  />
                </div>
              </div>
            </div>
          </div>
          </template>
        </div>
      </div>

      <!-- Async Audio Per-Model Cards -->
      <div v-else-if="platform === 'async_audio'" class="space-y-3">
        <div
          v-for="row in audioModelRows"
          :key="row.key"
          :class="[
            'space-y-3 rounded-lg border p-3.5 transition-colors',
            cardBorderClass(getAudioRowStatus(row))
          ]"
          :data-testid="`async-group-model-card-${row.model}`"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="inline-flex items-center rounded-md bg-lime-100 px-2.5 py-1 font-mono text-xs font-semibold text-lime-800 dark:bg-lime-900/40 dark:text-lime-200">
                {{ row.model }}
              </span>
              <span
                v-if="row.synced"
                class="inline-flex items-center rounded-full bg-sky-100 px-2 py-0.5 text-[11px] font-medium text-sky-700 dark:bg-sky-900/40 dark:text-sky-300"
                :title="row.accountNames.join(', ')"
                :data-testid="`async-group-model-accounts-${row.model}`"
              >
                {{
                  t('admin.groups.asyncPricing.sync.accountCountBadge', {
                    count: row.accountCount
                  })
                }}
              </span>
              <span
                v-else-if="showNotInAccountsBadge"
                class="inline-flex items-center rounded-full bg-gray-200 px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-300"
                :data-testid="`async-group-model-unmatched-${row.model}`"
              >
                {{ t('admin.groups.asyncPricing.sync.notInAccountsBadge') }}
              </span>
              <span
                :class="statusBadgeClass(getAudioRowStatus(row))"
                :data-testid="`async-group-model-status-${row.model}`"
                :data-status="getAudioRowStatus(row)"
              >
                {{ statusBadgeLabel(getAudioRowStatus(row)) }}
              </span>
            </div>

            <div class="flex items-center gap-1.5">
              <button
                v-if="getAudioRowStatus(row) !== 'unconfigured'"
                type="button"
                class="btn btn-secondary btn-xs text-gray-500"
                :data-testid="`async-group-model-${row.model}-clear`"
                @click="clearAudioModelPricing(row)"
              >
                {{ t('admin.groups.asyncPricing.video.clearModelPricing') }}
              </button>
              <button
                v-if="!row.synced"
                type="button"
                class="rounded px-2 py-1 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                :data-testid="`async-group-remove-model-${row.model}`"
                @click="removeAudioModelOverride(row.key)"
              >
                {{ t('admin.groups.asyncPricing.modelOverrides.remove') }}
              </button>
            </div>
          </div>

          <p
            v-if="row.synced && row.accountNames.length > 0"
            class="truncate text-[11px] text-gray-500 dark:text-gray-400"
            :title="row.accountNames.join(', ')"
          >
            {{
              t('admin.groups.asyncPricing.sync.supportedByAccounts', {
                names: row.accountNames.join(', ')
              })
            }}
          </p>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.audio.withoutVideoInputPrice') }}
              </label>
              <input
                v-model="row.without"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-audio-model-${row.model}-without`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.audio.withVideoInputPrice') }}
              </label>
              <input
                v-model="row.with"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-audio-model-${row.model}-with`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Async Image Per-Model Cards -->
      <div v-else class="space-y-3">
        <div
          v-for="row in imageModelRows"
          :key="row.key"
          :class="[
            'space-y-3 rounded-lg border p-3.5 transition-colors',
            cardBorderClass(getImageRowStatus(row))
          ]"
          :data-testid="`async-group-model-card-${row.model}`"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="inline-flex items-center rounded-md bg-yellow-100 px-2.5 py-1 font-mono text-xs font-semibold text-yellow-800 dark:bg-yellow-900/40 dark:text-yellow-200">
                {{ row.model }}
              </span>
              <span
                v-if="row.synced"
                class="inline-flex items-center rounded-full bg-sky-100 px-2 py-0.5 text-[11px] font-medium text-sky-700 dark:bg-sky-900/40 dark:text-sky-300"
                :title="row.accountNames.join(', ')"
                :data-testid="`async-group-model-accounts-${row.model}`"
              >
                {{
                  t('admin.groups.asyncPricing.sync.accountCountBadge', {
                    count: row.accountCount
                  })
                }}
              </span>
              <span
                v-else-if="showNotInAccountsBadge"
                class="inline-flex items-center rounded-full bg-gray-200 px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-300"
                :data-testid="`async-group-model-unmatched-${row.model}`"
              >
                {{ t('admin.groups.asyncPricing.sync.notInAccountsBadge') }}
              </span>
              <span
                :class="statusBadgeClass(getImageRowStatus(row))"
                :data-testid="`async-group-model-status-${row.model}`"
                :data-status="getImageRowStatus(row)"
              >
                {{ statusBadgeLabel(getImageRowStatus(row)) }}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-1.5">
              <button
                v-if="getImageModelReferencePreset(row.model)?.key === 'museImage20'"
                type="button"
                class="btn btn-secondary btn-xs"
                :data-testid="`async-group-model-${row.model}-preset-muse-image-20`"
                @click="applyModelImagePreset(row, 'museImage20')"
              >
                {{ t('admin.groups.asyncPricing.image.presetMuseImage20') }}
              </button>
              <button
                v-if="getImageRowStatus(row) !== 'unconfigured'"
                type="button"
                class="btn btn-secondary btn-xs text-gray-500"
                :data-testid="`async-group-model-${row.model}-clear`"
                @click="clearImageModelPricing(row)"
              >
                {{ t('admin.groups.asyncPricing.video.clearModelPricing') }}
              </button>
              <button
                v-if="!row.synced"
                type="button"
                class="rounded px-2 py-1 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                :data-testid="`async-group-remove-model-${row.model}`"
                @click="removeImageModelOverride(row.key)"
              >
                {{ t('admin.groups.asyncPricing.modelOverrides.remove') }}
              </button>
            </div>
          </div>

          <p
            v-if="row.synced && row.accountNames.length > 0"
            class="truncate text-[11px] text-gray-500 dark:text-gray-400"
            :title="row.accountNames.join(', ')"
          >
            {{
              t('admin.groups.asyncPricing.sync.supportedByAccounts', {
                names: row.accountNames.join(', ')
              })
            }}
          </p>

          <!-- Flat Per-Image Pricing Card (e.g. muse-image-2.0) -->
          <div
            v-if="isFlatPerImageModel(row.model)"
            class="grid grid-cols-1 gap-3 sm:grid-cols-2"
            :data-testid="`async-group-image-model-${row.model}-flat-pricing`"
          >
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.perImagePrice') }}
              </label>
              <input
                v-model="row.defaultPrice"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-default`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.optionalReferenceImagePrice') }}
              </label>
              <input
                v-model="row.reference"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-reference`"
                placeholder="0"
                @input="emitCurrentConfig"
              />
            </div>
            <p class="text-[11px] text-gray-500 dark:text-gray-400 sm:col-span-2">
              {{ t('admin.groups.asyncPricing.image.museImageFlatHint') }}
            </p>
          </div>

          <!-- Pixel-Tier & Layer Decomposition Pricing Card (e.g. seedream-5.5) -->
          <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.referenceImagePrice') }}
              </label>
              <input
                v-model="row.reference"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-reference`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.price1k') }}
              </label>
              <input
                v-model="row.price1k"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-1k`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.price2k') }}
              </label>
              <input
                v-model="row.price2k"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-2k`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.defaultPrice') }}
              </label>
              <input
                v-model="row.defaultPrice"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-default`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
            </div>
            <div class="sm:col-span-2">
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.image.layerPrice') }}
              </label>
              <input
                v-model="row.layerPrice"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                :data-testid="`async-group-image-model-${row.model}-layer`"
                :placeholder="t('admin.groups.asyncPricing.modelOverrides.enterPrice')"
                @input="emitCurrentConfig"
              />
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.groups.asyncPricing.image.layerPriceHint') }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom Toolbar: Manually Add Standard or Custom Model -->
    <div class="space-y-2 rounded-lg border border-gray-200 bg-white/80 p-3 dark:border-dark-600 dark:bg-dark-800/80">
      <div class="text-xs font-medium text-gray-700 dark:text-gray-300">
        {{ t('admin.groups.asyncPricing.modelOverrides.addToolbarTitle') }}
      </div>
      <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
        <div class="flex gap-2">
          <select
            v-model="selectedPresetModel"
            class="input flex-1 font-mono text-xs"
            data-testid="async-group-preset-model-select"
          >
            <option value="">
              {{ t('admin.groups.asyncPricing.modelOverrides.presetPlaceholder') }}
            </option>
            <option
              v-for="model in presetModels"
              :key="model"
              :value="model"
              :disabled="existingModelNames.has(model)"
            >
              {{ model }}
            </option>
          </select>
          <button
            type="button"
            class="btn btn-secondary btn-sm shrink-0"
            :disabled="!selectedPresetModel"
            data-testid="async-group-add-preset-model"
            @click="addPresetModelOverride"
          >
            {{ t('admin.groups.asyncPricing.modelOverrides.addPreset') }}
          </button>
        </div>
        <div class="flex gap-2">
          <input
            v-model="customModelDraft"
            type="text"
            class="input flex-1 font-mono text-xs"
            data-testid="async-group-custom-model-input"
            :placeholder="t('admin.groups.asyncPricing.modelOverrides.customModelPlaceholder')"
            @keydown.enter.prevent="addCustomModelOverride"
          />
          <button
            type="button"
            class="btn btn-secondary btn-sm shrink-0"
            :disabled="!customModelDraft.trim()"
            data-testid="async-group-add-custom-model"
            @click="addCustomModelOverride"
          >
            {{ t('admin.groups.asyncPricing.modelOverrides.addCustom') }}
          </button>
        </div>
      </div>

      <p v-if="duplicateModelError" class="text-xs text-amber-600 dark:text-amber-400">
        {{ t('admin.groups.asyncPricing.modelOverrides.duplicateModelHint') }}
      </p>
    </div>

    <!-- Collapsible Legacy Global Fallback Pricing (ONLY shown if historical data already has it) -->
    <div
      v-if="hasLegacyGlobalPricing"
      class="rounded-lg border border-amber-300/90 bg-amber-50/70 dark:border-amber-800/60 dark:bg-amber-950/20"
      data-testid="async-group-legacy-global-pricing"
    >
      <div class="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5">
        <button
          type="button"
          class="flex flex-1 items-center gap-2 text-left"
          data-testid="async-group-toggle-legacy-global-pricing"
          @click="legacyGlobalExpanded = !legacyGlobalExpanded"
        >
          <Icon name="exclamationTriangle" size="xs" class="shrink-0 text-amber-600 dark:text-amber-400" />
          <span class="text-xs font-medium text-amber-900 dark:text-amber-200">
            {{ t('admin.groups.asyncPricing.legacyGlobal.title') }}
          </span>
          <span class="rounded-full bg-amber-200/80 px-1.5 py-0.5 text-[10px] font-semibold text-amber-900 dark:bg-amber-900/50 dark:text-amber-200">
            {{ t('admin.groups.asyncPricing.legacyGlobal.deprecatedBadge') }}
          </span>
          <Icon
            name="chevronDown"
            size="xs"
            class="ml-auto text-amber-600 transition-transform duration-200 dark:text-amber-400"
            :class="{ 'rotate-180': legacyGlobalExpanded }"
          />
        </button>
        <button
          type="button"
          class="rounded border border-red-200 bg-white px-2 py-1 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:border-red-900/50 dark:bg-dark-800 dark:text-red-400 dark:hover:bg-red-900/20"
          data-testid="async-group-clear-legacy-global-pricing"
          @click="clearLegacyGlobalPricing"
        >
          {{ t('admin.groups.asyncPricing.legacyGlobal.clearButton') }}
        </button>
      </div>

      <div
        v-show="legacyGlobalExpanded"
        class="space-y-3 border-t border-amber-200/80 px-3.5 py-3 dark:border-amber-900/40"
      >
        <p class="text-xs text-amber-800 dark:text-amber-300">
          {{ t('admin.groups.asyncPricing.legacyGlobal.warning') }}
        </p>

        <!-- Legacy Video Global Pricing -->
        <template v-if="platform === 'async_video'">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.video.withoutVideoInputPrice') }}
              </label>
              <input
                v-model="legacyVideoGlobal.without"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                data-testid="async-group-legacy-video-without"
                @input="emitCurrentConfig"
              />
            </div>
            <div>
              <label class="input-label text-xs">
                {{ t('admin.groups.asyncPricing.video.withVideoInputPrice') }}
              </label>
              <input
                v-model="legacyVideoGlobal.with"
                type="number"
                min="0"
                step="0.0001"
                class="input py-1.5 font-mono text-xs"
                data-testid="async-group-legacy-video-with"
                @input="emitCurrentConfig"
              />
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-xs">
              <thead>
                <tr class="border-b border-amber-200/70 text-left text-amber-800/80 dark:border-amber-900/40 dark:text-amber-300">
                  <th class="w-16 pb-1.5 pr-2">
                    {{ t('admin.groups.asyncPricing.video.resolution') }}
                  </th>
                  <th class="pb-1.5 pr-2">
                    {{ t('admin.groups.asyncPricing.video.withoutVideoInputShort') }}
                  </th>
                  <th class="pb-1.5">
                    {{ t('admin.groups.asyncPricing.video.withVideoInputShort') }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-amber-200/50 dark:divide-amber-900/30">
                <tr v-for="res in ASYNC_VIDEO_RESOLUTIONS" :key="res">
                  <td class="py-1.5 pr-2">
                    <span class="inline-flex rounded bg-amber-100 px-1.5 py-0.5 font-mono text-[11px] font-semibold uppercase text-amber-900 dark:bg-amber-900/40 dark:text-amber-200">
                      {{ res }}
                    </span>
                  </td>
                  <td class="py-1.5 pr-2">
                    <input
                      v-model="legacyVideoGlobal.resolutions[res].without"
                      type="number"
                      min="0"
                      step="0.0001"
                      class="input py-1 font-mono text-xs"
                      :data-testid="`async-group-legacy-video-res-${res}-without`"
                      @input="emitCurrentConfig"
                    />
                  </td>
                  <td class="py-1.5">
                    <input
                      v-model="legacyVideoGlobal.resolutions[res].with"
                      type="number"
                      min="0"
                      step="0.0001"
                      class="input py-1 font-mono text-xs"
                      :data-testid="`async-group-legacy-video-res-${res}-with`"
                      @input="emitCurrentConfig"
                    />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <!-- Legacy Audio Global Pricing -->
        <div v-else-if="platform === 'async_audio'" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.audio.withoutVideoInputPrice') }}
            </label>
            <input
              v-model="legacyAudioGlobal.without"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-audio-without"
              @input="emitCurrentConfig"
            />
          </div>
          <div>
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.audio.withVideoInputPrice') }}
            </label>
            <input
              v-model="legacyAudioGlobal.with"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-audio-with"
              @input="emitCurrentConfig"
            />
          </div>
        </div>

        <!-- Legacy Image Global Pricing -->
        <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.image.referenceImagePrice') }}
            </label>
            <input
              v-model="legacyImageGlobal.reference"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-image-reference"
              @input="emitCurrentConfig"
            />
          </div>
          <div>
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.image.price1k') }}
            </label>
            <input
              v-model="legacyImageGlobal.price1k"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-image-1k"
              @input="emitCurrentConfig"
            />
          </div>
          <div>
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.image.price2k') }}
            </label>
            <input
              v-model="legacyImageGlobal.price2k"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-image-2k"
              @input="emitCurrentConfig"
            />
          </div>
          <div>
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.image.defaultPrice') }}
            </label>
            <input
              v-model="legacyImageGlobal.defaultPrice"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-image-default"
              @input="emitCurrentConfig"
            />
          </div>
          <div class="sm:col-span-2">
            <label class="input-label text-xs">
              {{ t('admin.groups.asyncPricing.image.layerPrice') }}
            </label>
            <input
              v-model="legacyImageGlobal.layerPrice"
              type="number"
              min="0"
              step="0.0001"
              class="input py-1.5 font-mono text-xs"
              data-testid="async-group-legacy-image-layer"
              @input="emitCurrentConfig"
            />
            <p class="mt-1 text-[11px] text-amber-800/80 dark:text-amber-300/80">
              {{ t('admin.groups.asyncPricing.image.layerPriceHint') }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import {
  canonicalizeAsyncModelName,
  getDefaultAsyncUpstreamModel
} from '@/composables/useModelWhitelist'
import type {
  AsyncAudioPricing,
  AsyncGroupAccountModelItem,
  AsyncGroupPricingConfig,
  AsyncImagePricing,
  AsyncMediaPlatform,
  AsyncVideoBillingMode,
  AsyncVideoInputDurationRule,
  AsyncVideoPricing,
  AsyncVideoResolution,
  AsyncVideoResolutionPricing
} from '@/types'
import {
  ASYNC_VIDEO_RESOLUTIONS,
  MUSE_IMAGE_20_IMAGE_PRICING_PRESET,
  MUSE_VIDEO_20_VIDEO_PRICING_PRESET,
  SEEDANCE_26_FLASH_VIDEO_PRICING_PRESET,
  SEEDANCE_26_VIDEO_PRICING_PRESET,
  getAsyncPresetModels,
  getDefaultVideoDurationRule,
  getImageModelReferencePreset,
  getVideoModelReferencePreset,
  getVideoModelSupportedResolutions,
  getVideoModelTokenPricingPreset,
  isFlatPerImageModel,
  isValidOptionalNonNegativeValue,
  parseOptionalNonNegativeNumber,
  resolveVideoBillingMode
} from './asyncGroupPricing'

let sectionUidCounter = 0

type NumericInput = string | number
type RowPricingStatus = 'configured' | 'partial' | 'unconfigured'
type ResolutionDraftMap = Record<AsyncVideoResolution, { without: NumericInput; with: NumericInput }>

interface SyncRowMeta {
  synced: boolean
  accountCount: number
  accountNames: string[]
  upstreamModel: string
}

interface VideoModelRow extends SyncRowMeta {
  key: string
  model: string
  billingMode: AsyncVideoBillingMode
  without: NumericInput
  with: NumericInput
  rule: AsyncVideoInputDurationRule
  supportedResolutions: AsyncVideoResolution[]
  resolutions: ResolutionDraftMap
  tokenWithout: NumericInput
  tokenWith: NumericInput
  tokenResolutions: ResolutionDraftMap
  fallbackExpanded: boolean
}

interface AudioModelRow extends SyncRowMeta {
  key: string
  model: string
  without: NumericInput
  with: NumericInput
}

interface ImageModelRow extends SyncRowMeta {
  key: string
  model: string
  reference: NumericInput
  price1k: NumericInput
  price2k: NumericInput
  layerPrice: NumericInput
  defaultPrice: NumericInput
}

interface Props {
  platform: AsyncMediaPlatform
  modelValue?: AsyncGroupPricingConfig | null
  groupId?: number | null
  syncedModels?: AsyncGroupAccountModelItem[]
  syncedAccountCount?: number
  loadingSyncedModels?: boolean
  syncError?: string | null
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  groupId: null,
  syncedModels: () => [],
  syncedAccountCount: 0,
  loadingSyncedModels: false,
  syncError: null
})

const emit = defineEmits<{
  'update:modelValue': [value: AsyncGroupPricingConfig]
  'refresh-models': []
}>()

const { t } = useI18n()

const instanceId = `async-group-pricing-${++sectionUidCounter}`
let rowKeyCounter = 0
const nextRowKey = () => `${instanceId}-row-${++rowKeyCounter}`

function createEmptyResolutionDrafts(): ResolutionDraftMap {
  return {
    '480p': { without: '', with: '' },
    '720p': { without: '', with: '' },
    '1080p': { without: '', with: '' },
    '4k': { without: '', with: '' }
  }
}

function hydrateResolutionDrafts(
  source?: Partial<Record<AsyncVideoResolution, AsyncVideoResolutionPricing>>,
  mode: AsyncVideoBillingMode = 'per_second'
): ResolutionDraftMap {
  const drafts = createEmptyResolutionDrafts()
  if (!source) return drafts
  for (const res of ASYNC_VIDEO_RESOLUTIONS) {
    const entry = source[res]
    if (!entry) continue
    const withoutVal =
      mode === 'per_token'
        ? parseOptionalNonNegativeNumber(entry.without_video_input_price_per_million_tokens)
        : parseOptionalNonNegativeNumber(entry.without_video_input_price_per_sec)
    const withVal =
      mode === 'per_token'
        ? parseOptionalNonNegativeNumber(entry.with_video_input_price_per_million_tokens)
        : parseOptionalNonNegativeNumber(entry.with_video_input_price_per_sec)
    drafts[res].without = withoutVal !== undefined ? withoutVal : ''
    drafts[res].with = withVal !== undefined ? withVal : ''
  }
  return drafts
}

function serializeResolutionDrafts(
  drafts: ResolutionDraftMap,
  resolutions: readonly AsyncVideoResolution[] = ASYNC_VIDEO_RESOLUTIONS,
  mode: AsyncVideoBillingMode = 'per_second'
): Partial<Record<AsyncVideoResolution, AsyncVideoResolutionPricing>> | undefined {
  const result: Partial<Record<AsyncVideoResolution, AsyncVideoResolutionPricing>> = {}
  for (const res of resolutions) {
    const withoutVal = parseOptionalNonNegativeNumber(drafts[res].without)
    const withVal = parseOptionalNonNegativeNumber(drafts[res].with)
    if (withoutVal !== undefined || withVal !== undefined) {
      const entry: AsyncVideoResolutionPricing = {}
      if (mode === 'per_token') {
        if (withoutVal !== undefined) {
          entry.without_video_input_price_per_million_tokens = withoutVal
        }
        if (withVal !== undefined) {
          entry.with_video_input_price_per_million_tokens = withVal
        }
      } else {
        if (withoutVal !== undefined) entry.without_video_input_price_per_sec = withoutVal
        if (withVal !== undefined) entry.with_video_input_price_per_sec = withVal
      }
      result[res] = entry
    }
  }
  return Object.keys(result).length > 0 ? result : undefined
}

const videoModelRows = ref<VideoModelRow[]>([])
const audioModelRows = ref<AudioModelRow[]>([])
const imageModelRows = ref<ImageModelRow[]>([])

const hasLegacyGlobalPricing = ref(false)
const legacyGlobalExpanded = ref(false)

const legacyVideoGlobal = reactive<{
  without: NumericInput
  with: NumericInput
  rule: AsyncVideoInputDurationRule
  resolutions: ResolutionDraftMap
}>({
  without: '',
  with: '',
  rule: 'output_only',
  resolutions: createEmptyResolutionDrafts()
})

const legacyAudioGlobal = reactive<{
  without: NumericInput
  with: NumericInput
}>({
  without: '',
  with: ''
})

const legacyImageGlobal = reactive<{
  reference: NumericInput
  price1k: NumericInput
  price2k: NumericInput
  layerPrice: NumericInput
  defaultPrice: NumericInput
}>({
  reference: '',
  price1k: '',
  price2k: '',
  layerPrice: '',
  defaultPrice: ''
})

const selectedPresetModel = ref('')
const customModelDraft = ref('')
const duplicateModelError = ref(false)

let lastEmittedSignature: string | null = null
let lastHydratedPlatform: AsyncMediaPlatform | null = null
let lastHydratedGroupId: number | null = null

const isEditGroupMode = computed(() => props.groupId != null)
const showNotInAccountsBadge = computed(
  () => isEditGroupMode.value && !props.loadingSyncedModels && !props.syncError
)

const sectionThemeClass = computed(() => {
  if (props.platform === 'async_video') {
    return 'border-fuchsia-200/80 bg-fuchsia-50/30 dark:border-fuchsia-900/40 dark:bg-fuchsia-950/10'
  }
  if (props.platform === 'async_audio') {
    return 'border-lime-200/80 bg-lime-50/30 dark:border-lime-900/40 dark:bg-lime-950/10'
  }
  return 'border-yellow-200/80 bg-yellow-50/30 dark:border-yellow-900/40 dark:bg-yellow-950/10'
})

const sectionTestId = computed(() => {
  if (props.platform === 'async_video') return 'async-group-video-pricing-section'
  if (props.platform === 'async_audio') return 'async-group-audio-pricing-section'
  return 'async-group-image-pricing-section'
})

const sectionTitle = computed(() => {
  if (props.platform === 'async_video') return t('admin.groups.asyncPricing.video.title')
  if (props.platform === 'async_audio') return t('admin.groups.asyncPricing.audio.title')
  return t('admin.groups.asyncPricing.image.title')
})

const sectionDescription = computed(() => {
  if (props.platform === 'async_video') return t('admin.groups.asyncPricing.video.description')
  if (props.platform === 'async_audio') return t('admin.groups.asyncPricing.audio.description')
  return t('admin.groups.asyncPricing.image.description')
})

const countBadgeClass = computed(() => {
  if (props.platform === 'async_video') {
    return 'bg-fuchsia-100 text-fuchsia-700 dark:bg-fuchsia-900/40 dark:text-fuchsia-300'
  }
  if (props.platform === 'async_audio') {
    return 'bg-lime-100 text-lime-700 dark:bg-lime-900/40 dark:text-lime-300'
  }
  return 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/40 dark:text-yellow-300'
})

const presetModels = computed(() => getAsyncPresetModels(props.platform))

const totalModelRowCount = computed(() => {
  if (props.platform === 'async_video') return videoModelRows.value.length
  if (props.platform === 'async_audio') return audioModelRows.value.length
  return imageModelRows.value.length
})

const existingModelNames = computed(() => {
  if (props.platform === 'async_video') {
    return new Set(videoModelRows.value.map((r) => r.model))
  }
  if (props.platform === 'async_audio') {
    return new Set(audioModelRows.value.map((r) => r.model))
  }
  return new Set(imageModelRows.value.map((r) => r.model))
})

function getVideoRowStatus(row: VideoModelRow): RowPricingStatus {
  const isToken = row.billingMode === 'per_token'
  const baseWithout = isToken ? row.tokenWithout : row.without
  const baseWith = isToken ? row.tokenWith : row.with
  const resMap = isToken ? row.tokenResolutions : row.resolutions

  const hasFallbackWithout = parseOptionalNonNegativeNumber(baseWithout) !== undefined
  const hasFallbackWith = parseOptionalNonNegativeNumber(baseWith) !== undefined
  let anyPrice = hasFallbackWithout || hasFallbackWith
  let allCovered = row.supportedResolutions.length > 0

  for (const res of row.supportedResolutions) {
    const resWithout = parseOptionalNonNegativeNumber(resMap[res].without)
    const resWith = parseOptionalNonNegativeNumber(resMap[res].with)
    if (resWithout !== undefined || resWith !== undefined) {
      anyPrice = true
    }
    const coveredWithout = resWithout !== undefined || hasFallbackWithout
    const coveredWith = resWith !== undefined || hasFallbackWith
    if (!coveredWithout || !coveredWith) {
      allCovered = false
    }
  }

  if (!anyPrice) return 'unconfigured'
  return allCovered ? 'configured' : 'partial'
}

function getAudioRowStatus(row: AudioModelRow): RowPricingStatus {
  const hasWithout = parseOptionalNonNegativeNumber(row.without) !== undefined
  const hasWith = parseOptionalNonNegativeNumber(row.with) !== undefined
  if (!hasWithout && !hasWith) return 'unconfigured'
  if (hasWithout && hasWith) return 'configured'
  return 'partial'
}

function getImageRowStatus(row: ImageModelRow): RowPricingStatus {
  const hasRef = parseOptionalNonNegativeNumber(row.reference) !== undefined
  const hasDefault = parseOptionalNonNegativeNumber(row.defaultPrice) !== undefined
  if (isFlatPerImageModel(row.model)) {
    if (!hasDefault && !hasRef) return 'unconfigured'
    return hasDefault ? 'configured' : 'partial'
  }
  const has1k = parseOptionalNonNegativeNumber(row.price1k) !== undefined
  const has2k = parseOptionalNonNegativeNumber(row.price2k) !== undefined
  const hasLayer = parseOptionalNonNegativeNumber(row.layerPrice) !== undefined
  if (!hasRef && !has1k && !has2k && !hasLayer && !hasDefault) return 'unconfigured'
  if (hasDefault || (has1k && has2k)) return 'configured'
  return 'partial'
}

const unpricedSyncedCount = computed(() => {
  if (props.platform === 'async_video') {
    return videoModelRows.value.filter(
      (row) => row.synced && getVideoRowStatus(row) !== 'configured'
    ).length
  }
  if (props.platform === 'async_audio') {
    return audioModelRows.value.filter(
      (row) => row.synced && getAudioRowStatus(row) !== 'configured'
    ).length
  }
  return imageModelRows.value.filter(
    (row) => row.synced && getImageRowStatus(row) !== 'configured'
  ).length
})

function cardBorderClass(status: RowPricingStatus): string {
  if (status === 'unconfigured') {
    return 'border-orange-300/90 bg-white dark:border-orange-800/70 dark:bg-dark-800'
  }
  if (status === 'partial') {
    return 'border-amber-300/90 bg-white dark:border-amber-800/70 dark:bg-dark-800'
  }
  return 'border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800'
}

function statusBadgeClass(status: RowPricingStatus): string {
  if (status === 'configured') {
    return 'inline-flex items-center rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
  }
  if (status === 'partial') {
    return 'inline-flex items-center rounded-full bg-amber-100 px-2 py-0.5 text-[11px] font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
  }
  return 'inline-flex items-center rounded-full border border-orange-300 bg-orange-50 px-2 py-0.5 text-[11px] font-semibold text-orange-700 dark:border-orange-800 dark:bg-orange-950/50 dark:text-orange-300'
}

function statusBadgeLabel(status: RowPricingStatus): string {
  if (status === 'configured') return t('admin.groups.asyncPricing.status.configured')
  if (status === 'partial') return t('admin.groups.asyncPricing.status.partial')
  return t('admin.groups.asyncPricing.status.unconfigured')
}

function formatModelFallbackPlaceholder(fallbackValue: NumericInput): string {
  const parsed = parseOptionalNonNegativeNumber(fallbackValue)
  if (parsed !== undefined) {
    return t('admin.groups.asyncPricing.video.inheritModelFallback', { price: parsed })
  }
  return t('admin.groups.asyncPricing.video.enterPricePlaceholder')
}

function resetLegacyGlobalState(): void {
  hasLegacyGlobalPricing.value = false
  legacyGlobalExpanded.value = false
  legacyVideoGlobal.without = ''
  legacyVideoGlobal.with = ''
  legacyVideoGlobal.rule = 'output_only'
  legacyVideoGlobal.resolutions = createEmptyResolutionDrafts()
  legacyAudioGlobal.without = ''
  legacyAudioGlobal.with = ''
  legacyImageGlobal.reference = ''
  legacyImageGlobal.price1k = ''
  legacyImageGlobal.price2k = ''
  legacyImageGlobal.layerPrice = ''
  legacyImageGlobal.defaultPrice = ''
}

function hydrateState(
  platform: AsyncMediaPlatform,
  config: AsyncGroupPricingConfig | null | undefined
): void {
  selectedPresetModel.value = ''
  customModelDraft.value = ''
  duplicateModelError.value = false
  resetLegacyGlobalState()

  if (platform === 'async_video') {
    const vp = config?.video_pricing
    const legacyWithout = parseOptionalNonNegativeNumber(vp?.without_video_input_price_per_sec)
    const legacyWith = parseOptionalNonNegativeNumber(vp?.with_video_input_price_per_sec)
    const legacyRes = hydrateResolutionDrafts(vp?.resolution_prices)
    const hasLegacyRes = ASYNC_VIDEO_RESOLUTIONS.some(
      (res) => legacyRes[res].without !== '' || legacyRes[res].with !== ''
    )
    if (legacyWithout !== undefined || legacyWith !== undefined || hasLegacyRes) {
      hasLegacyGlobalPricing.value = true
      legacyVideoGlobal.without = legacyWithout !== undefined ? legacyWithout : ''
      legacyVideoGlobal.with = legacyWith !== undefined ? legacyWith : ''
      legacyVideoGlobal.rule =
        vp?.video_input_duration_rule === 'output_plus_input' ? 'output_plus_input' : 'output_only'
      legacyVideoGlobal.resolutions = legacyRes
    }

    const modelEntries = config?.video_model_prices ? Object.entries(config.video_model_prices) : []
    const deduped = new Map<string, AsyncVideoPricing>()
    for (const [rawModel, mp] of modelEntries) {
      const canonical = canonicalizeAsyncModelName(rawModel)
      if (!canonical) continue
      // 若同时存在别名和标准名，标准名优先
      if (!deduped.has(canonical) || rawModel.trim() === canonical) {
        deduped.set(canonical, mp)
      }
    }

    videoModelRows.value = Array.from(deduped.entries()).map(([model, mp]) => {
      const billingMode = resolveVideoBillingMode(mp)
      const withoutVal = parseOptionalNonNegativeNumber(mp?.without_video_input_price_per_sec)
      const withVal = parseOptionalNonNegativeNumber(mp?.with_video_input_price_per_sec)
      const tokenWithoutVal = parseOptionalNonNegativeNumber(
        mp?.without_video_input_price_per_million_tokens
      )
      const tokenWithVal = parseOptionalNonNegativeNumber(
        mp?.with_video_input_price_per_million_tokens
      )
      return {
        key: nextRowKey(),
        model,
        billingMode,
        without: withoutVal !== undefined ? withoutVal : '',
        with: withVal !== undefined ? withVal : '',
        rule: getDefaultVideoDurationRule(model, mp?.video_input_duration_rule),
        supportedResolutions: getVideoModelSupportedResolutions(model),
        resolutions: hydrateResolutionDrafts(mp?.resolution_prices, 'per_second'),
        tokenWithout: tokenWithoutVal !== undefined ? tokenWithoutVal : '',
        tokenWith: tokenWithVal !== undefined ? tokenWithVal : '',
        tokenResolutions: hydrateResolutionDrafts(mp?.resolution_prices, 'per_token'),
        fallbackExpanded: withoutVal !== undefined || withVal !== undefined,
        synced: false,
        accountCount: 0,
        accountNames: [],
        upstreamModel: getDefaultAsyncUpstreamModel(model)
      }
    })
    audioModelRows.value = []
    imageModelRows.value = []
    return
  }

  if (platform === 'async_audio') {
    const ap = config?.audio_pricing
    const legacyWithout = parseOptionalNonNegativeNumber(ap?.without_video_input_price_per_sec)
    const legacyWith = parseOptionalNonNegativeNumber(ap?.with_video_input_price_per_sec)
    if (legacyWithout !== undefined || legacyWith !== undefined) {
      hasLegacyGlobalPricing.value = true
      legacyAudioGlobal.without = legacyWithout !== undefined ? legacyWithout : ''
      legacyAudioGlobal.with = legacyWith !== undefined ? legacyWith : ''
    }

    const modelEntries = config?.audio_model_prices ? Object.entries(config.audio_model_prices) : []
    audioModelRows.value = modelEntries
      .map(([rawModel, mp]) => {
        const model = canonicalizeAsyncModelName(rawModel)
        const withoutVal = parseOptionalNonNegativeNumber(mp?.without_video_input_price_per_sec)
        const withVal = parseOptionalNonNegativeNumber(mp?.with_video_input_price_per_sec)
        return {
          key: nextRowKey(),
          model,
          without: withoutVal !== undefined ? withoutVal : '',
          with: withVal !== undefined ? withVal : '',
          synced: false,
          accountCount: 0,
          accountNames: [],
          upstreamModel: getDefaultAsyncUpstreamModel(model)
        }
      })
      .filter((row) => Boolean(row.model))
    videoModelRows.value = []
    imageModelRows.value = []
    return
  }

  const ip = config?.image_pricing
  const legacyRef = parseOptionalNonNegativeNumber(ip?.reference_image_price)
  const legacy1k = parseOptionalNonNegativeNumber(ip?.price_1k)
  const legacy2k = parseOptionalNonNegativeNumber(ip?.price_2k)
  const legacyLayer = parseOptionalNonNegativeNumber(ip?.layer_price)
  const legacyDefault = parseOptionalNonNegativeNumber(ip?.default_price)
  if (
    legacyRef !== undefined ||
    legacy1k !== undefined ||
    legacy2k !== undefined ||
    legacyLayer !== undefined ||
    legacyDefault !== undefined
  ) {
    hasLegacyGlobalPricing.value = true
    legacyImageGlobal.reference = legacyRef !== undefined ? legacyRef : ''
    legacyImageGlobal.price1k = legacy1k !== undefined ? legacy1k : ''
    legacyImageGlobal.price2k = legacy2k !== undefined ? legacy2k : ''
    legacyImageGlobal.layerPrice = legacyLayer !== undefined ? legacyLayer : ''
    legacyImageGlobal.defaultPrice = legacyDefault !== undefined ? legacyDefault : ''
  }

  const modelEntries = config?.image_model_prices ? Object.entries(config.image_model_prices) : []
  imageModelRows.value = modelEntries
    .map(([rawModel, mp]) => {
      const model = canonicalizeAsyncModelName(rawModel)
      const refVal = parseOptionalNonNegativeNumber(mp?.reference_image_price)
      const p1k = parseOptionalNonNegativeNumber(mp?.price_1k)
      const p2k = parseOptionalNonNegativeNumber(mp?.price_2k)
      const layerVal = parseOptionalNonNegativeNumber(mp?.layer_price)
      const defVal = parseOptionalNonNegativeNumber(mp?.default_price)
      return {
        key: nextRowKey(),
        model,
        reference: refVal !== undefined ? refVal : '',
        price1k: p1k !== undefined ? p1k : '',
        price2k: p2k !== undefined ? p2k : '',
        layerPrice: layerVal !== undefined ? layerVal : '',
        defaultPrice: defVal !== undefined ? defVal : '',
        synced: false,
        accountCount: 0,
        accountNames: [],
        upstreamModel: getDefaultAsyncUpstreamModel(model)
      }
    })
    .filter((row) => Boolean(row.model))
  videoModelRows.value = []
  audioModelRows.value = []
}

function reconcileSyncedModels(): void {
  const incoming = props.syncedModels ?? []

  if (props.platform === 'async_video') {
    const existingByModel = new Map<string, VideoModelRow>()
    for (const row of videoModelRows.value) {
      existingByModel.set(row.model, row)
    }

    const syncedSet = new Set<string>()
    const nextSyncedRows: VideoModelRow[] = []

    for (const item of incoming) {
      const model = canonicalizeAsyncModelName(item.model)
      if (!model || syncedSet.has(model)) continue
      syncedSet.add(model)

      const supportedResolutions = getVideoModelSupportedResolutions(model, item.resolutions)
      const existing = existingByModel.get(model)
      if (existing) {
        existing.synced = true
        existing.accountCount = item.account_count
        existing.accountNames = Array.isArray(item.account_names) ? [...item.account_names] : []
        existing.upstreamModel = item.upstream_model || getDefaultAsyncUpstreamModel(model)
        existing.supportedResolutions = supportedResolutions
        nextSyncedRows.push(existing)
      } else {
        nextSyncedRows.push({
          key: nextRowKey(),
          model,
          billingMode: 'per_second',
          without: '',
          with: '',
          rule: getDefaultVideoDurationRule(model, item.default_duration_rule),
          supportedResolutions,
          resolutions: createEmptyResolutionDrafts(),
          tokenWithout: '',
          tokenWith: '',
          tokenResolutions: createEmptyResolutionDrafts(),
          fallbackExpanded: false,
          synced: true,
          accountCount: item.account_count,
          accountNames: Array.isArray(item.account_names) ? [...item.account_names] : [],
          upstreamModel: item.upstream_model || getDefaultAsyncUpstreamModel(model)
        })
      }
    }

    const nextOtherRows: VideoModelRow[] = []
    for (const row of videoModelRows.value) {
      if (syncedSet.has(row.model)) continue
      // 曾经自动同步进来、尚未配置任何价格的模型，若账号不再包含则直接移除空卡片
      if (row.synced && getVideoRowStatus(row) === 'unconfigured') {
        continue
      }
      row.synced = false
      row.accountCount = 0
      row.accountNames = []
      nextOtherRows.push(row)
    }

    videoModelRows.value = [...nextSyncedRows, ...nextOtherRows]
    return
  }

  if (props.platform === 'async_audio') {
    const existingByModel = new Map<string, AudioModelRow>()
    for (const row of audioModelRows.value) {
      existingByModel.set(row.model, row)
    }

    const syncedSet = new Set<string>()
    const nextSyncedRows: AudioModelRow[] = []

    for (const item of incoming) {
      const model = canonicalizeAsyncModelName(item.model)
      if (!model || syncedSet.has(model)) continue
      syncedSet.add(model)

      const existing = existingByModel.get(model)
      if (existing) {
        existing.synced = true
        existing.accountCount = item.account_count
        existing.accountNames = Array.isArray(item.account_names) ? [...item.account_names] : []
        existing.upstreamModel = item.upstream_model || getDefaultAsyncUpstreamModel(model)
        nextSyncedRows.push(existing)
      } else {
        nextSyncedRows.push({
          key: nextRowKey(),
          model,
          without: '',
          with: '',
          synced: true,
          accountCount: item.account_count,
          accountNames: Array.isArray(item.account_names) ? [...item.account_names] : [],
          upstreamModel: item.upstream_model || getDefaultAsyncUpstreamModel(model)
        })
      }
    }

    const nextOtherRows: AudioModelRow[] = []
    for (const row of audioModelRows.value) {
      if (syncedSet.has(row.model)) continue
      if (row.synced && getAudioRowStatus(row) === 'unconfigured') {
        continue
      }
      row.synced = false
      row.accountCount = 0
      row.accountNames = []
      nextOtherRows.push(row)
    }

    audioModelRows.value = [...nextSyncedRows, ...nextOtherRows]
    return
  }

  const existingByModel = new Map<string, ImageModelRow>()
  for (const row of imageModelRows.value) {
    existingByModel.set(row.model, row)
  }

  const syncedSet = new Set<string>()
  const nextSyncedRows: ImageModelRow[] = []

  for (const item of incoming) {
    const model = canonicalizeAsyncModelName(item.model)
    if (!model || syncedSet.has(model)) continue
    syncedSet.add(model)

    const existing = existingByModel.get(model)
    if (existing) {
      existing.synced = true
      existing.accountCount = item.account_count
      existing.accountNames = Array.isArray(item.account_names) ? [...item.account_names] : []
      existing.upstreamModel = item.upstream_model || getDefaultAsyncUpstreamModel(model)
      nextSyncedRows.push(existing)
    } else {
      nextSyncedRows.push({
        key: nextRowKey(),
        model,
        reference: '',
        price1k: '',
        price2k: '',
        layerPrice: '',
        defaultPrice: '',
        synced: true,
        accountCount: item.account_count,
        accountNames: Array.isArray(item.account_names) ? [...item.account_names] : [],
        upstreamModel: item.upstream_model || getDefaultAsyncUpstreamModel(model)
      })
    }
  }

  const nextOtherRows: ImageModelRow[] = []
  for (const row of imageModelRows.value) {
    if (syncedSet.has(row.model)) continue
    if (row.synced && getImageRowStatus(row) === 'unconfigured') {
      continue
    }
    row.synced = false
    row.accountCount = 0
    row.accountNames = []
    nextOtherRows.push(row)
  }

  imageModelRows.value = [...nextSyncedRows, ...nextOtherRows]
}

function buildConfigFromState(): AsyncGroupPricingConfig {
  if (props.platform === 'async_video') {
    let legacyVideoPricing: AsyncVideoPricing | undefined
    if (hasLegacyGlobalPricing.value) {
      const legacyWithout = parseOptionalNonNegativeNumber(legacyVideoGlobal.without)
      const legacyWith = parseOptionalNonNegativeNumber(legacyVideoGlobal.with)
      const legacyRes = serializeResolutionDrafts(legacyVideoGlobal.resolutions)
      if (legacyWithout !== undefined || legacyWith !== undefined || legacyRes) {
        legacyVideoPricing = {
          video_input_duration_rule: legacyVideoGlobal.rule
        }
        if (legacyWithout !== undefined) {
          legacyVideoPricing.without_video_input_price_per_sec = legacyWithout
        }
        if (legacyWith !== undefined) {
          legacyVideoPricing.with_video_input_price_per_sec = legacyWith
        }
        if (legacyRes) {
          legacyVideoPricing.resolution_prices = legacyRes
        }
      }
    }

    const modelPrices: Record<string, AsyncVideoPricing> = {}
    for (const row of videoModelRows.value) {
      const modelKey = canonicalizeAsyncModelName(row.model)
      if (!modelKey) continue

      if (row.billingMode === 'per_token') {
        const rowTokenWithout = parseOptionalNonNegativeNumber(row.tokenWithout)
        const rowTokenWith = parseOptionalNonNegativeNumber(row.tokenWith)
        const rowTokenRes = serializeResolutionDrafts(
          row.tokenResolutions,
          row.supportedResolutions,
          'per_token'
        )
        if (rowTokenWithout === undefined && rowTokenWith === undefined && !rowTokenRes) {
          continue
        }
        const entry: AsyncVideoPricing = {
          billing_mode: 'per_token'
        }
        if (rowTokenWithout !== undefined) {
          entry.without_video_input_price_per_million_tokens = rowTokenWithout
        }
        if (rowTokenWith !== undefined) {
          entry.with_video_input_price_per_million_tokens = rowTokenWith
        }
        if (rowTokenRes) entry.resolution_prices = rowTokenRes
        modelPrices[modelKey] = entry
        continue
      }

      const rowWithout = parseOptionalNonNegativeNumber(row.without)
      const rowWith = parseOptionalNonNegativeNumber(row.with)
      const rowRes = serializeResolutionDrafts(
        row.resolutions,
        row.supportedResolutions,
        'per_second'
      )
      if (rowWithout === undefined && rowWith === undefined && !rowRes) {
        continue
      }
      const entry: AsyncVideoPricing = {
        video_input_duration_rule: row.rule
      }
      if (rowWithout !== undefined) entry.without_video_input_price_per_sec = rowWithout
      if (rowWith !== undefined) entry.with_video_input_price_per_sec = rowWith
      if (rowRes) entry.resolution_prices = rowRes
      modelPrices[modelKey] = entry
    }

    return {
      ...(legacyVideoPricing ? { video_pricing: legacyVideoPricing } : {}),
      ...(Object.keys(modelPrices).length > 0 ? { video_model_prices: modelPrices } : {})
    }
  }

  if (props.platform === 'async_audio') {
    let legacyAudioPricing: AsyncAudioPricing | undefined
    if (hasLegacyGlobalPricing.value) {
      const legacyWithout = parseOptionalNonNegativeNumber(legacyAudioGlobal.without)
      const legacyWith = parseOptionalNonNegativeNumber(legacyAudioGlobal.with)
      if (legacyWithout !== undefined || legacyWith !== undefined) {
        legacyAudioPricing = {}
        if (legacyWithout !== undefined) {
          legacyAudioPricing.without_video_input_price_per_sec = legacyWithout
        }
        if (legacyWith !== undefined) {
          legacyAudioPricing.with_video_input_price_per_sec = legacyWith
        }
      }
    }

    const modelPrices: Record<string, AsyncAudioPricing> = {}
    for (const row of audioModelRows.value) {
      const modelKey = canonicalizeAsyncModelName(row.model)
      if (!modelKey) continue
      const entry: AsyncAudioPricing = {}
      const rowWithout = parseOptionalNonNegativeNumber(row.without)
      const rowWith = parseOptionalNonNegativeNumber(row.with)
      if (rowWithout !== undefined) entry.without_video_input_price_per_sec = rowWithout
      if (rowWith !== undefined) entry.with_video_input_price_per_sec = rowWith
      if (Object.keys(entry).length > 0) {
        modelPrices[modelKey] = entry
      }
    }

    return {
      ...(legacyAudioPricing ? { audio_pricing: legacyAudioPricing } : {}),
      ...(Object.keys(modelPrices).length > 0 ? { audio_model_prices: modelPrices } : {})
    }
  }

  let legacyImagePricing: AsyncImagePricing | undefined
  if (hasLegacyGlobalPricing.value) {
    const legacyRef = parseOptionalNonNegativeNumber(legacyImageGlobal.reference)
    const legacy1k = parseOptionalNonNegativeNumber(legacyImageGlobal.price1k)
    const legacy2k = parseOptionalNonNegativeNumber(legacyImageGlobal.price2k)
    const legacyLayer = parseOptionalNonNegativeNumber(legacyImageGlobal.layerPrice)
    const legacyDef = parseOptionalNonNegativeNumber(legacyImageGlobal.defaultPrice)
    if (
      legacyRef !== undefined ||
      legacy1k !== undefined ||
      legacy2k !== undefined ||
      legacyLayer !== undefined ||
      legacyDef !== undefined
    ) {
      legacyImagePricing = {}
      if (legacyRef !== undefined) legacyImagePricing.reference_image_price = legacyRef
      if (legacy1k !== undefined) legacyImagePricing.price_1k = legacy1k
      if (legacy2k !== undefined) legacyImagePricing.price_2k = legacy2k
      if (legacyLayer !== undefined) legacyImagePricing.layer_price = legacyLayer
      if (legacyDef !== undefined) legacyImagePricing.default_price = legacyDef
    }
  }

  const modelPrices: Record<string, AsyncImagePricing> = {}
  for (const row of imageModelRows.value) {
    const modelKey = canonicalizeAsyncModelName(row.model)
    if (!modelKey) continue
    const entry: AsyncImagePricing = {}
    const rowRef = parseOptionalNonNegativeNumber(row.reference)
    const rowDef = parseOptionalNonNegativeNumber(row.defaultPrice)
    if (rowRef !== undefined) entry.reference_image_price = rowRef
    if (!isFlatPerImageModel(modelKey)) {
      const row1k = parseOptionalNonNegativeNumber(row.price1k)
      const row2k = parseOptionalNonNegativeNumber(row.price2k)
      const rowLayer = parseOptionalNonNegativeNumber(row.layerPrice)
      if (row1k !== undefined) entry.price_1k = row1k
      if (row2k !== undefined) entry.price_2k = row2k
      if (rowLayer !== undefined) entry.layer_price = rowLayer
    }
    if (rowDef !== undefined) entry.default_price = rowDef
    if (Object.keys(entry).length > 0) {
      modelPrices[modelKey] = entry
    }
  }

  return {
    ...(legacyImagePricing ? { image_pricing: legacyImagePricing } : {}),
    ...(Object.keys(modelPrices).length > 0 ? { image_model_prices: modelPrices } : {})
  }
}

function emitCurrentConfig(): void {
  const next = buildConfigFromState()
  lastEmittedSignature = JSON.stringify(next)
  emit('update:modelValue', next)
}

function setVideoBillingMode(row: VideoModelRow, mode: AsyncVideoBillingMode): void {
  if (row.billingMode === mode) return
  row.billingMode = mode
  emitCurrentConfig()
}

function applyModelOfficialTokenPreset(row: VideoModelRow): void {
  const preset = getVideoModelTokenPricingPreset(row.model)
  if (!preset) return
  row.billingMode = 'per_token'
  row.tokenWithout = preset.without_video_input_price_per_million_tokens ?? ''
  row.tokenWith = preset.with_video_input_price_per_million_tokens ?? ''
  row.tokenResolutions = hydrateResolutionDrafts(preset.resolution_prices, 'per_token')
  emitCurrentConfig()
}

function applyModelVideoPreset(
  row: VideoModelRow,
  presetKey: 'seedance26' | 'seedance26Flash' | 'museVideo20'
): void {
  const preset =
    presetKey === 'seedance26'
      ? SEEDANCE_26_VIDEO_PRICING_PRESET
      : presetKey === 'seedance26Flash'
        ? SEEDANCE_26_FLASH_VIDEO_PRICING_PRESET
        : MUSE_VIDEO_20_VIDEO_PRICING_PRESET
  row.billingMode = 'per_second'
  row.without = preset.without_video_input_price_per_sec ?? ''
  row.with = preset.with_video_input_price_per_sec ?? ''
  row.rule = preset.video_input_duration_rule ?? 'output_only'
  row.resolutions = hydrateResolutionDrafts(preset.resolution_prices, 'per_second')
  emitCurrentConfig()
}

function clearVideoModelPricing(row: VideoModelRow): void {
  if (row.billingMode === 'per_token') {
    row.tokenWithout = ''
    row.tokenWith = ''
    row.tokenResolutions = createEmptyResolutionDrafts()
  } else {
    row.without = ''
    row.with = ''
    row.resolutions = createEmptyResolutionDrafts()
  }
  emitCurrentConfig()
}

function clearAudioModelPricing(row: AudioModelRow): void {
  row.without = ''
  row.with = ''
  emitCurrentConfig()
}

function applyModelImagePreset(row: ImageModelRow, _presetKey: 'museImage20'): void {
  row.defaultPrice = MUSE_IMAGE_20_IMAGE_PRICING_PRESET.default_price ?? ''
  row.reference = MUSE_IMAGE_20_IMAGE_PRICING_PRESET.reference_image_price ?? ''
  row.price1k = ''
  row.price2k = ''
  row.layerPrice = ''
  emitCurrentConfig()
}

function clearImageModelPricing(row: ImageModelRow): void {
  row.reference = ''
  row.price1k = ''
  row.price2k = ''
  row.layerPrice = ''
  row.defaultPrice = ''
  emitCurrentConfig()
}

function clearLegacyGlobalPricing(): void {
  resetLegacyGlobalState()
  emitCurrentConfig()
}

function addModelOverride(rawName: string): boolean {
  const canonical = canonicalizeAsyncModelName(rawName)
  if (!canonical) return false
  if (existingModelNames.value.has(canonical)) {
    duplicateModelError.value = true
    return false
  }
  duplicateModelError.value = false

  if (props.platform === 'async_video') {
    videoModelRows.value.push({
      key: nextRowKey(),
      model: canonical,
      billingMode: 'per_second',
      without: '',
      with: '',
      rule: getDefaultVideoDurationRule(canonical),
      supportedResolutions: getVideoModelSupportedResolutions(canonical),
      resolutions: createEmptyResolutionDrafts(),
      tokenWithout: '',
      tokenWith: '',
      tokenResolutions: createEmptyResolutionDrafts(),
      fallbackExpanded: false,
      synced: false,
      accountCount: 0,
      accountNames: [],
      upstreamModel: getDefaultAsyncUpstreamModel(canonical)
    })
  } else if (props.platform === 'async_audio') {
    audioModelRows.value.push({
      key: nextRowKey(),
      model: canonical,
      without: '',
      with: '',
      synced: false,
      accountCount: 0,
      accountNames: [],
      upstreamModel: getDefaultAsyncUpstreamModel(canonical)
    })
  } else {
    imageModelRows.value.push({
      key: nextRowKey(),
      model: canonical,
      reference: '',
      price1k: '',
      price2k: '',
      layerPrice: '',
      defaultPrice: '',
      synced: false,
      accountCount: 0,
      accountNames: [],
      upstreamModel: getDefaultAsyncUpstreamModel(canonical)
    })
  }

  emitCurrentConfig()
  return true
}

function addPresetModelOverride(): void {
  if (!selectedPresetModel.value) return
  if (addModelOverride(selectedPresetModel.value)) {
    selectedPresetModel.value = ''
  }
}

function addCustomModelOverride(): void {
  if (!customModelDraft.value.trim()) return
  if (addModelOverride(customModelDraft.value)) {
    customModelDraft.value = ''
  }
}

function removeVideoModelOverride(rowKey: string): void {
  videoModelRows.value = videoModelRows.value.filter((row) => row.key !== rowKey)
  duplicateModelError.value = false
  emitCurrentConfig()
}

function removeAudioModelOverride(rowKey: string): void {
  audioModelRows.value = audioModelRows.value.filter((row) => row.key !== rowKey)
  duplicateModelError.value = false
  emitCurrentConfig()
}

function removeImageModelOverride(rowKey: string): void {
  imageModelRows.value = imageModelRows.value.filter((row) => row.key !== rowKey)
  duplicateModelError.value = false
  emitCurrentConfig()
}

function validate(): boolean {
  if (props.platform === 'async_video') {
    if (hasLegacyGlobalPricing.value) {
      if (
        !isValidOptionalNonNegativeValue(legacyVideoGlobal.without) ||
        !isValidOptionalNonNegativeValue(legacyVideoGlobal.with)
      ) {
        return false
      }
      for (const res of ASYNC_VIDEO_RESOLUTIONS) {
        if (
          !isValidOptionalNonNegativeValue(legacyVideoGlobal.resolutions[res].without) ||
          !isValidOptionalNonNegativeValue(legacyVideoGlobal.resolutions[res].with)
        ) {
          return false
        }
      }
    }
    for (const row of videoModelRows.value) {
      if (row.billingMode === 'per_token') {
        if (
          !isValidOptionalNonNegativeValue(row.tokenWithout) ||
          !isValidOptionalNonNegativeValue(row.tokenWith)
        ) {
          return false
        }
        for (const res of row.supportedResolutions) {
          if (
            !isValidOptionalNonNegativeValue(row.tokenResolutions[res].without) ||
            !isValidOptionalNonNegativeValue(row.tokenResolutions[res].with)
          ) {
            return false
          }
        }
      } else {
        if (
          !isValidOptionalNonNegativeValue(row.without) ||
          !isValidOptionalNonNegativeValue(row.with)
        ) {
          return false
        }
        for (const res of row.supportedResolutions) {
          if (
            !isValidOptionalNonNegativeValue(row.resolutions[res].without) ||
            !isValidOptionalNonNegativeValue(row.resolutions[res].with)
          ) {
            return false
          }
        }
      }
    }
    return true
  }

  if (props.platform === 'async_audio') {
    if (
      hasLegacyGlobalPricing.value &&
      (!isValidOptionalNonNegativeValue(legacyAudioGlobal.without) ||
        !isValidOptionalNonNegativeValue(legacyAudioGlobal.with))
    ) {
      return false
    }
    for (const row of audioModelRows.value) {
      if (
        !isValidOptionalNonNegativeValue(row.without) ||
        !isValidOptionalNonNegativeValue(row.with)
      ) {
        return false
      }
    }
    return true
  }

  if (
    hasLegacyGlobalPricing.value &&
    (!isValidOptionalNonNegativeValue(legacyImageGlobal.reference) ||
      !isValidOptionalNonNegativeValue(legacyImageGlobal.price1k) ||
      !isValidOptionalNonNegativeValue(legacyImageGlobal.price2k) ||
      !isValidOptionalNonNegativeValue(legacyImageGlobal.layerPrice) ||
      !isValidOptionalNonNegativeValue(legacyImageGlobal.defaultPrice))
  ) {
    return false
  }
  for (const row of imageModelRows.value) {
    if (isFlatPerImageModel(row.model)) {
      if (
        !isValidOptionalNonNegativeValue(row.reference) ||
        !isValidOptionalNonNegativeValue(row.defaultPrice)
      ) {
        return false
      }
      continue
    }
    if (
      !isValidOptionalNonNegativeValue(row.reference) ||
      !isValidOptionalNonNegativeValue(row.price1k) ||
      !isValidOptionalNonNegativeValue(row.price2k) ||
      !isValidOptionalNonNegativeValue(row.layerPrice) ||
      !isValidOptionalNonNegativeValue(row.defaultPrice)
    ) {
      return false
    }
  }
  return true
}

watch(
  () => [props.platform, props.groupId, props.modelValue] as const,
  ([platform, groupId, modelValue]) => {
    const normalizedGroupId = groupId ?? null
    const incomingSignature = JSON.stringify(modelValue ?? null)
    if (
      platform === lastHydratedPlatform &&
      normalizedGroupId === lastHydratedGroupId &&
      incomingSignature === lastEmittedSignature
    ) {
      return
    }
    lastHydratedPlatform = platform
    lastHydratedGroupId = normalizedGroupId
    hydrateState(platform, modelValue)
    reconcileSyncedModels()
    const normalized = buildConfigFromState()
    const normalizedSignature = JSON.stringify(normalized)
    if (incomingSignature !== normalizedSignature) {
      lastEmittedSignature = normalizedSignature
      emit('update:modelValue', normalized)
    } else {
      lastEmittedSignature = incomingSignature
    }
  },
  { immediate: true, deep: true }
)

watch(
  () => props.syncedModels,
  () => {
    reconcileSyncedModels()
  },
  { deep: true }
)

defineExpose({
  validate
})
</script>

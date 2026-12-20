<template>
  <div class="plaza-pricing-table overflow-x-auto" :style="accentStyle">
    <!-- 纯异步多模态分组专用价目表（异步视频 / 异步音频 / 异步图片） -->
    <table
      v-if="isPureAsyncGroup"
      class="w-full min-w-[780px] table-auto border-collapse text-sm tabular-nums"
      data-testid="plaza-async-table"
    >
      <colgroup>
        <col class="w-[32%]" />
        <col class="w-[46%]" />
        <col class="w-[10%]" />
        <col class="w-[12%]" />
      </colgroup>
      <thead>
        <tr
          class="border-b border-gray-200 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:border-dark-700 dark:text-dark-400"
        >
          <th class="border-r border-gray-100 py-2.5 pl-5 pr-4 text-left align-middle dark:border-dark-700/60">
            {{ t('modelPlaza.table.model') }}
          </th>
          <th class="pz-bg px-4 py-2.5 text-left align-middle">
            <span class="pz-title font-semibold">{{ t('modelPlaza.table.asyncPricingTitle') }}</span>
            <span v-if="pureAsyncUnitLabel" class="pz-unit ml-1.5 normal-case font-normal">
              {{ pureAsyncUnitLabel }}
            </span>
          </th>
          <th class="border-l border-gray-100 px-3 py-2.5 text-right align-middle dark:border-dark-700/60">
            {{ t('modelPlaza.table.rate') }}
          </th>
          <th class="border-l border-gray-100 py-2.5 pl-3 pr-5 text-right align-middle dark:border-dark-700/60">
            {{ t('modelPlaza.table.docsColumn') }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="m in sortedModels"
          :key="`${m.platform}:${m.name}`"
          class="border-b border-gray-100 transition-colors last:border-b-0 hover:bg-gray-50/70 dark:border-dark-800 dark:hover:bg-dark-800/50"
          :data-async-model="m.name"
        >
          <!-- 模型名称 + 规格标签 + 计费规则 -->
          <td class="border-r border-gray-100 py-3 pl-5 pr-4 align-top dark:border-dark-700/60">
            <div class="space-y-2">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="inline-flex min-w-0 items-center gap-1">
                  <span class="min-w-0 break-words font-medium text-gray-900 dark:text-white">{{ m.name }}</span>
                  <button
                    type="button"
                    class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded text-gray-500 transition-colors hover:bg-gray-100 hover:text-primary-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-primary-400"
                    :title="t('modelPlaza.table.copyModelId', { model: m.name })"
                    :aria-label="t('modelPlaza.table.copyModelId', { model: m.name })"
                    @click="copyToClipboard(m.name)"
                  >
                    <Icon name="copy" size="sm" aria-hidden="true" />
                  </button>
                </span>
                <span
                  v-if="platform && m.platform !== platform"
                  :class="[
                    'inline-flex items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium',
                    platformBadgeLightClass(m.platform)
                  ]"
                >
                  {{ displayPlatformLabel(m.platform) }}
                </span>
              </div>

              <!-- 异步规格与计费规则徽章 -->
              <div class="flex flex-wrap items-center gap-1.5">
                <template v-if="asyncMediaType(m) === 'video'">
                  <span
                    v-for="res in modelResolutions(m)"
                    :key="res"
                    class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] font-medium text-gray-700 dark:bg-dark-700/80 dark:text-gray-200"
                    data-testid="async-resolution-badge"
                  >
                    {{ res }}
                  </span>
                  <span
                    v-if="m.duration_range"
                    class="inline-flex items-center gap-1 rounded bg-sky-50 px-1.5 py-0.5 font-mono text-[11px] font-medium text-sky-700 dark:bg-sky-900/25 dark:text-sky-300"
                    data-testid="async-duration-range"
                  >
                    <Icon name="clock" size="xs" class="h-3 w-3" aria-hidden="true" />
                    {{ m.duration_range }}
                  </span>
                  <span
                    v-if="isVideoPerToken(m)"
                    class="inline-flex items-center rounded bg-indigo-50 px-1.5 py-0.5 text-[11px] font-medium text-indigo-700 dark:bg-indigo-900/25 dark:text-indigo-300"
                    :title="t('modelPlaza.table.billingRulePerTokenHint')"
                    data-testid="async-billing-mode-per-token"
                  >
                    {{ t('modelPlaza.table.billingRulePerToken') }}
                  </span>
                  <span
                    v-else-if="videoDurationRule(m)"
                    :class="[
                      'inline-flex items-center rounded px-1.5 py-0.5 text-[11px] font-medium',
                      videoDurationRule(m) === 'output_plus_input'
                        ? 'bg-amber-50 text-amber-700 dark:bg-amber-900/25 dark:text-amber-300'
                        : 'bg-teal-50 text-teal-700 dark:bg-teal-900/25 dark:text-teal-300'
                    ]"
                    :title="
                      videoDurationRule(m) === 'output_plus_input'
                        ? t('modelPlaza.table.durationRuleOutputPlusInputHint')
                        : t('modelPlaza.table.durationRuleOutputOnlyHint')
                    "
                    data-testid="async-duration-rule"
                  >
                    {{
                      videoDurationRule(m) === 'output_plus_input'
                        ? t('modelPlaza.table.durationRuleOutputPlusInput')
                        : t('modelPlaza.table.durationRuleOutputOnly')
                    }}
                  </span>
                </template>
                <span
                  v-else-if="asyncMediaType(m) === 'audio'"
                  class="rounded bg-lime-50 px-1.5 py-0.5 text-[11px] font-medium text-lime-700 dark:bg-lime-900/25 dark:text-lime-300"
                >
                  {{ t('modelPlaza.table.audioCeilHint') }}
                </span>
                <span
                  v-else-if="asyncMediaType(m) === 'image'"
                  class="rounded bg-amber-50 px-1.5 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-900/25 dark:text-amber-300"
                  data-testid="async-image-billing-hint"
                >
                  {{
                    isFlatPerImagePlazaModel(m)
                      ? t('modelPlaza.table.imagePerImageHint')
                      : t('modelPlaza.table.imageTierHint')
                  }}
                </span>
              </div>
            </div>
          </td>

          <!-- 异步实付价格区 -->
          <td class="pz-cell px-4 py-3 align-middle">
            <template v-if="!hasConfiguredAsyncPrice(m)">
              <span
                class="inline-flex items-center rounded-md bg-amber-50 px-2 py-1 text-xs font-medium text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
                data-testid="async-not-priced"
              >
                {{ t('modelPlaza.table.asyncNotPriced') }}
              </span>
            </template>

            <!-- 异步视频：按分辨率展示 无视频输入 / 含视频输入 每秒单价 -->
            <div v-else-if="asyncMediaType(m) === 'video'" class="space-y-1">
              <div
                class="grid grid-cols-[64px_1fr_1fr] items-center gap-2 border-b border-gray-200/70 pb-1 text-[11px] font-medium text-gray-500 dark:border-dark-700/80 dark:text-dark-400"
              >
                <span>{{ t('modelPlaza.table.resolution') }}</span>
                <span>{{ t('modelPlaza.table.withoutVideoInput') }}</span>
                <span>{{ t('modelPlaza.table.withVideoInput') }}</span>
              </div>
              <div
                v-for="tier in asyncVideoPriceRows(m)"
                :key="tier.resolution"
                class="grid grid-cols-[64px_1fr_1fr] items-center gap-2 text-xs leading-5"
                :data-video-resolution="tier.resolution"
              >
                <span class="font-mono font-medium text-gray-600 dark:text-dark-300">{{ tier.label }}</span>
                <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                  <template v-if="tier.withoutVideo != null">
                    {{ paidAsyncPrice(tier.withoutVideo)
                    }}<span class="ml-0.5 font-sans text-[11px] font-normal text-gray-400 dark:text-dark-400">{{
                      videoUnitSuffix(m)
                    }}</span>
                  </template>
                  <span v-else class="font-normal text-gray-400 dark:text-dark-500">-</span>
                </span>
                <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                  <template v-if="tier.withVideo != null">
                    {{ paidAsyncPrice(tier.withVideo)
                    }}<span class="ml-0.5 font-sans text-[11px] font-normal text-gray-400 dark:text-dark-400">{{
                      videoUnitSuffix(m)
                    }}</span>
                  </template>
                  <span v-else class="font-normal text-gray-400 dark:text-dark-500">-</span>
                </span>
              </div>
            </div>

            <!-- 异步音频：无参考视频 / 含参考视频 每秒单价 -->
            <div v-else-if="asyncMediaType(m) === 'audio'" class="flex flex-wrap items-center gap-3 text-xs">
              <div class="inline-flex items-center gap-1.5 rounded-lg bg-white/80 px-2.5 py-1.5 ring-1 ring-gray-200/70 dark:bg-dark-800/70 dark:ring-dark-700">
                <span class="text-gray-500 dark:text-dark-400">{{ t('modelPlaza.table.withoutRefVideo') }}</span>
                <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                  <template v-if="isFinitePrice(m.async_pricing?.audio?.without_video_input_price_per_sec)">
                    {{ paidAsyncPrice(m.async_pricing?.audio?.without_video_input_price_per_sec)
                    }}<span class="ml-0.5 font-sans text-[11px] font-normal text-gray-400 dark:text-dark-400">{{
                      t('modelPlaza.table.perSecond')
                    }}</span>
                  </template>
                  <span v-else class="font-normal text-gray-400 dark:text-dark-500">-</span>
                </span>
              </div>
              <div class="inline-flex items-center gap-1.5 rounded-lg bg-white/80 px-2.5 py-1.5 ring-1 ring-gray-200/70 dark:bg-dark-800/70 dark:ring-dark-700">
                <span class="text-gray-500 dark:text-dark-400">{{ t('modelPlaza.table.withRefVideo') }}</span>
                <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                  <template v-if="isFinitePrice(m.async_pricing?.audio?.with_video_input_price_per_sec)">
                    {{ paidAsyncPrice(m.async_pricing?.audio?.with_video_input_price_per_sec)
                    }}<span class="ml-0.5 font-sans text-[11px] font-normal text-gray-400 dark:text-dark-400">{{
                      t('modelPlaza.table.perSecond')
                    }}</span>
                  </template>
                  <span v-else class="font-normal text-gray-400 dark:text-dark-500">-</span>
                </span>
              </div>
            </div>

            <!-- 异步图片：参考图 / 1K / 2K / 默认单价 / 图层拆解 -->
            <div v-else-if="asyncMediaType(m) === 'image'" class="flex flex-wrap items-center gap-2 text-xs">
              <div
                v-for="item in asyncImagePriceItems(m)"
                :key="item.key"
                class="inline-flex items-center gap-1.5 rounded-lg bg-white/80 px-2.5 py-1.5 ring-1 ring-gray-200/70 dark:bg-dark-800/70 dark:ring-dark-700"
                :data-image-tier="item.key"
              >
                <span class="text-gray-500 dark:text-dark-400">{{ item.label }}</span>
                <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                  <template v-if="item.freeText">
                    <span class="font-sans font-medium text-emerald-600 dark:text-emerald-400">{{ item.freeText }}</span>
                  </template>
                  <template v-else-if="item.price != null">
                    {{ paidAsyncPrice(item.price)
                    }}<span class="ml-0.5 font-sans text-[11px] font-normal text-gray-400 dark:text-dark-400">{{
                      item.unitSuffix
                    }}</span>
                  </template>
                  <span v-else class="font-normal text-gray-400 dark:text-dark-500">-</span>
                </span>
              </div>
            </div>
          </td>

          <!-- 折扣倍率（异步统一乘生效倍率 = user_rate_multiplier ?? rate_multiplier） -->
          <td
            class="border-l border-gray-100 px-3 py-3 text-right align-middle font-mono text-xs dark:border-dark-700/60"
          >
            <template v-if="hasCustomRate">
              <span class="mr-1 text-gray-400 line-through dark:text-dark-500">{{ rateMultiplier }}x</span>
              <span class="font-bold text-primary-600 dark:text-primary-400">{{ effectiveRate }}x</span>
            </template>
            <span v-else class="font-bold text-gray-700 dark:text-gray-300">{{ effectiveRate }}x</span>
          </td>

          <!-- 接口文档跳转 -->
          <td class="border-l border-gray-100 py-3 pl-3 pr-5 text-right align-middle dark:border-dark-700/60">
            <router-link
              v-if="hasModelDoc(m)"
              :to="modelDocPath(m)"
              class="inline-flex items-center gap-1 whitespace-nowrap rounded-lg border border-primary-200 bg-primary-50/70 px-2.5 py-1 text-xs font-medium text-primary-700 transition-colors hover:bg-primary-100 hover:text-primary-800 dark:border-primary-500/30 dark:bg-primary-900/20 dark:text-primary-300 dark:hover:bg-primary-900/40"
              :title="t('modelPlaza.table.apiDocsTitle', { model: m.name })"
              data-testid="model-doc-link"
            >
              <Icon name="book" size="xs" aria-hidden="true" />
              <span>{{ t('modelPlaza.table.apiDocs') }}</span>
            </router-link>
            <span v-else class="text-xs text-gray-400 dark:text-dark-500">-</span>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- 纯同步生图分组专用价目表（全组为按图片计费，表头直接标 ¥ / 张，不渲染无意义的输入/输出/缓存列头） -->
    <table
      v-else-if="isPureSyncImageGroup"
      class="w-full min-w-[640px] table-auto border-collapse text-sm tabular-nums"
      data-testid="plaza-sync-image-table"
    >
      <colgroup>
        <col class="w-[34%]" />
        <col class="w-[52%]" />
        <col class="w-[14%]" />
      </colgroup>
      <thead>
        <tr
          class="border-b border-gray-200 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:border-dark-700 dark:text-dark-400"
        >
          <th class="border-r border-gray-100 py-2.5 pl-5 pr-4 text-left align-middle dark:border-dark-700/60">
            {{ t('modelPlaza.table.model') }}
          </th>
          <th class="pz-bg px-4 py-2.5 text-left align-middle">
            <span class="pz-title font-semibold">{{ t('modelPlaza.table.paidPrice') }}</span>
            <span class="pz-unit ml-1.5 normal-case font-normal">{{ t('modelPlaza.table.unitPerImage') }}</span>
          </th>
          <th class="border-l border-gray-100 py-2.5 pl-3 pr-5 text-right align-middle dark:border-dark-700/60">
            {{ t('modelPlaza.table.rate') }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="{ model: m, period, key } in rows"
          :key="key"
          class="border-b border-gray-100 transition-colors last:border-b-0 hover:bg-gray-50/70 dark:border-dark-800 dark:hover:bg-dark-800/50"
        >
          <td class="border-r border-gray-100 py-2.5 pl-5 pr-4 align-middle dark:border-dark-700/60">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="inline-flex min-w-0 items-center gap-1">
                <span class="min-w-0 break-words font-medium text-gray-900 dark:text-white">{{ m.name }}</span>
                <button
                  type="button"
                  class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded text-gray-500 transition-colors hover:bg-gray-100 hover:text-primary-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-primary-400"
                  :title="t('modelPlaza.table.copyModelId', { model: m.name })"
                  :aria-label="t('modelPlaza.table.copyModelId', { model: m.name })"
                  @click="copyToClipboard(m.name)"
                >
                  <Icon name="copy" size="sm" aria-hidden="true" />
                </button>
              </span>
              <span
                v-if="period"
                class="inline-flex items-center whitespace-nowrap rounded-md bg-gray-100 px-1 py-0.5 font-mono text-[10px] font-medium text-gray-500 dark:bg-dark-700/70 dark:text-dark-300"
                :title="timePricingRowHint(m)"
              >
                <span v-if="m.time_pricing?.weekdays_only" class="mr-1 font-sans">{{
                  t('modelPlaza.table.timePricingWeekdays')
                }}</span>
                {{ formatTimeWindow(period) }}
              </span>
              <span
                v-if="platform && m.platform !== platform"
                :class="[
                  'inline-flex items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium',
                  platformBadgeLightClass(m.platform)
                ]"
              >
                {{ displayPlatformLabel(m.platform) }}
              </span>
              <span
                class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500 dark:bg-dark-700/70 dark:text-dark-300"
              >
                {{ billingModeLabel(m) }}
              </span>
              <router-link
                v-if="!period && hasModelDoc(m)"
                :to="modelDocPath(m)"
                class="inline-flex items-center gap-1 whitespace-nowrap rounded-md border border-primary-200 bg-primary-50/70 px-1.5 py-0.5 text-[10px] font-medium text-primary-700 transition-colors hover:bg-primary-100 dark:border-primary-500/30 dark:bg-primary-900/20 dark:text-primary-300 dark:hover:bg-primary-900/40"
                :title="t('modelPlaza.table.apiDocsTitle', { model: m.name })"
                data-testid="model-doc-link"
              >
                <Icon name="book" size="xs" class="h-3 w-3" aria-hidden="true" />
                <span>{{ t('modelPlaza.table.apiDocs') }}</span>
              </router-link>
            </div>
          </td>
          <td class="pz-cell px-4 py-2.5 align-middle">
            <div
              v-if="requestIntervals(m).length"
              class="flex flex-wrap items-center gap-1.5"
            >
              <span
                v-for="(iv, idx) in requestIntervals(m)"
                :key="idx"
                class="inline-flex items-center gap-1 rounded-md bg-white/80 px-2 py-0.5 font-mono text-xs text-gray-800 ring-1 ring-gray-200/70 dark:bg-dark-800/70 dark:text-gray-200 dark:ring-dark-700"
              >
                <span class="font-sans text-gray-400 dark:text-dark-400">{{ tierLabel(iv) }}</span>
                <span class="font-semibold text-gray-900 dark:text-gray-50">{{
                  paidRequestPrice(m, iv.per_request_price)
                }}</span><span class="font-sans text-gray-400 dark:text-dark-400">{{ perUnitSuffix(m) }}</span>
              </span>
            </div>
            <template v-else-if="m.pricing?.per_request_price != null">
              <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                {{ paidRequestPrice(m, m.pricing.per_request_price) }}
              </span>
              <span class="ml-1 text-xs text-gray-400 dark:text-dark-400">{{ perUnitSuffix(m) }}</span>
            </template>
            <span v-else class="text-gray-400 dark:text-dark-500">-</span>
          </td>
          <td
            class="border-l border-gray-100 py-2.5 pl-3 pr-5 text-right align-middle font-mono text-xs dark:border-dark-700/60"
          >
            <span
              v-if="period"
              class="font-bold text-primary-600 dark:text-primary-400"
              :title="t('modelPlaza.table.timePricingRateHint', { rate: effectiveRate, multiplier: period.multiplier })"
              >{{ periodRate(period) }}x</span
            >
            <span
              v-else-if="usesIndependentMediaRate(m)"
              class="font-bold text-gray-700 dark:text-gray-300"
              >{{ requestRate(m) }}x</span
            >
            <template v-else-if="hasCustomRate">
              <span class="mr-1 text-gray-400 line-through dark:text-dark-500">{{ rateMultiplier }}x</span>
              <span class="font-bold text-primary-600 dark:text-primary-400">{{ effectiveRate }}x</span>
            </template>
            <span v-else class="font-bold text-gray-700 dark:text-gray-300">{{ effectiveRate }}x</span>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- 标准 LLM / Token / Image / Per-Request（含混合 Composite 分组）价目表 -->
    <table
      v-else
      class="w-full min-w-[680px] table-auto border-collapse text-sm tabular-nums"
      data-testid="plaza-standard-table"
    >
      <colgroup>
        <col class="w-[34%]" />
        <col class="w-[16%]" />
        <col class="w-[15%]" />
        <col class="w-[23%]" />
        <col class="w-[12%]" />
      </colgroup>
      <thead>
        <tr
          class="text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400"
        >
          <th
            rowspan="2"
            class="border-r border-gray-100 py-2.5 pl-5 pr-4 text-left align-middle dark:border-dark-700/60"
          >
            {{ t('modelPlaza.table.model') }}
          </th>
          <th colspan="3" class="pz-bg pt-2 text-center">
            <div class="pz-title border-b pb-2 font-semibold">
              {{ t('modelPlaza.table.paidPrice') }}
              <span class="pz-unit ml-1 normal-case font-normal">{{ t('modelPlaza.table.unitPerMillion') }}</span>
            </div>
          </th>
          <th
            rowspan="2"
            class="border-l border-gray-100 py-2.5 pl-3 pr-5 text-right align-middle dark:border-dark-700/60"
          >
            {{ t('modelPlaza.table.rate') }}
          </th>
        </tr>
        <tr
          class="border-b border-gray-200 text-left text-[11px] font-medium uppercase leading-4 tracking-wide text-gray-400 dark:border-dark-700 dark:text-dark-500"
        >
          <th class="pz-bg px-3 py-2 font-medium">{{ t('modelPlaza.table.input') }}</th>
          <th class="pz-bg px-3 py-2 font-medium">{{ t('modelPlaza.table.output') }}</th>
          <th class="pz-bg px-3 py-2 font-medium">{{ t('modelPlaza.table.cache') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="{ model: m, period, key } in rows"
          :key="key"
          class="border-b border-gray-100 transition-colors last:border-b-0 hover:bg-gray-50/70 dark:border-dark-800 dark:hover:bg-dark-800/50"
        >
          <!-- 模型名 + 非 token 计费模式徽章;分时时段行额外标注时段 -->
          <td class="border-r border-gray-100 py-2.5 pl-5 pr-4 align-middle dark:border-dark-700/60">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="inline-flex min-w-0 items-center gap-1">
                <span class="min-w-0 break-words font-medium text-gray-900 dark:text-white">{{ m.name }}</span>
                <button
                  type="button"
                  class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded text-gray-500 transition-colors hover:bg-gray-100 hover:text-primary-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-primary-400"
                  :title="t('modelPlaza.table.copyModelId', { model: m.name })"
                  :aria-label="t('modelPlaza.table.copyModelId', { model: m.name })"
                  @click="copyToClipboard(m.name)"
                >
                  <Icon name="copy" size="sm" aria-hidden="true" />
                </button>
              </span>
              <!-- 时段徽章紧跟模型名,其余徽章排在后面,空间不足时先换行的是它们 -->
              <span
                v-if="period"
                class="inline-flex items-center whitespace-nowrap rounded-md bg-gray-100 px-1 py-0.5 font-mono text-[10px] font-medium text-gray-500 dark:bg-dark-700/70 dark:text-dark-300"
                :title="timePricingRowHint(m)"
              >
                <span v-if="m.time_pricing?.weekdays_only" class="mr-1 font-sans">{{
                  t('modelPlaza.table.timePricingWeekdays')
                }}</span>
                {{ formatTimeWindow(period) }}
              </span>
              <span
                v-if="platform && m.platform !== platform"
                :class="[
                  'inline-flex items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium',
                  platformBadgeLightClass(m.platform)
                ]"
              >
                {{ displayPlatformLabel(m.platform) }}
              </span>
              <span
                v-if="isAsyncModel(m)"
                class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500 dark:bg-dark-700/70 dark:text-dark-300"
              >
                {{ asyncBillingModeLabel(m) }}
              </span>
              <span
                v-if="isAsyncModel(m) && m.duration_range"
                class="rounded-md bg-sky-50 px-1.5 py-0.5 font-mono text-[10px] font-medium text-sky-700 dark:bg-sky-900/25 dark:text-sky-300"
              >
                {{ m.duration_range }}
              </span>
              <span
                v-if="isAsyncModel(m) && isVideoPerToken(m)"
                class="rounded-md bg-indigo-50 px-1.5 py-0.5 text-[10px] font-medium text-indigo-700 dark:bg-indigo-900/25 dark:text-indigo-300"
                :title="t('modelPlaza.table.billingRulePerTokenHint')"
                data-testid="async-billing-mode-per-token"
              >
                {{ t('modelPlaza.table.billingRulePerToken') }}
              </span>
              <span
                v-else-if="isAsyncModel(m) && videoDurationRule(m)"
                class="rounded-md bg-teal-50 px-1.5 py-0.5 text-[10px] font-medium text-teal-700 dark:bg-teal-900/25 dark:text-teal-300"
              >
                {{
                  videoDurationRule(m) === 'output_plus_input'
                    ? t('modelPlaza.table.durationRuleOutputPlusInput')
                    : t('modelPlaza.table.durationRuleOutputOnly')
                }}
              </span>
              <span
                v-else-if="!isAsyncModel(m) && billingMode(m) !== BILLING_MODE_TOKEN"
                class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500 dark:bg-dark-700/70 dark:text-dark-300"
              >
                {{ billingModeLabel(m) }}
              </span>
              <span
                v-if="m.long_context_basis === 'marginal'"
                class="rounded-md bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500 dark:bg-dark-700/70 dark:text-dark-300"
                :title="t('modelPlaza.table.tierHintMarginal')"
              >
                {{ t('modelPlaza.table.marginalBadge') }}
              </span>
              <span
                v-for="([effort, multiplier]) in reasoningEffortMultipliers(m)"
                :key="effort"
                class="rounded-md bg-amber-50 px-1.5 py-0.5 text-[10px] font-medium text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
                :title="t('modelPlaza.table.reasoningMultiplierHint', { effort, multiplier })"
                :data-reasoning-effort="effort"
              >
                {{ t('modelPlaza.table.reasoningMultiplierBadge', { effort, multiplier }) }}
              </span>
              <router-link
                v-if="!period && hasModelDoc(m)"
                :to="modelDocPath(m)"
                class="inline-flex items-center gap-1 whitespace-nowrap rounded-md border border-primary-200 bg-primary-50/70 px-1.5 py-0.5 text-[10px] font-medium text-primary-700 transition-colors hover:bg-primary-100 dark:border-primary-500/30 dark:bg-primary-900/20 dark:text-primary-300 dark:hover:bg-primary-900/40"
                :title="t('modelPlaza.table.apiDocsTitle', { model: m.name })"
                data-testid="model-doc-link"
              >
                <Icon name="book" size="xs" class="h-3 w-3" aria-hidden="true" />
                <span>{{ t('modelPlaza.table.apiDocs') }}</span>
              </router-link>
            </div>
          </td>

          <!-- 混合分组中的异步多模态行 -->
          <template v-if="isAsyncModel(m)">
            <td colspan="3" class="pz-cell px-3 py-2.5 align-middle">
              <template v-if="!hasConfiguredAsyncPrice(m)">
                <span
                  class="inline-flex items-center rounded-md bg-amber-50 px-2 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
                  data-testid="async-not-priced"
                >
                  {{ t('modelPlaza.table.asyncNotPriced') }}
                </span>
              </template>
              <div v-else-if="asyncMediaType(m) === 'video'" class="space-y-1 text-xs">
                <div
                  v-for="tier in asyncVideoPriceRows(m)"
                  :key="tier.resolution"
                  class="flex flex-wrap items-center gap-2"
                >
                  <span class="w-11 font-mono font-medium text-gray-600 dark:text-dark-300">{{ tier.label }}</span>
                  <span class="font-mono text-gray-900 dark:text-gray-50">
                    <span class="mr-1 font-sans text-gray-400 dark:text-dark-400">{{ t('modelPlaza.table.withoutVideoInput') }}</span>
                    {{ tier.withoutVideo != null ? `${paidAsyncPrice(tier.withoutVideo)} ${videoUnitSuffix(m)}` : '-' }}
                  </span>
                  <span class="font-mono text-gray-900 dark:text-gray-50">
                    <span class="mr-1 font-sans text-gray-400 dark:text-dark-400">{{ t('modelPlaza.table.withVideoInput') }}</span>
                    {{ tier.withVideo != null ? `${paidAsyncPrice(tier.withVideo)} ${videoUnitSuffix(m)}` : '-' }}
                  </span>
                </div>
              </div>
              <div v-else-if="asyncMediaType(m) === 'audio'" class="flex flex-wrap items-center gap-3 text-xs">
                <span class="font-mono text-gray-900 dark:text-gray-50">
                  <span class="mr-1 font-sans text-gray-400 dark:text-dark-400">{{ t('modelPlaza.table.withoutRefVideo') }}</span>
                  {{
                    isFinitePrice(m.async_pricing?.audio?.without_video_input_price_per_sec)
                      ? `${paidAsyncPrice(m.async_pricing?.audio?.without_video_input_price_per_sec)}${t('modelPlaza.table.perSecond')}`
                      : '-'
                  }}
                </span>
                <span class="font-mono text-gray-900 dark:text-gray-50">
                  <span class="mr-1 font-sans text-gray-400 dark:text-dark-400">{{ t('modelPlaza.table.withRefVideo') }}</span>
                  {{
                    isFinitePrice(m.async_pricing?.audio?.with_video_input_price_per_sec)
                      ? `${paidAsyncPrice(m.async_pricing?.audio?.with_video_input_price_per_sec)}${t('modelPlaza.table.perSecond')}`
                      : '-'
                  }}
                </span>
              </div>
              <div v-else-if="asyncMediaType(m) === 'image'" class="flex flex-wrap items-center gap-2 text-xs">
                <span
                  v-for="item in asyncImagePriceItems(m)"
                  :key="item.key"
                  :data-image-tier="item.key"
                  class="inline-flex items-center gap-1 rounded bg-gray-100 px-1.5 py-0.5 font-mono text-gray-800 dark:bg-dark-700/60 dark:text-gray-200"
                >
                  <span class="font-sans text-gray-400 dark:text-dark-400">{{ item.label }}</span>
                  <span
                    v-if="item.freeText"
                    class="font-sans font-medium text-emerald-600 dark:text-emerald-400"
                  >{{ item.freeText }}</span>
                  <template v-else>
                    {{ item.price != null ? `${paidAsyncPrice(item.price)} ${item.unitSuffix}` : '-' }}
                  </template>
                </span>
              </div>
            </td>
          </template>

          <!-- token 计费:输入 / 输出 / 缓存(写/读),有阶梯时每档一行;档位标签只放输入列,其余列按行对齐 -->
          <template v-else-if="billingMode(m) === BILLING_MODE_TOKEN">
            <td class="pz-cell px-3 py-2.5 align-middle font-mono font-semibold text-gray-900 dark:text-gray-50">
              <template v-if="tokenIntervals(m).length">
                <div
                  v-for="(iv, idx) in tokenIntervals(m)"
                  :key="idx"
                  class="whitespace-nowrap text-xs leading-5"
                >
                  <span class="mr-1 font-sans font-normal text-gray-400 dark:text-dark-500" :title="tierHint(m)">{{ tierLabel(iv) }}</span>
                  {{ paidPerMillion(iv.input_price, period) }}
                </div>
              </template>
              <template v-else>{{ paidPerMillion(m.pricing?.input_price, period) }}</template>
            </td>
            <td class="pz-cell px-3 py-2.5 align-middle font-mono font-semibold text-gray-900 dark:text-gray-50">
              <template v-if="tokenIntervals(m).length">
                <div
                  v-for="(iv, idx) in tokenIntervals(m)"
                  :key="idx"
                  class="whitespace-nowrap text-xs leading-5"
                  :title="tierHint(m)"
                >
                  {{ paidPerMillion(iv.output_price, period) }}
                </div>
              </template>
              <template v-else>{{ paidPerMillion(m.pricing?.output_price, period) }}</template>
            </td>
            <td class="pz-cell px-3 py-2.5 align-middle">
              <template v-if="hasTierCachePricing(tokenIntervals(m))">
                <div
                  v-for="(iv, idx) in tokenIntervals(m)"
                  :key="idx"
                  class="whitespace-nowrap font-mono text-xs leading-5 text-gray-800 dark:text-gray-200"
                  :title="tierHint(m)"
                >
                  <template v-if="iv.cache_write_price != null || iv.cache_write_1h_price != null || iv.cache_write_12h_price != null || iv.cache_read_price != null">
                    <span class="font-sans font-normal text-gray-400 dark:text-dark-500">{{ t('modelPlaza.table.cacheWriteShort') }}</span>
                    {{ paidPerMillion(iv.cache_write_price, period) }}
                    <template v-if="iv.cache_write_1h_price != null"
                      ><span class="font-sans font-normal text-gray-400 dark:text-dark-500"> (1h </span>{{ paidPerMillion(iv.cache_write_1h_price, period)
                      }}<span class="font-sans font-normal text-gray-400 dark:text-dark-500">)</span></template
                    ><template v-if="iv.cache_write_12h_price != null"
                      ><span class="font-sans font-normal text-gray-400 dark:text-dark-500"> (12h </span>{{ paidPerMillion(iv.cache_write_12h_price, period)
                      }}<span class="font-sans font-normal text-gray-400 dark:text-dark-500">)</span></template
                    >
                    <span class="ml-1 font-sans font-normal text-gray-400 dark:text-dark-500">{{ t('modelPlaza.table.cacheReadShort') }}</span>
                    {{ paidPerMillion(iv.cache_read_price, period) }}
                  </template>
                  <span v-else class="text-gray-400 dark:text-dark-500">-</span>
                </div>
              </template>
              <div
                v-else-if="hasCachePricing(m)"
                class="space-y-0.5 font-mono text-xs text-gray-800 dark:text-gray-200"
              >
                <div>
                  <span class="mr-1 font-sans font-normal text-gray-400 dark:text-dark-500">{{ t('modelPlaza.table.cacheWrite') }}</span>
                  {{ paidPerMillion(m.pricing?.cache_write_price, period)
                  }}<template v-if="m.pricing?.cache_write_1h_price != null"
                    ><span class="font-sans font-normal text-gray-400 dark:text-dark-500"> (1h </span>{{ paidPerMillion(m.pricing.cache_write_1h_price, period)
                    }}<span class="font-sans font-normal text-gray-400 dark:text-dark-500">)</span></template
                  ><template v-if="m.pricing?.cache_write_12h_price != null"
                    ><span class="font-sans font-normal text-gray-400 dark:text-dark-500"> (12h </span>{{ paidPerMillion(m.pricing.cache_write_12h_price, period)
                    }}<span class="font-sans font-normal text-gray-400 dark:text-dark-500">)</span></template
                  >
                </div>
                <div>
                  <span class="mr-1 font-sans font-normal text-gray-400 dark:text-dark-500">{{ t('modelPlaza.table.cacheRead') }}</span>
                  {{ paidPerMillion(m.pricing?.cache_read_price, period) }}
                </div>
              </div>
              <span v-else class="text-gray-400 dark:text-dark-500">-</span>
            </td>
          </template>

          <!-- 按次 / 按图片计费:实付区整体合并,阶梯芯片或单一按次价 -->
          <template v-else>
            <td colspan="3" class="pz-cell px-3 py-2.5 align-middle">
              <div
                v-if="requestIntervals(m).length"
                class="flex flex-wrap items-center gap-1.5"
              >
                <span
                  v-for="(iv, idx) in requestIntervals(m)"
                  :key="idx"
                  class="inline-flex items-center gap-1 rounded-md bg-gray-100 px-2 py-0.5 font-mono text-xs text-gray-800 dark:bg-dark-700/60 dark:text-gray-200"
                >
                  <span class="font-sans text-gray-400 dark:text-dark-500">{{ tierLabel(iv) }}</span>
                  {{ paidRequestPrice(m, iv.per_request_price)
                  }}<span class="font-sans text-gray-400 dark:text-dark-500">{{ perUnitSuffix(m) }}</span>
                </span>
              </div>
              <template v-else-if="m.pricing?.per_request_price != null">
                <span class="font-mono font-semibold text-gray-900 dark:text-gray-50">
                  {{ paidRequestPrice(m, m.pricing.per_request_price) }}
                </span>
                <span class="ml-1 text-xs text-gray-400 dark:text-dark-500">{{ perUnitSuffix(m) }}</span>
              </template>
              <span v-else class="text-gray-400 dark:text-dark-500">-</span>
            </td>
          </template>

          <!-- 折扣倍率(分时时段行展示 生效倍率×时段倍率;生图独立倍率行展示独立倍率;专属倍率划线展示原倍率) -->
          <td
            class="border-l border-gray-100 py-2.5 pl-3 pr-5 text-right align-middle font-mono text-xs dark:border-dark-700/60"
          >
            <span
              v-if="period"
              class="font-bold text-primary-600 dark:text-primary-400"
              :title="t('modelPlaza.table.timePricingRateHint', { rate: effectiveRate, multiplier: period.multiplier })"
              >{{ periodRate(period) }}x</span
            >
            <span
              v-else-if="usesIndependentMediaRate(m)"
              class="font-bold text-gray-700 dark:text-gray-300"
              >{{ requestRate(m) }}x</span
            >
            <template v-else-if="hasCustomRate">
              <span class="mr-1 text-gray-400 line-through dark:text-dark-500">{{ rateMultiplier }}x</span>
              <span class="font-bold text-primary-600 dark:text-primary-400">{{ effectiveRate }}x</span>
            </template>
            <span v-else class="font-bold text-gray-700 dark:text-gray-300">{{ effectiveRate }}x</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import { platformAccentColor, platformBadgeLightClass, platformLabel } from '@/utils/platformColors'
import {
  BILLING_MODE_TOKEN,
  BILLING_MODE_IMAGE,
  BILLING_MODE_VIDEO,
  REASONING_EFFORT_LEVELS,
  type BillingMode
} from '@/constants/channel'
import type {
  ModelPlazaAsyncMediaType,
  ModelPlazaAsyncVideoDurationRule,
  ModelPlazaAsyncVideoResolution,
  PlazaModel,
  PlazaTimePricingPeriod
} from '@/api/modelPlaza'
import type { UserPricingInterval } from '@/api/channels'

const BUILTIN_ASYNC_DOC_MODELS = new Set([
  'seedance-2.6-flash',
  'seedance-2.6',
  'seedance-2.5',
  'seedance-2.5-flash',
  'seedance-2.0',
  'seedance-2.0-fast',
  'seedance-2.0-mini',
  'happywan',
  'happywan-prime',
  'muse-video-2.0',
  'seed-audio-1.5',
  'seedream-5.5',
  'muse-image-2.0'
])

const ASYNC_MODEL_ORDER: Record<string, number> = {
  'seedance-2.6': 1,
  'seedance-2.6-flash': 2,
  'seedance-2.5': 3,
  'seedance-2.5-flash': 4,
  'seedance-2.0': 5,
  'seedance-2.0-fast': 6,
  'seedance-2.0-mini': 7,
  happywan: 8,
  'happywan-prime': 9,
  'muse-video-2.0': 10,
  'seed-audio-1.5': 11,
  'seedream-5.5': 12,
  'muse-image-2.0': 13
}

const VIDEO_RES_ORDER: ModelPlazaAsyncVideoResolution[] = ['480p', '720p', '1080p', '4k']

function reasoningEffortMultipliers(model: PlazaModel): [string, number][] {
  const multipliers = model.pricing?.reasoning_effort_multipliers
  return REASONING_EFFORT_LEVELS.flatMap(effort => {
    const multiplier = multipliers?.[effort]
    return typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier > 0
      ? [[effort, multiplier] as [string, number]]
      : []
  })
}

const props = defineProps<{
  models: PlazaModel[]
  /** 分组平台;实付分区底色随平台着色,未知平台回退品牌青。 */
  platform?: string
  /** 分组默认倍率。 */
  rateMultiplier: number
  /** 用户专属倍率;与默认不同,实付价按此计算并划线展示原倍率。 */
  userRateMultiplier?: number | null
  /** 生图独立倍率:true 时图片计费模型的实付倍率取 imageRateMultiplier,不取分组/专属倍率。 */
  imageRateIndependent?: boolean
  imageRateMultiplier?: number | null
  /** 视频独立倍率开启时，覆盖分组/用户专属倍率，与后端视频计费保持一致。 */
  videoRateIndependent?: boolean
  videoRateMultiplier?: number | null
  /**
   * 高峰窗口描述(含倍率与服务器时区标注),空串/缺省 = 分组未启用高峰。
   * 表格所有价格均为不含高峰因子的口径,该窗口仅用于分时时段行的 tooltip 披露:
   * 与高峰重叠的部分实付还会再乘高峰倍率。
   */
  peakWindow?: string
  peakRateMultiplier?: number | null
}>()

const { t } = useI18n()
const { copyToClipboard } = useClipboard()

/** 实付分区只从平台拿一个主色,浅底/标题/下划线全部由 scoped CSS 用 color-mix 派生。 */
const accentStyle = computed(() => ({ '--plaza-accent': platformAccentColor(props.platform ?? '') }))

const PER_MILLION = 1_000_000

function isFinitePrice(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

function asyncMediaType(m: PlazaModel): ModelPlazaAsyncMediaType | null {
  if (m.media_type === 'video' || m.media_type === 'audio' || m.media_type === 'image') {
    return m.media_type
  }
  if (m.billing_mode === 'async_video' || m.platform === 'async_video') return 'video'
  if (m.billing_mode === 'async_audio' || m.platform === 'async_audio') return 'audio'
  if (m.billing_mode === 'async_image' || m.platform === 'async_image') return 'image'
  if (m.async_pricing?.video) return 'video'
  if (m.async_pricing?.audio) return 'audio'
  if (m.async_pricing?.image) return 'image'
  return null
}

function isAsyncModel(m: PlazaModel): boolean {
  return asyncMediaType(m) !== null
}

const isPureAsyncGroup = computed(
  () => props.models.length > 0 && props.models.every((m) => isAsyncModel(m))
)

const isPureSyncImageGroup = computed(
  () =>
    props.models.length > 0 &&
    props.models.every((m) => !isAsyncModel(m) && billingMode(m) === BILLING_MODE_IMAGE)
)

function isVideoPerToken(m: PlazaModel): boolean {
  if (asyncMediaType(m) !== 'video') return false
  const vp = m.async_pricing?.video
  if (!vp) return false
  if (vp.billing_mode === 'per_token') return true
  if (vp.billing_mode === 'per_second') return false
  const hasSecPrice =
    isFinitePrice(vp.without_video_input_price_per_sec) ||
    isFinitePrice(vp.with_video_input_price_per_sec) ||
    Object.values(vp.resolution_prices ?? {}).some(
      (tier) =>
        isFinitePrice(tier?.without_video_input_price_per_sec) ||
        isFinitePrice(tier?.with_video_input_price_per_sec)
    )
  const hasTokenPrice =
    isFinitePrice(vp.without_video_input_price_per_million_tokens) ||
    isFinitePrice(vp.with_video_input_price_per_million_tokens) ||
    Object.values(vp.resolution_prices ?? {}).some(
      (tier) =>
        isFinitePrice(tier?.without_video_input_price_per_million_tokens) ||
        isFinitePrice(tier?.with_video_input_price_per_million_tokens)
    )
  return !hasSecPrice && hasTokenPrice
}

function videoUnitSuffix(m: PlazaModel): string {
  return isVideoPerToken(m)
    ? t('modelPlaza.table.perMillionTokens')
    : t('modelPlaza.table.perSecond')
}

const pureAsyncUnitLabel = computed(() => {
  if (!isPureAsyncGroup.value) return ''
  const types = new Set(props.models.map((m) => asyncMediaType(m)).filter(Boolean))
  if (types.size !== 1) return ''
  const only = [...types][0]
  if (only === 'video') {
    const allPerToken = props.models.every((m) => isVideoPerToken(m))
    const allPerSecond = props.models.every((m) => !isVideoPerToken(m))
    if (allPerToken) return t('modelPlaza.table.unitPerMillionTokens')
    if (allPerSecond) return t('modelPlaza.table.unitPerSecond')
    return ''
  }
  if (only === 'audio') return t('modelPlaza.table.unitPerSecond')
  if (only === 'image') return t('modelPlaza.table.unitPerImage')
  return ''
})

function displayPlatformLabel(p: string): string {
  if (p === 'async_video') return t('modelPlaza.platforms.async_video')
  if (p === 'async_audio') return t('modelPlaza.platforms.async_audio')
  if (p === 'async_image') return t('modelPlaza.platforms.async_image')
  return platformLabel(p)
}

function isFlatPerImagePlazaModel(m: PlazaModel): boolean {
  const name = m.name.trim().toLowerCase()
  return name === 'muse-image-2.0' || name === 'muse-image-2'
}

function hasModelDoc(m: PlazaModel): boolean {
  if (typeof m.has_doc === 'boolean') return m.has_doc
  const normalized = m.name.trim().toLowerCase()
  return BUILTIN_ASYNC_DOC_MODELS.has(normalized) || normalized === 'muse-image-2'
}

function modelDocPath(m: PlazaModel): string {
  return `/api-docs/${encodeURIComponent(m.name)}`
}

function asyncBillingModeLabel(m: PlazaModel): string {
  const media = asyncMediaType(m)
  if (media === 'video') return t('modelPlaza.table.asyncVideoMode')
  if (media === 'audio') return t('modelPlaza.table.asyncAudioMode')
  return t('modelPlaza.table.asyncImageMode')
}

function modelResolutions(m: PlazaModel): string[] {
  const set = new Set<string>()
  for (const r of m.resolutions ?? []) {
    const norm = r.trim().toLowerCase()
    if (norm) set.add(norm)
  }
  for (const r of Object.keys(m.async_pricing?.video?.resolution_prices ?? {})) {
    const norm = r.trim().toLowerCase()
    if (norm) set.add(norm)
  }
  return [...set].sort((a, b) => {
    const ia = VIDEO_RES_ORDER.indexOf(a as ModelPlazaAsyncVideoResolution)
    const ib = VIDEO_RES_ORDER.indexOf(b as ModelPlazaAsyncVideoResolution)
    if (ia !== -1 && ib !== -1) return ia - ib
    if (ia !== -1) return -1
    if (ib !== -1) return 1
    return a.localeCompare(b)
  })
}

function videoDurationRule(m: PlazaModel): ModelPlazaAsyncVideoDurationRule | null {
  const rule = m.async_pricing?.video?.video_input_duration_rule
  if (rule === 'output_only' || rule === 'output_plus_input') return rule
  return null
}

interface AsyncVideoPriceRow {
  resolution: string
  label: string
  withoutVideo: number | null
  withVideo: number | null
}

function asyncVideoPriceRows(m: PlazaModel): AsyncVideoPriceRow[] {
  const vp = m.async_pricing?.video
  if (!vp) return []
  const perToken = isVideoPerToken(m)
  const rpMap = vp.resolution_prices ?? {}
  const orderedRes = modelResolutions(m)
  const baseWithout = perToken
    ? vp.without_video_input_price_per_million_tokens
    : vp.without_video_input_price_per_sec
  const baseWith = perToken
    ? vp.with_video_input_price_per_million_tokens
    : vp.with_video_input_price_per_sec

  if (orderedRes.length === 0) {
    const withoutVal = isFinitePrice(baseWithout) ? baseWithout : null
    const withVal = isFinitePrice(baseWith) ? baseWith : null
    if (withoutVal == null && withVal == null) return []
    return [
      {
        resolution: 'default',
        label: t('modelPlaza.table.defaultTier'),
        withoutVideo: withoutVal,
        withVideo: withVal
      }
    ]
  }

  return orderedRes.map((res) => {
    const tier = rpMap[res as ModelPlazaAsyncVideoResolution]
    const tierWithout = perToken
      ? tier?.without_video_input_price_per_million_tokens
      : tier?.without_video_input_price_per_sec
    const tierWith = perToken
      ? tier?.with_video_input_price_per_million_tokens
      : tier?.with_video_input_price_per_sec
    const withoutVal = isFinitePrice(tierWithout)
      ? tierWithout
      : isFinitePrice(baseWithout)
        ? baseWithout
        : null
    const withVal = isFinitePrice(tierWith)
      ? tierWith
      : isFinitePrice(baseWith)
        ? baseWith
        : null
    return {
      resolution: res,
      label: res,
      withoutVideo: withoutVal,
      withVideo: withVal
    }
  })
}

interface AsyncImagePriceItem {
  key: string
  label: string
  price: number | null
  unitSuffix: string
  freeText?: string
}

function asyncImagePriceItems(m: PlazaModel): AsyncImagePriceItem[] {
  const ip = m.async_pricing?.image
  const perImage = t('modelPlaza.table.perUnitImage')
  if (isFlatPerImagePlazaModel(m)) {
    const items: AsyncImagePriceItem[] = []
    if (isFinitePrice(ip?.default_price)) {
      items.push({
        key: 'default',
        label: t('modelPlaza.table.imagePerImagePrice'),
        price: ip.default_price,
        unitSuffix: perImage
      })
    }
    if (isFinitePrice(ip?.reference_image_price)) {
      if (ip.reference_image_price > 0) {
        items.push({
          key: 'reference',
          label: t('modelPlaza.table.imageReferencePrice'),
          price: ip.reference_image_price,
          unitSuffix: perImage
        })
      } else {
        items.push({
          key: 'reference',
          label: t('modelPlaza.table.imageReferencePrice'),
          price: null,
          unitSuffix: '',
          freeText: t('modelPlaza.table.imageReferenceFree')
        })
      }
    }
    return items
  }
  const items: AsyncImagePriceItem[] = [
    {
      key: 'reference',
      label: t('modelPlaza.table.imageReferencePrice'),
      price: isFinitePrice(ip?.reference_image_price) ? ip.reference_image_price : null,
      unitSuffix: perImage
    },
    {
      key: '1k',
      label: t('modelPlaza.table.imageTier1k'),
      price: isFinitePrice(ip?.price_1k) ? ip.price_1k : null,
      unitSuffix: perImage
    },
    {
      key: '2k',
      label: t('modelPlaza.table.imageTier2k'),
      price: isFinitePrice(ip?.price_2k) ? ip.price_2k : null,
      unitSuffix: perImage
    },
    {
      key: 'default',
      label: t('modelPlaza.table.imageDefaultPrice'),
      price: isFinitePrice(ip?.default_price) ? ip.default_price : null,
      unitSuffix: perImage
    }
  ]
  if (isFinitePrice(ip?.layer_price)) {
    items.push({
      key: 'layer',
      label: t('modelPlaza.table.imageLayerPrice'),
      price: ip.layer_price,
      unitSuffix: t('modelPlaza.table.perUnitLayer')
    })
  }
  return items
}

function hasConfiguredAsyncPrice(m: PlazaModel): boolean {
  if (m.pricing_configured === false) return false
  const media = asyncMediaType(m)
  if (media === 'video') {
    return asyncVideoPriceRows(m).some((row) => row.withoutVideo != null || row.withVideo != null)
  }
  if (media === 'audio') {
    const ap = m.async_pricing?.audio
    return (
      isFinitePrice(ap?.without_video_input_price_per_sec) ||
      isFinitePrice(ap?.with_video_input_price_per_sec)
    )
  }
  if (media === 'image') {
    const ip = m.async_pricing?.image
    if (isFlatPerImagePlazaModel(m)) {
      return isFinitePrice(ip?.default_price) || isFinitePrice(ip?.reference_image_price)
    }
    return (
      isFinitePrice(ip?.reference_image_price) ||
      isFinitePrice(ip?.price_1k) ||
      isFinitePrice(ip?.price_2k) ||
      isFinitePrice(ip?.layer_price) ||
      isFinitePrice(ip?.default_price)
    )
  }
  return false
}

/**
 * 展示顺序:
 * 1. token 计费的排在前,按图/按次计费其次,异步多模态按目录顺序排后;
 * 2. token 组内按官方输出价从高到低,无官方价的排最后;
 * 3. 同价按名称降序(新版本号在前,如 gpt-5.6 先于 gpt-5.5)。
 */
const sortedModels = computed(() => {
  return [...props.models].sort((a, b) => {
    const aa = isAsyncModel(a)
    const ab = isAsyncModel(b)
    if (aa && ab) {
      const oa = ASYNC_MODEL_ORDER[a.name.trim().toLowerCase()] ?? Number.MAX_SAFE_INTEGER
      const ob = ASYNC_MODEL_ORDER[b.name.trim().toLowerCase()] ?? Number.MAX_SAFE_INTEGER
      if (oa !== ob) return oa - ob
      return a.name.localeCompare(b.name)
    }
    if (aa !== ab) return aa ? 1 : -1

    const ta = billingMode(a) === BILLING_MODE_TOKEN
    const tb = billingMode(b) === BILLING_MODE_TOKEN
    if (ta !== tb) return ta ? -1 : 1
    const pa = a.official_pricing?.output_price ?? null
    const pb = b.official_pricing?.output_price ?? null
    if (pa != null && pb != null && pa !== pb) return pb - pa
    if (pa != null && pb == null) return -1
    if (pa == null && pb != null) return 1
    return b.name.localeCompare(a.name)
  })
})

const effectiveRate = computed(() => props.userRateMultiplier ?? props.rateMultiplier)
const hasCustomRate = computed(
  () => props.userRateMultiplier != null && props.userRateMultiplier !== props.rateMultiplier
)

function billingMode(m: PlazaModel): BillingMode {
  return (m.pricing?.billing_mode || BILLING_MODE_TOKEN) as BillingMode
}

function billingModeLabel(m: PlazaModel): string {
  return billingMode(m) === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perImage')
    : t('modelPlaza.table.perRequest')
}

/** 价格统一保底 2 位小数,更长的有效小数原样保留。 */
const MIN_DECIMALS = 2

/** 异步单价乘生效倍率(user_rate_multiplier ?? group.rate_multiplier)，按人民币 ¥ 展示。 */
function paidAsyncPrice(value: number | null | undefined): string {
  if (!isFinitePrice(value)) return '-'
  return formatScaled(value * effectiveRate.value, 1, MIN_DECIMALS)
}

/** 表格行:每个模型一行标准价;配置了分时倍率的模型再按时段各加一行。 */
interface PlazaRow {
  model: PlazaModel
  period: PlazaTimePricingPeriod | null
  key: string
}

const rows = computed<PlazaRow[]>(() =>
  sortedModels.value.flatMap((m) => {
    const base: PlazaRow = { model: m, period: null, key: `${m.platform}:${m.name}` }
    const periodRows = timePeriods(m).map<PlazaRow>((p, idx) => ({
      model: m,
      period: p,
      key: `${m.platform}:${m.name}:${idx}`
    }))
    return [base, ...periodRows]
  })
)

/** 时段行的生效倍率 = 生效倍率 × 时段倍率(去掉浮点噪声)。 */
function periodRate(period: PlazaTimePricingPeriod): number {
  return Math.round(effectiveRate.value * period.multiplier * 1000) / 1000
}

/** 实付价 = 渠道单价 × 生效倍率(时段行再乘时段倍率),按 ¥/1M token 展示。 */
function paidPerMillion(value: number | null | undefined, period: PlazaTimePricingPeriod | null = null): string {
  if (value == null) return '-'
  const rate = period ? periodRate(period) : effectiveRate.value
  return formatScaled(value * rate, PER_MILLION, MIN_DECIMALS)
}

/** 图片和视频分别使用对应的独立倍率开关(异步分组不走独立倍率)。 */
function usesIndependentMediaRate(m: PlazaModel): boolean {
  if (isAsyncModel(m)) return false
  return (
    (billingMode(m) === BILLING_MODE_IMAGE && props.imageRateIndependent === true) ||
    (billingMode(m) === BILLING_MODE_VIDEO && props.videoRateIndependent === true)
  )
}

/** 非 token 行的生效倍率，图片和视频可分别覆盖通用倍率。 */
function requestRate(m: PlazaModel): number {
  if (billingMode(m) === BILLING_MODE_VIDEO && props.videoRateIndependent === true) {
    return Math.max(0, props.videoRateMultiplier ?? 1)
  }
  return billingMode(m) === BILLING_MODE_IMAGE && props.imageRateIndependent === true
    ? (props.imageRateMultiplier ?? 1)
    : effectiveRate.value
}

/** 非 token 单价乘该行生效倍率，不换算为每百万 token。 */
function paidRequestPrice(m: PlazaModel, value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value * requestRate(m), 1, MIN_DECIMALS)
}

/** 非 token 计费的单位后缀:按图片 → “/ 张”,按次 → “/ 次”。 */
function perUnitSuffix(m: PlazaModel): string {
  return billingMode(m) === BILLING_MODE_IMAGE
    ? t('modelPlaza.table.perUnitImage')
    : t('modelPlaza.table.perUnitRequest')
}

function hasCachePricing(m: PlazaModel): boolean {
  return m.pricing?.cache_write_price != null || m.pricing?.cache_write_1h_price != null || m.pricing?.cache_write_12h_price != null || m.pricing?.cache_read_price != null
}

/** 分时倍率时段(后端只给出倍率 ≠ 1 的时段,已升序)。 */
function timePeriods(m: PlazaModel): PlazaTimePricingPeriod[] {
  return m.time_pricing?.periods ?? []
}

/**
 * 时段行 tooltip:仅工作日生效的配置换用带周末回落说明的文案;
 * 分组启用高峰倍率时追加披露——本行价格不含高峰因子,与高峰窗口重叠的部分实付再乘高峰倍率。
 */
function timePricingRowHint(m: PlazaModel): string {
  const key = m.time_pricing?.weekdays_only
    ? 'modelPlaza.table.timePricingRowHintWeekdays'
    : 'modelPlaza.table.timePricingRowHint'
  let hint = t(key, { timezone: m.time_pricing?.timezone })
  if (props.peakWindow) {
    hint += t('modelPlaza.table.timePricingRowHintPeak', {
      window: props.peakWindow,
      multiplier: props.peakRateMultiplier ?? 1
    })
  }
  return hint
}

/** “00:30–08:30”;整分钟的 HH:mm:ss 省略秒。 */
function formatTimeWindow(p: PlazaTimePricingPeriod): string {
  const clock = (v: string) => v.replace(/^(\d{2}:\d{2}):00$/, '$1')
  return `${clock(p.start_time)}–${clock(p.end_time)}`
}

/** 上下文档位按下限升序展示(后端已升序,此处兜底)。 */
function sortByContext(intervals: UserPricingInterval[]): UserPricingInterval[] {
  return [...intervals].sort((a, b) => a.min_tokens - b.min_tokens)
}

/** token 模式的阶梯定价(内联进输入/输出列)。 */
function tokenIntervals(m: PlazaModel): UserPricingInterval[] {
  return sortByContext(m.pricing?.intervals ?? []).map(iv => resolveIntervalPrices(iv, m.pricing!))
}

/** 任一档带缓存价才按档渲染缓存列;否则沿用平价的写入/读取两行。 */
function hasTierCachePricing(intervals: UserPricingInterval[]): boolean {
  return intervals.some((iv) =>
    iv.cache_write_price != null || iv.cache_write_1h_price != null || iv.cache_write_12h_price != null || iv.cache_read_price != null ||
    iv.cache_write_multiplier != null || iv.cache_read_multiplier != null
  )
}

/** 档位说明:整单按档计价,或(平台旧规则)仅超出部分按档计价。 */
function tierHint(m: PlazaModel): string {
  return m.long_context_basis === 'marginal'
    ? t('modelPlaza.table.tierHintMarginal')
    : t('modelPlaza.table.tierHint')
}

/** 按次/按图模式的阶梯定价(仅保留配了按次价的档位)。 */
function requestIntervals(m: PlazaModel): UserPricingInterval[] {
  return (m.pricing?.intervals ?? []).filter((iv) => iv.per_request_price != null)
}

/**
 * 档位标签:优先后端/管理员给出的 tier_label,否则按区间生成统一形态——
 * 有上限为「≤上限」,末档为「>下限」;档位升序排列,相邻的 ≤100K / ≤200K 即表示 (100K,200K]。
 */
function tierLabel(iv: UserPricingInterval): string {
  if (iv.tier_label) return iv.tier_label
  const { min_tokens: min, max_tokens: max } = iv
  return max == null ? `>${formatTokenCount(min)}` : `≤${formatTokenCount(max)}`
}

function formatTokenCount(n: number): string {
  if (n >= 1_000_000) return `${trimZero(n / 1_000_000)}M`
  if (n >= 1_000) return `${trimZero(n / 1_000)}K`
  return String(n)
}

function trimZero(n: number): string {
  return String(Math.round(n * 100) / 100)
}
</script>

<style scoped>
/* 实付分区配色统一从 --plaza-accent(平台主色)派生,新增平台无需扩展样式 */
.plaza-pricing-table {
  --pz-title: color-mix(in srgb, var(--plaza-accent) 88%, black);
  --pz-bg: color-mix(in srgb, var(--plaza-accent) 7%, transparent);
  --pz-bg-hover: color-mix(in srgb, var(--plaza-accent) 13%, transparent);
}

.dark .plaza-pricing-table {
  --pz-title: color-mix(in srgb, var(--plaza-accent) 70%, white);
  --pz-bg: color-mix(in srgb, var(--plaza-accent) 6%, transparent);
  --pz-bg-hover: color-mix(in srgb, var(--plaza-accent) 10%, transparent);
}

.pz-bg,
.pz-cell {
  background-color: var(--pz-bg);
}

.pz-cell {
  transition: background-color 150ms cubic-bezier(0.4, 0, 0.2, 1);
}

tbody tr:hover .pz-cell {
  background-color: var(--pz-bg-hover);
}

.pz-title {
  /* color-mix 不可用的老浏览器回退为平台原色 */
  color: var(--plaza-accent);
  color: var(--pz-title);
  border-color: color-mix(in srgb, var(--pz-title) 30%, transparent);
}

.pz-unit {
  color: color-mix(in srgb, var(--pz-title) 62%, transparent);
}
</style>

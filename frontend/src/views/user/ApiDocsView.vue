<template>
  <AppLayout>
    <div class="mx-auto max-w-[1440px]">
      <div class="flex flex-col gap-6 lg:flex-row lg:items-start">
        <!-- Left Sidebar: Model API Catalog Directory -->
        <aside
          class="w-full shrink-0 lg:sticky lg:top-20 lg:w-72 xl:w-80"
          data-testid="api-docs-sidebar"
        >
          <div
            data-testid="api-docs-sidebar-card"
            class="flex max-h-[60vh] flex-col overflow-hidden rounded-2xl border border-gray-200/80 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-900 lg:max-h-[calc(100vh-7.5rem)]"
          >
            <!-- Fixed Sidebar Header + Search + Collapse/Expand All -->
            <div class="shrink-0">
              <div class="mb-3 flex items-center justify-between gap-2">
                <div class="flex min-w-0 items-center gap-2">
                  <Icon name="book" size="sm" class="shrink-0 text-primary-600 dark:text-primary-400" />
                  <h2 class="truncate text-sm font-semibold text-gray-900 dark:text-white">
                    {{ t('apiDocs.sidebar.heading') }}
                  </h2>
                </div>
                <span
                  data-testid="api-docs-total-count"
                  class="shrink-0 rounded-full bg-gray-100 px-2 py-0.5 text-[11px] font-medium text-gray-600 dark:bg-dark-800 dark:text-gray-300"
                >
                  {{ ASYNC_MODEL_DOCS.length }}
                </span>
              </div>

              <!-- Model Search -->
              <div class="relative mb-2.5">
                <Icon
                  name="search"
                  size="sm"
                  class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
                />
                <input
                  v-model="modelSearch"
                  type="text"
                  data-testid="api-docs-model-search"
                  :placeholder="t('apiDocs.sidebar.searchPlaceholder')"
                  class="w-full rounded-xl border border-gray-200 bg-gray-50 py-2 pl-9 pr-8 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-primary-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-500/20 dark:border-dark-700 dark:bg-dark-800 dark:text-white dark:placeholder-dark-400 dark:focus:border-primary-400 dark:focus:bg-dark-900"
                />
                <button
                  v-if="modelSearch"
                  type="button"
                  data-testid="api-docs-model-search-clear"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 rounded p-0.5 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200"
                  @click="modelSearch = ''"
                >
                  <Icon name="x" size="xs" />
                </button>
              </div>

              <!-- Collapse / Expand All Bar -->
              <div
                v-if="filteredModelGroups.length > 0"
                class="flex items-center justify-between border-b border-gray-100 pb-2.5 dark:border-dark-800"
              >
                <span class="text-[11px] tabular-nums text-gray-400 dark:text-dark-400">
                  {{ isSearchingModels ? `${filteredModelCount} / ${ASYNC_MODEL_DOCS.length}` : '' }}
                </span>
                <button
                  type="button"
                  data-testid="api-docs-toggle-all-groups"
                  class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-gray-100"
                  @click="toggleAllGroups"
                >
                  <Icon
                    :name="allVisibleGroupsCollapsed ? 'chevronDown' : 'chevronUp'"
                    size="xs"
                    class="text-gray-400 dark:text-dark-400"
                  />
                  <span>
                    {{ allVisibleGroupsCollapsed ? t('apiDocs.sidebar.expandAll') : t('apiDocs.sidebar.collapseAll') }}
                  </span>
                </button>
              </div>
            </div>

            <!-- Scrollable Grouped Model List -->
            <div
              data-testid="api-docs-sidebar-list"
              class="api-docs-sidebar-scroll min-h-0 flex-1 overflow-y-auto overscroll-contain pr-1 pt-2.5"
            >
              <div v-if="filteredModelGroups.length > 0" class="space-y-3 pb-1">
                <div
                  v-for="group in filteredModelGroups"
                  :key="group.mediaType"
                  :data-testid="`api-docs-group-${group.mediaType}`"
                  class="space-y-1.5"
                >
                  <button
                    type="button"
                    :data-testid="`api-docs-group-toggle-${group.mediaType}`"
                    :aria-expanded="isGroupExpanded(group.mediaType) ? 'true' : 'false'"
                    :aria-controls="isGroupExpanded(group.mediaType) ? `api-docs-group-items-${group.mediaType}` : undefined"
                    class="group/header flex w-full items-center justify-between rounded-lg px-2 py-1.5 text-left transition-colors hover:bg-gray-100/80 dark:hover:bg-dark-800/80"
                    @click="toggleGroup(group.mediaType)"
                  >
                    <span class="flex min-w-0 items-center gap-1.5">
                      <Icon
                        name="chevronDown"
                        size="xs"
                        :class="[
                          'shrink-0 text-gray-400 transition-transform duration-200 group-hover/header:text-gray-600 dark:text-dark-400 dark:group-hover/header:text-gray-200',
                          isGroupExpanded(group.mediaType) ? 'rotate-0' : '-rotate-90'
                        ]"
                      />
                      <span
                        v-if="group.mediaType === 'volcengine_official'"
                        class="h-1.5 w-1.5 shrink-0 rounded-full bg-indigo-500 dark:bg-violet-400"
                      />
                      <span
                        :class="[
                          'truncate text-xs font-semibold uppercase tracking-wider',
                          group.mediaType === 'volcengine_official'
                            ? 'text-indigo-700 group-hover/header:text-indigo-800 dark:text-violet-300 dark:group-hover/header:text-violet-200'
                            : 'text-gray-500 group-hover/header:text-gray-800 dark:text-dark-400 dark:group-hover/header:text-gray-200'
                        ]"
                      >
                        {{ group.label }}
                      </span>
                      <span
                        v-if="!isGroupExpanded(group.mediaType) && group.mediaType === currentDoc.mediaType"
                        class="h-1.5 w-1.5 shrink-0 rounded-full bg-primary-500"
                      />
                    </span>
                    <span class="shrink-0 rounded-md bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-500 transition-colors group-hover/header:bg-gray-200/70 dark:bg-dark-800 dark:text-dark-400 dark:group-hover/header:bg-dark-700">
                      {{ group.items.length }}
                    </span>
                  </button>

                  <div
                    v-if="isGroupExpanded(group.mediaType)"
                    :id="`api-docs-group-items-${group.mediaType}`"
                    :data-testid="`api-docs-group-items-${group.mediaType}`"
                    class="space-y-1"
                  >
                    <button
                      v-for="item in group.items"
                      :key="item.id"
                      type="button"
                      :data-testid="`api-docs-nav-${item.id}`"
                      :aria-current="currentDoc.id === item.id ? 'page' : undefined"
                      :class="[
                        'group flex w-full flex-col gap-1 rounded-xl border px-3 py-2.5 text-left transition-all',
                        currentDoc.id === item.id
                          ? 'border-primary-500/40 bg-primary-50/80 shadow-sm dark:border-primary-500/40 dark:bg-primary-900/20'
                          : 'border-transparent hover:border-gray-200 hover:bg-gray-50 dark:hover:border-dark-700 dark:hover:bg-dark-800/70'
                      ]"
                      @click="selectModel(item.id)"
                    >
                      <div class="flex items-center justify-between gap-2">
                        <span
                          :class="[
                            'truncate font-mono text-xs font-semibold',
                            currentDoc.id === item.id
                              ? 'text-primary-700 dark:text-primary-300'
                              : 'text-gray-900 group-hover:text-primary-600 dark:text-gray-100 dark:group-hover:text-primary-400'
                          ]"
                        >
                          {{ item.id }}
                        </span>
                        <span
                          v-if="isModelEnabledInPlaza(item.id)"
                          :data-testid="`api-docs-enabled-badge-${item.id}`"
                          class="inline-flex shrink-0 items-center gap-1 rounded-full bg-emerald-50 px-1.5 py-0.5 text-[10px] font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                        >
                          <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                          {{ t('apiDocs.sidebar.enabledBadge') }}
                        </span>
                      </div>
                      <span class="truncate text-[11px] text-gray-500 dark:text-dark-400">
                        {{ localized(item.badge) }}
                      </span>
                    </button>
                  </div>
                </div>
              </div>

              <div v-else class="py-8 text-center text-xs text-gray-500 dark:text-dark-400">
                {{ t('apiDocs.sidebar.empty') }}
              </div>
            </div>
          </div>
        </aside>

        <!-- Main Documentation Content -->
        <div class="min-w-0 flex-1 space-y-6">
          <!-- Top Header Bar -->
          <section
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
            data-testid="api-docs-header"
          >
            <div class="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between">
              <div class="min-w-0 space-y-2.5">
                <div class="flex flex-wrap items-center gap-2">
                  <span
                    :class="[
                      'inline-flex items-center rounded-lg border px-2.5 py-0.5 text-xs font-semibold',
                      mediaTypeBadgeClass(currentDoc.mediaType)
                    ]"
                  >
                    {{ mediaTypeLabel(currentDoc.mediaType) }}
                  </span>
                  <span class="rounded-lg bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600 dark:bg-dark-800 dark:text-gray-300">
                    {{ localized(currentDoc.badge) }}
                  </span>
                  <span
                    v-if="currentLiveGroups.length > 0"
                    class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                  >
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                    {{ t('apiDocs.header.enabledInPlaza') }}
                  </span>
                </div>

                <h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white" data-testid="api-docs-model-title">
                  {{ currentDoc.displayNameLocalized ? localized(currentDoc.displayNameLocalized) : currentDoc.displayName }}
                </h1>

                <p class="max-w-3xl text-sm leading-relaxed text-gray-600 dark:text-gray-300">
                  {{ localized(currentDoc.summary) }}
                </p>

                <!-- Canonical Model ID Copy Pill -->
                <div class="flex flex-wrap items-center gap-2 pt-1">
                  <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
                    {{
                      currentDoc.mediaType === 'volcengine_official'
                        ? t('apiDocs.header.protocolIdLabel')
                        : t('apiDocs.header.modelIdLabel')
                    }}:
                  </span>
                  <div class="inline-flex items-center gap-1.5 rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1 dark:border-dark-700 dark:bg-dark-800">
                    <code class="font-mono text-xs font-semibold text-gray-900 dark:text-gray-100" data-testid="api-docs-model-id">
                      {{ currentDoc.id }}
                    </code>
                    <button
                      type="button"
                      data-testid="api-docs-copy-model-id"
                      class="rounded p-0.5 text-gray-500 transition-colors hover:bg-gray-200/70 hover:text-primary-600 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-primary-400"
                      :title="t('apiDocs.header.copyModelId')"
                      :aria-label="t('apiDocs.header.copyModelId')"
                      @click="handleCopyModelId"
                    >
                      <Icon name="copy" size="xs" />
                    </button>
                  </div>
                </div>

                <!-- Built-in Model Family Chips (e.g. gpt-image series / 7 Seedance standard model IDs) -->
                <div
                  v-if="currentDoc.modelFamily?.length"
                  data-testid="api-docs-model-family"
                  class="flex flex-wrap items-center gap-1.5 pt-1"
                >
                  <span class="text-[11px] font-medium text-gray-500 dark:text-dark-400">
                    {{
                      currentDoc.mediaType === 'volcengine_official'
                        ? t('apiDocs.header.volcengineModelFamilyLabel')
                        : t('apiDocs.header.modelFamilyLabel')
                    }}:
                  </span>
                  <button
                    v-for="modelName in currentDoc.modelFamily"
                    :key="modelName"
                    type="button"
                    class="inline-flex items-center gap-1 rounded-md border border-gray-200 bg-gray-50 px-2 py-0.5 font-mono text-[11px] font-medium text-gray-700 transition-colors hover:border-primary-300 hover:text-primary-600 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:border-primary-500 dark:hover:text-primary-400"
                    @click="copySpecificModelId(modelName)"
                  >
                    <span>{{ modelName }}</span>
                    <Icon name="copy" size="xs" class="opacity-60" />
                  </button>
                  <span class="text-[11px] text-gray-400 dark:text-dark-400">
                    ({{
                      currentDoc.mediaType === 'volcengine_official'
                        ? t('apiDocs.header.volcengineModelFamilyHint')
                        : t('apiDocs.header.modelFamilyHint')
                    }})
                  </span>
                </div>
              </div>

              <!-- Primary Actions -->
              <div class="flex flex-wrap items-center gap-2.5 xl:shrink-0">
                <button
                  type="button"
                  class="btn btn-primary"
                  data-testid="api-docs-download-md-btn"
                  @click="handleDownloadMarkdown"
                >
                  <Icon name="download" size="sm" />
                  <span>{{ t('apiDocs.header.downloadMd') }}</span>
                </button>
                <button
                  type="button"
                  class="btn btn-secondary"
                  data-testid="api-docs-copy-md-btn"
                  @click="handleCopyMarkdown"
                >
                  <Icon name="copy" size="sm" />
                  <span>{{ t('apiDocs.header.copyMd') }}</span>
                </button>
                <router-link
                  :to="{ path: '/model-plaza', query: { embedded: '1', search: plazaSearchQuery } }"
                  class="btn btn-secondary"
                  data-testid="api-docs-plaza-link"
                >
                  <Icon name="dollar" size="sm" />
                  <span>{{ t('apiDocs.header.goToPlaza') }}</span>
                </router-link>
              </div>
            </div>

            <!-- System API Base URL & Auth Quick Bar (Read-only) -->
            <div class="mt-5 grid grid-cols-1 gap-3 border-t border-gray-100 pt-4 dark:border-dark-800 lg:grid-cols-12">
              <div class="flex flex-col justify-end lg:col-span-7">
                <div class="flex items-center justify-between gap-2 rounded-xl border border-gray-200/80 bg-gray-50 px-3 py-2 text-xs dark:border-dark-700 dark:bg-dark-800/70">
                  <span class="shrink-0 text-gray-500 dark:text-dark-400">
                    {{ t('apiDocs.header.baseUrlLabel') }}
                  </span>
                  <div class="flex min-w-0 items-center gap-1.5">
                    <code
                      data-testid="api-docs-base-url-value"
                      class="truncate font-mono font-medium text-gray-900 dark:text-gray-100"
                      :title="effectiveBaseUrl"
                    >
                      {{ effectiveBaseUrl }}
                    </code>
                    <button
                      type="button"
                      data-testid="api-docs-copy-base-url"
                      class="shrink-0 rounded p-0.5 text-gray-500 transition-colors hover:bg-gray-200/70 hover:text-primary-600 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-primary-400"
                      :title="t('apiDocs.header.copyBaseUrl')"
                      :aria-label="t('apiDocs.header.copyBaseUrl')"
                      @click="handleCopyBaseUrl"
                    >
                      <Icon name="copy" size="xs" />
                    </button>
                  </div>
                </div>
              </div>
              <div class="flex flex-col justify-end gap-1.5 lg:col-span-5">
                <div class="flex items-center justify-between rounded-xl border border-gray-200/80 bg-gray-50 px-3 py-2 text-xs dark:border-dark-700 dark:bg-dark-800/70">
                  <span class="text-gray-500 dark:text-dark-400">{{ t('apiDocs.header.authHeaderHint') }}</span>
                  <code class="font-mono font-medium text-gray-900 dark:text-gray-100">Authorization: Bearer $API_KEY</code>
                </div>
                <div
                  v-if="currentDoc.supportsIdempotency"
                  data-testid="api-docs-idempotency-hint"
                  class="flex items-center justify-between rounded-xl border border-gray-200/80 bg-gray-50 px-3 py-1.5 text-xs dark:border-dark-700 dark:bg-dark-800/70"
                >
                  <span class="text-gray-500 dark:text-dark-400">{{ t('apiDocs.header.idempotencyHeaderHint') }}</span>
                  <code class="font-mono font-medium text-gray-900 dark:text-gray-100">Idempotency-Key: &lt;uuid&gt;</code>
                </div>
                <div
                  v-else-if="currentDoc.isSync"
                  class="flex items-center justify-between rounded-xl border border-gray-200/80 bg-gray-50 px-3 py-1.5 text-xs dark:border-dark-700 dark:bg-dark-800/70"
                >
                  <span class="text-gray-500 dark:text-dark-400">{{ t('apiDocs.header.syncContentTypeHint') }}</span>
                  <code class="font-mono font-medium text-gray-900 dark:text-gray-100">JSON / multipart</code>
                </div>
              </div>
            </div>

            <!-- Highlighted Scope Banner (e.g. Seedance-官转 Volcengine Official Protocol) -->
            <div
              v-if="currentDoc.highlightBanner"
              data-testid="api-docs-volcengine-banner"
              class="mt-4 rounded-xl border-2 border-amber-400/70 bg-gradient-to-r from-amber-50/90 via-indigo-50/70 to-violet-50/80 p-4 dark:border-amber-500/50 dark:from-amber-950/40 dark:via-indigo-950/35 dark:to-violet-950/40"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span class="inline-flex items-center gap-1.5 rounded-full bg-indigo-600 px-2.5 py-0.5 text-[11px] font-semibold text-white shadow-sm dark:bg-violet-500">
                  <Icon name="shield" size="xs" />
                  <span>{{ localized(currentDoc.highlightBanner.badge) }}</span>
                </span>
                <span class="text-xs font-bold text-amber-950 dark:text-amber-200">
                  {{ localized(currentDoc.highlightBanner.title) }}
                </span>
              </div>
              <ul class="mt-2.5 space-y-1.5 text-xs leading-relaxed text-gray-800 dark:text-gray-100">
                <li
                  v-for="(point, idx) in currentDoc.highlightBanner.points"
                  :key="idx"
                  class="flex items-start gap-2"
                >
                  <span class="mt-0.5 inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-amber-500/20 font-mono text-[10px] font-bold text-amber-900 dark:bg-amber-400/20 dark:text-amber-200">
                    {{ idx + 1 }}
                  </span>
                  <span class="font-medium">{{ localized(point) }}</span>
                </li>
              </ul>
            </div>

            <!-- Protocol Note Banner -->
            <div
              v-else
              class="mt-4 flex items-start gap-2.5 rounded-xl bg-primary-50/70 px-3.5 py-2.5 text-xs leading-relaxed text-primary-900 dark:bg-primary-900/20 dark:text-primary-200"
            >
              <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-primary-600 dark:text-primary-400" />
              <span>{{ localized(currentDoc.protocolNote) }}</span>
            </div>
          </section>

          <!-- Live Group Pricing Card -->
          <section
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
            data-testid="api-docs-live-pricing"
          >
            <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('apiDocs.pricing.sectionTitle') }}
                </h2>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('apiDocs.pricing.sectionSubtitle') }}
                </p>
              </div>
            </div>

            <div v-if="plazaLoading" class="flex items-center gap-2 py-4 text-xs text-gray-500 dark:text-dark-400">
              <Icon name="refresh" size="sm" class="animate-spin text-primary-500" />
              <span>{{ t('apiDocs.pricing.loading') }}</span>
            </div>

            <div v-else-if="currentLiveGroups.length > 0" class="space-y-4">
              <div
                v-for="gp in currentLiveGroups"
                :key="`${gp.groupId}-${gp.groupName}`"
                class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-4 dark:border-dark-700 dark:bg-dark-800/50"
                :data-testid="`api-docs-pricing-group-${gp.groupId}`"
              >
                <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ gp.groupName }}</span>
                    <span
                      v-if="gp.isExclusive"
                      :data-testid="`api-docs-pricing-group-exclusive-${gp.groupId}`"
                      class="inline-flex items-center gap-1 rounded-md bg-purple-50 px-2 py-0.5 text-[11px] font-medium text-purple-700 dark:bg-purple-900/30 dark:text-purple-300"
                    >
                      <Icon name="shield" size="xs" class="h-3 w-3" />
                      {{ t('apiDocs.pricing.exclusiveBadge') }}
                    </span>
                    <span
                      v-if="gp.userRateMultiplier != null && gp.userRateMultiplier !== gp.rateMultiplier"
                      :title="t('apiDocs.pricing.customRateHint', { defaultRate: gp.rateMultiplier })"
                      class="inline-flex items-center gap-1 rounded-md bg-primary-50 px-2 py-0.5 font-mono text-xs font-semibold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                    >
                      <span class="text-gray-400 line-through dark:text-dark-400">{{ gp.rateMultiplier }}x</span>
                      <span>{{ gp.effectiveRate }}x</span>
                    </span>
                    <span
                      v-else
                      class="rounded-md bg-gray-200/70 px-2 py-0.5 font-mono text-xs font-semibold text-gray-700 dark:bg-dark-700 dark:text-gray-200"
                    >
                      {{ t('apiDocs.pricing.effectiveRate', { rate: gp.effectiveRate }) }}
                    </span>
                    <span
                      v-if="currentDoc.mediaType === 'sync_image' && gp.imageRateIndependent && gp.imageRateMultiplier != null"
                      class="rounded-md bg-cyan-50 px-2 py-0.5 font-mono text-xs font-semibold text-cyan-700 dark:bg-cyan-900/30 dark:text-cyan-300"
                    >
                      {{ t('apiDocs.pricing.imageIndependentRate', { rate: gp.imageRateMultiplier }) }}
                    </span>
                  </div>

                  <span
                    v-if="currentDoc.mediaType === 'video' && gp.pricingConfigured && gp.asyncPricing?.video"
                    :class="[
                      'rounded-md px-2 py-0.5 text-xs font-medium',
                      isLiveVideoPricingPerToken(gp.asyncPricing.video)
                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300'
                        : 'bg-purple-50 text-purple-700 dark:bg-purple-900/30 dark:text-purple-300'
                    ]"
                    data-testid="api-docs-video-billing-rule"
                  >
                    {{
                      isLiveVideoPricingPerToken(gp.asyncPricing.video)
                        ? t('apiDocs.pricing.videoRulePerToken')
                        : (gp.asyncPricing.video.video_input_duration_rule ?? currentDoc.billingRule) === 'output_plus_input'
                          ? t('apiDocs.pricing.videoRuleOutputPlusInput')
                          : t('apiDocs.pricing.videoRuleOutputOnly')
                    }}
                  </span>
                  <span
                    v-else-if="currentDoc.mediaType === 'audio' && gp.pricingConfigured"
                    class="rounded-md bg-sky-50 px-2 py-0.5 text-xs font-medium text-sky-700 dark:bg-sky-900/30 dark:text-sky-300"
                  >
                    {{ t('apiDocs.pricing.audioRuleCeil') }}
                  </span>
                  <span
                    v-else-if="currentDoc.mediaType === 'image' && currentDoc.billingRule === 'image_per_image' && gp.pricingConfigured"
                    class="rounded-md bg-amber-50 px-2 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                    data-testid="api-docs-image-per-image-rule"
                  >
                    {{ t('apiDocs.pricing.imageRulePerImage') }}
                  </span>
                  <span
                    v-else-if="currentDoc.mediaType === 'volcengine_official'"
                    class="rounded-md bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 dark:bg-violet-900/30 dark:text-violet-300"
                    data-testid="api-docs-volcengine-rule-badge"
                  >
                    {{ t('apiDocs.pricing.volcengineRuleBadge') }}
                  </span>
                  <span
                    v-else-if="currentDoc.mediaType === 'sync_image' && gp.pricingConfigured"
                    class="rounded-md bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                  >
                    {{ t('apiDocs.pricing.syncImageRuleBadge') }}
                  </span>
                </div>

                <!-- Volcengine Official Multi-Model Seedance Live Pricing Table -->
                <template v-if="currentDoc.mediaType === 'volcengine_official'">
                  <div
                    v-if="gp.isVolcengineFallbackGroup"
                    data-testid="api-docs-volcengine-fallback-notice"
                    class="mb-3 flex items-start gap-2 rounded-lg border border-amber-200/80 bg-amber-50/80 px-3 py-2 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-200"
                  >
                    <Icon name="infoCircle" size="xs" class="mt-0.5 shrink-0 text-amber-600 dark:text-amber-400" />
                    <span>{{ t('apiDocs.pricing.volcengineFallbackNotice') }}</span>
                  </div>
                  <div
                    v-if="!gp.volcengineModels?.length"
                    class="rounded-lg border border-amber-200/80 bg-amber-50/70 px-3 py-2 text-xs text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-300"
                  >
                    {{ t('apiDocs.pricing.notConfigured') }}
                  </div>
                  <div v-else class="overflow-x-auto" data-testid="api-docs-volcengine-pricing-table">
                    <table class="w-full min-w-[680px] border-collapse text-left text-xs tabular-nums">
                      <thead>
                        <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                          <th class="py-2 pr-3 font-semibold">{{ t('apiDocs.pricing.columns.volcengineModel') }}</th>
                          <th class="px-3 py-2 font-semibold">{{ t('apiDocs.pricing.columns.volcengineBillingMode') }}</th>
                          <th class="px-3 py-2 font-semibold">{{ t('apiDocs.pricing.columns.volcengineWithoutVideo') }}</th>
                          <th class="px-3 py-2 font-semibold">{{ t('apiDocs.pricing.columns.volcengineWithVideo') }}</th>
                          <th class="py-2 pl-3 text-right font-semibold">{{ t('apiDocs.pricing.columns.syncEffectiveRate') }}</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-gray-200/70 dark:divide-dark-700/70">
                        <tr
                          v-for="item in gp.volcengineModels"
                          :key="item.canonicalModelId"
                          :data-testid="`api-docs-volcengine-model-row-${item.canonicalModelId}`"
                        >
                          <td class="py-2.5 pr-3 align-top">
                            <button
                              type="button"
                              :data-testid="`api-docs-volcengine-price-copy-${item.canonicalModelId}`"
                              class="group inline-flex items-center gap-1 font-mono font-semibold text-gray-900 hover:text-indigo-600 dark:text-white dark:hover:text-violet-300"
                              @click="copySpecificModelId(item.canonicalModelId)"
                            >
                              <span>{{ item.canonicalModelId }}</span>
                              <Icon name="copy" size="xs" class="opacity-50 group-hover:opacity-100" />
                            </button>
                            <div class="mt-0.5 font-mono text-[11px] text-gray-500 dark:text-dark-400">
                              {{ t('apiDocs.pricing.volcengineCompatAlias', { officialId: item.officialModelId }) }}
                            </div>
                          </td>
                          <td class="whitespace-nowrap px-3 py-2.5 align-top">
                            <span
                              v-if="!volcengineModelPrices(item, gp.effectiveRate).configured"
                              class="rounded bg-amber-100/80 px-1.5 py-0.5 text-[11px] font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-300"
                            >
                              {{ t('apiDocs.pricing.notConfigured') }}
                            </span>
                            <span
                              v-else-if="volcengineModelPrices(item, gp.effectiveRate).perToken"
                              class="rounded bg-indigo-50 px-1.5 py-0.5 text-[11px] font-medium text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-300"
                            >
                              {{ t('apiDocs.pricing.volcengineModePerToken') }}
                            </span>
                            <span
                              v-else
                              class="rounded bg-purple-50 px-1.5 py-0.5 text-[11px] font-medium text-purple-700 dark:bg-purple-900/30 dark:text-purple-300"
                            >
                              {{ t('apiDocs.pricing.volcengineModePerSecond') }}
                            </span>
                          </td>
                          <td class="px-3 py-2.5 align-top font-mono text-gray-900 dark:text-gray-100">
                            <template v-if="volcengineModelPrices(item, gp.effectiveRate).lines.length > 0">
                              <div
                                v-for="line in volcengineModelPrices(item, gp.effectiveRate).lines"
                                :key="`wo-${line.resolution}`"
                                class="flex items-center gap-1.5 leading-5"
                              >
                                <span class="inline-block w-11 text-[11px] font-semibold text-gray-500 dark:text-dark-400">
                                  {{ line.resolution }}
                                </span>
                                <span class="font-semibold">{{ line.withoutVideo }}</span>
                              </div>
                            </template>
                            <span v-else class="text-gray-400">—</span>
                          </td>
                          <td class="px-3 py-2.5 align-top font-mono text-gray-900 dark:text-gray-100">
                            <template v-if="volcengineModelPrices(item, gp.effectiveRate).lines.length > 0">
                              <div
                                v-for="line in volcengineModelPrices(item, gp.effectiveRate).lines"
                                :key="`wi-${line.resolution}`"
                                class="flex items-center gap-1.5 leading-5"
                              >
                                <span class="inline-block w-11 text-[11px] font-semibold text-gray-500 dark:text-dark-400">
                                  {{ line.resolution }}
                                </span>
                                <span class="font-semibold">{{ line.withVideo }}</span>
                              </div>
                            </template>
                            <span v-else class="text-gray-400">—</span>
                          </td>
                          <td class="whitespace-nowrap py-2.5 pl-3 text-right align-top font-mono font-semibold text-gray-700 dark:text-gray-200">
                            {{ gp.effectiveRate }}x
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </template>

                <!-- Sync OpenAI Image Live Pricing Table -->
                <template v-else-if="currentDoc.mediaType === 'sync_image'">
                  <div
                    v-if="!gp.pricingConfigured || !gp.syncImageModels?.length"
                    class="rounded-lg border border-amber-200/80 bg-amber-50/70 px-3 py-2 text-xs text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-300"
                  >
                    {{ t('apiDocs.pricing.notConfigured') }}
                  </div>
                  <div v-else class="overflow-x-auto" data-testid="api-docs-sync-image-pricing-table">
                    <table class="w-full border-collapse text-left text-xs tabular-nums">
                      <thead>
                        <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                          <th class="py-2 pr-4 font-semibold">{{ t('apiDocs.pricing.columns.syncModel') }}</th>
                          <th class="px-3 py-2 font-semibold">{{ t('apiDocs.pricing.columns.syncBillingMode') }}</th>
                          <th class="px-3 py-2 font-semibold">{{ t('apiDocs.pricing.columns.unitPrice') }}</th>
                          <th class="py-2 pl-3 text-right font-semibold">{{ t('apiDocs.pricing.columns.syncEffectiveRate') }}</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-gray-200/70 dark:divide-dark-700/70">
                        <tr
                          v-for="item in gp.syncImageModels"
                          :key="item.modelName"
                          :data-testid="`api-docs-sync-model-row-${item.modelName}`"
                        >
                          <td class="whitespace-nowrap py-2 pr-4 font-mono font-semibold text-gray-900 dark:text-white">
                            {{ item.modelName }}
                          </td>
                          <td class="whitespace-nowrap px-3 py-2 text-gray-600 dark:text-gray-300">
                            <span class="rounded bg-gray-100 px-1.5 py-0.5 text-[11px] dark:bg-dark-700">
                              {{ syncBillingModeLabel(item.billingMode) }}
                            </span>
                          </td>
                          <td class="px-3 py-2 font-mono font-semibold text-gray-900 dark:text-gray-100">
                            {{ formatSyncImageModelSummary(item, docLocale) }}
                          </td>
                          <td class="whitespace-nowrap py-2 pl-3 text-right font-mono font-semibold text-gray-700 dark:text-gray-200">
                            {{ item.effectiveRate }}x
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </template>

                <!-- Async Not configured fallback -->
                <div
                  v-else-if="!gp.pricingConfigured || !gp.asyncPricing"
                  class="rounded-lg border border-amber-200/80 bg-amber-50/70 px-3 py-2 text-xs text-amber-800 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-300"
                >
                  {{ t('apiDocs.pricing.notConfigured') }}
                </div>

                <!-- Video Live Resolution Pricing Table -->
                <div
                  v-else-if="currentDoc.mediaType === 'video' && gp.asyncPricing.video"
                  class="overflow-x-auto"
                >
                  <table class="w-full border-collapse text-left text-xs tabular-nums">
                    <thead>
                      <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                        <th class="py-2 pr-4 font-semibold">{{ t('apiDocs.pricing.columns.resolution') }}</th>
                        <th class="px-4 py-2 text-right font-semibold">
                          {{
                            isLiveVideoPricingPerToken(gp.asyncPricing.video)
                              ? t('apiDocs.pricing.columns.withoutVideoPerToken')
                              : t('apiDocs.pricing.columns.withoutVideo')
                          }}
                        </th>
                        <th class="py-2 pl-4 text-right font-semibold">
                          {{
                            isLiveVideoPricingPerToken(gp.asyncPricing.video)
                              ? t('apiDocs.pricing.columns.withVideoPerToken')
                              : t('apiDocs.pricing.columns.withVideo')
                          }}
                        </th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-200/70 dark:divide-dark-700/70">
                      <tr v-for="row in buildVideoPriceRows(gp)" :key="row.resolution">
                        <td class="py-2 pr-4 font-mono font-semibold text-gray-900 dark:text-white">{{ row.resolution }}</td>
                        <td class="px-4 py-2 text-right font-mono font-semibold text-gray-900 dark:text-gray-100">{{ row.withoutVideo }}</td>
                        <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-gray-100">{{ row.withVideo }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- Audio Live Pricing Table -->
                <div
                  v-else-if="currentDoc.mediaType === 'audio' && gp.asyncPricing.audio"
                  class="overflow-x-auto"
                >
                  <table class="w-full border-collapse text-left text-xs tabular-nums">
                    <thead>
                      <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                        <th class="py-2 pr-4 font-semibold">{{ t('apiDocs.pricing.columns.audioTier') }}</th>
                        <th class="py-2 pl-4 text-right font-semibold">{{ t('apiDocs.pricing.columns.unitPrice') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-200/70 dark:divide-dark-700/70">
                      <tr>
                        <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.audioWithoutVideo') }}</td>
                        <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                          {{ formatAsyncPrice(gp.asyncPricing.audio.without_video_input_price_per_sec, gp.effectiveRate) }} / s
                        </td>
                      </tr>
                      <tr>
                        <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.audioWithVideo') }}</td>
                        <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                          {{ formatAsyncPrice(gp.asyncPricing.audio.with_video_input_price_per_sec, gp.effectiveRate) }} / s
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- Async Image Live Pricing Table -->
                <div
                  v-else-if="currentDoc.mediaType === 'image' && gp.asyncPricing.image"
                  class="overflow-x-auto"
                >
                  <table class="w-full border-collapse text-left text-xs tabular-nums">
                    <thead>
                      <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                        <th class="py-2 pr-4 font-semibold">{{ t('apiDocs.pricing.columns.imageItem') }}</th>
                        <th class="py-2 pl-4 text-right font-semibold">{{ t('apiDocs.pricing.columns.unitPrice') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-200/70 dark:divide-dark-700/70">
                      <template v-if="currentDoc.billingRule === 'image_per_image'">
                        <tr data-testid="api-docs-image-per-image-price-row">
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.imagePerImagePrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{ formatAsyncPrice(gp.asyncPricing.image.default_price, gp.effectiveRate) }}
                          </td>
                        </tr>
                        <tr data-testid="api-docs-image-ref-price-row">
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.imageRefPrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{
                              gp.asyncPricing.image.reference_image_price != null &&
                              gp.asyncPricing.image.reference_image_price > 0
                                ? formatAsyncPrice(gp.asyncPricing.image.reference_image_price, gp.effectiveRate)
                                : t('apiDocs.pricing.imageRefFree')
                            }}
                          </td>
                        </tr>
                      </template>
                      <template v-else>
                        <tr>
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.imageRefPrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{ formatAsyncPrice(gp.asyncPricing.image.reference_image_price, gp.effectiveRate) }}
                          </td>
                        </tr>
                        <tr>
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.image1kPrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{ formatAsyncPrice(gp.asyncPricing.image.price_1k, gp.effectiveRate) }}
                          </td>
                        </tr>
                        <tr>
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.image2kPrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{ formatAsyncPrice(gp.asyncPricing.image.price_2k, gp.effectiveRate) }}
                          </td>
                        </tr>
                        <tr data-testid="api-docs-image-layer-price-row">
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.imageLayerPrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{ formatAsyncPrice(gp.asyncPricing.image.layer_price, gp.effectiveRate) }}
                          </td>
                        </tr>
                        <tr>
                          <td class="py-2 pr-4 text-gray-700 dark:text-gray-200">{{ t('apiDocs.pricing.imageDefaultPrice') }}</td>
                          <td class="py-2 pl-4 text-right font-mono font-semibold text-gray-900 dark:text-white">
                            {{ formatAsyncPrice(gp.asyncPricing.image.default_price, gp.effectiveRate) }}
                          </td>
                        </tr>
                      </template>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            <div
              v-else
              class="rounded-xl border border-dashed border-gray-200 bg-gray-50/70 px-4 py-3 text-xs leading-relaxed text-gray-600 dark:border-dark-700 dark:bg-dark-800/40 dark:text-gray-400"
            >
              {{ t('apiDocs.pricing.unavailableHint') }}
            </div>
          </section>

          <!-- Protocol Endpoints -->
          <section class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6">
            <div class="mb-4">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.endpointsTitle') }}
              </h2>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                {{ t('apiDocs.sections.endpointsSubtitle') }}
              </p>
            </div>

            <div class="space-y-3">
              <div
                v-for="ep in currentDoc.endpoints"
                :key="`${ep.method}-${ep.path}`"
                class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-3.5 dark:border-dark-700 dark:bg-dark-800/50"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex min-w-0 flex-wrap items-center gap-2">
                    <span
                      :class="[
                        'inline-flex rounded-md px-2 py-0.5 font-mono text-[11px] font-bold',
                        ep.method === 'POST'
                          ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                          : ep.method === 'DELETE'
                            ? 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300'
                            : 'bg-sky-100 text-sky-700 dark:bg-sky-900/40 dark:text-sky-300'
                      ]"
                    >
                      {{ ep.method }}
                    </span>
                    <button
                      type="button"
                      class="group inline-flex min-w-0 items-center gap-1.5 text-left font-mono text-xs font-semibold text-gray-900 hover:text-primary-600 dark:text-gray-100 dark:hover:text-primary-400"
                      @click="copyEndpoint(`${effectiveBaseUrl}${ep.path}`)"
                    >
                      <span class="break-all">{{ effectiveBaseUrl }}{{ ep.path }}</span>
                      <Icon name="copy" size="xs" class="shrink-0 opacity-60 group-hover:opacity-100" />
                    </button>
                  </div>
                  <span class="text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ localized(ep.purpose) }}
                  </span>
                </div>
                <p class="mt-1.5 text-xs text-gray-600 dark:text-gray-400">
                  {{ localized(ep.description) }}
                </p>
                <div v-if="ep.compatPaths?.length" class="mt-2 flex flex-wrap items-center gap-1.5 text-[11px]">
                  <span class="text-gray-500 dark:text-dark-400">{{ t('apiDocs.sections.compatPrefix') }}</span>
                  <code
                    v-for="compat in ep.compatPaths"
                    :key="compat"
                    class="rounded bg-gray-200/70 px-1.5 py-0.5 font-mono text-gray-700 dark:bg-dark-700 dark:text-gray-300"
                  >
                    {{ compat }}
                  </code>
                </div>
              </div>
            </div>
          </section>

          <!-- 7 Seedance Models Mapping Table (Volcengine Official Protocol) -->
          <section
            v-if="currentDoc.modelMappingTable?.length"
            data-testid="api-docs-model-mapping-table"
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
          >
            <div class="mb-4">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.modelMappingTitle') }}
              </h2>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                {{ t('apiDocs.sections.modelMappingSubtitle') }}
              </p>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full min-w-[700px] border-collapse text-left text-xs">
                <thead>
                  <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                    <th class="py-2.5 pr-3 font-semibold">{{ t('apiDocs.sections.modelMappingColumns.canonicalId') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.sections.modelMappingColumns.officialId') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.sections.modelMappingColumns.resolutions') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.sections.modelMappingColumns.duration') }}</th>
                    <th class="py-2.5 pl-3 font-semibold">{{ t('apiDocs.sections.modelMappingColumns.capabilities') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                  <tr v-for="row in currentDoc.modelMappingTable" :key="row.canonicalModelId">
                    <td class="whitespace-nowrap py-2.5 pr-3 align-top">
                      <button
                        type="button"
                        class="group inline-flex items-center gap-1 rounded bg-indigo-50/80 px-2 py-0.5 font-mono text-[11px] font-semibold text-indigo-700 transition-colors hover:bg-indigo-100 dark:bg-violet-900/30 dark:text-violet-300 dark:hover:bg-violet-900/50"
                        @click="copySpecificModelId(row.canonicalModelId)"
                      >
                        <span>{{ row.canonicalModelId }}</span>
                        <Icon name="copy" size="xs" class="opacity-60 group-hover:opacity-100" />
                      </button>
                    </td>
                    <td class="whitespace-nowrap px-3 py-2.5 align-top">
                      <button
                        type="button"
                        class="group inline-flex items-center gap-1 rounded bg-gray-100 px-2 py-0.5 font-mono text-[11px] font-medium text-gray-800 transition-colors hover:bg-gray-200/80 dark:bg-dark-800 dark:text-gray-200 dark:hover:bg-dark-700"
                        @click="copySpecificModelId(row.officialModelId)"
                      >
                        <span>{{ row.officialModelId }}</span>
                        <Icon name="copy" size="xs" class="opacity-50 group-hover:opacity-100" />
                      </button>
                    </td>
                    <td class="whitespace-nowrap px-3 py-2.5 align-top font-mono text-gray-700 dark:text-gray-300">
                      {{ row.resolutions }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-2.5 align-top font-mono text-gray-700 dark:text-gray-300">
                      {{ row.duration }}
                    </td>
                    <td class="py-2.5 pl-3 align-top leading-relaxed text-gray-700 dark:text-gray-300">
                      {{ localized(row.capabilities) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div
              v-if="currentDoc.modelMappingNote"
              class="mt-3.5 flex items-start gap-2 rounded-xl bg-indigo-50/70 px-3.5 py-2.5 text-xs leading-relaxed text-indigo-900 dark:bg-violet-900/20 dark:text-violet-200"
            >
              <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-indigo-600 dark:text-violet-400" />
              <span>{{ localized(currentDoc.modelMappingNote) }}</span>
            </div>
          </section>

          <!-- Integrated OSS Reference Media Direct Upload + Task Submission Workflow (Async Only) -->
          <section
            v-if="!currentDoc.isSync"
            data-testid="api-docs-oss-workflow"
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
          >
            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <Icon name="cloud" size="sm" class="text-primary-600 dark:text-primary-400" />
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('apiDocs.sections.ossTitle') }}
                </h2>
              </div>
              <span class="rounded-full bg-emerald-50 px-2.5 py-0.5 text-[11px] font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">
                {{ t('apiDocs.sections.ossBadge') }}
              </span>
            </div>
            <p class="mb-4 text-xs leading-relaxed text-gray-600 dark:text-gray-300">
              {{ t('apiDocs.sections.ossDesc') }}
            </p>

            <!-- 4-Step Pipeline Pill Bar -->
            <div class="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-4">
              <div class="rounded-xl border border-primary-200/70 bg-primary-50/50 px-3 py-2 text-center text-xs font-semibold text-primary-800 dark:border-primary-800/50 dark:bg-primary-900/20 dark:text-primary-200">
                {{ t('apiDocs.sections.ossFlowStep1') }}
              </div>
              <div class="rounded-xl border border-primary-200/70 bg-primary-50/50 px-3 py-2 text-center text-xs font-semibold text-primary-800 dark:border-primary-800/50 dark:bg-primary-900/20 dark:text-primary-200">
                {{ t('apiDocs.sections.ossFlowStep2') }}
              </div>
              <div class="rounded-xl border border-primary-200/70 bg-primary-50/50 px-3 py-2 text-center text-xs font-semibold text-primary-800 dark:border-primary-800/50 dark:bg-primary-900/20 dark:text-primary-200">
                {{ t('apiDocs.sections.ossFlowStep3') }}
              </div>
              <div class="rounded-xl border border-primary-200/70 bg-primary-50/50 px-3 py-2 text-center text-xs font-semibold text-primary-800 dark:border-primary-800/50 dark:bg-primary-900/20 dark:text-primary-200">
                {{ t('apiDocs.sections.ossFlowStep4') }}
              </div>
            </div>

            <!-- End-to-End Integrated Code Tabs (cURL / Python / TypeScript) -->
            <div class="mb-5 overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
              <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                    {{ t('apiDocs.sections.ossIntegratedCodeTitle') }}
                  </span>
                  <div class="inline-flex rounded-lg bg-gray-200/70 p-0.5 dark:bg-dark-900">
                    <button
                      type="button"
                      data-testid="api-docs-oss-lang-curl"
                      :class="[
                        'rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                        ossCodeLang === 'curl'
                          ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                          : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                      ]"
                      @click="ossCodeLang = 'curl'"
                    >
                      cURL
                    </button>
                    <button
                      type="button"
                      data-testid="api-docs-oss-lang-python"
                      :class="[
                        'rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                        ossCodeLang === 'python'
                          ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                          : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                      ]"
                      @click="ossCodeLang = 'python'"
                    >
                      Python
                    </button>
                    <button
                      type="button"
                      data-testid="api-docs-oss-lang-ts"
                      :class="[
                        'rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                        ossCodeLang === 'ts'
                          ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                          : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                      ]"
                      @click="ossCodeLang = 'ts'"
                    >
                      TypeScript / Browser
                    </button>
                  </div>
                </div>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-xs font-medium text-gray-600 hover:bg-gray-200/70 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700 dark:hover:text-white"
                  @click="copyCode(activeOssSnippet)"
                >
                  <Icon name="copy" size="xs" />
                  <span>{{ t('apiDocs.sections.copyCode') }}</span>
                </button>
              </div>
              <pre
                data-testid="api-docs-oss-code-block"
                class="overflow-x-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"
              ><code>{{ activeOssSnippet }}</code></pre>
            </div>

            <!-- Presign Request Parameter Spec Table -->
            <div class="mb-5">
              <h3 class="mb-2.5 text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.ossPresignParamsTitle') }}
              </h3>
              <div class="overflow-x-auto" data-testid="api-docs-oss-params-table">
                <table class="w-full min-w-[640px] border-collapse text-left text-xs">
                  <thead>
                    <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                      <th class="py-2 pr-3 font-semibold">{{ t('apiDocs.sections.paramsColumns.name') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.paramsColumns.type') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.paramsColumns.required') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.paramsColumns.defaultValue') }}</th>
                      <th class="py-2 pl-3 font-semibold">{{ t('apiDocs.sections.paramsColumns.description') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                    <tr v-for="param in OSS_PRESIGN_REQUEST_PARAMS" :key="param.name">
                      <td class="whitespace-nowrap py-2 pr-3 align-top font-mono font-semibold text-gray-900 dark:text-white">
                        {{ param.name }}
                      </td>
                      <td class="whitespace-nowrap px-3 py-2 align-top">
                        <span class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                          {{ param.type }}
                        </span>
                      </td>
                      <td class="whitespace-nowrap px-3 py-2 align-top text-gray-700 dark:text-gray-300">
                        {{ localized(param.required) }}
                      </td>
                      <td class="whitespace-nowrap px-3 py-2 align-top font-mono text-gray-500 dark:text-dark-400">
                        {{ param.defaultValue || '—' }}
                      </td>
                      <td class="py-2 pl-3 align-top leading-relaxed text-gray-700 dark:text-gray-300">
                        {{ localized(param.description) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- MIME Allowlist Table -->
            <div class="mb-5">
              <h3 class="mb-2.5 text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.ossMimeTableTitle') }}
              </h3>
              <div class="overflow-x-auto" data-testid="api-docs-oss-mime-table">
                <table class="w-full min-w-[560px] border-collapse text-left text-xs">
                  <thead>
                    <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                      <th class="py-2 pr-3 font-semibold">{{ t('apiDocs.sections.ossMimeColumns.mediaType') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.ossMimeColumns.mimes') }}</th>
                      <th class="py-2 pl-3 font-semibold">{{ t('apiDocs.sections.ossMimeColumns.extensions') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                    <tr v-for="row in OSS_MIME_WHITELIST" :key="row.mediaType">
                      <td class="whitespace-nowrap py-2 pr-3 font-mono font-semibold text-gray-900 dark:text-white">
                        {{ row.mediaType }}
                      </td>
                      <td class="px-3 py-2 font-mono text-[11px] text-gray-700 dark:text-gray-300">
                        {{ row.mimes }}
                      </td>
                      <td class="py-2 pl-3 text-gray-600 dark:text-gray-300">
                        {{ localized(row.extensions) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- PUT vs POST (form_fields) Presign Response Examples -->
            <div class="mb-5 overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
              <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                    {{ t('apiDocs.sections.ossResponseTitle') }}
                  </span>
                  <div class="inline-flex rounded-lg bg-gray-200/70 p-0.5 dark:bg-dark-900">
                    <button
                      type="button"
                      data-testid="api-docs-oss-resp-put"
                      :class="[
                        'rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                        ossResponseMode === 'put'
                          ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                          : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                      ]"
                      @click="ossResponseMode = 'put'"
                    >
                      {{ t('apiDocs.sections.ossPutResponseTab') }}
                    </button>
                    <button
                      type="button"
                      data-testid="api-docs-oss-resp-post"
                      :class="[
                        'rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                        ossResponseMode === 'post'
                          ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                          : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                      ]"
                      @click="ossResponseMode = 'post'"
                    >
                      {{ t('apiDocs.sections.ossPostResponseTab') }}
                    </button>
                  </div>
                </div>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-xs font-medium text-gray-600 hover:bg-gray-200/70 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700 dark:hover:text-white"
                  @click="copyCode(activeOssResponseExample)"
                >
                  <Icon name="copy" size="xs" />
                  <span>{{ t('apiDocs.sections.copyCode') }}</span>
                </button>
              </div>
              <div
                v-if="ossResponseMode === 'post'"
                class="border-b border-amber-200/70 bg-amber-50/70 px-3 py-2 text-xs text-amber-900 dark:border-amber-800/50 dark:bg-amber-900/20 dark:text-amber-200"
              >
                {{ t('apiDocs.sections.ossPostFieldHint') }}
              </div>
              <pre
                data-testid="api-docs-oss-resp-block"
                class="overflow-x-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"
              ><code>{{ activeOssResponseExample }}</code></pre>
            </div>

            <!-- Browser Direct-Upload Notes & OSS Bucket CORS Guidance -->
            <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
              <div class="rounded-xl border border-amber-200/80 bg-amber-50/60 p-4 dark:border-amber-800/50 dark:bg-amber-900/15">
                <h3 class="mb-2 text-xs font-semibold text-amber-900 dark:text-amber-200">
                  {{ t('apiDocs.sections.ossBrowserNotesTitle') }}
                </h3>
                <ul class="list-disc space-y-1.5 pl-4 text-xs leading-relaxed text-amber-900/90 dark:text-amber-200/90">
                  <li v-for="(note, idx) in OSS_BROWSER_NOTES" :key="idx">
                    {{ localized(note) }}
                  </li>
                </ul>
              </div>

              <div
                class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-4 dark:border-dark-700 dark:bg-dark-800/50"
                data-testid="api-docs-oss-cors-table"
              >
                <h3 class="mb-2 text-xs font-semibold text-gray-900 dark:text-white">
                  {{ t('apiDocs.sections.ossCorsTitle') }}
                </h3>
                <table class="w-full border-collapse text-left text-xs">
                  <thead>
                    <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                      <th class="py-1.5 pr-3 font-semibold">{{ t('apiDocs.sections.ossCorsColumns.item') }}</th>
                      <th class="py-1.5 pl-3 font-semibold">{{ t('apiDocs.sections.ossCorsColumns.value') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200/60 dark:divide-dark-700/60">
                    <tr v-for="rule in OSS_CORS_RULES" :key="rule.item">
                      <td class="whitespace-nowrap py-1.5 pr-3 font-mono font-semibold text-gray-900 dark:text-white">
                        {{ rule.item }}
                      </td>
                      <td class="py-1.5 pl-3 text-gray-700 dark:text-gray-300">
                        {{ localized(rule.value) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </section>

          <!-- Model Specs Matrix & Billing Rules -->
          <section class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6">
            <h2 class="mb-4 text-base font-semibold text-gray-900 dark:text-white">
              {{ t('apiDocs.sections.specsTitle') }}
            </h2>

            <div class="overflow-x-auto">
              <table class="w-full border-collapse text-left text-xs">
                <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                  <tr v-for="(row, idx) in currentDoc.specs" :key="idx">
                    <th class="w-48 whitespace-nowrap py-2.5 pr-4 align-top font-semibold text-gray-600 dark:text-gray-400">
                      {{ localized(row.label) }}
                    </th>
                    <td class="py-2.5 text-gray-900 dark:text-gray-100">
                      {{ stripInlineBackticks(localized(row.value)) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="mt-4 rounded-xl border border-gray-200/80 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/50">
              <div class="flex flex-wrap items-center gap-2">
                <span class="rounded-md bg-primary-100 px-2 py-0.5 text-[11px] font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
                  {{ t('apiDocs.sections.billingFormulaLabel') }}
                </span>
                <span class="text-xs font-semibold text-gray-900 dark:text-white">
                  {{ localized(currentDoc.billingTitle) }}
                </span>
              </div>
              <pre class="mt-2 overflow-x-auto rounded-lg bg-white px-3 py-2 font-mono text-xs text-gray-800 dark:bg-dark-900 dark:text-gray-200">{{ localized(currentDoc.billingFormula) }}</pre>
              <ul class="mt-3 list-disc space-y-1 pl-4 text-xs leading-relaxed text-gray-600 dark:text-gray-300">
                <li v-for="(detail, idx) in currentDoc.billingDetails" :key="idx">
                  {{ localized(detail) }}
                </li>
              </ul>
            </div>
          </section>

          <!-- Core Request Parameters -->
          <section class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6">
            <h2 class="mb-4 text-base font-semibold text-gray-900 dark:text-white">
              {{ t('apiDocs.sections.paramsTitle') }}
            </h2>

            <div class="overflow-x-auto">
              <table class="w-full min-w-[680px] border-collapse text-left text-xs">
                <thead>
                  <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                    <th class="py-2.5 pr-3 font-semibold">{{ t('apiDocs.sections.paramsColumns.name') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.sections.paramsColumns.type') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.sections.paramsColumns.required') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.sections.paramsColumns.defaultValue') }}</th>
                    <th class="py-2.5 pl-3 font-semibold">{{ t('apiDocs.sections.paramsColumns.description') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                  <tr v-for="param in currentDoc.requestParams" :key="param.name">
                    <td class="whitespace-nowrap py-2.5 pr-3 align-top font-mono font-semibold text-gray-900 dark:text-white">
                      {{ param.name }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-2.5 align-top">
                      <span class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                        {{ param.type }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-2.5 align-top text-gray-700 dark:text-gray-300">
                      {{ localized(param.required) }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-2.5 align-top font-mono text-gray-500 dark:text-dark-400">
                      {{ param.defaultValue || '—' }}
                    </td>
                    <td class="py-2.5 pl-3 align-top leading-relaxed text-gray-700 dark:text-gray-300">
                      <div>{{ localized(param.description) }}</div>
                      <div v-if="param.aliases?.length" class="mt-1 flex flex-wrap items-center gap-1 text-[11px] text-gray-500 dark:text-dark-400">
                        <span>{{ t('apiDocs.sections.aliasesLabel') }}</span>
                        <code
                          v-for="alias in param.aliases"
                          :key="alias"
                          class="rounded bg-gray-100 px-1 py-0.5 font-mono dark:bg-dark-800"
                        >
                          {{ alias }}
                        </code>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div
              v-if="currentDoc.aliasNotes?.length"
              class="mt-4 space-y-1.5 rounded-xl bg-amber-50/70 px-3.5 py-2.5 text-xs text-amber-900 dark:bg-amber-900/20 dark:text-amber-200"
            >
              <p v-for="(note, idx) in currentDoc.aliasNotes" :key="idx">
                {{ localized(note) }}
              </p>
            </div>
          </section>

          <!-- Multi-Scenario Code Examples (cURL / Python / TypeScript) -->
          <section
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
            data-testid="api-docs-examples"
          >
            <div class="mb-4">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.examplesTitle') }}
              </h2>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                {{ t('apiDocs.sections.examplesSubtitle') }}
              </p>
            </div>

            <!-- Scenario Tabs -->
            <div class="mb-4 flex flex-wrap gap-2">
              <button
                v-for="sc in currentDoc.scenarios"
                :key="sc.id"
                type="button"
                :data-testid="`api-docs-scenario-${sc.id}`"
                :class="[
                  'rounded-xl border px-3 py-1.5 text-xs font-medium transition-colors',
                  activeScenario.id === sc.id
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
                ]"
                @click="selectedScenarioId = sc.id"
              >
                {{ localized(sc.title) }}
              </button>
            </div>

            <p class="mb-3 text-xs leading-relaxed text-gray-600 dark:text-gray-300">
              {{ localized(activeScenario.description) }}
            </p>
            <div
              v-if="activeScenario.notes?.length"
              class="mb-3 space-y-1 rounded-xl bg-gray-50 px-3 py-2 text-xs text-gray-600 dark:bg-dark-800/70 dark:text-gray-300"
            >
              <p v-for="(note, idx) in activeScenario.notes" :key="idx">
                • {{ localized(note) }}
              </p>
            </div>

            <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
              <div class="flex items-center justify-between border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                <div class="inline-flex rounded-lg bg-gray-200/70 p-0.5 dark:bg-dark-900">
                  <button
                    type="button"
                    data-testid="api-docs-lang-curl"
                    :class="[
                      'rounded-md px-3 py-1 text-xs font-medium transition-colors',
                      codeLang === 'curl'
                        ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                        : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                    ]"
                    @click="codeLang = 'curl'"
                  >
                    cURL
                  </button>
                  <button
                    type="button"
                    data-testid="api-docs-lang-python"
                    :class="[
                      'rounded-md px-3 py-1 text-xs font-medium transition-colors',
                      codeLang === 'python'
                        ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                        : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                    ]"
                    @click="codeLang = 'python'"
                  >
                    Python
                  </button>
                  <button
                    v-if="activeScenario.buildTypeScript"
                    type="button"
                    data-testid="api-docs-lang-ts"
                    :class="[
                      'rounded-md px-3 py-1 text-xs font-medium transition-colors',
                      codeLang === 'ts'
                        ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                        : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'
                    ]"
                    @click="codeLang = 'ts'"
                  >
                    TypeScript
                  </button>
                </div>
                <button
                  type="button"
                  data-testid="api-docs-copy-code-btn"
                  class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-xs font-medium text-gray-600 hover:bg-gray-200/70 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700 dark:hover:text-white"
                  @click="copyCode(activeScenarioCode)"
                >
                  <Icon name="copy" size="xs" />
                  <span>{{ t('apiDocs.sections.copyCode') }}</span>
                </button>
              </div>
              <pre
                class="overflow-x-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"
                data-testid="api-docs-code-block"
              ><code>{{ activeScenarioCode }}</code></pre>
            </div>
          </section>

          <!-- Response Examples & Layer Metadata -->
          <section class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6">
            <h2 class="mb-4 text-base font-semibold text-gray-900 dark:text-white">
              {{ t('apiDocs.sections.responsesTitle') }}
            </h2>

            <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
              <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
                <div class="flex items-center justify-between border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                  <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                    {{ currentDoc.submitResponseTitle ? localized(currentDoc.submitResponseTitle) : t('apiDocs.sections.submitResponseLabel') }}
                  </span>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-xs text-gray-500 hover:bg-gray-200/70 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700"
                    @click="copyCode(currentDoc.submitResponseExample)"
                  >
                    <Icon name="copy" size="xs" />
                  </button>
                </div>
                <pre class="overflow-x-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"><code>{{ currentDoc.submitResponseExample }}</code></pre>
              </div>

              <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
                <div class="flex items-center justify-between border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                  <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                    {{ currentDoc.queryResponseTitle ? localized(currentDoc.queryResponseTitle) : t('apiDocs.sections.queryResponseLabel') }}
                  </span>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-xs text-gray-500 hover:bg-gray-200/70 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700"
                    @click="copyCode(currentDoc.queryResponseExample)"
                  >
                    <Icon name="copy" size="xs" />
                  </button>
                </div>
                <pre class="overflow-x-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"><code>{{ currentDoc.queryResponseExample }}</code></pre>
              </div>
            </div>

            <!-- Response Notes -->
            <div
              v-if="currentDoc.responseNotes?.length"
              class="mt-4 space-y-1.5 rounded-xl bg-amber-50/70 px-3.5 py-2.5 text-xs leading-relaxed text-amber-900 dark:bg-amber-900/20 dark:text-amber-200"
            >
              <p v-for="(note, idx) in currentDoc.responseNotes" :key="idx">
                • {{ localized(note) }}
              </p>
            </div>

            <!-- Extra Responses (e.g. Seedream Layer Decomposition / Audio Failed / Sync SSE) -->
            <div v-if="currentDoc.extraResponseExamples?.length" class="mt-4 space-y-4">
              <div
                v-for="(extra, idx) in currentDoc.extraResponseExamples"
                :key="idx"
                class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700"
              >
                <div class="flex items-center justify-between border-b border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                  <div>
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                      {{ localized(extra.title) }}
                    </span>
                    <span v-if="extra.description" class="ml-2 text-[11px] text-gray-500 dark:text-dark-400">
                      {{ localized(extra.description) }}
                    </span>
                  </div>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-xs text-gray-500 hover:bg-gray-200/70 hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700"
                    @click="copyCode(extra.json)"
                  >
                    <Icon name="copy" size="xs" />
                  </button>
                </div>
                <pre class="overflow-x-auto bg-gray-950 p-4 font-mono text-xs leading-relaxed text-gray-100"><code>{{ extra.json }}</code></pre>
              </div>
            </div>

            <!-- Layer Metadata Field Table (seedream-5.5) -->
            <div v-if="currentDoc.layerMetadataFields?.length" class="mt-5">
              <h3 class="mb-2.5 text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.layerFieldsTitle') }}
              </h3>
              <div class="overflow-x-auto">
                <table class="w-full border-collapse text-left text-xs">
                  <thead>
                    <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                      <th class="py-2 pr-3 font-semibold">{{ t('apiDocs.sections.layerColumns.field') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.layerColumns.type') }}</th>
                      <th class="py-2 pl-3 font-semibold">{{ t('apiDocs.sections.layerColumns.description') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                    <tr v-for="lf in currentDoc.layerMetadataFields" :key="lf.field">
                      <td class="whitespace-nowrap py-2 pr-3 font-mono font-semibold text-gray-900 dark:text-white">
                        {{ lf.field }}
                      </td>
                      <td class="whitespace-nowrap px-3 py-2 font-mono text-gray-600 dark:text-gray-300">
                        {{ lf.type }}
                      </td>
                      <td class="py-2 pl-3 text-gray-700 dark:text-gray-300">
                        {{ localized(lf.description) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </section>

          <!-- Unified Task Query & Gateway Behavioral Boundaries -->
          <section
            v-if="currentDoc.gatewayNotices?.length"
            data-testid="api-docs-gateway-boundaries"
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
          >
            <div class="mb-4">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{
                  currentDoc.isSync
                    ? t('apiDocs.sections.boundariesTitleSync')
                    : currentDoc.mediaType === 'volcengine_official'
                      ? t('apiDocs.sections.boundariesTitleVolcengine')
                      : t('apiDocs.sections.boundariesTitleAsync')
                }}
              </h2>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                {{
                  currentDoc.isSync
                    ? t('apiDocs.sections.boundariesSubtitleSync')
                    : currentDoc.mediaType === 'volcengine_official'
                      ? t('apiDocs.sections.boundariesSubtitleVolcengine')
                      : t('apiDocs.sections.boundariesSubtitleAsync')
                }}
              </p>
            </div>

            <!-- Async Unified Query Envelope Table -->
            <div v-if="!currentDoc.isSync && currentDoc.mediaType !== 'volcengine_official'" class="mb-4">
              <h3 class="mb-2 text-xs font-semibold text-gray-700 dark:text-gray-200">
                {{ t('apiDocs.sections.unifiedEnvelopeTitle') }}
              </h3>
              <div class="overflow-x-auto" data-testid="api-docs-unified-envelope-table">
                <table class="w-full min-w-[680px] border-collapse text-left text-xs">
                  <thead>
                    <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                      <th class="py-2 pr-3 font-semibold">{{ t('apiDocs.sections.unifiedEnvelopeColumns.mediaType') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.unifiedEnvelopeColumns.nativeEndpoint') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.unifiedEnvelopeColumns.envelope') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.unifiedEnvelopeColumns.statusValues') }}</th>
                      <th class="py-2 pl-3 font-semibold">{{ t('apiDocs.sections.unifiedEnvelopeColumns.usageNote') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                    <tr v-for="(row, idx) in UNIFIED_TASK_ENVELOPE_ROWS" :key="idx">
                      <td class="whitespace-nowrap py-2 pr-3 font-medium text-gray-900 dark:text-white">
                        {{ localized(row.mediaType) }}
                      </td>
                      <td class="whitespace-nowrap px-3 py-2 font-mono text-[11px] text-gray-700 dark:text-gray-300">
                        {{ row.nativeEndpoint }}
                      </td>
                      <td class="px-3 py-2 text-gray-700 dark:text-gray-200">
                        {{ localized(row.envelope) }}
                      </td>
                      <td class="whitespace-nowrap px-3 py-2 font-mono text-[11px] text-gray-600 dark:text-gray-300">
                        {{ row.statusValues }}
                      </td>
                      <td class="py-2 pl-3 text-gray-600 dark:text-gray-300">
                        {{ localized(row.usageNote) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Boundary Cards -->
            <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
              <div
                v-for="(notice, idx) in currentDoc.gatewayNotices"
                :key="idx"
                class="rounded-xl border border-gray-200/80 bg-gray-50/70 p-3.5 dark:border-dark-700 dark:bg-dark-800/50"
              >
                <div class="text-xs font-semibold text-gray-900 dark:text-white">
                  {{ localized(notice.title) }}
                </div>
                <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-gray-300">
                  {{ localized(notice.detail) }}
                </p>
              </div>
            </div>
          </section>

          <!-- Status Machine & Troubleshooting -->
          <div :class="['grid grid-cols-1 gap-6', currentDoc.statusMachine.length > 0 ? 'xl:grid-cols-2' : '']">
            <!-- Status Machine -->
            <section
              v-if="currentDoc.statusMachine.length > 0"
              class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
            >
              <h2 class="mb-4 text-base font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.statusMachineTitle') }}
              </h2>
              <div class="overflow-x-auto">
                <table class="w-full border-collapse text-left text-xs">
                  <thead>
                    <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                      <th class="py-2 pr-3 font-semibold">{{ t('apiDocs.sections.statusColumns.status') }}</th>
                      <th class="px-3 py-2 font-semibold">{{ t('apiDocs.sections.statusColumns.meaning') }}</th>
                      <th class="py-2 pl-3 font-semibold">{{ t('apiDocs.sections.statusColumns.action') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                    <tr v-for="st in currentDoc.statusMachine" :key="st.status">
                      <td class="whitespace-nowrap py-2.5 pr-3 align-top">
                        <span :class="['inline-flex rounded-full px-2 py-0.5 font-mono text-[11px] font-semibold', statusBadgeClass(st.status)]">
                          {{ st.status }}
                        </span>
                      </td>
                      <td class="px-3 py-2.5 align-top leading-relaxed text-gray-700 dark:text-gray-200">
                        {{ localized(st.meaning) }}
                      </td>
                      <td class="py-2.5 pl-3 align-top leading-relaxed text-gray-600 dark:text-gray-400">
                        {{ localized(st.action) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>

            <!-- Troubleshooting -->
            <section class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6">
              <h2 class="mb-4 text-base font-semibold text-gray-900 dark:text-white">
                {{ t('apiDocs.sections.troubleshootingTitle') }}
              </h2>
              <div class="space-y-3">
                <div
                  v-for="(item, idx) in currentDoc.troubleshooting"
                  :key="idx"
                  class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-3 dark:border-dark-700 dark:bg-dark-800/50"
                >
                  <div class="text-xs font-semibold text-red-700 dark:text-red-300">
                    {{ localized(item.condition) }}
                  </div>
                  <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-gray-300">
                    {{ localized(item.cause) }}
                  </p>
                  <p class="mt-1 text-xs font-medium leading-relaxed text-gray-900 dark:text-gray-100">
                    → {{ localized(item.solution) }}
                  </p>
                </div>
              </div>
            </section>
          </div>

          <!-- Seed Audio 1.5 Full 143 Official Voices Searchable Table -->
          <section
            v-if="currentDoc.hasVoicesTable"
            class="rounded-2xl border border-gray-200/80 bg-white p-5 shadow-sm dark:border-dark-700 dark:bg-dark-900 md:p-6"
            data-testid="api-docs-voices-section"
          >
            <div class="mb-4 flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
              <div>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('apiDocs.voices.title') }}
                </h2>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('apiDocs.voices.subtitle', { total: SEED_AUDIO_VOICE_COUNT }) }}
                </p>
              </div>
              <span
                class="inline-flex w-fit items-center rounded-full bg-primary-50 px-3 py-1 text-xs font-semibold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                data-testid="api-docs-voices-count"
              >
                {{ t('apiDocs.voices.matchedCount', { matched: filteredVoices.length, total: SEED_AUDIO_VOICE_COUNT }) }}
              </span>
            </div>

            <!-- Voice Filters -->
            <div class="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-12">
              <div class="relative sm:col-span-6">
                <Icon
                  name="search"
                  size="sm"
                  class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
                />
                <input
                  v-model="voiceSearch"
                  type="text"
                  data-testid="api-docs-voice-search"
                  :placeholder="t('apiDocs.voices.searchPlaceholder')"
                  class="w-full rounded-xl border border-gray-200 bg-gray-50 py-2 pl-9 pr-8 text-xs text-gray-900 placeholder-gray-400 focus:border-primary-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-500/20 dark:border-dark-700 dark:bg-dark-800 dark:text-white dark:placeholder-dark-400"
                />
                <button
                  v-if="voiceSearch"
                  type="button"
                  class="absolute right-2.5 top-1/2 -translate-y-1/2 rounded p-0.5 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200"
                  @click="voiceSearch = ''"
                >
                  <Icon name="x" size="xs" />
                </button>
              </div>
              <div class="sm:col-span-3">
                <select
                  v-model="voiceGenderFilter"
                  data-testid="api-docs-voice-gender-filter"
                  class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-xs text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-white"
                >
                  <option value="">{{ t('apiDocs.voices.allGenders') }}</option>
                  <option v-for="gender in voiceGenderOptions" :key="gender" :value="gender">
                    {{ gender }}
                  </option>
                </select>
              </div>
              <div class="sm:col-span-3">
                <select
                  v-model="voiceStyleFilter"
                  data-testid="api-docs-voice-style-filter"
                  class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-xs text-gray-900 focus:border-primary-500 focus:bg-white focus:outline-none dark:border-dark-700 dark:bg-dark-800 dark:text-white"
                >
                  <option value="">{{ t('apiDocs.voices.allStyles') }}</option>
                  <option v-for="style in voiceStyleOptions" :key="style" :value="style">
                    {{ style }}
                  </option>
                </select>
              </div>
            </div>

            <!-- Voices Table -->
            <div class="max-h-[480px] overflow-auto rounded-xl border border-gray-200 dark:border-dark-700">
              <table class="w-full min-w-[640px] border-collapse text-left text-xs">
                <thead class="sticky top-0 z-10 bg-gray-50 dark:bg-dark-800">
                  <tr class="border-b border-gray-200 text-gray-500 dark:border-dark-700 dark:text-dark-400">
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.voices.columns.name') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.voices.columns.voiceId') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.voices.columns.gender') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.voices.columns.age') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.voices.columns.language') }}</th>
                    <th class="px-3 py-2.5 font-semibold">{{ t('apiDocs.voices.columns.style') }}</th>
                    <th class="px-3 py-2.5 text-right font-semibold">{{ t('apiDocs.voices.columns.action') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-800 dark:bg-dark-900">
                  <tr
                    v-for="voice in filteredVoices"
                    :key="voice.voice_id"
                    class="transition-colors hover:bg-gray-50/70 dark:hover:bg-dark-800/60"
                    :data-testid="`api-docs-voice-row-${voice.voice_id}`"
                  >
                    <td class="px-3 py-2 font-medium text-gray-900 dark:text-white">{{ voice.name }}</td>
                    <td class="px-3 py-2 font-mono text-gray-700 dark:text-gray-300">{{ voice.voice_id }}</td>
                    <td class="px-3 py-2 text-gray-600 dark:text-gray-300">{{ voice.gender }}</td>
                    <td class="px-3 py-2 text-gray-600 dark:text-gray-300">{{ voice.age }}</td>
                    <td class="px-3 py-2 text-gray-600 dark:text-gray-300">{{ voice.language }}</td>
                    <td class="px-3 py-2">
                      <span class="rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                        {{ voice.style }}
                      </span>
                    </td>
                    <td class="px-3 py-2 text-right">
                      <button
                        type="button"
                        :data-testid="`copy-voice-${voice.voice_id}`"
                        class="inline-flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-2 py-1 text-[11px] font-medium text-gray-700 transition-colors hover:border-primary-300 hover:text-primary-600 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200 dark:hover:border-primary-500 dark:hover:text-primary-400"
                        @click="handleCopyVoiceId(voice.voice_id)"
                      >
                        <Icon name="copy" size="xs" />
                        <span>{{ t('apiDocs.voices.copyVoiceId') }}</span>
                      </button>
                    </td>
                  </tr>
                  <tr v-if="filteredVoices.length === 0">
                    <td colspan="7" class="px-4 py-8 text-center text-xs text-gray-500 dark:text-dark-400">
                      {{ t('apiDocs.voices.empty') }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { getModelPlaza } from '@/api/modelPlaza'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { SEED_AUDIO_VOICES, SEED_AUDIO_VOICE_COUNT } from '@/data/seedAudioVoices'
import {
  ASYNC_MODEL_DOCS,
  DEFAULT_DOC_BASE_URL,
  OSS_BROWSER_NOTES,
  OSS_CORS_RULES,
  OSS_MIME_WHITELIST,
  OSS_PRESIGN_POST_RESPONSE_EXAMPLE,
  OSS_PRESIGN_REQUEST_PARAMS,
  OSS_PRESIGN_RESPONSE_EXAMPLE,
  UNIFIED_TASK_ENVELOPE_ROWS,
  VIDEO_RESOLUTION_ORDER,
  buildIntegratedUploadCurl,
  buildIntegratedUploadPython,
  buildIntegratedUploadTypeScript,
  buildVolcengineModelPriceLines,
  downloadModelDocMarkdown,
  extractLiveModelGroupPrices,
  formatAsyncPrice,
  formatSyncImageModelSummary,
  generateModelDocMarkdown,
  getAsyncModelDoc,
  isLiveVideoPricingPerToken,
  normalizeBaseUrl,
  pickText,
  type AsyncDocLocale,
  type AsyncMediaType,
  type AsyncModelDocSpec,
  type LiveModelGroupPrice,
  type LiveVolcengineSeedanceModelPrice,
  type LocalizedText,
} from '@/data/asyncModelDocs'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const docLocale = computed<AsyncDocLocale>(() => (locale.value.toLowerCase().startsWith('en') ? 'en' : 'zh'))

function localized(text: LocalizedText): string {
  return pickText(text, docLocale.value)
}

function stripInlineBackticks(text: string): string {
  return text.replace(/`([^`]+)`/g, '$1').replace(/\*\*([^*]+)\*\*/g, '$1')
}

// ── System API Base URL (Read-only from Public Settings, fallback to window.location.origin) ──
const defaultOrigin =
  typeof window !== 'undefined' && window.location?.origin && window.location.origin !== 'null'
    ? window.location.origin
    : DEFAULT_DOC_BASE_URL

const fetchedApiBaseUrl = ref<string>('')

const configuredApiBaseUrl = computed(() => {
  const raw =
    appStore.cachedPublicSettings != null
      ? appStore.cachedPublicSettings.api_base_url
      : appStore.apiBaseUrl || fetchedApiBaseUrl.value
  return typeof raw === 'string' ? raw.trim().replace(/\/+$/, '') : ''
})

const effectiveBaseUrl = computed(() =>
  normalizeBaseUrl(configuredApiBaseUrl.value || defaultOrigin)
)

async function loadPublicBaseUrl() {
  if (appStore.cachedPublicSettings != null) return
  if (typeof appStore.fetchPublicSettings !== 'function') return
  try {
    const settings = await appStore.fetchPublicSettings()
    if (settings && typeof settings.api_base_url === 'string') {
      fetchedApiBaseUrl.value = settings.api_base_url.trim()
    }
  } catch {
    // Gracefully fallback to window.location.origin when public settings fail to load
  }
}

// ── Route-synced Selected Model ──
function resolveModelIdFromRoute(): string {
  const paramRaw = typeof route.params.model === 'string' ? route.params.model : ''
  const queryRaw = typeof route.query.model === 'string' ? route.query.model : ''
  const matched = getAsyncModelDoc(paramRaw) ?? getAsyncModelDoc(queryRaw)
  return matched?.id ?? ASYNC_MODEL_DOCS[0].id
}

const selectedModelId = ref<string>(resolveModelIdFromRoute())

// ── Sidebar Search, Grouping & Collapse State ──
const modelSearch = ref('')
const isSearchingModels = computed(() => modelSearch.value.trim().length > 0)

const collapsedGroups = ref<Record<AsyncMediaType, boolean>>({
  video: false,
  volcengine_official: false,
  audio: false,
  image: false,
  sync_image: false,
})
const searchCollapsedOverrides = ref<Partial<Record<AsyncMediaType, boolean>>>({})

function ensureGroupExpanded(mediaType: AsyncMediaType) {
  if (collapsedGroups.value[mediaType]) {
    collapsedGroups.value = {
      ...collapsedGroups.value,
      [mediaType]: false,
    }
  }
  if (searchCollapsedOverrides.value[mediaType]) {
    const next = { ...searchCollapsedOverrides.value }
    delete next[mediaType]
    searchCollapsedOverrides.value = next
  }
}

watch(
  () => modelSearch.value.trim(),
  () => {
    // Auto-expand matched groups when keyword changes; clearing restores collapsedGroups
    searchCollapsedOverrides.value = {}
  }
)

watch(
  () => [route.params.model, route.query.model] as const,
  () => {
    const resolved = resolveModelIdFromRoute()
    if (resolved !== selectedModelId.value) {
      selectedModelId.value = resolved
    }
    const targetDoc = getAsyncModelDoc(resolved)
    if (targetDoc) {
      ensureGroupExpanded(targetDoc.mediaType)
    }
  }
)

const currentDoc = computed<AsyncModelDocSpec>(
  () => getAsyncModelDoc(selectedModelId.value) ?? ASYNC_MODEL_DOCS[0]
)

const plazaSearchQuery = computed(() =>
  currentDoc.value.mediaType === 'volcengine_official' ? 'seedance' : currentDoc.value.id
)

function selectModel(modelId: string) {
  const doc = getAsyncModelDoc(modelId)
  if (!doc) return
  selectedModelId.value = doc.id
  ensureGroupExpanded(doc.mediaType)
  if (route.params.model !== doc.id || route.query.model) {
    void router.replace({ path: `/api-docs/${doc.id}` }).catch(() => {
      // Ignore navigation failures in isolated test routers
    })
  }
}

function isGroupExpanded(mediaType: AsyncMediaType): boolean {
  if (isSearchingModels.value) {
    return !searchCollapsedOverrides.value[mediaType]
  }
  return !collapsedGroups.value[mediaType]
}

function toggleGroup(mediaType: AsyncMediaType) {
  if (isSearchingModels.value) {
    searchCollapsedOverrides.value = {
      ...searchCollapsedOverrides.value,
      [mediaType]: !searchCollapsedOverrides.value[mediaType],
    }
    return
  }
  collapsedGroups.value = {
    ...collapsedGroups.value,
    [mediaType]: !collapsedGroups.value[mediaType],
  }
}

const filteredModelGroups = computed(() => {
  const kw = modelSearch.value.trim().toLowerCase()
  const matched = ASYNC_MODEL_DOCS.filter((doc) => {
    if (!kw) return true
    const haystack = [
      doc.id,
      doc.displayName,
      doc.displayNameLocalized?.zh ?? '',
      doc.displayNameLocalized?.en ?? '',
      doc.badge.zh,
      doc.badge.en,
      doc.summary.zh,
      doc.summary.en,
      ...doc.resolutions,
      ...doc.supportedModes,
      ...(doc.modelFamily ?? []),
      ...(doc.aliases ?? []),
    ]
      .join(' ')
      .toLowerCase()
    return haystack.includes(kw)
  })

  const order: Array<{ mediaType: AsyncMediaType; label: string }> = [
    { mediaType: 'video', label: t('apiDocs.sidebar.groups.video') },
    { mediaType: 'volcengine_official', label: t('apiDocs.sidebar.groups.volcengine_official') },
    { mediaType: 'audio', label: t('apiDocs.sidebar.groups.audio') },
    { mediaType: 'image', label: t('apiDocs.sidebar.groups.image') },
    { mediaType: 'sync_image', label: t('apiDocs.sidebar.groups.sync_image') },
  ]

  return order
    .map((group) => ({
      ...group,
      items: matched.filter((item) => item.mediaType === group.mediaType),
    }))
    .filter((group) => group.items.length > 0)
})

const filteredModelCount = computed(() =>
  filteredModelGroups.value.reduce((sum, group) => sum + group.items.length, 0)
)

const allVisibleGroupsCollapsed = computed(
  () =>
    filteredModelGroups.value.length > 0 &&
    filteredModelGroups.value.every((group) => !isGroupExpanded(group.mediaType))
)

function toggleAllGroups() {
  const shouldCollapse = !allVisibleGroupsCollapsed.value
  if (isSearchingModels.value) {
    const next = { ...searchCollapsedOverrides.value }
    for (const group of filteredModelGroups.value) {
      next[group.mediaType] = shouldCollapse
    }
    searchCollapsedOverrides.value = next
    return
  }

  const next = { ...collapsedGroups.value }
  for (const group of filteredModelGroups.value) {
    next[group.mediaType] = shouldCollapse
  }
  collapsedGroups.value = next
}

// ── Live Model Plaza Pricing (Graceful Degradation) ──
const plazaLoading = ref(false)
const livePricesByModel = ref<Record<string, LiveModelGroupPrice[]>>({})
let plazaAbortController: AbortController | null = null

async function loadLivePlazaPricing() {
  plazaAbortController?.abort()
  plazaAbortController = new AbortController()
  plazaLoading.value = true
  try {
    const resp = await getModelPlaza({ signal: plazaAbortController.signal })
    livePricesByModel.value = extractLiveModelGroupPrices(resp)
  } catch {
    // Gracefully degrade when Model Plaza is disabled (404), unauthorized, or unreachable
    livePricesByModel.value = {}
  } finally {
    plazaLoading.value = false
  }
}

const currentLiveGroups = computed<LiveModelGroupPrice[]>(
  () => livePricesByModel.value[currentDoc.value.id] ?? []
)

function isModelEnabledInPlaza(modelId: string): boolean {
  return (livePricesByModel.value[modelId]?.length ?? 0) > 0
}

function syncBillingModeLabel(billingMode: string): string {
  if (billingMode === 'image') return t('apiDocs.pricing.syncModePerImage')
  if (billingMode === 'per_request') return t('apiDocs.pricing.syncModePerRequest')
  return t('apiDocs.pricing.syncModeToken')
}

function volcengineModelPrices(item: LiveVolcengineSeedanceModelPrice, effectiveRate: number) {
  return buildVolcengineModelPriceLines(item, effectiveRate, docLocale.value)
}

function buildVideoPriceRows(gp: LiveModelGroupPrice) {
  const vp = gp.asyncPricing?.video
  if (!vp) return []
  const perToken = isLiveVideoPricingPerToken(vp)
  const allowed = (gp.resolutions?.length ? gp.resolutions : currentDoc.value.resolutions).filter((r) =>
    (VIDEO_RESOLUTION_ORDER as readonly string[]).includes(r)
  ) as Array<'480p' | '720p' | '1080p' | '4k'>

  return allowed.map((resolution) => {
    const tier = vp.resolution_prices?.[resolution]
    if (perToken) {
      const wo =
        tier?.without_video_input_price_per_million_tokens ??
        vp.without_video_input_price_per_million_tokens
      const wi =
        tier?.with_video_input_price_per_million_tokens ??
        vp.with_video_input_price_per_million_tokens
      const suffix = t('apiDocs.pricing.perMillionTokensSuffix')
      return {
        resolution,
        withoutVideo: wo !== undefined ? `${formatAsyncPrice(wo, gp.effectiveRate)} ${suffix}` : '-',
        withVideo: wi !== undefined ? `${formatAsyncPrice(wi, gp.effectiveRate)} ${suffix}` : '-',
      }
    }
    const wo = tier?.without_video_input_price_per_sec ?? vp.without_video_input_price_per_sec
    const wi = tier?.with_video_input_price_per_sec ?? vp.with_video_input_price_per_sec
    return {
      resolution,
      withoutVideo: `${formatAsyncPrice(wo, gp.effectiveRate)} / s`,
      withVideo: `${formatAsyncPrice(wi, gp.effectiveRate)} / s`,
    }
  })
}

// ── Code Examples & Integrated OSS Upload State ──
const selectedScenarioId = ref<string>(currentDoc.value.scenarios[0]?.id ?? '')
const codeLang = ref<'curl' | 'python' | 'ts'>('curl')
const ossCodeLang = ref<'curl' | 'python' | 'ts'>('curl')
const ossResponseMode = ref<'put' | 'post'>('put')

watch(
  () => currentDoc.value.id,
  () => {
    selectedScenarioId.value = currentDoc.value.scenarios[0]?.id ?? ''
  }
)

const activeScenario = computed(
  () => currentDoc.value.scenarios.find((s) => s.id === selectedScenarioId.value) ?? currentDoc.value.scenarios[0]
)

watch(
  () => activeScenario.value.id,
  () => {
    if (codeLang.value === 'ts' && !activeScenario.value.buildTypeScript) {
      codeLang.value = 'curl'
    }
  }
)

const activeScenarioCode = computed(() => {
  if (codeLang.value === 'ts' && activeScenario.value.buildTypeScript) {
    return activeScenario.value.buildTypeScript(effectiveBaseUrl.value)
  }
  if (codeLang.value === 'python') {
    return activeScenario.value.buildPython(effectiveBaseUrl.value)
  }
  return activeScenario.value.buildCurl(effectiveBaseUrl.value)
})

const activeOssSnippet = computed(() => {
  if (ossCodeLang.value === 'python') {
    return buildIntegratedUploadPython(currentDoc.value, effectiveBaseUrl.value)
  }
  if (ossCodeLang.value === 'ts') {
    return buildIntegratedUploadTypeScript(currentDoc.value, effectiveBaseUrl.value)
  }
  return buildIntegratedUploadCurl(currentDoc.value, effectiveBaseUrl.value)
})

const activeOssResponseExample = computed(() =>
  ossResponseMode.value === 'post' ? OSS_PRESIGN_POST_RESPONSE_EXAMPLE : OSS_PRESIGN_RESPONSE_EXAMPLE
)

// ── Seed Audio 1.5 Voice Search ──
const voiceSearch = ref('')
const voiceGenderFilter = ref('')
const voiceStyleFilter = ref('')

const voiceGenderOptions = computed(() =>
  [...new Set(SEED_AUDIO_VOICES.map((v) => v.gender).filter((g) => g && g !== '—'))]
)

const voiceStyleOptions = computed(() =>
  [...new Set(SEED_AUDIO_VOICES.map((v) => v.style).filter((s) => s && s !== '—'))]
)

const filteredVoices = computed(() => {
  const kw = voiceSearch.value.trim().toLowerCase()
  return SEED_AUDIO_VOICES.filter((voice) => {
    if (voiceGenderFilter.value && voice.gender !== voiceGenderFilter.value) return false
    if (voiceStyleFilter.value && voice.style !== voiceStyleFilter.value) return false
    if (!kw) return true
    return (
      voice.name.toLowerCase().includes(kw) ||
      voice.voice_id.toLowerCase().includes(kw) ||
      voice.gender.toLowerCase().includes(kw) ||
      voice.age.toLowerCase().includes(kw) ||
      voice.language.toLowerCase().includes(kw) ||
      voice.style.toLowerCase().includes(kw)
    )
  })
})

// ── Actions & Helpers ──
async function handleCopyModelId() {
  await copyToClipboard(
    currentDoc.value.id,
    t('apiDocs.messages.modelIdCopied', { model: currentDoc.value.id })
  )
}

async function copySpecificModelId(modelName: string) {
  await copyToClipboard(modelName, t('apiDocs.messages.modelIdCopied', { model: modelName }))
}

async function handleCopyBaseUrl() {
  await copyToClipboard(
    effectiveBaseUrl.value,
    t('apiDocs.messages.baseUrlCopied')
  )
}

function handleDownloadMarkdown() {
  const { filename } = downloadModelDocMarkdown(currentDoc.value, {
    baseUrl: effectiveBaseUrl.value,
    liveGroupPrices: currentLiveGroups.value,
    locale: docLocale.value,
  })
  appStore.showSuccess(t('apiDocs.messages.markdownDownloaded', { filename }))
}

async function handleCopyMarkdown() {
  const markdown = generateModelDocMarkdown(currentDoc.value, {
    baseUrl: effectiveBaseUrl.value,
    liveGroupPrices: currentLiveGroups.value,
    locale: docLocale.value,
  })
  await copyToClipboard(
    markdown,
    t('apiDocs.messages.markdownCopied', { model: currentDoc.value.id })
  )
}

async function copyEndpoint(url: string) {
  await copyToClipboard(url, t('apiDocs.messages.endpointCopied'))
}

async function copyCode(code: string) {
  await copyToClipboard(code, t('apiDocs.messages.codeCopied'))
}

async function handleCopyVoiceId(voiceId: string) {
  await copyToClipboard(voiceId, t('apiDocs.messages.voiceIdCopied', { voiceId }))
}

function mediaTypeLabel(mediaType: AsyncMediaType): string {
  switch (mediaType) {
    case 'video':
      return t('apiDocs.mediaTypes.video')
    case 'volcengine_official':
      return t('apiDocs.mediaTypes.volcengine_official')
    case 'audio':
      return t('apiDocs.mediaTypes.audio')
    case 'image':
      return t('apiDocs.mediaTypes.image')
    case 'sync_image':
      return t('apiDocs.mediaTypes.sync_image')
  }
}

function mediaTypeBadgeClass(mediaType: AsyncMediaType): string {
  switch (mediaType) {
    case 'video':
      return 'border-fuchsia-500/30 bg-fuchsia-500/10 text-fuchsia-700 dark:text-fuchsia-300'
    case 'volcengine_official':
      return 'border-indigo-500/30 bg-indigo-500/10 text-indigo-700 dark:border-violet-400/30 dark:bg-violet-500/15 dark:text-violet-300'
    case 'audio':
      return 'border-lime-500/30 bg-lime-500/10 text-lime-700 dark:text-lime-300'
    case 'image':
      return 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300'
    case 'sync_image':
      return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
  }
}

function statusBadgeClass(status: string): string {
  switch (status) {
    case 'completed':
    case 'succeeded':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    case 'failed':
      return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
    case 'in_progress':
    case 'processing':
    case 'running':
      return 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300'
    default:
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  }
}

onMounted(() => {
  void loadPublicBaseUrl()
  void loadLivePlazaPricing()
})

onUnmounted(() => {
  plazaAbortController?.abort()
})
</script>

<style scoped>
.api-docs-sidebar-scroll {
  scrollbar-width: thin;
  scrollbar-color: rgba(156, 163, 175, 0.35) transparent;
}

.api-docs-sidebar-scroll:hover {
  scrollbar-color: rgba(156, 163, 175, 0.65) transparent;
}

.api-docs-sidebar-scroll::-webkit-scrollbar {
  width: 5px;
}

.api-docs-sidebar-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.api-docs-sidebar-scroll::-webkit-scrollbar-thumb {
  border-radius: 9999px;
  background-color: rgba(156, 163, 175, 0.35);
}

.api-docs-sidebar-scroll:hover::-webkit-scrollbar-thumb {
  background-color: rgba(156, 163, 175, 0.65);
}

:global(.dark) .api-docs-sidebar-scroll {
  scrollbar-color: rgba(107, 114, 128, 0.4) transparent;
}

:global(.dark) .api-docs-sidebar-scroll:hover {
  scrollbar-color: rgba(156, 163, 175, 0.6) transparent;
}

:global(.dark) .api-docs-sidebar-scroll::-webkit-scrollbar-thumb {
  background-color: rgba(107, 114, 128, 0.4);
}

:global(.dark) .api-docs-sidebar-scroll:hover::-webkit-scrollbar-thumb {
  background-color: rgba(156, 163, 175, 0.6);
}
</style>

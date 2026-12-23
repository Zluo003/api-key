import { defineComponent, h } from "vue";
import { flushPromises, mount } from "@vue/test-utils";
import { createPinia } from "pinia";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { AdminGroup } from "@/types";
import GroupsView from "@/views/admin/GroupsView.vue";

const {
  listGroups,
  getModelAllowlistCandidates,
  getAsyncModels,
  getUsageSummary,
  getCapacitySummary,
  getLiveCapability,
  createGroup,
  updateGroup,
  showError,
  showSuccess,
} = vi.hoisted(() => ({
  listGroups: vi.fn(),
  getModelAllowlistCandidates: vi.fn(),
  getAsyncModels: vi.fn(),
  getUsageSummary: vi.fn(),
  getCapacitySummary: vi.fn(),
  getLiveCapability: vi.fn(),
  createGroup: vi.fn(),
  updateGroup: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}));

vi.mock("@/api/admin", () => ({
  adminAPI: {
    groups: {
      list: listGroups,
      getAll: vi.fn(),
      getModelAllowlistCandidates,
      getAsyncModels,
      getUsageSummary,
      getCapacitySummary,
      getLiveCapability,
      create: createGroup,
      update: updateGroup,
      delete: vi.fn(),
      duplicate: vi.fn(),
      updateSortOrder: vi.fn(),
    },
    accounts: {
      list: vi.fn(),
      getById: vi.fn(),
    },
  },
}));

vi.mock("@/stores/app", () => ({
  useAppStore: () => ({
    showError,
    showSuccess,
  }),
}));

vi.mock("@/stores/onboarding", () => ({
  useOnboardingStore: () => ({
    isCurrentStep: vi.fn(() => false),
    nextStep: vi.fn(),
  }),
}));

vi.mock("vue-i18n", async () => {
  const actual = await vi.importActual<typeof import("vue-i18n")>("vue-i18n");
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key,
    }),
  };
});

function makeBaseGroup(overrides: Partial<AdminGroup> = {}): AdminGroup {
  return {
    id: 77,
    name: "Async Video Group",
    description: null,
    platform: "async_video",
    rate_multiplier: 1,
    rpm_limit: 0,
    is_exclusive: false,
    status: "active",
    subscription_type: "standard",
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    long_context_pricing_enabled: true,
    force_openai_fast: false,
    force_openai_ultrafast: false,
    free_openai_fast: false,
    model_pricing: [],
    profit_control_enabled: false,
    profit_min_margin: 0,
    profit_safety_buffer: 0,
    allow_image_generation: false,
    allow_batch_image_generation: false,
    image_count_billing: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    batch_image_discount_multiplier: 0.5,
    batch_image_hold_multiplier: 0.6,
    image_price_1k: null,
    image_price_2k: null,
    image_price_4k: null,
    video_rate_independent: false,
    video_rate_multiplier: 1,
    video_price_480p: null,
    video_price_720p: null,
    video_price_1080p: null,
    web_search_price_per_call: null,
    search_price_per_1k: null,
    audio_realtime_price_per_min: null,
    audio_tts_price_per_million_chars: null,
    audio_stt_price_per_hour: null,
    peak_rate_enabled: false,
    peak_start: "",
    peak_end: "",
    peak_rate_multiplier: 1,
    claude_code_only: false,
    fallback_group_id: null,
    fallback_group_id_on_invalid_request: null,
    allow_messages_dispatch: false,
    allow_live: false,
    require_oauth_only: false,
    require_privacy_set: false,
    created_at: "2026-09-05T00:00:00Z",
    updated_at: "2026-09-05T00:00:00Z",
    model_routing: null,
    model_routing_enabled: false,
    mcp_xml_inject: true,
    supported_model_scopes: [],
    account_count: 1,
    active_account_count: 1,
    rate_limited_account_count: 0,
    codex_models_manifest_config: {
      enabled: false,
      account_ids: [],
      fallback_to_scheduler: false,
    },
    sort_order: 10,
    ...overrides,
  };
}

const AppLayoutStub = defineComponent({
  template: "<main><slot /></main>",
});

const TablePageLayoutStub = defineComponent({
  template:
    '<section><slot name="filters" /><slot name="table" /><slot name="pagination" /></section>',
});

const DataTableStub = defineComponent({
  props: {
    data: { type: Array, default: () => [] },
  },
  template:
    '<div><div v-if="data.length"><slot name="cell-actions" :row="data[0]" /></div></div>',
});

const BaseDialogStub = defineComponent({
  props: {
    show: { type: Boolean, default: false },
  },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
});

const SelectStub = defineComponent({
  props: {
    modelValue: { type: [String, Number, Boolean], default: "" },
    options: { type: Array, default: () => [] },
    disabled: { type: Boolean, default: false },
  },
  emits: ["update:modelValue", "change"],
  template: `<select :value="modelValue" :disabled="disabled" @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)">
    <option value="anthropic">anthropic</option>
    <option value="openai">openai</option>
    <option value="async_video">async_video</option>
    <option value="async_audio">async_audio</option>
    <option value="async_image">async_image</option>
  </select>`,
});

const GroupI18nFieldStub = defineComponent({
  props: {
    modelValue: { type: String, default: "" },
    field: { type: String, default: "" },
  },
  emits: ["update:modelValue", "update:i18n"],
  template: `<input :data-testid="'group-i18n-' + field" :value="modelValue" @input="$emit('update:modelValue', $event.target.value)" />`,
});

const ValidatingFieldStub = defineComponent({
  setup(_, { expose }) {
    expose({ validate: () => true, resetValidation: () => undefined });
    return () => h("div");
  },
});

const mountView = () =>
  mount(GroupsView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
        DataTable: DataTableStub,
        Pagination: true,
        BaseDialog: BaseDialogStub,
        ConfirmDialog: true,
        EmptyState: true,
        Select: SelectStub,
        GroupI18nField: GroupI18nFieldStub,
        PlatformIcon: true,
        Icon: true,
        GroupCapacityBadge: true,
        GroupRateMultipliersModal: true,
        GroupRPMOverridesModal: true,
        ReasoningEffortPolicyFields: ValidatingFieldStub,
        CodexManifestAccountsField: ValidatingFieldStub,
        PricingEntryCard: true,
        VueDraggable: true,
      },
    },
  });

describe("GroupsView async group pricing", () => {
  beforeEach(() => {
    localStorage.clear();
    listGroups.mockReset();
    getModelAllowlistCandidates.mockReset();
    getAsyncModels.mockReset();
    getUsageSummary.mockReset();
    getCapacitySummary.mockReset();
    getLiveCapability.mockReset();
    createGroup.mockReset();
    updateGroup.mockReset();
    showError.mockReset();
    showSuccess.mockReset();

    listGroups.mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      pages: 1,
    });
    getModelAllowlistCandidates.mockResolvedValue([]);
    getAsyncModels.mockResolvedValue({
      group_id: 0,
      platform: "async_video",
      account_count: 0,
      models: [],
    });
    getUsageSummary.mockResolvedValue([]);
    getCapacitySummary.mockResolvedValue([]);
    getLiveCapability.mockResolvedValue({ supported: false });
    createGroup.mockResolvedValue({});
    updateGroup.mockResolvedValue({});
  });

  it("renders per-model AsyncGroupPricingSection for async_video in create modal without global default pricing and submits clean video_model_prices", async () => {
    const wrapper = mountView();
    await flushPromises();

    await wrapper.get('[data-tour="groups-create-btn"]').trigger("click");
    await flushPromises();

    // 默认平台为 anthropic：显示通用 modelPricing，不显示异步定价
    expect(wrapper.find('[data-testid="create-group-model-pricing-section"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="create-group-async-pricing-wrapper"]').exists()).toBe(false);

    // 切换平台至 async_video
    await wrapper.get('[data-tour="group-form-platform"]').setValue("async_video");
    await flushPromises();

    expect(wrapper.find('[data-testid="create-group-model-pricing-section"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="async-group-video-pricing-section"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="async-group-no-accounts-hint"]').exists()).toBe(true);

    await wrapper.get('[data-testid="group-i18n-name"]').setValue("Video Pool A");
    await wrapper.get('[data-testid="async-group-preset-model-select"]').setValue("seedance-2.6-flash");
    await wrapper.get('[data-testid="async-group-add-preset-model"]').trigger("click");
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-480p"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-720p"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-1080p"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.6-flash-res-row-4k"]').exists()).toBe(false);
    await wrapper.get('[data-testid="async-group-model-seedance-2.6-flash-preset-seedance-26-flash"]').trigger("click");

    await wrapper.get("#create-group-form").trigger("submit");
    await flushPromises();

    expect(createGroup).toHaveBeenCalledTimes(1);
    const payload = createGroup.mock.calls[0][0];
    expect(payload.platform).toBe("async_video");
    expect(payload.model_pricing).toEqual([]);
    expect(payload.async_pricing_config).toEqual({
      video_model_prices: {
        "seedance-2.6-flash": {
          without_video_input_price_per_sec: 0.078,
          with_video_input_price_per_sec: 0.156,
          video_input_duration_rule: "output_only",
          resolution_prices: {
            "720p": {
              without_video_input_price_per_sec: 0.078,
              with_video_input_price_per_sec: 0.156,
            },
            "1080p": {
              without_video_input_price_per_sec: 0.351,
              with_video_input_price_per_sec: 0.689,
            },
          },
        },
      },
    });
    expect(getAsyncModels).not.toHaveBeenCalled();
  });

  it("omits async_pricing_config when creating a non-async group", async () => {
    const wrapper = mountView();
    await flushPromises();

    await wrapper.get('[data-tour="groups-create-btn"]').trigger("click");
    await flushPromises();

    await wrapper.get('[data-testid="group-i18n-name"]').setValue("Claude Pool");
    await wrapper.get("#create-group-form").trigger("submit");
    await flushPromises();

    expect(createGroup).toHaveBeenCalledTimes(1);
    const payload = createGroup.mock.calls[0][0];
    expect("async_pricing_config" in payload).toBe(false);
  });

  it("auto-fetches group async account models on edit, renders synced cards + historical unmatched models, supports refresh, and submits updated per-model pricing", async () => {
    const asyncGroup = makeBaseGroup({
      id: 88,
      name: "Prod Video Pool",
      platform: "async_video",
      async_pricing_config: {
        video_pricing: {
          without_video_input_price_per_sec: 0.35,
          with_video_input_price_per_sec: 0.6,
          video_input_duration_rule: "output_only",
        },
        video_model_prices: {
          "sdj-2.6": {
            video_input_duration_rule: "output_only",
            resolution_prices: {
              "720p": {
                without_video_input_price_per_sec: 0.338,
                with_video_input_price_per_sec: 0.494,
              },
              "1080p": {
                without_video_input_price_per_sec: 1.235,
                with_video_input_price_per_sec: 2.47,
              },
              "4k": {
                without_video_input_price_per_sec: 1.95,
                with_video_input_price_per_sec: 3.9,
              },
            },
          },
          happywan: {
            video_input_duration_rule: "output_plus_input",
            resolution_prices: {
              "720p": {
                without_video_input_price_per_sec: 0.4,
                with_video_input_price_per_sec: 0.8,
              },
            },
          },
        },
      },
    });

    listGroups.mockResolvedValue({
      items: [asyncGroup],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    });

    getAsyncModels.mockResolvedValue({
      group_id: 88,
      platform: "async_video",
      account_count: 2,
      models: [
        {
          model: "seedance-2.6",
          upstream_model: "sdj-2.6",
          account_count: 2,
          account_names: ["Main Video #1", "Backup Video #2"],
          resolutions: ["720p", "1080p", "4k"],
          default_duration_rule: "output_only",
        },
        {
          model: "seedance-2.0-fast",
          upstream_model: "sdj-2.0-fast",
          account_count: 1,
          account_names: ["Main Video #1"],
          resolutions: ["480p", "720p"],
          default_duration_rule: "output_only",
        },
      ],
    });

    const wrapper = mountView();
    await flushPromises();

    const editButton = wrapper
      .findAll("button")
      .find((button) => button.text().includes("common.edit"));
    expect(editButton).toBeTruthy();
    await editButton!.trigger("click");
    await flushPromises();

    // 自动调用 GET /admin/groups/88/async-models
    expect(getAsyncModels).toHaveBeenCalledTimes(1);
    expect(getAsyncModels).toHaveBeenCalledWith(88);

    expect(wrapper.find('[data-testid="edit-group-model-pricing-section"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="edit-group-async-pricing-wrapper"]').exists()).toBe(true);
    expect(wrapper.get('[data-testid="async-group-sync-summary"]').text()).toContain('"accountCount":2');
    expect(wrapper.get('[data-testid="async-group-sync-summary"]').text()).toContain('"modelCount":2');

    // 自动展示同步模型卡片 + 账号数徽章 + 精准分辨率档位
    expect(wrapper.get('[data-testid="async-group-model-accounts-seedance-2.6"]').text()).toContain('"count":2');
    expect(wrapper.get('[data-testid="async-group-model-accounts-seedance-2.0-fast"]').text()).toContain('"count":1');
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-480p"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-720p"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-1080p"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="async-group-model-seedance-2.0-fast-res-row-4k"]').exists()).toBe(false);
    expect(wrapper.get('[data-testid="async-group-model-status-seedance-2.0-fast"]').attributes("data-status")).toBe("unconfigured");

    // 历史模型 happywan 保留展示并标记当前账号未包含
    expect(wrapper.find('[data-testid="async-group-model-unmatched-happywan"]').exists()).toBe(true);

    // 刷新按钮再次调用 getAsyncModels(88)
    await wrapper.get('[data-testid="async-group-refresh-models-btn"]').trigger("click");
    await flushPromises();
    expect(getAsyncModels).toHaveBeenCalledTimes(2);

    // 为 seedance-2.0-fast 配置独立分辨率价格并清空历史全局兜底价
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-480p-without"]').setValue("0.05");
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-480p-with"]').setValue("0.1");
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-720p-without"]').setValue("0.09");
    await wrapper.get('[data-testid="async-group-model-seedance-2.0-fast-res-720p-with"]').setValue("0.18");
    await wrapper.get('[data-testid="async-group-clear-legacy-global-pricing"]').trigger("click");

    await wrapper.get("#edit-group-form").trigger("submit");
    await flushPromises();

    expect(updateGroup).toHaveBeenCalledTimes(1);
    expect(updateGroup.mock.calls[0][0]).toBe(88);
    expect(updateGroup.mock.calls[0][1].async_pricing_config).toEqual({
      video_model_prices: {
        "seedance-2.6": {
          video_input_duration_rule: "output_only",
          resolution_prices: {
            "720p": {
              without_video_input_price_per_sec: 0.338,
              with_video_input_price_per_sec: 0.494,
            },
            "1080p": {
              without_video_input_price_per_sec: 1.235,
              with_video_input_price_per_sec: 2.47,
            },
            "4k": {
              without_video_input_price_per_sec: 1.95,
              with_video_input_price_per_sec: 3.9,
            },
          },
        },
        "seedance-2.0-fast": {
          video_input_duration_rule: "output_only",
          resolution_prices: {
            "480p": {
              without_video_input_price_per_sec: 0.05,
              with_video_input_price_per_sec: 0.1,
            },
            "720p": {
              without_video_input_price_per_sec: 0.09,
              with_video_input_price_per_sec: 0.18,
            },
          },
        },
        happywan: {
          video_input_duration_rule: "output_plus_input",
          resolution_prices: {
            "720p": {
              without_video_input_price_per_sec: 0.4,
              with_video_input_price_per_sec: 0.8,
            },
          },
        },
      },
    });
  });

  it("omits async_pricing_config and skips getAsyncModels when updating a non-async group", async () => {
    const openaiGroup = makeBaseGroup({
      id: 99,
      name: "OpenAI Pool",
      platform: "openai",
    });

    listGroups.mockResolvedValue({
      items: [openaiGroup],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    });

    const wrapper = mountView();
    await flushPromises();

    const editButton = wrapper
      .findAll("button")
      .find((button) => button.text().includes("common.edit"));
    await editButton!.trigger("click");
    await flushPromises();

    expect(getAsyncModels).not.toHaveBeenCalled();
    expect(wrapper.find('[data-testid="edit-group-async-pricing-wrapper"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="edit-group-model-pricing-section"]').exists()).toBe(true);

    await wrapper.get("#edit-group-form").trigger("submit");
    await flushPromises();

    expect(updateGroup).toHaveBeenCalledTimes(1);
    expect("async_pricing_config" in updateGroup.mock.calls[0][1]).toBe(false);
  });
});

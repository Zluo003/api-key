//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

// newPlazaService 构造 ListGroups 测试用的 ModelPlazaService（不接计费服务：展示定价原样透传）。
func newPlazaService(channels []Channel, groups []Group, pricing *PricingService) *ModelPlazaService {
	repo := &mockChannelRepository{
		listAllFn: func(ctx context.Context) ([]Channel, error) { return channels, nil },
	}
	return NewModelPlazaService(repo, &stubGroupRepoForAvailable{activeGroups: groups}, nil, pricing, nil, nil)
}

func plazaPricedChannel(id int64, name string, groupIDs []int64, platform string, models ...string) Channel {
	return Channel{
		ID:       id,
		Name:     name,
		Status:   StatusActive,
		GroupIDs: groupIDs,
		ModelPricing: []ChannelModelPricing{{
			Platform:    platform,
			Models:      models,
			BillingMode: BillingModeToken,
			InputPrice:  testPtrFloat64(3e-6),
			OutputPrice: testPtrFloat64(1.5e-5),
		}},
	}
}

func TestListPlazaGroups_GroupCentricAggregation(t *testing.T) {
	// 两个渠道挂同一分组:模型并入同一 PlazaGroup;无模型的分组不返回。
	channels := []Channel{
		plazaPricedChannel(1, "chA", []int64{10}, "anthropic", "claude-sonnet"),
		plazaPricedChannel(2, "chB", []int64{10}, "anthropic", "claude-opus"),
	}
	groups := []Group{
		{ID: 10, Name: "g-main", Description: "desc", Platform: "anthropic", RateMultiplier: 1},
		{ID: 20, Name: "g-empty", Platform: "anthropic", RateMultiplier: 0.5},
	}
	svc := newPlazaService(channels, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1, "无模型的分组不应返回")
	require.Equal(t, int64(10), out[0].ID)
	require.Equal(t, "desc", out[0].Description)
	require.Len(t, out[0].Models, 2)
	// 组内模型按名称排序
	require.Equal(t, "claude-opus", out[0].Models[0].Name)
	require.Equal(t, "claude-sonnet", out[0].Models[1].Name)
}

func TestListPlazaGroups_Fable51HasNoImplicitReasoningMultiplier(t *testing.T) {
	ch := plazaPricedChannel(1, "ch", []int64{10}, "anthropic", "claude-fable-5-1")
	svc := newPlazaService([]Channel{ch}, []Group{{ID: 10, Platform: "anthropic"}}, nil)
	groups, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Len(t, groups[0].Models, 1)
	require.Empty(t, groups[0].Models[0].Pricing.ReasoningEffortMultipliers)
}

func TestListPlazaGroups_DedupFirstWinsWithPricingUpgrade(t *testing.T) {
	// 同名模型:先见者胜;仅当已存条目无定价而新条目有定价时升级替换。
	unpriced := Channel{
		ID: 1, Name: "alpha", Status: StatusActive, GroupIDs: []int64{10},
		// mapping-only → SupportedModels 产出无定价条目
		ModelMapping: map[string]map[string]string{
			"anthropic": {"claude-sonnet": "claude-sonnet"},
		},
	}
	priced := plazaPricedChannel(2, "beta", []int64{10}, "anthropic", "claude-sonnet")
	groups := []Group{{ID: 10, Name: "g", Platform: "anthropic", RateMultiplier: 1}}

	// alpha(无价)按名称序先于 beta(有价):先见者无价,应被有价条目升级。
	svc := newPlazaService([]Channel{priced, unpriced}, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 1)
	require.NotNil(t, out[0].Models[0].Pricing, "无价条目应被有价条目升级")
	require.NotNil(t, out[0].Models[0].Pricing.InputPrice)
}

func TestListPlazaGroups_PlatformIsolation(t *testing.T) {
	// 渠道同时有 anthropic/openai 定价,anthropic 分组只应看到 anthropic 模型。
	ch := Channel{
		ID: 1, Name: "multi", Status: StatusActive, GroupIDs: []int64{10, 20},
		ModelPricing: []ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-sonnet"}, InputPrice: testPtrFloat64(3e-6)},
			{Platform: "openai", Models: []string{"gpt-5"}, InputPrice: testPtrFloat64(2e-6)},
		},
	}
	groups := []Group{
		{ID: 10, Name: "g-claude", Platform: "anthropic", RateMultiplier: 1},
		{ID: 20, Name: "g-gpt", Platform: "openai", RateMultiplier: 1},
	}
	svc := newPlazaService([]Channel{ch}, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 2)
	byName := map[string][]PlazaModel{}
	for _, g := range out {
		byName[g.Name] = g.Models
	}
	require.Len(t, byName["g-claude"], 1)
	require.Equal(t, "claude-sonnet", byName["g-claude"][0].Name)
	require.Len(t, byName["g-gpt"], 1)
	require.Equal(t, "gpt-5", byName["g-gpt"][0].Name)
}

func TestListPlazaGroups_CompositeIncludesConfiguredConcretePlatforms(t *testing.T) {
	anthropicPrice := 3e-6
	openAIPrice := 2e-6
	ch := Channel{
		ID: 1, Name: "multi", Status: StatusActive, GroupIDs: []int64{10},
		ModelPricing: []ChannelModelPricing{
			{Platform: PlatformAnthropic, Models: []string{"shared-model"}, InputPrice: &anthropicPrice},
			{Platform: PlatformOpenAI, Models: []string{"shared-model"}, InputPrice: &openAIPrice},
			{Platform: "", Models: []string{"empty-platform"}},
			{Platform: PlatformComposite, Models: []string{"nested-composite"}},
			{Platform: "unknown-platform", Models: []string{"unknown-platform"}},
		},
	}
	groups := []Group{{ID: 10, Name: "composite", Platform: PlatformComposite, RateMultiplier: 1}}

	out, err := newPlazaService([]Channel{ch}, groups, nil).ListGroups(context.Background())

	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 2, "only concrete platforms are included and same-named models remain distinct")
	require.Equal(t, PlatformAnthropic, out[0].Models[0].Platform)
	require.Equal(t, PlatformOpenAI, out[0].Models[1].Platform)
	require.InDelta(t, anthropicPrice, *out[0].Models[0].Pricing.InputPrice, 1e-12)
	require.InDelta(t, openAIPrice, *out[0].Models[1].Pricing.InputPrice, 1e-12)
}

func TestListPlazaGroups_CompositeAndOrdinaryGroupsDoNotLeakPlatforms(t *testing.T) {
	ch := Channel{
		ID: 1, Name: "multi", Status: StatusActive, GroupIDs: []int64{10, 20},
		ModelPricing: []ChannelModelPricing{
			{Platform: PlatformAnthropic, Models: []string{"claude-sonnet"}, InputPrice: testPtrFloat64(3e-6)},
			{Platform: PlatformOpenAI, Models: []string{"gpt-5"}, InputPrice: testPtrFloat64(2e-6)},
		},
	}
	groups := []Group{
		{ID: 10, Name: "anthropic-only", Platform: PlatformAnthropic, RateMultiplier: 1},
		{ID: 20, Name: "composite", Platform: PlatformComposite, RateMultiplier: 1},
	}

	out, err := newPlazaService([]Channel{ch}, groups, nil).ListGroups(context.Background())

	require.NoError(t, err)
	require.Len(t, out, 2)
	byName := map[string]PlazaGroup{}
	for _, group := range out {
		byName[group.Name] = group
	}
	require.Len(t, byName["anthropic-only"].Models, 1)
	require.Equal(t, []PlazaModel{{
		Name: "claude-sonnet", Platform: PlatformAnthropic, Pricing: byName["anthropic-only"].Models[0].Pricing,
	}}, byName["anthropic-only"].Models)
	require.Len(t, byName["composite"].Models, 2)
	require.Equal(t, []string{"claude-sonnet", "gpt-5"}, []string{
		byName["composite"].Models[0].Name,
		byName["composite"].Models[1].Name,
	})
	require.Equal(t, []string{PlatformAnthropic, PlatformOpenAI}, []string{
		byName["composite"].Models[0].Platform,
		byName["composite"].Models[1].Platform,
	})
}

func TestListPlazaGroups_InactiveChannelSkipped(t *testing.T) {
	inactive := plazaPricedChannel(1, "off", []int64{10}, "anthropic", "claude-sonnet")
	inactive.Status = "inactive"
	groups := []Group{{ID: 10, Name: "g", Platform: "anthropic", RateMultiplier: 1}}
	svc := newPlazaService([]Channel{inactive}, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Empty(t, out)
}

func TestListPlazaGroups_SortedByRateMultiplierAsc(t *testing.T) {
	channels := []Channel{
		plazaPricedChannel(1, "ch", []int64{10, 20, 30}, "anthropic", "claude-sonnet"),
	}
	groups := []Group{
		{ID: 10, Name: "b-standard", Platform: "anthropic", RateMultiplier: 1},
		{ID: 20, Name: "a-standard", Platform: "anthropic", RateMultiplier: 1},
		{ID: 30, Name: "cheap", Platform: "anthropic", RateMultiplier: 0.5},
	}
	svc := newPlazaService(channels, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 3)
	require.Equal(t, "cheap", out[0].Name, "倍率低者在前")
	require.Equal(t, "a-standard", out[1].Name, "同倍率按名称")
	require.Equal(t, "b-standard", out[2].Name)
}

func TestListPlazaGroups_OfficialPricingFill(t *testing.T) {
	pricingSvc := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{
		"claude-sonnet": {
			Mode:                                "chat",
			InputCostPerToken:                   3e-6,
			OutputCostPerToken:                  1.5e-5,
			CacheCreationInputTokenCost:         3.75e-6,
			CacheCreationInputTokenCostAbove1hr: 6e-6,
			CacheReadInputTokenCost:             3e-7,
		},
		"token-absent": {Mode: "image_generation", TokenPricingAbsent: true, OutputCostPerImage: 0.04},
	})
	channels := []Channel{
		plazaPricedChannel(1, "ch", []int64{10}, "anthropic", "claude-sonnet", "unknown-model", "token-absent"),
	}
	groups := []Group{{ID: 10, Name: "g", Platform: "anthropic", RateMultiplier: 1}}
	svc := newPlazaService(channels, groups, pricingSvc)
	// 官方价与计费同源：需要计费服务与解析器（官方参考不查渠道，解析器无需渠道服务）。
	svc.billingService = NewBillingService(&config.Config{}, pricingSvc)
	svc.resolver = NewModelPricingResolver(nil, svc.billingService)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 3)

	byName := map[string]PlazaModel{}
	for _, m := range out[0].Models {
		byName[m.Name] = m
	}
	// 命中:填充完整官方价(含 1h 缓存写入)
	official := byName["claude-sonnet"].OfficialPricing
	require.NotNil(t, official)
	require.InDelta(t, 3e-6, *official.InputPrice, 1e-12)
	require.InDelta(t, 6e-6, *official.CacheWrite1hPrice, 1e-12)
	require.InDelta(t, 3e-7, *official.CacheReadPrice, 1e-12)
	// 未命中:nil(GetModelPricing 的 claude 系列模糊匹配对非 claude 名不生效)
	require.Nil(t, byName["unknown-model"].OfficialPricing)
	// TokenPricingAbsent 条目不作为官方 token 价展示
	require.Nil(t, byName["token-absent"].OfficialPricing)
}

func TestListPlazaGroups_GroupImagePriceOverridesChannelPricing(t *testing.T) {
	// 图片计费模型:档位价按实收口径合成(分组图片价 > 渠道档位价 > 渠道默认按次价),
	// 分组独立倍率字段透传;未配图片价的分组保持渠道定价原样。
	perReq := 0.2
	tier4K := 0.3
	imgPrice := 0.02
	channels := []Channel{{
		ID: 1, Name: "img-ch", Status: StatusActive, GroupIDs: []int64{10, 20},
		ModelPricing: []ChannelModelPricing{{
			Platform:        "openai",
			Models:          []string{"gpt-image-2"},
			BillingMode:     BillingModeImage,
			PerRequestPrice: &perReq,
			Intervals:       []PricingInterval{{TierLabel: "4K", PerRequestPrice: &tier4K}},
		}},
	}}
	groups := []Group{
		{ID: 10, Name: "g-media", Platform: "openai", RateMultiplier: 1,
			ImagePrice1K: &imgPrice, ImageRateIndependent: true, ImageRateMultiplier: 1,
			VideoRateIndependent: true, VideoRateMultiplier: 0.7},
		{ID: 20, Name: "g-plain", Platform: "openai", RateMultiplier: 0.1},
	}
	svc := newPlazaService(channels, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 2)
	byName := map[string]PlazaGroup{}
	for _, g := range out {
		byName[g.Name] = g
	}

	media := byName["g-media"]
	require.True(t, media.ImageRateIndependent)
	require.True(t, media.VideoRateIndependent)
	require.InDelta(t, 0.7, media.VideoRateMultiplier, 1e-9)
	require.InDelta(t, 1.0, media.ImageRateMultiplier, 1e-9)
	require.Len(t, media.Models, 1)
	p := media.Models[0].Pricing
	require.NotNil(t, p)
	require.Len(t, p.Intervals, 3)
	tierPrices := map[string]float64{}
	for _, iv := range p.Intervals {
		require.NotNil(t, iv.PerRequestPrice)
		tierPrices[iv.TierLabel] = *iv.PerRequestPrice
	}
	require.InDelta(t, 0.02, tierPrices["1K"], 1e-9, "1K 用分组图片价")
	require.InDelta(t, 0.2, tierPrices["2K"], 1e-9, "2K 分组未配,回落渠道默认按次价")
	require.InDelta(t, 0.3, tierPrices["4K"], 1e-9, "4K 分组未配,回落渠道档位价")

	plain := byName["g-plain"]
	require.False(t, plain.ImageRateIndependent)
	require.False(t, plain.VideoRateIndependent)
	require.Len(t, plain.Models, 1)
	pp := plain.Models[0].Pricing
	require.NotNil(t, pp)
	require.Len(t, pp.Intervals, 1, "未配分组图片价:渠道定价原样")
	require.InDelta(t, 0.2, *pp.PerRequestPrice, 1e-9)

	// 合成为克隆,渠道原始定价不被修改
	require.Len(t, channels[0].ModelPricing[0].Intervals, 1)
}

func TestListPlazaGroups_GroupModelImagePricingWinsOverGroupImageTiers(t *testing.T) {
	groupImage1K, groupImage2K, groupImage4K := 0.05, 0.055, 0.06
	model1K, model2K, model4K := 0.05, 0.075, 0.1
	channels := []Channel{{
		ID: 1, Name: "img-ch", Status: StatusActive, GroupIDs: []int64{10},
		ModelPricing: []ChannelModelPricing{{
			Platform:        "openai",
			Models:          []string{"yeahzi-image"},
			BillingMode:     BillingModeImage,
			PerRequestPrice: testPtrFloat64(0.2),
		}},
	}}
	groups := []Group{{
		ID: 10, Name: "g", Platform: "openai", RateMultiplier: 1,
		ImagePrice1K: &groupImage1K, ImagePrice2K: &groupImage2K, ImagePrice4K: &groupImage4K,
		ModelPricing: []ChannelModelPricing{{
			Platform:        "openai",
			Models:          []string{"yeahzi-image"},
			BillingMode:     BillingModeImage,
			PerRequestPrice: testPtrFloat64(0.1),
			Intervals: []PricingInterval{
				{TierLabel: "1K", PerRequestPrice: &model1K},
				{TierLabel: "2K", PerRequestPrice: &model2K},
				{TierLabel: "4K", PerRequestPrice: &model4K},
			},
		}},
	}}

	out, err := newPlazaService(channels, groups, nil).ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 1)
	p := out[0].Models[0].Pricing
	require.Equal(t, BillingModeImage, p.BillingMode)
	require.Len(t, p.Intervals, 3)
	tierPrices := map[string]float64{}
	for _, iv := range p.Intervals {
		require.NotNil(t, iv.PerRequestPrice)
		tierPrices[iv.TierLabel] = *iv.PerRequestPrice
	}
	require.InDelta(t, 0.05, tierPrices["1K"], 1e-9)
	require.InDelta(t, 0.075, tierPrices["2K"], 1e-9)
	require.InDelta(t, 0.1, tierPrices["4K"], 1e-9)
}

func TestListPlazaGroups_GroupModelFlatImagePriceWinsOverGroupImageTiers(t *testing.T) {
	groupPrice := 0.2
	channels := []Channel{{
		ID: 1, Name: "img-ch", Status: StatusActive, GroupIDs: []int64{10},
		ModelPricing: []ChannelModelPricing{{
			Platform: "openai", Models: []string{"gemini-3.1-flash-lite-image"},
			BillingMode: BillingModeImage, PerRequestPrice: testPtrFloat64(0.2),
		}},
	}}
	groups := []Group{{
		ID: 10, Name: "g", Platform: "openai", RateMultiplier: 1,
		ImagePrice1K: &groupPrice,
		ModelPricing: []ChannelModelPricing{{
			Platform: "openai", Models: []string{"gemini-3.1-flash-lite-image"},
			BillingMode: BillingModeImage, PerRequestPrice: testPtrFloat64(0.1),
		}},
	}}

	out, err := newPlazaService(channels, groups, nil).ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	p := out[0].Models[0].Pricing
	require.Equal(t, BillingModeImage, p.BillingMode)
	require.NotNil(t, p.PerRequestPrice)
	require.InDelta(t, 0.1, *p.PerRequestPrice, 1e-9)
	require.Empty(t, p.Intervals, "模型级固定价不应被分组图片档位覆盖")
}

func TestListPlazaGroups_GroupImagePriceIgnoredForNonImageModes(t *testing.T) {
	// token 模式定价不受分组图片价影响。
	imgPrice := 0.02
	channels := []Channel{plazaPricedChannel(1, "ch", []int64{10}, "openai", "gpt-5")}
	groups := []Group{{ID: 10, Name: "g", Platform: "openai", RateMultiplier: 1, ImagePrice1K: &imgPrice}}
	svc := newPlazaService(channels, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	p := out[0].Models[0].Pricing
	require.NotNil(t, p)
	require.Empty(t, p.Intervals)
	require.NotNil(t, p.InputPrice)
	require.Nil(t, p.PerRequestPrice)
}

func TestListPlazaGroups_RepoErrorsPropagate(t *testing.T) {
	sentinel := errors.New("boom")
	repo := &mockChannelRepository{
		listAllFn: func(ctx context.Context) ([]Channel, error) { return nil, sentinel },
	}
	svc := NewModelPlazaService(repo, &stubGroupRepoForAvailable{}, nil, nil, nil, nil)
	out, err := svc.ListGroups(context.Background())
	require.Nil(t, out)
	require.ErrorIs(t, err, sentinel)

	svc2 := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(ctx context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{listActiveErr: sentinel},
		nil, nil, nil, nil,
	)
	out2, err2 := svc2.ListGroups(context.Background())
	require.Nil(t, out2)
	require.ErrorIs(t, err2, sentinel)
}

// newPlazaServiceWithBilling 构造接入计费服务与解析器的广场服务：解析器的渠道服务与广场共用同一份渠道数据。
func newPlazaServiceWithBilling(channels []Channel, groups []Group, groupPlatforms map[int64]string, catalog *PricingService) *ModelPlazaService {
	repo := &mockChannelRepository{
		listAllFn: func(ctx context.Context) ([]Channel, error) { return channels, nil },
		getGroupPlatformsFn: func(ctx context.Context, _ []int64) (map[int64]string, error) {
			return groupPlatforms, nil
		},
	}
	cs := NewChannelService(repo, nil, nil, nil, nil)
	bs := NewBillingService(&config.Config{}, catalog)
	return NewModelPlazaService(repo, &stubGroupRepoForAvailable{activeGroups: groups}, nil, catalog, bs, NewModelPricingResolver(cs, bs))
}

func plazaModelsByName(models []PlazaModel) map[string]PlazaModel {
	out := make(map[string]PlazaModel, len(models))
	for _, m := range models {
		out[m.Name] = m
	}
	return out
}

func TestListGroups_TokenLadderFollowsGroupToggle(t *testing.T) {
	// 同一渠道挂开启/关闭阶梯的两个分组：实付档位随分组开关，官方阶梯不受影响。
	channels := []Channel{{
		ID: 1, Name: "ch", Status: StatusActive, GroupIDs: []int64{10, 20},
		ModelPricing: []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{"gpt-5.4"}, BillingMode: BillingModeToken}},
	}}
	groups := []Group{
		{ID: 10, Name: "on", Platform: PlatformOpenAI, RateMultiplier: 1, LongContextPricingEnabled: true},
		{ID: 20, Name: "off", Platform: PlatformOpenAI, RateMultiplier: 2, LongContextPricingEnabled: false},
	}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformOpenAI, 20: PlatformOpenAI},
		newStubPricingServiceFromJSON(t, openAILadderCatalogJSON))
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 2)

	on, off := out[0], out[1]
	require.True(t, on.LongContextPricingEnabled)
	require.False(t, off.LongContextPricingEnabled)

	onModel := on.Models[0]
	require.Equal(t, ContextPricingBasisWholeRequest, onModel.LongContextBasis)
	require.Len(t, onModel.Pricing.Intervals, 2)
	require.Equal(t, "≤272K", onModel.Pricing.Intervals[0].TierLabel)
	require.Equal(t, ">272K", onModel.Pricing.Intervals[1].TierLabel)
	require.InDelta(t, 2.5e-6, *onModel.Pricing.InputPrice, 1e-15)
	require.InDelta(t, 5e-6, *onModel.Pricing.Intervals[1].InputPrice, 1e-15)
	require.InDelta(t, 22.5e-6, *onModel.Pricing.Intervals[1].OutputPrice, 1e-15)
	require.InDelta(t, 5e-6, *onModel.Pricing.Intervals[1].CacheWritePrice, 1e-15)
	require.InDelta(t, 0.5e-6, *onModel.Pricing.Intervals[1].CacheReadPrice, 1e-15)

	offModel := off.Models[0]
	require.Empty(t, offModel.LongContextBasis)
	require.Empty(t, offModel.Pricing.Intervals)
	require.InDelta(t, 2.5e-6, *offModel.Pricing.InputPrice, 1e-15)

	for _, m := range []PlazaModel{onModel, offModel} {
		require.NotNil(t, m.OfficialPricing)
		require.Len(t, m.OfficialPricing.Intervals, 2, "官方阶梯不受分组开关影响")
		require.InDelta(t, 5e-6, *m.OfficialPricing.Intervals[1].InputPrice, 1e-15)
		require.InDelta(t, 2.5e-6, *m.OfficialPricing.InputPrice, 1e-15)
	}
}

func TestListGroups_GeminiCatalogLadderShownWholeRequest(t *testing.T) {
	channels := []Channel{{
		ID: 1, Name: "ch", Status: StatusActive, GroupIDs: []int64{10},
		ModelMapping: map[string]map[string]string{PlatformGemini: {"gemini-2.5-pro": "gemini-2.5-pro"}},
	}}
	groups := []Group{{ID: 10, Name: "g", Platform: PlatformGemini, RateMultiplier: 1, LongContextPricingEnabled: true}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformGemini},
		newStubPricingServiceFromJSON(t, geminiLadderCatalogJSON))
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	m := out[0].Models[0]
	require.Equal(t, ContextPricingBasisWholeRequest, m.LongContextBasis)
	require.Len(t, m.Pricing.Intervals, 2)
	require.Equal(t, "≤200K", m.Pricing.Intervals[0].TierLabel)
	require.Equal(t, ">200K", m.Pricing.Intervals[1].TierLabel)
	require.InDelta(t, 2.5e-6, *m.Pricing.Intervals[1].InputPrice, 1e-15)
	require.InDelta(t, 15e-6, *m.Pricing.Intervals[1].OutputPrice, 1e-15)
	// 官方参考价与实付同源：都来自目录数据的阶梯字段
	require.NotNil(t, m.OfficialPricing)
	require.Len(t, m.OfficialPricing.Intervals, 2)
}

func TestListGroups_GroupTokenCardOverridesChannelPricing(t *testing.T) {
	channels := []Channel{plazaPricedChannel(1, "ch", []int64{10}, PlatformAnthropic, "claude-sonnet-4")}
	groups := []Group{{
		ID: 10, Name: "g", Platform: PlatformAnthropic, RateMultiplier: 1, LongContextPricingEnabled: true,
		ModelPricing: []ChannelModelPricing{{Models: []string{"claude-sonnet-*"}, BillingMode: BillingModeToken, InputPrice: testPtrFloat64(1e-6)}},
	}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformAnthropic}, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	m := out[0].Models[0]
	require.InDelta(t, 1e-6, *m.Pricing.InputPrice, 1e-15, "分组价卡优先于渠道平价")
	require.InDelta(t, 15e-6, *m.Pricing.OutputPrice, 1e-15, "卡未配置的项回落目录价")
	require.Empty(t, m.Pricing.Intervals)
}

func TestListGroups_ImageModelKeepsTierSynthesisWithBilling(t *testing.T) {
	channels := []Channel{{
		ID: 1, Name: "ch", Status: StatusActive, GroupIDs: []int64{10},
		ModelPricing: []ChannelModelPricing{{
			Platform: PlatformOpenAI, Models: []string{"gpt-image-2"}, BillingMode: BillingModeImage,
			PerRequestPrice: testPtrFloat64(0.04),
		}},
	}}
	groups := []Group{{
		ID: 10, Name: "g", Platform: PlatformOpenAI, RateMultiplier: 1, LongContextPricingEnabled: true,
		ImagePrice1K: testPtrFloat64(0.02),
	}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformOpenAI}, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	m := out[0].Models[0]
	require.Equal(t, BillingModeImage, m.Pricing.BillingMode)
	require.Empty(t, m.LongContextBasis)
	require.Len(t, m.Pricing.Intervals, 3)
	require.InDelta(t, 0.02, *m.Pricing.Intervals[0].PerRequestPrice, 1e-12)
	require.InDelta(t, 0.04, *m.Pricing.Intervals[1].PerRequestPrice, 1e-12)
}

func TestListGroups_CatalogMissingStillShowsChannelFlatPricing(t *testing.T) {
	// 目录查不到的模型：计费按渠道平价（未配置项 $0），广场单档展示渠道平价，官方价为空。
	channels := []Channel{plazaPricedChannel(1, "ch", []int64{10}, PlatformAnthropic, "unknown-model-xyz")}
	groups := []Group{{ID: 10, Name: "g", Platform: PlatformAnthropic, RateMultiplier: 1, LongContextPricingEnabled: true}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformAnthropic}, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	m := out[0].Models[0]
	require.NotNil(t, m.Pricing)
	require.InDelta(t, 3e-6, *m.Pricing.InputPrice, 1e-15)
	require.Empty(t, m.Pricing.Intervals)
	require.Nil(t, m.Pricing.CacheWritePrice, "目录无价且渠道未配置 → 无价")
	require.Nil(t, m.OfficialPricing)
}

func TestListGroups_TimePricingPassthrough(t *testing.T) {
	channels := []Channel{{
		ID: 1, Name: "ch", Status: StatusActive, GroupIDs: []int64{10},
		ModelPricing: []ChannelModelPricing{{
			Platform: PlatformDeepseek, Models: []string{"deepseek-chat"}, BillingMode: BillingModeToken,
			InputPrice: testPtrFloat64(0.28e-6), OutputPrice: testPtrFloat64(0.42e-6),
			TimePricing: &ChannelTimePricing{Timezone: "Asia/Shanghai", Periods: []ChannelTimePricingPeriod{
				{StartTime: "00:30", EndTime: "08:30", Multiplier: 0.5},
			}},
		}},
	}}
	groups := []Group{{ID: 10, Name: "cn", Platform: PlatformDeepseek, RateMultiplier: 1, LongContextPricingEnabled: true}}
	svc := newPlazaServiceWithBilling(channels, groups, map[int64]string{10: PlatformDeepseek}, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	m := out[0].Models[0]
	require.NotNil(t, m.TimePricing)
	require.Equal(t, "Asia/Shanghai", m.TimePricing.Timezone)
	require.Len(t, m.TimePricing.Periods, 1)
	require.InDelta(t, 0.5, m.TimePricing.Periods[0].Multiplier, 1e-12)
	// 展示单价为标准时段价
	require.InDelta(t, 0.28e-6, *m.Pricing.InputPrice, 1e-15)
}

type stubPlazaAccountRepo struct {
	AccountRepository
	byGroup map[int64][]Account
	err     error
}

func (r *stubPlazaAccountRepo) ListModelAvailabilityCandidates(
	_ context.Context,
	groupID *int64,
	platforms []string,
	_ bool,
) ([]Account, error) {
	if r.err != nil {
		return nil, r.err
	}
	if groupID == nil {
		return nil, nil
	}
	// 故意返回全部该组账号（含非活跃/不可调度），验证 service 层也有防御性过滤。
	return append([]Account(nil), r.byGroup[*groupID]...), nil
}

func TestListPlazaGroups_AsyncGroupsModelsPricingAllowlistAndAccountFiltering(t *testing.T) {
	accRepo := &stubPlazaAccountRepo{
		byGroup: map[int64][]Account{
			// 100: async_video 组：包含 1 个空映射活跃账号 + 1 个部分映射（含旧别名）活跃账号 + 1 个 inactive + 1 个 unschedulable
			100: {
				{
					ID: 1, Name: "vid-unmapped", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{"api_key": "k1"},
				},
				{
					ID: 2, Name: "vid-mapped", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 2,
					Credentials: map[string]any{
						"api_key": "k2",
						"model_mapping": map[string]any{
							"sdj-2.6":      "sdj-2.6",
							"seedance-2.6": "sdj-2.6", // 同账号别名+标准名只计 1 次
							"happywan":     "happywan",
						},
					},
				},
				{
					ID: 3, Name: "vid-inactive", Platform: PlatformAsyncVideo, Status: StatusDisabled, Schedulable: true,
					Credentials: map[string]any{"api_key": "k3"},
				},
				{
					ID: 4, Name: "vid-unschedulable", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: false,
					Credentials: map[string]any{"api_key": "k4"},
				},
			},
			// 101: async_video 全禁用/不可调度组 -> 应作为空组过滤
			101: {
				{ID: 5, Name: "off", Platform: PlatformAsyncVideo, Status: StatusDisabled, Schedulable: true},
				{ID: 6, Name: "unsched", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: false},
			},
			// 102: async_audio 组
			102: {
				{ID: 7, Name: "aud-1", Platform: PlatformAsyncAudio, Status: StatusActive, Schedulable: true},
			},
			// 103: async_image 组
			103: {
				{ID: 8, Name: "img-1", Platform: PlatformAsyncImage, Status: StatusActive, Schedulable: true},
			},
		},
	}

	groups := []Group{
		{
			ID: 100, Name: "video-pro", Platform: PlatformAsyncVideo, RateMultiplier: 1.5,
			// 仅放行 seedance-2.6 / seedance-2.5-flash / happywan（含旧别名 sdj-2.6 兼容）
			ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"sdj-2.6", "seedance-2.5-flash", "happywan"}},
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*AsyncVideoPricing{
					"seedance-2.6": {
						VideoInputDurationRule: VideoInputDurationRuleOutputOnly,
						ResolutionPrices: map[string]VideoResolutionPricing{
							"720p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.338), WithVideoInputPricePerSec: AsyncPricePtr(0.494)},
							"1080p": {WithoutVideoInputPricePerSec: AsyncPricePtr(1.235), WithVideoInputPricePerSec: AsyncPricePtr(2.47)},
							"4k":    {WithoutVideoInputPricePerSec: AsyncPricePtr(1.95), WithVideoInputPricePerSec: AsyncPricePtr(3.90)},
						},
					},
					// seedance-2.5-flash 配置显式 0 免费价（且故意给一个 4k 校验会被过滤掉不支持的分辨率）
					"seedance-2.5-flash": {
						ResolutionPrices: map[string]VideoResolutionPricing{
							"720p": {WithoutVideoInputPricePerSec: AsyncPricePtr(0)},
							"4k":   {WithoutVideoInputPricePerSec: AsyncPricePtr(9.99)},
						},
					},
					// happywan 故意不配置价格，验证 pricing_configured == false 且保留默认 output_plus_input 规则
				},
			},
		},
		{
			ID: 101, Name: "video-dead", Platform: PlatformAsyncVideo, RateMultiplier: 1.0,
		},
		{
			ID: 102, Name: "audio-main", Platform: PlatformAsyncAudio, RateMultiplier: 1.2,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				AudioModelPrices: map[string]*AsyncAudioPricing{
					"seed-audio-1.5": {
						WithoutVideoInputPricePerSec: AsyncPricePtr(0.05),
						WithVideoInputPricePerSec:    AsyncPricePtr(0.08),
					},
				},
			},
		},
		{
			ID: 103, Name: "image-main", Platform: PlatformAsyncImage, RateMultiplier: 2.0,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				ImageModelPrices: map[string]*AsyncImagePricing{
					"seedream-5.5": {
						ReferenceImagePrice: AsyncPricePtr(0.01),
						Price1K:             AsyncPricePtr(0.10),
						Price2K:             AsyncPricePtr(0.20),
						DefaultPrice:        AsyncPricePtr(0.25),
						LayerPrice:          AsyncPricePtr(0.04),
					},
				},
			},
		},
	}

	svc := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{activeGroups: groups},
		accRepo,
		nil, nil, nil,
	)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 3, "无活跃可调度账号的 video-dead 分组应被过滤")

	byGroup := map[string]PlazaGroup{}
	for _, g := range out {
		byGroup[g.Name] = g
	}
	require.NotContains(t, byGroup, "video-dead")

	// 1. 验证 async_video 分组
	vidGroup := byGroup["video-pro"]
	require.Equal(t, PlatformAsyncVideo, vidGroup.Platform)
	require.Len(t, vidGroup.Models, 3, "受 ModelAllowlist 过滤只返回 3 款模型")
	// 按内置目录顺序排列
	require.Equal(t, []string{"seedance-2.6", "seedance-2.5-flash", "happywan"}, []string{
		vidGroup.Models[0].Name,
		vidGroup.Models[1].Name,
		vidGroup.Models[2].Name,
	})

	s26 := vidGroup.Models[0]
	require.Equal(t, AsyncMediaTypeVideo, s26.MediaType)
	require.Equal(t, PlatformAsyncVideo, s26.BillingMode)
	require.Equal(t, []string{"720p", "1080p", "4k"}, s26.Resolutions)
	require.Equal(t, "4~30s", s26.DurationRange)
	require.True(t, s26.HasDoc)
	require.NotNil(t, s26.PricingConfigured)
	require.True(t, *s26.PricingConfigured)
	require.NotNil(t, s26.AsyncPricing)
	require.NotNil(t, s26.AsyncPricing.Video)
	require.Equal(t, VideoInputDurationRuleOutputOnly, s26.AsyncPricing.Video.VideoInputDurationRule)
	// 验证返回分组原始基准单价（未乘 rate_multiplier=1.5）
	require.InDelta(t, 0.338, *s26.AsyncPricing.Video.ResolutionPrices["720p"].WithoutVideoInputPricePerSec, 1e-9)
	require.InDelta(t, 3.90, *s26.AsyncPricing.Video.ResolutionPrices["4k"].WithVideoInputPricePerSec, 1e-9)

	s25f := vidGroup.Models[1]
	require.Equal(t, []string{"480p", "720p"}, s25f.Resolutions)
	require.NotNil(t, s25f.PricingConfigured)
	require.True(t, *s25f.PricingConfigured, "显式 0 元免费价也算已配价")
	require.NotContains(t, s25f.AsyncPricing.Video.ResolutionPrices, "4k", "不支持的分辨率价应过滤")
	require.InDelta(t, 0.0, *s25f.AsyncPricing.Video.ResolutionPrices["720p"].WithoutVideoInputPricePerSec, 1e-9)

	hw := vidGroup.Models[2]
	require.Equal(t, "4~45s", hw.DurationRange)
	require.NotNil(t, hw.PricingConfigured)
	require.False(t, *hw.PricingConfigured, "happywan 未配价应显式标示 pricing_configured=false")
	require.NotNil(t, hw.AsyncPricing)
	require.NotNil(t, hw.AsyncPricing.Video)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, hw.AsyncPricing.Video.VideoInputDurationRule)

	// 2. 验证 async_audio 分组
	audGroup := byGroup["audio-main"]
	require.Len(t, audGroup.Models, 1)
	aud := audGroup.Models[0]
	require.Equal(t, "seed-audio-1.5", aud.Name)
	require.Equal(t, AsyncMediaTypeAudio, aud.MediaType)
	require.Equal(t, PlatformAsyncAudio, aud.BillingMode)
	require.True(t, aud.HasDoc)
	require.NotNil(t, aud.PricingConfigured)
	require.True(t, *aud.PricingConfigured)
	require.InDelta(t, 0.05, *aud.AsyncPricing.Audio.WithoutVideoInputPricePerSec, 1e-9)
	require.InDelta(t, 0.08, *aud.AsyncPricing.Audio.WithVideoInputPricePerSec, 1e-9)

	// 3. 验证 async_image 分组
	imgGroup := byGroup["image-main"]
	require.Len(t, imgGroup.Models, 1)
	img := imgGroup.Models[0]
	require.Equal(t, "seedream-5.5", img.Name)
	require.Equal(t, AsyncMediaTypeImage, img.MediaType)
	require.Equal(t, PlatformAsyncImage, img.BillingMode)
	require.Equal(t, []string{"1K", "1.5K", "2K"}, img.Resolutions)
	require.True(t, img.HasDoc)
	require.NotNil(t, img.PricingConfigured)
	require.True(t, *img.PricingConfigured)
	require.InDelta(t, 0.01, *img.AsyncPricing.Image.ReferenceImagePrice, 1e-9)
	require.InDelta(t, 0.10, *img.AsyncPricing.Image.Price1K, 1e-9)
	require.InDelta(t, 0.20, *img.AsyncPricing.Image.Price2K, 1e-9)
	require.InDelta(t, 0.25, *img.AsyncPricing.Image.DefaultPrice, 1e-9)
	require.NotNil(t, img.AsyncPricing.Image.LayerPrice)
	require.InDelta(t, 0.04, *img.AsyncPricing.Image.LayerPrice, 1e-9)
}

func TestListPlazaGroups_AsyncImageLayerPriceOnlyConfigured(t *testing.T) {
	accRepo := &stubPlazaAccountRepo{
		byGroup: map[int64][]Account{
			201: {
				{ID: 1, Platform: PlatformAsyncImage, Status: StatusActive, Schedulable: true},
			},
		},
	}
	groups := []Group{
		{
			ID: 201, Name: "image-layer-only", Platform: PlatformAsyncImage, RateMultiplier: 1.0,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				ImageModelPrices: map[string]*AsyncImagePricing{
					"seedream-5.5": {
						LayerPrice: AsyncPricePtr(0.0),
					},
				},
			},
		},
	}

	svc := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{activeGroups: groups},
		accRepo,
		nil, nil, nil,
	)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 1)
	img := out[0].Models[0]
	require.Equal(t, "seedream-5.5", img.Name)
	require.NotNil(t, img.PricingConfigured)
	require.True(t, *img.PricingConfigured, "仅配置显式 0 元 layer_price 也应视为已配价")
	require.NotNil(t, img.AsyncPricing)
	require.NotNil(t, img.AsyncPricing.Image)
	require.NotNil(t, img.AsyncPricing.Image.LayerPrice)
	require.InDelta(t, 0.0, *img.AsyncPricing.Image.LayerPrice, 1e-9)
}

func TestListPlazaGroups_OrdinaryChannelModelsRespectGroupAllowlist(t *testing.T) {
	ch := plazaPricedChannel(1, "ch", []int64{10}, PlatformAnthropic, "claude-sonnet-4", "claude-opus-4")
	groups := []Group{{
		ID:             10,
		Name:           "filtered-claude",
		Platform:       PlatformAnthropic,
		RateMultiplier: 1.0,
		ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"claude-sonnet-*"}},
	}}
	svc := newPlazaService([]Channel{ch}, groups, nil)
	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Len(t, out[0].Models, 1)
	require.Equal(t, "claude-sonnet-4", out[0].Models[0].Name)
}

func TestListPlazaGroups_AutoDiscoversLLMAndSyncImageModelsWithoutChannels(t *testing.T) {
	pricingSvc := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{
		"claude-sonnet-4-6": {
			Mode:                        "chat",
			InputCostPerToken:           3e-6,
			OutputCostPerToken:          1.5e-5,
			CacheCreationInputTokenCost: 3.75e-6,
			CacheReadInputTokenCost:     3e-7,
		},
		"gpt-5.4": {
			Mode:                    "chat",
			InputCostPerToken:       2.5e-6,
			OutputCostPerToken:      1.5e-5,
			CacheReadInputTokenCost: 2.5e-7,
		},
		"gpt-image-1": {
			Mode:                    "image_generation",
			InputCostPerToken:       5e-6,
			OutputCostPerImageToken: 4e-5,
		},
		"dall-e-3": {
			Mode:               "image_generation",
			OutputCostPerImage: 0.04,
		},
		"gemini-3-flash": {
			Mode:               "chat",
			InputCostPerToken:  5e-7,
			OutputCostPerToken: 3e-6,
		},
		"gemini-2.5-flash-image": {
			Mode:               "image_generation",
			OutputCostPerImage: 0.039,
		},
		"gemini-3-pro-image-preview": {
			Mode:               "image_generation",
			OutputCostPerImage: 0.134,
		},
	})
	bs := NewBillingService(&config.Config{}, pricingSvc)
	resolver := NewModelPricingResolver(nil, bs)

	accRepo := &stubPlazaAccountRepo{
		byGroup: map[int64][]Account{
			// 201: Anthropic 分组（无 Channel，仅绑定 1 个活跃账号 + 1 个停用账号 + 1 个不可调度账号）
			201: {
				{
					ID: 1, Name: "claude-active", Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k-claude",
						"model_mapping": map[string]any{
							"claude-sonnet-4-6": "claude-sonnet-4-6",
							"claude-opus-4-6":   "claude-opus-4-6",
						},
					},
				},
				{
					ID: 2, Name: "claude-disabled", Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
					Status: StatusDisabled, Schedulable: true,
					Credentials: map[string]any{
						"model_mapping": map[string]any{"claude-disabled-model": "claude-disabled-model"},
					},
				},
				{
					ID: 3, Name: "claude-unsched", Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: false,
					Credentials: map[string]any{
						"model_mapping": map[string]any{"claude-unsched-model": "claude-unsched-model"},
					},
				},
			},
			// 202: OpenAI 分组（无 Channel，开启 AllowImageGeneration + ImageCountBilling + 分组 1K/2K/4K 图片价）
			202: {
				{
					ID: 4, Name: "openai-active", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k-openai"},
				},
			},
			// 203: OpenAI 分组关闭生图开关（AllowImageGeneration=false） -> 仅显示 LLM，不显示同步图片模型
			203: {
				{
					ID: 5, Name: "openai-llm-only", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k-openai-2"},
				},
			},
			// 204: Gemini 专属分组（无 Channel，开启 AllowImageGeneration，未配分组图片价 -> 使用 LiteLLM 默认按张价）
			204: {
				{
					ID: 6, Name: "gemini-active", Platform: PlatformGemini, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k-gemini"},
				},
			},
			// 205: 全停用账号分组 -> 应作为空组隐藏
			205: {
				{
					ID: 7, Name: "dead-acc", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
					Status: StatusDisabled, Schedulable: true,
				},
			},
		},
	}

	groups := []Group{
		{
			ID: 201, Name: "claude-public", Platform: PlatformAnthropic, RateMultiplier: 1.0,
			ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"claude-sonnet-4-6"}},
		},
		{
			ID: 202, Name: "openai-full", Platform: PlatformOpenAI, RateMultiplier: 1.2,
			AllowImageGeneration: true,
			ImageCountBilling:    true,
			ImageRateIndependent: true,
			ImageRateMultiplier:  0.8,
			ImagePrice1K:         testPtrFloat64(0.04),
			ImagePrice2K:         testPtrFloat64(0.08),
			ImagePrice4K:         testPtrFloat64(0.16),
		},
		{
			ID: 203, Name: "openai-text-only", Platform: PlatformOpenAI, RateMultiplier: 1.0,
			AllowImageGeneration: false,
		},
		{
			ID: 204, Name: "gemini-vip", Platform: PlatformGemini, RateMultiplier: 0.9,
			IsExclusive:          true,
			AllowImageGeneration: true,
		},
		{
			ID: 205, Name: "openai-dead", Platform: PlatformOpenAI, RateMultiplier: 1.0,
		},
	}

	svc := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{activeGroups: groups},
		accRepo,
		pricingSvc,
		bs,
		resolver,
	)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 4, "停用账号的 openai-dead 分组不应返回")

	byGroup := make(map[string]PlazaGroup, len(out))
	for _, g := range out {
		byGroup[g.Name] = g
	}
	require.NotContains(t, byGroup, "openai-dead")

	// 1. Anthropic 分组：自动发现活跃账号模型、受 ModelAllowlist 过滤、排除停用/不可调度账号、填充 Token 定价
	claudeGroup := byGroup["claude-public"]
	require.False(t, claudeGroup.IsExclusive)
	require.Len(t, claudeGroup.Models, 1)
	require.Equal(t, "claude-sonnet-4-6", claudeGroup.Models[0].Name)
	require.NotNil(t, claudeGroup.Models[0].Pricing)
	require.Equal(t, BillingModeToken, claudeGroup.Models[0].Pricing.BillingMode)
	require.InDelta(t, 3e-6, *claudeGroup.Models[0].Pricing.InputPrice, 1e-12)
	require.InDelta(t, 1.5e-5, *claudeGroup.Models[0].Pricing.OutputPrice, 1e-12)

	// 2. OpenAI 分组（AllowImageGeneration=true）：自动发现 LLM + gpt-image-1/1.5/2 + dall-e-3，同步图片带分组 1K/2K/4K 图片价
	openAIFull := byGroup["openai-full"]
	require.True(t, openAIFull.ImageRateIndependent)
	require.InDelta(t, 0.8, openAIFull.ImageRateMultiplier, 1e-9)
	openAIModels := plazaModelsByName(openAIFull.Models)
	require.Contains(t, openAIModels, "gpt-5.4")
	require.Equal(t, BillingModeToken, openAIModels["gpt-5.4"].Pricing.BillingMode)
	require.InDelta(t, 2.5e-6, *openAIModels["gpt-5.4"].Pricing.InputPrice, 1e-12)

	for _, imgModel := range []string{"gpt-image-1", "gpt-image-1.5", "gpt-image-2", "dall-e-3"} {
		m, ok := openAIModels[imgModel]
		require.Truef(t, ok, "openai-full 应自动包含同步图片模型 %s", imgModel)
		require.NotNil(t, m.Pricing)
		require.Equal(t, BillingModeImage, m.Pricing.BillingMode)
		require.Len(t, m.Pricing.Intervals, 3)
		require.Equal(t, "1K", m.Pricing.Intervals[0].TierLabel)
		require.InDelta(t, 0.04, *m.Pricing.Intervals[0].PerRequestPrice, 1e-9)
		require.Equal(t, "2K", m.Pricing.Intervals[1].TierLabel)
		require.InDelta(t, 0.08, *m.Pricing.Intervals[1].PerRequestPrice, 1e-9)
		require.Equal(t, "4K", m.Pricing.Intervals[2].TierLabel)
		require.InDelta(t, 0.16, *m.Pricing.Intervals[2].PerRequestPrice, 1e-9)
	}

	// 3. OpenAI 分组关闭生图开关：仍显示 LLM（gpt-5.4），但隐藏同步图片模型
	openAITextOnly := plazaModelsByName(byGroup["openai-text-only"].Models)
	require.Contains(t, openAITextOnly, "gpt-5.4")
	require.NotContains(t, openAITextOnly, "gpt-image-1")
	require.NotContains(t, openAITextOnly, "gpt-image-1.5")
	require.NotContains(t, openAITextOnly, "dall-e-3")

	// 4. Gemini 专属分组（AllowImageGeneration=true）：自动显示 Gemini LLM + 同步图片模型（含默认按张价）
	geminiGroup := byGroup["gemini-vip"]
	require.True(t, geminiGroup.IsExclusive)
	geminiModels := plazaModelsByName(geminiGroup.Models)
	require.Contains(t, geminiModels, "gemini-3-flash")
	require.Equal(t, BillingModeToken, geminiModels["gemini-3-flash"].Pricing.BillingMode)
	require.InDelta(t, 5e-7, *geminiModels["gemini-3-flash"].Pricing.InputPrice, 1e-12)

	for _, imgModel := range []string{"gemini-2.5-flash-image", "gemini-3-pro-image-preview", "gemini-3.1-flash-image-preview"} {
		m, ok := geminiModels[imgModel]
		require.Truef(t, ok, "gemini-vip 应自动包含同步图片模型 %s", imgModel)
		require.NotNil(t, m.Pricing)
		require.Equal(t, BillingModeImage, m.Pricing.BillingMode)
		require.Len(t, m.Pricing.Intervals, 3)
	}
	// gemini-2.5-flash-image 使用 LiteLLM 0.039 × (1 / 1.5 / 2)
	require.InDelta(t, 0.039, *geminiModels["gemini-2.5-flash-image"].Pricing.Intervals[0].PerRequestPrice, 1e-9)
	require.InDelta(t, 0.0585, *geminiModels["gemini-2.5-flash-image"].Pricing.Intervals[1].PerRequestPrice, 1e-9)
	require.InDelta(t, 0.078, *geminiModels["gemini-2.5-flash-image"].Pricing.Intervals[2].PerRequestPrice, 1e-9)
	// gemini-3-pro-image-preview 使用 LiteLLM 0.134 × (1 / 1.5 / 2)
	require.InDelta(t, 0.134, *geminiModels["gemini-3-pro-image-preview"].Pricing.Intervals[0].PerRequestPrice, 1e-9)
	require.InDelta(t, 0.201, *geminiModels["gemini-3-pro-image-preview"].Pricing.Intervals[1].PerRequestPrice, 1e-9)
	require.InDelta(t, 0.268, *geminiModels["gemini-3-pro-image-preview"].Pricing.Intervals[2].PerRequestPrice, 1e-9)
}

func TestModelPlaza_AsyncVideoIncludesMuseVideo20(t *testing.T) {
	accRepo := &stubPlazaAccountRepo{
		byGroup: map[int64][]Account{
			200: {
				{
					ID: 1, Name: "vid-unmapped", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{"api_key": "k1"},
				},
			},
			201: {
				{
					ID: 2, Name: "vid-muse-alias", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{
						"api_key": "k2",
						"model_mapping": map[string]any{
							"musevideo-2.0": "muse-video-2.0",
						},
					},
				},
			},
		},
	}

	groups := []Group{
		{
			ID: 200, Name: "video-full", Platform: PlatformAsyncVideo, RateMultiplier: 1.0,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*AsyncVideoPricing{
					"muse-video-2.0": {
						VideoInputDurationRule: VideoInputDurationRuleOutputOnly,
						ResolutionPrices: map[string]VideoResolutionPricing{
							"720p": {
								WithoutVideoInputPricePerSec: AsyncPricePtr(0.07),
								WithVideoInputPricePerSec:    AsyncPricePtr(0.07),
							},
							// Unsupported 1080p must be stripped in plaza output for muse-video-2.0
							"1080p": {
								WithoutVideoInputPricePerSec: AsyncPricePtr(0.20),
							},
						},
					},
				},
			},
		},
		{
			ID: 201, Name: "video-muse-unpriced", Platform: PlatformAsyncVideo, RateMultiplier: 1.2,
		},
	}

	svc := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{activeGroups: groups},
		accRepo,
		nil, nil, nil,
	)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 2)

	byGroup := map[string]PlazaGroup{}
	for _, g := range out {
		byGroup[g.Name] = g
	}

	// 1. Unmapped async_video group exposes all 10 built-in video models including muse-video-2.0
	fullGroup := byGroup["video-full"]
	require.Len(t, fullGroup.Models, 10)
	require.Equal(t, "seedance-2.6-flash", fullGroup.Models[0].Name)
	require.Equal(t, []string{"480p", "720p", "1080p"}, fullGroup.Models[0].Resolutions)
	museFull := fullGroup.Models[9]
	require.Equal(t, "muse-video-2.0", museFull.Name)
	require.Equal(t, PlatformAsyncVideo, museFull.Platform)
	require.Equal(t, AsyncMediaTypeVideo, museFull.MediaType)
	require.Equal(t, PlatformAsyncVideo, museFull.BillingMode)
	require.Equal(t, []string{"720p"}, museFull.Resolutions)
	require.Equal(t, "4~30s", museFull.DurationRange)
	require.True(t, museFull.HasDoc)
	require.NotNil(t, museFull.PricingConfigured)
	require.True(t, *museFull.PricingConfigured)
	require.NotNil(t, museFull.AsyncPricing)
	require.NotNil(t, museFull.AsyncPricing.Video)
	require.Equal(t, VideoInputDurationRuleOutputOnly, museFull.AsyncPricing.Video.VideoInputDurationRule)
	require.NotContains(t, museFull.AsyncPricing.Video.ResolutionPrices, "1080p")
	require.InDelta(t, 0.07, *museFull.AsyncPricing.Video.ResolutionPrices["720p"].WithoutVideoInputPricePerSec, 1e-9)
	require.InDelta(t, 0.07, *museFull.AsyncPricing.Video.ResolutionPrices["720p"].WithVideoInputPricePerSec, 1e-9)

	// 2. Alias-mapped unpriced group normalizes musevideo-2.0 -> muse-video-2.0 and marks pricing_configured=false
	unpricedGroup := byGroup["video-muse-unpriced"]
	require.Len(t, unpricedGroup.Models, 1)
	museUnpriced := unpricedGroup.Models[0]
	require.Equal(t, "muse-video-2.0", museUnpriced.Name)
	require.Equal(t, []string{"720p"}, museUnpriced.Resolutions)
	require.Equal(t, "4~30s", museUnpriced.DurationRange)
	require.NotNil(t, museUnpriced.PricingConfigured)
	require.False(t, *museUnpriced.PricingConfigured)
	require.Equal(t, VideoInputDurationRuleOutputOnly, museUnpriced.AsyncPricing.Video.VideoInputDurationRule)
}

func TestModelPlaza_NewtokenAdapterFiltersModelsAndExposesPerTokenPricing(t *testing.T) {
	accRepo := &stubPlazaAccountRepo{
		byGroup: map[int64][]Account{
			301: {
				{
					ID: 11, Name: "nt-acc", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{"api_key": "k-nt"},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
						},
					},
				},
			},
		},
	}
	groups := []Group{
		{
			ID: 301, Name: "seedance-token-plaza", Platform: PlatformAsyncVideo, RateMultiplier: 0.8,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*AsyncVideoPricing{
					"seedance-2.5": {
						BillingMode:                            VideoBillingModePerToken,
						WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(70),
						WithVideoInputPricePerMillionTokens:    AsyncPricePtr(42),
						ResolutionPrices: map[string]VideoResolutionPricing{
							"4k": {
								WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(31),
								WithVideoInputPricePerMillionTokens:    AsyncPricePtr(19),
							},
						},
					},
					// per_token mode with only per_second price configured -> PricingConfigured must be false
					"seedance-2.0": {
						BillingMode:                  VideoBillingModePerToken,
						WithoutVideoInputPricePerSec: AsyncPricePtr(0.5),
					},
				},
			},
		},
	}

	svc := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{activeGroups: groups},
		accRepo,
		nil, nil, nil,
	)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 1)
	// Unmapped newtoken account must expose ONLY the 7 Seedance models (no happywan / muse-video-2.0)
	require.Len(t, out[0].Models, 7)

	byModel := plazaModelsByName(out[0].Models)
	require.NotContains(t, byModel, "happywan")
	require.NotContains(t, byModel, "happywan-prime")
	require.NotContains(t, byModel, "muse-video-2.0")
	require.Equal(t, []string{"480p", "720p", "1080p"}, byModel["seedance-2.6-flash"].Resolutions)

	s25 := byModel["seedance-2.5"]
	require.NotNil(t, s25.PricingConfigured)
	require.True(t, *s25.PricingConfigured)
	require.NotNil(t, s25.AsyncPricing)
	require.NotNil(t, s25.AsyncPricing.Video)
	require.Equal(t, VideoBillingModePerToken, s25.AsyncPricing.Video.BillingMode)
	require.InDelta(t, 70.0, *s25.AsyncPricing.Video.WithoutVideoInputPricePerMillionTokens, 1e-9)
	require.InDelta(t, 42.0, *s25.AsyncPricing.Video.WithVideoInputPricePerMillionTokens, 1e-9)
	require.InDelta(t, 31.0, *s25.AsyncPricing.Video.ResolutionPrices["4k"].WithoutVideoInputPricePerMillionTokens, 1e-9)

	s20 := byModel["seedance-2.0"]
	require.NotNil(t, s20.PricingConfigured)
	require.False(t, *s20.PricingConfigured, "per_token model without token prices must report pricing_configured=false")
	require.Equal(t, VideoBillingModePerToken, s20.AsyncPricing.Video.BillingMode)
}

func TestModelPlaza_AsyncVideoModelResolutionsUnionAndPriceTrimming(t *testing.T) {
	accRepo := &stubPlazaAccountRepo{
		byGroup: map[int64][]Account{
			// Group 401: Acc A enables [720p] and Acc B enables [4k] on seedance-2.6;
			// unschedulable Acc C with [1080p] must be ignored -> union = [720p, 4k], 1080p price stripped!
			// On seedance-2.5, only Acc A supports it with [720p], while group only priced 1080p -> 1080p price stripped & PricingConfigured=false.
			401: {
				{
					ID: 41, Name: "acc-720", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{
						"api_key": "k41",
						"model_mapping": map[string]any{
							"seedance-2.6":       "sdj-2.6",
							"seedance-2.5":       "sdj-2.5",
							"seedance-2.6-flash": "sdj-2.6-flash",
						},
					},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"model_resolutions": map[string]any{
								"seedance-2.6":       []string{"720p"},
								"seedance-2.5":       []string{"720p"},
								"seedance-2.6-flash": []string{"720p", "1080p"},
							},
						},
					},
				},
				{
					ID: 42, Name: "acc-4k", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 2,
					Credentials: map[string]any{
						"api_key": "k42",
						"model_mapping": map[string]any{
							"seedance-2.6": "sdj-2.6",
						},
					},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"model_resolutions": map[string]any{
								"seedance-2.6": []string{"4k"},
							},
						},
					},
				},
				{
					ID: 43, Name: "acc-paused-1080", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: false, Priority: 1,
					Credentials: map[string]any{
						"api_key": "k43",
						"model_mapping": map[string]any{
							"seedance-2.6": "sdj-2.6",
						},
					},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"model_resolutions": map[string]any{
								"seedance-2.6": []string{"1080p"},
							},
						},
					},
				},
			},
			// Group 402: restricted Acc + legacy unconfigured Acc -> union includes all spec resolutions
			402: {
				{
					ID: 44, Name: "acc-restricted", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 1,
					Credentials: map[string]any{
						"api_key": "k44",
						"model_mapping": map[string]any{
							"seedance-2.6": "sdj-2.6",
						},
					},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"model_resolutions": map[string]any{
								"seedance-2.6": []string{"720p"},
							},
						},
					},
				},
				{
					ID: 45, Name: "acc-legacy", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true, Priority: 2,
					Credentials: map[string]any{
						"api_key": "k45",
						"model_mapping": map[string]any{
							"seedance-2.6":       "sdj-2.6",
							"seedance-2.6-flash": "sdj-2.6-flash",
						},
					},
				},
			},
		},
	}

	groups := []Group{
		{
			ID: 401, Name: "plaza-res-union", Platform: PlatformAsyncVideo, RateMultiplier: 1.0,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*AsyncVideoPricing{
					"seedance-2.6": {
						ResolutionPrices: map[string]VideoResolutionPricing{
							"720p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.30)},
							"1080p": {WithoutVideoInputPricePerSec: AsyncPricePtr(0.60)},
							"4k":    {WithoutVideoInputPricePerSec: AsyncPricePtr(1.95)},
						},
					},
					"seedance-2.5": {
						ResolutionPrices: map[string]VideoResolutionPricing{
							"1080p": {WithoutVideoInputPricePerSec: AsyncPricePtr(0.75)},
						},
					},
					"seedance-2.6-flash": {
						ResolutionPrices: map[string]VideoResolutionPricing{
							"480p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.05)},
							"720p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.10)},
							"1080p": {WithoutVideoInputPricePerSec: AsyncPricePtr(0.20)},
						},
					},
				},
			},
		},
		{
			ID: 402, Name: "plaza-res-legacy", Platform: PlatformAsyncVideo, RateMultiplier: 1.2,
			AsyncPricingConfig: &AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*AsyncVideoPricing{
					"seedance-2.6": {
						ResolutionPrices: map[string]VideoResolutionPricing{
							"720p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.30)},
							"1080p": {WithoutVideoInputPricePerSec: AsyncPricePtr(0.60)},
							"4k":    {WithoutVideoInputPricePerSec: AsyncPricePtr(1.95)},
						},
					},
					"seedance-2.6-flash": {
						ResolutionPrices: map[string]VideoResolutionPricing{
							"480p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.05)},
							"720p":  {WithoutVideoInputPricePerSec: AsyncPricePtr(0.10)},
							"1080p": {WithoutVideoInputPricePerSec: AsyncPricePtr(0.20)},
						},
					},
				},
			},
		},
	}

	svc := NewModelPlazaService(
		&mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) { return nil, nil }},
		&stubGroupRepoForAvailable{activeGroups: groups},
		accRepo,
		nil, nil, nil,
	)

	out, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, out, 2)

	byGroup := map[string]PlazaGroup{}
	for _, g := range out {
		byGroup[g.Name] = g
	}

	unionModels := plazaModelsByName(byGroup["plaza-res-union"].Models)
	s26 := unionModels["seedance-2.6"]
	require.Equal(t, []string{"720p", "4k"}, s26.Resolutions)
	require.NotNil(t, s26.PricingConfigured)
	require.True(t, *s26.PricingConfigured)
	require.Contains(t, s26.AsyncPricing.Video.ResolutionPrices, "720p")
	require.Contains(t, s26.AsyncPricing.Video.ResolutionPrices, "4k")
	require.NotContains(t, s26.AsyncPricing.Video.ResolutionPrices, "1080p")

	s25 := unionModels["seedance-2.5"]
	require.Equal(t, []string{"720p"}, s25.Resolutions)
	require.Empty(t, s25.AsyncPricing.Video.ResolutionPrices)
	require.NotNil(t, s25.PricingConfigured)
	require.False(t, *s25.PricingConfigured, "disabled 1080p price stripped -> enabled 720p is unpriced")

	s26f := unionModels["seedance-2.6-flash"]
	require.Equal(t, []string{"720p", "1080p"}, s26f.Resolutions)
	require.NotContains(t, s26f.AsyncPricing.Video.ResolutionPrices, "480p")
	require.Contains(t, s26f.AsyncPricing.Video.ResolutionPrices, "720p")
	require.Contains(t, s26f.AsyncPricing.Video.ResolutionPrices, "1080p")

	legacyModels := plazaModelsByName(byGroup["plaza-res-legacy"].Models)
	s26Legacy := legacyModels["seedance-2.6"]
	require.Equal(t, []string{"720p", "1080p", "4k"}, s26Legacy.Resolutions)
	require.Contains(t, s26Legacy.AsyncPricing.Video.ResolutionPrices, "720p")
	require.Contains(t, s26Legacy.AsyncPricing.Video.ResolutionPrices, "1080p")
	require.Contains(t, s26Legacy.AsyncPricing.Video.ResolutionPrices, "4k")

	s26fLegacy := legacyModels["seedance-2.6-flash"]
	require.Equal(t, []string{"480p", "720p", "1080p"}, s26fLegacy.Resolutions)
	require.Contains(t, s26fLegacy.AsyncPricing.Video.ResolutionPrices, "480p")
	require.Contains(t, s26fLegacy.AsyncPricing.Video.ResolutionPrices, "720p")
	require.Contains(t, s26fLegacy.AsyncPricing.Video.ResolutionPrices, "1080p")
}

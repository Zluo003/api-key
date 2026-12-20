package service

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/typesafe"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

// PlazaOfficialPricing 模型广场展示用的官方参考价（USD per token），与计费同源：
// LiteLLM → 内置兜底价卡 → 模型策略。字段为 nil 表示该项缺失（0 视为未配置）。
type PlazaOfficialPricing struct {
	InputPrice         *float64
	OutputPrice        *float64
	CacheWritePrice    *float64 // 5m 缓存写入（= LiteLLM cache_creation）
	CacheWrite1hPrice  *float64 // 1h 缓存写入，仅计费会区分 5m/1h 时给出
	CacheWrite12hPrice *float64 // OpenAI 12h cache-write price
	CacheReadPrice     *float64
	// Intervals 官方长上下文阶梯（多档时给出），不受分组开关影响。
	Intervals []PricingInterval
}

// PlazaAsyncPricing 模型广场异步多模态模型的分组原始基准定价（未乘分组/用户倍率）。
type PlazaAsyncPricing struct {
	Video *AsyncVideoPricing
	Audio *AsyncAudioPricing
	Image *AsyncImagePricing
}

// PlazaModel 模型广场中单个模型条目：按实收口径合成的展示定价 + 官方参考价。
type PlazaModel struct {
	Name            string
	Platform        string
	Pricing         *ChannelModelPricing
	OfficialPricing *PlazaOfficialPricing
	// LongContextBasis 多档时的计价基准（整单 / 仅超出部分），单档为空。
	LongContextBasis ContextPricingBasis
	// TimePricing 计费会生效的分时倍率时段；无分时为 nil。
	TimePricing *TimePricingSchedule
	// 以下为异步多模态模型扩展字段（非异步模型保持零值）。
	MediaType         string
	BillingMode       string
	Resolutions       []string
	DurationRange     string
	HasDoc            bool
	PricingConfigured *bool
	AsyncPricing      *PlazaAsyncPricing
}

// PlazaGroup 模型广场中以分组为顶层的条目。
//
// 与 AvailableGroupRef 相比多了 Description 与 Models；Models 来自该分组关联渠道的
// 支持模型（普通分组按分组平台隔离，Composite 分组展开关联渠道已配置的
// 具体平台），与「可用渠道」页口径一致。
type PlazaGroup struct {
	ID                 int64
	Name               string
	Description        string
	I18n               GroupI18n
	Platform           string
	SubscriptionType   string
	RateMultiplier     float64
	PeakRateEnabled    bool
	PeakStart          string
	PeakEnd            string
	PeakRateMultiplier float64
	IsExclusive        bool
	// 图片按次实付倍率：ImageRateIndependent 为 true 时，图片计费模型的实付
	// = 档位价 × ImageRateMultiplier，不乘分组/用户专属倍率（与计费口径一致）。
	ImageRateIndependent bool
	ImageRateMultiplier  float64
	// 视频独立倍率与图片独立倍率分别配置，开启时覆盖分组/用户专属倍率。
	VideoRateIndependent bool
	VideoRateMultiplier  float64
	// LongContextPricingEnabled 分组是否按上下文长度应用阶梯价；关闭时模型展示的是最低档。
	LongContextPricingEnabled bool
	Models                    []PlazaModel
}

// ModelPlazaService 聚合模型广场数据。
//
// 普通（非异步）分组同时聚合 Active 渠道配置与该分组下活跃且可调度账号实际启用的
// LLM 及同步图片模型（支持渠道定价优先、分组模型价/图片档位价及全局定价目录回落）；
// token 模型的展示单价与阶梯由 BillingService 的阶梯表查询给出（与扣费走同一条解析链
// 与计费函数），同步图片模型按分组图片价 > 渠道价 > 默认图片价口径合成。
// 异步多模态平台（async_video / async_audio / async_image）模型枚举来自该分组下活跃且
// 可调度的账号配置，定价来自 ResolveEffectiveAsync*Pricing 的分组原始基准单价（未乘倍率）。
type ModelPlazaService struct {
	channelRepo            ChannelRepository
	groupRepo              GroupRepository
	accountRepo            AccountRepository
	pricingService         *PricingService
	billingService         *BillingService
	resolver               *ModelPricingResolver
	compositeRouteResolver *CompositeRouteResolver
}

// NewModelPlazaService 创建模型广场服务。
func NewModelPlazaService(
	channelRepo ChannelRepository,
	groupRepo GroupRepository,
	accountRepo AccountRepository,
	pricingService *PricingService,
	billingService *BillingService,
	resolver *ModelPricingResolver,
) *ModelPlazaService {
	return &ModelPlazaService{
		channelRepo:    channelRepo,
		groupRepo:      groupRepo,
		accountRepo:    accountRepo,
		pricingService: pricingService,
		billingService: billingService,
		resolver:       resolver,
	}
}

// SetCompositeRouteResolver 注入组合路由解析器，用于自动发现组合分组中显式配置的精确路由模型。
func (s *ModelPlazaService) SetCompositeRouteResolver(resolver *CompositeRouteResolver) {
	if s != nil {
		s.compositeRouteResolver = resolver
	}
}

// ListGroups 返回模型广场数据：每个活跃分组附带其可用模型与定价。
//
// 模型枚举口径与 ListAvailable 一致（Active 渠道、SupportedModels ∪ 全局定价回落、
// 平台隔离），仅把顶层从渠道换成分组：
//   - 渠道按 lower(name) 排序后遍历，保证同名模型去重结果确定；
//   - 同分组同名模型「先见者胜」，仅当已存条目无定价而新条目有定价时升级替换；
//   - token 模型的单价与阶梯按实收口径合成（见 ResolveContextPricingSchedule），
//     图片计费模型的档位价按实收口径合成（见 plazaImageDisplayPricing）；
//   - 每个模型附带官方参考价（查不到为 nil）；
//   - 只返回 Models 非空的分组；分组按 RateMultiplier 升序（同倍率按名称），
//     组内模型按名称排序。
//
// 可见性过滤（专属分组）不在此层做，由 handler 按登录态裁剪。
func (s *ModelPlazaService) ListGroups(ctx context.Context) ([]PlazaGroup, error) {
	channels, err := s.channelRepo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active groups: %w", err)
	}

	sort.SliceStable(channels, func(i, j int) bool {
		return strings.ToLower(channels[i].Name) < strings.ToLower(channels[j].Name)
	})

	byGroup := make(map[int64]*PlazaGroup, len(groups))
	groupEnt := make(map[int64]*Group, len(groups))
	order := make([]int64, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		byGroup[g.ID] = &PlazaGroup{
			ID:                        g.ID,
			Name:                      g.Name,
			Description:               g.Description,
			I18n:                      g.I18n,
			Platform:                  g.Platform,
			SubscriptionType:          g.SubscriptionType,
			RateMultiplier:            g.RateMultiplier,
			PeakRateEnabled:           g.PeakRateEnabled,
			PeakStart:                 g.PeakStart,
			PeakEnd:                   g.PeakEnd,
			PeakRateMultiplier:        g.PeakRateMultiplier,
			IsExclusive:               g.IsExclusive,
			ImageRateIndependent:      g.ImageRateIndependent,
			ImageRateMultiplier:       g.ImageRateMultiplier,
			VideoRateIndependent:      g.VideoRateIndependent,
			VideoRateMultiplier:       g.VideoRateMultiplier,
			LongContextPricingEnabled: g.LongContextPricingEnabled,
		}
		groupEnt[g.ID] = g
		order = append(order, g.ID)
	}

	type modelKey struct {
		platform string
		name     string
	}
	// modelIdx[groupID][platform+modelName] = index into byGroup[groupID].Models
	modelIdx := make(map[int64]map[modelKey]int, len(groups))
	for i := range channels {
		ch := &channels[i]
		if ch.Status != StatusActive {
			continue
		}
		ch.normalizeBillingModelSource()
		supported := ch.SupportedModels()
		fillGlobalPricingFallback(s.pricingService, supported)

		for _, gid := range ch.GroupIDs {
			pg, ok := byGroup[gid]
			if !ok {
				continue
			}
			if IsAsyncPlatform(pg.Platform) {
				continue
			}
			g := groupEnt[gid]
			idx := modelIdx[gid]
			if idx == nil {
				idx = make(map[modelKey]int, len(supported))
				modelIdx[gid] = idx
			}
			for j := range supported {
				m := supported[j]
				if pg.Platform == PlatformComposite {
					if !isConcreteRequestPlatform(m.Platform) {
						continue
					}
				} else if m.Platform != pg.Platform {
					continue
				}
				if g != nil && g.ModelAllowlistEnabled() && !g.ModelAllowlist.Allows(m.Name) {
					continue
				}
				key := modelKey{platform: m.Platform, name: m.Name}
				if at, seen := idx[key]; seen {
					// 先见者胜；仅当已存条目无定价而新条目有定价时升级。
					if pg.Models[at].Pricing == nil && m.Pricing != nil {
						pg.Models[at].Pricing = m.Pricing
					}
					continue
				}
				idx[key] = len(pg.Models)
				pg.Models = append(pg.Models, PlazaModel{
					Name:     m.Name,
					Platform: m.Platform,
					Pricing:  m.Pricing,
				})
			}
		}
	}

	officialMemo := make(map[string]*PlazaOfficialPricing)
	out := make([]PlazaGroup, 0, len(order))
	for _, gid := range order {
		pg := byGroup[gid]
		g := groupEnt[gid]
		if g != nil && IsAsyncPlatform(g.Platform) {
			asyncModels, asyncErr := s.collectAsyncGroupModels(ctx, g)
			if asyncErr != nil {
				return nil, asyncErr
			}
			pg.Models = asyncModels
			if len(pg.Models) == 0 {
				continue
			}
			out = append(out, *pg)
			continue
		}
		// 自动从该分组绑定的活跃可调度账号发现启用的 LLM 与同步图片模型，与渠道模型去重合并
		// （同名同平台时渠道条目优先保留渠道定价）。
		channelOwned := make(map[modelKey]bool, len(pg.Models))
		for _, cm := range pg.Models {
			channelOwned[modelKey{platform: cm.Platform, name: cm.Name}] = true
		}
		if g != nil {
			discovered, discErr := s.collectNonAsyncGroupAccountModels(ctx, g)
			if discErr != nil {
				return nil, discErr
			}
			idx := modelIdx[gid]
			if idx == nil && len(discovered) > 0 {
				idx = make(map[modelKey]int, len(discovered))
				modelIdx[gid] = idx
			}
			for _, dm := range discovered {
				key := modelKey{platform: dm.Platform, name: dm.Name}
				if _, seen := idx[key]; seen {
					continue
				}
				idx[key] = len(pg.Models)
				pg.Models = append(pg.Models, PlazaModel{
					Name:     dm.Name,
					Platform: dm.Platform,
					Pricing:  s.initialDiscoveredModelPricing(dm.Name),
				})
			}
		}
		if len(pg.Models) == 0 {
			continue
		}
		sort.SliceStable(pg.Models, func(i, j int) bool {
			if pg.Models[i].Name != pg.Models[j].Name {
				return pg.Models[i].Name < pg.Models[j].Name
			}
			return pg.Models[i].Platform < pg.Models[j].Platform
		})
		for j := range pg.Models {
			key := modelKey{platform: pg.Models[j].Platform, name: pg.Models[j].Name}
			s.fillDisplayPricingWithOrigin(ctx, &pg.Models[j], g, channelOwned[key])
			pg.Models[j].OfficialPricing = s.lookupOfficialPricing(ctx, pg.Models[j].Name, officialMemo)
		}
		out = append(out, *pg)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].RateMultiplier != out[j].RateMultiplier {
			return out[i].RateMultiplier < out[j].RateMultiplier
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// fillDisplayPricingWithOrigin 把模型的展示定价换成实收口径：
// token 模型取计费阶梯表（单价与档位均由真实计费函数得出），
// 图片/按次/视频模型（或阶梯表不可用时）沿用渠道定价、同步图片默认价或分组图片档位价。
func (s *ModelPlazaService) fillDisplayPricingWithOrigin(ctx context.Context, m *PlazaModel, g *Group, fromChannel bool) {
	if groupPricing := matchGroupModelPricing(g, m.Name); groupPricing != nil {
		m.Pricing = groupPricing
		// 分组模型级固定价就是实收价，不能再被分组图片兜底档位覆盖。
		// 否则模型广场会显示 image_price_1k/2k/4k，而实际按 model_pricing 扣费。
		if groupPricing.BillingMode == BillingModeImage || groupPricing.BillingMode == BillingModePerRequest || groupPricing.BillingMode == BillingModeVideo {
			return
		}
	}
	if !fromChannel && isPlazaSyncImageModel(m.Name) {
		m.Pricing = s.plazaAutoDiscoveredImagePricing(m.Name, g)
		return
	}
	if !fromChannel && isGrokVideoGenerationModel(m.Name) {
		if vp := s.plazaAutoDiscoveredVideoPricing(m.Name, g); vp != nil {
			m.Pricing = vp
			return
		}
	}
	if s.billingService != nil && s.resolver != nil {
		sched, err := s.billingService.ResolveContextPricingSchedule(ctx, s.resolver, ContextPricingScheduleInput{
			Model:    m.Name,
			Group:    g,
			Platform: m.Platform,
		})
		if err == nil && sched != nil && len(sched.Tiers) > 0 {
			m.Pricing = plazaPricingFromSchedule(m.Pricing, sched)
			if len(sched.Tiers) > 1 {
				m.LongContextBasis = sched.Basis
			}
			m.TimePricing = sched.TimePricing
			return
		}
	}
	m.Pricing = plazaImageDisplayPricing(m.Pricing, g)
}

// plazaPricingFromSchedule 把阶梯表压成展示用的 ChannelModelPricing：
// 平价取首档单价，多档时 Intervals 逐档给出绝对单价；图片/按次字段沿用原始定价。
func plazaPricingFromSchedule(raw *ChannelModelPricing, sched *ContextPricingSchedule) *ChannelModelPricing {
	out := &ChannelModelPricing{BillingMode: BillingModeToken}
	if raw != nil {
		out.ImageInputPrice = raw.ImageInputPrice
		out.ImageOutputPrice = raw.ImageOutputPrice
		out.PerRequestPrice = raw.PerRequestPrice
		out.ReasoningEffortMultipliers = reasoningEffortMultipliersFromPricing(raw)
	}
	first := sched.Tiers[0]
	out.InputPrice = first.Input
	out.OutputPrice = first.Output
	out.CacheWritePrice = first.CacheWrite
	out.CacheWrite1hPrice = first.CacheWrite1h
	out.CacheWrite12hPrice = first.CacheWrite12h
	out.CacheReadPrice = first.CacheRead
	if len(sched.Tiers) > 1 {
		out.Intervals = plazaIntervalsFromTiers(sched.Tiers)
	}
	return out
}

func plazaIntervalsFromTiers(tiers []ContextPricingTier) []PricingInterval {
	intervals := make([]PricingInterval, 0, len(tiers))
	for i, t := range tiers {
		intervals = append(intervals, PricingInterval{
			MinTokens:          t.MinTokens,
			MaxTokens:          t.MaxTokens,
			TierLabel:          t.Label,
			InputPrice:         t.Input,
			OutputPrice:        t.Output,
			CacheWritePrice:    t.CacheWrite,
			CacheWrite1hPrice:  t.CacheWrite1h,
			CacheWrite12hPrice: t.CacheWrite12h,
			CacheReadPrice:     t.CacheRead,
			SortOrder:          i,
		})
	}
	return intervals
}

// plazaImageDisplayPricing 为图片计费模型合成展示定价，使档位价与实收口径一致：
// 每档（1K/2K/4K）单价 = 分组图片价 > 渠道同档位价 > 渠道默认按次价，无价的档不展示。
// 分组未配任何图片价、或定价非图片模式时原样返回。返回克隆，不修改入参
// （渠道定价指针指向缓存共享数据）。
func plazaImageDisplayPricing(p *ChannelModelPricing, g *Group) *ChannelModelPricing {
	if p == nil || g == nil || p.BillingMode != BillingModeImage {
		return p
	}
	if g.ImagePrice1K == nil && g.ImagePrice2K == nil && g.ImagePrice4K == nil {
		return p
	}
	channelTierPrice := func(label string) *float64 {
		for i := range p.Intervals {
			if p.Intervals[i].TierLabel == label && p.Intervals[i].PerRequestPrice != nil {
				return p.Intervals[i].PerRequestPrice
			}
		}
		return p.PerRequestPrice
	}
	tiers := []struct {
		label      string
		groupPrice *float64
	}{
		{"1K", g.ImagePrice1K},
		{"2K", g.ImagePrice2K},
		{"4K", g.ImagePrice4K},
	}
	clone := *p
	clone.Intervals = make([]PricingInterval, 0, len(tiers))
	for i, t := range tiers {
		price := t.groupPrice
		if price == nil {
			price = channelTierPrice(t.label)
		}
		if price == nil {
			continue
		}
		v := *price
		clone.Intervals = append(clone.Intervals, PricingInterval{
			TierLabel:       t.label,
			PerRequestPrice: &v,
			SortOrder:       i,
		})
	}
	return &clone
}

// lookupOfficialPricing 查询模型的官方参考价（与计费同源：LiteLLM → 内置兜底 → 模型策略），
// 带 memo 避免同名模型重复解析。官方阶梯按无分组、无渠道的口径查阶梯表。
// billingService 为 nil（测试场景）或查不到时返回 nil。
func (s *ModelPlazaService) lookupOfficialPricing(ctx context.Context, modelName string, memo map[string]*PlazaOfficialPricing) *PlazaOfficialPricing {
	if s.billingService == nil {
		return nil
	}
	if cached, ok := memo[modelName]; ok {
		return cached
	}
	var result *PlazaOfficialPricing
	if mp, err := s.billingService.GetModelPricing(modelName); err == nil && mp != nil {
		result = &PlazaOfficialPricing{
			InputPrice:      nonZeroPtr(mp.InputPricePerToken),
			OutputPrice:     nonZeroPtr(mp.OutputPricePerToken),
			CacheWritePrice: nonZeroPtr(mp.CacheCreationPricePerToken),
			CacheReadPrice:  nonZeroPtr(mp.CacheReadPricePerToken),
		}
		// 计费只在支持 5m/1h 分档时使用 1h 价，其余情况 1h 价对用户无意义。
		if mp.SupportsCacheBreakdown {
			result.CacheWrite1hPrice = nonZeroPtr(mp.CacheCreation1hPrice)
		}
		result.CacheWrite12hPrice = mp.CacheCreation12hPricePerToken
		if s.resolver != nil {
			sched, schedErr := s.billingService.ResolveContextPricingSchedule(ctx, s.resolver, ContextPricingScheduleInput{Model: modelName})
			if schedErr == nil && sched != nil && len(sched.Tiers) > 1 {
				result.Intervals = plazaIntervalsFromTiers(sched.Tiers)
			}
		}
		if result.InputPrice == nil && result.OutputPrice == nil && result.CacheWritePrice == nil &&
			result.CacheWrite1hPrice == nil && result.CacheWrite12hPrice == nil && result.CacheReadPrice == nil && len(result.Intervals) == 0 {
			result = nil
		}
	}
	memo[modelName] = result
	return result
}

// collectAsyncGroupModels 采集异步多模态分组下所有活跃且可调度账号支持的规范化模型，
// 按 group.ModelAllowlist 过滤并填充模型规格与分组原始基准定价（未乘倍率）。
// 注意：活跃可调度账号仅用于服务端判断模型是否启用，严禁向前端/下游暴露账号数量或账号配置。
func (s *ModelPlazaService) collectAsyncGroupModels(ctx context.Context, g *Group) ([]PlazaModel, error) {
	if s.accountRepo == nil || g == nil || !IsAsyncPlatform(g.Platform) {
		return nil, nil
	}

	gid := g.ID
	accounts, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, &gid, []string{g.Platform}, true)
	if err != nil {
		return nil, fmt.Errorf("list async group %d accounts: %w", g.ID, err)
	}

	activeAccounts := make([]Account, 0, len(accounts))
	for _, acc := range accounts {
		if acc.Platform != g.Platform || acc.Status != StatusActive || !acc.Schedulable {
			continue
		}
		activeAccounts = append(activeAccounts, acc)
	}
	if len(activeAccounts) == 0 {
		return nil, nil
	}

	// 按优先级与 ID 确定性排序，确保 legacy 回落稳定。
	sort.Slice(activeAccounts, func(i, j int) bool {
		if activeAccounts[i].Priority != activeAccounts[j].Priority {
			return activeAccounts[i].Priority < activeAccounts[j].Priority
		}
		return activeAccounts[i].ID < activeAccounts[j].ID
	})

	defaultModels := DefaultAsyncModelIDs(g.Platform)
	enabledModels := make(map[string]struct{})
	modelAccounts := make(map[string][]*Account)
	legacyPricingAcc := make(map[string]*Account)

	for i := range activeAccounts {
		acc := &activeAccounts[i]
		accModels := extractAsyncAccountModels(acc, g.Platform, defaultModels)
		for modelName := range accModels {
			enabledModels[modelName] = struct{}{}
			if g.Platform == PlatformAsyncVideo {
				modelAccounts[modelName] = append(modelAccounts[modelName], acc)
			}
			if _, exists := legacyPricingAcc[modelName]; !exists && accountHasLegacyAsyncPricing(acc, g.Platform) {
				legacyPricingAcc[modelName] = acc
			}
		}
	}

	modelNames := make([]string, 0, len(enabledModels))
	for modelName := range enabledModels {
		if g.ModelAllowlistEnabled() && !g.ModelAllowlist.Allows(modelName) {
			continue
		}
		modelNames = append(modelNames, modelName)
	}
	if len(modelNames) == 0 {
		return nil, nil
	}
	SortAsyncModelIDs(modelNames)

	mediaType := AsyncMediaTypeForPlatform(g.Platform)
	useLegacyFallback := g.AsyncPricingConfig == nil || g.AsyncPricingConfig.IsEmpty()
	out := make([]PlazaModel, 0, len(modelNames))

	for _, modelName := range modelNames {
		var fallbackAcc *Account
		if useLegacyFallback {
			fallbackAcc = legacyPricingAcc[modelName]
		}
		spec, hasSpec := LookupAsyncModelSpec(modelName)

		var resolutions []string
		var durationRange string
		if hasSpec {
			if g.Platform == PlatformAsyncVideo && spec.MediaType == AsyncMediaTypeVideo && len(spec.Resolutions) > 0 {
				resolutions = unionAsyncAccountModelResolutions(modelName, modelAccounts[modelName])
			} else if len(spec.Resolutions) > 0 {
				resolutions = append([]string(nil), spec.Resolutions...)
			}
			if mediaType == AsyncMediaTypeVideo && spec.MinDurationSec > 0 && spec.MaxDurationSec > 0 {
				durationRange = fmt.Sprintf("%d~%ds", spec.MinDurationSec, spec.MaxDurationSec)
			}
		}

		var configured bool
		var asyncPricing *PlazaAsyncPricing
		switch g.Platform {
		case PlatformAsyncVideo:
			vp := ResolveEffectiveAsyncVideoPricing(g, fallbackAcc, modelName)
			if hasSpec && len(spec.Resolutions) > 0 && len(vp.ResolutionPrices) > 0 {
				allowedRes := resolutions
				if len(allowedRes) == 0 {
					allowedRes = spec.Resolutions
				}
				filtered := make(map[string]VideoResolutionPricing, len(vp.ResolutionPrices))
				for res, rp := range vp.ResolutionPrices {
					if slices.Contains(allowedRes, res) {
						filtered[res] = rp
					}
				}
				if len(filtered) > 0 {
					vp.ResolutionPrices = filtered
				} else {
					vp.ResolutionPrices = nil
				}
			}
			configured = hasAsyncVideoPricingValues(vp)
			asyncPricing = &PlazaAsyncPricing{Video: vp}

		case PlatformAsyncAudio:
			ap := ResolveEffectiveAsyncAudioPricing(g, fallbackAcc, modelName)
			configured = hasAsyncAudioPricingValues(ap)
			asyncPricing = &PlazaAsyncPricing{Audio: ap}

		case PlatformAsyncImage:
			ip := ResolveEffectiveAsyncImagePricing(g, fallbackAcc, modelName)
			if IsFlatPerImageAsyncModel(modelName) {
				configured = ip != nil && ip.DefaultPrice != nil
			} else {
				configured = hasAsyncImagePricingValues(ip)
			}
			asyncPricing = &PlazaAsyncPricing{Image: ip}
		}

		configuredCopy := configured
		out = append(out, PlazaModel{
			Name:              modelName,
			Platform:          g.Platform,
			MediaType:         mediaType,
			BillingMode:       g.Platform,
			Resolutions:       resolutions,
			DurationRange:     durationRange,
			HasDoc:            hasSpec,
			PricingConfigured: &configuredCopy,
			AsyncPricing:      asyncPricing,
		})
	}
	return out, nil
}

func extractAsyncAccountModels(acc *Account, platform string, defaultModels []string) map[string]struct{} {
	models := make(map[string]struct{})
	accountDefaults := DefaultAsyncModelIDsForAdapter(platform, acc.GetAsyncUpstreamAdapter())
	if len(accountDefaults) == 0 {
		accountDefaults = defaultModels
	}
	mapping := acc.GetModelMapping()
	if len(mapping) == 0 {
		for _, m := range accountDefaults {
			models[m] = struct{}{}
		}
		return models
	}

	for rawKey, target := range mapping {
		trimmedKey := strings.TrimSpace(rawKey)
		if trimmedKey == "" {
			continue
		}
		if strings.Contains(trimmedKey, "*") {
			for _, defModel := range accountDefaults {
				if asyncMappingSupportsModel(map[string]string{trimmedKey: target}, defModel) {
					models[defModel] = struct{}{}
				}
			}
			continue
		}
		canon := CanonicalizeAsyncModelName(trimmedKey)
		if canon == "" {
			continue
		}
		if spec, ok := LookupAsyncModelSpec(canon); ok && spec.Platform != platform {
			continue
		}
		models[canon] = struct{}{}
	}
	return models
}

func accountHasLegacyAsyncPricing(acc *Account, platform string) bool {
	if acc == nil {
		return false
	}
	cfg, err := GetAsyncAccountConfig(acc)
	if err != nil || cfg == nil {
		return false
	}
	switch platform {
	case PlatformAsyncVideo:
		return hasAsyncVideoPricingValues(cfg.VideoPricing)
	case PlatformAsyncAudio:
		return hasAsyncAudioPricingValues(cfg.AudioPricing)
	case PlatformAsyncImage:
		return hasAsyncImagePricingValues(cfg.ImagePricing)
	default:
		return false
	}
}

type discoveredPlazaModel struct {
	Name     string
	Platform string
}

// collectNonAsyncGroupAccountModels 从非异步分组绑定的活跃且可调度账号中自动发现启用的
// LLM 与同步图片模型（结合账号 model_mapping、平台模型目录、group.AllowImageGeneration、
// group.ModelAllowlist 以及 composite 分组显式路由）。
// 注意：账号列表仅用于服务端确定启用模型集合，绝不向前端/下游暴露账号数量或账号配置。
func (s *ModelPlazaService) collectNonAsyncGroupAccountModels(ctx context.Context, g *Group) ([]discoveredPlazaModel, error) {
	if s.accountRepo == nil || g == nil || IsAsyncPlatform(g.Platform) {
		return nil, nil
	}

	queryPlatforms := plazaAccountQueryPlatforms(g.Platform)
	if len(queryPlatforms) == 0 {
		return nil, nil
	}

	gid := g.ID
	accounts, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, &gid, queryPlatforms, true)
	if err != nil {
		return nil, fmt.Errorf("list group %d accounts: %w", g.ID, err)
	}

	activeAccounts := make([]Account, 0, len(accounts))
	for _, acc := range accounts {
		if acc.Status != StatusActive || !acc.Schedulable {
			continue
		}
		if g.Platform == PlatformComposite {
			if !isConcreteRequestPlatform(acc.Platform) || IsAsyncPlatform(acc.Platform) {
				continue
			}
		} else if acc.Platform != g.Platform && !mixedListingAccountAllowed(g.Platform, &acc) {
			continue
		}
		activeAccounts = append(activeAccounts, acc)
	}
	if len(activeAccounts) == 0 {
		return nil, nil
	}

	out := make([]discoveredPlazaModel, 0)
	seen := make(map[discoveredPlazaModel]struct{})
	appendModel := func(platform, name string) {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(name, "*") {
			return
		}
		if isPlazaSyncImageModel(name) && !GroupAllowsImageGeneration(g) {
			return
		}
		if g.ModelAllowlistEnabled() && !g.ModelAllowlist.Allows(name) {
			return
		}
		dm := discoveredPlazaModel{Name: name, Platform: platform}
		if _, dup := seen[dm]; dup {
			return
		}
		seen[dm] = struct{}{}
		out = append(out, dm)
	}

	if g.Platform == PlatformComposite {
		byPlatform := make(map[string][]Account)
		for _, acc := range activeAccounts {
			byPlatform[acc.Platform] = append(byPlatform[acc.Platform], acc)
		}
		for _, platform := range domain.CompositePrecedencePlatformIDs() {
			if IsAsyncPlatform(platform) {
				continue
			}
			platAccounts := byPlatform[platform]
			if len(platAccounts) == 0 {
				continue
			}
			for _, model := range s.extractNonAsyncPlatformModels(g, platform, platAccounts) {
				appendModel(platform, model)
			}
		}
		// 补充组合分组中显式配置的精确路由公开模型（目标平台须具备活跃可调度账号）。
		if s.compositeRouteResolver != nil {
			if routes, routeErr := s.compositeRouteResolver.ListEnabledExactRoutes(ctx, g.ID); routeErr == nil {
				for _, route := range routes {
					targetPlatform := strings.TrimSpace(route.TargetPlatform)
					if !isConcreteRequestPlatform(targetPlatform) || IsAsyncPlatform(targetPlatform) {
						continue
					}
					if len(byPlatform[targetPlatform]) == 0 {
						continue
					}
					appendModel(targetPlatform, route.PublicModel)
				}
			}
		}
		return out, nil
	}

	for _, model := range s.extractNonAsyncPlatformModels(g, g.Platform, activeAccounts) {
		appendModel(g.Platform, model)
	}
	return out, nil
}

func plazaAccountQueryPlatforms(groupPlatform string) []string {
	switch groupPlatform {
	case PlatformComposite:
		all := domain.CompositePrecedencePlatformIDs()
		out := make([]string, 0, len(all))
		for _, p := range all {
			if !IsAsyncPlatform(p) {
				out = append(out, p)
			}
		}
		return out
	case PlatformGemini:
		return []string{PlatformGemini, PlatformAntigravity}
	default:
		if strings.TrimSpace(groupPlatform) == "" {
			return nil
		}
		return []string{groupPlatform}
	}
}

func (s *ModelPlazaService) extractNonAsyncPlatformModels(g *Group, targetPlatform string, accounts []Account) []string {
	modelSet := make(map[string]struct{})
	hasUnmapped := false
	hasUnmappedOpenAIAPIKey := false
	defaults := s.plazaDefaultModelsForPlatform(g, targetPlatform)

	for i := range accounts {
		acc := &accounts[i]
		// 与 GatewayService.GetAvailableModels 保持一致：OpenAI 无过滤透传账号视同未映射账号，
		// 走平台默认目录而非被历史 stale mapping 收窄。
		if targetPlatform == PlatformOpenAI && acc.IsOpenAIPassthroughEnabled() && !acc.IsOpenAIPassthroughModelFilterEnabled() {
			hasUnmapped = true
			if acc.Type == AccountTypeAPIKey {
				hasUnmappedOpenAIAPIKey = true
			}
			continue
		}

		mapping := acc.GetModelMapping()
		if len(mapping) > 0 {
			for rawKey := range mapping {
				model := strings.TrimSpace(rawKey)
				if model == "" {
					continue
				}
				if acc.Platform != targetPlatform && !mixedListingModelAllowed(targetPlatform, model) {
					continue
				}
				if strings.Contains(model, "*") {
					wildcardCandidates := defaults
					if targetPlatform == PlatformOpenAI {
						wildcardCandidates = append(append([]string(nil), defaults...), "dall-e-3")
					}
					for _, candidate := range wildcardCandidates {
						if acc.Platform != targetPlatform && !mixedListingModelAllowed(targetPlatform, candidate) {
							continue
						}
						if matchModelWildcardPattern(model, candidate) {
							modelSet[candidate] = struct{}{}
						}
					}
					continue
				}
				modelSet[model] = struct{}{}
			}
			// OpenAI OAuth 账号在开启生图开关时同样补充本地支持的 GPT 图片模型。
			if targetPlatform == PlatformOpenAI && GroupAllowsImageGeneration(g) && acc.IsOpenAIOAuthLike() {
				for _, imgModel := range openAIOAuthSupplementImageModels(acc, modelSet) {
					modelSet[imgModel.ID] = struct{}{}
				}
			}
			continue
		}

		if acc.IsOllamaCloud() {
			for _, model := range ollamaCloudOutboundModelNames(acc) {
				modelSet[model] = struct{}{}
			}
			continue
		}
		hasUnmapped = true
		if targetPlatform == PlatformOpenAI && acc.Type == AccountTypeAPIKey {
			hasUnmappedOpenAIAPIKey = true
		}
	}

	if hasUnmapped {
		for _, defID := range defaults {
			modelSet[defID] = struct{}{}
		}
		if hasUnmappedOpenAIAPIKey && GroupAllowsImageGeneration(g) {
			modelSet["dall-e-3"] = struct{}{}
		}
	}

	models := make([]string, 0, len(modelSet))
	for m := range modelSet {
		models = append(models, m)
	}
	if targetPlatform == PlatformOpenAI {
		models = filterRetiredOpenAIModelIDs(accounts, models)
	}
	sort.Strings(models)
	return models
}

func (s *ModelPlazaService) plazaDefaultModelsForPlatform(g *Group, platform string) []string {
	switch platform {
	case PlatformAnthropic:
		return claude.DefaultModelIDs()
	case PlatformOpenAI:
		return openai.DefaultModelIDs()
	case PlatformGemini:
		ids := make([]string, 0, len(geminicli.DefaultModels)+1)
		seen := make(map[string]struct{}, len(geminicli.DefaultModels)+1)
		for _, m := range geminicli.DefaultModels {
			ids = append(ids, m.ID)
			seen[m.ID] = struct{}{}
		}
		if _, ok := seen["gemini-2.5-flash-image"]; !ok {
			ids = append(ids, "gemini-2.5-flash-image")
		}
		return ids
	case PlatformAntigravity:
		models := antigravity.DefaultModels()
		ids := make([]string, 0, len(models))
		for _, m := range models {
			ids = append(ids, m.ID)
		}
		return ids
	case PlatformGrok:
		return xai.DefaultModelIDs()
	case PlatformOpenCodeGo:
		return DefaultOpenCodeGoModelIDs()
	case PlatformTypeSafe:
		return []string{typesafe.JevLatestModel}
	case PlatformOllamaCloud:
		return DefaultOllamaCloudModelIDs()
	default:
		// CN / 多协议 API Key 供应商：若全局定价目录存在该供应商模型，或分组 ModelPricing 显式声明了模型，自动纳入。
		seen := make(map[string]struct{})
		ids := make([]string, 0)
		add := func(id string) {
			id = strings.TrimSpace(id)
			if id == "" || strings.Contains(id, "*") || strings.Contains(id, "/") {
				return
			}
			if _, ok := seen[id]; ok {
				return
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
		if s.pricingService != nil {
			if spec, ok := domain.LookupPlatform(platform); ok && spec.LiteLLMProvider != "" {
				for _, name := range s.pricingService.ListModelNamesForPlatform(spec) {
					add(name)
				}
			}
		}
		if g != nil {
			for i := range g.ModelPricing {
				for _, m := range g.ModelPricing[i].Models {
					add(m)
				}
			}
		}
		return ids
	}
}

func matchModelWildcardPattern(pattern, model string) bool {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	model = strings.ToLower(strings.TrimSpace(model))
	if pattern == "" || model == "" {
		return false
	}
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(model, strings.TrimSuffix(pattern, "*"))
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(model, strings.TrimPrefix(pattern, "*"))
	}
	return pattern == model
}

// isPlazaSyncImageModel 判断模型是否为同步图片生成模型（OpenAI / Gemini / Antigravity / Grok）。
func isPlazaSyncImageModel(model string) bool {
	normalized := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(model)), "models/")
	if normalized == "" {
		return false
	}
	return IsGPTImageGenerationModel(normalized) ||
		strings.HasPrefix(normalized, "dall-e-") ||
		isGeminiCompatibleImageModel(normalized) ||
		isGrokImageGenerationModel(normalized)
}

func (s *ModelPlazaService) initialDiscoveredModelPricing(modelName string) *ChannelModelPricing {
	if s.pricingService == nil {
		return nil
	}
	lp := s.pricingService.GetModelPricing(modelName)
	if lp == nil {
		return nil
	}
	return synthesizePricingFromLiteLLM(lp, nil)
}

// plazaAutoDiscoveredImagePricing 为无渠道覆盖的同步图片模型合成与真实计费一致的按张/分档展示价：
// 分组图片价（ImagePrice1K/2K/4K） > 默认图片价（Grok 固定默认价 / LiteLLM output_cost_per_image / 系统默认兜底价）。
func (s *ModelPlazaService) plazaAutoDiscoveredImagePricing(modelName string, g *Group) *ChannelModelPricing {
	out := &ChannelModelPricing{BillingMode: BillingModeImage}
	lower := strings.ToLower(strings.TrimSpace(modelName))

	hasGroupTierPrice := g != nil && (g.ImagePrice1K != nil || g.ImagePrice2K != nil || g.ImagePrice4K != nil)

	// Grok 同步图片模型：支持 1K / 2K 档（组配 4K 时一并展示），1K 与 2K 同价且无 4K 时收敛为单一按张价。
	if isGrokImageGenerationModel(lower) {
		p1k := s.resolveSyncImageTierPrice(modelName, ImageBillingSize1K, g)
		p2k := s.resolveSyncImageTierPrice(modelName, ImageBillingSize2K, g)
		var p4k *float64
		if g != nil && g.ImagePrice4K != nil {
			v := *g.ImagePrice4K
			p4k = &v
		}
		if p4k == nil && p1k == p2k {
			v := p1k
			out.PerRequestPrice = &v
			return out
		}
		v1, v2 := p1k, p2k
		out.Intervals = []PricingInterval{
			{TierLabel: ImageBillingSize1K, PerRequestPrice: &v1, SortOrder: 0},
			{TierLabel: ImageBillingSize2K, PerRequestPrice: &v2, SortOrder: 1},
		}
		if p4k != nil {
			out.Intervals = append(out.Intervals, PricingInterval{
				TierLabel: ImageBillingSize4K, PerRequestPrice: p4k, SortOrder: 2,
			})
		}
		return out
	}

	// DALL-E 系列未配置分组 1K/2K/4K 档位价时按单张价展示。
	if strings.HasPrefix(lower, "dall-e-") && !hasGroupTierPrice {
		v := s.resolveSyncImageTierPrice(modelName, ImageBillingSize1K, g)
		out.PerRequestPrice = &v
		return out
	}

	// OpenAI gpt-image-* 与 Gemini / Antigravity 同步图片模型：展示 1K / 2K / 4K 三档按张单价。
	tiers := []string{ImageBillingSize1K, ImageBillingSize2K, ImageBillingSize4K}
	out.Intervals = make([]PricingInterval, 0, len(tiers))
	for i, label := range tiers {
		v := s.resolveSyncImageTierPrice(modelName, label, g)
		out.Intervals = append(out.Intervals, PricingInterval{
			TierLabel:       label,
			PerRequestPrice: &v,
			SortOrder:       i,
		})
	}
	return out
}

func (s *ModelPlazaService) resolveSyncImageTierPrice(modelName, sizeTier string, g *Group) float64 {
	if g != nil {
		if price := g.GetImagePrice(sizeTier); price != nil {
			return *price
		}
	}
	if s.billingService != nil {
		return s.billingService.getDefaultImagePrice(modelName, sizeTier)
	}
	if price, ok := getDefaultGrokImagineImagePrice(modelName, sizeTier); ok {
		return price
	}
	basePrice := 0.0
	if s.pricingService != nil {
		if lp := s.pricingService.GetModelPricing(modelName); lp != nil && lp.OutputCostPerImage > 0 {
			basePrice = lp.OutputCostPerImage
		}
	}
	if basePrice <= 0 {
		basePrice = defaultImageGenerationPrice
	}
	switch sizeTier {
	case ImageBillingSize2K:
		return basePrice * 1.5
	case ImageBillingSize4K:
		return basePrice * 2
	default:
		return basePrice
	}
}

func (s *ModelPlazaService) plazaAutoDiscoveredVideoPricing(modelName string, g *Group) *ChannelModelPricing {
	resolutions := []string{VideoBillingResolution480P, VideoBillingResolution720P, VideoBillingResolution1080P}
	intervals := make([]PricingInterval, 0, len(resolutions))
	for i, res := range resolutions {
		var price float64
		if g != nil {
			if p := g.GetVideoPriceForModel(modelName, res); p != nil {
				price = *p
			}
		}
		if price <= 0 {
			if p, ok := getDefaultGrokImagineVideoPrice(modelName, res); ok {
				price = p
			}
		}
		if price <= 0 {
			continue
		}
		v := price
		intervals = append(intervals, PricingInterval{
			TierLabel:       res,
			PerRequestPrice: &v,
			SortOrder:       i,
		})
	}
	if len(intervals) == 0 {
		return nil
	}
	return &ChannelModelPricing{
		BillingMode: BillingModeVideo,
		Intervals:   intervals,
	}
}

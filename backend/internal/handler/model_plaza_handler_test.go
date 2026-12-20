//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func plazaGroups() []service.PlazaGroup {
	return []service.PlazaGroup{
		{ID: 1, Name: "public-standard", Platform: "anthropic", SubscriptionType: "standard", RateMultiplier: 1},
		{ID: 2, Name: "exclusive-a", Platform: "anthropic", IsExclusive: true, RateMultiplier: 0.5},
		{ID: 3, Name: "public-subscription", Platform: "openai", SubscriptionType: "subscription", RateMultiplier: 1},
		{ID: 4, Name: "exclusive-b", Platform: "openai", IsExclusive: true, RateMultiplier: 0.8},
	}
}

func TestFilterPlazaVisibleGroups_AnonymousSeesOnlyNonExclusive(t *testing.T) {
	// 匿名(allowedExclusive == nil):仅非专属分组;订阅型公开分组照常可见(橱窗语义)。
	visible := filterPlazaVisibleGroups(plazaGroups(), nil, false)
	require.Len(t, visible, 2)
	ids := []int64{visible[0].ID, visible[1].ID}
	require.ElementsMatch(t, []int64{1, 3}, ids)
}

func TestFilterPlazaVisibleGroups_AuthedSeesGrantedExclusive(t *testing.T) {
	// 登录:非专属 + 授权的专属;未授权的专属仍不可见。
	allowed := map[int64]struct{}{2: {}}
	visible := filterPlazaVisibleGroups(plazaGroups(), allowed, false)
	require.Len(t, visible, 3)
	ids := make([]int64, 0, len(visible))
	for _, g := range visible {
		ids = append(ids, g.ID)
	}
	require.ElementsMatch(t, []int64{1, 2, 3}, ids)
}

func TestFilterPlazaVisibleGroups_AuthedEmptySetSeesNoExclusive(t *testing.T) {
	// 登录但无任何专属授权(空集合,非 nil):与匿名同样只见非专属,
	// 但语义区分要保持——空集合不能被当作 nil 匿名分支。
	visible := filterPlazaVisibleGroups(plazaGroups(), map[int64]struct{}{}, false)
	require.Len(t, visible, 2)
}

func TestFilterPlazaVisibleGroups_RestrictedUserSeesOnlyGrantedPublic(t *testing.T) {
	// 开启公开分组限制后，公开分组也必须落在授权集合内，否则用户会在广场
	// 看到自己实际绑定不了的分组。
	allowed := map[int64]struct{}{1: {}, 2: {}}
	visible := filterPlazaVisibleGroups(plazaGroups(), allowed, true)
	ids := make([]int64, 0, len(visible))
	for _, g := range visible {
		ids = append(ids, g.ID)
	}
	// 3 是未授权的公开分组，受限后不可见；4 是未授权的专属分组，一贯不可见。
	require.ElementsMatch(t, []int64{1, 2}, ids)
}

func TestFilterPlazaVisibleGroups_RestrictionDoesNotAffectAnonymous(t *testing.T) {
	// 匿名没有用户记录，限制标志无从谈起，可见性必须与未受限时一致。
	visible := filterPlazaVisibleGroups(plazaGroups(), nil, true)
	ids := make([]int64, 0, len(visible))
	for _, g := range visible {
		ids = append(ids, g.ID)
	}
	require.ElementsMatch(t, []int64{1, 3}, ids)
}

func TestModelPlazaHandler_NilSettingServiceFailsClosed404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &ModelPlazaHandler{} // settingService == nil → fail-closed
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)

	h.Get(c)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestToModelPlazaGroupDTO_UserRateAndFieldWhitelist(t *testing.T) {
	g := service.PlazaGroup{
		ID: 2, Name: "vip", Description: "d", Platform: "anthropic",
		SubscriptionType: "standard", RateMultiplier: 1, IsExclusive: true,
		VideoRateIndependent: true, VideoRateMultiplier: 0.7,
		Models: []service.PlazaModel{{
			Name:     "claude-sonnet",
			Platform: "anthropic",
			Pricing: &service.ChannelModelPricing{
				BillingMode: service.BillingModeToken,
				InputPrice:  testPtr(3e-6),
			},
			OfficialPricing: &service.PlazaOfficialPricing{
				InputPrice:     testPtr(3e-6),
				CacheReadPrice: testPtr(3e-7),
			},
		}},
	}

	// 有专属倍率:user_rate_multiplier 序列化输出
	dto := toModelPlazaGroupDTO(&g, map[int64]float64{2: 0.5})
	raw, err := json.Marshal(dto)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	for _, key := range []string{
		"id", "name", "description", "platform", "subscription_type",
		"rate_multiplier", "user_rate_multiplier", "is_exclusive", "models",
		"peak_rate_enabled", "peak_start", "peak_end", "peak_rate_multiplier",
		"image_rate_independent", "image_rate_multiplier", "long_context_pricing_enabled",
		"video_rate_independent", "video_rate_multiplier",
	} {
		_, exists := decoded[key]
		require.Truef(t, exists, "plaza group DTO must expose %q", key)
	}
	require.InDelta(t, 0.5, decoded["user_rate_multiplier"].(float64), 1e-9)
	require.Equal(t, true, decoded["video_rate_independent"])
	require.Equal(t, 0.7, decoded["video_rate_multiplier"])

	// 模型条目:pricing + official_pricing 并存;official 缺失字段输出 null 而非省略
	models := decoded["models"].([]any)
	require.Len(t, models, 1)
	model := models[0].(map[string]any)
	require.Contains(t, model, "pricing")
	require.Contains(t, model, "official_pricing")
	official := model["official_pricing"].(map[string]any)
	require.Contains(t, official, "input_price")
	require.Contains(t, official, "cache_read_price")
	_, has1h := official["cache_write_1h_price"]
	require.False(t, has1h, "1h 缓存写价为 nil 时应 omitempty")
	_, hasOfficialIntervals := official["intervals"]
	require.False(t, hasOfficialIntervals, "官方无阶梯时 intervals 应 omitempty")
	_, hasBasis := model["long_context_basis"]
	require.False(t, hasBasis, "单档模型不输出 long_context_basis")
	_, hasTimePricing := model["time_pricing"]
	require.False(t, hasTimePricing, "无分时时不输出 time_pricing")

	// 无专属倍率:user_rate_multiplier 整个字段省略
	dtoNoRate := toModelPlazaGroupDTO(&g, nil)
	rawNoRate, err := json.Marshal(dtoNoRate)
	require.NoError(t, err)
	var decodedNoRate map[string]any
	require.NoError(t, json.Unmarshal(rawNoRate, &decodedNoRate))
	_, hasRate := decodedNoRate["user_rate_multiplier"]
	require.False(t, hasRate, "无专属倍率时 user_rate_multiplier 应 omitempty")
}

func TestToModelPlazaOfficialPricing_NilPassthrough(t *testing.T) {
	require.Nil(t, toModelPlazaOfficialPricing(nil))
}

func TestToModelPlazaGroupDTO_LongContextTiersAndBasis(t *testing.T) {
	maxTokens := 272000
	g := service.PlazaGroup{
		ID: 3, Name: "ladder", Platform: "openai", SubscriptionType: "standard", RateMultiplier: 1,
		LongContextPricingEnabled: true,
		Models: []service.PlazaModel{{
			Name:     "gpt-5.4",
			Platform: "openai",
			Pricing: &service.ChannelModelPricing{
				BillingMode: service.BillingModeToken,
				InputPrice:  testPtr(2.5e-6),
				Intervals: []service.PricingInterval{
					{MinTokens: 0, MaxTokens: &maxTokens, TierLabel: "≤272K", InputPrice: testPtr(2.5e-6)},
					{MinTokens: 272000, TierLabel: ">272K", InputPrice: testPtr(5e-6)},
				},
			},
			OfficialPricing: &service.PlazaOfficialPricing{
				InputPrice: testPtr(2.5e-6),
				Intervals: []service.PricingInterval{
					{MinTokens: 0, MaxTokens: &maxTokens, TierLabel: "≤272K", InputPrice: testPtr(2.5e-6)},
					{MinTokens: 272000, TierLabel: ">272K", InputPrice: testPtr(5e-6)},
				},
			},
			LongContextBasis: service.ContextPricingBasisWholeRequest,
		}},
	}

	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, nil))
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, true, decoded["long_context_pricing_enabled"])

	model := decoded["models"].([]any)[0].(map[string]any)
	require.Equal(t, "whole_request", model["long_context_basis"])

	pricing := model["pricing"].(map[string]any)
	paidTiers := pricing["intervals"].([]any)
	require.Len(t, paidTiers, 2)
	require.Equal(t, ">272K", paidTiers[1].(map[string]any)["tier_label"])

	official := model["official_pricing"].(map[string]any)
	officialTiers := official["intervals"].([]any)
	require.Len(t, officialTiers, 2)
	first := officialTiers[0].(map[string]any)
	require.Equal(t, "≤272K", first["tier_label"])
	require.InDelta(t, 272000, first["max_tokens"].(float64), 0)
	require.Contains(t, first, "cache_write_price", "区间 DTO 字段齐全（nil 输出 null）")
}

func testPtr(v float64) *float64 { return &v }

func TestToModelPlazaGroupDTO_TimePricing(t *testing.T) {
	g := service.PlazaGroup{
		ID: 4, Name: "cn", Platform: "deepseek", SubscriptionType: "standard", RateMultiplier: 1,
		Models: []service.PlazaModel{{
			Name:     "deepseek-chat",
			Platform: "deepseek",
			Pricing:  &service.ChannelModelPricing{BillingMode: service.BillingModeToken, InputPrice: testPtr(0.28e-6)},
			TimePricing: &service.TimePricingSchedule{Timezone: "Asia/Shanghai", Periods: []service.TimePricingPeriod{
				{StartTime: "00:30", EndTime: "08:30", Multiplier: 0.5},
			}},
		}, {
			Name:     "deepseek-reasoner",
			Platform: "deepseek",
			Pricing:  &service.ChannelModelPricing{BillingMode: service.BillingModeToken, InputPrice: testPtr(0.56e-6)},
			TimePricing: &service.TimePricingSchedule{Timezone: "Asia/Shanghai", WeekdaysOnly: true, Periods: []service.TimePricingPeriod{
				{StartTime: "00:30", EndTime: "08:30", Multiplier: 0.5},
			}},
		}},
	}
	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, nil))
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	model := decoded["models"].([]any)[0].(map[string]any)
	tp := model["time_pricing"].(map[string]any)
	require.Equal(t, "Asia/Shanghai", tp["timezone"])
	_, hasWeekdaysOnly := tp["weekdays_only"]
	require.False(t, hasWeekdaysOnly, "未开启仅工作日时字段省略")
	periods := tp["periods"].([]any)
	require.Len(t, periods, 1)
	first := periods[0].(map[string]any)
	require.Equal(t, "00:30", first["start_time"])
	require.Equal(t, "08:30", first["end_time"])
	require.InDelta(t, 0.5, first["multiplier"].(float64), 1e-12)

	weekdaysModel := decoded["models"].([]any)[1].(map[string]any)
	weekdaysTP := weekdaysModel["time_pricing"].(map[string]any)
	require.Equal(t, true, weekdaysTP["weekdays_only"])
}

func TestFilterPlazaVisibleGroups_SubscribedExclusiveGroup(t *testing.T) {
	groups := []service.PlazaGroup{
		{ID: 42, IsExclusive: true, SubscriptionType: "subscription"},
		{ID: 43, IsExclusive: true, SubscriptionType: "subscription"},
		{ID: 44, IsExclusive: true, SubscriptionType: "standard"},
	}
	require.Empty(t, filterPlazaVisibleGroups(groups, nil, false))
	for _, restricted := range []bool{false, true} {
		visible := filterPlazaVisibleGroups(groups, map[int64]struct{}{42: {}}, restricted)
		require.Len(t, visible, 1)
		require.Equal(t, int64(42), visible[0].ID)
	}
}

type plazaVarySettingRepo struct{ service.SettingRepository }

func (plazaVarySettingRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{service.SettingKeyModelPlazaEnabled: "true"}, nil
}

type plazaVaryChannelRepo struct{ service.ChannelRepository }

func (plazaVaryChannelRepo) ListAll(context.Context) ([]service.Channel, error) { return nil, nil }

type plazaVaryGroupRepo struct{ service.GroupRepository }

func (plazaVaryGroupRepo) ListActive(context.Context) ([]service.Group, error) { return nil, nil }

func TestModelPlazaHandler_VaryKeepsCORSOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewModelPlazaHandler(
		service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil, nil),
		nil,
		service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}),
	)
	r := gin.New()
	r.Use(middleware.CORS(config.CORSConfig{AllowedOrigins: []string{"https://a.example", "https://b.example"}}))
	r.GET("/api/v1/model-plaza", h.Get)

	for _, origin := range []string{"https://a.example", "https://b.example"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Accept-Language", "en")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
		// 共享缓存需同时按来源与语言区分，否则 A 来源的响应可能被复用给 B。
		require.Equal(t, []string{"Origin", "Accept-Language"}, w.Header().Values("Vary"))
	}
}

type plazaDefaultSettingRepo struct {
	service.SettingRepository
	vals map[string]string
}

func (r plazaDefaultSettingRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	if r.vals == nil {
		return map[string]string{}, nil
	}
	return r.vals, nil
}

func TestModelPlazaHandler_DefaultEnabledAndAdminOptOut(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. 未显式配置 model_plaza_enabled 时默认开启 -> HTTP 200
	hDefault := NewModelPlazaHandler(
		service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil, nil),
		nil,
		service.NewSettingService(plazaDefaultSettingRepo{}, &config.Config{}),
	)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)
	hDefault.Get(c)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// 2. 管理员显式设为 false -> HTTP 404
	hDisabled := NewModelPlazaHandler(
		service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil, nil),
		nil,
		service.NewSettingService(plazaDefaultSettingRepo{vals: map[string]string{
			service.SettingKeyModelPlazaEnabled: "false",
		}}, &config.Config{}),
	)
	rec2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(rec2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)
	hDisabled.Get(c2)
	require.Equal(t, http.StatusNotFound, rec2.Code)
}

func TestToModelPlazaGroupDTO_AsyncModelFieldsAndPricingContract(t *testing.T) {
	configuredTrue := true
	configuredFalse := false
	g := service.PlazaGroup{
		ID: 50, Name: "async-video-vip", Platform: service.PlatformAsyncVideo,
		SubscriptionType: "standard", RateMultiplier: 1.5, IsExclusive: true,
		Models: []service.PlazaModel{
			{
				Name:              "seedance-2.6",
				Platform:          service.PlatformAsyncVideo,
				MediaType:         service.AsyncMediaTypeVideo,
				BillingMode:       service.PlatformAsyncVideo,
				Resolutions:       []string{"720p", "1080p", "4k"},
				DurationRange:     "4~30s",
				HasDoc:            true,
				PricingConfigured: &configuredTrue,
				AsyncPricing: &service.PlazaAsyncPricing{
					Video: &service.AsyncVideoPricing{
						VideoInputDurationRule: service.VideoInputDurationRuleOutputOnly,
						ResolutionPrices: map[string]service.VideoResolutionPricing{
							"720p": {
								WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.338),
								WithVideoInputPricePerSec:    service.AsyncPricePtr(0.494),
							},
						},
					},
				},
			},
			{
				Name:              "happywan",
				Platform:          service.PlatformAsyncVideo,
				MediaType:         service.AsyncMediaTypeVideo,
				BillingMode:       service.PlatformAsyncVideo,
				Resolutions:       []string{"480p", "720p", "1080p"},
				DurationRange:     "4~45s",
				HasDoc:            true,
				PricingConfigured: &configuredFalse,
				AsyncPricing: &service.PlazaAsyncPricing{
					Video: &service.AsyncVideoPricing{
						VideoInputDurationRule: service.VideoInputDurationRuleOutputPlusInput,
					},
				},
			},
		},
	}

	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, map[int64]float64{50: 0.8}))
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.InDelta(t, 0.8, decoded["user_rate_multiplier"].(float64), 1e-9)

	models := decoded["models"].([]any)
	require.Len(t, models, 2)

	m0 := models[0].(map[string]any)
	require.Equal(t, "seedance-2.6", m0["name"])
	require.Equal(t, "video", m0["media_type"])
	require.Equal(t, "async_video", m0["billing_mode"])
	require.Equal(t, []any{"720p", "1080p", "4k"}, m0["resolutions"])
	require.Equal(t, "4~30s", m0["duration_range"])
	_, hasAccountCount := m0["account_count"]
	require.False(t, hasAccountCount, "模型广场响应严禁向下游暴露 account_count")
	require.NotContains(t, string(raw), "account_count")
	require.NotContains(t, string(raw), "delivery_mode")
	require.NotContains(t, string(raw), "sdj-")
	require.Equal(t, true, m0["has_doc"])
	require.Equal(t, true, m0["pricing_configured"])
	ap0 := m0["async_pricing"].(map[string]any)["video"].(map[string]any)
	require.Equal(t, "output_only", ap0["video_input_duration_rule"])
	r720 := ap0["resolution_prices"].(map[string]any)["720p"].(map[string]any)
	require.InDelta(t, 0.338, r720["without_video_input_price_per_sec"].(float64), 1e-9)
	require.InDelta(t, 0.494, r720["with_video_input_price_per_sec"].(float64), 1e-9)

	// 未配价异步模型必须显式输出 pricing_configured: false，不能被 omitempty 吞掉
	m1 := models[1].(map[string]any)
	val, exists := m1["pricing_configured"]
	require.True(t, exists, "async model must always emit pricing_configured")
	require.Equal(t, false, val)
	ap1 := m1["async_pricing"].(map[string]any)["video"].(map[string]any)
	require.Equal(t, "output_plus_input", ap1["video_input_duration_rule"])

	// 专属异步分组的匿名/登录可见性隔离
	asyncGroups := []service.PlazaGroup{
		g,
		{ID: 51, Name: "async-video-public", Platform: service.PlatformAsyncVideo, IsExclusive: false},
	}
	anonVisible := filterPlazaVisibleGroups(asyncGroups, nil, false)
	require.Len(t, anonVisible, 1)
	require.Equal(t, int64(51), anonVisible[0].ID)

	authedVisible := filterPlazaVisibleGroups(asyncGroups, map[int64]struct{}{50: {}}, false)
	require.Len(t, authedVisible, 2)
}

type plazaAuthGroupRepo struct {
	service.GroupRepository
	groups []service.Group
}

func (r plazaAuthGroupRepo) ListActive(context.Context) ([]service.Group, error) {
	return append([]service.Group(nil), r.groups...), nil
}

type plazaAuthAccountRepo struct {
	service.AccountRepository
	byGroup map[int64][]service.Account
}

func (r plazaAuthAccountRepo) ListModelAvailabilityCandidates(
	_ context.Context,
	groupID *int64,
	_ []string,
	_ bool,
) ([]service.Account, error) {
	if groupID == nil {
		return nil, nil
	}
	return append([]service.Account(nil), r.byGroup[*groupID]...), nil
}

type plazaAuthUserRepo struct {
	service.UserRepository
	users map[int64]*service.User
}

func (r plazaAuthUserRepo) GetByID(_ context.Context, id int64) (*service.User, error) {
	return r.users[id], nil
}

type plazaAuthUserSubRepo struct {
	service.UserSubscriptionRepository
	subs map[int64][]service.UserSubscription
}

func (r plazaAuthUserSubRepo) ListActiveByUserID(_ context.Context, userID int64) ([]service.UserSubscription, error) {
	return r.subs[userID], nil
}

type plazaAuthUserGroupRateRepo struct {
	service.UserGroupRateRepository
	rates map[int64]map[int64]float64
}

func (r plazaAuthUserGroupRateRepo) GetByUserID(_ context.Context, userID int64) (map[int64]float64, error) {
	return r.rates[userID], nil
}

func TestModelPlazaHandler_PublicVsExclusivePermissionsAndZeroAccountCount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	groups := []service.Group{
		{
			ID: 1, Name: "public-video", Platform: service.PlatformAsyncVideo, RateMultiplier: 1.0, IsExclusive: false,
			AsyncPricingConfig: &service.AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*service.AsyncVideoPricing{
					"seedance-2.6": {
						ResolutionPrices: map[string]service.VideoResolutionPricing{
							"720p": {WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.3)},
						},
					},
				},
			},
		},
		{
			ID: 2, Name: "vip-exclusive-video", Platform: service.PlatformAsyncVideo, RateMultiplier: 0.7, IsExclusive: true,
			AsyncPricingConfig: &service.AsyncGroupPricingConfig{
				VideoModelPrices: map[string]*service.AsyncVideoPricing{
					"seedance-2.6": {
						ResolutionPrices: map[string]service.VideoResolutionPricing{
							"720p": {WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.2)},
						},
					},
				},
			},
		},
		{
			ID: 3, Name: "vip-exclusive-openai", Platform: service.PlatformOpenAI, RateMultiplier: 0.8, IsExclusive: true,
			AllowImageGeneration: true,
		},
	}

	accRepo := plazaAuthAccountRepo{
		byGroup: map[int64][]service.Account{
			1: {{ID: 11, Platform: service.PlatformAsyncVideo, Status: service.StatusActive, Schedulable: true}},
			2: {{ID: 12, Platform: service.PlatformAsyncVideo, Status: service.StatusActive, Schedulable: true}},
			3: {{ID: 13, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}},
		},
	}

	apiKeySvc := service.NewAPIKeyService(
		nil,
		plazaAuthUserRepo{users: map[int64]*service.User{
			100: {ID: 100, AllowedGroups: nil},        // 普通用户：未获专属授权
			200: {ID: 200, AllowedGroups: []int64{2}}, // 管理员指定授权分组 2，且订阅了分组 3
		}},
		nil,
		plazaAuthUserSubRepo{subs: map[int64][]service.UserSubscription{
			200: {{GroupID: 3}},
		}},
		plazaAuthUserGroupRateRepo{rates: map[int64]map[int64]float64{
			200: {2: 0.5},
		}},
		nil,
		&config.Config{},
	)

	h := NewModelPlazaHandler(
		service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaAuthGroupRepo{groups: groups}, accRepo, nil, nil, nil),
		apiKeySvc,
		service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}),
	)

	doGet := func(userID int64) (int, string, []map[string]any) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)
		if userID > 0 {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID})
		}
		h.Get(c)
		var env struct {
			Data struct {
				Groups []map[string]any `json:"groups"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
		return rec.Code, rec.Body.String(), env.Data.Groups
	}

	// 1. 匿名用户：仅见公共开放分组，绝不见未公开专属分组，且零 account_count 暴露
	code, rawAnon, anonGroups := doGet(0)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, rawAnon, "account_count")
	require.NotContains(t, rawAnon, "vip-exclusive-video")
	require.NotContains(t, rawAnon, "vip-exclusive-openai")
	require.Len(t, anonGroups, 1)
	require.Equal(t, "public-video", anonGroups[0]["name"])
	require.Equal(t, false, anonGroups[0]["is_exclusive"])

	// 2. 未获授权的普通登录用户：同样只见公共开放分组，绝对不可见专属分组
	code, rawUnauth, unauthGroups := doGet(100)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, rawUnauth, "account_count")
	require.NotContains(t, rawUnauth, "vip-exclusive-video")
	require.NotContains(t, rawUnauth, "vip-exclusive-openai")
	require.Len(t, unauthGroups, 1)
	require.Equal(t, "public-video", unauthGroups[0]["name"])

	// 3. 获管理员分配专属分组(2)与有效订阅(3)的登录用户：可见公共分组 + 专属分组 + 专属倍率，且零 account_count
	code, rawAuth, authGroups := doGet(200)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, rawAuth, "account_count")
	require.Len(t, authGroups, 3)

	byName := make(map[string]map[string]any, len(authGroups))
	for _, grp := range authGroups {
		byName[grp["name"].(string)] = grp
	}
	require.Equal(t, false, byName["public-video"]["is_exclusive"])
	require.Equal(t, true, byName["vip-exclusive-video"]["is_exclusive"])
	require.InDelta(t, 0.5, byName["vip-exclusive-video"]["user_rate_multiplier"].(float64), 1e-9)
	require.Equal(t, true, byName["vip-exclusive-openai"]["is_exclusive"])
}

func TestModelPlazaHandler_AsyncImageLayerPriceExposed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	groups := []service.Group{
		{
			ID: 10, Name: "image-layer-priced", Platform: service.PlatformAsyncImage, RateMultiplier: 1.0,
			AsyncPricingConfig: &service.AsyncGroupPricingConfig{
				ImageModelPrices: map[string]*service.AsyncImagePricing{
					"seedream-5.5": {
						ReferenceImagePrice: service.AsyncPricePtr(0.01),
						Price1K:             service.AsyncPricePtr(0.10),
						Price2K:             service.AsyncPricePtr(0.20),
						LayerPrice:          service.AsyncPricePtr(0.04),
					},
				},
			},
		},
		{
			ID: 11, Name: "image-layer-free", Platform: service.PlatformAsyncImage, RateMultiplier: 1.0,
			AsyncPricingConfig: &service.AsyncGroupPricingConfig{
				ImageModelPrices: map[string]*service.AsyncImagePricing{
					"seedream-5.5": {
						LayerPrice: service.AsyncPricePtr(0.0),
					},
				},
			},
		},
	}

	accRepo := plazaAuthAccountRepo{
		byGroup: map[int64][]service.Account{
			10: {{ID: 101, Platform: service.PlatformAsyncImage, Status: service.StatusActive, Schedulable: true}},
			11: {{ID: 102, Platform: service.PlatformAsyncImage, Status: service.StatusActive, Schedulable: true}},
		},
	}

	h := NewModelPlazaHandler(
		service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaAuthGroupRepo{groups: groups}, accRepo, nil, nil, nil),
		nil,
		service.NewSettingService(plazaVarySettingRepo{}, &config.Config{}),
	)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/model-plaza", nil)
	h.Get(c)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var env struct {
		Data struct {
			Groups []struct {
				Name   string `json:"name"`
				Models []struct {
					Name              string `json:"name"`
					PricingConfigured *bool  `json:"pricing_configured"`
					AsyncPricing      *struct {
						Image *struct {
							ReferenceImagePrice *float64 `json:"reference_image_price"`
							Price1K             *float64 `json:"price_1k"`
							Price2K             *float64 `json:"price_2k"`
							DefaultPrice        *float64 `json:"default_price"`
							LayerPrice          *float64 `json:"layer_price"`
						} `json:"image"`
					} `json:"async_pricing"`
				} `json:"models"`
			} `json:"groups"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	require.Len(t, env.Data.Groups, 2)

	byName := make(map[string]int, len(env.Data.Groups))
	for i, g := range env.Data.Groups {
		byName[g.Name] = i
	}

	gPriced := env.Data.Groups[byName["image-layer-priced"]]
	require.Len(t, gPriced.Models, 1)
	mPriced := gPriced.Models[0]
	require.Equal(t, "seedream-5.5", mPriced.Name)
	require.NotNil(t, mPriced.PricingConfigured)
	require.True(t, *mPriced.PricingConfigured)
	require.NotNil(t, mPriced.AsyncPricing)
	require.NotNil(t, mPriced.AsyncPricing.Image)
	require.NotNil(t, mPriced.AsyncPricing.Image.LayerPrice)
	require.InDelta(t, 0.04, *mPriced.AsyncPricing.Image.LayerPrice, 1e-9)
	require.InDelta(t, 0.10, *mPriced.AsyncPricing.Image.Price1K, 1e-9)
	require.Nil(t, mPriced.AsyncPricing.Image.DefaultPrice)

	gFree := env.Data.Groups[byName["image-layer-free"]]
	require.Len(t, gFree.Models, 1)
	mFree := gFree.Models[0]
	require.NotNil(t, mFree.PricingConfigured)
	require.True(t, *mFree.PricingConfigured)
	require.NotNil(t, mFree.AsyncPricing)
	require.NotNil(t, mFree.AsyncPricing.Image)
	require.NotNil(t, mFree.AsyncPricing.Image.LayerPrice)
	require.InDelta(t, 0.0, *mFree.AsyncPricing.Image.LayerPrice, 1e-9)
}

func TestToModelPlazaGroupDTO_PerTokenVideoPricingAndNoAdapterLeak(t *testing.T) {
	configuredTrue := true
	g := service.PlazaGroup{
		ID: 88, Name: "seedance-token", Platform: service.PlatformAsyncVideo,
		SubscriptionType: "standard", RateMultiplier: 0.8,
		Models: []service.PlazaModel{
			{
				Name:              "seedance-2.5",
				Platform:          service.PlatformAsyncVideo,
				MediaType:         service.AsyncMediaTypeVideo,
				BillingMode:       service.PlatformAsyncVideo,
				Resolutions:       []string{"480p", "720p", "1080p", "4k"},
				DurationRange:     "4~30s",
				HasDoc:            true,
				PricingConfigured: &configuredTrue,
				AsyncPricing: &service.PlazaAsyncPricing{
					Video: &service.AsyncVideoPricing{
						BillingMode:                            service.VideoBillingModePerToken,
						WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(70),
						WithVideoInputPricePerMillionTokens:    service.AsyncPricePtr(42),
						ResolutionPrices: map[string]service.VideoResolutionPricing{
							"4k": {
								WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(31),
								WithVideoInputPricePerMillionTokens:    service.AsyncPricePtr(19),
							},
						},
					},
				},
			},
		},
	}

	raw, err := json.Marshal(toModelPlazaGroupDTO(&g, nil))
	require.NoError(t, err)
	rawStr := string(raw)
	require.NotContains(t, rawStr, "upstream_adapter")
	require.NotContains(t, rawStr, "newtoken")
	require.NotContains(t, rawStr, "maitoken")
	require.NotContains(t, rawStr, "doubao-seedance-")

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	models, ok := decoded["models"].([]any)
	require.True(t, ok)
	require.Len(t, models, 1)
	m0, ok := models[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "async_video", m0["billing_mode"])
	ap, ok := m0["async_pricing"].(map[string]any)
	require.True(t, ok)
	vp, ok := ap["video"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "per_token", vp["billing_mode"])
	noVid, ok := vp["without_video_input_price_per_million_tokens"].(float64)
	require.True(t, ok)
	require.InDelta(t, 70.0, noVid, 1e-9)
	withVid, ok := vp["with_video_input_price_per_million_tokens"].(float64)
	require.True(t, ok)
	require.InDelta(t, 42.0, withVid, 1e-9)
	resMap, ok := vp["resolution_prices"].(map[string]any)
	require.True(t, ok)
	r4k, ok := resMap["4k"].(map[string]any)
	require.True(t, ok)
	r4kNoVid, ok := r4k["without_video_input_price_per_million_tokens"].(float64)
	require.True(t, ok)
	require.InDelta(t, 31.0, r4kNoVid, 1e-9)
	r4kWithVid, ok := r4k["with_video_input_price_per_million_tokens"].(float64)
	require.True(t, ok)
	require.InDelta(t, 19.0, r4kWithVid, 1e-9)
}

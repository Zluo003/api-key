package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type asyncAdminAccountRepoStub struct {
	AccountRepository
	created   *Account
	stored    *Account
	updated   *Account
	groupAccs map[int64][]Account
}

func (r *asyncAdminAccountRepoStub) ListByGroup(_ context.Context, groupID int64) ([]Account, error) {
	if r.groupAccs == nil {
		return nil, nil
	}
	return append([]Account(nil), r.groupAccs[groupID]...), nil
}

func (r *asyncAdminAccountRepoStub) Create(_ context.Context, acc *Account) error {
	cloned := *acc
	cloned.ID = 100
	acc.ID = 100
	r.created = &cloned
	r.stored = &cloned
	return nil
}

func (r *asyncAdminAccountRepoStub) GetByID(_ context.Context, _ int64) (*Account, error) {
	if r.stored == nil {
		return nil, ErrAccountNotFound
	}
	cloned := *r.stored
	return &cloned, nil
}

func (r *asyncAdminAccountRepoStub) Update(_ context.Context, acc *Account) error {
	cloned := *acc
	r.updated = &cloned
	r.stored = &cloned
	return nil
}

type asyncAdminGroupRepoStub struct {
	GroupRepository
	created *Group
	stored  *Group
	updated *Group
	byID    map[int64]*Group
}

func (r *asyncAdminGroupRepoStub) ListActiveByPlatform(_ context.Context, _ string) ([]Group, error) {
	return nil, nil
}

func (r *asyncAdminGroupRepoStub) Create(_ context.Context, group *Group) error {
	cloned := *group
	cloned.ID = 200
	group.ID = 200
	r.created = &cloned
	r.stored = &cloned
	return nil
}

func (r *asyncAdminGroupRepoStub) GetByID(_ context.Context, id int64) (*Group, error) {
	if r.byID != nil {
		if g, ok := r.byID[id]; ok && g != nil {
			cloned := *g
			return &cloned, nil
		}
	}
	if r.stored == nil {
		return nil, ErrGroupNotFound
	}
	cloned := *r.stored
	return &cloned, nil
}

func (r *asyncAdminGroupRepoStub) GetByIDLite(ctx context.Context, id int64) (*Group, error) {
	return r.GetByID(ctx, id)
}

func (r *asyncAdminGroupRepoStub) Update(_ context.Context, group *Group) error {
	cloned := *group
	r.updated = &cloned
	r.stored = &cloned
	return nil
}

func TestAdminService_CreateAndUpdateAsyncAccounts(t *testing.T) {
	ctx := context.Background()
	accRepo := &asyncAdminAccountRepoStub{}
	grpRepo := &asyncAdminGroupRepoStub{}
	svc := &adminServiceImpl{
		accountRepo: accRepo,
		groupRepo:   grpRepo,
	}

	// 1. 创建 async_video 账号：成功并标准化 async_config
	created, err := svc.CreateAccount(ctx, &CreateAccountInput{
		Name:        "video-acc-1",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-vid", "base_url": "https://api.example.com"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": "passthrough",
				"video_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.1,
					"with_video_input_price_per_sec":    0.2,
					"video_input_duration_rule":         "output_plus_input",
					"resolution_prices": map[string]any{
						"1080P": map[string]any{
							"without_video_input_price_per_sec": 0.18,
						},
					},
				},
			},
		},
		SkipDefaultGroupBind: true,
	})
	require.NoError(t, err)
	require.Equal(t, PlatformAsyncVideo, created.Platform)
	cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncVideo, created.Extra[AsyncAccountConfigExtraKey])
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryPassthrough, cfg.ArtifactDeliveryMode)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, cfg.VideoPricing.VideoInputDurationRule)
	require.Contains(t, cfg.VideoPricing.ResolutionPrices, "1080p")

	// 2. 非 apikey 类型创建异步账号被拦截
	_, err = svc.CreateAccount(ctx, &CreateAccountInput{
		Name:                 "video-oauth-bad",
		Platform:             PlatformAsyncVideo,
		Type:                 AccountTypeOAuth,
		Credentials:          map[string]any{"access_token": "tok"},
		SkipDefaultGroupBind: true,
	})
	require.Error(t, err)

	// 3. 更新为非 apikey 被拦截
	_, err = svc.UpdateAccount(ctx, created.ID, &UpdateAccountInput{
		Type: AccountTypeOAuth,
	})
	require.Error(t, err)

	// 4. 更新非法 async_config 被拦截
	_, err = svc.UpdateAccount(ctx, created.ID, &UpdateAccountInput{
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": "invalid_mode",
			},
		},
	})
	require.Error(t, err)

	// 5. 异步账号仅提交 artifact_delivery_mode（不传任何价格字段）可干净保存
	cleanAcc, err := svc.CreateAccount(ctx, &CreateAccountInput{
		Name:        "video-acc-clean",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-vid-clean", "base_url": "https://api.example.com"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
			},
		},
		SkipDefaultGroupBind: true,
	})
	require.NoError(t, err)
	rawCfg, ok := cleanAcc.Extra[AsyncAccountConfigExtraKey].(map[string]any)
	require.True(t, ok)
	require.Equal(t, AsyncArtifactDeliveryFollowGlobal, rawCfg["artifact_delivery_mode"])
	require.NotContains(t, rawCfg, "video_pricing")
}

func TestAdminService_CreateAndUpdateAsyncGroupsAndCandidates(t *testing.T) {
	ctx := context.Background()
	grpRepo := &asyncAdminGroupRepoStub{}
	svc := &adminServiceImpl{groupRepo: grpRepo}

	for _, platform := range []string{PlatformAsyncVideo, PlatformAsyncAudio, PlatformAsyncImage} {
		g, err := svc.CreateGroup(ctx, &CreateGroupInput{
			Name:           "grp-" + platform,
			Platform:       platform,
			RateMultiplier: 1.0,
		})
		require.NoError(t, err)
		require.Equal(t, platform, g.Platform)
	}

	// 创建携带 async_pricing_config 的 async_video 分组并校验规范化与保存
	vidGroup, err := svc.CreateGroup(ctx, &CreateGroupInput{
		Name:           "grp-video-priced",
		Platform:       PlatformAsyncVideo,
		RateMultiplier: 1.0,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{
				WithoutVideoInputPricePerSec: float64Ptr(0.338),
				WithVideoInputPricePerSec:    float64Ptr(0.494),
				VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
				ResolutionPrices: map[string]VideoResolutionPricing{
					"1080P": {WithoutVideoInputPricePerSec: float64Ptr(1.235)},
				},
			},
			VideoModelPrices: map[string]*AsyncVideoPricing{
				" SDJ-2.6-Flash ": {
					WithoutVideoInputPricePerSec: float64Ptr(0.078),
					WithVideoInputPricePerSec:    float64Ptr(0.156),
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, vidGroup.AsyncPricingConfig)
	require.Contains(t, vidGroup.AsyncPricingConfig.VideoPricing.ResolutionPrices, "1080p")
	require.Contains(t, vidGroup.AsyncPricingConfig.VideoModelPrices, "seedance-2.6-flash")
	require.NotContains(t, vidGroup.AsyncPricingConfig.VideoModelPrices, "sdj-2.6-flash")

	// 更新分组定价并可传入空对象 {} 清除
	updated, err := svc.UpdateGroup(ctx, vidGroup.ID, &UpdateGroupInput{
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{
				WithoutVideoInputPricePerSec: float64Ptr(0.50),
				WithVideoInputPricePerSec:    float64Ptr(0.80),
				VideoInputDurationRule:       VideoInputDurationRuleOutputPlusInput,
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, updated.AsyncPricingConfig)
	require.InDelta(t, 0.50, *updated.AsyncPricingConfig.VideoPricing.WithoutVideoInputPricePerSec, 1e-9)

	cleared, err := svc.UpdateGroup(ctx, vidGroup.ID, &UpdateGroupInput{
		AsyncPricingConfig: &AsyncGroupPricingConfig{},
	})
	require.NoError(t, err)
	require.Nil(t, cleared.AsyncPricingConfig)

	// 非法 async_pricing_config 被拒绝
	_, err = svc.CreateGroup(ctx, &CreateGroupInput{
		Name:           "grp-video-bad-price",
		Platform:       PlatformAsyncVideo,
		RateMultiplier: 1.0,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{WithoutVideoInputPricePerSec: float64Ptr(-0.5)},
		},
	})
	require.Error(t, err)

	// 非异步平台自动将 async_pricing_config 设为 nil
	nonAsyncGroup, err := svc.CreateGroup(ctx, &CreateGroupInput{
		Name:           "grp-openai",
		Platform:       PlatformOpenAI,
		RateMultiplier: 1.0,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{WithoutVideoInputPricePerSec: float64Ptr(0.5)},
		},
	})
	require.NoError(t, err)
	require.Nil(t, nonAsyncGroup.AsyncPricingConfig)

	// 模型候选列表（全部为标准公开名 seedance-* / happywan* / muse-video-2.0）
	videoCandidates := defaultModelsListCandidateIDs(PlatformAsyncVideo)
	require.Len(t, videoCandidates, 10)
	require.Contains(t, videoCandidates, "seedance-2.6")
	require.Contains(t, videoCandidates, "seedance-2.0")
	require.Contains(t, videoCandidates, "muse-video-2.0")
	require.NotContains(t, videoCandidates, "sdj-2.6")
	require.Equal(t, []string{"seed-audio-1.5"}, defaultModelsListCandidateIDs(PlatformAsyncAudio))
	require.Equal(t, []string{"seedream-5.5", "muse-image-2.0"}, defaultModelsListCandidateIDs(PlatformAsyncImage))

	// composite 静态候选不包含异步模型
	compositeCandidates := compositeDefaultModelsListCandidateIDs()
	require.NotContains(t, compositeCandidates, "seedance-2.6")
	require.NotContains(t, compositeCandidates, "sdj-2.6")
	require.NotContains(t, compositeCandidates, "seed-audio-1.5")
	require.NotContains(t, compositeCandidates, "seedream-5.5")
	require.NotContains(t, compositeCandidates, "muse-image-2.0")
}

func TestAdminService_GetGroupAsyncModels_AggregationNormalizationAndOrdering(t *testing.T) {
	ctx := context.Background()
	grpRepo := &asyncAdminGroupRepoStub{
		byID: map[int64]*Group{
			12: {ID: 12, Name: "video-subset", Platform: PlatformAsyncVideo},
			13: {ID: 13, Name: "video-unmapped", Platform: PlatformAsyncVideo},
			14: {ID: 14, Name: "audio-group", Platform: PlatformAsyncAudio},
			15: {ID: 15, Name: "image-group", Platform: PlatformAsyncImage},
			16: {ID: 16, Name: "empty-video", Platform: PlatformAsyncVideo},
			17: {ID: 17, Name: "openai-group", Platform: PlatformOpenAI},
		},
	}
	accRepo := &asyncAdminAccountRepoStub{
		groupAccs: map[int64][]Account{
			12: {
				{
					ID:       1,
					Name:     "acc-std",
					Platform: PlatformAsyncVideo,
					Status:   StatusActive,
					Credentials: map[string]any{
						"api_key": "k1",
						"model_mapping": map[string]any{
							"seedance-2.0":      "sdj-2.0",
							"seedance-2.0-fast": "sdj-2.0-fast",
							"custom-z-model":    "up-custom-z",
						},
					},
				},
				{
					ID:       2,
					Name:     "acc-legacy",
					Platform: PlatformAsyncVideo,
					Status:   StatusActive,
					Credentials: map[string]any{
						"api_key": "k2",
						"model_mapping": map[string]any{
							"sdj-2.0":        "sdj-2.0",
							"SDJ-2.6":        "sdj-2.6",
							"happywan":       "happywan",
							"custom-a-model": "up-custom-a",
						},
					},
				},
				// Wrong-platform account should be ignored
				{
					ID:       3,
					Name:     "acc-other-platform",
					Platform: PlatformAsyncAudio,
					Status:   StatusActive,
				},
			},
			13: {
				{
					ID:          10,
					Name:        "acc-full",
					Platform:    PlatformAsyncVideo,
					Status:      StatusActive,
					Credentials: map[string]any{"api_key": "k10"},
				},
			},
			14: {
				{
					ID:          20,
					Name:        "acc-audio",
					Platform:    PlatformAsyncAudio,
					Status:      StatusActive,
					Credentials: map[string]any{"api_key": "k20"},
				},
			},
			15: {
				{
					ID:          30,
					Name:        "acc-image",
					Platform:    PlatformAsyncImage,
					Status:      StatusActive,
					Credentials: map[string]any{"api_key": "k30"},
				},
			},
		},
	}
	svc := &adminServiceImpl{
		groupRepo:   grpRepo,
		accountRepo: accRepo,
	}

	// 1. Custom subset + legacy sdj-* account -> normalized to seedance-* in catalog order, customs last alphabetically
	res12, err := svc.GetGroupAsyncModels(ctx, 12)
	require.NoError(t, err)
	require.Equal(t, int64(12), res12.GroupID)
	require.Equal(t, PlatformAsyncVideo, res12.Platform)
	require.Equal(t, 2, res12.AccountCount)

	gotModelNames := make([]string, 0, len(res12.Models))
	byModel := make(map[string]AsyncGroupAccountModelItem, len(res12.Models))
	for _, item := range res12.Models {
		gotModelNames = append(gotModelNames, item.Model)
		byModel[item.Model] = item
	}
	require.Equal(t, []string{
		"seedance-2.6",
		"seedance-2.0",
		"seedance-2.0-fast",
		"happywan",
		"custom-a-model",
		"custom-z-model",
	}, gotModelNames)

	require.Equal(t, "sdj-2.0", byModel["seedance-2.0"].UpstreamModel)
	require.Equal(t, 2, byModel["seedance-2.0"].AccountCount)
	require.Equal(t, []string{"acc-std", "acc-legacy"}, byModel["seedance-2.0"].AccountNames)
	require.Equal(t, []string{"480p", "720p", "1080p", "4k"}, byModel["seedance-2.0"].Resolutions)
	require.Equal(t, VideoInputDurationRuleOutputOnly, byModel["seedance-2.0"].DefaultDurationRule)

	require.Equal(t, "sdj-2.0-fast", byModel["seedance-2.0-fast"].UpstreamModel)
	require.Equal(t, 1, byModel["seedance-2.0-fast"].AccountCount)
	require.Equal(t, []string{"480p", "720p"}, byModel["seedance-2.0-fast"].Resolutions)

	require.Equal(t, "sdj-2.6", byModel["seedance-2.6"].UpstreamModel)
	require.Equal(t, []string{"720p", "1080p", "4k"}, byModel["seedance-2.6"].Resolutions)

	require.Equal(t, "happywan", byModel["happywan"].UpstreamModel)
	require.Equal(t, []string{"480p", "720p", "1080p"}, byModel["happywan"].Resolutions)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, byModel["happywan"].DefaultDurationRule)

	require.Equal(t, "up-custom-a", byModel["custom-a-model"].UpstreamModel)
	require.Equal(t, "up-custom-z", byModel["custom-z-model"].UpstreamModel)

	// 2. Unmapped account expands to all 10 standard video models (no sdj-*)
	res13, err := svc.GetGroupAsyncModels(ctx, 13)
	require.NoError(t, err)
	require.Equal(t, 1, res13.AccountCount)
	require.Len(t, res13.Models, 10)
	require.Equal(t, "seedance-2.6-flash", res13.Models[0].Model)
	require.Equal(t, "sdj-2.6-flash", res13.Models[0].UpstreamModel)
	require.Equal(t, []string{"480p", "720p", "1080p"}, res13.Models[0].Resolutions)
	require.Equal(t, 1, res13.Models[0].AccountCount)
	require.Equal(t, []string{"acc-full"}, res13.Models[0].AccountNames)

	museItem := res13.Models[9]
	require.Equal(t, "muse-video-2.0", museItem.Model)
	require.Equal(t, "muse-video-2.0", museItem.UpstreamModel)
	require.Equal(t, []string{"720p"}, museItem.Resolutions)
	require.Equal(t, VideoInputDurationRuleOutputOnly, museItem.DefaultDurationRule)
	require.Equal(t, 1, museItem.AccountCount)
	require.Equal(t, []string{"acc-full"}, museItem.AccountNames)

	// 3. Audio & Image groups
	res14, err := svc.GetGroupAsyncModels(ctx, 14)
	require.NoError(t, err)
	require.Len(t, res14.Models, 1)
	require.Equal(t, "seed-audio-1.5", res14.Models[0].Model)
	require.Equal(t, "seed-audio-1.5", res14.Models[0].UpstreamModel)
	require.Empty(t, res14.Models[0].Resolutions)

	res15, err := svc.GetGroupAsyncModels(ctx, 15)
	require.NoError(t, err)
	require.Len(t, res15.Models, 1)
	require.Equal(t, "seedream-5.5", res15.Models[0].Model)
	require.Equal(t, "seedream-5.5", res15.Models[0].UpstreamModel)

	// 4. Empty group returns empty non-nil slice
	res16, err := svc.GetGroupAsyncModels(ctx, 16)
	require.NoError(t, err)
	require.Equal(t, 0, res16.AccountCount)
	require.NotNil(t, res16.Models)
	require.Empty(t, res16.Models)

	// 5. Non-async group returns 400 error
	_, err = svc.GetGroupAsyncModels(ctx, 17)
	require.Error(t, err)
	require.Contains(t, err.Error(), "not an async media platform")
}

func TestAdminService_GetGroupAsyncModels_AggregatesModelResolutionUnion(t *testing.T) {
	ctx := context.Background()
	grpRepo := &asyncAdminGroupRepoStub{
		byID: map[int64]*Group{
			30: {ID: 30, Name: "video-res-restricted", Platform: PlatformAsyncVideo},
			31: {ID: 31, Name: "video-res-union", Platform: PlatformAsyncVideo},
			32: {ID: 32, Name: "video-res-legacy-mix", Platform: PlatformAsyncVideo},
		},
	}
	accRepo := &asyncAdminAccountRepoStub{
		groupAccs: map[int64][]Account{
			// Group 30: single account restricts seedance-2.6 to 720p and seedance-2.5 to 720p/1080p
			30: {
				{
					ID: 1, Name: "acc-720-only", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k1",
						"model_mapping": map[string]any{
							"seedance-2.6": "sdj-2.6",
							"seedance-2.5": "sdj-2.5",
						},
					},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
							"model_resolutions": map[string]any{
								"seedance-2.6": []string{"720p"},
								"seedance-2.5": []string{"1080p", "720p"},
							},
						},
					},
				},
			},
			// Group 31: Acc A has 720p on seedance-2.6, Acc B has 4k on seedance-2.6 & all resolutions on seedance-2.0
			31: {
				{
					ID: 10, Name: "acc-a", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k10",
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
					ID: 11, Name: "acc-b", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k11",
						"model_mapping": map[string]any{
							"seedance-2.6": "sdj-2.6",
							"seedance-2.0": "sdj-2.0",
						},
					},
					Extra: map[string]any{
						AsyncAccountConfigExtraKey: map[string]any{
							"model_resolutions": map[string]any{
								"seedance-2.6": []string{"4k"},
								"seedance-2.0": []string{"480p", "1080p"},
							},
						},
					},
				},
			},
			// Group 32: Acc C restricts seedance-2.6 to 720p; Acc D is legacy (no model_resolutions) and supports only seedance-2.0
			// -> seedance-2.6 stays [720p], seedance-2.0 gets full spec resolutions
			32: {
				{
					ID: 20, Name: "acc-c", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k20",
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
					ID: 21, Name: "acc-d-legacy", Platform: PlatformAsyncVideo, Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k21",
						"model_mapping": map[string]any{
							"seedance-2.0": "sdj-2.0",
						},
					},
				},
			},
		},
	}

	svc := &adminServiceImpl{groupRepo: grpRepo, accountRepo: accRepo}

	res30, err := svc.GetGroupAsyncModels(ctx, 30)
	require.NoError(t, err)
	byModel30 := make(map[string]AsyncGroupAccountModelItem, len(res30.Models))
	for _, item := range res30.Models {
		byModel30[item.Model] = item
	}
	require.Equal(t, []string{"720p"}, byModel30["seedance-2.6"].Resolutions)
	require.Equal(t, []string{"720p", "1080p"}, byModel30["seedance-2.5"].Resolutions)

	res31, err := svc.GetGroupAsyncModels(ctx, 31)
	require.NoError(t, err)
	byModel31 := make(map[string]AsyncGroupAccountModelItem, len(res31.Models))
	for _, item := range res31.Models {
		byModel31[item.Model] = item
	}
	// Union of [720p] and [4k] preserves canonical spec order (omitting disabled 1080p)
	require.Equal(t, []string{"720p", "4k"}, byModel31["seedance-2.6"].Resolutions)
	require.Equal(t, []string{"480p", "1080p"}, byModel31["seedance-2.0"].Resolutions)

	res32, err := svc.GetGroupAsyncModels(ctx, 32)
	require.NoError(t, err)
	byModel32 := make(map[string]AsyncGroupAccountModelItem, len(res32.Models))
	for _, item := range res32.Models {
		byModel32[item.Model] = item
	}
	require.Equal(t, []string{"720p"}, byModel32["seedance-2.6"].Resolutions)
	require.Equal(t, []string{"480p", "720p", "1080p", "4k"}, byModel32["seedance-2.0"].Resolutions)
}

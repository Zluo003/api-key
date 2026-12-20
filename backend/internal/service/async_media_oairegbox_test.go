package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type oairegboxAdminAccountRepo struct {
	AccountRepository
	byGroup map[int64][]Account
}

func (r *oairegboxAdminAccountRepo) ListByGroup(_ context.Context, groupID int64) ([]Account, error) {
	return append([]Account(nil), r.byGroup[groupID]...), nil
}

func (r *oairegboxAdminAccountRepo) ListModelAvailabilityCandidates(_ context.Context, groupID *int64, _ []string, _ bool) ([]Account, error) {
	if groupID == nil {
		return nil, nil
	}
	return append([]Account(nil), r.byGroup[*groupID]...), nil
}

type oairegboxAdminGroupRepo struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *oairegboxAdminGroupRepo) GetByIDLite(_ context.Context, id int64) (*Group, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	cp := *g
	return &cp, nil
}

func (r *oairegboxAdminGroupRepo) ListActive(_ context.Context) ([]Group, error) {
	out := make([]Group, 0, len(r.groups))
	for _, g := range r.groups {
		out = append(out, *g)
	}
	return out, nil
}

type oairegboxChannelRepo struct {
	ChannelRepository
}

func (r *oairegboxChannelRepo) ListAll(_ context.Context) ([]Channel, error) {
	return nil, nil
}

func TestOairegboxCatalogBaseURLAndRoutingIsolation(t *testing.T) {
	// 1. Catalog helpers: only muse-video-2.0 (and its canonical aliases) match IsOairegboxMuseModel.
	require.Equal(t, []string{"muse-video-2.0"}, OairegboxMuseModelIDs())
	for _, museName := range []string{"muse-video-2.0", "musevideo-2.0", "muse_video_2.0", " MUSE-VIDEO-2.0 "} {
		require.True(t, IsOairegboxMuseModel(museName), museName)
		require.Equal(t, "muse-video-2.0", DefaultAsyncUpstreamModelForAdapter(museName, AsyncVideoUpstreamAdapterOairegbox))
	}
	for _, nonMuse := range []string{
		"seedance-2.6",
		"seedance-2.6-flash",
		"seedance-2.5",
		"seedance-2.5-flash",
		"seedance-2.0",
		"seedance-2.0-fast",
		"seedance-2.0-mini",
		"happywan",
		"happywan-prime",
		"seed-audio-1.5",
		"seedream-5.5",
		"unknown-model",
	} {
		require.False(t, IsOairegboxMuseModel(nonMuse), nonMuse)
	}

	// 2. Default upstream base URL resolves to https://api.oairegbox.cc when base_url is empty.
	oairegboxNoBase := &Account{
		ID:          101,
		Name:        "oairegbox-muse-1",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-oairegbox"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.Equal(t, DefaultOairegboxUpstreamBaseURL, resolveAsyncAccountBaseURL(oairegboxNoBase))
	require.Equal(t, "https://api.oairegbox.cc", resolveAsyncAccountBaseURL(oairegboxNoBase))

	oairegboxCustomBase := &Account{
		ID:          102,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":  "sk-oairegbox",
			"base_url": "https://mirror.oairegbox.example/",
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.Equal(t, "https://mirror.oairegbox.example", resolveAsyncAccountBaseURL(oairegboxCustomBase))

	defaultAcc := &Account{
		ID:          103,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-default"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterDefault,
			},
		},
	}
	require.Equal(t, DefaultAsyncMediaUpstreamBaseURL, resolveAsyncAccountBaseURL(defaultAcc))

	// 3. Unmapped and wildcard oairegbox accounts MUST only accept muse-video-2.0 (never seedance-* / happywan*).
	require.True(t, oairegboxNoBase.IsModelSupported("muse-video-2.0"))
	require.True(t, oairegboxNoBase.IsModelSupported("musevideo-2.0"))
	require.Equal(t, "muse-video-2.0", resolveUpstreamMappedModel(oairegboxNoBase, "muse-video-2.0", "muse-video-2.0"))
	for _, blocked := range []string{"seedance-2.6", "seedance-2.6-flash", "seedance-2.5", "seedance-2.0", "happywan", "happywan-prime"} {
		require.False(t, oairegboxNoBase.IsModelSupported(blocked), "unmapped oairegbox must not route %s", blocked)
	}

	oairegboxWildcard := &Account{
		ID:          104,
		Name:        "oairegbox-wildcard",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":       "sk-oairegbox",
			"model_mapping": map[string]any{"*": "*"},
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.True(t, oairegboxWildcard.IsModelSupported("muse-video-2.0"))
	require.Equal(t, "muse-video-2.0", resolveUpstreamMappedModel(oairegboxWildcard, "muse-video-2.0", "muse-video-2.0"))
	for _, blocked := range []string{"seedance-2.6", "seedance-2.5", "seedance-2.0", "happywan", "happywan-prime"} {
		require.False(t, oairegboxWildcard.IsModelSupported(blocked), "wildcard oairegbox must not route %s", blocked)
	}

	// Explicit custom target for muse-video-2.0 is honored.
	oairegboxMapped := &Account{
		ID:          105,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key": "sk-oairegbox",
			"model_mapping": map[string]any{
				"muse-video-2.0": "muse-video-2.0-custom",
			},
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.True(t, oairegboxMapped.IsModelSupported("muse-video-2.0"))
	require.Equal(t, "muse-video-2.0-custom", resolveUpstreamMappedModel(oairegboxMapped, "muse-video-2.0", "muse-video-2.0"))
	require.False(t, oairegboxMapped.IsModelSupported("seedance-2.6"))

	// 4. ModelPlazaService exposes ONLY muse-video-2.0 for unmapped & wildcard oairegbox accounts.
	plazaAccRepo := &oairegboxAdminAccountRepo{
		byGroup: map[int64][]Account{
			801: {*oairegboxNoBase, *oairegboxWildcard},
		},
	}
	plazaGroupRepo := &oairegboxAdminGroupRepo{
		groups: map[int64]*Group{
			801: {
				ID:             801,
				Name:           "oairegbox-muse-plaza",
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"muse-video-2.0": {
							WithoutVideoInputPricePerSec: AsyncPricePtr(0.08),
							WithVideoInputPricePerSec:    AsyncPricePtr(0.08),
						},
					},
				},
			},
		},
	}
	plazaSvc := NewModelPlazaService(
		&oairegboxChannelRepo{},
		plazaGroupRepo,
		plazaAccRepo,
		nil, nil, nil,
	)
	plazaOut, err := plazaSvc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, plazaOut, 1)
	require.Len(t, plazaOut[0].Models, 1)
	require.Equal(t, "muse-video-2.0", plazaOut[0].Models[0].Name)
	require.Equal(t, []string{"720p"}, plazaOut[0].Models[0].Resolutions)
	require.Equal(t, "4~30s", plazaOut[0].Models[0].DurationRange)

	// 5. Admin group model aggregation exposes ONLY muse-video-2.0 for unmapped & wildcard oairegbox accounts.
	adminSvc := &adminServiceImpl{
		groupRepo:   plazaGroupRepo,
		accountRepo: plazaAccRepo,
	}
	groupModels, err := adminSvc.GetGroupAsyncModels(context.Background(), 801)
	require.NoError(t, err)
	require.Equal(t, 2, groupModels.AccountCount)
	require.Len(t, groupModels.Models, 1)
	require.Equal(t, "muse-video-2.0", groupModels.Models[0].Model)
	require.Equal(t, "muse-video-2.0", groupModels.Models[0].UpstreamModel)
	require.Equal(t, []string{"720p"}, groupModels.Models[0].Resolutions)
}

func TestOairegboxMuseVideo20Rejects21By9(t *testing.T) {
	ctx := context.Background()
	groupID := int64(810)
	userID := int64(81)

	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 50.0})
	acc := &Account{
		ID:          811,
		Name:        "oairegbox-muse-strict",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-oairegbox"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	accRepo := newFakeAsyncAccountRepo(acc)
	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			groupID: {
				ID:             groupID,
				Name:           "muse-oairegbox",
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"muse-video-2.0": {
							WithoutVideoInputPricePerSec: AsyncPricePtr(0.10),
						},
					},
				},
			},
		},
	}

	upstreamCalls := 0
	upstream := &fakeHTTPUpstream{
		doFn: func(_ *http.Request, _ string, _ int64) (*http.Response, error) {
			upstreamCalls++
			return ntRawJSONResponse(http.StatusOK, `{"id":"unexpected"}`), nil
		},
	}
	svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

	for _, body := range []string{
		`{"model":"muse-video-2.0","prompt":"ultrawide sunset","ratio":"21:9","duration":10}`,
		`{"model":"muse-video-2.0","prompt":"ultrawide sunset","aspect_ratio":"21:9","seconds":"10"}`,
	} {
		_, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       1,
			GroupID:        &groupID,
			RateMultiplier: 1.0,
			RawBody:        []byte(body),
		})
		var valErr *AsyncMediaValidationError
		require.ErrorAs(t, err, &valErr)
		require.Equal(t, "invalid_ratio", valErr.Code)
	}
	require.Equal(t, 0, upstreamCalls, "invalid 21:9 ratio must be rejected before calling upstream")
	require.InDelta(t, 50.0, billingRepo.balance[userID], 1e-8)
}

func TestBuildOairegboxMuseVideoUpstreamPayload(t *testing.T) {
	t.Run("forces_none_style_and_skill_presets_string_seconds_and_optional_passthrough", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse-video-2.0",
			"prompt": "赛博朋克雨夜霓虹街道慢推镜头",
			"duration": 15,
			"resolution": "720p",
			"ratio": "16:9",
			"style_preset": "anime_cel",
			"style": "cyberpunk",
			"custom_style": "oil_painting",
			"skill_preset": "dolly_zoom",
			"skills": ["tracking_shot", "whip_pan"],
			"transition_skill": "match_cut",
			"custom_skill": "orbit_360",
			"negative_prompt": "blurry, watermark",
			"seed": 4242,
			"camera_motion": "push_in",
			"motion": "medium",
			"previous_video": "https://cdn.example.com/prev.mp4",
			"mute_voice": true,
			"mute_speech": false,
			"mute_character": true,
			"silent_speech": true,
			"no_speech": false,
			"mute": false,
			"prompt_policy": "raw",
			"use_proxy": true,
			"watermark": false,
			"generate_audio": true,
			"callback_url": "https://hooks.example.com/cb"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildOairegboxMuseVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))

		require.Equal(t, "muse-video-2.0", out["model"])
		require.Equal(t, "赛博朋克雨夜霓虹街道慢推镜头", out["prompt"])

		// seconds MUST be string "15", never a JSON number.
		secVal, ok := out["seconds"].(string)
		require.True(t, ok, "seconds must be serialized as JSON string, got %T (%v)", out["seconds"], out["seconds"])
		require.Equal(t, "15", secVal)

		require.Equal(t, "16:9", out["aspect_ratio"])

		// Built-in visual style & cinematography skills MUST always be forced to "none".
		require.Equal(t, "none", out["style_preset"])
		require.Equal(t, "none", out["skill_preset"])

		// Style / skill fields from downstream and non-Oairegbox fields MUST never be forwarded.
		for _, forbidden := range []string{
			"style",
			"custom_style",
			"skills",
			"transition_skill",
			"custom_skill",
			"content",
			"duration",
			"resolution",
			"ratio",
			"referenceImages",
			"referenceVideos",
			"referenceAudios",
			"first_image",
			"last_image",
			"task_type",
			"omni_reference_task_type",
			"watermark",
			"generate_audio",
			"callback_url",
		} {
			require.NotContains(t, out, forbidden, "forbidden field %q must not be sent to oairegbox", forbidden)
		}

		// Allowed non-style/skill optional fields are preserved.
		require.Equal(t, "blurry, watermark", out["negative_prompt"])
		require.Equal(t, float64(4242), out["seed"])
		require.Equal(t, "push_in", out["camera_motion"])
		require.Equal(t, "medium", out["motion"])
		require.Equal(t, "https://cdn.example.com/prev.mp4", out["previous_video"])
		require.Equal(t, true, out["mute_voice"])
		require.Equal(t, false, out["mute_speech"])
		require.Equal(t, true, out["mute_character"])
		require.Equal(t, true, out["silent_speech"])
		require.Equal(t, false, out["no_speech"])
		require.Equal(t, false, out["mute"])
		require.Equal(t, "raw", out["prompt_policy"])
		require.Equal(t, true, out["use_proxy"])
	})

	t.Run("aspect_ratio_supports_5_ratios_omits_adaptive_and_never_emits_21_9", func(t *testing.T) {
		for _, r := range []string{"16:9", "9:16", "1:1", "4:3", "3:4"} {
			raw := []byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"ratio test","duration":5,"ratio":%q}`, r))
			parsed, spec, err := ValidateAsyncVideoRequest(raw)
			require.NoError(t, err, r)
			outBytes, err := buildOairegboxMuseVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
			require.NoError(t, err, r)
			var out map[string]any
			require.NoError(t, json.Unmarshal(outBytes, &out))
			require.Equal(t, r, out["aspect_ratio"])
			require.Equal(t, "5", out["seconds"])
			require.Equal(t, "none", out["style_preset"])
			require.Equal(t, "none", out["skill_preset"])
		}

		// adaptive omits aspect_ratio
		rawAdaptive := []byte(`{"model":"muse-video-2.0","prompt":"adaptive ratio","duration":30,"ratio":"adaptive"}`)
		parsedAdaptive, specAdaptive, err := ValidateAsyncVideoRequest(rawAdaptive)
		require.NoError(t, err)
		outAdaptiveBytes, err := buildOairegboxMuseVideoUpstreamPayload(rawAdaptive, parsedAdaptive, specAdaptive, "muse-video-2.0")
		require.NoError(t, err)
		var outAdaptive map[string]any
		require.NoError(t, json.Unmarshal(outAdaptiveBytes, &outAdaptive))
		require.NotContains(t, outAdaptive, "aspect_ratio")
		require.Equal(t, "30", outAdaptive["seconds"])
		require.Equal(t, "none", outAdaptive["style_preset"])
		require.Equal(t, "none", outAdaptive["skill_preset"])

		// Defensive check: even if parsed.Ratio is manually forced to "21:9", builder never emits aspect_ratio.
		parsedDefensive := &ParsedAsyncVideoRequest{
			Model:           "muse-video-2.0",
			Prompt:          "defensive 21:9",
			DurationSeconds: 10,
			Ratio:           "21:9",
		}
		outDefBytes, err := buildOairegboxMuseVideoUpstreamPayload([]byte(`{}`), parsedDefensive, specAdaptive, "muse-video-2.0")
		require.NoError(t, err)
		var outDef map[string]any
		require.NoError(t, json.Unmarshal(outDefBytes, &outDef))
		require.NotContains(t, outDef, "aspect_ratio")
		require.Equal(t, "10", outDef["seconds"])
	})

	t.Run("first_last_frame_maps_to_snake_case_and_omits_aspect_ratio", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse-video-2.0",
			"content": [
				{"type": "text", "text": "首尾帧丝滑过渡"},
				{"type": "image_url", "role": "first_frame", "image_url": {"url": "https://cdn.example.com/start.jpg"}},
				{"type": "image_url", "role": "last_frame", "image_url": {"url": "https://cdn.example.com/end.jpg"}}
			],
			"duration": 8,
			"ratio": "16:9",
			"style_preset": "film_noir",
			"skill_preset": "pan_left"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildOairegboxMuseVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":        "muse-video-2.0",
			"prompt":       "首尾帧丝滑过渡",
			"seconds":      "8",
			"first_frame":  "https://cdn.example.com/start.jpg",
			"last_frame":   "https://cdn.example.com/end.jpg",
			"style_preset": "none",
			"skill_preset": "none",
		}, out)
	})

	t.Run("multimodal_references_map_to_snake_case_and_omit_empty_slices", func(t *testing.T) {
		raw := []byte(`{
			"model": "musevideo-2.0",
			"prompt": "多模态参考视频",
			"referenceImages": ["https://cdn.example.com/img1.jpg", "https://cdn.example.com/img2.jpg"],
			"referenceVideos": ["https://cdn.example.com/vid1.mp4"],
			"referenceAudios": ["https://cdn.example.com/aud1.mp3"],
			"seconds": "12",
			"ratio": "9:16"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildOairegboxMuseVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":            "muse-video-2.0",
			"prompt":           "多模态参考视频",
			"seconds":          "12",
			"aspect_ratio":     "9:16",
			"reference_images": []any{"https://cdn.example.com/img1.jpg", "https://cdn.example.com/img2.jpg"},
			"reference_videos": []any{"https://cdn.example.com/vid1.mp4"},
			"reference_audios": []any{"https://cdn.example.com/aud1.mp3"},
			"style_preset":     "none",
			"skill_preset":     "none",
		}, out)

		// Image-only references omit reference_videos and reference_audios.
		rawImgOnly := []byte(`{
			"model": "muse-video-2.0",
			"prompt": "单参考图",
			"reference_images": ["https://cdn.example.com/only.jpg"],
			"duration": 6
		}`)
		parsedImg, specImg, err := ValidateAsyncVideoRequest(rawImgOnly)
		require.NoError(t, err)
		outImgBytes, err := buildOairegboxMuseVideoUpstreamPayload(rawImgOnly, parsedImg, specImg, "muse-video-2.0")
		require.NoError(t, err)
		var outImg map[string]any
		require.NoError(t, json.Unmarshal(outImgBytes, &outImg))
		require.Equal(t, []any{"https://cdn.example.com/only.jpg"}, outImg["reference_images"])
		require.NotContains(t, outImg, "reference_videos")
		require.NotContains(t, outImg, "reference_audios")
		require.NotContains(t, outImg, "first_frame")
		require.NotContains(t, outImg, "last_frame")
	})
}

func TestOairegboxMuseVideoEndToEndLifecycle(t *testing.T) {
	ctx := context.Background()
	groupID := int64(820)
	accountID := int64(821)
	userID := int64(88)

	t.Run("submit_default_base_url_poll_data0_url_and_per_second_settlement", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 100.0})
		usageRepo := &fakeAsyncUsageLogRepo{}

		// base_url intentionally omitted -> must default to https://api.oairegbox.cc
		oairegboxAcc := &Account{
			ID:          accountID,
			Name:        "oairegbox-muse-live",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Priority:    1,
			Credentials: map[string]any{
				"api_key": "sk-oairegbox-secret",
			},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(oairegboxAcc)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Name:           "oairegbox-group",
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.5,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"muse-video-2.0": {
								WithoutVideoInputPricePerSec: AsyncPricePtr(0.10),
								WithVideoInputPricePerSec:    AsyncPricePtr(0.15),
								ResolutionPrices: map[string]VideoResolutionPricing{
									"720p": {
										WithoutVideoInputPricePerSec: AsyncPricePtr(0.10),
										WithVideoInputPricePerSec:    AsyncPricePtr(0.15),
									},
								},
							},
						},
					},
				},
			},
		}

		var submitURL string
		var submitPayload map[string]any
		var pollURLs []string
		pollStep := 0
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				require.Equal(t, "Bearer sk-oairegbox-secret", req.Header.Get("Authorization"))
				switch {
				case req.Method == http.MethodPost && req.URL.String() == "https://api.oairegbox.cc/v1/videos":
					submitURL = req.URL.String()
					bodyBytes, err := io.ReadAll(req.Body)
					require.NoError(t, err)
					require.NoError(t, json.Unmarshal(bodyBytes, &submitPayload))
					return ntRawJSONResponse(http.StatusOK, `{"id":"muse_oai_9001","status":"queued","progress":0}`), nil
				case req.Method == http.MethodGet && req.URL.String() == "https://api.oairegbox.cc/v1/videos/muse_oai_9001":
					pollURLs = append(pollURLs, req.URL.String())
					pollStep++
					if pollStep == 1 {
						return ntRawJSONResponse(http.StatusOK, `{"id":"muse_oai_9001","status":"in_progress","progress":45}`), nil
					}
					return ntRawJSONResponse(http.StatusOK, `{
						"id": "muse_oai_9001",
						"status": "completed",
						"progress": 100,
						"seconds": "10",
						"data": [
							{"url": "https://cdn.oairegbox.cc/videos/muse_oai_9001.mp4"}
						],
						"share_url": "https://share.oairegbox.cc/videos/muse_oai_9001"
					}`), nil
				default:
					return ntRawJSONResponse(http.StatusNotFound, `{"error":"unexpected request"}`), nil
				}
			},
		}

		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, usageRepo, nil, upstream, nil)

		// Request 15s (hold = 15 * 0.10 * 1.5 = 2.25); upstream returns actual seconds="10" (settle = 10 * 0.10 * 1.5 = 1.50).
		created, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:          userID,
			APIKeyID:        7001,
			GroupID:         &groupID,
			RateMultiplier:  1.5,
			RequestEndpoint: "/v1/videos",
			RawBody: []byte(`{
				"model": "muse-video-2.0",
				"prompt": "雨中咖啡馆窗景",
				"duration": 15,
				"ratio": "16:9",
				"style_preset": "vintage_film",
				"skill_preset": "slow_zoom",
				"custom_style": "sepia",
				"skills": ["pan"]
			}`),
		})
		require.NoError(t, err)
		require.Equal(t, "https://api.oairegbox.cc/v1/videos", submitURL)
		require.Equal(t, "muse-video-2.0", submitPayload["model"])
		require.Equal(t, "15", submitPayload["seconds"])
		require.Equal(t, "16:9", submitPayload["aspect_ratio"])
		require.Equal(t, "none", submitPayload["style_preset"])
		require.Equal(t, "none", submitPayload["skill_preset"])
		require.NotContains(t, submitPayload, "custom_style")
		require.NotContains(t, submitPayload, "skills")
		require.NotContains(t, submitPayload, "duration")
		require.Equal(t, "muse_oai_9001", created.UpstreamTaskID)
		require.Equal(t, AsyncVideoUpstreamAdapterOairegbox, created.RequestSummary["upstream_adapter"])
		require.InDelta(t, 2.25, created.HoldAmount, 1e-8)
		require.InDelta(t, 100.0-2.25, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 2.25, billingRepo.frozen[userID], 1e-8)

		// Poll 1: in_progress
		polled1, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusInProgress, polled1.Status)
		require.Equal(t, 45, polled1.Progress)

		// Poll 2: completed with data[0].url and string seconds="10" -> settles 1.50 and refunds 0.75 difference.
		polled2, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, []string{
			"https://api.oairegbox.cc/v1/videos/muse_oai_9001",
			"https://api.oairegbox.cc/v1/videos/muse_oai_9001",
		}, pollURLs)
		require.Equal(t, AsyncTaskStatusCompleted, polled2.Status)
		require.Equal(t, AsyncTaskBillingStatusSettled, polled2.BillingStatus)
		require.Equal(t, 10, polled2.BillingSeconds)
		require.InDelta(t, 10.0, polled2.ActualDurationSeconds, 1e-8)
		require.InDelta(t, 1.50, polled2.ActualCost, 1e-8)
		require.InDelta(t, 100.0-1.50, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-8)
		require.Len(t, polled2.ArtifactURLs, 1)
		require.Equal(t, "https://cdn.oairegbox.cc/videos/muse_oai_9001.mp4", polled2.ArtifactURLs[0].URL)
		require.Equal(t, AsyncMediaTypeVideo, polled2.ArtifactURLs[0].Kind)

		require.Len(t, usageRepo.logs, 1)
		require.Equal(t, "muse-video-2.0", usageRepo.logs[0].Model)
		require.InDelta(t, 1.00, usageRepo.logs[0].TotalCost, 1e-8)
		require.InDelta(t, 1.50, usageRepo.logs[0].ActualCost, 1e-8)
		require.NotNil(t, usageRepo.logs[0].UpstreamEndpoint)
		require.Equal(t, "/v1/videos", *usageRepo.logs[0].UpstreamEndpoint)
	})

	t.Run("poll_response_prefers_video_url_and_falls_back_to_share_url", func(t *testing.T) {
		resVideoURL := parseUpstreamPollResponse(AsyncMediaTypeVideo, []byte(`{
			"id": "v1",
			"status": "completed",
			"seconds": "12",
			"video_url": "https://cdn.oairegbox.cc/direct.mp4",
			"data": [{"url": "https://cdn.oairegbox.cc/data0.mp4"}],
			"share_url": "https://share.oairegbox.cc/v1"
		}`))
		require.Equal(t, AsyncTaskStatusCompleted, resVideoURL.Status)
		require.InDelta(t, 12.0, resVideoURL.OutputDurationSec, 1e-8)
		require.Len(t, resVideoURL.Artifacts, 1)
		require.Equal(t, "https://cdn.oairegbox.cc/direct.mp4", resVideoURL.Artifacts[0].URL)

		resData0 := parseUpstreamPollResponse(AsyncMediaTypeVideo, []byte(`{
			"id": "v2",
			"status": "completed",
			"seconds": "9",
			"data": [{"url": "https://cdn.oairegbox.cc/data0.mp4"}],
			"share_url": "https://share.oairegbox.cc/v2"
		}`))
		require.Len(t, resData0.Artifacts, 1)
		require.Equal(t, "https://cdn.oairegbox.cc/data0.mp4", resData0.Artifacts[0].URL)

		resShare := parseUpstreamPollResponse(AsyncMediaTypeVideo, []byte(`{
			"id": "v3",
			"status": "completed",
			"seconds": "7",
			"share_url": "https://share.oairegbox.cc/v3.mp4"
		}`))
		require.Len(t, resShare.Artifacts, 1)
		require.Equal(t, "https://share.oairegbox.cc/v3.mp4", resShare.Artifacts[0].URL)
	})

	t.Run("failed_poll_extracts_error_message_and_refunds_100_percent", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 50.0})
		oairegboxAcc := &Account{
			ID:          accountID,
			Name:        "oairegbox-fail",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-oairegbox-fail"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(oairegboxAcc)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"muse-video-2.0": {
								WithoutVideoInputPricePerSec: AsyncPricePtr(0.20),
							},
						},
					},
				},
			},
		}
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				if req.Method == http.MethodPost {
					return ntRawJSONResponse(http.StatusOK, `{"id":"muse_fail_01","status":"queued"}`), nil
				}
				return ntRawJSONResponse(http.StatusOK, `{
					"id": "muse_fail_01",
					"status": "failed",
					"error": {
						"code": "content_moderation_failed",
						"message": "prompt violated upstream safety policy"
					}
				}`), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		// 10s * 0.20 = 2.00 held
		created, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       7002,
			GroupID:        &groupID,
			RateMultiplier: 1.0,
			RawBody:        []byte(`{"model":"muse-video-2.0","prompt":"blocked content","duration":10,"ratio":"16:9"}`),
		})
		require.NoError(t, err)
		require.InDelta(t, 2.00, created.HoldAmount, 1e-8)
		require.InDelta(t, 48.00, billingRepo.balance[userID], 1e-8)

		failed, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusFailed, failed.Status)
		require.Equal(t, AsyncTaskBillingStatusRefunded, failed.BillingStatus)
		require.Equal(t, "content_moderation_failed", failed.ErrorCode)
		require.Equal(t, "prompt violated upstream safety policy", failed.ErrorMessage)
		require.InDelta(t, 0.0, failed.ActualCost, 1e-8)
		require.InDelta(t, 50.0, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-8)
	})

	t.Run("seedance_and_happywan_never_schedule_to_oairegbox_account", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 50.0})
		oairegboxOnly := &Account{
			ID:          831,
			Name:        "oairegbox-only",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Priority:    1,
			Credentials: map[string]any{"api_key": "sk-oairegbox"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(oairegboxOnly)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoPricing: &AsyncVideoPricing{
							WithoutVideoInputPricePerSec: AsyncPricePtr(0.10),
						},
					},
				},
			},
		}
		upstream := &fakeHTTPUpstream{
			doFn: func(_ *http.Request, _ string, _ int64) (*http.Response, error) {
				t.Fatalf("unexpected upstream call")
				return nil, nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		for _, model := range []string{"seedance-2.6", "seedance-2.0", "happywan", "happywan-prime"} {
			_, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
				UserID:         userID,
				APIKeyID:       7003,
				GroupID:        &groupID,
				RateMultiplier: 1.0,
				RawBody:        []byte(fmt.Sprintf(`{"model":%q,"prompt":"should not hit oairegbox","duration":5}`, model)),
			})
			require.ErrorIs(t, err, ErrAsyncMediaNoAvailableAccount, model)
		}
	})
}

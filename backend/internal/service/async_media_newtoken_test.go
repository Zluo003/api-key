package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func ntMustSlice(t *testing.T, v any) []any {
	t.Helper()
	s, ok := v.([]any)
	require.True(t, ok, "expected []any, got %T", v)
	return s
}

func ntMustMap(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	require.True(t, ok, "expected map[string]any, got %T", v)
	return m
}

func ntRawJSONResponse(status int, raw string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewBufferString(raw)),
	}
}

func TestNewtokenAccountRoutingAndModelMapping(t *testing.T) {
	newtokenUnmapped := &Account{
		ID:          1,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-nt"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
			},
		},
	}

	// 1. All 7 Seedance models are supported by unmapped newtoken account, mapping to official doubao-seedance-* IDs.
	expectedMapping := map[string]string{
		"seedance-2.0":       "doubao-seedance-2-0-260128",
		"seedance-2.0-fast":  "doubao-seedance-2-0-fast-260128",
		"seedance-2.0-mini":  "doubao-seedance-2-0-mini-260615",
		"seedance-2.5":       "doubao-seedance-2-5-260628",
		"seedance-2.5-flash": "doubao-seedance-2-5-flash-261115",
		"seedance-2.6":       "doubao-seedance-2-6-261215",
		"seedance-2.6-flash": "doubao-seedance-2-6-flash-261215",
	}
	for canonical, official := range expectedMapping {
		require.True(t, newtokenUnmapped.IsModelSupported(canonical), "expected %s supported", canonical)
		require.True(t, newtokenUnmapped.IsModelSupported(official), "expected official ID %s supported", official)
		require.Equal(t, official, resolveUpstreamMappedModel(newtokenUnmapped, canonical, canonical))
	}

	// Non-Seedance models must NOT be routed to an unmapped or wildcard newtoken account.
	for _, nonSeedance := range []string{"happywan", "happywan-prime", "muse-video-2.0"} {
		require.False(t, newtokenUnmapped.IsModelSupported(nonSeedance), "must not route %s to newtoken", nonSeedance)
	}

	newtokenWildcard := &Account{
		ID:          2,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":       "sk-nt",
			"model_mapping": map[string]any{"*": "*"},
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
			},
		},
	}
	require.True(t, newtokenWildcard.IsModelSupported("seedance-2.6"))
	require.Equal(t, "doubao-seedance-2-6-261215", resolveUpstreamMappedModel(newtokenWildcard, "seedance-2.6", "seedance-2.6"))
	require.False(t, newtokenWildcard.IsModelSupported("happywan"))
	require.False(t, newtokenWildcard.IsModelSupported("muse-video-2.0"))

	// 2. Explicit model_mapping priority:
	// - Explicit valid custom target wins;
	// - Stale legacy sdj-* alias target falls back to official doubao-seedance-* on newtoken accounts;
	// - Default adapter accounts still resolve to sdj-*.
	newtokenMapped := &Account{
		ID:          3,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key": "sk-nt",
			"model_mapping": map[string]any{
				"seedance-2.6": "doubao-seedance-2-6-custom-v2",
				"seedance-2.5": "sdj-2.5",
			},
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
			},
		},
	}
	require.Equal(t, "doubao-seedance-2-6-custom-v2", resolveUpstreamMappedModel(newtokenMapped, "seedance-2.6", "seedance-2.6"))
	require.Equal(t, "doubao-seedance-2-5-260628", resolveUpstreamMappedModel(newtokenMapped, "seedance-2.5", "seedance-2.5"))
	require.Equal(t, "doubao-seedance-2-0-260128", resolveUpstreamMappedModel(newtokenMapped, "seedance-2.0", "seedance-2.0"))

	defaultAcc := &Account{
		ID:          4,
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
	require.Equal(t, "sdj-2.6", resolveUpstreamMappedModel(defaultAcc, "seedance-2.6", "seedance-2.6"))
	require.True(t, defaultAcc.IsModelSupported("happywan"))
	require.True(t, defaultAcc.IsModelSupported("muse-video-2.0"))
}

func TestBuildNewtokenSeedanceUpstreamPayload(t *testing.T) {
	t.Run("all_7_models_mandatory_resolution_asset_uri_and_section7_fields", func(t *testing.T) {
		raw := []byte(`{
			"model": "seedance-2.6",
			"content": [
				{"type": "text", "text": "cinematic neon rain"},
				{"type": "image_url", "role": "reference_image", "image_url": {"url": "asset://ast-img-001"}},
				{"type": "video_url", "role": "reference_video", "video_url": {"url": "asset://ast-vid-001"}},
				{"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://cdn.example.com/bgm.mp3"}}
			],
			"duration": -1,
			"ratio": "16:9",
			"omni_reference_task_type": "edit",
			"output_format": "mp4",
			"seed": 12345,
			"generate_audio": true,
			"watermark": false,
			"return_last_frame": true,
			"priority": 1,
			"execution_expires_after": 3600,
			"tools": [{"type": "web_search"}],
			"safety_identifier": "user-safe-42"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)
		require.Equal(t, "720p", parsed.Resolution, "omitted resolution defaults to model default")

		official, ok := LookupNewtokenUpstreamModel(parsed.Model)
		require.True(t, ok)
		outBytes, err := buildNewtokenSeedanceUpstreamPayload(raw, parsed, spec, official, "")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, "doubao-seedance-2-6-261215", out["model"])
		require.Equal(t, "720p", out["resolution"])
		require.Equal(t, "16:9", out["ratio"])
		require.Equal(t, float64(-1), out["duration"])
		require.Equal(t, "edit", out["omni_reference_task_type"])
		require.Equal(t, "mp4", out["output_format"])
		require.Equal(t, float64(12345), out["seed"])
		require.Equal(t, true, out["generate_audio"])
		require.Equal(t, false, out["watermark"])
		require.Equal(t, true, out["return_last_frame"])
		require.Equal(t, float64(1), out["priority"])
		require.Equal(t, float64(3600), out["execution_expires_after"])
		require.Equal(t, "user-safe-42", out["safety_identifier"])
		require.Len(t, ntMustSlice(t, out["tools"]), 1)

		content := ntMustSlice(t, out["content"])
		require.Len(t, content, 4)
		require.Equal(t, "asset://ast-img-001", ntMustMap(t, ntMustMap(t, content[1])["image_url"])["url"])
		require.Equal(t, "asset://ast-vid-001", ntMustMap(t, ntMustMap(t, content[2])["video_url"])["url"])
		require.Equal(t, "https://cdn.example.com/bgm.mp3", ntMustMap(t, ntMustMap(t, content[3])["audio_url"])["url"])
	})

	t.Run("strips_adaptive_and_auto_ratio_and_gates_omni_task_type_by_model_and_video", func(t *testing.T) {
		// seedance-2.5 with ratio=adaptive, draft=false explicit, no video input -> omits ratio, keeps draft:false, omits omni_reference_task_type
		raw25 := []byte(`{
			"model": "seedance-2.5",
			"prompt": "quiet ocean",
			"ratio": "adaptive",
			"draft": false,
			"omni_reference_task_type": "auto",
			"resolution": "720p",
			"duration": 6
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw25)
		require.NoError(t, err)
		outBytes, err := buildNewtokenSeedanceUpstreamPayload(raw25, parsed, spec, "doubao-seedance-2-5-260628", "")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		_, hasRatio := out["ratio"]
		require.False(t, hasRatio, "adaptive ratio must be omitted for newtoken")
		draftVal, hasDraft := out["draft"]
		require.True(t, hasDraft, "explicit draft=false on seedance-2.5 must be forwarded")
		require.Equal(t, false, draftVal)
		_, hasOmni := out["omni_reference_task_type"]
		require.False(t, hasOmni, "omni_reference_task_type must be omitted without reference video")

		// seedance-2.5 omitted draft -> must NOT emit draft key
		raw25Omit := []byte(`{"model":"seedance-2.5","prompt":"quiet ocean","ratio":"auto","resolution":"720p","duration":6}`)
		parsedOmit, specOmit, err := ValidateAsyncVideoRequest(raw25Omit)
		require.NoError(t, err)
		outOmitBytes, err := buildNewtokenSeedanceUpstreamPayload(raw25Omit, parsedOmit, specOmit, "doubao-seedance-2-5-260628", "")
		require.NoError(t, err)
		var outOmit map[string]any
		require.NoError(t, json.Unmarshal(outOmitBytes, &outOmit))
		_, hasDraftOmit := outOmit["draft"]
		require.False(t, hasDraftOmit, "omitted draft must not be sent")
		_, hasAutoRatio := outOmit["ratio"]
		require.False(t, hasAutoRatio, "auto ratio must be omitted for newtoken")

		// seedance-2.5 draft=true -> forwarded as true with 480p resolution
		raw25True := []byte(`{"model":"seedance-2.5","prompt":"draft preview","draft":true}`)
		parsedTrue, specTrue, err := ValidateAsyncVideoRequest(raw25True)
		require.NoError(t, err)
		outTrueBytes, err := buildNewtokenSeedanceUpstreamPayload(raw25True, parsedTrue, specTrue, "doubao-seedance-2-5-260628", "")
		require.NoError(t, err)
		var outTrue map[string]any
		require.NoError(t, json.Unmarshal(outTrueBytes, &outTrue))
		require.Equal(t, true, outTrue["draft"])
		require.Equal(t, "480p", outTrue["resolution"])

		// seedance-2.5-flash with reference video & omni_reference_task_type -> must NOT forward omni_reference_task_type
		raw25Flash := []byte(`{
			"model": "seedance-2.5-flash",
			"prompt": "edit clip",
			"reference_videos": ["https://cdn.example.com/clip.mp4"],
			"omni_reference_task_type": "edit",
			"draft": false
		}`)
		parsedFlash, specFlash, err := ValidateAsyncVideoRequest(raw25Flash)
		require.NoError(t, err)
		outFlashBytes, err := buildNewtokenSeedanceUpstreamPayload(raw25Flash, parsedFlash, specFlash, "doubao-seedance-2-5-flash-261115", "")
		require.NoError(t, err)
		var outFlash map[string]any
		require.NoError(t, json.Unmarshal(outFlashBytes, &outFlash))
		_, hasFlashOmni := outFlash["omni_reference_task_type"]
		require.False(t, hasFlashOmni, "seedance-2.5-flash must not forward omni_reference_task_type to newtoken")
		_, hasFlashDraft := outFlash["draft"]
		require.False(t, hasFlashDraft, "non-2.5 model must not forward draft to newtoken")
	})

	t.Run("seedance-2.5_draft_task_upgrade_puts_draft_task_in_content_not_top_level", func(t *testing.T) {
		raw := []byte(`{
			"model": "seedance-2.5",
			"draft_task_id": "task_local_draft",
			"resolution": "4k",
			"watermark": false
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)
		outBytes, err := buildNewtokenSeedanceUpstreamPayload(raw, parsed, spec, "doubao-seedance-2-5-260628", "ultra480_upstream_draft_99")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, "doubao-seedance-2-5-260628", out["model"])
		require.Equal(t, "4k", out["resolution"])
		require.Equal(t, false, out["watermark"])
		_, hasTopDraftTaskID := out["draft_task_id"]
		require.False(t, hasTopDraftTaskID, "newtoken must place draft_task inside content[], not top-level draft_task_id")

		content := ntMustSlice(t, out["content"])
		require.Len(t, content, 1)
		item := ntMustMap(t, content[0])
		require.Equal(t, "draft_task", item["type"])
		require.Equal(t, "ultra480_upstream_draft_99", ntMustMap(t, item["draft_task"])["id"])
	})

	t.Run("seedance-2.6-flash_480p_forwards_official_model_and_480p_resolution", func(t *testing.T) {
		raw := []byte(`{
			"model": "doubao-seedance-2-6-flash-261215",
			"content": [{"type": "text", "text": "fast 480p preview"}],
			"resolution": "480p",
			"duration": 5,
			"ratio": "16:9"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)
		require.Equal(t, "seedance-2.6-flash", parsed.Model)
		require.Equal(t, "480p", parsed.Resolution)

		official, ok := LookupNewtokenUpstreamModel(parsed.Model)
		require.True(t, ok)
		outBytes, err := buildNewtokenSeedanceUpstreamPayload(raw, parsed, spec, official, "")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, "doubao-seedance-2-6-flash-261215", out["model"])
		require.Equal(t, "480p", out["resolution"])
		require.Equal(t, float64(5), out["duration"])
		require.Equal(t, "16:9", out["ratio"])
	})
}

func TestNewtokenSeedancePerTokenEndToEndLifecycle(t *testing.T) {
	ctx := context.Background()
	groupID := int64(501)
	accountID := int64(601)
	userID := int64(77)

	t.Run("submit_poll_processing_succeeded_exact_token_settlement_and_in_flight_adapter_pinning", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 100.0})
		usageRepo := &fakeAsyncUsageLogRepo{}

		account := &Account{
			ID:          accountID,
			Name:        "newtoken-seedance-1",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Credentials: map[string]any{
				"api_key":  "sk-newtoken-live",
				"base_url": "https://api.newtoken.club",
			},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(account)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Name:           "seedance-token-group",
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"seedance-2.5": {
								BillingMode:                            VideoBillingModePerToken,
								WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(70),
								WithVideoInputPricePerMillionTokens:    AsyncPricePtr(42),
								ResolutionPrices: map[string]VideoResolutionPricing{
									"720p": {
										WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(70),
										WithVideoInputPricePerMillionTokens:    AsyncPricePtr(42),
									},
									"4k": {
										WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(31),
										WithVideoInputPricePerMillionTokens:    AsyncPricePtr(19),
									},
								},
							},
						},
					},
				},
			},
		}

		pollStep := 0
		var submitReqPath string
		var submitBody map[string]any
		var pollPaths []string
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				require.Equal(t, "Bearer sk-newtoken-live", req.Header.Get("Authorization"))
				switch {
				case req.Method == http.MethodPost && req.URL.Path == "/api/v3/contents/generations/tasks":
					submitReqPath = req.URL.Path
					bodyBytes, err := io.ReadAll(req.Body)
					require.NoError(t, err)
					require.NoError(t, json.Unmarshal(bodyBytes, &submitBody))
					return ntRawJSONResponse(http.StatusOK, `{"id":"ultra720_0123456789abcdef"}`), nil
				case req.Method == http.MethodGet && req.URL.Path == "/api/v3/contents/generations/tasks/ultra720_0123456789abcdef":
					pollPaths = append(pollPaths, req.URL.Path)
					pollStep++
					if pollStep == 1 {
						return ntRawJSONResponse(http.StatusOK, `{
							"id": "ultra720_0123456789abcdef",
							"model": "doubao-seedance-2-5-260628",
							"status": "processing",
							"content": {},
							"resolution": "720p",
							"duration": 6,
							"ratio": "16:9"
						}`), nil
					}
					return ntRawJSONResponse(http.StatusOK, `{
						"id": "ultra720_0123456789abcdef",
						"doubao-id": "cgt-20260814225503-frnzh",
						"model": "doubao-seedance-2-5-260628",
						"status": "succeeded",
						"content": {
							"video_url": "https://cdn.example.com/result.mp4",
							"last_frame_url": "https://cdn.example.com/last_frame.png"
						},
						"resolution": "720p",
						"duration": 6,
						"ratio": "16:9",
						"usage": {
							"completion_tokens": 93366,
							"total_tokens": 93366
						}
					}`), nil
				default:
					return ntRawJSONResponse(http.StatusNotFound, `{"error":"unexpected endpoint"}`), nil
				}
			},
		}

		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, usageRepo, nil, upstream, nil)

		// Submit 6s 720p seedance-2.5 without reference video
		// Hold estimate: 6s * 22000 = 132000 tokens -> 132000 / 1_000_000 * 70 = 9.24 CNY
		created, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:          userID,
			APIKeyID:        9001,
			GroupID:         &groupID,
			RateMultiplier:  1.0,
			RequestEndpoint: "/v1/videos",
			RawBody: []byte(`{
				"model": "seedance-2.5",
				"prompt": "cinematic harbor sunrise",
				"resolution": "720p",
				"duration": 6,
				"ratio": "16:9"
			}`),
		})
		require.NoError(t, err)
		require.Equal(t, "/api/v3/contents/generations/tasks", submitReqPath)
		require.Equal(t, "doubao-seedance-2-5-260628", submitBody["model"])
		require.Equal(t, "720p", submitBody["resolution"])
		require.Equal(t, "ultra720_0123456789abcdef", created.UpstreamTaskID)
		require.Equal(t, AsyncTaskStatusQueued, created.Status)
		require.Equal(t, VideoBillingModePerToken, created.BillingRule)
		require.InDelta(t, 70.0, created.UnitPrice, 1e-9)
		require.InDelta(t, 9.24, created.HoldAmount, 1e-8)
		require.Equal(t, AsyncVideoUpstreamAdapterNewtoken, created.RequestSummary["upstream_adapter"])
		require.Equal(t, VideoBillingModePerToken, created.RequestSummary["billing_mode"])
		require.Equal(t, int64(132000), int64FromAny(created.RequestSummary["estimated_tokens"]))
		require.InDelta(t, 100.0-9.24, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 9.24, billingRepo.frozen[userID], 1e-8)

		// First poll: processing -> in_progress
		polled1, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusInProgress, polled1.Status)
		require.Equal(t, AsyncTaskBillingStatusHeld, polled1.BillingStatus)

		// Mutate account upstream_adapter to default while task is in-flight:
		// SyncTask must still honor task.RequestSummary["upstream_adapter"] == "newtoken"!
		accRepo.accounts[accountID].Extra = map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       AsyncVideoUpstreamAdapterDefault,
			},
		}

		// Second poll: succeeded with usage.total_tokens=93366 -> exact cost = 93366 / 1_000_000 * 70 = 6.53562 CNY
		polled2, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, []string{
			"/api/v3/contents/generations/tasks/ultra720_0123456789abcdef",
			"/api/v3/contents/generations/tasks/ultra720_0123456789abcdef",
		}, pollPaths)
		require.Equal(t, AsyncTaskStatusCompleted, polled2.Status)
		require.Equal(t, AsyncTaskBillingStatusSettled, polled2.BillingStatus)
		require.Equal(t, VideoBillingModePerToken, polled2.BillingRule)
		require.InDelta(t, 6.53562, polled2.ActualCost, 1e-8)
		require.InDelta(t, 100.0-6.53562, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-8)
		require.Equal(t, int64(93366), ExtractAsyncTaskTotalTokens(polled2))
		require.Equal(t, int64(93366), int64FromAny(polled2.RequestSummary["total_tokens"]))
		require.Len(t, polled2.ArtifactURLs, 2)
		require.Equal(t, AsyncMediaTypeVideo, polled2.ArtifactURLs[0].Kind)
		require.Equal(t, "https://cdn.example.com/result.mp4", polled2.ArtifactURLs[0].URL)
		require.Equal(t, AsyncMediaTypeImage, polled2.ArtifactURLs[1].Kind)
		require.Equal(t, "last_frame", polled2.ArtifactURLs[1].Label)
		require.Equal(t, "https://cdn.example.com/last_frame.png", polled2.ArtifactURLs[1].URL)

		require.Len(t, usageRepo.logs, 1)
		logEntry := usageRepo.logs[0]
		require.Equal(t, 93366, logEntry.OutputTokens)
		require.InDelta(t, 6.53562, logEntry.TotalCost, 1e-8)
		require.InDelta(t, 6.53562, logEntry.ActualCost, 1e-8)
		require.Equal(t, BillingTypeBalance, logEntry.BillingType)
		require.NotNil(t, logEntry.UpstreamEndpoint)
		require.Equal(t, "/api/v3/contents/generations/tasks", *logEntry.UpstreamEndpoint)
	})

	t.Run("failed_task_refunds_100_percent_and_asset_uri_with_video_pricing_and_unpriced_gate", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 50.0})
		account := &Account{
			ID:          accountID,
			Name:        "newtoken-seedance-2",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-nt-2", "base_url": "https://api.newtoken.club"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(account)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Name:           "seedance-token-group",
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.5,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"seedance-2.5": {
								BillingMode: VideoBillingModePerToken,
								ResolutionPrices: map[string]VideoResolutionPricing{
									"720p": {
										// Only with-video configured; without-video intentionally nil to test anti-loss gate
										WithVideoInputPricePerMillionTokens: AsyncPricePtr(42),
									},
								},
							},
						},
					},
				},
			},
		}

		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				if req.Method == http.MethodPost {
					return ntRawJSONResponse(http.StatusOK, `{"id":"ultra720_fail_01"}`), nil
				}
				return ntRawJSONResponse(http.StatusOK, `{
					"id": "ultra720_fail_01",
					"status": "failed",
					"error": {"code": "content_policy_violation", "message": "unsafe prompt"}
				}`), nil
			},
		}

		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		// 1. Anti-loss gate: without-video 720p is unconfigured -> 400 pricing_not_configured, no charge
		_, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       9002,
			GroupID:        &groupID,
			RateMultiplier: 1.5,
			RawBody:        []byte(`{"model":"seedance-2.5","prompt":"hi","resolution":"720p","duration":5}`),
		})
		var valErr *AsyncMediaValidationError
		require.ErrorAs(t, err, &valErr)
		require.Equal(t, "pricing_not_configured", valErr.Code)
		require.InDelta(t, 50.0, billingRepo.balance[userID], 1e-8)

		// 2. With-video using asset:// reference URI succeeds submission, then fails on poll -> 100% refund
		// 5s * 22000 = 110000 tokens -> base = 4.62 -> * 1.5 = 6.93
		created, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       9002,
			GroupID:        &groupID,
			RateMultiplier: 1.5,
			RawBody: []byte(`{
				"model": "doubao-seedance-2-5-260628",
				"content": [
					{"type": "text", "text": "transform clip"},
					{"type": "video_url", "role": "reference_video", "video_url": {"url": "asset://ast-video-123"}}
				],
				"resolution": "720p",
				"duration": 5
			}`),
		})
		require.NoError(t, err)
		require.Equal(t, "seedance-2.5", created.Model)
		require.True(t, created.HasVideoInput)
		require.InDelta(t, 6.93, created.HoldAmount, 1e-8)
		require.InDelta(t, 50.0-6.93, billingRepo.balance[userID], 1e-8)

		failedTask, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusFailed, failedTask.Status)
		require.Equal(t, AsyncTaskBillingStatusRefunded, failedTask.BillingStatus)
		require.Equal(t, "content_policy_violation", failedTask.ErrorCode)
		require.Equal(t, "unsafe prompt", failedTask.ErrorMessage)
		require.InDelta(t, 0.0, failedTask.ActualCost, 1e-8)
		require.InDelta(t, 50.0, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-8)
	})

	t.Run("draft_task_id_resolves_same_user_local_task_id_and_blocks_cross_user_substitution", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 500.0, 999: 500.0})
		_, err := taskRepo.Create(ctx, &AsyncMediaTask{
			TaskID:         "task_draft_owned_by_77",
			UpstreamTaskID: "ultra480_draft_real_77",
			MediaType:      AsyncMediaTypeVideo,
			Platform:       PlatformAsyncVideo,
			Model:          "seedance-2.5",
			UpstreamModel:  "doubao-seedance-2-5-260628",
			UserID:         userID,
			Status:         AsyncTaskStatusCompleted,
		})
		require.NoError(t, err)

		account := &Account{
			ID:          accountID,
			Name:        "newtoken-draft",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-nt-draft", "base_url": "https://api.newtoken.club"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(account)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"seedance-2.5": {
								BillingMode:                            VideoBillingModePerToken,
								WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(31),
							},
						},
					},
				},
			},
		}

		var sentPayloads []map[string]any
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				b, _ := io.ReadAll(req.Body)
				var m map[string]any
				_ = json.Unmarshal(b, &m)
				sentPayloads = append(sentPayloads, m)
				return ntRawJSONResponse(http.StatusOK, `{"id":"ultra4k_upgraded_1"}`), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		// Owner userID=77: task_draft_owned_by_77 -> replaced with ultra480_draft_real_77 inside content[]
		_, err = svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       1,
			GroupID:        &groupID,
			RateMultiplier: 1.0,
			RawBody:        []byte(`{"model":"seedance-2.5","draft_task_id":"task_draft_owned_by_77","resolution":"4k"}`),
		})
		require.NoError(t, err)
		require.Len(t, sentPayloads, 1)
		_, hasTopDraft := sentPayloads[0]["draft_task_id"]
		require.False(t, hasTopDraft)
		ownerContent := ntMustSlice(t, sentPayloads[0]["content"])
		require.Len(t, ownerContent, 1)
		require.Equal(t, "ultra480_draft_real_77", ntMustMap(t, ntMustMap(t, ownerContent[0])["draft_task"])["id"])

		// Different userID=999: must NOT resolve user 77's internal task_id to upstream_task_id
		_, err = svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:         999,
			APIKeyID:       2,
			GroupID:        &groupID,
			RateMultiplier: 1.0,
			RawBody:        []byte(`{"model":"seedance-2.5","draft_task_id":"task_draft_owned_by_77","resolution":"4k"}`),
		})
		require.NoError(t, err)
		require.Len(t, sentPayloads, 2)
		otherContent := ntMustSlice(t, sentPayloads[1]["content"])
		otherDraftID, ok := ntMustMap(t, ntMustMap(t, otherContent[0])["draft_task"])["id"].(string)
		require.True(t, ok)
		require.Equal(t, "task_draft_owned_by_77", otherDraftID)
		require.False(t, strings.Contains(otherDraftID, "ultra480_draft_real_77"))
	})

	t.Run("official_content_draft_task_and_single_unroled_image_and_required_adapter_routing", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 500.0})
		_, err := taskRepo.Create(ctx, &AsyncMediaTask{
			TaskID:         "amv_local_draft_01",
			UpstreamTaskID: "cgt-upstream-draft-480p",
			MediaType:      AsyncMediaTypeVideo,
			Platform:       PlatformAsyncVideo,
			Model:          "seedance-2.5",
			UpstreamModel:  "doubao-seedance-2-5-260628",
			UserID:         userID,
			Status:         AsyncTaskStatusCompleted,
		})
		require.NoError(t, err)

		// 混合分组：优先级更高的 default 账号 (Priority=1) 与 newtoken 账号 (Priority=10)
		defaultAcc := &Account{
			ID:          610,
			Name:        "default-high-priority",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Priority:    1,
			Credentials: map[string]any{"api_key": "sk-default", "base_url": "https://api.default.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"upstream_adapter": AsyncVideoUpstreamAdapterDefault,
				},
			},
		}
		newtokenAcc := &Account{
			ID:          611,
			Name:        "newtoken-low-priority",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Priority:    10,
			Credentials: map[string]any{"api_key": "sk-nt-only", "base_url": "https://api.official.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
				},
			},
		}
		mixedAccRepo := newFakeAsyncAccountRepo(defaultAcc, newtokenAcc)
		defaultOnlyAccRepo := newFakeAsyncAccountRepo(defaultAcc)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"seedance-2.5": {
								BillingMode:                            VideoBillingModePerToken,
								WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(50),
							},
							"seedance-2.6": {
								BillingMode:                            VideoBillingModePerToken,
								WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(50),
							},
						},
					},
				},
			},
		}

		var sentURLs []string
		var sentPayloads []map[string]any
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				sentURLs = append(sentURLs, req.URL.String())
				b, _ := io.ReadAll(req.Body)
				var m map[string]any
				_ = json.Unmarshal(b, &m)
				sentPayloads = append(sentPayloads, m)
				return ntRawJSONResponse(http.StatusOK, `{"id":"cgt-up-001","status":"queued"}`), nil
			},
		}

		mixedSvc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, mixedAccRepo, groupRepo, nil, nil, nil, upstream, nil)

		// 1. 混合分组下 RequiredUpstreamAdapter=newtoken 跳过更高优先级 default 账号，精准路由至 newtoken 账号；
		//    同时验证火山官方纯 content[].draft_task (无 text) 转换 amv_local_draft_01 -> cgt-upstream-draft-480p。
		createdDraft, err := mixedSvc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:                  userID,
			APIKeyID:                1,
			GroupID:                 &groupID,
			RateMultiplier:          1.0,
			RequestEndpoint:         "/api/v3/contents/generations/tasks",
			RequiredUpstreamAdapter: AsyncVideoUpstreamAdapterNewtoken,
			RawBody: []byte(`{
				"model": "doubao-seedance-2-5-260628",
				"content": [{"type": "draft_task", "draft_task": {"id": "amv_local_draft_01"}}],
				"resolution": "1080p"
			}`),
		})
		require.NoError(t, err)
		require.NotNil(t, createdDraft.AccountID)
		require.Equal(t, int64(611), *createdDraft.AccountID)
		require.Len(t, sentURLs, 1)
		require.Equal(t, "https://api.official.example.com/api/v3/contents/generations/tasks", sentURLs[0])
		draftContent := ntMustSlice(t, sentPayloads[0]["content"])
		require.Len(t, draftContent, 1)
		require.Equal(t, "draft_task", ntMustMap(t, draftContent[0])["type"])
		require.Equal(t, "cgt-upstream-draft-480p", ntMustMap(t, ntMustMap(t, draftContent[0])["draft_task"])["id"])

		// 2. 单图未设 role 的火山官方请求：规范化为单条 role=first_frame，绝不重复追加图片项。
		_, err = mixedSvc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:                  userID,
			APIKeyID:                1,
			GroupID:                 &groupID,
			RateMultiplier:          1.0,
			RequestEndpoint:         "/api/v3/contents/generations/tasks",
			RequiredUpstreamAdapter: AsyncVideoUpstreamAdapterNewtoken,
			RawBody: []byte(`{
				"model": "doubao-seedance-2-6-261215",
				"content": [
					{"type": "text", "text": "pan right"},
					{"type": "image_url", "image_url": {"url": "https://cdn.example.com/frame1.jpg"}}
				],
				"resolution": "720p",
				"duration": 5
			}`),
		})
		require.NoError(t, err)
		require.Len(t, sentPayloads, 2)
		imgContent := ntMustSlice(t, sentPayloads[1]["content"])
		require.Len(t, imgContent, 2, "single unroled image must not be duplicated")
		imgItem := ntMustMap(t, imgContent[1])
		require.Equal(t, "image_url", imgItem["type"])
		require.Equal(t, "first_frame", imgItem["role"])
		require.Equal(t, "https://cdn.example.com/frame1.jpg", ntMustMap(t, imgItem["image_url"])["url"])

		// 3. 非 Seedance 模型（happywan / muse-video-2.0）使用 RequiredUpstreamAdapter=newtoken 直接返回 400 protocol_not_supported。
		for _, badModel := range []string{"happywan", "muse-video-2.0"} {
			_, err = mixedSvc.SubmitVideo(ctx, AsyncMediaSubmitInput{
				UserID:                  userID,
				APIKeyID:                1,
				GroupID:                 &groupID,
				RateMultiplier:          1.0,
				RequestEndpoint:         "/api/v3/contents/generations/tasks",
				RequiredUpstreamAdapter: AsyncVideoUpstreamAdapterNewtoken,
				RawBody:                 []byte(`{"model":"` + badModel + `","prompt":"test","resolution":"720p","duration":5}`),
			})
			var valErr *AsyncMediaValidationError
			require.ErrorAs(t, err, &valErr, badModel)
			require.Equal(t, "protocol_not_supported", valErr.Code, badModel)
			lowerMsg := strings.ToLower(valErr.Message)
			require.NotContains(t, lowerMsg, "newtoken")
			require.NotContains(t, lowerMsg, "maitoken")
			require.NotContains(t, lowerMsg, "oairegbox")
			require.NotContains(t, lowerMsg, "upstream_adapter")
		}

		// 4. 仅含 default 账号的分组，即使请求 Seedance 模型，设置 RequiredUpstreamAdapter=newtoken 也返回 400 protocol_not_supported 且不泄露内部信息。
		defaultOnlySvc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, defaultOnlyAccRepo, groupRepo, nil, nil, nil, upstream, nil)
		_, err = defaultOnlySvc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:                  userID,
			APIKeyID:                1,
			GroupID:                 &groupID,
			RateMultiplier:          1.0,
			RequestEndpoint:         "/api/v3/contents/generations/tasks",
			RequiredUpstreamAdapter: AsyncVideoUpstreamAdapterNewtoken,
			RawBody:                 []byte(`{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"test"}],"resolution":"720p"}`),
		})
		var valErr *AsyncMediaValidationError
		require.ErrorAs(t, err, &valErr)
		require.Equal(t, "protocol_not_supported", valErr.Code)
		lowerMsg := strings.ToLower(valErr.Message)
		require.NotContains(t, lowerMsg, "newtoken")
		require.NotContains(t, lowerMsg, "maitoken")
		require.NotContains(t, lowerMsg, "oairegbox")
		require.NotContains(t, lowerMsg, "upstream_adapter")
		require.Len(t, sentURLs, 2, "rejected protocol_not_supported must never call upstream")
	})

	t.Run("seedance_2_6_flash_480p_per_token_hold_and_exact_settlement", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 100.0})
		usageRepo := &fakeAsyncUsageLogRepo{}

		account := &Account{
			ID:          accountID,
			Name:        "newtoken-flash-480p",
			Platform:    PlatformAsyncVideo,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Credentials: map[string]any{
				"api_key":  "sk-nt-flash",
				"base_url": "https://api.newtoken.club",
			},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(account)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Name:           "seedance-flash-token-group",
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"seedance-2.6-flash": {
								BillingMode: VideoBillingModePerToken,
								ResolutionPrices: map[string]VideoResolutionPricing{
									"480p": {
										WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(40),
									},
								},
							},
						},
					},
				},
			},
		}

		var submitBody map[string]any
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				switch {
				case req.Method == http.MethodPost && req.URL.Path == "/api/v3/contents/generations/tasks":
					b, err := io.ReadAll(req.Body)
					require.NoError(t, err)
					require.NoError(t, json.Unmarshal(b, &submitBody))
					return ntRawJSONResponse(http.StatusOK, `{"id":"flash480_task_01"}`), nil
				case req.Method == http.MethodGet && req.URL.Path == "/api/v3/contents/generations/tasks/flash480_task_01":
					return ntRawJSONResponse(http.StatusOK, `{
						"id": "flash480_task_01",
						"model": "doubao-seedance-2-6-flash-261215",
						"status": "succeeded",
						"content": {"video_url": "https://cdn.example.com/flash480.mp4"},
						"resolution": "480p",
						"duration": 5,
						"ratio": "16:9",
						"usage": {"completion_tokens": 50000, "total_tokens": 50000}
					}`), nil
				default:
					return ntRawJSONResponse(http.StatusNotFound, `{"error":"unexpected endpoint"}`), nil
				}
			},
		}

		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, usageRepo, nil, upstream, nil)

		// 5s * 11000 = 55000 tokens -> 55000 / 1_000_000 * 40 = 2.2 CNY hold
		created, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID:                  userID,
			APIKeyID:                9010,
			GroupID:                 &groupID,
			RateMultiplier:          1.0,
			RequestEndpoint:         "/api/v3/contents/generations/tasks",
			RequiredUpstreamAdapter: AsyncVideoUpstreamAdapterNewtoken,
			RawBody: []byte(`{
				"model": "doubao-seedance-2-6-flash-261215",
				"content": [{"type": "text", "text": "flash 480p run"}],
				"resolution": "480p",
				"duration": 5
			}`),
		})
		require.NoError(t, err)
		require.Equal(t, "seedance-2.6-flash", created.Model)
		require.Equal(t, "doubao-seedance-2-6-flash-261215", submitBody["model"])
		require.Equal(t, "480p", submitBody["resolution"])
		require.Equal(t, "480p", created.RequestSummary["resolution"])
		require.Equal(t, int64(55000), int64FromAny(created.RequestSummary["estimated_tokens"]))
		require.InDelta(t, 2.2, created.HoldAmount, 1e-8)

		// Actual 50000 tokens -> 50000 / 1_000_000 * 40 = 2.0 CNY settled, 0.2 CNY refunded
		settled, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusCompleted, settled.Status)
		require.Equal(t, AsyncTaskBillingStatusSettled, settled.BillingStatus)
		require.InDelta(t, 2.0, settled.ActualCost, 1e-8)
		require.InDelta(t, 98.0, billingRepo.balance[userID], 1e-8)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-8)
	})
}

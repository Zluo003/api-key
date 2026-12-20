package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOairegboxMuseImageCatalogBaseURLAndRoutingIsolation(t *testing.T) {
	// 1. Catalog helpers: only muse-image-2.0 (and alias muse-image-2) match IsOairegboxMuseImageModel.
	require.Equal(t, []string{"muse-image-2.0"}, OairegboxMuseImageModelIDs())
	require.Equal(t, []string{"seedream-5.5"}, DefaultAsyncImageModelIDs())
	require.Equal(t, []string{"seedream-5.5", "muse-image-2.0"}, DefaultAsyncModelIDs(PlatformAsyncImage))
	require.Equal(t, []string{"muse-image-2.0"}, DefaultAsyncModelIDsForAdapter(PlatformAsyncImage, AsyncVideoUpstreamAdapterOairegbox))
	require.Equal(t, []string{"seedream-5.5"}, DefaultAsyncModelIDsForAdapter(PlatformAsyncImage, AsyncVideoUpstreamAdapterDefault))

	for _, museName := range []string{"muse-image-2.0", "muse-image-2", " MUSE-IMAGE-2.0 ", " MUSE-IMAGE-2 "} {
		require.True(t, IsOairegboxMuseImageModel(museName), museName)
		require.True(t, IsFlatPerImageAsyncModel(museName), museName)
		require.False(t, IsOairegboxMuseModel(museName), "video helper must not match image model %s", museName)
		require.Equal(t, "muse-image-2.0", CanonicalizeAsyncModelName(museName))
		require.Equal(t, "muse-image-2.0", DefaultAsyncUpstreamModelForAdapter(museName, AsyncVideoUpstreamAdapterOairegbox))
	}
	for _, nonMuseImg := range []string{"seedream-5.5", "muse-video-2.0", "seedance-2.6", "seed-audio-1.5", "unknown-img"} {
		require.False(t, IsOairegboxMuseImageModel(nonMuseImg), nonMuseImg)
	}

	spec, ok := LookupAsyncModelSpec("muse-image-2")
	require.True(t, ok)
	require.Equal(t, "muse-image-2.0", spec.ID)
	require.Equal(t, "muse-image-2.0", spec.Name)
	require.Equal(t, "Muse Image 2.0", spec.DisplayName)
	require.Equal(t, "muse-image-2.0", spec.DefaultUpstreamModel)
	require.Equal(t, AsyncMediaTypeImage, spec.MediaType)
	require.Equal(t, PlatformAsyncImage, spec.Platform)
	require.Equal(t, 20, spec.MaxImages)
	require.Equal(t, []string{"1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3"}, spec.AllowedRatios)

	// 2. async_image upstream_adapter validation: allow default/maitoken/oairegbox, reject newtoken with 400.
	_, err := NormalizeAsyncAccountExtra(PlatformAsyncImage, map[string]any{
		"async_config": map[string]any{
			"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "upstream_adapter")

	// 3. Default upstream base URL resolves to https://api.oairegbox.cc for async_image + oairegbox.
	oairegboxImgAcc := &Account{
		ID:          901,
		Name:        "oairegbox-muse-img-1",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-oairegbox-img"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.Equal(t, DefaultOairegboxUpstreamBaseURL, resolveAsyncAccountBaseURL(oairegboxImgAcc))
	require.Equal(t, "https://api.oairegbox.cc", resolveAsyncAccountBaseURL(oairegboxImgAcc))

	oairegboxCustomBase := &Account{
		ID:          902,
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":  "sk-oairegbox-img",
			"base_url": "https://img-mirror.oairegbox.example/",
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.Equal(t, "https://img-mirror.oairegbox.example", resolveAsyncAccountBaseURL(oairegboxCustomBase))

	defaultImgAcc := &Account{
		ID:          903,
		Name:        "default-seedream-1",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-default-img"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterDefault,
			},
		},
	}
	require.Equal(t, DefaultAsyncMediaUpstreamBaseURL, resolveAsyncAccountBaseURL(defaultImgAcc))

	// 4. Strict routing isolation:
	//    - oairegbox (unmapped or wildcard) ONLY supports muse-image-2.0 (never seedream-5.5)
	//    - default (unmapped or wildcard) ONLY supports seedream-5.5 (never muse-image-2.0)
	require.True(t, oairegboxImgAcc.IsModelSupported("muse-image-2.0"))
	require.True(t, oairegboxImgAcc.IsModelSupported("muse-image-2"))
	require.False(t, oairegboxImgAcc.IsModelSupported("seedream-5.5"))
	require.Equal(t, "muse-image-2.0", resolveUpstreamMappedModel(oairegboxImgAcc, "muse-image-2.0", "muse-image-2"))

	require.True(t, defaultImgAcc.IsModelSupported("seedream-5.5"))
	require.False(t, defaultImgAcc.IsModelSupported("muse-image-2.0"))
	require.False(t, defaultImgAcc.IsModelSupported("muse-image-2"))
	require.Equal(t, "seedream-5.5", resolveUpstreamMappedModel(defaultImgAcc, "seedream-5.5", "seedream-5.5"))

	oairegboxWildcard := &Account{
		ID:          904,
		Name:        "oairegbox-img-wildcard",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":       "sk-oairegbox-wc",
			"model_mapping": map[string]any{"*": "*"},
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.True(t, oairegboxWildcard.IsModelSupported("muse-image-2.0"))
	require.False(t, oairegboxWildcard.IsModelSupported("seedream-5.5"))

	defaultWildcard := &Account{
		ID:          905,
		Name:        "default-img-wildcard",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":       "sk-default-wc",
			"model_mapping": map[string]any{"*": "*"},
		},
	}
	require.True(t, defaultWildcard.IsModelSupported("seedream-5.5"))
	require.False(t, defaultWildcard.IsModelSupported("muse-image-2.0"))

	// Explicit custom upstream mapping on oairegbox is honored.
	oairegboxExplicit := &Account{
		ID:          906,
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key": "sk-oairegbox-exp",
			"model_mapping": map[string]any{
				"muse-image-2.0": "muse-image-2.0-pro",
			},
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	require.True(t, oairegboxExplicit.IsModelSupported("muse-image-2.0"))
	require.Equal(t, "muse-image-2.0-pro", resolveUpstreamMappedModel(oairegboxExplicit, "muse-image-2.0", "muse-image-2.0"))

	// 5. Admin GetGroupAsyncModels isolates oairegbox vs default accounts properly.
	adminAccRepo := &oairegboxAdminAccountRepo{
		byGroup: map[int64][]Account{
			910: {*oairegboxImgAcc, *oairegboxWildcard},
			911: {*defaultImgAcc, *defaultWildcard},
			912: {*defaultImgAcc, *oairegboxImgAcc},
		},
	}
	adminGroupRepo := &oairegboxAdminGroupRepo{
		groups: map[int64]*Group{
			910: {ID: 910, Name: "oairegbox-only-img", Platform: PlatformAsyncImage, RateMultiplier: 1.0},
			911: {ID: 911, Name: "default-only-img", Platform: PlatformAsyncImage, RateMultiplier: 1.0},
			912: {ID: 912, Name: "mixed-img", Platform: PlatformAsyncImage, RateMultiplier: 1.0},
		},
	}
	adminSvc := &adminServiceImpl{
		groupRepo:   adminGroupRepo,
		accountRepo: adminAccRepo,
	}

	res910, err := adminSvc.GetGroupAsyncModels(context.Background(), 910)
	require.NoError(t, err)
	require.Len(t, res910.Models, 1)
	require.Equal(t, "muse-image-2.0", res910.Models[0].Model)
	require.Equal(t, "muse-image-2.0", res910.Models[0].UpstreamModel)

	res911, err := adminSvc.GetGroupAsyncModels(context.Background(), 911)
	require.NoError(t, err)
	require.Len(t, res911.Models, 1)
	require.Equal(t, "seedream-5.5", res911.Models[0].Model)
	require.Equal(t, "seedream-5.5", res911.Models[0].UpstreamModel)

	res912, err := adminSvc.GetGroupAsyncModels(context.Background(), 912)
	require.NoError(t, err)
	require.Len(t, res912.Models, 2)
	require.Equal(t, "seedream-5.5", res912.Models[0].Model)
	require.Equal(t, "muse-image-2.0", res912.Models[1].Model)
}

func TestValidateAsyncImageRequest_MuseImage20(t *testing.T) {
	// 1. All 7 allowed ratios via aspect_ratio, ratio, and size + alias normalization.
	for _, ratio := range []string{"1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3"} {
		for _, field := range []string{"aspect_ratio", "ratio", "size"} {
			body := fmt.Sprintf(`{"model":"muse-image-2","prompt":"sunset ocean",%q:%q,"n":2,"output_format":"WEBP","negative_prompt":"blurry","seed":12345}`, field, ratio)
			req, spec, err := ValidateAsyncImageRequest([]byte(body))
			require.NoError(t, err, "%s=%s", field, ratio)
			require.Equal(t, "muse-image-2.0", spec.ID)
			require.Equal(t, "muse-image-2.0", req.Model)
			require.Equal(t, "muse-image-2", req.RawModel)
			require.Equal(t, ratio, req.AspectRatio)
			require.Equal(t, 2, req.N)
			require.Equal(t, "webp", req.OutputFormat)
			require.Equal(t, "blurry", req.NegativePrompt)
			require.NotNil(t, req.Seed)
			require.Equal(t, int64(12345), *req.Seed)
		}
	}

	// 2. Omitting aspect_ratio, n, output_format succeeds with defaults (n=1, aspect_ratio="", output_format="").
	reqMin, _, err := ValidateAsyncImageRequest([]byte(`{"model":"muse-image-2.0","prompt":"minimalist studio lamp"}`))
	require.NoError(t, err)
	require.Equal(t, 1, reqMin.N)
	require.Equal(t, "", reqMin.AspectRatio)
	require.Equal(t, "", reqMin.OutputFormat)

	// 3. Exactly 20 reference images across aliases succeeds; 21 fails with too_many_reference_images.
	refs20 := make([]string, 20)
	for i := range refs20 {
		refs20[i] = fmt.Sprintf("https://cdn.example.com/ref-%d.png", i+1)
	}
	payload20, err := json.Marshal(map[string]any{
		"model":            "muse-image-2.0",
		"prompt":           "collage style",
		"reference_images": refs20[:10],
		"images":           refs20[10:15],
		"image_urls":       refs20[15:19],
		"image":            refs20[19],
	})
	require.NoError(t, err)
	req20, _, err := ValidateAsyncImageRequest(payload20)
	require.NoError(t, err)
	require.Len(t, req20.ReferenceImageURLs, 20)

	refs21 := append(append([]string(nil), refs20...), "https://cdn.example.com/ref-21.png")
	payload21, err := json.Marshal(map[string]any{
		"model":  "muse-image-2.0",
		"prompt": "too many refs",
		"images": refs21,
	})
	require.NoError(t, err)
	_, _, err = ValidateAsyncImageRequest(payload21)
	var valErr *AsyncMediaValidationError
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "too_many_reference_images", valErr.Code)

	// 4. Non-HTTP/HTTPS reference image rejected.
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"muse-image-2.0","prompt":"edit","images":["data:image/png;base64,AAA"]}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "invalid_reference_image_url", valErr.Code)

	// 5. Missing prompt rejected.
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"muse-image-2.0","aspect_ratio":"1:1"}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "prompt_required", valErr.Code)

	// 6. Invalid aspect_ratio / size rejected with invalid_ratio.
	for _, badRatio := range []string{"21:9", "1024x1024", "2K", "auto"} {
		_, _, err = ValidateAsyncImageRequest([]byte(fmt.Sprintf(`{"model":"muse-image-2.0","prompt":"bad ratio","aspect_ratio":%q}`, badRatio)))
		require.ErrorAs(t, err, &valErr, badRatio)
		require.Equal(t, "invalid_ratio", valErr.Code, badRatio)
	}

	// 7. Invalid n (0, 5, float, string) rejected with invalid_n; 1..4 accepted.
	for _, validN := range []int{1, 2, 3, 4} {
		reqN, _, nErr := ValidateAsyncImageRequest([]byte(fmt.Sprintf(`{"model":"muse-image-2.0","prompt":"ok","n":%d}`, validN)))
		require.NoError(t, nErr)
		require.Equal(t, validN, reqN.N)
	}
	for _, badN := range []string{"0", "-1", "5", "16", "1.5", `"two"`} {
		_, _, err = ValidateAsyncImageRequest([]byte(fmt.Sprintf(`{"model":"muse-image-2.0","prompt":"bad n","n":%s}`, badN)))
		require.ErrorAs(t, err, &valErr, badN)
		require.Equal(t, "invalid_n", valErr.Code, badN)
	}

	// 8. output_format: png / jpeg / webp accepted; others rejected with invalid_output_format.
	for _, validFmt := range []string{"png", "jpeg", "webp", "PNG", "JPEG"} {
		reqF, _, fErr := ValidateAsyncImageRequest([]byte(fmt.Sprintf(`{"model":"muse-image-2.0","prompt":"ok","output_format":%q}`, validFmt)))
		require.NoError(t, fErr)
		require.Equal(t, strings.ToLower(validFmt), reqF.OutputFormat)
	}
	for _, badFmt := range []string{"gif", "jpg", "bmp", "tiff"} {
		_, _, err = ValidateAsyncImageRequest([]byte(fmt.Sprintf(`{"model":"muse-image-2.0","prompt":"bad fmt","output_format":%q}`, badFmt)))
		require.ErrorAs(t, err, &valErr, badFmt)
		require.Equal(t, "invalid_output_format", valErr.Code, badFmt)
	}

	// 9. layer: true and provider_options.layer: true rejected with layer_not_supported.
	for _, body := range []string{
		`{"model":"muse-image-2.0","prompt":"layered","layer":true}`,
		`{"model":"muse-image-2.0","prompt":"layered","provider_options":{"layer":true}}`,
	} {
		_, _, err = ValidateAsyncImageRequest([]byte(body))
		require.ErrorAs(t, err, &valErr, body)
		require.Equal(t, "layer_not_supported", valErr.Code, body)
	}

	// 10. seedream-5.5 validation remains completely unaffected (ratio still forbidden).
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"cup","ratio":"16:9"}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "ratio_not_supported", valErr.Code)
}

func TestBuildOairegboxMuseImageUpstreamPayload(t *testing.T) {
	rawBody := []byte(`{
		"model": "muse-image-2",
		"prompt": "cyberpunk rain alley at night",
		"ratio": "16:9",
		"reference_images": ["https://cdn.example.com/a.png", "https://cdn.example.com/b.png"],
		"n": 3,
		"output_format": "webp",
		"negative_prompt": "low quality, watermark",
		"seed": 777,
		"style": "anime",
		"style_preset": "cinematic",
		"custom_style": "oil_painting",
		"skill_preset": "hdr_pro",
		"layer": false,
		"provider_options": {"layer": false, "extra": "ignored"}
	}`)
	parsed, _, err := ValidateAsyncImageRequest(rawBody)
	require.NoError(t, err)

	built, err := buildOairegboxMuseImageUpstreamPayload(rawBody, parsed, "muse-image-2.0")
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, json.Unmarshal(built, &out))

	require.Equal(t, "muse-image-2.0", out["model"])
	require.Equal(t, "cyberpunk rain alley at night", out["prompt"])
	require.Equal(t, "16:9", out["aspect_ratio"])
	require.Equal(t, []any{"https://cdn.example.com/a.png", "https://cdn.example.com/b.png"}, out["images"])
	require.Equal(t, float64(3), out["n"])
	require.Equal(t, "webp", out["output_format"])
	require.Equal(t, "low quality, watermark", out["negative_prompt"])
	require.Equal(t, float64(777), out["seed"])
	require.Equal(t, "url", out["response_format"])
	require.Equal(t, true, out["async"])

	// Forbidden / style / layer / internal fields MUST NEVER be forwarded.
	for _, forbidden := range []string{
		"style",
		"style_preset",
		"custom_style",
		"skill_preset",
		"layer",
		"provider_options",
		"ratio",
		"size",
		"reference_images",
	} {
		require.NotContains(t, out, forbidden, "must not forward %s", forbidden)
	}

	// Minimal payload omits optional aspect_ratio, images, output_format, negative_prompt, seed.
	minRaw := []byte(`{"model":"muse-image-2.0","prompt":"clean porcelain vase"}`)
	minParsed, _, err := ValidateAsyncImageRequest(minRaw)
	require.NoError(t, err)
	minBuilt, err := buildOairegboxMuseImageUpstreamPayload(minRaw, minParsed, "muse-image-2.0")
	require.NoError(t, err)

	var minOut map[string]any
	require.NoError(t, json.Unmarshal(minBuilt, &minOut))
	require.Equal(t, "muse-image-2.0", minOut["model"])
	require.Equal(t, "clean porcelain vase", minOut["prompt"])
	require.Equal(t, float64(1), minOut["n"])
	require.Equal(t, "url", minOut["response_format"])
	require.Equal(t, true, minOut["async"])
	require.NotContains(t, minOut, "aspect_ratio")
	require.NotContains(t, minOut, "images")
	require.NotContains(t, minOut, "output_format")
	require.NotContains(t, minOut, "negative_prompt")
	require.NotContains(t, minOut, "seed")
}

func TestOairegboxMuseImageAsyncSubmitPollAndBillingSettlement(t *testing.T) {
	ctx := context.Background()
	groupID := int64(920)
	userID := int64(92)
	accountID := int64(921)

	t.Run("async_submit_poll_and_per_image_settlement_0_03_x_2", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 10.0})
		usageRepo := &fakeAsyncUsageLogRepo{}

		oairegboxAcc := &Account{
			ID:          accountID,
			Name:        "oairegbox-muse-img",
			Platform:    PlatformAsyncImage,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Priority:    1,
			Credentials: map[string]any{"api_key": "sk-oairegbox-img-secret"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		}
		// Put a default seedream account in the same group with higher priority (0) to verify isolation!
		defaultAcc := &Account{
			ID:          accountID + 1,
			Name:        "default-seedream",
			Platform:    PlatformAsyncImage,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Schedulable: true,
			Priority:    0,
			Credentials: map[string]any{"api_key": "sk-default-seedream"},
		}
		accRepo := newFakeAsyncAccountRepo(defaultAcc, oairegboxAcc)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Name:           "async-image-group",
					Platform:       PlatformAsyncImage,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						ImageModelPrices: map[string]*AsyncImagePricing{
							"muse-image-2.0": {
								// reference_image_price omitted (nil => free = 0)
								DefaultPrice: AsyncPricePtr(0.03),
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
				require.Equal(t, "Bearer sk-oairegbox-img-secret", req.Header.Get("Authorization"))
				switch {
				case req.Method == http.MethodPost && req.URL.String() == "https://api.oairegbox.cc/v1/images/generations":
					submitURL = req.URL.String()
					bodyBytes, err := io.ReadAll(req.Body)
					require.NoError(t, err)
					require.NoError(t, json.Unmarshal(bodyBytes, &submitPayload))
					return ntRawJSONResponse(http.StatusOK, `{"id":"muse_img_task_101","status":"queued","progress":0}`), nil
				case req.Method == http.MethodGet && req.URL.String() == "https://api.oairegbox.cc/v1/images/generations/muse_img_task_101":
					pollURLs = append(pollURLs, req.URL.String())
					pollStep++
					if pollStep == 1 {
						return ntRawJSONResponse(http.StatusOK, `{"id":"muse_img_task_101","status":"processing","progress":50}`), nil
					}
					return ntRawJSONResponse(http.StatusOK, `{
						"id": "muse_img_task_101",
						"status": "succeeded",
						"progress": 100,
						"data": [
							{"url": "https://cdn.oairegbox.cc/img/out-1.png", "size": "2048x1152"},
							{"url": "https://cdn.oairegbox.cc/img/out-2.png", "size": "2048x1152"}
						]
					}`), nil
				default:
					return ntRawJSONResponse(http.StatusNotFound, `{"error":"unexpected request"}`), nil
				}
			},
		}

		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, usageRepo, nil, upstream, nil)

		created, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
			UserID:          userID,
			APIKeyID:        8001,
			GroupID:         &groupID,
			RateMultiplier:  1.0,
			RequestEndpoint: "/v1/images/tasks",
			RawBody: []byte(`{
				"model": "muse-image-2.0",
				"prompt": "editorial fashion portrait",
				"aspect_ratio": "16:9",
				"reference_images": ["https://files.example.com/r1.png", "https://files.example.com/r2.png"],
				"n": 2,
				"output_format": "png",
				"style": "forbidden_style",
				"style_preset": "forbidden_preset"
			}`),
		})
		require.NoError(t, err)
		require.Equal(t, "https://api.oairegbox.cc/v1/images/generations", submitURL)
		require.Equal(t, "muse-image-2.0", submitPayload["model"])
		require.Equal(t, true, submitPayload["async"])
		require.Equal(t, "url", submitPayload["response_format"])
		require.Equal(t, "16:9", submitPayload["aspect_ratio"])
		require.Equal(t, float64(2), submitPayload["n"])
		require.NotContains(t, submitPayload, "style")
		require.NotContains(t, submitPayload, "style_preset")
		require.Equal(t, accountID, *created.AccountID)
		require.Equal(t, "muse_img_task_101", created.UpstreamTaskID)
		require.Equal(t, AsyncTaskStatusQueued, created.Status)
		require.Equal(t, "image_per_image", created.BillingRule)
		require.Equal(t, AsyncVideoUpstreamAdapterOairegbox, created.RequestSummary["upstream_adapter"])
		require.InDelta(t, 0.06, created.HoldAmount, 1e-9)
		require.InDelta(t, 10.0-0.06, billingRepo.balance[userID], 1e-9)
		require.InDelta(t, 0.06, billingRepo.frozen[userID], 1e-9)

		// Poll 1: processing -> in_progress
		p1, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusInProgress, p1.Status)
		require.Equal(t, 50, p1.Progress)

		// Poll 2: succeeded -> completed & settled ¥0.03 * 2 = ¥0.06
		p2, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, []string{
			"https://api.oairegbox.cc/v1/images/generations/muse_img_task_101",
			"https://api.oairegbox.cc/v1/images/generations/muse_img_task_101",
		}, pollURLs)
		require.Equal(t, AsyncTaskStatusCompleted, p2.Status)
		require.Equal(t, AsyncTaskBillingStatusSettled, p2.BillingStatus)
		require.Equal(t, "image_per_image", p2.BillingRule)
		require.InDelta(t, 0.03, p2.UnitPrice, 1e-9)
		require.InDelta(t, 0.06, p2.ActualCost, 1e-9)
		require.InDelta(t, 10.0-0.06, billingRepo.balance[userID], 1e-9)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-9)
		require.Len(t, p2.ArtifactURLs, 2)
		require.Equal(t, "https://cdn.oairegbox.cc/img/out-1.png", p2.ArtifactURLs[0].URL)
		require.Equal(t, "https://cdn.oairegbox.cc/img/out-2.png", p2.ArtifactURLs[1].URL)

		require.Len(t, usageRepo.logs, 1)
		require.Equal(t, AsyncTaskUsageRequestIDPrefix+created.TaskID, usageRepo.logs[0].RequestID)
		require.Equal(t, "muse-image-2.0", usageRepo.logs[0].Model)
		require.Equal(t, 2, usageRepo.logs[0].ImageCount)
		require.InDelta(t, 0.06, usageRepo.logs[0].TotalCost, 1e-9)
		require.InDelta(t, 0.06, usageRepo.logs[0].ActualCost, 1e-9)
		require.NotNil(t, usageRepo.logs[0].UpstreamEndpoint)
		require.Equal(t, "/v1/images/generations", *usageRepo.logs[0].UpstreamEndpoint)
	})

	t.Run("overhold_refund_and_explicit_reference_image_price_with_multiplier", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 10.0})
		acc := &Account{
			ID: accountID, Name: "oai-ref-price", Platform: PlatformAsyncImage, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-oai"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(acc)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID: groupID, Platform: PlatformAsyncImage, RateMultiplier: 1.5,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						ImageModelPrices: map[string]*AsyncImagePricing{
							"muse-image-2.0": {
								ReferenceImagePrice: AsyncPricePtr(0.01),
								DefaultPrice:        AsyncPricePtr(0.03),
							},
						},
					},
				},
			},
		}
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				if req.Method == http.MethodPost {
					return ntRawJSONResponse(http.StatusOK, `{"id":"muse_img_202","status":"queued"}`), nil
				}
				// Requested n=3, upstream returned only 1 image via top-level url field.
				return ntRawJSONResponse(http.StatusOK, `{"id":"muse_img_202","status":"completed","url":"https://cdn.oairegbox.cc/img/single.png"}`), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		// Hold: (2*0.01 + 3*0.03) * 1.5 = 0.11 * 1.5 = 0.165
		created, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       8002,
			GroupID:        &groupID,
			RateMultiplier: 1.5,
			RawBody:        []byte(`{"model":"muse-image-2.0","prompt":"ref billed","images":["https://a.com/1.png","https://a.com/2.png"],"n":3}`),
		})
		require.NoError(t, err)
		require.InDelta(t, 0.165, created.HoldAmount, 1e-9)

		// Settle: (2*0.01 + 1*0.03) * 1.5 = 0.05 * 1.5 = 0.075 (refunds 0.09)
		synced, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusCompleted, synced.Status)
		require.InDelta(t, 0.075, synced.ActualCost, 1e-9)
		require.InDelta(t, 10.0-0.075, billingRepo.balance[userID], 1e-9)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-9)
		require.Len(t, synced.ArtifactURLs, 1)
		require.Equal(t, "https://cdn.oairegbox.cc/img/single.png", synced.ArtifactURLs[0].URL)
	})

	t.Run("poll_artifact_extraction_variants_and_seedream_poll_path_unchanged", func(t *testing.T) {
		pImages := parseUpstreamPollResponse(AsyncMediaTypeImage, []byte(`{"status":"completed","images":[{"url":"https://cdn.example.com/i1.png"},{"url":"https://cdn.example.com/i2.png"}]}`))
		require.Equal(t, AsyncTaskStatusCompleted, pImages.Status)
		require.Len(t, pImages.Artifacts, 2)

		pURLs := parseUpstreamPollResponse(AsyncMediaTypeImage, []byte(`{"status":"succeeded","urls":["https://cdn.example.com/u1.png"]}`))
		require.Equal(t, AsyncTaskStatusCompleted, pURLs.Status)
		require.Len(t, pURLs.Artifacts, 1)
		require.Equal(t, "https://cdn.example.com/u1.png", pURLs.Artifacts[0].URL)

		pSingle := parseUpstreamPollResponse(AsyncMediaTypeImage, []byte(`{"url":"https://cdn.example.com/s1.png"}`))
		require.Equal(t, AsyncTaskStatusCompleted, pSingle.Status)
		require.Equal(t, 100, pSingle.Progress)
		require.Len(t, pSingle.Artifacts, 1)
		require.Equal(t, "https://cdn.example.com/s1.png", pSingle.Artifacts[0].URL)

		pathOai, err := buildUpstreamPollPath(AsyncMediaTypeImage, AsyncVideoUpstreamAdapterOairegbox, "img_123")
		require.NoError(t, err)
		require.Equal(t, "/v1/images/generations/img_123", pathOai)

		pathDefault, err := buildUpstreamPollPath(AsyncMediaTypeImage, AsyncVideoUpstreamAdapterDefault, "img_123")
		require.NoError(t, err)
		require.Equal(t, "/v1/images/tasks/img_123", pathDefault)
	})
}

func TestOairegboxMuseImageImmediateSyncFallbackAndDeliveryModes(t *testing.T) {
	ctx := context.Background()
	groupID := int64(930)
	userID := int64(93)

	for _, tc := range []struct {
		name               string
		accountMode        string
		globalMode         string
		wantFirstArtifact  string
		wantSecondArtifact string
		wantOSSPrefix      bool
	}{
		{
			name:               "passthrough_sync_fallback",
			accountMode:        AsyncArtifactDeliveryPassthrough,
			globalMode:         AsyncArtifactDeliveryModePassthrough,
			wantFirstArtifact:  "https://cdn.oairegbox.cc/sync/1.png",
			wantSecondArtifact: "https://cdn.oairegbox.cc/sync/2.png",
		},
		{
			name:               "proxy_sync_fallback",
			accountMode:        AsyncArtifactDeliveryFollowGlobal,
			globalMode:         AsyncArtifactDeliveryModeProxy,
			wantFirstArtifact:  "/v1/images/%s/content",
			wantSecondArtifact: "/v1/images/%s/content?index=1",
		},
		{
			name:          "oss_mirror_sync_fallback",
			accountMode:   AsyncArtifactDeliveryFollowGlobal,
			globalMode:    AsyncArtifactDeliveryModeOSSMirror,
			wantOSSPrefix: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			taskRepo := newMemAsyncMediaTaskRepo()
			billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 5.0})
			usageRepo := &fakeAsyncUsageLogRepo{}

			var ossPutCount int
			mediaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodGet:
					w.Header().Set("Content-Type", "image/png")
					_, _ = w.Write([]byte("fake-png-bytes"))
				case http.MethodPut:
					ossPutCount++
					w.WriteHeader(http.StatusOK)
				default:
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
			}))
			defer mediaServer.Close()

			mockClient := &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					cloned := req.Clone(req.Context())
					cloned.URL.Scheme = "http"
					cloned.URL.Host = strings.TrimPrefix(mediaServer.URL, "http://")
					return http.DefaultTransport.RoundTrip(cloned)
				}),
			}

			ossSvc, settingsSvc := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
				GlobalArtifactDeliveryMode: tc.globalMode,
				OSSEnabled:                 true,
				OSSRegion:                  "cn-hangzhou",
				OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
				OSSBucket:                  "demo-bucket",
				OSSAccessKeyID:             "LTAI5tTestAccessKey",
				OSSAccessKeySecret:         "TestSecretKey123456",
				OSSCustomDomain:            "https://cdn.my-oss.example.com",
				OSSArtifactPrefix:          "artifacts",
			})
			ossSvc.SetOSSHTTPClient(mockClient)
			ossSvc.SetDownloadHTTPClient(mockClient)

			acc := &Account{
				ID: 931, Name: "oairegbox-sync-fallback", Platform: PlatformAsyncImage, Type: AccountTypeAPIKey,
				Status: StatusActive, Schedulable: true,
				Credentials: map[string]any{"api_key": "sk-oairegbox-sync"},
				Extra: map[string]any{
					AsyncAccountConfigExtraKey: map[string]any{
						"artifact_delivery_mode": tc.accountMode,
						"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
					},
				},
			}
			accRepo := newFakeAsyncAccountRepo(acc)
			groupRepo := &fakeAsyncGroupRepo{
				groups: map[int64]*Group{
					groupID: {
						ID: groupID, Platform: PlatformAsyncImage, RateMultiplier: 1.0,
						AsyncPricingConfig: &AsyncGroupPricingConfig{
							ImageModelPrices: map[string]*AsyncImagePricing{
								"muse-image-2.0": {
									DefaultPrice: AsyncPricePtr(0.03),
								},
							},
						},
					},
				},
			}

			upstreamCalls := 0
			upstream := &fakeHTTPUpstream{
				doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
					upstreamCalls++
					require.Equal(t, http.MethodPost, req.Method)
					require.Equal(t, "https://api.oairegbox.cc/v1/images/generations", req.URL.String())
					// Upstream responds synchronously with finished data[].url and no id/status!
					return ntRawJSONResponse(http.StatusOK, `{
						"created": 1735689600,
						"data": [
							{"url": "https://cdn.oairegbox.cc/sync/1.png"},
							{"url": "https://cdn.oairegbox.cc/sync/2.png"}
						]
					}`), nil
				},
			}
			svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, settingsSvc, ossSvc, accRepo, groupRepo, nil, usageRepo, nil, upstream, nil)

			// Request n=3 (hold 0.09), upstream synchronously returns 2 images -> immediately settled at 0.06.
			created, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
				UserID:          userID,
				APIKeyID:        8010,
				GroupID:         &groupID,
				RateMultiplier:  1.0,
				RequestEndpoint: "/v1/images/generations",
				RawBody:         []byte(`{"model":"muse-image-2.0","prompt":"sync fallback test","n":3,"aspect_ratio":"1:1"}`),
			})
			require.NoError(t, err)
			require.Equal(t, 1, upstreamCalls)
			require.Equal(t, AsyncTaskStatusCompleted, created.Status)
			require.Equal(t, 100, created.Progress)
			require.Equal(t, AsyncTaskBillingStatusSettled, created.BillingStatus)
			require.NotNil(t, created.CompletedAt)
			require.InDelta(t, 0.09, created.HoldAmount, 1e-9)
			require.InDelta(t, 0.06, created.ActualCost, 1e-9)
			require.InDelta(t, 5.0-0.06, billingRepo.balance[userID], 1e-9)
			require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-9)
			require.Len(t, created.ArtifactURLs, 2)
			require.Len(t, created.UpstreamArtifactURLs, 2)

			if tc.wantOSSPrefix {
				require.Equal(t, 2, ossPutCount)
				require.True(t, strings.HasPrefix(created.ArtifactURLs[0].URL, "https://cdn.my-oss.example.com/artifacts/image/"))
				require.True(t, strings.HasPrefix(created.ArtifactURLs[1].URL, "https://cdn.my-oss.example.com/artifacts/image/"))
			} else {
				wantFirst := tc.wantFirstArtifact
				wantSecond := tc.wantSecondArtifact
				if strings.Contains(wantFirst, "%s") {
					wantFirst = fmt.Sprintf(wantFirst, created.TaskID)
					wantSecond = fmt.Sprintf(wantSecond, created.TaskID)
				}
				require.Equal(t, wantFirst, created.ArtifactURLs[0].URL)
				require.Equal(t, wantSecond, created.ArtifactURLs[1].URL)
			}

			// Immediate QueryGatewayTask returns completed artifacts without extra upstream polls.
			queried, err := svc.QueryGatewayTask(ctx, userID, AsyncMediaTypeImage, created.TaskID, true)
			require.NoError(t, err)
			require.Equal(t, 1, upstreamCalls, "already-completed sync fallback task must not trigger extra upstream poll")
			require.Equal(t, AsyncTaskStatusCompleted, queried.Status)
			require.Len(t, queried.ArtifactURLs, 2)

			require.Len(t, usageRepo.logs, 1)
			require.Equal(t, 2, usageRepo.logs[0].ImageCount)
			require.InDelta(t, 0.06, usageRepo.logs[0].ActualCost, 1e-9)
		})
	}
}

func TestOairegboxMuseImageFailureRefundAndUnpricedBlocking(t *testing.T) {
	ctx := context.Background()
	groupID := int64(940)
	userID := int64(94)

	t.Run("missing_default_price_blocked_with_400_pricing_not_configured", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			prices *AsyncGroupPricingConfig
		}{
			{
				name:   "no_group_pricing_at_all",
				prices: nil,
			},
			{
				name: "only_price_1k_and_price_2k_without_default_price",
				prices: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						"muse-image-2.0": {
							Price1K: AsyncPricePtr(0.10),
							Price2K: AsyncPricePtr(0.20),
						},
					},
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				taskRepo := newMemAsyncMediaTaskRepo()
				billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 10.0})
				acc := &Account{
					ID: 941, Platform: PlatformAsyncImage, Type: AccountTypeAPIKey,
					Status: StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "sk-oai"},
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
							ID: groupID, Platform: PlatformAsyncImage, RateMultiplier: 1.0,
							AsyncPricingConfig: tc.prices,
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

				_, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
					UserID:         userID,
					APIKeyID:       8020,
					GroupID:        &groupID,
					RateMultiplier: 1.0,
					RawBody:        []byte(`{"model":"muse-image-2.0","prompt":"blocked unpriced","n":2}`),
				})
				var valErr *AsyncMediaValidationError
				require.ErrorAs(t, err, &valErr)
				require.Equal(t, "pricing_not_configured", valErr.Code)
				require.Equal(t, 0, upstreamCalls)
				require.InDelta(t, 10.0, billingRepo.balance[userID], 1e-9)
				require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-9)
			})
		}
	})

	t.Run("default_only_account_group_rejects_muse_image_20_routing", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 10.0})
		defaultOnly := &Account{
			ID: 942, Platform: PlatformAsyncImage, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-default"},
		}
		accRepo := newFakeAsyncAccountRepo(defaultOnly)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID: groupID, Platform: PlatformAsyncImage, RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						ImageModelPrices: map[string]*AsyncImagePricing{
							"muse-image-2.0": {DefaultPrice: AsyncPricePtr(0.03)},
						},
					},
				},
			},
		}
		upstream := &fakeHTTPUpstream{
			doFn: func(_ *http.Request, _ string, _ int64) (*http.Response, error) {
				t.Fatalf("unexpected upstream call to default seedream account")
				return nil, nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		_, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       8021,
			GroupID:        &groupID,
			RateMultiplier: 1.0,
			RawBody:        []byte(`{"model":"muse-image-2.0","prompt":"must not route to seedream"}`),
		})
		require.ErrorIs(t, err, ErrAsyncMediaNoAvailableAccount)
	})

	t.Run("failed_poll_refunds_100_percent", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{userID: 20.0})
		acc := &Account{
			ID: 943, Platform: PlatformAsyncImage, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-oai-fail"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		}
		accRepo := newFakeAsyncAccountRepo(acc)
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID: groupID, Platform: PlatformAsyncImage, RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						ImageModelPrices: map[string]*AsyncImagePricing{
							"muse-image-2.0": {DefaultPrice: AsyncPricePtr(0.03)},
						},
					},
				},
			},
		}
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				if req.Method == http.MethodPost {
					return ntRawJSONResponse(http.StatusOK, `{"id":"muse_img_fail_1","status":"queued"}`), nil
				}
				return ntRawJSONResponse(http.StatusOK, `{
					"id": "muse_img_fail_1",
					"status": "failed",
					"error": {"code": "nsfw_blocked", "message": "safety filter triggered"}
				}`), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)

		created, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
			UserID:         userID,
			APIKeyID:       8022,
			GroupID:        &groupID,
			RateMultiplier: 1.0,
			RawBody:        []byte(`{"model":"muse-image-2.0","prompt":"blocked image","n":4}`),
		})
		require.NoError(t, err)
		require.InDelta(t, 0.12, created.HoldAmount, 1e-9)
		require.InDelta(t, 20.0-0.12, billingRepo.balance[userID], 1e-9)

		failed, err := svc.SyncTask(ctx, created.TaskID)
		require.NoError(t, err)
		require.Equal(t, AsyncTaskStatusFailed, failed.Status)
		require.Equal(t, AsyncTaskBillingStatusRefunded, failed.BillingStatus)
		require.Equal(t, "nsfw_blocked", failed.ErrorCode)
		require.Equal(t, "safety filter triggered", failed.ErrorMessage)
		require.InDelta(t, 0.0, failed.ActualCost, 1e-9)
		require.InDelta(t, 20.0, billingRepo.balance[userID], 1e-9)
		require.InDelta(t, 0.0, billingRepo.frozen[userID], 1e-9)
	})
}

func TestModelPlazaMuseImage20AndZeroLeakage(t *testing.T) {
	oaiImgAcc := Account{
		ID:          951,
		Name:        "oai-img-plaza",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-oai"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"upstream_adapter": AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}
	defImgAcc := Account{
		ID:          952,
		Name:        "def-img-plaza",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-def"},
	}

	accRepo := &oairegboxAdminAccountRepo{
		byGroup: map[int64][]Account{
			9501: {oaiImgAcc},
			9502: {oaiImgAcc},
			9503: {defImgAcc, oaiImgAcc},
		},
	}
	groupRepo := &oairegboxAdminGroupRepo{
		groups: map[int64]*Group{
			9501: {
				ID: 9501, Name: "muse-img-priced", Platform: PlatformAsyncImage, RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						"muse-image-2.0": {
							DefaultPrice:        AsyncPricePtr(0.03),
							ReferenceImagePrice: AsyncPricePtr(0.0),
						},
					},
				},
			},
			9502: {
				ID: 9502, Name: "muse-img-unpriced-default-nil", Platform: PlatformAsyncImage, RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						// price_1k alone does NOT satisfy muse-image-2.0 pricing (requires default_price != nil)
						"muse-image-2.0": {
							Price1K: AsyncPricePtr(0.10),
						},
					},
				},
			},
			9503: {
				ID: 9503, Name: "mixed-img-plaza", Platform: PlatformAsyncImage, RateMultiplier: 1.2,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						"seedream-5.5":   {Price1K: AsyncPricePtr(0.10), Price2K: AsyncPricePtr(0.20)},
						"muse-image-2.0": {DefaultPrice: AsyncPricePtr(0.03)},
					},
				},
			},
		},
	}

	svc := NewModelPlazaService(&oairegboxChannelRepo{}, groupRepo, accRepo, nil, nil, nil)
	groups, err := svc.ListGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, groups, 3)

	byName := make(map[string]PlazaGroup, len(groups))
	for _, g := range groups {
		byName[g.Name] = g
	}

	// 1. Oairegbox-only priced group exposes ONLY muse-image-2.0 with pricing_configured=true.
	gPriced := byName["muse-img-priced"]
	require.Len(t, gPriced.Models, 1)
	m := gPriced.Models[0]
	require.Equal(t, "muse-image-2.0", m.Name)
	require.Equal(t, AsyncMediaTypeImage, m.MediaType)
	require.Equal(t, PlatformAsyncImage, m.BillingMode)
	require.True(t, m.HasDoc)
	require.NotNil(t, m.PricingConfigured)
	require.True(t, *m.PricingConfigured)
	require.NotNil(t, m.AsyncPricing)
	require.NotNil(t, m.AsyncPricing.Image)
	require.NotNil(t, m.AsyncPricing.Image.DefaultPrice)
	require.InDelta(t, 0.03, *m.AsyncPricing.Image.DefaultPrice, 1e-9)

	// 2. Group without default_price marks muse-image-2.0 pricing_configured=false.
	gUnpriced := byName["muse-img-unpriced-default-nil"]
	require.Len(t, gUnpriced.Models, 1)
	require.Equal(t, "muse-image-2.0", gUnpriced.Models[0].Name)
	require.NotNil(t, gUnpriced.Models[0].PricingConfigured)
	require.False(t, *gUnpriced.Models[0].PricingConfigured)

	// 3. Mixed group exposes seedream-5.5 then muse-image-2.0 in catalog order.
	gMixed := byName["mixed-img-plaza"]
	require.Len(t, gMixed.Models, 2)
	require.Equal(t, "seedream-5.5", gMixed.Models[0].Name)
	require.Equal(t, "muse-image-2.0", gMixed.Models[1].Name)

	// 4. Zero leakage of adapter / internal config in serialized plaza payload.
	serialized, err := json.Marshal(groups)
	require.NoError(t, err)
	payloadStr := strings.ToLower(string(serialized))
	require.NotContains(t, payloadStr, "oairegbox")
	require.NotContains(t, payloadStr, "upstream_adapter")
	require.NotContains(t, payloadStr, "account_count")
}

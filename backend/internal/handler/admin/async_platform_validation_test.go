package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAccountHandler_CreateAsyncPlatformValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("accepts_valid_async_video_apikey_account", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewAccountHandler(stub, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.POST("/accounts", handler.Create)

		body := `{
			"name":"sdj-video-1",
			"platform":"async_video",
			"type":"apikey",
			"credentials":{"api_key":"sk-vid","base_url":"https://api.example.com"},
			"extra":{
				"async_config":{
					"artifact_delivery_mode":"follow_global",
					"video_pricing":{
						"without_video_input_price_per_sec":0.078,
						"with_video_input_price_per_sec":0.156,
						"video_input_duration_rule":"output_only"
					}
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("rejects_async_video_non_apikey_type", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewAccountHandler(stub, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.POST("/accounts", handler.Create)

		body := `{"name":"bad","platform":"async_video","type":"oauth","credentials":{"access_token":"tok"}}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects_invalid_async_config", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewAccountHandler(stub, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.POST("/accounts", handler.Create)

		body := `{"name":"bad-cfg","platform":"async_image","type":"apikey","credentials":{"api_key":"k"},"extra":{"async_config":{"image_pricing":{"price_1k":-1}}}}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestGroupHandler_CreateAsyncPlatformsAccepted(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, platform := range []string{service.PlatformAsyncVideo, service.PlatformAsyncAudio, service.PlatformAsyncImage} {
		t.Run(platform, func(t *testing.T) {
			stub := newStubAdminService()
			handler := NewGroupHandler(stub, nil, nil)
			router := gin.New()
			router.POST("/groups", handler.Create)

			body := `{"name":"group-` + platform + `","platform":"` + platform + `","rate_multiplier":1.0}`
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		})
	}

	t.Run("accepts_and_echoes_async_pricing_config_on_create_and_update", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewGroupHandler(stub, nil, nil)
		router := gin.New()
		router.POST("/groups", handler.Create)
		router.PUT("/groups/:id", handler.Update)

		createBody := `{
			"name":"video-priced",
			"platform":"async_video",
			"rate_multiplier":1.0,
			"async_pricing_config":{
				"video_pricing":{
					"without_video_input_price_per_sec":0.338,
					"with_video_input_price_per_sec":0.494,
					"video_input_duration_rule":"output_only",
					"resolution_prices":{
						"720p":{"without_video_input_price_per_sec":0.338,"with_video_input_price_per_sec":0.494}
					}
				},
				"video_model_prices":{
					"sdj-2.6-flash":{"without_video_input_price_per_sec":0.078,"with_video_input_price_per_sec":0.156,"video_input_duration_rule":"output_only"}
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(createBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), `"async_pricing_config"`)
		require.Contains(t, rec.Body.String(), `"seedance-2.6-flash"`)
		require.NotContains(t, rec.Body.String(), `"sdj-2.6-flash"`)
		require.Len(t, stub.createdGroups, 1)
		require.NotNil(t, stub.createdGroups[0].AsyncPricingConfig)

		updateBody := `{
			"name":"video-priced",
			"async_pricing_config":{
				"video_pricing":{
					"without_video_input_price_per_sec":0.5,
					"with_video_input_price_per_sec":0.9,
					"video_input_duration_rule":"output_plus_input"
				}
			}
		}`
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPut, "/groups/200", bytes.NewBufferString(updateBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), `"output_plus_input"`)
		require.Len(t, stub.updatedGroups, 1)
		require.NotNil(t, stub.updatedGroups[0].AsyncPricingConfig)
	})

	t.Run("rejects_invalid_async_pricing_config_on_create", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewGroupHandler(stub, nil, nil)
		router := gin.New()
		router.POST("/groups", handler.Create)

		badBody := `{
			"name":"video-bad",
			"platform":"async_video",
			"rate_multiplier":1.0,
			"async_pricing_config":{
				"video_pricing":{
					"without_video_input_price_per_sec":-0.1
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(badBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	})

	t.Run("accepts_and_validates_image_layer_price_on_create", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewGroupHandler(stub, nil, nil)
		router := gin.New()
		router.POST("/groups", handler.Create)

		goodBody := `{
			"name":"image-layer",
			"platform":"async_image",
			"rate_multiplier":1.0,
			"async_pricing_config":{
				"image_model_prices":{
					"seedream-5.5":{"price_1k":0.10,"price_2k":0.20,"layer_price":0.04}
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(goodBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), `"layer_price":0.04`)

		badBody := `{
			"name":"image-layer-bad",
			"platform":"async_image",
			"rate_multiplier":1.0,
			"async_pricing_config":{
				"image_model_prices":{
					"seedream-5.5":{"layer_price":-0.01}
				}
			}
		}`
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(badBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	})
}

func TestAccountHandler_CreateAsyncDeliveryModeOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := newStubAdminService()
	handler := NewAccountHandler(stub, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	router := gin.New()
	router.POST("/accounts", handler.Create)

	body := `{
		"name":"sdj-clean-1",
		"platform":"async_video",
		"type":"apikey",
		"credentials":{"api_key":"sk-vid","base_url":"https://api.example.com"},
		"extra":{"async_config":{"artifact_delivery_mode":"passthrough"}}
	}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestGroupHandler_GetGroupAsyncModels_Contract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := newStubAdminService()
	stub.getGroupAsyncModelsFn = func(_ context.Context, groupID int64) (*service.AsyncGroupAccountModelsResult, error) {
		return &service.AsyncGroupAccountModelsResult{
			GroupID:      groupID,
			Platform:     service.PlatformAsyncVideo,
			AccountCount: 2,
			Models: []service.AsyncGroupAccountModelItem{
				{
					Model:               "seedance-2.0",
					UpstreamModel:       "sdj-2.0",
					AccountCount:        2,
					AccountNames:        []string{"acc-1", "acc-2"},
					Resolutions:         []string{"480p", "720p", "1080p", "4k"},
					DefaultDurationRule: service.VideoInputDurationRuleOutputOnly,
				},
			},
		}, nil
	}
	handler := NewGroupHandler(stub, nil, nil)
	router := gin.New()
	router.GET("/api/v1/admin/groups/:id/async-models", handler.GetGroupAsyncModels)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/12/async-models", nil)
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var payload struct {
		Code int                                   `json:"code"`
		Data service.AsyncGroupAccountModelsResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.Equal(t, 0, payload.Code)
	require.Equal(t, int64(12), payload.Data.GroupID)
	require.Equal(t, service.PlatformAsyncVideo, payload.Data.Platform)
	require.Equal(t, 2, payload.Data.AccountCount)
	require.Len(t, payload.Data.Models, 1)
	require.Equal(t, "seedance-2.0", payload.Data.Models[0].Model)
	require.Equal(t, "sdj-2.0", payload.Data.Models[0].UpstreamModel)
	require.Equal(t, 2, payload.Data.Models[0].AccountCount)
	require.Equal(t, []string{"acc-1", "acc-2"}, payload.Data.Models[0].AccountNames)
	require.Equal(t, []string{"480p", "720p", "1080p", "4k"}, payload.Data.Models[0].Resolutions)
	require.Equal(t, "output_only", payload.Data.Models[0].DefaultDurationRule)

	// Invalid group id returns 400
	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/0/async-models", nil)
	router.ServeHTTP(recBad, reqBad)
	require.Equal(t, http.StatusBadRequest, recBad.Code)
}

func TestAccountAndGroupHandler_NewtokenAdapterAndPerTokenPricingRoundtrip(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("account_create_accepts_newtoken_adapter_and_rejects_invalid_adapter", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewAccountHandler(stub, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.POST("/accounts", handler.Create)

		goodBody := `{
			"name":"newtoken-video-1",
			"platform":"async_video",
			"type":"apikey",
			"credentials":{"api_key":"sk-nt","base_url":"https://api.newtoken.club"},
			"extra":{
				"async_config":{
					"artifact_delivery_mode":"follow_global",
					"upstream_adapter":"newtoken"
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(goodBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Len(t, stub.createdAccounts, 1)
		asyncCfgMap, ok := stub.createdAccounts[0].Extra[service.AsyncAccountConfigExtraKey].(map[string]any)
		require.True(t, ok)
		require.Equal(t, service.AsyncVideoUpstreamAdapterNewtoken, asyncCfgMap["upstream_adapter"])

		oairegboxBody := `{
			"name":"oairegbox-muse-1",
			"platform":"async_video",
			"type":"apikey",
			"credentials":{"api_key":"sk-oairegbox"},
			"extra":{
				"async_config":{
					"artifact_delivery_mode":"follow_global",
					"upstream_adapter":"oairegbox"
				}
			}
		}`
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(oairegboxBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Len(t, stub.createdAccounts, 2)
		oaiCfgMap, ok := stub.createdAccounts[1].Extra[service.AsyncAccountConfigExtraKey].(map[string]any)
		require.True(t, ok)
		require.Equal(t, service.AsyncVideoUpstreamAdapterOairegbox, oaiCfgMap["upstream_adapter"])

		badBody := `{
			"name":"bad-adapter",
			"platform":"async_video",
			"type":"apikey",
			"credentials":{"api_key":"sk-nt"},
			"extra":{
				"async_config":{
					"upstream_adapter":"unknown_vendor"
				}
			}
		}`
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(badBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	})

	t.Run("group_create_and_update_preserve_per_token_pricing_fields", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewGroupHandler(stub, nil, nil)
		router := gin.New()
		router.POST("/groups", handler.Create)
		router.PUT("/groups/:id", handler.Update)

		createBody := `{
			"name":"seedance-newtoken-group",
			"platform":"async_video",
			"rate_multiplier":1.0,
			"async_pricing_config":{
				"video_model_prices":{
					"doubao-seedance-2-5-260628":{
						"billing_mode":"per_token",
						"without_video_input_price_per_million_tokens":70,
						"with_video_input_price_per_million_tokens":42,
						"resolution_prices":{
							"4k":{
								"without_video_input_price_per_million_tokens":31,
								"with_video_input_price_per_million_tokens":19
							}
						}
					}
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(createBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), `"seedance-2.5"`)
		require.Contains(t, rec.Body.String(), `"billing_mode":"per_token"`)
		require.Contains(t, rec.Body.String(), `"without_video_input_price_per_million_tokens":70`)
		require.Contains(t, rec.Body.String(), `"with_video_input_price_per_million_tokens":42`)
		require.Contains(t, rec.Body.String(), `"without_video_input_price_per_million_tokens":31`)
		require.Contains(t, rec.Body.String(), `"with_video_input_price_per_million_tokens":19`)

		updateBody := `{
			"name":"seedance-newtoken-group",
			"async_pricing_config":{
				"video_model_prices":{
					"seedance-2.6-flash":{
						"billing_mode":"per_token",
						"without_video_input_price_per_million_tokens":28,
						"with_video_input_price_per_million_tokens":17
					}
				}
			}
		}`
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPut, "/groups/200", bytes.NewBufferString(updateBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), `"seedance-2.6-flash"`)
		require.Contains(t, rec.Body.String(), `"billing_mode":"per_token"`)
		require.Contains(t, rec.Body.String(), `"without_video_input_price_per_million_tokens":28`)
	})
}

type asyncVideoAccountRepoStub struct {
	service.AdminAccountRepository
	stored *service.Account
}

func (r *asyncVideoAccountRepoStub) GetByID(_ context.Context, id int64) (*service.Account, error) {
	if r.stored == nil || r.stored.ID != id {
		return nil, service.ErrAccountNotFound
	}
	cp := *r.stored
	return &cp, nil
}

func (r *asyncVideoAccountRepoStub) Update(_ context.Context, acc *service.Account) error {
	cp := *acc
	r.stored = &cp
	return nil
}

func (r *asyncVideoAccountRepoStub) UpdateWithAccountBillingSettings(_ context.Context, acc *service.Account, _ service.AccountBillingSettingsUpdate) error {
	cp := *acc
	r.stored = &cp
	return nil
}

func TestAccountHandler_CreateAndUpdateAsyncVideoModelResolutions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("create_normalizes_valid_and_rejects_invalid_model_resolutions", func(t *testing.T) {
		stub := newStubAdminService()
		handler := NewAccountHandler(stub, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.POST("/accounts", handler.Create)

		goodBody := `{
			"name":"seedance-res-create",
			"platform":"async_video",
			"type":"apikey",
			"credentials":{"api_key":"sk-nt","base_url":"https://api.example.com"},
			"extra":{
				"async_config":{
					"artifact_delivery_mode":"follow_global",
					"upstream_adapter":"newtoken",
					"model_resolutions":{
						"doubao-seedance-2-6-261215":["4K","720p","4k"],
						"sdj-2.6-flash":["1080P","480p","720p","480P"]
					}
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(goodBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Len(t, stub.createdAccounts, 1)

		cfg, err := service.ParseAndNormalizeAsyncAccountConfig(service.PlatformAsyncVideo, stub.createdAccounts[0].Extra[service.AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.Equal(t, map[string][]string{
			"seedance-2.6":       {"720p", "4k"},
			"seedance-2.6-flash": {"480p", "720p", "1080p"},
		}, cfg.ModelResolutions)

		// Single 480p resolution on seedance-2.6-flash is also valid
		good480OnlyBody := `{"name":"good-flash-480p","platform":"async_video","type":"apikey","credentials":{"api_key":"k"},"extra":{"async_config":{"model_resolutions":{"seedance-2.6-flash":["480p"]}}}}`
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(good480OnlyBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Len(t, stub.createdAccounts, 2)
		cfg480Only, err := service.ParseAndNormalizeAsyncAccountConfig(service.PlatformAsyncVideo, stub.createdAccounts[1].Extra[service.AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.Equal(t, map[string][]string{
			"seedance-2.6-flash": {"480p"},
		}, cfg480Only.ModelResolutions)

		for _, badBody := range []string{
			// Empty resolution slice
			`{"name":"bad-empty","platform":"async_video","type":"apikey","credentials":{"api_key":"k"},"extra":{"async_config":{"model_resolutions":{"seedance-2.6":[]}}}}`,
			// Unsupported 480p on seedance-2.6
			`{"name":"bad-26-480p","platform":"async_video","type":"apikey","credentials":{"api_key":"k"},"extra":{"async_config":{"model_resolutions":{"seedance-2.6":["480p"]}}}}`,
			// Unsupported 4k on seedance-2.6-flash
			`{"name":"bad-4k","platform":"async_video","type":"apikey","credentials":{"api_key":"k"},"extra":{"async_config":{"model_resolutions":{"seedance-2.6-flash":["720p","4k"]}}}}`,
		} {
			rec = httptest.NewRecorder()
			req = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(badBody))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, badBody+": "+rec.Body.String())
		}
	})

	t.Run("update_normalizes_valid_and_rejects_invalid_model_resolutions", func(t *testing.T) {
		accRepo := &asyncVideoAccountRepoStub{
			stored: &service.Account{
				ID:          42,
				Name:        "seedance-res-update",
				Platform:    service.PlatformAsyncVideo,
				Type:        service.AccountTypeAPIKey,
				Status:      service.StatusActive,
				Schedulable: true,
				Credentials: map[string]any{"api_key": "sk-vid", "base_url": "https://api.example.com"},
				Extra: map[string]any{
					service.AsyncAccountConfigExtraKey: map[string]any{
						"artifact_delivery_mode": service.AsyncArtifactDeliveryFollowGlobal,
						"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
					},
				},
			},
		}
		realAdminSvc := service.NewAdminService(
			nil, nil, nil, accRepo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		)
		handler := NewAccountHandler(realAdminSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.PUT("/accounts/:id", handler.Update)

		// Valid update normalizes alias and orders resolutions
		goodUpdate := `{
			"extra":{
				"async_config":{
					"artifact_delivery_mode":"passthrough",
					"upstream_adapter":"newtoken",
					"model_resolutions":{
						"sdj-2.5":["4k","480P","720p"],
						"doubao-seedance-2-6-flash-261215":["1080p","480P"]
					}
				}
			}
		}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/accounts/42", bytes.NewBufferString(goodUpdate))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		cfg, err := service.ParseAndNormalizeAsyncAccountConfig(service.PlatformAsyncVideo, accRepo.stored.Extra[service.AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.Equal(t, map[string][]string{
			"seedance-2.5":       {"480p", "720p", "4k"},
			"seedance-2.6-flash": {"480p", "1080p"},
		}, cfg.ModelResolutions)

		// Invalid updates rejected with 400 and do not overwrite stored config
		for _, badUpdate := range []string{
			`{"extra":{"async_config":{"model_resolutions":{"seedance-2.5":[]}}}}`,
			`{"extra":{"async_config":{"model_resolutions":{"seedance-2.6-flash":["4k"]}}}}`,
			`{"extra":{"async_config":{"model_resolutions":{"seedream-5.5":["1K"]}}}}`,
		} {
			rec = httptest.NewRecorder()
			req = httptest.NewRequest(http.MethodPut, "/accounts/42", bytes.NewBufferString(badUpdate))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, badUpdate+": "+rec.Body.String())
		}

		// Stored config remained intact after rejected updates
		cfgAfter, err := service.ParseAndNormalizeAsyncAccountConfig(service.PlatformAsyncVideo, accRepo.stored.Extra[service.AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.Equal(t, []string{"480p", "720p", "4k"}, cfgAfter.EffectiveModelResolutions("seedance-2.5"))
		require.Equal(t, []string{"480p", "1080p"}, cfgAfter.EffectiveModelResolutions("seedance-2.6-flash"))
	})
}

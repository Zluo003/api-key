package service

import (
	"math"
	"net/http"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestNormalizeAsyncAccountExtra(t *testing.T) {
	extra, err := NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		"async_config": map[string]any{
			"artifact_delivery_mode": "passthrough",
			"video_pricing": map[string]any{
				"without_video_input_price_per_sec": 0.1,
				"with_video_input_price_per_sec":    0.2,
				"video_input_duration_rule":         "output_plus_input",
				"resolution_prices": map[string]any{
					"720P": map[string]any{
						"without_video_input_price_per_sec": 0.078,
						"with_video_input_price_per_sec":    0.156,
					},
					"4K": map[string]any{
						"without_video_input_price_per_sec": 1.95,
					},
				},
			},
		},
	})
	require.NoError(t, err)
	cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncVideo, extra[AsyncAccountConfigExtraKey])
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryPassthrough, cfg.ArtifactDeliveryMode)
	require.NotNil(t, cfg.VideoPricing)
	require.Nil(t, cfg.AudioPricing)
	require.Nil(t, cfg.ImagePricing)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, cfg.VideoPricing.VideoInputDurationRule)
	require.Contains(t, cfg.VideoPricing.ResolutionPrices, "720p")
	require.Contains(t, cfg.VideoPricing.ResolutionPrices, "4k")

	// Delivery-mode-only config (no pricing fields) saves cleanly without injecting zeroed pricing blocks
	for _, platform := range []string{PlatformAsyncVideo, PlatformAsyncAudio, PlatformAsyncImage} {
		for _, mode := range []string{AsyncArtifactDeliveryFollowGlobal, AsyncArtifactDeliveryPassthrough} {
			cleanExtra, cleanErr := NormalizeAsyncAccountExtra(platform, map[string]any{
				"async_config": map[string]any{
					"artifact_delivery_mode": mode,
				},
			})
			require.NoError(t, cleanErr)
			cfgMap, ok := cleanExtra[AsyncAccountConfigExtraKey].(map[string]any)
			require.True(t, ok)
			require.Equal(t, mode, cfgMap["artifact_delivery_mode"])
			require.NotContains(t, cfgMap, "video_pricing")
			require.NotContains(t, cfgMap, "audio_pricing")
			require.NotContains(t, cfgMap, "image_pricing")
		}
	}

	// Rejects invalid delivery mode, negative price, invalid duration rule, unknown resolution
	_, err = NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		"async_config": map[string]any{"artifact_delivery_mode": "invalid"},
	})
	require.Error(t, err)

	_, err = NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		"async_config": map[string]any{
			"video_pricing": map[string]any{"without_video_input_price_per_sec": -0.01},
		},
	})
	require.Error(t, err)

	_, err = NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		"async_config": map[string]any{
			"video_pricing": map[string]any{"video_input_duration_rule": "bogus"},
		},
	})
	require.Error(t, err)

	_, err = NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		"async_config": map[string]any{
			"video_pricing": map[string]any{
				"resolution_prices": map[string]any{
					"8k": map[string]any{"without_video_input_price_per_sec": 1.0},
				},
			},
		},
	})
	require.Error(t, err)
}

func TestAsyncVideoPricingAndBilling(t *testing.T) {
	pricing := &AsyncVideoPricing{
		WithoutVideoInputPricePerSec: float64Ptr(0.10),
		WithVideoInputPricePerSec:    float64Ptr(0.20),
		VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
		ResolutionPrices: map[string]VideoResolutionPricing{
			"720p": {
				WithoutVideoInputPricePerSec: float64Ptr(0.078),
				WithVideoInputPricePerSec:    float64Ptr(0.156),
			},
			"1080p": {
				WithoutVideoInputPricePerSec: float64Ptr(0.351),
				WithVideoInputPricePerSec:    float64Ptr(0.689),
			},
			"4k": {
				WithoutVideoInputPricePerSec: float64Ptr(1.95),
			},
		},
	}

	// Resolution-specific overrides
	require.InDelta(t, 0.078, pricing.ResolveVideoUnitPrice("720p", false), 1e-9)
	require.InDelta(t, 0.156, pricing.ResolveVideoUnitPrice("720p", true), 1e-9)
	require.InDelta(t, 0.689, pricing.ResolveVideoUnitPrice("1080p", true), 1e-9)
	// Missing with-video override on 4k inherits default WithVideoInputPricePerSec
	require.InDelta(t, 0.20, pricing.ResolveVideoUnitPrice("4k", true), 1e-9)
	// Missing resolution (480p) falls back to default
	require.InDelta(t, 0.10, pricing.ResolveVideoUnitPrice("480p", false), 1e-9)

	// Unconfigured vs explicit zero distinction
	resOnly := &AsyncVideoPricing{
		ResolutionPrices: map[string]VideoResolutionPricing{
			"720p": {WithoutVideoInputPricePerSec: float64Ptr(0.0)},
		},
	}
	p720, ok720 := resOnly.LookupVideoUnitPrice("720p", false)
	require.True(t, ok720)
	require.InDelta(t, 0.0, p720, 1e-9)
	_, ok720With := resOnly.LookupVideoUnitPrice("720p", true)
	require.False(t, ok720With)
	_, ok4k := resOnly.LookupVideoUnitPrice("4k", false)
	require.False(t, ok4k)

	// output_only: 5s output + 4.67s ref video => 5 billing seconds
	require.Equal(t, 5, CalculateVideoBillingSeconds(5, 4.67, true, VideoInputDurationRuleOutputOnly))
	// output_plus_input (HappyWan example: 2.25 + 2.42 = 4.67 -> round=5; 5 + 5 = 10s)
	require.Equal(t, 10, CalculateVideoBillingSeconds(5, 2.25+2.42, true, VideoInputDurationRuleOutputPlusInput))
	// output_plus_input without video input => 5s
	require.Equal(t, 5, CalculateVideoBillingSeconds(5, 4.67, false, VideoInputDurationRuleOutputPlusInput))

	res := CalculateVideoCost(pricing, "seedance-2.6-flash", "1080p", 8, 12.4, true, 1.5)
	require.Equal(t, 8, res.BillingSeconds)
	require.InDelta(t, 0.689, res.UnitPrice, 1e-9)
	require.InDelta(t, 5.512, res.BaseCost, 1e-8)
	require.InDelta(t, 8.268, res.ActualCost, 1e-8)
}

func TestAsyncAudioPricingAndBilling(t *testing.T) {
	pricing := &AsyncAudioPricing{
		WithoutVideoInputPricePerSec: float64Ptr(0.02),
		WithVideoInputPricePerSec:    float64Ptr(0.05),
	}
	require.Equal(t, 14, CalculateAudioBillingSeconds(13.06))
	require.Equal(t, 10, CalculateAudioBillingSeconds(10.0))
	require.Equal(t, 0, CalculateAudioBillingSeconds(0))

	r1 := CalculateAudioCost(pricing, 13.06, false, 1.0)
	require.Equal(t, 14, r1.BillingSeconds)
	require.InDelta(t, 0.28, r1.ActualCost, 1e-8)

	r2 := CalculateAudioCost(pricing, 13.06, true, 1.2)
	require.Equal(t, 14, r2.BillingSeconds)
	require.InDelta(t, 0.70, r2.BaseCost, 1e-8)
	require.InDelta(t, 0.84, r2.ActualCost, 1e-8)
}

func TestAsyncImagePricingAndBilling(t *testing.T) {
	pricing := &AsyncImagePricing{
		ReferenceImagePrice: float64Ptr(0.01),
		Price1K:             float64Ptr(0.05),
		Price2K:             float64Ptr(0.12),
		DefaultPrice:        float64Ptr(0.08),
	}

	// P = 1366*768 = 1,049,088 <= 2,601,123 -> 1K tier
	require.InDelta(t, 0.05, ResolveImageOutputUnitPrice(pricing, "1366x768"), 1e-9)
	// Exact boundary P = 2,601,123 -> 1K tier; 2048x2048 = 4,194,304 -> 2K tier
	require.InDelta(t, 0.12, ResolveImageOutputUnitPrice(pricing, "2048x2048"), 1e-9)
	// Unknown / empty size -> DefaultPrice
	require.InDelta(t, 0.08, ResolveImageOutputUnitPrice(pricing, ""), 1e-9)

	// 2 reference images + 1 1K layer + 1 2K layer + 1 unknown size
	cost := CalculateImageCost(pricing, 2, []string{"1366x768", "2048x2048", ""}, 1.5)
	// input: 0.02, output: 0.05 + 0.12 + 0.08 = 0.25, base = 0.27, actual = 0.405
	require.InDelta(t, 0.02, cost.InputCost, 1e-8)
	require.InDelta(t, 0.25, cost.OutputCost, 1e-8)
	require.InDelta(t, 0.27, cost.BaseCost, 1e-8)
	require.InDelta(t, 0.405, cost.ActualCost, 1e-8)

	// Layer hold estimation defaults to 8 layers when layerMaxCount == 0 (legacy fallback without layer_price)
	hold := EstimateImageHoldCost(pricing, 1, "1K", 1, true, 0, 1.0)
	require.InDelta(t, 0.01+8*0.05, hold, 1e-8)
}

func TestAsyncImageLayerPricingValidationAndBilling(t *testing.T) {
	t.Run("account_config_normalizes_and_validates_layer_price", func(t *testing.T) {
		extra, err := NormalizeAsyncAccountExtra(PlatformAsyncImage, map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"image_pricing": map[string]any{
					"reference_image_price": 0.01,
					"price_1k":              0.05,
					"price_2k":              0.12,
					"default_price":         0.08,
					"layer_price":           0.03,
				},
			},
		})
		require.NoError(t, err)
		cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncImage, extra[AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.NotNil(t, cfg.ImagePricing)
		require.NotNil(t, cfg.ImagePricing.LayerPrice)
		require.InDelta(t, 0.03, *cfg.ImagePricing.LayerPrice, 1e-9)

		// Explicit 0 is allowed and preserved
		zeroExtra, err := NormalizeAsyncAccountExtra(PlatformAsyncImage, map[string]any{
			"async_config": map[string]any{
				"image_pricing": map[string]any{
					"layer_price": 0,
				},
			},
		})
		require.NoError(t, err)
		zeroCfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncImage, zeroExtra[AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.NotNil(t, zeroCfg.ImagePricing)
		require.NotNil(t, zeroCfg.ImagePricing.LayerPrice)
		require.InDelta(t, 0.0, *zeroCfg.ImagePricing.LayerPrice, 1e-9)

		// Negative layer_price rejected
		_, err = NormalizeAsyncAccountExtra(PlatformAsyncImage, map[string]any{
			"async_config": map[string]any{
				"image_pricing": map[string]any{
					"layer_price": -0.01,
				},
			},
		})
		require.Error(t, err)

		// NaN / Inf layer_price rejected
		err = normalizeAndValidateAsyncImagePricing(&AsyncImagePricing{LayerPrice: float64Ptr(math.NaN())})
		require.Error(t, err)
		err = normalizeAndValidateAsyncImagePricing(&AsyncImagePricing{LayerPrice: float64Ptr(math.Inf(1))})
		require.Error(t, err)
	})

	t.Run("lookup_layer_unit_price_priority_and_fallback", func(t *testing.T) {
		// Nil pricing -> unconfigured
		_, ok := LookupImageLayerUnitPrice(nil, "1K")
		require.False(t, ok)

		// LayerPrice only (no pixel tiers)
		layerOnly := &AsyncImagePricing{LayerPrice: float64Ptr(0.04)}
		unit, ok := LookupImageLayerUnitPrice(layerOnly, "2K")
		require.True(t, ok)
		require.InDelta(t, 0.04, unit, 1e-9)
		_, okNormal := LookupImageOutputUnitPrice(layerOnly, "2K")
		require.False(t, okNormal, "standard image output must not use layer_price")

		// LayerPrice takes strict precedence over price_1k/price_2k/default_price (including explicit 0)
		explicitZeroLayer := &AsyncImagePricing{
			Price1K:      float64Ptr(0.05),
			Price2K:      float64Ptr(0.12),
			DefaultPrice: float64Ptr(0.08),
			LayerPrice:   float64Ptr(0.0),
		}
		unit, ok = LookupImageLayerUnitPrice(explicitZeroLayer, "2K")
		require.True(t, ok)
		require.InDelta(t, 0.0, unit, 1e-9)

		// Both pixel tiers and non-zero layer_price configured
		both := &AsyncImagePricing{
			ReferenceImagePrice: float64Ptr(0.01),
			Price1K:             float64Ptr(0.05),
			Price2K:             float64Ptr(0.12),
			DefaultPrice:        float64Ptr(0.08),
			LayerPrice:          float64Ptr(0.03),
		}
		unit, ok = LookupImageLayerUnitPrice(both, "2048x2048")
		require.True(t, ok)
		require.InDelta(t, 0.03, unit, 1e-9)
		// Standard generation still uses pixel tiers
		normal2k, ok := LookupImageOutputUnitPrice(both, "2048x2048")
		require.True(t, ok)
		require.InDelta(t, 0.12, normal2k, 1e-9)

		// Legacy fallback when LayerPrice is nil
		legacy := &AsyncImagePricing{Price1K: float64Ptr(0.05)}
		unit, ok = LookupImageLayerUnitPrice(legacy, "1K")
		require.True(t, ok)
		require.InDelta(t, 0.05, unit, 1e-9)
		_, ok = LookupImageLayerUnitPrice(legacy, "2K")
		require.False(t, ok)
	})

	t.Run("hold_and_settlement_billing_with_layer_price", func(t *testing.T) {
		pricing := &AsyncImagePricing{
			ReferenceImagePrice: float64Ptr(0.01),
			Price1K:             float64Ptr(0.10),
			Price2K:             float64Ptr(0.20),
			DefaultPrice:        float64Ptr(0.30),
			LayerPrice:          float64Ptr(0.03),
		}

		// Layer hold with omitted layer_max_count defaults to 8 layers: (1*0.01 + 8*0.03) * 1.5 = 0.375
		holdDefault := EstimateImageHoldCost(pricing, 1, "2K", 1, true, 0, 1.5)
		require.InDelta(t, 0.375, holdDefault, 1e-8)

		// Layer hold with explicit layer_max_count=5: (1*0.01 + 5*0.03) * 1.0 = 0.16
		holdExplicit := EstimateImageHoldCost(pricing, 1, "2K", 1, true, 5, 1.0)
		require.InDelta(t, 0.16, holdExplicit, 1e-8)

		// Layer settlement uses actual layer count * layer_price regardless of per-layer dimensions
		settled := CalculateImageCostWithLayer(pricing, 1, []string{"1024x1024", "2048x2048", "4096x2160"}, true, 1.5)
		require.Equal(t, 3, settled.OutputCount)
		require.InDelta(t, 0.01, settled.InputCost, 1e-8)
		require.InDelta(t, 0.09, settled.OutputCost, 1e-8)
		require.InDelta(t, 0.10, settled.BaseCost, 1e-8)
		require.InDelta(t, 0.15, settled.ActualCost, 1e-8)

		// Non-layer hold & settlement still use pixel tiers (unaffected by layer_price)
		normalHold := EstimateImageHoldCost(pricing, 1, "2K", 2, false, 0, 1.0)
		require.InDelta(t, 0.01+2*0.20, normalHold, 1e-8)
		normalSettled := CalculateImageCost(pricing, 1, []string{"1024x1024", "2048x2048"}, 1.0)
		require.InDelta(t, 0.01+0.10+0.20, normalSettled.ActualCost, 1e-8)
	})
}

func TestNormalizeAsyncAccountExtra_UpstreamAdapter(t *testing.T) {
	// 1. async_video accepts empty / default / legacy "maitoken" (normalized to "default"), "newtoken", and "oairegbox"
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"", AsyncVideoUpstreamAdapterDefault},
		{"default", AsyncVideoUpstreamAdapterDefault},
		{" DEFAULT ", AsyncVideoUpstreamAdapterDefault},
		{"maitoken", AsyncVideoUpstreamAdapterDefault},
		{"newtoken", AsyncVideoUpstreamAdapterNewtoken},
		{" NewToken ", AsyncVideoUpstreamAdapterNewtoken},
		{"oairegbox", AsyncVideoUpstreamAdapterOairegbox},
		{" Oairegbox ", AsyncVideoUpstreamAdapterOairegbox},
	} {
		extra, err := NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
				"upstream_adapter":       tc.raw,
			},
		})
		require.NoError(t, err, tc.raw)
		cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncVideo, extra[AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.Equal(t, tc.want, cfg.UpstreamAdapter)
		require.Equal(t, tc.want, cfg.EffectiveUpstreamAdapter())
	}

	// 2. async_image accepts empty / default / legacy "maitoken" (normalized to "default") and "oairegbox",
	// and rejects "newtoken" with 400 INVALID_ASYNC_ACCOUNT_CONFIG.
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"", AsyncVideoUpstreamAdapterDefault},
		{"default", AsyncVideoUpstreamAdapterDefault},
		{" DEFAULT ", AsyncVideoUpstreamAdapterDefault},
		{"maitoken", AsyncVideoUpstreamAdapterDefault},
		{"oairegbox", AsyncVideoUpstreamAdapterOairegbox},
		{" Oairegbox ", AsyncVideoUpstreamAdapterOairegbox},
	} {
		extra, err := NormalizeAsyncAccountExtra(PlatformAsyncImage, map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
				"upstream_adapter":       tc.raw,
			},
		})
		require.NoError(t, err, tc.raw)
		cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncImage, extra[AsyncAccountConfigExtraKey])
		require.NoError(t, err)
		require.Equal(t, tc.want, cfg.UpstreamAdapter)
		require.Equal(t, tc.want, cfg.EffectiveUpstreamAdapter())
	}
	_, err := NormalizeAsyncAccountExtra(PlatformAsyncImage, map[string]any{
		"async_config": map[string]any{
			"upstream_adapter": AsyncVideoUpstreamAdapterNewtoken,
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "upstream_adapter")

	// 3. async_audio auto-clears upstream_adapter to ""
	for _, adapter := range []string{AsyncVideoUpstreamAdapterDefault, AsyncVideoUpstreamAdapterNewtoken, AsyncVideoUpstreamAdapterOairegbox} {
		extra, err := NormalizeAsyncAccountExtra(PlatformAsyncAudio, map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       adapter,
			},
		})
		require.NoError(t, err, "%s/%s", PlatformAsyncAudio, adapter)
		cfgMap, ok := extra[AsyncAccountConfigExtraKey].(map[string]any)
		require.True(t, ok)
		require.NotContains(t, cfgMap, "upstream_adapter")
		cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncAudio, cfgMap)
		require.NoError(t, err)
		require.Equal(t, "", cfg.UpstreamAdapter)
	}

	// 4. Invalid upstream_adapter value rejected with 400 INVALID_ASYNC_ACCOUNT_CONFIG
	_, err = NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		"async_config": map[string]any{
			"upstream_adapter": "unsupported_vendor",
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "upstream_adapter")
}

func TestAsyncVideoPerTokenPricingCalculation(t *testing.T) {
	pricing := &AsyncVideoPricing{
		BillingMode:                            VideoBillingModePerToken,
		WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(70),
		WithVideoInputPricePerMillionTokens:    AsyncPricePtr(42),
		ResolutionPrices: map[string]VideoResolutionPricing{
			"4k": {
				WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(31),
				WithVideoInputPricePerMillionTokens:    AsyncPricePtr(19),
			},
		},
	}

	p720NoVid, ok := pricing.LookupVideoTokenUnitPrice("720p", false)
	require.True(t, ok)
	require.InDelta(t, 70.0, p720NoVid, 1e-9)

	p720WithVid, ok := pricing.LookupVideoTokenUnitPrice("720p", true)
	require.True(t, ok)
	require.InDelta(t, 42.0, p720WithVid, 1e-9)

	p4kNoVid, ok := pricing.LookupVideoTokenUnitPrice("4k", false)
	require.True(t, ok)
	require.InDelta(t, 31.0, p4kNoVid, 1e-9)

	// Conservative hold token estimates across resolutions
	require.Equal(t, int64(55000), EstimateVideoHoldTokens("480p", 5, 0))
	require.Equal(t, int64(110000), EstimateVideoHoldTokens("720p", 5, 0))
	require.Equal(t, int64(245000), EstimateVideoHoldTokens("1080p", 5, 0))
	require.Equal(t, int64(980000), EstimateVideoHoldTokens("4k", 5, 0))
	require.Equal(t, int64(220000), EstimateVideoHoldTokens("720p", 5, 5))

	// Exact settlement: 93366 tokens at 70 CNY/1M * 1.0 = 6.53562 CNY
	cost := CalculateVideoTokenCost(pricing, "720p", 93366, false, 1.0)
	require.Equal(t, VideoBillingModePerToken, cost.BillingRule)
	require.Equal(t, int64(93366), cost.TotalTokens)
	require.InDelta(t, 70.0, cost.UnitPrice, 1e-9)
	require.InDelta(t, 6.53562, cost.BaseCost, 1e-8)
	require.InDelta(t, 6.53562, cost.ActualCost, 1e-8)
}

func TestNormalizeAsyncAccountExtra_ModelResolutions(t *testing.T) {
	// 1. Valid normalization: alias keys, canonical precedence, casing/spaces, dedupe, and spec order (480p -> 720p -> 1080p -> 4k)
	extra, err := NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		AsyncAccountConfigExtraKey: map[string]any{
			"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
			"model_resolutions": map[string]any{
				"SDJ-2.6":                    []string{"4k"},
				"seedance-2.6":               []string{" 4K ", "720P", "4k"},
				"doubao-seedance-2-5-260628": []string{"1080P", "480p", "1080p", "720p"},
				"sdj-2.6-flash":              []string{"1080p", "480P", "720p"},
			},
		},
	})
	require.NoError(t, err)

	cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncVideo, extra[AsyncAccountConfigExtraKey])
	require.NoError(t, err)
	require.Equal(t, map[string][]string{
		"seedance-2.6":       {"720p", "4k"},
		"seedance-2.5":       {"480p", "720p", "1080p"},
		"seedance-2.6-flash": {"480p", "720p", "1080p"},
	}, cfg.ModelResolutions)

	// Verify effective resolutions & alias lookup
	require.Equal(t, []string{"720p", "4k"}, cfg.EffectiveModelResolutions("seedance-2.6"))
	require.Equal(t, []string{"720p", "4k"}, cfg.EffectiveModelResolutions("doubao-seedance-2-6-261215"))
	require.Equal(t, []string{"480p", "720p", "1080p"}, cfg.EffectiveModelResolutions("seedance-2.6-flash"))
	require.Equal(t, []string{"480p", "720p", "1080p"}, cfg.EffectiveModelResolutions("doubao-seedance-2-6-flash-261215"))
	require.True(t, cfg.IsModelResolutionSupported("seedance-2.6-flash", "480p"))
	require.False(t, cfg.IsModelResolutionSupported("seedance-2.6-flash", "4k"))
	require.True(t, cfg.IsModelResolutionSupported("seedance-2.6", "720P"))
	require.True(t, cfg.IsModelResolutionSupported("sdj-2.6", "4k"))
	require.False(t, cfg.IsModelResolutionSupported("seedance-2.6", "1080p"))
	require.False(t, cfg.IsModelResolutionSupported("seedance-2.5", "4k"))
	require.True(t, cfg.IsModelResolutionSupported("seedance-2.5", "480p"))
	// Model not present in model_resolutions falls back to spec.Resolutions (backward compatibility)
	require.Equal(t, []string{"480p", "720p", "1080p", "4k"}, cfg.EffectiveModelResolutions("seedance-2.0"))
	require.True(t, cfg.IsModelResolutionSupported("seedance-2.0", "4k"))
	// Unknown/custom model returns nil from EffectiveModelResolutions and true from IsModelResolutionSupported
	require.Nil(t, cfg.EffectiveModelResolutions("custom-video-model"))
	require.True(t, cfg.IsModelResolutionSupported("custom-video-model", "4k"))
	// Non-video model returns nil
	require.Nil(t, cfg.EffectiveModelResolutions("seedream-5.5"))

	// Single 480p subset on seedance-2.6-flash is valid and disables 720p/1080p
	flash480Extra, err := NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
		AsyncAccountConfigExtraKey: map[string]any{
			"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
			"model_resolutions": map[string]any{
				"seedance-2.6-flash": []string{"480p"},
			},
		},
	})
	require.NoError(t, err)
	flash480Cfg, err := ParseAndNormalizeAsyncAccountConfig(PlatformAsyncVideo, flash480Extra[AsyncAccountConfigExtraKey])
	require.NoError(t, err)
	require.Equal(t, []string{"480p"}, flash480Cfg.EffectiveModelResolutions("seedance-2.6-flash"))
	require.True(t, flash480Cfg.IsModelResolutionSupported("seedance-2.6-flash", "480p"))
	require.False(t, flash480Cfg.IsModelResolutionSupported("seedance-2.6-flash", "720p"))

	// Mutating returned slice must not mutate cfg.ModelResolutions
	gotCopy := cfg.EffectiveModelResolutions("seedance-2.6")
	gotCopy[0] = "mutated"
	require.Equal(t, []string{"720p", "4k"}, cfg.EffectiveModelResolutions("seedance-2.6"))

	// Account convenience methods
	restrictedAcc := &Account{
		Platform: PlatformAsyncVideo,
		Extra:    extra,
	}
	require.Equal(t, []string{"720p", "4k"}, restrictedAcc.EffectiveAsyncModelResolutions("seedance-2.6"))
	require.True(t, restrictedAcc.IsAsyncModelResolutionSupported("seedance-2.6", "720p"))
	require.False(t, restrictedAcc.IsAsyncModelResolutionSupported("seedance-2.6", "1080p"))

	// Legacy account without model_resolutions defaults to full spec resolutions
	legacyAcc := &Account{
		Platform: PlatformAsyncVideo,
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
			},
		},
	}
	require.Equal(t, []string{"720p", "1080p", "4k"}, legacyAcc.EffectiveAsyncModelResolutions("seedance-2.6"))
	require.True(t, legacyAcc.IsAsyncModelResolutionSupported("seedance-2.6", "1080p"))
	require.True(t, legacyAcc.IsAsyncModelResolutionSupported("seedance-2.5", "480p"))
	require.Equal(t, []string{"480p", "720p", "1080p"}, legacyAcc.EffectiveAsyncModelResolutions("seedance-2.6-flash"))
	require.True(t, legacyAcc.IsAsyncModelResolutionSupported("seedance-2.6-flash", "480p"))
	require.False(t, legacyAcc.IsAsyncModelResolutionSupported("seedance-2.6-flash", "4k"))
	var nilCfg *AsyncAccountConfig
	require.Equal(t, []string{"480p", "720p", "1080p", "4k"}, nilCfg.EffectiveModelResolutions("seedance-2.5"))
	require.True(t, nilCfg.IsModelResolutionSupported("seedance-2.5", "4k"))

	// 2. Non-video platforms clear model_resolutions cleanly without error
	for _, platform := range []string{PlatformAsyncAudio, PlatformAsyncImage} {
		cleanExtra, cleanErr := NormalizeAsyncAccountExtra(platform, map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
				"model_resolutions": map[string]any{
					"seedance-2.6": []string{"720p"},
				},
			},
		})
		require.NoError(t, cleanErr, platform)
		cfgMap, ok := cleanExtra[AsyncAccountConfigExtraKey].(map[string]any)
		require.True(t, ok)
		require.NotContains(t, cfgMap, "model_resolutions")
		parsed, parseErr := ParseAndNormalizeAsyncAccountConfig(platform, cfgMap)
		require.NoError(t, parseErr)
		require.Nil(t, parsed.ModelResolutions)
	}

	// 3. Invalid cases must return 400 INVALID_ASYNC_ACCOUNT_CONFIG
	invalidCases := []struct {
		name string
		mr   map[string]any
	}{
		{
			name: "empty_array",
			mr:   map[string]any{"seedance-2.6": []string{}},
		},
		{
			name: "empty_model_key",
			mr:   map[string]any{"   ": []string{"720p"}},
		},
		{
			name: "unknown_model",
			mr:   map[string]any{"unknown-video-model": []string{"720p"}},
		},
		{
			name: "non_video_image_model",
			mr:   map[string]any{"seedream-5.5": []string{"1K"}},
		},
		{
			name: "non_video_audio_model",
			mr:   map[string]any{"seed-audio-1.5": []string{"720p"}},
		},
		{
			name: "seedance_2_6_flash_rejects_4k",
			mr:   map[string]any{"seedance-2.6-flash": []string{"720p", "4k"}},
		},
		{
			name: "seedance_2_6_rejects_480p",
			mr:   map[string]any{"seedance-2.6": []string{"480p"}},
		},
		{
			name: "seedance_2_5_flash_rejects_1080p",
			mr:   map[string]any{"seedance-2.5-flash": []string{"1080p"}},
		},
		{
			name: "unknown_resolution_8k",
			mr:   map[string]any{"seedance-2.5": []string{"8k"}},
		},
		{
			name: "blank_resolution_item",
			mr:   map[string]any{"seedance-2.5": []string{"720p", "  "}},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NormalizeAsyncAccountExtra(PlatformAsyncVideo, map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
					"model_resolutions":      tc.mr,
				},
			})
			require.Error(t, err)
			status, appStatus := infraerrors.ToHTTP(err)
			require.Equal(t, http.StatusBadRequest, status)
			require.Equal(t, "INVALID_ASYNC_ACCOUNT_CONFIG", appStatus.Reason)
		})
	}
}

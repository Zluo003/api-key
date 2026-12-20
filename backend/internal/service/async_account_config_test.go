package service

import (
	"testing"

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

	// Layer hold estimation defaults to 8 layers when layerMaxCount == 0
	hold := EstimateImageHoldCost(pricing, 1, "1K", 1, true, 0, 1.0)
	require.InDelta(t, 0.01+8*0.05, hold, 1e-8)
}

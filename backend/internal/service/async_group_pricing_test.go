package service

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAndNormalizeAsyncGroupPricingConfig(t *testing.T) {
	t.Run("non_async_platform_clears_config", func(t *testing.T) {
		got, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformOpenAI, &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{WithoutVideoInputPricePerSec: float64Ptr(0.3)},
		})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("nil_or_empty_returns_nil", func(t *testing.T) {
		got, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, nil)
		require.NoError(t, err)
		require.Nil(t, got)

		got, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("async_video_normalizes_canonical_keys_and_strips_unrelated", func(t *testing.T) {
		raw := &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{
				WithoutVideoInputPricePerSec: float64Ptr(0.338),
				WithVideoInputPricePerSec:    float64Ptr(0.494),
				VideoInputDurationRule:       " OUTPUT_ONLY ",
				ResolutionPrices: map[string]VideoResolutionPricing{
					"720P": {
						WithoutVideoInputPricePerSec: float64Ptr(0.338),
						WithVideoInputPricePerSec:    float64Ptr(0.494),
					},
					"4K": {
						WithoutVideoInputPricePerSec: float64Ptr(1.95),
					},
					"480p": {}, // empty entry should be dropped
				},
			},
			VideoModelPrices: map[string]*AsyncVideoPricing{
				" SDJ-2.6-Flash ": {
					WithoutVideoInputPricePerSec: float64Ptr(0.078),
					WithVideoInputPricePerSec:    float64Ptr(0.156),
					VideoInputDurationRule:       "output_only",
					ResolutionPrices: map[string]VideoResolutionPricing{
						"1080P": {WithoutVideoInputPricePerSec: float64Ptr(0.351)},
					},
				},
				// Both legacy alias and canonical key provided -> canonical key deterministically wins
				"sdj-2.0": {
					WithoutVideoInputPricePerSec: float64Ptr(0.11),
				},
				"seedance-2.0": {
					WithoutVideoInputPricePerSec: float64Ptr(0.22),
				},
				"happywan": {
					WithoutVideoInputPricePerSec: float64Ptr(0.25),
					WithVideoInputPricePerSec:    float64Ptr(0.50),
					VideoInputDurationRule:       "OUTPUT_PLUS_INPUT",
				},
			},
			AudioPricing: &AsyncAudioPricing{WithoutVideoInputPricePerSec: float64Ptr(0.02)},
			ImagePricing: &AsyncImagePricing{Price1K: float64Ptr(0.10)},
		}

		got, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, raw)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.NotNil(t, got.VideoPricing)
		require.Nil(t, got.AudioPricing)
		require.Nil(t, got.AudioModelPrices)
		require.Nil(t, got.ImagePricing)
		require.Nil(t, got.ImageModelPrices)
		require.Equal(t, VideoInputDurationRuleOutputOnly, got.VideoPricing.VideoInputDurationRule)
		require.Contains(t, got.VideoPricing.ResolutionPrices, "720p")
		require.Contains(t, got.VideoPricing.ResolutionPrices, "4k")
		require.NotContains(t, got.VideoPricing.ResolutionPrices, "480p")
		// Legacy alias sdj-2.6-flash canonicalized to seedance-2.6-flash
		require.NotContains(t, got.VideoModelPrices, "sdj-2.6-flash")
		require.Contains(t, got.VideoModelPrices, "seedance-2.6-flash")
		require.Contains(t, got.VideoModelPrices["seedance-2.6-flash"].ResolutionPrices, "1080p")
		require.InDelta(t, 0.22, *got.VideoModelPrices["seedance-2.0"].WithoutVideoInputPricePerSec, 1e-9)
		require.Equal(t, VideoInputDurationRuleOutputPlusInput, got.VideoModelPrices["happywan"].VideoInputDurationRule)

		// Map roundtrip + Clone deep-copy isolation
		encoded, err := AsyncGroupPricingConfigToMap(got)
		require.NoError(t, err)
		decoded, err := AsyncGroupPricingConfigFromMap(encoded)
		require.NoError(t, err)
		require.Equal(t, got, decoded)

		cloned := got.Clone()
		*cloned.VideoPricing.ResolutionPrices["720p"].WithoutVideoInputPricePerSec = 999
		*cloned.VideoModelPrices["seedance-2.6-flash"].WithoutVideoInputPricePerSec = 999
		require.InDelta(t, 0.338, *got.VideoPricing.ResolutionPrices["720p"].WithoutVideoInputPricePerSec, 1e-9)
		require.InDelta(t, 0.078, *got.VideoModelPrices["seedance-2.6-flash"].WithoutVideoInputPricePerSec, 1e-9)
	})

	t.Run("async_audio_and_image_normalize", func(t *testing.T) {
		audioCfg, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncAudio, &AsyncGroupPricingConfig{
			AudioPricing: &AsyncAudioPricing{WithoutVideoInputPricePerSec: float64Ptr(0.02), WithVideoInputPricePerSec: float64Ptr(0.04)},
			AudioModelPrices: map[string]*AsyncAudioPricing{
				" Seed-Audio-1.5 ": {WithoutVideoInputPricePerSec: float64Ptr(0.03), WithVideoInputPricePerSec: float64Ptr(0.06)},
			},
			VideoPricing: &AsyncVideoPricing{WithoutVideoInputPricePerSec: float64Ptr(1.0)},
		})
		require.NoError(t, err)
		require.NotNil(t, audioCfg.AudioPricing)
		require.Nil(t, audioCfg.VideoPricing)
		require.Contains(t, audioCfg.AudioModelPrices, "seed-audio-1.5")

		imageCfg, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncImage, &AsyncGroupPricingConfig{
			ImagePricing: &AsyncImagePricing{ReferenceImagePrice: float64Ptr(0.02), Price1K: float64Ptr(0.10), Price2K: float64Ptr(0.20), DefaultPrice: float64Ptr(0.10), LayerPrice: float64Ptr(0.04)},
			ImageModelPrices: map[string]*AsyncImagePricing{
				" Seedream-5.5 ": {ReferenceImagePrice: float64Ptr(0.01), Price1K: float64Ptr(0.08), Price2K: float64Ptr(0.16), DefaultPrice: float64Ptr(0.08), LayerPrice: float64Ptr(0.03)},
			},
			AudioPricing: &AsyncAudioPricing{WithoutVideoInputPricePerSec: float64Ptr(0.02)},
		})
		require.NoError(t, err)
		require.NotNil(t, imageCfg.ImagePricing)
		require.Nil(t, imageCfg.AudioPricing)
		require.Contains(t, imageCfg.ImageModelPrices, "seedream-5.5")
		require.NotNil(t, imageCfg.ImagePricing.LayerPrice)
		require.InDelta(t, 0.04, *imageCfg.ImagePricing.LayerPrice, 1e-9)
		require.NotNil(t, imageCfg.ImageModelPrices["seedream-5.5"].LayerPrice)
		require.InDelta(t, 0.03, *imageCfg.ImageModelPrices["seedream-5.5"].LayerPrice, 1e-9)

		// Map roundtrip & Clone deep-copy isolation for LayerPrice
		encodedImg, err := AsyncGroupPricingConfigToMap(imageCfg)
		require.NoError(t, err)
		decodedImg, err := AsyncGroupPricingConfigFromMap(encodedImg)
		require.NoError(t, err)
		require.Equal(t, imageCfg, decodedImg)

		clonedImg := imageCfg.Clone()
		*clonedImg.ImagePricing.LayerPrice = 999
		*clonedImg.ImageModelPrices["seedream-5.5"].LayerPrice = 888
		require.InDelta(t, 0.04, *imageCfg.ImagePricing.LayerPrice, 1e-9)
		require.InDelta(t, 0.03, *imageCfg.ImageModelPrices["seedream-5.5"].LayerPrice, 1e-9)

		// LayerPrice-only config (including explicit 0) is treated as valid and preserved
		layerOnlyCfg, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncImage, &AsyncGroupPricingConfig{
			ImagePricing: &AsyncImagePricing{LayerPrice: float64Ptr(0.0)},
			ImageModelPrices: map[string]*AsyncImagePricing{
				"seedream-5.5": {LayerPrice: float64Ptr(0.0)},
			},
		})
		require.NoError(t, err)
		require.NotNil(t, layerOnlyCfg)
		require.NotNil(t, layerOnlyCfg.ImagePricing)
		require.NotNil(t, layerOnlyCfg.ImagePricing.LayerPrice)
		require.InDelta(t, 0.0, *layerOnlyCfg.ImagePricing.LayerPrice, 1e-9)
		require.NotNil(t, layerOnlyCfg.ImageModelPrices["seedream-5.5"])
		require.NotNil(t, layerOnlyCfg.ImageModelPrices["seedream-5.5"].LayerPrice)
		require.InDelta(t, 0.0, *layerOnlyCfg.ImageModelPrices["seedream-5.5"].LayerPrice, 1e-9)
	})

	t.Run("rejects_invalid_inputs", func(t *testing.T) {
		// Negative base price
		_, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{WithoutVideoInputPricePerSec: float64Ptr(-0.1)},
		})
		require.Error(t, err)

		// NaN / Inf price
		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{WithVideoInputPricePerSec: float64Ptr(math.NaN())},
		})
		require.Error(t, err)

		// Invalid duration rule
		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{VideoInputDurationRule: "invalid_rule"},
		})
		require.Error(t, err)

		// Unknown resolution
		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{
				ResolutionPrices: map[string]VideoResolutionPricing{
					"8k": {WithoutVideoInputPricePerSec: float64Ptr(2.0)},
				},
			},
		})
		require.Error(t, err)

		// Negative resolution price in model override
		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*AsyncVideoPricing{
				"seedance-2.6": {
					ResolutionPrices: map[string]VideoResolutionPricing{
						"1080p": {WithVideoInputPricePerSec: float64Ptr(-1.0)},
					},
				},
			},
		})
		require.Error(t, err)

		// Empty model key
		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*AsyncVideoPricing{
				"   ": {WithoutVideoInputPricePerSec: float64Ptr(0.1)},
			},
		})
		require.Error(t, err)

		// Negative audio / image prices
		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncAudio, &AsyncGroupPricingConfig{
			AudioPricing: &AsyncAudioPricing{WithVideoInputPricePerSec: float64Ptr(-0.01)},
		})
		require.Error(t, err)

		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncImage, &AsyncGroupPricingConfig{
			ImageModelPrices: map[string]*AsyncImagePricing{
				"seedream-5.5": {Price2K: float64Ptr(-0.05)},
			},
		})
		require.Error(t, err)

		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncImage, &AsyncGroupPricingConfig{
			ImagePricing: &AsyncImagePricing{LayerPrice: float64Ptr(-0.01)},
		})
		require.Error(t, err)

		_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncImage, &AsyncGroupPricingConfig{
			ImageModelPrices: map[string]*AsyncImagePricing{
				"seedream-5.5": {LayerPrice: float64Ptr(math.NaN())},
			},
		})
		require.Error(t, err)
	})
}

func TestResolveEffectiveAsyncVideoPricing_PerModelIsolationAndPrecedence(t *testing.T) {
	group := &Group{
		ID:       10,
		Platform: PlatformAsyncVideo,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{
				WithoutVideoInputPricePerSec: float64Ptr(0.338),
				WithVideoInputPricePerSec:    float64Ptr(0.494),
				VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
				ResolutionPrices: map[string]VideoResolutionPricing{
					"720p": {
						WithoutVideoInputPricePerSec: float64Ptr(0.338),
						WithVideoInputPricePerSec:    float64Ptr(0.494),
					},
					"1080p": {
						WithoutVideoInputPricePerSec: float64Ptr(1.235),
						WithVideoInputPricePerSec:    float64Ptr(2.47),
					},
					"4k": {
						WithoutVideoInputPricePerSec: float64Ptr(1.95),
						WithVideoInputPricePerSec:    float64Ptr(3.90),
					},
				},
			},
			VideoModelPrices: map[string]*AsyncVideoPricing{
				// Standalone override with base prices & empty resolution_prices (stored under legacy alias to test compat)
				"sdj-2.6-flash": {
					WithoutVideoInputPricePerSec: float64Ptr(0.078),
					WithVideoInputPricePerSec:    float64Ptr(0.156),
					VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
				},
				// Resolution-only model pricing (no base price, no 4k -> 4k MUST NOT inherit groupDefault or return priced=true)
				"seedance-2.5": {
					ResolutionPrices: map[string]VideoResolutionPricing{
						"1080p": {WithoutVideoInputPricePerSec: float64Ptr(0.88)},
					},
				},
				// Duration-rule-only override -> inherits legacy groupDefault prices
				"happywan": {
					VideoInputDurationRule: VideoInputDurationRuleOutputPlusInput,
				},
			},
		},
	}

	legacyAcc := &Account{
		ID:       1,
		Platform: PlatformAsyncVideo,
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"video_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.99,
					"with_video_input_price_per_sec":    1.99,
					"video_input_duration_rule":         VideoInputDurationRuleOutputPlusInput,
				},
			},
		},
	}

	cleanAcc := &Account{
		ID:       2,
		Platform: PlatformAsyncVideo,
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
			},
		},
	}

	// 1. Standalone model override beats group default (canonical query hits legacy sdj-2.6-flash entry too)
	flashPricing := ResolveEffectiveAsyncVideoPricing(group, legacyAcc, "seedance-2.6-flash")
	p, ok := flashPricing.LookupVideoUnitPrice("720p", false)
	require.True(t, ok)
	require.InDelta(t, 0.078, p, 1e-9)
	require.InDelta(t, 0.156, flashPricing.ResolveVideoUnitPrice("720p", true), 1e-9)
	require.InDelta(t, 0.078, flashPricing.ResolveVideoUnitPrice("1080p", false), 1e-9)
	require.Equal(t, VideoInputDurationRuleOutputOnly, flashPricing.VideoInputDurationRule)

	// 2. Per-model resolution pricing is strictly isolated: 1080p without-video works, 1080p with-video & 4k are unconfigured!
	s25Pricing := ResolveEffectiveAsyncVideoPricing(group, cleanAcc, "seedance-2.5")
	p1080, ok1080 := s25Pricing.LookupVideoUnitPrice("1080p", false)
	require.True(t, ok1080)
	require.InDelta(t, 0.88, p1080, 1e-9)
	_, ok1080With := s25Pricing.LookupVideoUnitPrice("1080p", true)
	require.False(t, ok1080With, "unconfigured direction must not inherit another model/group price")
	_, ok4k := s25Pricing.LookupVideoUnitPrice("4k", false)
	require.False(t, ok4k, "unconfigured 4k resolution must not silently fall back to 0 or groupDefault")
	require.Equal(t, VideoInputDurationRuleOutputOnly, s25Pricing.VideoInputDurationRule)

	// 3. Duration-rule-only override inherits legacy groupDefault when groupDefault is explicitly configured
	hwPricing := ResolveEffectiveAsyncVideoPricing(group, cleanAcc, "happywan")
	require.InDelta(t, 1.235, hwPricing.ResolveVideoUnitPrice("1080p", false), 1e-9)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, hwPricing.VideoInputDurationRule)

	// 4. Unmatched model falls back to legacy groupDefault (beating legacy account)
	s26Pricing := ResolveEffectiveAsyncVideoPricing(group, legacyAcc, "seedance-2.6")
	require.InDelta(t, 0.338, s26Pricing.ResolveVideoUnitPrice("720p", false), 1e-9)
	require.InDelta(t, 1.235, s26Pricing.ResolveVideoUnitPrice("1080p", false), 1e-9)
	require.Equal(t, VideoInputDurationRuleOutputOnly, s26Pricing.VideoInputDurationRule)

	// 5. Per-model-only group (no VideoPricing): unpriced model must NOT leak legacy account pricing!
	perModelOnlyGroup := &Group{
		ID:       13,
		Platform: PlatformAsyncVideo,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*AsyncVideoPricing{
				"seedance-2.6": {
					ResolutionPrices: map[string]VideoResolutionPricing{
						"720p": {WithoutVideoInputPricePerSec: float64Ptr(0.338)},
					},
				},
			},
		},
	}
	unpricedModel := ResolveEffectiveAsyncVideoPricing(perModelOnlyGroup, legacyAcc, "seedance-2.0")
	_, okUnpriced := unpricedModel.LookupVideoUnitPrice("720p", false)
	require.False(t, okUnpriced, "unpriced model in per-model group must not fall back to legacy account price")

	// 6. Group without pricing falls back to legacy account pricing
	emptyGroup := &Group{ID: 11, Platform: PlatformAsyncVideo}
	fallbackLegacy := ResolveEffectiveAsyncVideoPricing(emptyGroup, legacyAcc, "seedance-2.6")
	require.InDelta(t, 0.99, fallbackLegacy.ResolveVideoUnitPrice("720p", false), 1e-9)
	require.InDelta(t, 1.99, fallbackLegacy.ResolveVideoUnitPrice("720p", true), 1e-9)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, fallbackLegacy.VideoInputDurationRule)

	// 7. Group with untouched rule-only default pricing still preserves legacy account pricing fallback
	zeroGroup := &Group{
		ID:       12,
		Platform: PlatformAsyncVideo,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoPricing: &AsyncVideoPricing{VideoInputDurationRule: VideoInputDurationRuleOutputOnly},
		},
	}
	fallbackZero := ResolveEffectiveAsyncVideoPricing(zeroGroup, legacyAcc, "happywan")
	require.InDelta(t, 0.99, fallbackZero.ResolveVideoUnitPrice("720p", false), 1e-9)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, fallbackZero.VideoInputDurationRule)

	// 8. Neither group nor account has pricing -> LookupVideoUnitPrice returns ok=false while model default duration rule applies
	defaultS26 := ResolveEffectiveAsyncVideoPricing(emptyGroup, cleanAcc, "seedance-2.6")
	_, okEmpty := defaultS26.LookupVideoUnitPrice("720p", false)
	require.False(t, okEmpty)
	require.Equal(t, VideoInputDurationRuleOutputOnly, defaultS26.VideoInputDurationRule)

	defaultHW := ResolveEffectiveAsyncVideoPricing(emptyGroup, cleanAcc, "happywan")
	_, okEmptyHW := defaultHW.LookupVideoUnitPrice("720p", false)
	require.False(t, okEmptyHW)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, defaultHW.VideoInputDurationRule)

	// 9. Explicit 0 price is distinguished from unconfigured nil (for free testing)
	freeTestGroup := &Group{
		ID:       14,
		Platform: PlatformAsyncVideo,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*AsyncVideoPricing{
				"seedance-2.0": {
					WithoutVideoInputPricePerSec: float64Ptr(0.0),
				},
			},
		},
	}
	freePricing := ResolveEffectiveAsyncVideoPricing(freeTestGroup, cleanAcc, "seedance-2.0")
	freeUnit, freeOK := freePricing.LookupVideoUnitPrice("720p", false)
	require.True(t, freeOK)
	require.InDelta(t, 0.0, freeUnit, 1e-9)
	_, freeWithVideoOK := freePricing.LookupVideoUnitPrice("720p", true)
	require.False(t, freeWithVideoOK)

	// 10. Muse Video 2.0 alias normalization, per-model 0.07/s pricing, and unconfigured anti-loss fallback
	museCfg, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*AsyncVideoPricing{
			"musevideo-2.0": {
				ResolutionPrices: map[string]VideoResolutionPricing{
					"720P": {
						WithoutVideoInputPricePerSec: float64Ptr(0.07),
						WithVideoInputPricePerSec:    float64Ptr(0.07),
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotContains(t, museCfg.VideoModelPrices, "musevideo-2.0")
	require.Contains(t, museCfg.VideoModelPrices, "muse-video-2.0")

	museGroup := &Group{ID: 15, Platform: PlatformAsyncVideo, AsyncPricingConfig: museCfg}
	musePricing := ResolveEffectiveAsyncVideoPricing(museGroup, cleanAcc, "muse_video_2.0")
	require.Equal(t, VideoInputDurationRuleOutputOnly, musePricing.VideoInputDurationRule)
	museNoVid, okNoVid := musePricing.LookupVideoUnitPrice("720p", false)
	require.True(t, okNoVid)
	require.InDelta(t, 0.07, museNoVid, 1e-9)
	museWithVid, okWithVid := musePricing.LookupVideoUnitPrice("720p", true)
	require.True(t, okWithVid)
	require.InDelta(t, 0.07, museWithVid, 1e-9)

	unpricedMuse := ResolveEffectiveAsyncVideoPricing(emptyGroup, cleanAcc, "muse-video-2.0")
	_, okUnpricedMuse := unpricedMuse.LookupVideoUnitPrice("720p", false)
	require.False(t, okUnpricedMuse)
	require.Equal(t, VideoInputDurationRuleOutputOnly, unpricedMuse.VideoInputDurationRule)
}

func TestResolveEffectiveAsyncAudioAndImagePricing_Precedence(t *testing.T) {
	audioLegacyAcc := &Account{
		ID:       10,
		Platform: PlatformAsyncAudio,
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"audio_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.01,
					"with_video_input_price_per_sec":    0.02,
				},
			},
		},
	}
	audioGroup := &Group{
		ID:       20,
		Platform: PlatformAsyncAudio,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			AudioPricing: &AsyncAudioPricing{WithoutVideoInputPricePerSec: float64Ptr(0.03), WithVideoInputPricePerSec: float64Ptr(0.06)},
			AudioModelPrices: map[string]*AsyncAudioPricing{
				"seed-audio-1.5": {WithoutVideoInputPricePerSec: float64Ptr(0.05), WithVideoInputPricePerSec: float64Ptr(0.09)},
			},
		},
	}

	// Model override wins
	pAudioModel := ResolveEffectiveAsyncAudioPricing(audioGroup, audioLegacyAcc, "seed-audio-1.5")
	require.InDelta(t, 0.05, *pAudioModel.WithoutVideoInputPricePerSec, 1e-9)
	require.InDelta(t, 0.09, *pAudioModel.WithVideoInputPricePerSec, 1e-9)

	// Group default wins for another model
	pAudioDefault := ResolveEffectiveAsyncAudioPricing(audioGroup, audioLegacyAcc, "other-audio")
	require.InDelta(t, 0.03, *pAudioDefault.WithoutVideoInputPricePerSec, 1e-9)
	require.InDelta(t, 0.06, *pAudioDefault.WithVideoInputPricePerSec, 1e-9)

	// Account legacy fallback when group has no pricing
	pAudioLegacy := ResolveEffectiveAsyncAudioPricing(&Group{ID: 21, Platform: PlatformAsyncAudio}, audioLegacyAcc, "seed-audio-1.5")
	require.InDelta(t, 0.01, *pAudioLegacy.WithoutVideoInputPricePerSec, 1e-9)
	require.InDelta(t, 0.02, *pAudioLegacy.WithVideoInputPricePerSec, 1e-9)

	// Image precedence
	imageLegacyAcc := &Account{
		ID:       11,
		Platform: PlatformAsyncImage,
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"image_pricing": map[string]any{
					"reference_image_price": 0.01,
					"price_1k":              0.04,
					"price_2k":              0.08,
					"default_price":         0.05,
					"layer_price":           0.02,
				},
			},
		},
	}
	imageGroup := &Group{
		ID:       30,
		Platform: PlatformAsyncImage,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			ImagePricing: &AsyncImagePricing{ReferenceImagePrice: float64Ptr(0.02), Price1K: float64Ptr(0.10), Price2K: float64Ptr(0.20), DefaultPrice: float64Ptr(0.12), LayerPrice: float64Ptr(0.04)},
			ImageModelPrices: map[string]*AsyncImagePricing{
				"seedream-5.5": {ReferenceImagePrice: float64Ptr(0.03), Price1K: float64Ptr(0.15), Price2K: float64Ptr(0.30), DefaultPrice: float64Ptr(0.18), LayerPrice: float64Ptr(0.05)},
			},
		},
	}

	pImgModel := ResolveEffectiveAsyncImagePricing(imageGroup, imageLegacyAcc, "seedream-5.5")
	require.InDelta(t, 0.15, *pImgModel.Price1K, 1e-9)
	require.InDelta(t, 0.30, *pImgModel.Price2K, 1e-9)
	require.NotNil(t, pImgModel.LayerPrice)
	require.InDelta(t, 0.05, *pImgModel.LayerPrice, 1e-9)

	pImgDefault := ResolveEffectiveAsyncImagePricing(imageGroup, imageLegacyAcc, "other-image")
	require.InDelta(t, 0.10, *pImgDefault.Price1K, 1e-9)
	require.NotNil(t, pImgDefault.LayerPrice)
	require.InDelta(t, 0.04, *pImgDefault.LayerPrice, 1e-9)

	pImgLegacy := ResolveEffectiveAsyncImagePricing(&Group{ID: 31, Platform: PlatformAsyncImage}, imageLegacyAcc, "seedream-5.5")
	require.InDelta(t, 0.04, *pImgLegacy.Price1K, 1e-9)
	require.InDelta(t, 0.08, *pImgLegacy.Price2K, 1e-9)
	require.NotNil(t, pImgLegacy.LayerPrice)
	require.InDelta(t, 0.02, *pImgLegacy.LayerPrice, 1e-9)

	// LayerPrice-only model override (including explicit 0) takes precedence without falling back
	layerOnlyGroup := &Group{
		ID:       32,
		Platform: PlatformAsyncImage,
		AsyncPricingConfig: &AsyncGroupPricingConfig{
			ImagePricing: &AsyncImagePricing{Price1K: float64Ptr(0.10), LayerPrice: float64Ptr(0.09)},
			ImageModelPrices: map[string]*AsyncImagePricing{
				"seedream-5.5": {LayerPrice: float64Ptr(0.0)},
			},
		},
	}
	pLayerOnly := ResolveEffectiveAsyncImagePricing(layerOnlyGroup, imageLegacyAcc, "seedream-5.5")
	require.NotNil(t, pLayerOnly.LayerPrice)
	require.InDelta(t, 0.0, *pLayerOnly.LayerPrice, 1e-9)
	require.Nil(t, pLayerOnly.Price1K)
}

func TestAsyncGroupPricing_PerTokenModeAndIsolation(t *testing.T) {
	raw := &AsyncGroupPricingConfig{
		VideoPricing: &AsyncVideoPricing{
			BillingMode:                  VideoBillingModePerSecond,
			WithoutVideoInputPricePerSec: AsyncPricePtr(0.5),
			WithVideoInputPricePerSec:    AsyncPricePtr(0.9),
		},
		VideoModelPrices: map[string]*AsyncVideoPricing{
			"doubao-seedance-2-6-261215": {
				BillingMode:                            " PER_TOKEN ",
				WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(70),
				WithVideoInputPricePerMillionTokens:    AsyncPricePtr(42),
				ResolutionPrices: map[string]VideoResolutionPricing{
					"1080P": {
						WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(77),
						WithVideoInputPricePerMillionTokens:    AsyncPricePtr(46),
					},
					"4K": {
						WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(31),
						WithVideoInputPricePerMillionTokens:    AsyncPricePtr(19),
					},
				},
			},
			// per_token model without any token prices configured: must NOT fall back to per_second VideoPricing!
			"seedance-2.0": {
				BillingMode: VideoBillingModePerToken,
			},
		},
	}

	normalized, err := ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, raw)
	require.NoError(t, err)
	require.NotNil(t, normalized)
	require.Contains(t, normalized.VideoModelPrices, "seedance-2.6")
	require.NotContains(t, normalized.VideoModelPrices, "doubao-seedance-2-6-261215")
	require.Equal(t, VideoBillingModePerToken, normalized.VideoModelPrices["seedance-2.6"].BillingMode)
	require.Contains(t, normalized.VideoModelPrices["seedance-2.6"].ResolutionPrices, "1080p")
	require.Contains(t, normalized.VideoModelPrices["seedance-2.6"].ResolutionPrices, "4k")

	// Map roundtrip + Clone deep-copy isolation
	encoded, err := AsyncGroupPricingConfigToMap(normalized)
	require.NoError(t, err)
	decoded, err := AsyncGroupPricingConfigFromMap(encoded)
	require.NoError(t, err)
	require.Equal(t, normalized, decoded)

	cloned := normalized.Clone()
	*cloned.VideoModelPrices["seedance-2.6"].ResolutionPrices["4k"].WithoutVideoInputPricePerMillionTokens = 999
	require.InDelta(t, 31.0, *normalized.VideoModelPrices["seedance-2.6"].ResolutionPrices["4k"].WithoutVideoInputPricePerMillionTokens, 1e-9)

	// Effective resolution & isolation
	group := &Group{ID: 88, Platform: PlatformAsyncVideo, AsyncPricingConfig: normalized}
	s26 := ResolveEffectiveAsyncVideoPricing(group, nil, "seedance-2.6")
	require.Equal(t, VideoBillingModePerToken, s26.BillingMode)
	p1080, ok := s26.LookupVideoTokenUnitPrice("1080p", false)
	require.True(t, ok)
	require.InDelta(t, 77.0, p1080, 1e-9)
	p720WithVid, ok := s26.LookupVideoTokenUnitPrice("720p", true)
	require.True(t, ok)
	require.InDelta(t, 42.0, p720WithVid, 1e-9)

	s20 := ResolveEffectiveAsyncVideoPricing(group, nil, "seedance-2.0")
	require.Equal(t, VideoBillingModePerToken, s20.BillingMode)
	require.False(t, hasAsyncVideoPricingValues(s20))
	_, okS20 := s20.LookupVideoTokenUnitPrice("720p", false)
	require.False(t, okS20, "unconfigured per_token model must remain unpriced and not inherit per_second default")

	// Rejects invalid billing_mode & negative / NaN per-million-token prices
	_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*AsyncVideoPricing{
			"seedance-2.6": {BillingMode: "per_frame"},
		},
	})
	require.Error(t, err)

	_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*AsyncVideoPricing{
			"seedance-2.6": {
				BillingMode:                            VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: AsyncPricePtr(-1),
			},
		},
	})
	require.Error(t, err)

	_, err = ParseAndNormalizeAsyncGroupPricingConfig(PlatformAsyncVideo, &AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*AsyncVideoPricing{
			"seedance-2.6": {
				BillingMode: VideoBillingModePerToken,
				ResolutionPrices: map[string]VideoResolutionPricing{
					"720p": {WithVideoInputPricePerMillionTokens: AsyncPricePtr(math.NaN())},
				},
			},
		},
	})
	require.Error(t, err)
}

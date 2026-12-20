package service

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/http"
	"sort"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	// AsyncAccountConfigExtraKey is the key under account.extra holding async multimodal config.
	AsyncAccountConfigExtraKey = "async_config"

	// Video input duration billing rules.
	VideoInputDurationRuleOutputOnly      = "output_only"
	VideoInputDurationRuleOutputPlusInput = "output_plus_input"

	// Seedream 5.5 output pixel tier boundaries.
	AsyncImagePixelTier1KMax int64 = 2601123
	AsyncImagePixelTier2KMax int64 = 4624220

	// Default assumed layer count when layer_max_count is omitted during hold estimation.
	DefaultSeedreamLayerHoldCount = 8
)

// AsyncAccountConfig stores per-account pricing and artifact delivery configuration
// for async_video / async_audio / async_image accounts (in account.extra["async_config"]).
type AsyncAccountConfig struct {
	ArtifactDeliveryMode string             `json:"artifact_delivery_mode"`
	VideoPricing         *AsyncVideoPricing `json:"video_pricing,omitempty"`
	AudioPricing         *AsyncAudioPricing `json:"audio_pricing,omitempty"`
	ImagePricing         *AsyncImagePricing `json:"image_pricing,omitempty"`
}

// AsyncVideoPricing defines per-second video pricing and duration billing rules.
// Nil price pointers mean "not configured" (distinct from explicitly configured 0 for free testing).
type AsyncVideoPricing struct {
	WithoutVideoInputPricePerSec *float64                          `json:"without_video_input_price_per_sec,omitempty"`
	WithVideoInputPricePerSec    *float64                          `json:"with_video_input_price_per_sec,omitempty"`
	VideoInputDurationRule       string                            `json:"video_input_duration_rule,omitempty"`
	ResolutionPrices             map[string]VideoResolutionPricing `json:"resolution_prices,omitempty"`
}

// VideoResolutionPricing defines optional per-resolution per-second overrides.
type VideoResolutionPricing struct {
	WithoutVideoInputPricePerSec *float64 `json:"without_video_input_price_per_sec,omitempty"`
	WithVideoInputPricePerSec    *float64 `json:"with_video_input_price_per_sec,omitempty"`
}

// AsyncAudioPricing defines per-second audio pricing (billed by ceil(output_seconds)).
// Nil price pointers mean "not configured".
type AsyncAudioPricing struct {
	WithoutVideoInputPricePerSec *float64 `json:"without_video_input_price_per_sec,omitempty"`
	WithVideoInputPricePerSec    *float64 `json:"with_video_input_price_per_sec,omitempty"`
}

// AsyncImagePricing defines image input, pixel-tier output, and layer decomposition pricing.
// Nil price pointers mean "not configured".
type AsyncImagePricing struct {
	ReferenceImagePrice *float64 `json:"reference_image_price,omitempty"`
	Price1K             *float64 `json:"price_1k,omitempty"`
	Price2K             *float64 `json:"price_2k,omitempty"`
	DefaultPrice        *float64 `json:"default_price,omitempty"`
	LayerPrice          *float64 `json:"layer_price,omitempty"`
}

// AsyncPricePtr returns a pointer to v for constructing explicit async pricing entries (including 0).
func AsyncPricePtr(v float64) *float64 {
	return &v
}

func cloneOptionalFloat64Ptr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// AsyncVideoCostResult holds itemized video billing calculation results.
type AsyncVideoCostResult struct {
	Resolution     string
	BillingRule    string
	BillingSeconds int
	UnitPrice      float64
	BaseCost       float64
	ActualCost     float64
}

// AsyncAudioCostResult holds itemized audio billing calculation results.
type AsyncAudioCostResult struct {
	BillingSeconds int
	UnitPrice      float64
	BaseCost       float64
	ActualCost     float64
}

// AsyncImageCostResult holds itemized image billing calculation results.
type AsyncImageCostResult struct {
	InputImageCount int
	InputCost       float64
	OutputCount     int
	OutputCost      float64
	BaseCost        float64
	ActualCost      float64
}

// DefaultAsyncAccountConfig returns the default async_config for a given async platform.
// Pricing now lives at the group level; new accounts only store artifact_delivery_mode by default.
func DefaultAsyncAccountConfig(_ string) *AsyncAccountConfig {
	return &AsyncAccountConfig{
		ArtifactDeliveryMode: AsyncArtifactDeliveryFollowGlobal,
	}
}

// ParseAndNormalizeAsyncAccountConfig parses, validates, and normalizes raw async_config JSON/map.
func ParseAndNormalizeAsyncAccountConfig(platform string, raw any) (*AsyncAccountConfig, error) {
	if raw == nil {
		return DefaultAsyncAccountConfig(platform), nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG", "invalid async_config: %v", err)
	}
	var cfg AsyncAccountConfig
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		return nil, infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG", "invalid async_config format: %v", err)
	}
	if err := normalizeAndValidateAsyncAccountConfig(platform, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func normalizeAndValidateAsyncAccountConfig(platform string, cfg *AsyncAccountConfig) error {
	if cfg == nil {
		return nil
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.ArtifactDeliveryMode))
	if mode == "" {
		mode = AsyncArtifactDeliveryFollowGlobal
	}
	switch mode {
	case AsyncArtifactDeliveryFollowGlobal, AsyncArtifactDeliveryPassthrough:
		cfg.ArtifactDeliveryMode = mode
	default:
		return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
			"artifact_delivery_mode must be %q or %q", AsyncArtifactDeliveryFollowGlobal, AsyncArtifactDeliveryPassthrough)
	}

	if cfg.VideoPricing != nil {
		if err := normalizeAndValidateAsyncVideoPricing(cfg.VideoPricing); err != nil {
			return err
		}
	}
	if cfg.AudioPricing != nil {
		if err := normalizeAndValidateAsyncAudioPricing(cfg.AudioPricing); err != nil {
			return err
		}
	}
	if cfg.ImagePricing != nil {
		if err := normalizeAndValidateAsyncImagePricing(cfg.ImagePricing); err != nil {
			return err
		}
	}

	switch platform {
	case PlatformAsyncVideo:
		cfg.AudioPricing = nil
		cfg.ImagePricing = nil
	case PlatformAsyncAudio:
		cfg.VideoPricing = nil
		cfg.ImagePricing = nil
	case PlatformAsyncImage:
		cfg.VideoPricing = nil
		cfg.AudioPricing = nil
	}

	return nil
}

func normalizeAndValidateAsyncVideoPricing(p *AsyncVideoPricing) error {
	return normalizeAndValidateAsyncVideoPricingWithContext(p, "video_pricing", "INVALID_ASYNC_ACCOUNT_CONFIG")
}

func normalizeAndValidateAsyncVideoPricingWithContext(p *AsyncVideoPricing, fieldPrefix, errorCode string) error {
	if p.WithoutVideoInputPricePerSec != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".without_video_input_price_per_sec", *p.WithoutVideoInputPricePerSec, errorCode); err != nil {
			return err
		}
	}
	if p.WithVideoInputPricePerSec != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".with_video_input_price_per_sec", *p.WithVideoInputPricePerSec, errorCode); err != nil {
			return err
		}
	}
	rule := strings.ToLower(strings.TrimSpace(p.VideoInputDurationRule))
	switch rule {
	case "":
		p.VideoInputDurationRule = ""
	case VideoInputDurationRuleOutputOnly, VideoInputDurationRuleOutputPlusInput:
		p.VideoInputDurationRule = rule
	default:
		return infraerrors.Newf(http.StatusBadRequest, errorCode,
			"%s.video_input_duration_rule must be %q or %q", fieldPrefix, VideoInputDurationRuleOutputOnly, VideoInputDurationRuleOutputPlusInput)
	}

	if len(p.ResolutionPrices) > 0 {
		rawKeys := make([]string, 0, len(p.ResolutionPrices))
		for rawRes := range p.ResolutionPrices {
			rawKeys = append(rawKeys, rawRes)
		}
		sort.Strings(rawKeys)

		normalized := make(map[string]VideoResolutionPricing, len(p.ResolutionPrices))
		for _, rawRes := range rawKeys {
			rp := p.ResolutionPrices[rawRes]
			res, ok := NormalizeAsyncVideoResolution(rawRes)
			if !ok {
				return infraerrors.Newf(http.StatusBadRequest, errorCode,
					"unsupported resolution %q in %s.resolution_prices (allowed: 480p, 720p, 1080p, 4k)", rawRes, fieldPrefix)
			}
			var cleanRP VideoResolutionPricing
			if rp.WithoutVideoInputPricePerSec != nil {
				v := *rp.WithoutVideoInputPricePerSec
				if err := validateNonNegativePriceWithCode(fieldPrefix+".resolution_prices."+res+".without_video_input_price_per_sec", v, errorCode); err != nil {
					return err
				}
				cleanRP.WithoutVideoInputPricePerSec = &v
			}
			if rp.WithVideoInputPricePerSec != nil {
				v := *rp.WithVideoInputPricePerSec
				if err := validateNonNegativePriceWithCode(fieldPrefix+".resolution_prices."+res+".with_video_input_price_per_sec", v, errorCode); err != nil {
					return err
				}
				cleanRP.WithVideoInputPricePerSec = &v
			}
			if cleanRP.WithoutVideoInputPricePerSec != nil || cleanRP.WithVideoInputPricePerSec != nil {
				normalized[res] = cleanRP
			}
		}
		if len(normalized) > 0 {
			p.ResolutionPrices = normalized
		} else {
			p.ResolutionPrices = nil
		}
	} else {
		p.ResolutionPrices = nil
	}
	return nil
}

func normalizeAndValidateAsyncAudioPricing(p *AsyncAudioPricing) error {
	return normalizeAndValidateAsyncAudioPricingWithContext(p, "audio_pricing", "INVALID_ASYNC_ACCOUNT_CONFIG")
}

func normalizeAndValidateAsyncAudioPricingWithContext(p *AsyncAudioPricing, fieldPrefix, errorCode string) error {
	if p.WithoutVideoInputPricePerSec != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".without_video_input_price_per_sec", *p.WithoutVideoInputPricePerSec, errorCode); err != nil {
			return err
		}
	}
	if p.WithVideoInputPricePerSec != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".with_video_input_price_per_sec", *p.WithVideoInputPricePerSec, errorCode); err != nil {
			return err
		}
	}
	return nil
}

func normalizeAndValidateAsyncImagePricing(p *AsyncImagePricing) error {
	return normalizeAndValidateAsyncImagePricingWithContext(p, "image_pricing", "INVALID_ASYNC_ACCOUNT_CONFIG")
}

func normalizeAndValidateAsyncImagePricingWithContext(p *AsyncImagePricing, fieldPrefix, errorCode string) error {
	if p.ReferenceImagePrice != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".reference_image_price", *p.ReferenceImagePrice, errorCode); err != nil {
			return err
		}
	}
	if p.Price1K != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".price_1k", *p.Price1K, errorCode); err != nil {
			return err
		}
	}
	if p.Price2K != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".price_2k", *p.Price2K, errorCode); err != nil {
			return err
		}
	}
	if p.DefaultPrice != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".default_price", *p.DefaultPrice, errorCode); err != nil {
			return err
		}
	}
	if p.LayerPrice != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".layer_price", *p.LayerPrice, errorCode); err != nil {
			return err
		}
	}
	return nil
}

func validateNonNegativePriceWithCode(field string, v float64, errorCode string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return infraerrors.Newf(http.StatusBadRequest, errorCode, "%s must be a finite number >= 0", field)
	}
	return nil
}

// NormalizeAsyncAccountExtra validates and normalizes extra["async_config"] for async platforms.
// For non-async platforms, it returns extra unchanged.
func NormalizeAsyncAccountExtra(platform string, extra map[string]any) (map[string]any, error) {
	if !IsAsyncPlatform(platform) {
		return extra, nil
	}
	var rawCfg any
	if extra != nil {
		rawCfg = extra[AsyncAccountConfigExtraKey]
	}
	cfg, err := ParseAndNormalizeAsyncAccountConfig(platform, rawCfg)
	if err != nil {
		return nil, err
	}
	out := maps.Clone(extra)
	if out == nil {
		out = make(map[string]any, 1)
	}
	// Persist canonical map representation so JSONB stays consistent across Ent and DTO layers.
	cfgBytes, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("marshal normalized async_config: %w", err)
	}
	var cfgMap map[string]any
	if err := json.Unmarshal(cfgBytes, &cfgMap); err != nil {
		return nil, fmt.Errorf("decode normalized async_config: %w", err)
	}
	out[AsyncAccountConfigExtraKey] = cfgMap
	return out, nil
}

// GetAsyncAccountConfig extracts the normalized AsyncAccountConfig from an Account.
func GetAsyncAccountConfig(account *Account) (*AsyncAccountConfig, error) {
	if account == nil {
		return DefaultAsyncAccountConfig(""), nil
	}
	var raw any
	if account.Extra != nil {
		raw = account.Extra[AsyncAccountConfigExtraKey]
	}
	return ParseAndNormalizeAsyncAccountConfig(account.Platform, raw)
}

// LookupVideoUnitPrice resolves the per-second unit price for a given resolution and video-input flag,
// returning (price, true) only when an explicit price (including 0) is configured for this model/tier.
// When unconfigured, returns (0, false) so submission can reject unpriced models/resolutions.
func (p *AsyncVideoPricing) LookupVideoUnitPrice(resolution string, hasVideoInput bool) (float64, bool) {
	if p == nil {
		return 0, false
	}
	if res, ok := NormalizeAsyncVideoResolution(resolution); ok && len(p.ResolutionPrices) > 0 {
		if rp, exists := p.ResolutionPrices[res]; exists {
			if hasVideoInput && rp.WithVideoInputPricePerSec != nil {
				return *rp.WithVideoInputPricePerSec, true
			}
			if !hasVideoInput && rp.WithoutVideoInputPricePerSec != nil {
				return *rp.WithoutVideoInputPricePerSec, true
			}
		}
	}
	if hasVideoInput {
		if p.WithVideoInputPricePerSec != nil {
			return *p.WithVideoInputPricePerSec, true
		}
		return 0, false
	}
	if p.WithoutVideoInputPricePerSec != nil {
		return *p.WithoutVideoInputPricePerSec, true
	}
	return 0, false
}

// ResolveVideoUnitPrice returns the per-second unit price for a given resolution and video-input flag.
func (p *AsyncVideoPricing) ResolveVideoUnitPrice(resolution string, hasVideoInput bool) float64 {
	price, _ := p.LookupVideoUnitPrice(resolution, hasVideoInput)
	return price
}

// ResolveVideoUnitPrice is a helper wrapper around AsyncVideoPricing.ResolveVideoUnitPrice.
func ResolveVideoUnitPrice(pricing *AsyncVideoPricing, resolution string, hasVideoInput bool) float64 {
	return pricing.ResolveVideoUnitPrice(resolution, hasVideoInput)
}

// ResolveVideoInputDurationRule returns the effective video input duration billing rule.
func ResolveVideoInputDurationRule(pricing *AsyncVideoPricing, model string) string {
	if pricing != nil {
		switch strings.ToLower(strings.TrimSpace(pricing.VideoInputDurationRule)) {
		case VideoInputDurationRuleOutputOnly:
			return VideoInputDurationRuleOutputOnly
		case VideoInputDurationRuleOutputPlusInput:
			return VideoInputDurationRuleOutputPlusInput
		}
	}
	if spec, ok := LookupAsyncModelSpec(model); ok && spec.DefaultVideoBillingRule != "" {
		return spec.DefaultVideoBillingRule
	}
	return VideoInputDurationRuleOutputOnly
}

// CalculateVideoBillingSeconds computes integer billing seconds according to the billing rule:
//   - "output_only": rounds outputSec only (reference video duration is NOT added)
//   - "output_plus_input": rounds outputSec + math.Round(inputVideoTotalSec) when hasVideoInput is true
func CalculateVideoBillingSeconds(outputSec, inputVideoTotalSec float64, hasVideoInput bool, rule string) int {
	if outputSec < 0 || math.IsNaN(outputSec) || math.IsInf(outputSec, 0) {
		outputSec = 0
	}
	if inputVideoTotalSec < 0 || math.IsNaN(inputVideoTotalSec) || math.IsInf(inputVideoTotalSec, 0) {
		inputVideoTotalSec = 0
	}
	billingSec := int(math.Round(outputSec))
	if hasVideoInput && strings.EqualFold(strings.TrimSpace(rule), VideoInputDurationRuleOutputPlusInput) && inputVideoTotalSec > 0 {
		billingSec += int(math.Round(inputVideoTotalSec))
	}
	if billingSec < 0 {
		return 0
	}
	return billingSec
}

// CalculateVideoCost calculates base and final video billing cost with rateMultiplier applied.
func CalculateVideoCost(
	pricing *AsyncVideoPricing,
	model string,
	resolution string,
	outputSec float64,
	inputVideoTotalSec float64,
	hasVideoInput bool,
	rateMultiplier float64,
) AsyncVideoCostResult {
	normRes, ok := NormalizeAsyncVideoResolution(resolution)
	if !ok {
		normRes = "720p"
	}
	rule := ResolveVideoInputDurationRule(pricing, model)
	billingSec := CalculateVideoBillingSeconds(outputSec, inputVideoTotalSec, hasVideoInput, rule)
	unitPrice := ResolveVideoUnitPrice(pricing, normRes, hasVideoInput)
	baseCost := QuantizeUsageBillingAmount(float64(billingSec) * unitPrice)
	if rateMultiplier < 0 {
		rateMultiplier = 1.0
	}
	actualCost := QuantizeUsageBillingAmount(baseCost * rateMultiplier)
	return AsyncVideoCostResult{
		Resolution:     normRes,
		BillingRule:    rule,
		BillingSeconds: billingSec,
		UnitPrice:      unitPrice,
		BaseCost:       baseCost,
		ActualCost:     actualCost,
	}
}

// LookupAudioUnitPrice returns the per-second unit price for audio generation and whether it is configured.
func LookupAudioUnitPrice(pricing *AsyncAudioPricing, hasVideoInput bool) (float64, bool) {
	if pricing == nil {
		return 0, false
	}
	if hasVideoInput {
		if pricing.WithVideoInputPricePerSec != nil {
			return *pricing.WithVideoInputPricePerSec, true
		}
		return 0, false
	}
	if pricing.WithoutVideoInputPricePerSec != nil {
		return *pricing.WithoutVideoInputPricePerSec, true
	}
	return 0, false
}

// ResolveAudioUnitPrice returns per-second unit price for seed-audio-1.5.
func ResolveAudioUnitPrice(pricing *AsyncAudioPricing, hasVideoInput bool) float64 {
	price, _ := LookupAudioUnitPrice(pricing, hasVideoInput)
	return price
}

// CalculateAudioBillingSeconds returns ceil(outputAudioSec) for audio billing.
func CalculateAudioBillingSeconds(outputAudioSec float64) int {
	if outputAudioSec <= 0 || math.IsNaN(outputAudioSec) || math.IsInf(outputAudioSec, 0) {
		return 0
	}
	return int(math.Ceil(outputAudioSec))
}

// CalculateAudioCost computes base and final audio cost using ceil(outputAudioSec) * unitPrice * rateMultiplier.
func CalculateAudioCost(
	pricing *AsyncAudioPricing,
	outputAudioSec float64,
	hasVideoInput bool,
	rateMultiplier float64,
) AsyncAudioCostResult {
	billingSec := CalculateAudioBillingSeconds(outputAudioSec)
	unitPrice := ResolveAudioUnitPrice(pricing, hasVideoInput)
	baseCost := QuantizeUsageBillingAmount(float64(billingSec) * unitPrice)
	if rateMultiplier < 0 {
		rateMultiplier = 1.0
	}
	actualCost := QuantizeUsageBillingAmount(baseCost * rateMultiplier)
	return AsyncAudioCostResult{
		BillingSeconds: billingSec,
		UnitPrice:      unitPrice,
		BaseCost:       baseCost,
		ActualCost:     actualCost,
	}
}

// LookupImageOutputUnitPrice computes the unit price for a single output image/layer
// based on pixel count (P <= 2601123 -> price_1k, 2601123 < P <= 4624220 -> price_2k, else default_price),
// falling back to default_price if a specific tier is unset, and returning (0, false) if unconfigured.
func LookupImageOutputUnitPrice(pricing *AsyncImagePricing, size string) (float64, bool) {
	if pricing == nil {
		return 0, false
	}
	trimmed := strings.TrimSpace(size)
	if trimmed == "" {
		if pricing.DefaultPrice != nil {
			return *pricing.DefaultPrice, true
		}
		return 0, false
	}
	if w, h, ok := ParseImagePixelSize(trimmed); ok {
		pixels := int64(w) * int64(h)
		if pixels <= AsyncImagePixelTier1KMax {
			if pricing.Price1K != nil {
				return *pricing.Price1K, true
			}
			if pricing.DefaultPrice != nil {
				return *pricing.DefaultPrice, true
			}
			return 0, false
		}
		if pixels <= AsyncImagePixelTier2KMax {
			if pricing.Price2K != nil {
				return *pricing.Price2K, true
			}
			if pricing.DefaultPrice != nil {
				return *pricing.DefaultPrice, true
			}
			return 0, false
		}
		if pricing.DefaultPrice != nil {
			return *pricing.DefaultPrice, true
		}
		return 0, false
	}
	switch strings.ToUpper(trimmed) {
	case "1K", "1.5K":
		if pricing.Price1K != nil {
			return *pricing.Price1K, true
		}
		if pricing.DefaultPrice != nil {
			return *pricing.DefaultPrice, true
		}
		return 0, false
	case "2K":
		if pricing.Price2K != nil {
			return *pricing.Price2K, true
		}
		if pricing.DefaultPrice != nil {
			return *pricing.DefaultPrice, true
		}
		return 0, false
	default:
		if pricing.DefaultPrice != nil {
			return *pricing.DefaultPrice, true
		}
		return 0, false
	}
}

// ResolveImageOutputUnitPrice computes the unit price for a single output image/layer
// based on pixel count (P <= 2601123 -> price_1k, 2601123 < P <= 4624220 -> price_2k, else default_price).
func ResolveImageOutputUnitPrice(pricing *AsyncImagePricing, size string) float64 {
	price, _ := LookupImageOutputUnitPrice(pricing, size)
	return price
}

// LookupImageLayerUnitPrice computes the unit price for a single decomposed layer in layer mode.
// When LayerPrice is explicitly configured (including 0), it strictly takes precedence over
// pixel-tier prices (price_1k / price_2k / default_price).
// Only when LayerPrice is nil does it fall back to LookupImageOutputUnitPrice for backward compatibility.
func LookupImageLayerUnitPrice(pricing *AsyncImagePricing, fallbackSize string) (float64, bool) {
	if pricing == nil {
		return 0, false
	}
	if pricing.LayerPrice != nil {
		return *pricing.LayerPrice, true
	}
	return LookupImageOutputUnitPrice(pricing, fallbackSize)
}

// ResolveImageLayerUnitPrice returns the unit price for a single decomposed layer.
func ResolveImageLayerUnitPrice(pricing *AsyncImagePricing, fallbackSize string) float64 {
	price, _ := LookupImageLayerUnitPrice(pricing, fallbackSize)
	return price
}

// CalculateImageCost computes input reference image cost + per-output pixel-tier cost
// for standard (non-layer) image generation.
func CalculateImageCost(
	pricing *AsyncImagePricing,
	inputImageCount int,
	outputSizes []string,
	rateMultiplier float64,
) AsyncImageCostResult {
	return CalculateImageCostWithLayer(pricing, inputImageCount, outputSizes, false, rateMultiplier)
}

// CalculateImageCostWithLayer computes input reference image cost + per-output cost.
// When isLayer is true, each decomposed output layer uses LookupImageLayerUnitPrice
// (strictly LayerPrice when configured, falling back to pixel-tier pricing only when LayerPrice is nil).
func CalculateImageCostWithLayer(
	pricing *AsyncImagePricing,
	inputImageCount int,
	outputSizes []string,
	isLayer bool,
	rateMultiplier float64,
) AsyncImageCostResult {
	if inputImageCount < 0 {
		inputImageCount = 0
	}
	var inputCost, outputCost float64
	if pricing != nil {
		if pricing.ReferenceImagePrice != nil {
			inputCost = float64(inputImageCount) * (*pricing.ReferenceImagePrice)
		}
		for _, size := range outputSizes {
			if isLayer {
				outputCost += ResolveImageLayerUnitPrice(pricing, size)
			} else {
				outputCost += ResolveImageOutputUnitPrice(pricing, size)
			}
		}
	}
	inputCost = QuantizeUsageBillingAmount(inputCost)
	outputCost = QuantizeUsageBillingAmount(outputCost)
	baseCost := QuantizeUsageBillingAmount(inputCost + outputCost)
	if rateMultiplier < 0 {
		rateMultiplier = 1.0
	}
	actualCost := QuantizeUsageBillingAmount(baseCost * rateMultiplier)
	return AsyncImageCostResult{
		InputImageCount: inputImageCount,
		InputCost:       inputCost,
		OutputCount:     len(outputSizes),
		OutputCost:      outputCost,
		BaseCost:        baseCost,
		ActualCost:      actualCost,
	}
}

// EstimateImageHoldCost estimates the hold amount at submission time for seedream-5.5.
func EstimateImageHoldCost(
	pricing *AsyncImagePricing,
	inputImageCount int,
	requestedResolution string,
	requestedCount int,
	isLayer bool,
	layerMaxCount int,
	rateMultiplier float64,
) float64 {
	count := requestedCount
	if isLayer {
		if layerMaxCount > 0 {
			count = layerMaxCount
		} else {
			count = DefaultSeedreamLayerHoldCount
		}
	}
	if count <= 0 {
		count = 1
	}
	sizes := make([]string, count)
	for i := range sizes {
		sizes[i] = requestedResolution
	}
	return CalculateImageCostWithLayer(pricing, inputImageCount, sizes, isLayer, rateMultiplier).ActualCost
}

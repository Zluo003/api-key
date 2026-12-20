package service

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	// AsyncAccountConfigExtraKey is the key under account.extra holding async multimodal config.
	AsyncAccountConfigExtraKey = "async_config"

	// Async upstream adapter identifiers.
	// - "default": Maitoken default protocol (/v1/videos, /v1/images/tasks)
	// - "newtoken": NewToken official task protocol (/api/v3/contents/generations/tasks, 7 doubao-seedance-* video models)
	// - "oairegbox": Oairegbox Muse protocol (/v1/videos for muse-video-2.0; /v1/images/generations for muse-image-2.0)
	AsyncVideoUpstreamAdapterDefault   = "default"
	AsyncVideoUpstreamAdapterNewtoken  = "newtoken"
	AsyncVideoUpstreamAdapterOairegbox = "oairegbox"

	// Async video billing modes.
	VideoBillingModePerSecond = "per_second"
	VideoBillingModePerToken  = "per_token"

	// Conservative per-second token estimates for per-token video hold calculation
	// (derived from Seedance official formula W*H*24fps*duration/1024).
	VideoTokenEstimatePerSec480P  = 11000.0
	VideoTokenEstimatePerSec720P  = 22000.0
	VideoTokenEstimatePerSec1080P = 49000.0
	VideoTokenEstimatePerSec4K    = 196000.0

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
	ArtifactDeliveryMode string              `json:"artifact_delivery_mode"`
	UpstreamAdapter      string              `json:"upstream_adapter,omitempty"`
	ModelResolutions     map[string][]string `json:"model_resolutions,omitempty"`
	VideoPricing         *AsyncVideoPricing  `json:"video_pricing,omitempty"`
	AudioPricing         *AsyncAudioPricing  `json:"audio_pricing,omitempty"`
	ImagePricing         *AsyncImagePricing  `json:"image_pricing,omitempty"`
}

// EffectiveModelResolutions returns the enabled resolutions (in spec.Resolutions canonical order)
// for a known async video model. Legacy accounts without model_resolutions configured fall back
// to a fresh copy of spec.Resolutions. Returns nil for unknown or non-video models.
func (c *AsyncAccountConfig) EffectiveModelResolutions(model string) []string {
	spec, ok := LookupAsyncModelSpec(model)
	if !ok || spec.MediaType != AsyncMediaTypeVideo || len(spec.Resolutions) == 0 {
		return nil
	}
	if c != nil && len(c.ModelResolutions) > 0 {
		rawResolutions, exists := c.ModelResolutions[spec.Name]
		if !exists {
			for _, rawKey := range sortedCanonicalPriorityKeys(c.ModelResolutions) {
				if CanonicalizeAsyncModelName(rawKey) == spec.Name {
					rawResolutions = c.ModelResolutions[rawKey]
					exists = true
				}
			}
		}
		if exists {
			seen := make(map[string]struct{}, len(rawResolutions))
			for _, rawRes := range rawResolutions {
				res := strings.ToLower(strings.TrimSpace(rawRes))
				if res != "" {
					seen[res] = struct{}{}
				}
			}
			ordered := make([]string, 0, len(spec.Resolutions))
			for _, specRes := range spec.Resolutions {
				if _, ok := seen[specRes]; ok {
					ordered = append(ordered, specRes)
				}
			}
			if len(ordered) > 0 {
				return ordered
			}
		}
	}
	return append([]string(nil), spec.Resolutions...)
}

// IsModelResolutionSupported reports whether resolution is enabled for model under this config.
// Unknown / custom models (without a built-in video spec) return true to avoid false rejections.
func (c *AsyncAccountConfig) IsModelResolutionSupported(model, resolution string) bool {
	spec, ok := LookupAsyncModelSpec(model)
	if !ok || spec.MediaType != AsyncMediaTypeVideo || len(spec.Resolutions) == 0 {
		return true
	}
	normRes := strings.ToLower(strings.TrimSpace(resolution))
	if normalized, valid := NormalizeAsyncVideoResolution(normRes); valid {
		normRes = normalized
	}
	return slices.Contains(c.EffectiveModelResolutions(spec.Name), normRes)
}

// unionAsyncAccountModelResolutions aggregates the enabled resolutions across accounts for a given
// async video model, returning them deduplicated in spec.Resolutions order (480p -> 720p -> 1080p -> 4k).
func unionAsyncAccountModelResolutions(model string, accounts []*Account) []string {
	spec, ok := LookupAsyncModelSpec(model)
	if !ok || spec.MediaType != AsyncMediaTypeVideo || len(spec.Resolutions) == 0 || len(accounts) == 0 {
		return nil
	}
	union := make(map[string]struct{}, len(spec.Resolutions))
	for _, acc := range accounts {
		for _, res := range acc.EffectiveAsyncModelResolutions(spec.Name) {
			union[res] = struct{}{}
		}
	}
	if len(union) == 0 {
		return nil
	}
	ordered := make([]string, 0, len(union))
	for _, specRes := range spec.Resolutions {
		if _, exists := union[specRes]; exists {
			ordered = append(ordered, specRes)
		}
	}
	return ordered
}

// EffectiveUpstreamAdapter returns the normalized upstream adapter for async_video
// ("default", "newtoken", or "oairegbox") and async_image ("default" or "oairegbox") accounts.
func (c *AsyncAccountConfig) EffectiveUpstreamAdapter() string {
	if c != nil {
		switch strings.ToLower(strings.TrimSpace(c.UpstreamAdapter)) {
		case AsyncVideoUpstreamAdapterNewtoken:
			return AsyncVideoUpstreamAdapterNewtoken
		case AsyncVideoUpstreamAdapterOairegbox:
			return AsyncVideoUpstreamAdapterOairegbox
		}
	}
	return AsyncVideoUpstreamAdapterDefault
}

// AsyncVideoPricing defines per-second or per-million-token video pricing and duration billing rules.
// Nil price pointers mean "not configured" (distinct from explicitly configured 0 for free testing).
type AsyncVideoPricing struct {
	BillingMode                            string                            `json:"billing_mode,omitempty"`
	WithoutVideoInputPricePerSec           *float64                          `json:"without_video_input_price_per_sec,omitempty"`
	WithVideoInputPricePerSec              *float64                          `json:"with_video_input_price_per_sec,omitempty"`
	WithoutVideoInputPricePerMillionTokens *float64                          `json:"without_video_input_price_per_million_tokens,omitempty"`
	WithVideoInputPricePerMillionTokens    *float64                          `json:"with_video_input_price_per_million_tokens,omitempty"`
	VideoInputDurationRule                 string                            `json:"video_input_duration_rule,omitempty"`
	ResolutionPrices                       map[string]VideoResolutionPricing `json:"resolution_prices,omitempty"`
}

// EffectiveBillingMode returns the normalized video billing mode ("per_second" or "per_token").
func (p *AsyncVideoPricing) EffectiveBillingMode() string {
	if p != nil && strings.EqualFold(strings.TrimSpace(p.BillingMode), VideoBillingModePerToken) {
		return VideoBillingModePerToken
	}
	return VideoBillingModePerSecond
}

// VideoResolutionPricing defines optional per-resolution per-second or per-million-token overrides.
type VideoResolutionPricing struct {
	WithoutVideoInputPricePerSec           *float64 `json:"without_video_input_price_per_sec,omitempty"`
	WithVideoInputPricePerSec              *float64 `json:"with_video_input_price_per_sec,omitempty"`
	WithoutVideoInputPricePerMillionTokens *float64 `json:"without_video_input_price_per_million_tokens,omitempty"`
	WithVideoInputPricePerMillionTokens    *float64 `json:"with_video_input_price_per_million_tokens,omitempty"`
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

// AsyncVideoTokenCostResult holds itemized per-token video billing calculation results.
type AsyncVideoTokenCostResult struct {
	Resolution  string
	BillingRule string
	TotalTokens int64
	UnitPrice   float64
	BaseCost    float64
	ActualCost  float64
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
func DefaultAsyncAccountConfig(platform string) *AsyncAccountConfig {
	cfg := &AsyncAccountConfig{
		ArtifactDeliveryMode: AsyncArtifactDeliveryFollowGlobal,
	}
	if platform == PlatformAsyncVideo || platform == PlatformAsyncImage {
		cfg.UpstreamAdapter = AsyncVideoUpstreamAdapterDefault
	}
	return cfg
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

	adapter := strings.ToLower(strings.TrimSpace(cfg.UpstreamAdapter))
	switch platform {
	case PlatformAsyncVideo:
		switch adapter {
		case "", AsyncVideoUpstreamAdapterDefault, "maitoken":
			cfg.UpstreamAdapter = AsyncVideoUpstreamAdapterDefault
		case AsyncVideoUpstreamAdapterNewtoken:
			cfg.UpstreamAdapter = AsyncVideoUpstreamAdapterNewtoken
		case AsyncVideoUpstreamAdapterOairegbox:
			cfg.UpstreamAdapter = AsyncVideoUpstreamAdapterOairegbox
		default:
			return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
				"upstream_adapter must be %q, %q, or %q",
				AsyncVideoUpstreamAdapterDefault,
				AsyncVideoUpstreamAdapterNewtoken,
				AsyncVideoUpstreamAdapterOairegbox,
			)
		}
	case PlatformAsyncImage:
		switch adapter {
		case "", AsyncVideoUpstreamAdapterDefault, "maitoken":
			cfg.UpstreamAdapter = AsyncVideoUpstreamAdapterDefault
		case AsyncVideoUpstreamAdapterOairegbox:
			cfg.UpstreamAdapter = AsyncVideoUpstreamAdapterOairegbox
		default:
			return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
				"upstream_adapter for async_image must be %q or %q",
				AsyncVideoUpstreamAdapterDefault,
				AsyncVideoUpstreamAdapterOairegbox,
			)
		}
	default:
		switch adapter {
		case "", AsyncVideoUpstreamAdapterDefault, "maitoken", AsyncVideoUpstreamAdapterNewtoken, AsyncVideoUpstreamAdapterOairegbox:
			cfg.UpstreamAdapter = ""
		default:
			return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
				"upstream_adapter must be %q, %q, or %q",
				AsyncVideoUpstreamAdapterDefault,
				AsyncVideoUpstreamAdapterNewtoken,
				AsyncVideoUpstreamAdapterOairegbox,
			)
		}
	}

	if platform != PlatformAsyncVideo {
		cfg.ModelResolutions = nil
	} else if len(cfg.ModelResolutions) == 0 {
		cfg.ModelResolutions = nil
	} else {
		normalized := make(map[string][]string, len(cfg.ModelResolutions))
		for _, rawKey := range sortedCanonicalPriorityKeys(cfg.ModelResolutions) {
			modelKey := CanonicalizeAsyncModelName(rawKey)
			if modelKey == "" {
				return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
					"model_resolutions contains an empty model key")
			}
			spec, ok := LookupAsyncModelSpec(modelKey)
			if !ok || spec.MediaType != AsyncMediaTypeVideo || len(spec.Resolutions) == 0 {
				return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
					"unsupported video model %q in model_resolutions", rawKey)
			}
			rawResolutions := cfg.ModelResolutions[rawKey]
			if len(rawResolutions) == 0 {
				return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
					"model_resolutions.%s must enable at least 1 resolution", spec.Name)
			}
			seen := make(map[string]struct{}, len(rawResolutions))
			for _, rawRes := range rawResolutions {
				res := strings.ToLower(strings.TrimSpace(rawRes))
				if !slices.Contains(spec.Resolutions, res) {
					return infraerrors.Newf(http.StatusBadRequest, "INVALID_ASYNC_ACCOUNT_CONFIG",
						"unsupported resolution %q for model %q in model_resolutions (allowed: %s)",
						rawRes, spec.Name, strings.Join(spec.Resolutions, ", "))
				}
				seen[res] = struct{}{}
			}
			ordered := make([]string, 0, len(seen))
			for _, specRes := range spec.Resolutions {
				if _, exists := seen[specRes]; exists {
					ordered = append(ordered, specRes)
				}
			}
			normalized[spec.Name] = ordered
		}
		cfg.ModelResolutions = normalized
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
	billingMode := strings.ToLower(strings.TrimSpace(p.BillingMode))
	switch billingMode {
	case "":
		p.BillingMode = ""
	case VideoBillingModePerSecond, VideoBillingModePerToken:
		p.BillingMode = billingMode
	default:
		return infraerrors.Newf(http.StatusBadRequest, errorCode,
			"%s.billing_mode must be %q or %q", fieldPrefix, VideoBillingModePerSecond, VideoBillingModePerToken)
	}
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
	if p.WithoutVideoInputPricePerMillionTokens != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".without_video_input_price_per_million_tokens", *p.WithoutVideoInputPricePerMillionTokens, errorCode); err != nil {
			return err
		}
	}
	if p.WithVideoInputPricePerMillionTokens != nil {
		if err := validateNonNegativePriceWithCode(fieldPrefix+".with_video_input_price_per_million_tokens", *p.WithVideoInputPricePerMillionTokens, errorCode); err != nil {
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
			if rp.WithoutVideoInputPricePerMillionTokens != nil {
				v := *rp.WithoutVideoInputPricePerMillionTokens
				if err := validateNonNegativePriceWithCode(fieldPrefix+".resolution_prices."+res+".without_video_input_price_per_million_tokens", v, errorCode); err != nil {
					return err
				}
				cleanRP.WithoutVideoInputPricePerMillionTokens = &v
			}
			if rp.WithVideoInputPricePerMillionTokens != nil {
				v := *rp.WithVideoInputPricePerMillionTokens
				if err := validateNonNegativePriceWithCode(fieldPrefix+".resolution_prices."+res+".with_video_input_price_per_million_tokens", v, errorCode); err != nil {
					return err
				}
				cleanRP.WithVideoInputPricePerMillionTokens = &v
			}
			if cleanRP.WithoutVideoInputPricePerSec != nil || cleanRP.WithVideoInputPricePerSec != nil ||
				cleanRP.WithoutVideoInputPricePerMillionTokens != nil || cleanRP.WithVideoInputPricePerMillionTokens != nil {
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

// LookupVideoTokenUnitPrice resolves the per-million-token unit price (CNY / 1M tokens)
// for a given resolution and video-input flag, returning (price, true) only when an explicit
// price (including 0) is configured. When unconfigured, returns (0, false) to block underpriced runs.
func (p *AsyncVideoPricing) LookupVideoTokenUnitPrice(resolution string, hasVideoInput bool) (float64, bool) {
	if p == nil {
		return 0, false
	}
	if res, ok := NormalizeAsyncVideoResolution(resolution); ok && len(p.ResolutionPrices) > 0 {
		if rp, exists := p.ResolutionPrices[res]; exists {
			if hasVideoInput && rp.WithVideoInputPricePerMillionTokens != nil {
				return *rp.WithVideoInputPricePerMillionTokens, true
			}
			if !hasVideoInput && rp.WithoutVideoInputPricePerMillionTokens != nil {
				return *rp.WithoutVideoInputPricePerMillionTokens, true
			}
		}
	}
	if hasVideoInput {
		if p.WithVideoInputPricePerMillionTokens != nil {
			return *p.WithVideoInputPricePerMillionTokens, true
		}
		return 0, false
	}
	if p.WithoutVideoInputPricePerMillionTokens != nil {
		return *p.WithoutVideoInputPricePerMillionTokens, true
	}
	return 0, false
}

// EstimateVideoTokensPerSecond returns a conservative tokens/second estimate for hold calculation.
func EstimateVideoTokensPerSecond(resolution string) float64 {
	res, ok := NormalizeAsyncVideoResolution(resolution)
	if !ok {
		return VideoTokenEstimatePerSec720P
	}
	switch res {
	case "480p":
		return VideoTokenEstimatePerSec480P
	case "720p":
		return VideoTokenEstimatePerSec720P
	case "1080p":
		return VideoTokenEstimatePerSec1080P
	case "4k":
		return VideoTokenEstimatePerSec4K
	default:
		return VideoTokenEstimatePerSec720P
	}
}

// EstimateVideoHoldTokens estimates conservative total tokens for pre-submission balance hold.
func EstimateVideoHoldTokens(resolution string, estOutputSec, estInputSec float64) int64 {
	totalSec := estOutputSec
	if totalSec < 0 || math.IsNaN(totalSec) || math.IsInf(totalSec, 0) {
		totalSec = 0
	}
	if estInputSec > 0 && !math.IsNaN(estInputSec) && !math.IsInf(estInputSec, 0) {
		totalSec += estInputSec
	}
	if totalSec <= 0 {
		return 0
	}
	return int64(math.Ceil(totalSec * EstimateVideoTokensPerSecond(resolution)))
}

// CalculateVideoTokenCost calculates base and final video billing cost from total tokens and rateMultiplier.
func CalculateVideoTokenCost(
	pricing *AsyncVideoPricing,
	resolution string,
	totalTokens int64,
	hasVideoInput bool,
	rateMultiplier float64,
) AsyncVideoTokenCostResult {
	normRes, ok := NormalizeAsyncVideoResolution(resolution)
	if !ok {
		normRes = "720p"
	}
	if totalTokens < 0 {
		totalTokens = 0
	}
	unitPrice, _ := pricing.LookupVideoTokenUnitPrice(normRes, hasVideoInput)
	return CalculateVideoTokenCostWithUnitPrice(normRes, totalTokens, unitPrice, rateMultiplier)
}

// CalculateVideoTokenCostWithUnitPrice calculates base and final video billing cost using an explicit
// CNY / million tokens unit price (used when falling back to snapshotted task.UnitPrice).
func CalculateVideoTokenCostWithUnitPrice(
	resolution string,
	totalTokens int64,
	unitPricePerMillionTokens float64,
	rateMultiplier float64,
) AsyncVideoTokenCostResult {
	normRes, ok := NormalizeAsyncVideoResolution(resolution)
	if !ok {
		normRes = "720p"
	}
	if totalTokens < 0 {
		totalTokens = 0
	}
	if unitPricePerMillionTokens < 0 || math.IsNaN(unitPricePerMillionTokens) || math.IsInf(unitPricePerMillionTokens, 0) {
		unitPricePerMillionTokens = 0
	}
	baseCost := QuantizeUsageBillingAmount((float64(totalTokens) / 1_000_000.0) * unitPricePerMillionTokens)
	if rateMultiplier < 0 {
		rateMultiplier = 1.0
	}
	actualCost := QuantizeUsageBillingAmount(baseCost * rateMultiplier)
	return AsyncVideoTokenCostResult{
		Resolution:  normRes,
		BillingRule: VideoBillingModePerToken,
		TotalTokens: totalTokens,
		UnitPrice:   unitPricePerMillionTokens,
		BaseCost:    baseCost,
		ActualCost:  actualCost,
	}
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

// LookupFlatImageUnitPrice returns the per-output-image unit price (default_price)
// for flat-priced async image models such as muse-image-2.0.
// Returns (0, false) when default_price is nil so submission blocks unpriced requests.
func LookupFlatImageUnitPrice(pricing *AsyncImagePricing) (float64, bool) {
	if pricing == nil || pricing.DefaultPrice == nil {
		return 0, false
	}
	return *pricing.DefaultPrice, true
}

// CalculateFlatImageCost computes input reference image cost (reference_image_price, defaulting
// to 0 when nil) plus flat per-output-image cost (outputCount * default_price), scaled by rateMultiplier.
func CalculateFlatImageCost(
	pricing *AsyncImagePricing,
	inputImageCount int,
	outputCount int,
	rateMultiplier float64,
) AsyncImageCostResult {
	if inputImageCount < 0 {
		inputImageCount = 0
	}
	if outputCount < 0 {
		outputCount = 0
	}
	var inputCost, outputCost float64
	if pricing != nil {
		if pricing.ReferenceImagePrice != nil {
			inputCost = float64(inputImageCount) * (*pricing.ReferenceImagePrice)
		}
		if pricing.DefaultPrice != nil {
			outputCost = float64(outputCount) * (*pricing.DefaultPrice)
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
		OutputCount:     outputCount,
		OutputCost:      outputCost,
		BaseCost:        baseCost,
		ActualCost:      actualCost,
	}
}

// EstimateFlatImageHoldCost estimates the hold amount at submission time for flat-priced
// async image models such as muse-image-2.0.
func EstimateFlatImageHoldCost(
	pricing *AsyncImagePricing,
	inputImageCount int,
	requestedCount int,
	rateMultiplier float64,
) float64 {
	count := requestedCount
	if count <= 0 {
		count = 1
	}
	return CalculateFlatImageCost(pricing, inputImageCount, count, rateMultiplier).ActualCost
}

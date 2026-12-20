package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const errCodeInvalidAsyncGroupPricingConfig = "INVALID_ASYNC_GROUP_PRICING_CONFIG"

// AsyncGroupPricingConfig defines group-level pricing and duration billing rules
// for async_video / async_audio / async_image groups, with optional per-model overrides.
type AsyncGroupPricingConfig struct {
	VideoPricing     *AsyncVideoPricing            `json:"video_pricing,omitempty"`
	VideoModelPrices map[string]*AsyncVideoPricing `json:"video_model_prices,omitempty"`
	AudioPricing     *AsyncAudioPricing            `json:"audio_pricing,omitempty"`
	AudioModelPrices map[string]*AsyncAudioPricing `json:"audio_model_prices,omitempty"`
	ImagePricing     *AsyncImagePricing            `json:"image_pricing,omitempty"`
	ImageModelPrices map[string]*AsyncImagePricing `json:"image_model_prices,omitempty"`
}

// IsEmpty reports whether no pricing sections or per-model overrides are set.
func (c *AsyncGroupPricingConfig) IsEmpty() bool {
	if c == nil {
		return true
	}
	return c.VideoPricing == nil &&
		len(c.VideoModelPrices) == 0 &&
		c.AudioPricing == nil &&
		len(c.AudioModelPrices) == 0 &&
		c.ImagePricing == nil &&
		len(c.ImageModelPrices) == 0
}

// Clone returns a deep copy of AsyncGroupPricingConfig.
func (c *AsyncGroupPricingConfig) Clone() *AsyncGroupPricingConfig {
	if c == nil {
		return nil
	}
	out := &AsyncGroupPricingConfig{
		VideoPricing: cloneAsyncVideoPricing(c.VideoPricing),
		AudioPricing: cloneAsyncAudioPricing(c.AudioPricing),
		ImagePricing: cloneAsyncImagePricing(c.ImagePricing),
	}
	if len(c.VideoModelPrices) > 0 {
		out.VideoModelPrices = make(map[string]*AsyncVideoPricing, len(c.VideoModelPrices))
		for k, v := range c.VideoModelPrices {
			out.VideoModelPrices[k] = cloneAsyncVideoPricing(v)
		}
	}
	if len(c.AudioModelPrices) > 0 {
		out.AudioModelPrices = make(map[string]*AsyncAudioPricing, len(c.AudioModelPrices))
		for k, v := range c.AudioModelPrices {
			out.AudioModelPrices[k] = cloneAsyncAudioPricing(v)
		}
	}
	if len(c.ImageModelPrices) > 0 {
		out.ImageModelPrices = make(map[string]*AsyncImagePricing, len(c.ImageModelPrices))
		for k, v := range c.ImageModelPrices {
			out.ImageModelPrices[k] = cloneAsyncImagePricing(v)
		}
	}
	return out
}

// AsyncGroupPricingConfigToMap converts AsyncGroupPricingConfig to canonical map[string]any for Ent JSONB storage.
func AsyncGroupPricingConfigToMap(cfg *AsyncGroupPricingConfig) (map[string]any, error) {
	if cfg == nil || cfg.IsEmpty() {
		return nil, nil
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("marshal async_pricing_config: %w", err)
	}
	var out map[string]any
	if err := json.Unmarshal(encoded, &out); err != nil {
		return nil, fmt.Errorf("decode async_pricing_config map: %w", err)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// AsyncGroupPricingConfigFromMap decodes Ent JSONB map[string]any into *AsyncGroupPricingConfig.
func AsyncGroupPricingConfigFromMap(raw map[string]any) (*AsyncGroupPricingConfig, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("marshal async_pricing_config map: %w", err)
	}
	var cfg AsyncGroupPricingConfig
	if err := json.Unmarshal(encoded, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal async_pricing_config: %w", err)
	}
	if cfg.IsEmpty() {
		return nil, nil
	}
	return &cfg, nil
}

// ParseAndNormalizeAsyncGroupPricingConfig validates and normalizes group-level async pricing config.
// Model keys are canonicalized (e.g. "sdj-2.0" -> "seedance-2.0").
// Non-async platforms always resolve to nil. Empty configs resolve to nil.
func ParseAndNormalizeAsyncGroupPricingConfig(platform string, raw *AsyncGroupPricingConfig) (*AsyncGroupPricingConfig, error) {
	if !IsAsyncPlatform(platform) || raw == nil {
		return nil, nil
	}

	out := &AsyncGroupPricingConfig{}
	switch platform {
	case PlatformAsyncVideo:
		if raw.VideoPricing != nil {
			vp := cloneAsyncVideoPricing(raw.VideoPricing)
			if err := normalizeAndValidateAsyncVideoPricingWithContext(vp, "video_pricing", errCodeInvalidAsyncGroupPricingConfig); err != nil {
				return nil, err
			}
			if hasAnyAsyncVideoPricingValues(vp) || vp.VideoInputDurationRule != "" || vp.BillingMode != "" {
				out.VideoPricing = vp
			}
		}
		if len(raw.VideoModelPrices) > 0 {
			keys := sortedCanonicalPriorityKeys(raw.VideoModelPrices)
			normalized := make(map[string]*AsyncVideoPricing, len(keys))
			for _, rawModel := range keys {
				modelKey := CanonicalizeAsyncModelName(rawModel)
				if modelKey == "" {
					return nil, infraerrors.Newf(http.StatusBadRequest, errCodeInvalidAsyncGroupPricingConfig,
						"video_model_prices model key cannot be empty")
				}
				entry := raw.VideoModelPrices[rawModel]
				if entry == nil {
					continue
				}
				vp := cloneAsyncVideoPricing(entry)
				if err := normalizeAndValidateAsyncVideoPricingWithContext(vp, "video_model_prices."+modelKey, errCodeInvalidAsyncGroupPricingConfig); err != nil {
					return nil, err
				}
				if !hasAnyAsyncVideoPricingValues(vp) && vp.VideoInputDurationRule == "" && vp.BillingMode == "" {
					continue
				}
				normalized[modelKey] = vp
			}
			if len(normalized) > 0 {
				out.VideoModelPrices = normalized
			}
		}

	case PlatformAsyncAudio:
		if raw.AudioPricing != nil {
			ap := cloneAsyncAudioPricing(raw.AudioPricing)
			if err := normalizeAndValidateAsyncAudioPricingWithContext(ap, "audio_pricing", errCodeInvalidAsyncGroupPricingConfig); err != nil {
				return nil, err
			}
			if hasAsyncAudioPricingValues(ap) {
				out.AudioPricing = ap
			}
		}
		if len(raw.AudioModelPrices) > 0 {
			keys := sortedCanonicalPriorityKeys(raw.AudioModelPrices)
			normalized := make(map[string]*AsyncAudioPricing, len(keys))
			for _, rawModel := range keys {
				modelKey := CanonicalizeAsyncModelName(rawModel)
				if modelKey == "" {
					return nil, infraerrors.Newf(http.StatusBadRequest, errCodeInvalidAsyncGroupPricingConfig,
						"audio_model_prices model key cannot be empty")
				}
				entry := raw.AudioModelPrices[rawModel]
				if entry == nil {
					continue
				}
				ap := cloneAsyncAudioPricing(entry)
				if err := normalizeAndValidateAsyncAudioPricingWithContext(ap, "audio_model_prices."+modelKey, errCodeInvalidAsyncGroupPricingConfig); err != nil {
					return nil, err
				}
				if !hasAsyncAudioPricingValues(ap) {
					continue
				}
				normalized[modelKey] = ap
			}
			if len(normalized) > 0 {
				out.AudioModelPrices = normalized
			}
		}

	case PlatformAsyncImage:
		if raw.ImagePricing != nil {
			ip := cloneAsyncImagePricing(raw.ImagePricing)
			if err := normalizeAndValidateAsyncImagePricingWithContext(ip, "image_pricing", errCodeInvalidAsyncGroupPricingConfig); err != nil {
				return nil, err
			}
			if hasAsyncImagePricingValues(ip) {
				out.ImagePricing = ip
			}
		}
		if len(raw.ImageModelPrices) > 0 {
			keys := sortedCanonicalPriorityKeys(raw.ImageModelPrices)
			normalized := make(map[string]*AsyncImagePricing, len(keys))
			for _, rawModel := range keys {
				modelKey := CanonicalizeAsyncModelName(rawModel)
				if modelKey == "" {
					return nil, infraerrors.Newf(http.StatusBadRequest, errCodeInvalidAsyncGroupPricingConfig,
						"image_model_prices model key cannot be empty")
				}
				entry := raw.ImageModelPrices[rawModel]
				if entry == nil {
					continue
				}
				ip := cloneAsyncImagePricing(entry)
				if err := normalizeAndValidateAsyncImagePricingWithContext(ip, "image_model_prices."+modelKey, errCodeInvalidAsyncGroupPricingConfig); err != nil {
					return nil, err
				}
				if !hasAsyncImagePricingValues(ip) {
					continue
				}
				normalized[modelKey] = ip
			}
			if len(normalized) > 0 {
				out.ImageModelPrices = normalized
			}
		}
	}

	if out.IsEmpty() {
		return nil, nil
	}
	return out, nil
}

// ResolveEffectiveAsyncVideoPricing resolves effective video pricing with strict per-model isolation:
//  1. group.AsyncPricingConfig.VideoModelPrices[canonicalModel] (also matching legacy aliases)
//     - Once a model entry configures any price (resolution or base), it is completely standalone:
//     unspecified resolutions fall back ONLY to that model's own base price, NEVER to groupDefault
//     or another model or accountLegacy (preventing underpricing / silent free high-res runs).
//  2. group.AsyncPricingConfig.VideoPricing (legacy group-wide default, if configured)
//  3. legacy account.Extra["async_config"].video_pricing (ONLY when the group has no per-model table)
//  4. unconfigured pricing (all price pointers nil; model default duration rule applied)
func ResolveEffectiveAsyncVideoPricing(group *Group, account *Account, model string) *AsyncVideoPricing {
	var groupModel *AsyncVideoPricing
	var groupDefault *AsyncVideoPricing
	hasModelPricingTable := false
	if group != nil && group.AsyncPricingConfig != nil {
		hasModelPricingTable = len(group.AsyncPricingConfig.VideoModelPrices) > 0
		groupModel = lookupAsyncVideoModelPricing(group.AsyncPricingConfig.VideoModelPrices, model)
		groupDefault = group.AsyncPricingConfig.VideoPricing
	}

	var accountLegacy *AsyncVideoPricing
	if account != nil {
		if cfg, err := GetAsyncAccountConfig(account); err == nil && cfg != nil {
			accountLegacy = cfg.VideoPricing
		}
	}

	var effective *AsyncVideoPricing
	switch {
	case groupModel != nil:
		if hasAsyncVideoPricingValues(groupModel) || groupModel.EffectiveBillingMode() == VideoBillingModePerToken {
			effective = cloneAsyncVideoPricing(groupModel)
		} else if hasAsyncVideoPricingValues(groupDefault) {
			effective = cloneAsyncVideoPricing(groupDefault)
			if rule := strings.ToLower(strings.TrimSpace(groupModel.VideoInputDurationRule)); rule != "" {
				effective.VideoInputDurationRule = rule
			}
		} else {
			effective = cloneAsyncVideoPricing(groupModel)
		}
	case hasAsyncVideoPricingValues(groupDefault) || (groupDefault != nil && groupDefault.EffectiveBillingMode() == VideoBillingModePerToken):
		effective = cloneAsyncVideoPricing(groupDefault)
	case !hasModelPricingTable && hasAsyncVideoPricingValues(accountLegacy):
		effective = cloneAsyncVideoPricing(accountLegacy)
	case groupDefault != nil:
		effective = cloneAsyncVideoPricing(groupDefault)
	case !hasModelPricingTable && accountLegacy != nil:
		effective = cloneAsyncVideoPricing(accountLegacy)
	default:
		effective = &AsyncVideoPricing{}
	}

	if effective == nil {
		effective = &AsyncVideoPricing{}
	}
	normalizeAsyncVideoResolutionKeysInPlace(effective)
	effective.BillingMode = effective.EffectiveBillingMode()
	effective.VideoInputDurationRule = ResolveVideoInputDurationRule(effective, model)
	return effective
}

// ResolveEffectiveAsyncAudioPricing resolves effective audio pricing with precedence:
//  1. group.AsyncPricingConfig.AudioModelPrices[canonicalModel]
//  2. group.AsyncPricingConfig.AudioPricing (legacy group-wide default)
//  3. legacy account.Extra["async_config"].audio_pricing (only when no per-model table is set)
//  4. unconfigured pricing (nil price pointers)
func ResolveEffectiveAsyncAudioPricing(group *Group, account *Account, model string) *AsyncAudioPricing {
	var groupModel *AsyncAudioPricing
	var groupDefault *AsyncAudioPricing
	hasModelPricingTable := false
	if group != nil && group.AsyncPricingConfig != nil {
		hasModelPricingTable = len(group.AsyncPricingConfig.AudioModelPrices) > 0
		groupModel = lookupAsyncAudioModelPricing(group.AsyncPricingConfig.AudioModelPrices, model)
		groupDefault = group.AsyncPricingConfig.AudioPricing
	}

	var accountLegacy *AsyncAudioPricing
	if account != nil {
		if cfg, err := GetAsyncAccountConfig(account); err == nil && cfg != nil {
			accountLegacy = cfg.AudioPricing
		}
	}

	switch {
	case hasAsyncAudioPricingValues(groupModel):
		return cloneAsyncAudioPricing(groupModel)
	case hasAsyncAudioPricingValues(groupDefault):
		return cloneAsyncAudioPricing(groupDefault)
	case !hasModelPricingTable && hasAsyncAudioPricingValues(accountLegacy):
		return cloneAsyncAudioPricing(accountLegacy)
	default:
		return &AsyncAudioPricing{}
	}
}

// ResolveEffectiveAsyncImagePricing resolves effective image pricing with precedence:
//  1. group.AsyncPricingConfig.ImageModelPrices[canonicalModel]
//  2. group.AsyncPricingConfig.ImagePricing (legacy group-wide default)
//  3. legacy account.Extra["async_config"].image_pricing (only when no per-model table is set)
//  4. unconfigured pricing (nil price pointers)
func ResolveEffectiveAsyncImagePricing(group *Group, account *Account, model string) *AsyncImagePricing {
	var groupModel *AsyncImagePricing
	var groupDefault *AsyncImagePricing
	hasModelPricingTable := false
	if group != nil && group.AsyncPricingConfig != nil {
		hasModelPricingTable = len(group.AsyncPricingConfig.ImageModelPrices) > 0
		groupModel = lookupAsyncImageModelPricing(group.AsyncPricingConfig.ImageModelPrices, model)
		groupDefault = group.AsyncPricingConfig.ImagePricing
	}

	var accountLegacy *AsyncImagePricing
	if account != nil {
		if cfg, err := GetAsyncAccountConfig(account); err == nil && cfg != nil {
			accountLegacy = cfg.ImagePricing
		}
	}

	switch {
	case hasAsyncImagePricingValues(groupModel):
		return cloneAsyncImagePricing(groupModel)
	case hasAsyncImagePricingValues(groupDefault):
		return cloneAsyncImagePricing(groupDefault)
	case !hasModelPricingTable && hasAsyncImagePricingValues(accountLegacy):
		return cloneAsyncImagePricing(accountLegacy)
	default:
		return &AsyncImagePricing{}
	}
}

func normalizeAsyncVideoResolutionKeysInPlace(p *AsyncVideoPricing) {
	if p == nil || len(p.ResolutionPrices) == 0 {
		return
	}
	keys := sortedMapKeys(p.ResolutionPrices)
	normalized := make(map[string]VideoResolutionPricing, len(keys))
	for _, rawRes := range keys {
		res, ok := NormalizeAsyncVideoResolution(rawRes)
		if !ok {
			continue
		}
		rp := p.ResolutionPrices[rawRes]
		var cp VideoResolutionPricing
		if rp.WithoutVideoInputPricePerSec != nil {
			v := *rp.WithoutVideoInputPricePerSec
			cp.WithoutVideoInputPricePerSec = &v
		}
		if rp.WithVideoInputPricePerSec != nil {
			v := *rp.WithVideoInputPricePerSec
			cp.WithVideoInputPricePerSec = &v
		}
		if rp.WithoutVideoInputPricePerMillionTokens != nil {
			v := *rp.WithoutVideoInputPricePerMillionTokens
			cp.WithoutVideoInputPricePerMillionTokens = &v
		}
		if rp.WithVideoInputPricePerMillionTokens != nil {
			v := *rp.WithVideoInputPricePerMillionTokens
			cp.WithVideoInputPricePerMillionTokens = &v
		}
		if cp.WithoutVideoInputPricePerSec != nil || cp.WithVideoInputPricePerSec != nil ||
			cp.WithoutVideoInputPricePerMillionTokens != nil || cp.WithVideoInputPricePerMillionTokens != nil {
			normalized[res] = cp
		}
	}
	if len(normalized) > 0 {
		p.ResolutionPrices = normalized
	} else {
		p.ResolutionPrices = nil
	}
}

// hasAsyncVideoPricingValues reports whether effective prices for the active billing_mode are configured.
func hasAsyncVideoPricingValues(p *AsyncVideoPricing) bool {
	if p == nil {
		return false
	}
	if p.EffectiveBillingMode() == VideoBillingModePerToken {
		if p.WithoutVideoInputPricePerMillionTokens != nil || p.WithVideoInputPricePerMillionTokens != nil {
			return true
		}
		for _, rp := range p.ResolutionPrices {
			if rp.WithoutVideoInputPricePerMillionTokens != nil || rp.WithVideoInputPricePerMillionTokens != nil {
				return true
			}
		}
		return false
	}
	if p.WithoutVideoInputPricePerSec != nil || p.WithVideoInputPricePerSec != nil {
		return true
	}
	for _, rp := range p.ResolutionPrices {
		if rp.WithoutVideoInputPricePerSec != nil || rp.WithVideoInputPricePerSec != nil {
			return true
		}
	}
	return false
}

// hasAnyAsyncVideoPricingValues reports whether either per-second or per-million-token prices are set.
func hasAnyAsyncVideoPricingValues(p *AsyncVideoPricing) bool {
	if p == nil {
		return false
	}
	if p.WithoutVideoInputPricePerSec != nil || p.WithVideoInputPricePerSec != nil ||
		p.WithoutVideoInputPricePerMillionTokens != nil || p.WithVideoInputPricePerMillionTokens != nil {
		return true
	}
	for _, rp := range p.ResolutionPrices {
		if rp.WithoutVideoInputPricePerSec != nil || rp.WithVideoInputPricePerSec != nil ||
			rp.WithoutVideoInputPricePerMillionTokens != nil || rp.WithVideoInputPricePerMillionTokens != nil {
			return true
		}
	}
	return false
}

func hasAsyncAudioPricingValues(p *AsyncAudioPricing) bool {
	if p == nil {
		return false
	}
	return p.WithoutVideoInputPricePerSec != nil || p.WithVideoInputPricePerSec != nil
}

func hasAsyncImagePricingValues(p *AsyncImagePricing) bool {
	if p == nil {
		return false
	}
	return p.ReferenceImagePrice != nil || p.Price1K != nil || p.Price2K != nil || p.DefaultPrice != nil || p.LayerPrice != nil
}

func lookupAsyncVideoModelPricing(m map[string]*AsyncVideoPricing, model string) *AsyncVideoPricing {
	target := CanonicalizeAsyncModelName(model)
	if target == "" || len(m) == 0 {
		return nil
	}
	if v, ok := m[target]; ok && v != nil {
		return v
	}
	for _, k := range sortedMapKeys(m) {
		v := m[k]
		if v != nil && CanonicalizeAsyncModelName(k) == target {
			return v
		}
	}
	return nil
}

func lookupAsyncAudioModelPricing(m map[string]*AsyncAudioPricing, model string) *AsyncAudioPricing {
	target := CanonicalizeAsyncModelName(model)
	if target == "" || len(m) == 0 {
		return nil
	}
	if v, ok := m[target]; ok && v != nil {
		return v
	}
	for _, k := range sortedMapKeys(m) {
		v := m[k]
		if v != nil && CanonicalizeAsyncModelName(k) == target {
			return v
		}
	}
	return nil
}

func lookupAsyncImageModelPricing(m map[string]*AsyncImagePricing, model string) *AsyncImagePricing {
	target := CanonicalizeAsyncModelName(model)
	if target == "" || len(m) == 0 {
		return nil
	}
	if v, ok := m[target]; ok && v != nil {
		return v
	}
	for _, k := range sortedMapKeys(m) {
		v := m[k]
		if v != nil && CanonicalizeAsyncModelName(k) == target {
			return v
		}
	}
	return nil
}

func cloneAsyncVideoPricing(p *AsyncVideoPricing) *AsyncVideoPricing {
	if p == nil {
		return nil
	}
	cp := AsyncVideoPricing{
		BillingMode:                            p.BillingMode,
		WithoutVideoInputPricePerSec:           cloneOptionalFloat64Ptr(p.WithoutVideoInputPricePerSec),
		WithVideoInputPricePerSec:              cloneOptionalFloat64Ptr(p.WithVideoInputPricePerSec),
		WithoutVideoInputPricePerMillionTokens: cloneOptionalFloat64Ptr(p.WithoutVideoInputPricePerMillionTokens),
		WithVideoInputPricePerMillionTokens:    cloneOptionalFloat64Ptr(p.WithVideoInputPricePerMillionTokens),
		VideoInputDurationRule:                 p.VideoInputDurationRule,
	}
	if len(p.ResolutionPrices) > 0 {
		cp.ResolutionPrices = make(map[string]VideoResolutionPricing, len(p.ResolutionPrices))
		for res, rp := range p.ResolutionPrices {
			cp.ResolutionPrices[res] = VideoResolutionPricing{
				WithoutVideoInputPricePerSec:           cloneOptionalFloat64Ptr(rp.WithoutVideoInputPricePerSec),
				WithVideoInputPricePerSec:              cloneOptionalFloat64Ptr(rp.WithVideoInputPricePerSec),
				WithoutVideoInputPricePerMillionTokens: cloneOptionalFloat64Ptr(rp.WithoutVideoInputPricePerMillionTokens),
				WithVideoInputPricePerMillionTokens:    cloneOptionalFloat64Ptr(rp.WithVideoInputPricePerMillionTokens),
			}
		}
	}
	return &cp
}

func cloneAsyncAudioPricing(p *AsyncAudioPricing) *AsyncAudioPricing {
	if p == nil {
		return nil
	}
	return &AsyncAudioPricing{
		WithoutVideoInputPricePerSec: cloneOptionalFloat64Ptr(p.WithoutVideoInputPricePerSec),
		WithVideoInputPricePerSec:    cloneOptionalFloat64Ptr(p.WithVideoInputPricePerSec),
	}
}

func cloneAsyncImagePricing(p *AsyncImagePricing) *AsyncImagePricing {
	if p == nil {
		return nil
	}
	return &AsyncImagePricing{
		ReferenceImagePrice: cloneOptionalFloat64Ptr(p.ReferenceImagePrice),
		Price1K:             cloneOptionalFloat64Ptr(p.Price1K),
		Price2K:             cloneOptionalFloat64Ptr(p.Price2K),
		DefaultPrice:        cloneOptionalFloat64Ptr(p.DefaultPrice),
		LayerPrice:          cloneOptionalFloat64Ptr(p.LayerPrice),
	}
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// sortedCanonicalPriorityKeys orders alias keys before canonical keys so that if both an alias
// (e.g. "sdj-2.6") and its canonical name ("seedance-2.6") exist in the same map, the canonical
// entry deterministically overwrites the legacy alias entry.
func sortedCanonicalPriorityKeys[V any](m map[string]V) []string {
	keys := sortedMapKeys(m)
	sort.SliceStable(keys, func(i, j int) bool {
		ci := strings.ToLower(strings.TrimSpace(keys[i])) == CanonicalizeAsyncModelName(keys[i])
		cj := strings.ToLower(strings.TrimSpace(keys[j])) == CanonicalizeAsyncModelName(keys[j])
		if ci != cj {
			return !ci // non-canonical (alias) first, canonical last so canonical wins
		}
		return keys[i] < keys[j]
	})
	return keys
}

package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tidwall/gjson"
)

// AsyncMediaValidationError represents a 400 client validation failure for async media generation requests.
type AsyncMediaValidationError struct {
	Code    string
	Message string
}

func (e *AsyncMediaValidationError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func newAsyncMediaValidationError(code, format string, args ...any) error {
	return &AsyncMediaValidationError{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

const (
	// AsyncVideoUpstreamProtocolUnified uses the standard content[] multimodal video payload (Seedance / HappyWan).
	AsyncVideoUpstreamProtocolUnified = "unified_content"
	// AsyncVideoUpstreamProtocolMuse uses the flat Muse Video 2.0 payload
	// (prompt + first_image/last_image + camelCase referenceImages/referenceVideos/referenceAudios).
	AsyncVideoUpstreamProtocolMuse = "muse"
)

// AsyncModelSpec describes the static capabilities and parameter boundaries for a supported async model.
type AsyncModelSpec struct {
	ID                          string   `json:"id"`
	Name                        string   `json:"name"`
	DefaultUpstreamModel        string   `json:"default_upstream_model"`
	NewtokenUpstreamModel       string   `json:"newtoken_upstream_model,omitempty"`
	Aliases                     []string `json:"aliases,omitempty"`
	DisplayName                 string   `json:"display_name"`
	MediaType                   string   `json:"media_type"` // video / audio / image
	Platform                    string   `json:"platform"`   // async_video / async_audio / async_image
	UpstreamProtocol            string   `json:"upstream_protocol,omitempty"`
	Resolutions                 []string `json:"resolutions,omitempty"`
	DefaultResolution           string   `json:"default_resolution,omitempty"`
	MinDurationSec              int      `json:"min_duration_sec,omitempty"`
	MinDurationWithVideoRefSec  int      `json:"min_duration_with_video_ref_sec,omitempty"`
	MaxDurationSec              int      `json:"max_duration_sec,omitempty"`
	DefaultDurationSec          int      `json:"default_duration_sec,omitempty"`
	AllowAutoDuration           bool     `json:"allow_auto_duration,omitempty"` // duration == -1
	AllowedRatios               []string `json:"allowed_ratios,omitempty"`
	DefaultRatio                string   `json:"default_ratio,omitempty"`
	AllowAdaptiveRatio          bool     `json:"allow_adaptive_ratio,omitempty"`
	AdaptiveRatioRequiresVideo  bool     `json:"adaptive_ratio_requires_video,omitempty"`
	AllowAutoRatio              bool     `json:"allow_auto_ratio,omitempty"`
	OmitRatioWithFirstLastFrame bool     `json:"omit_ratio_with_first_last_frame,omitempty"`
	ForbidOmniTaskType          bool     `json:"forbid_omni_task_type,omitempty"`
	AllowedOmniTaskTypes        []string `json:"allowed_omni_task_types,omitempty"`
	MapReferenceToAutoTaskType  bool     `json:"map_reference_to_auto_task_type,omitempty"`
	AllowDraft                  bool     `json:"allow_draft,omitempty"`
	MaxImages                   int      `json:"max_images,omitempty"`
	MaxVideos                   int      `json:"max_videos,omitempty"`
	MaxAudios                   int      `json:"max_audios,omitempty"`
	MaxTotalRefs                int      `json:"max_total_refs,omitempty"`
	MaxImagesWithVideo          int      `json:"max_images_with_video,omitempty"`
	MaxVideosWithVideo          int      `json:"max_videos_with_video,omitempty"`
	MaxAudiosWithVideo          int      `json:"max_audios_with_video,omitempty"`
	AudioCannotBeAlone          bool     `json:"audio_cannot_be_alone,omitempty"`
	PromptRequired              bool     `json:"prompt_required,omitempty"`
	MaxPromptRunes              int      `json:"max_prompt_runes,omitempty"`
	DefaultVideoBillingRule     string   `json:"default_video_billing_rule,omitempty"` // output_only / output_plus_input
}

// ParsedAsyncVideoRequest holds normalized fields extracted from an async video generation payload.
type ParsedAsyncVideoRequest struct {
	Model                   string
	RawModel                string
	Prompt                  string
	Resolution              string
	DurationSeconds         int
	DurationProvided        bool
	Ratio                   string
	OmniTaskType            string
	RawOmniTaskType         string
	RawTaskType             string
	Draft                   bool
	DraftFlag               *bool
	DraftTaskID             string
	GenerateAudio           *bool
	Seed                    *int64
	Watermark               *bool
	CallbackURL             string
	FirstFrameURLs          []string
	LastFrameURLs           []string
	ReferenceImageURLs      []string
	ReferenceVideoURLs      []string
	ReferenceAudioURLs      []string
	HasVideoInput           bool
	HasFirstOrLastFrame     bool
	HasAnyReferenceMaterial bool
}

// ParsedAsyncAudioRequest holds normalized fields extracted from an async audio generation payload.
type ParsedAsyncAudioRequest struct {
	Model         string
	RawModel      string
	Scenario      string
	Prompt        string
	VoiceID       string
	ImageURLs     []string
	AudioURLs     []string
	VideoURLs     []string
	CallbackURL   string
	HasVideoInput bool
}

// ParsedAsyncImageRequest holds normalized fields extracted from an async image generation payload.
type ParsedAsyncImageRequest struct {
	Model              string
	RawModel           string
	Prompt             string
	Resolution         string
	AspectRatio        string
	OutputFormat       string
	NegativePrompt     string
	Seed               *int64
	Width              int
	Height             int
	Pixels             int64
	ReferenceImageURLs []string
	N                  int
	NProvided          bool
	Layer              bool
	LayerMaxCount      int
	LayerMaxProvided   bool
}

var standardVideoRatios = []string{"21:9", "16:9", "4:3", "1:1", "3:4", "9:16"}
var museVideoRatios = []string{"16:9", "9:16", "1:1", "4:3", "3:4"}
var museImageRatios = []string{"1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3"}

var asyncModelCatalogList = []AsyncModelSpec{
	{
		ID:                         "seedance-2.6-flash",
		Name:                       "seedance-2.6-flash",
		DefaultUpstreamModel:       "sdj-2.6-flash",
		NewtokenUpstreamModel:      "doubao-seedance-2-6-flash-261215",
		Aliases:                    []string{"sdj-2.6-flash", "doubao-seedance-2-6-flash-261215"},
		DisplayName:                "Seedance 2.6 Flash",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p", "1080p"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             30,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         false,
		AllowAutoRatio:             false,
		AllowedOmniTaskTypes:       []string{"reference", "edit", "extend"},
		AllowDraft:                 false,
		MaxImages:                  10,
		MaxVideos:                  5,
		MaxAudios:                  5,
		MaxTotalRefs:               20,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "seedance-2.6",
		Name:                       "seedance-2.6",
		DefaultUpstreamModel:       "sdj-2.6",
		NewtokenUpstreamModel:      "doubao-seedance-2-6-261215",
		Aliases:                    []string{"sdj-2.6", "doubao-seedance-2-6-261215"},
		DisplayName:                "Seedance 2.6",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"720p", "1080p", "4k"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             30,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         false,
		AllowAutoRatio:             false,
		AllowedOmniTaskTypes:       []string{"reference", "edit", "extend"},
		AllowDraft:                 false,
		MaxImages:                  30,
		MaxVideos:                  10,
		MaxAudios:                  10,
		MaxTotalRefs:               50,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "seedance-2.5",
		Name:                       "seedance-2.5",
		DefaultUpstreamModel:       "sdj-2.5",
		NewtokenUpstreamModel:      "doubao-seedance-2-5-260628",
		Aliases:                    []string{"sdj-2.5", "doubao-seedance-2-5-260628"},
		DisplayName:                "Seedance 2.5",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p", "1080p", "4k"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             30,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AllowAutoRatio:             true,
		AllowedOmniTaskTypes:       []string{"auto", "edit", "extend"},
		MapReferenceToAutoTaskType: true,
		AllowDraft:                 true,
		MaxImages:                  30,
		MaxVideos:                  10,
		MaxAudios:                  10,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "seedance-2.5-flash",
		Name:                       "seedance-2.5-flash",
		DefaultUpstreamModel:       "sdj-2.5-flash",
		NewtokenUpstreamModel:      "doubao-seedance-2-5-flash-261115",
		Aliases:                    []string{"sdj-2.5-flash", "doubao-seedance-2-5-flash-261115"},
		DisplayName:                "Seedance 2.5 Flash",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             30,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AllowAutoRatio:             true,
		AllowedOmniTaskTypes:       []string{"auto", "edit"},
		MapReferenceToAutoTaskType: true,
		AllowDraft:                 false,
		MaxImages:                  30,
		MaxVideos:                  5,
		MaxAudios:                  10,
		MaxImagesWithVideo:         10,
		MaxVideosWithVideo:         5,
		MaxAudiosWithVideo:         5,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "seedance-2.0",
		Name:                       "seedance-2.0",
		DefaultUpstreamModel:       "sdj-2.0",
		NewtokenUpstreamModel:      "doubao-seedance-2-0-260128",
		Aliases:                    []string{"sdj-2.0", "doubao-seedance-2-0-260128"},
		DisplayName:                "Seedance 2.0",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p", "1080p", "4k"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             15,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AllowAutoRatio:             true,
		ForbidOmniTaskType:         true,
		AllowDraft:                 false,
		MaxImages:                  9,
		MaxVideos:                  3,
		MaxAudios:                  3,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "seedance-2.0-fast",
		Name:                       "seedance-2.0-fast",
		DefaultUpstreamModel:       "sdj-2.0-fast",
		NewtokenUpstreamModel:      "doubao-seedance-2-0-fast-260128",
		Aliases:                    []string{"sdj-2.0-fast", "doubao-seedance-2-0-fast-260128"},
		DisplayName:                "Seedance 2.0 Fast",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             15,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AllowAutoRatio:             true,
		ForbidOmniTaskType:         true,
		AllowDraft:                 false,
		MaxImages:                  9,
		MaxVideos:                  3,
		MaxAudios:                  3,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "seedance-2.0-mini",
		Name:                       "seedance-2.0-mini",
		DefaultUpstreamModel:       "sdj-2.0-mini",
		NewtokenUpstreamModel:      "doubao-seedance-2-0-mini-260615",
		Aliases:                    []string{"sdj-2.0-mini", "doubao-seedance-2-0-mini-260615"},
		DisplayName:                "Seedance 2.0 Mini",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 5,
		MaxDurationSec:             15,
		DefaultDurationSec:         5,
		AllowAutoDuration:          true,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AllowAutoRatio:             true,
		ForbidOmniTaskType:         true,
		AllowDraft:                 false,
		MaxImages:                  9,
		MaxVideos:                  3,
		MaxAudios:                  3,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                         "happywan",
		Name:                       "happywan",
		DefaultUpstreamModel:       "happywan",
		DisplayName:                "HappyWan",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p", "1080p"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             45,
		DefaultDurationSec:         5,
		AllowAutoDuration:          false,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AdaptiveRatioRequiresVideo: true,
		AllowAutoRatio:             false,
		AllowedOmniTaskTypes:       []string{"auto", "reference", "edit", "extend"},
		AllowDraft:                 false,
		MaxImages:                  50,
		MaxVideos:                  10,
		MaxAudios:                  10,
		AudioCannotBeAlone:         true,
		PromptRequired:             true,
		MaxPromptRunes:             20000,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputPlusInput,
	},
	{
		ID:                         "happywan-prime",
		Name:                       "happywan-prime",
		DefaultUpstreamModel:       "happywan-prime",
		DisplayName:                "HappyWan Prime",
		MediaType:                  AsyncMediaTypeVideo,
		Platform:                   PlatformAsyncVideo,
		Resolutions:                []string{"480p", "720p", "1080p"},
		DefaultResolution:          "720p",
		MinDurationSec:             4,
		MinDurationWithVideoRefSec: 4,
		MaxDurationSec:             45,
		DefaultDurationSec:         5,
		AllowAutoDuration:          false,
		AllowedRatios:              standardVideoRatios,
		DefaultRatio:               "16:9",
		AllowAdaptiveRatio:         true,
		AdaptiveRatioRequiresVideo: true,
		AllowAutoRatio:             false,
		AllowedOmniTaskTypes:       []string{"auto", "reference", "edit", "extend"},
		AllowDraft:                 false,
		MaxImages:                  50,
		MaxVideos:                  10,
		MaxAudios:                  10,
		AudioCannotBeAlone:         true,
		PromptRequired:             true,
		MaxPromptRunes:             20000,
		DefaultVideoBillingRule:    VideoInputDurationRuleOutputPlusInput,
	},
	{
		ID:                          "muse-video-2.0",
		Name:                        "muse-video-2.0",
		DefaultUpstreamModel:        "muse-video-2.0",
		Aliases:                     []string{"musevideo-2.0", "muse_video_2.0"},
		DisplayName:                 "Muse Video 2.0",
		MediaType:                   AsyncMediaTypeVideo,
		Platform:                    PlatformAsyncVideo,
		UpstreamProtocol:            AsyncVideoUpstreamProtocolMuse,
		Resolutions:                 []string{"720p"},
		DefaultResolution:           "720p",
		MinDurationSec:              4,
		MinDurationWithVideoRefSec:  4,
		MaxDurationSec:              30,
		DefaultDurationSec:          5,
		AllowAutoDuration:           false,
		AllowedRatios:               museVideoRatios,
		DefaultRatio:                "16:9",
		AllowAdaptiveRatio:          true,
		AdaptiveRatioRequiresVideo:  false,
		AllowAutoRatio:              false,
		OmitRatioWithFirstLastFrame: true,
		ForbidOmniTaskType:          true,
		AllowDraft:                  false,
		MaxImages:                   20,
		MaxVideos:                   5,
		MaxAudios:                   5,
		MaxTotalRefs:                30,
		DefaultVideoBillingRule:     VideoInputDurationRuleOutputOnly,
	},
	{
		ID:                   "seed-audio-1.5",
		Name:                 "seed-audio-1.5",
		DefaultUpstreamModel: "seed-audio-1.5",
		DisplayName:          "Seed Audio 1.5",
		MediaType:            AsyncMediaTypeAudio,
		Platform:             PlatformAsyncAudio,
	},
	{
		ID:                   "seedream-5.5",
		Name:                 "seedream-5.5",
		DefaultUpstreamModel: "seedream-5.5",
		DisplayName:          "Seedream 5.5",
		MediaType:            AsyncMediaTypeImage,
		Platform:             PlatformAsyncImage,
		Resolutions:          []string{"1K", "1.5K", "2K"},
		DefaultResolution:    "1K",
		MaxImages:            14,
	},
	{
		ID:                   "muse-image-2.0",
		Name:                 "muse-image-2.0",
		DefaultUpstreamModel: "muse-image-2.0",
		Aliases:              []string{"muse-image-2"},
		DisplayName:          "Muse Image 2.0",
		MediaType:            AsyncMediaTypeImage,
		Platform:             PlatformAsyncImage,
		AllowedRatios:        museImageRatios,
		MaxImages:            20,
		PromptRequired:       true,
	},
}

var asyncModelCatalogIndex = func() map[string]AsyncModelSpec {
	m := make(map[string]AsyncModelSpec, len(asyncModelCatalogList)*2)
	for _, spec := range asyncModelCatalogList {
		key := strings.ToLower(strings.TrimSpace(spec.Name))
		if key != "" {
			m[key] = spec
		}
		if idKey := strings.ToLower(strings.TrimSpace(spec.ID)); idKey != "" && idKey != key {
			m[idKey] = spec
		}
		for _, alias := range spec.Aliases {
			aliasKey := strings.ToLower(strings.TrimSpace(alias))
			if aliasKey != "" {
				m[aliasKey] = spec
			}
		}
	}
	return m
}()

var asyncModelCatalogOrderIndex = func() map[string]int {
	m := make(map[string]int, len(asyncModelCatalogList))
	for i, spec := range asyncModelCatalogList {
		m[strings.ToLower(strings.TrimSpace(spec.Name))] = i
	}
	return m
}()

// ListAsyncModelSpecs returns a copy of all 13 built-in async model specs.
func ListAsyncModelSpecs() []AsyncModelSpec {
	out := make([]AsyncModelSpec, len(asyncModelCatalogList))
	copy(out, asyncModelCatalogList)
	return out
}

// CanonicalizeAsyncModelName maps a raw async model name or legacy alias (e.g. "sdj-2.0")
// to its standard public model name (e.g. "seedance-2.0"). Unknown models are returned
// as trimmed lowercase.
func CanonicalizeAsyncModelName(raw string) string {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if normalized == "" {
		return ""
	}
	if spec, ok := asyncModelCatalogIndex[normalized]; ok {
		return spec.Name
	}
	return normalized
}

// LookupAsyncModelSpec looks up a built-in async model spec by canonical name or alias (case-insensitive).
// The returned spec.Name and spec.ID are always the canonical public model name.
func LookupAsyncModelSpec(model string) (AsyncModelSpec, bool) {
	spec, ok := asyncModelCatalogIndex[strings.ToLower(strings.TrimSpace(model))]
	return spec, ok
}

// DefaultAsyncUpstreamModel returns the default upstream model identifier for a given async model.
// For known models with a separate upstream name (e.g. "seedance-2.0"), it returns "sdj-2.0".
// For unknown models, it returns the canonicalized (trimmed lowercase) model name.
func DefaultAsyncUpstreamModel(model string) string {
	if spec, ok := LookupAsyncModelSpec(model); ok && strings.TrimSpace(spec.DefaultUpstreamModel) != "" {
		return spec.DefaultUpstreamModel
	}
	return CanonicalizeAsyncModelName(model)
}

// LookupNewtokenUpstreamModel returns the official Doubao Seedance upstream model ID
// (e.g. "doubao-seedance-2-6-261215") for the 7 Seedance video models supported by the newtoken adapter.
func LookupNewtokenUpstreamModel(model string) (string, bool) {
	if spec, ok := LookupAsyncModelSpec(model); ok && strings.TrimSpace(spec.NewtokenUpstreamModel) != "" {
		return spec.NewtokenUpstreamModel, true
	}
	return "", false
}

// IsNewtokenSeedanceModel reports whether model resolves to one of the 7 Seedance video models
// supported by the newtoken official task protocol adapter.
func IsNewtokenSeedanceModel(model string) bool {
	_, ok := LookupNewtokenUpstreamModel(model)
	return ok
}

// NewtokenSeedanceModelIDs returns the 7 canonical public Seedance video model IDs in catalog order.
func NewtokenSeedanceModelIDs() []string {
	out := make([]string, 0, 7)
	for _, spec := range asyncModelCatalogList {
		if strings.TrimSpace(spec.NewtokenUpstreamModel) != "" {
			out = append(out, spec.Name)
		}
	}
	return out
}

// IsOairegboxMuseModel reports whether model resolves to the canonical Muse Video 2.0 model
// ("muse-video-2.0") supported by the oairegbox video adapter.
func IsOairegboxMuseModel(model string) bool {
	spec, ok := LookupAsyncModelSpec(model)
	return ok && spec.Name == "muse-video-2.0"
}

// OairegboxMuseModelIDs returns the canonical public video model IDs supported by the oairegbox adapter.
func OairegboxMuseModelIDs() []string {
	return []string{"muse-video-2.0"}
}

// IsOairegboxMuseImageModel reports whether model resolves to the canonical Muse Image 2.0 model
// ("muse-image-2.0") supported by the oairegbox image adapter.
func IsOairegboxMuseImageModel(model string) bool {
	spec, ok := LookupAsyncModelSpec(model)
	return ok && spec.Name == "muse-image-2.0"
}

// OairegboxMuseImageModelIDs returns the canonical public image model IDs supported by the oairegbox adapter.
func OairegboxMuseImageModelIDs() []string {
	return []string{"muse-image-2.0"}
}

// IsDefaultAsyncImageModel reports whether model resolves to the default async_image model ("seedream-5.5").
func IsDefaultAsyncImageModel(model string) bool {
	spec, ok := LookupAsyncModelSpec(model)
	return ok && spec.Name == "seedream-5.5"
}

// DefaultAsyncImageModelIDs returns the canonical public image model IDs served by the default async_image adapter.
func DefaultAsyncImageModelIDs() []string {
	return []string{"seedream-5.5"}
}

// IsFlatPerImageAsyncModel reports whether model uses flat per-output-image billing (default_price)
// instead of pixel-tier pricing (price_1k / price_2k).
func IsFlatPerImageAsyncModel(model string) bool {
	return IsOairegboxMuseImageModel(model)
}

// DefaultAsyncModelIDsForAdapter returns the built-in canonical public model IDs belonging to an async platform
// scoped to the given upstream adapter so unmapped/wildcard accounts remain strictly isolated.
func DefaultAsyncModelIDsForAdapter(platform, adapter string) []string {
	switch platform {
	case PlatformAsyncVideo:
		switch strings.ToLower(strings.TrimSpace(adapter)) {
		case AsyncVideoUpstreamAdapterNewtoken:
			return NewtokenSeedanceModelIDs()
		case AsyncVideoUpstreamAdapterOairegbox:
			return OairegboxMuseModelIDs()
		default:
			return DefaultAsyncModelIDs(PlatformAsyncVideo)
		}
	case PlatformAsyncImage:
		switch strings.ToLower(strings.TrimSpace(adapter)) {
		case AsyncVideoUpstreamAdapterOairegbox:
			return OairegboxMuseImageModelIDs()
		default:
			return DefaultAsyncImageModelIDs()
		}
	default:
		return DefaultAsyncModelIDs(platform)
	}
}

// DefaultAsyncUpstreamModelForAdapter returns the default upstream model identifier for an async model
// under the specified upstream adapter ("default", "newtoken", or "oairegbox").
func DefaultAsyncUpstreamModelForAdapter(model, adapter string) string {
	switch strings.ToLower(strings.TrimSpace(adapter)) {
	case AsyncVideoUpstreamAdapterNewtoken:
		if official, ok := LookupNewtokenUpstreamModel(model); ok {
			return official
		}
	case AsyncVideoUpstreamAdapterOairegbox:
		if IsOairegboxMuseModel(model) {
			return "muse-video-2.0"
		}
		if IsOairegboxMuseImageModel(model) {
			return "muse-image-2.0"
		}
	}
	return DefaultAsyncUpstreamModel(model)
}

// DefaultAsyncModelIDs returns the built-in canonical public model IDs belonging to an async platform.
func DefaultAsyncModelIDs(platform string) []string {
	out := make([]string, 0)
	for _, spec := range asyncModelCatalogList {
		if spec.Platform == platform {
			out = append(out, spec.Name)
		}
	}
	return out
}

// AsyncModelCatalogOrder returns the catalog position for a canonical or aliased async model.
func AsyncModelCatalogOrder(model string) (int, bool) {
	idx, ok := asyncModelCatalogOrderIndex[CanonicalizeAsyncModelName(model)]
	return idx, ok
}

// SortAsyncModelIDs sorts async model names in built-in catalog order first, followed by
// custom models in alphabetical order.
func SortAsyncModelIDs(models []string) {
	slices.SortFunc(models, func(a, b string) int {
		ia, oka := AsyncModelCatalogOrder(a)
		ib, okb := AsyncModelCatalogOrder(b)
		switch {
		case oka && okb:
			if ia < ib {
				return -1
			}
			if ia > ib {
				return 1
			}
			return strings.Compare(a, b)
		case oka:
			return -1
		case okb:
			return 1
		default:
			return strings.Compare(a, b)
		}
	})
}

// AsyncMediaTypeForPlatform maps an async platform ID to its media type (video/audio/image).
func AsyncMediaTypeForPlatform(platform string) string {
	switch platform {
	case PlatformAsyncVideo:
		return AsyncMediaTypeVideo
	case PlatformAsyncAudio:
		return AsyncMediaTypeAudio
	case PlatformAsyncImage:
		return AsyncMediaTypeImage
	default:
		return ""
	}
}

// AsyncPlatformForMediaType maps a media type (video/audio/image) to its async platform ID.
func AsyncPlatformForMediaType(mediaType string) string {
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case AsyncMediaTypeVideo:
		return PlatformAsyncVideo
	case AsyncMediaTypeAudio:
		return PlatformAsyncAudio
	case AsyncMediaTypeImage:
		return PlatformAsyncImage
	default:
		return ""
	}
}

// NormalizeAsyncVideoResolution normalizes resolution strings to 480p/720p/1080p/4k.
func NormalizeAsyncVideoResolution(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "480", "480p", "sd":
		return "480p", true
	case "720", "720p", "hd":
		return "720p", true
	case "1080", "1080p", "fhd", "full_hd", "full-hd":
		return "1080p", true
	case "4k", "2160", "2160p", "uhd":
		return "4k", true
	default:
		return "", false
	}
}

// ParseAsyncVideoRequest parses a video generation JSON request (both content[] and top-level alias shapes).
func ParseAsyncVideoRequest(body []byte) (*ParsedAsyncVideoRequest, error) {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return nil, newAsyncMediaValidationError("invalid_request", "request body must be valid JSON")
	}
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return nil, newAsyncMediaValidationError("invalid_request", "request body must be a JSON object")
	}

	req := &ParsedAsyncVideoRequest{
		Model:    strings.TrimSpace(root.Get("model").String()),
		RawModel: strings.TrimSpace(root.Get("model").String()),
	}

	var prompts []string
	if p := strings.TrimSpace(root.Get("prompt").String()); p != "" {
		prompts = append(prompts, p)
	}

	var unroledContentImageURLs []string
	// Parse content[] array (Ark / MAI multimodal format).
	if content := root.Get("content"); content.Exists() && content.IsArray() {
		for _, item := range content.Array() {
			itemType := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
			role := strings.ToLower(strings.TrimSpace(item.Get("role").String()))
			switch itemType {
			case "text":
				if txt := strings.TrimSpace(item.Get("text").String()); txt != "" {
					prompts = append(prompts, txt)
				}
			case "image_url", "image":
				u := extractNestedMediaURL(item, "image_url")
				if u == "" {
					continue
				}
				switch role {
				case "first_frame", "firstframe", "first_image", "firstimage":
					req.FirstFrameURLs = append(req.FirstFrameURLs, u)
				case "last_frame", "lastframe", "last_image", "lastimage":
					req.LastFrameURLs = append(req.LastFrameURLs, u)
				case "":
					unroledContentImageURLs = append(unroledContentImageURLs, u)
				default:
					req.ReferenceImageURLs = append(req.ReferenceImageURLs, u)
				}
			case "video_url", "video":
				u := extractNestedMediaURL(item, "video_url")
				if u != "" {
					req.ReferenceVideoURLs = append(req.ReferenceVideoURLs, u)
				}
			case "audio_url", "audio":
				u := extractNestedMediaURL(item, "audio_url")
				if u != "" {
					req.ReferenceAudioURLs = append(req.ReferenceAudioURLs, u)
				}
			case "draft_task":
				if id := firstNonEmptyGJSON(item, "draft_task.id", "draft_task.task_id", "id", "task_id"); id != "" && req.DraftTaskID == "" {
					req.DraftTaskID = id
				}
			}
		}
	}
	req.Prompt = strings.TrimSpace(strings.Join(dedupeNonEmptyStrings(prompts), "\n"))

	// Top-level first_frame / last_frame aliases.
	for _, key := range []string{"first_frame", "firstFrame", "first_frame_image", "firstFrameImage", "first_frame_url", "firstFrameUrl", "first_image", "firstImage", "start_frame"} {
		req.FirstFrameURLs = append(req.FirstFrameURLs, extractURLList(root.Get(key))...)
	}
	for _, key := range []string{"last_frame", "lastFrame", "last_frame_image", "lastFrameImage", "last_frame_url", "lastFrameUrl", "last_image", "lastImage", "end_frame"} {
		req.LastFrameURLs = append(req.LastFrameURLs, extractURLList(root.Get(key))...)
	}

	// Top-level reference image aliases.
	for _, key := range []string{"reference_images", "referenceImages", "image_urls", "imageUrls", "images", "image_url", "image"} {
		req.ReferenceImageURLs = append(req.ReferenceImageURLs, extractURLList(root.Get(key))...)
	}

	// Top-level reference video aliases.
	for _, key := range []string{"reference_videos", "referenceVideos", "video_urls", "videoUrls", "videos", "video_url"} {
		req.ReferenceVideoURLs = append(req.ReferenceVideoURLs, extractURLList(root.Get(key))...)
	}

	// Top-level reference audio aliases.
	for _, key := range []string{"reference_audios", "referenceAudios", "audio_urls", "audioUrls", "audios", "audio_url"} {
		req.ReferenceAudioURLs = append(req.ReferenceAudioURLs, extractURLList(root.Get(key))...)
	}

	req.FirstFrameURLs = dedupeNonEmptyStrings(req.FirstFrameURLs)
	req.LastFrameURLs = dedupeNonEmptyStrings(req.LastFrameURLs)
	req.ReferenceImageURLs = dedupeNonEmptyStrings(req.ReferenceImageURLs)
	req.ReferenceVideoURLs = dedupeNonEmptyStrings(req.ReferenceVideoURLs)
	req.ReferenceAudioURLs = dedupeNonEmptyStrings(req.ReferenceAudioURLs)

	unroledContentImageURLs = dedupeNonEmptyStrings(unroledContentImageURLs)
	if len(unroledContentImageURLs) == 1 &&
		len(req.FirstFrameURLs) == 0 &&
		len(req.ReferenceImageURLs) == 0 &&
		len(req.ReferenceVideoURLs) == 0 &&
		len(req.ReferenceAudioURLs) == 0 {
		// 火山官方图生视频习惯：content[] 中仅传 1 张未显式指定 role 的图片（可配对 last_frame）时，
		// 默认视为首帧 first_frame；存在多张图或伴随参考素材时归入 reference_image。
		req.FirstFrameURLs = append(req.FirstFrameURLs, unroledContentImageURLs[0])
	} else if len(unroledContentImageURLs) > 0 {
		req.ReferenceImageURLs = dedupeNonEmptyStrings(append(req.ReferenceImageURLs, unroledContentImageURLs...))
	}

	req.HasVideoInput = len(req.ReferenceVideoURLs) > 0
	req.HasFirstOrLastFrame = len(req.FirstFrameURLs) > 0 || len(req.LastFrameURLs) > 0
	req.HasAnyReferenceMaterial = len(req.ReferenceImageURLs) > 0 || len(req.ReferenceVideoURLs) > 0 || len(req.ReferenceAudioURLs) > 0

	// Resolution
	req.Resolution = strings.TrimSpace(firstNonEmptyGJSON(root, "resolution", "quality"))

	// Duration / seconds
	if durRes, exists := firstExistingGJSON(root, "duration", "seconds"); exists && durRes.Type != gjson.Null {
		val, err := parseStrictIntGJSON(durRes)
		if err != nil {
			return nil, newAsyncMediaValidationError("invalid_duration", "duration must be an integer")
		}
		req.DurationSeconds = val
		req.DurationProvided = true
	}

	// Ratio / aspect_ratio
	req.Ratio = strings.TrimSpace(firstNonEmptyGJSON(root, "ratio", "aspect_ratio", "aspectRatio"))

	// omni_reference_task_type / unified alias task_type
	req.RawOmniTaskType = strings.ToLower(strings.TrimSpace(root.Get("omni_reference_task_type").String()))
	req.RawTaskType = strings.ToLower(strings.TrimSpace(root.Get("task_type").String()))
	if req.RawOmniTaskType != "" {
		req.OmniTaskType = req.RawOmniTaskType
	} else {
		req.OmniTaskType = req.RawTaskType
	}

	// Draft & draft_task_id
	if d := root.Get("draft"); d.Exists() && (d.Type == gjson.True || d.Type == gjson.False) {
		v := d.Bool()
		req.DraftFlag = &v
		req.Draft = v
	}
	if topDraftID := strings.TrimSpace(firstNonEmptyGJSON(root, "draft_task_id", "draft_task.id", "draft_task.task_id")); topDraftID != "" {
		req.DraftTaskID = topDraftID
	}
	if req.DraftTaskID == "" && root.Get("draft_task").Type == gjson.String {
		req.DraftTaskID = strings.TrimSpace(root.Get("draft_task").String())
	}

	// generate_audio / generateAudio
	if ga, exists := firstExistingGJSON(root, "generate_audio", "generateAudio"); exists && (ga.Type == gjson.True || ga.Type == gjson.False) {
		v := ga.Bool()
		req.GenerateAudio = &v
	}

	// seed
	if seedRes := root.Get("seed"); seedRes.Exists() && seedRes.Type != gjson.Null {
		val, err := parseStrictInt64GJSON(seedRes)
		if err != nil {
			return nil, newAsyncMediaValidationError("invalid_seed", "seed must be an integer")
		}
		req.Seed = &val
	}

	// watermark
	if wm := root.Get("watermark"); wm.Exists() && (wm.Type == gjson.True || wm.Type == gjson.False) {
		v := wm.Bool()
		req.Watermark = &v
	}

	// callback_url
	req.CallbackURL = strings.TrimSpace(root.Get("callback_url").String())

	return req, nil
}

// ValidateAsyncVideoRequest parses, normalizes, and validates a video request against the built-in 10 video models.
func ValidateAsyncVideoRequest(body []byte) (*ParsedAsyncVideoRequest, AsyncModelSpec, error) {
	req, err := ParseAsyncVideoRequest(body)
	if err != nil {
		return nil, AsyncModelSpec{}, err
	}
	if req.Model == "" {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("missing_model", "model is required")
	}
	spec, ok := LookupAsyncModelSpec(req.Model)
	if !ok || spec.MediaType != AsyncMediaTypeVideo {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("unsupported_model", "unsupported video model %q", req.Model)
	}
	req.Model = spec.Name

	if req.CallbackURL != "" && !isPublicHTTPURL(req.CallbackURL) {
		return nil, spec, newAsyncMediaValidationError("invalid_callback_url", "callback_url must be an HTTP/HTTPS URL")
	}

	// Reference material URL validation: HTTP/HTTPS for all video models, plus asset:// URIs for Seedance models.
	allowAssetURI := IsNewtokenSeedanceModel(spec.Name)
	for _, urls := range [][]string{
		req.FirstFrameURLs,
		req.LastFrameURLs,
		req.ReferenceImageURLs,
		req.ReferenceVideoURLs,
		req.ReferenceAudioURLs,
	} {
		for _, u := range urls {
			if !isValidAsyncVideoMaterialURL(u, allowAssetURI) {
				if allowAssetURI {
					return nil, spec, newAsyncMediaValidationError("invalid_media_url", "media reference URL %q must be an HTTP/HTTPS URL or asset:// URI", u)
				}
				return nil, spec, newAsyncMediaValidationError("invalid_media_url", "media reference URL %q must be an HTTP/HTTPS URL", u)
			}
		}
	}

	// Draft mode validation.
	if !spec.AllowDraft && (req.Draft || req.DraftTaskID != "") {
		return nil, spec, newAsyncMediaValidationError("draft_not_supported", "model %s does not support draft mode or draft_task_id", spec.ID)
	}
	if req.Draft && req.DraftTaskID != "" {
		return nil, spec, newAsyncMediaValidationError("invalid_draft_request", "cannot set both draft=true and draft_task_id")
	}

	// Resolution normalization & validation.
	if req.Resolution == "" {
		if req.Draft {
			req.Resolution = "480p"
		} else if req.DraftTaskID != "" {
			req.Resolution = "1080p"
		} else {
			req.Resolution = spec.DefaultResolution
		}
	} else {
		normRes, validRes := NormalizeAsyncVideoResolution(req.Resolution)
		if !validRes {
			return nil, spec, newAsyncMediaValidationError("invalid_resolution", "invalid resolution %q for model %s", req.Resolution, spec.ID)
		}
		req.Resolution = normRes
	}
	if !slices.Contains(spec.Resolutions, req.Resolution) {
		return nil, spec, newAsyncMediaValidationError("unsupported_resolution", "model %s does not support resolution %s (supported: %s)", spec.ID, req.Resolution, strings.Join(spec.Resolutions, ", "))
	}
	if req.Draft && req.Resolution != "480p" {
		return nil, spec, newAsyncMediaValidationError("invalid_draft_resolution", "draft mode only supports 480p resolution")
	}
	if req.DraftTaskID != "" {
		if req.Resolution != "1080p" && req.Resolution != "4k" {
			return nil, spec, newAsyncMediaValidationError("invalid_draft_upgrade_resolution", "draft_task_id upgrade only supports 1080p or 4k resolution")
		}
		if req.OmniTaskType != "" {
			return nil, spec, newAsyncMediaValidationError("invalid_draft_upgrade_params", "omni_reference_task_type is not allowed when upgrading a draft task")
		}
		if !req.DurationProvided {
			req.DurationSeconds = spec.DefaultDurationSec
		}
		return req, spec, nil
	}

	// Prompt validation.
	if spec.PromptRequired && req.Prompt == "" {
		return nil, spec, newAsyncMediaValidationError("prompt_required", "prompt is required for model %s", spec.ID)
	}
	if spec.MaxPromptRunes > 0 && utf8.RuneCountInString(req.Prompt) > spec.MaxPromptRunes {
		return nil, spec, newAsyncMediaValidationError("prompt_too_long", "prompt exceeds maximum length of %d characters for model %s", spec.MaxPromptRunes, spec.ID)
	}

	// First/last frame constraints.
	if len(req.FirstFrameURLs) > 1 {
		return nil, spec, newAsyncMediaValidationError("too_many_first_frames", "at most 1 first_frame is allowed")
	}
	if len(req.LastFrameURLs) > 1 {
		return nil, spec, newAsyncMediaValidationError("too_many_last_frames", "at most 1 last_frame is allowed")
	}
	if len(req.LastFrameURLs) > 0 && len(req.FirstFrameURLs) == 0 {
		return nil, spec, newAsyncMediaValidationError("last_frame_requires_first_frame", "last_frame requires first_frame to be provided")
	}
	if req.HasFirstOrLastFrame && req.HasAnyReferenceMaterial {
		return nil, spec, newAsyncMediaValidationError("mixed_frame_and_reference", "first_frame/last_frame cannot be mixed with reference images, videos, or audio")
	}

	// Reference material count constraints.
	maxImages := spec.MaxImages
	maxVideos := spec.MaxVideos
	maxAudios := spec.MaxAudios
	if req.HasVideoInput && spec.MaxImagesWithVideo > 0 {
		maxImages = spec.MaxImagesWithVideo
		maxVideos = spec.MaxVideosWithVideo
		maxAudios = spec.MaxAudiosWithVideo
	}
	if maxImages > 0 && len(req.ReferenceImageURLs) > maxImages {
		return nil, spec, newAsyncMediaValidationError("too_many_reference_images", "model %s allows at most %d reference images", spec.ID, maxImages)
	}
	if maxVideos > 0 && len(req.ReferenceVideoURLs) > maxVideos {
		return nil, spec, newAsyncMediaValidationError("too_many_reference_videos", "model %s allows at most %d reference videos", spec.ID, maxVideos)
	}
	if maxAudios > 0 && len(req.ReferenceAudioURLs) > maxAudios {
		return nil, spec, newAsyncMediaValidationError("too_many_reference_audios", "model %s allows at most %d reference audios", spec.ID, maxAudios)
	}
	if spec.MaxTotalRefs > 0 {
		totalRefs := len(req.ReferenceImageURLs) + len(req.ReferenceVideoURLs) + len(req.ReferenceAudioURLs)
		if totalRefs > spec.MaxTotalRefs {
			return nil, spec, newAsyncMediaValidationError("too_many_reference_assets", "model %s allows at most %d total reference assets", spec.ID, spec.MaxTotalRefs)
		}
	}
	if spec.AudioCannotBeAlone && len(req.ReferenceAudioURLs) > 0 && len(req.ReferenceImageURLs) == 0 && len(req.ReferenceVideoURLs) == 0 {
		return nil, spec, newAsyncMediaValidationError("audio_requires_visual_reference", "model %s does not allow reference_audio without reference_image or reference_video", spec.ID)
	}

	// Duration validation.
	if !req.DurationProvided {
		req.DurationSeconds = spec.DefaultDurationSec
	} else if req.DurationSeconds == -1 {
		if !spec.AllowAutoDuration {
			return nil, spec, newAsyncMediaValidationError("auto_duration_not_supported", "model %s does not support duration=-1", spec.ID)
		}
	} else {
		minDur := spec.MinDurationSec
		if req.HasVideoInput && spec.MinDurationWithVideoRefSec > minDur {
			minDur = spec.MinDurationWithVideoRefSec
		}
		if req.DurationSeconds < minDur || req.DurationSeconds > spec.MaxDurationSec {
			return nil, spec, newAsyncMediaValidationError("invalid_duration", "model %s duration must be between %d and %d seconds", spec.ID, minDur, spec.MaxDurationSec)
		}
	}

	// Ratio validation.
	if req.Ratio == "" {
		if !spec.OmitRatioWithFirstLastFrame || !req.HasFirstOrLastFrame {
			req.Ratio = spec.DefaultRatio
		}
	} else {
		lowerRatio := strings.ToLower(req.Ratio)
		switch lowerRatio {
		case "adaptive":
			if !spec.AllowAdaptiveRatio {
				return nil, spec, newAsyncMediaValidationError("adaptive_ratio_not_supported", "model %s does not support ratio=adaptive", spec.ID)
			}
			if spec.AdaptiveRatioRequiresVideo && !req.HasVideoInput {
				return nil, spec, newAsyncMediaValidationError("adaptive_ratio_requires_video", "model %s allows ratio=adaptive only when reference_video is provided", spec.ID)
			}
			req.Ratio = "adaptive"
		case "auto":
			if !spec.AllowAutoRatio {
				return nil, spec, newAsyncMediaValidationError("auto_ratio_not_supported", "model %s does not support ratio=auto", spec.ID)
			}
			req.Ratio = "auto"
		default:
			if !slices.Contains(spec.AllowedRatios, lowerRatio) {
				return nil, spec, newAsyncMediaValidationError("invalid_ratio", "model %s does not support ratio %q", spec.ID, req.Ratio)
			}
			req.Ratio = lowerRatio
		}
		if spec.OmitRatioWithFirstLastFrame && req.HasFirstOrLastFrame {
			req.Ratio = ""
		}
	}

	// omni_reference_task_type / task_type validation.
	if req.RawOmniTaskType != "" && req.RawTaskType != "" {
		normOmni := req.RawOmniTaskType
		normTask := req.RawTaskType
		if spec.MapReferenceToAutoTaskType {
			if normOmni == "reference" {
				normOmni = "auto"
			}
			if normTask == "reference" {
				normTask = "auto"
			}
		}
		if normOmni != normTask {
			return nil, spec, newAsyncMediaValidationError("conflicting_task_type", "omni_reference_task_type (%q) and task_type (%q) must match when both are provided", req.RawOmniTaskType, req.RawTaskType)
		}
	}
	if req.OmniTaskType != "" {
		if spec.ForbidOmniTaskType {
			return nil, spec, newAsyncMediaValidationError("omni_task_type_not_supported", "model %s does not support omni_reference_task_type", spec.ID)
		}
		if spec.MapReferenceToAutoTaskType && req.OmniTaskType == "reference" {
			req.OmniTaskType = "auto"
		}
		if !slices.Contains(spec.AllowedOmniTaskTypes, req.OmniTaskType) {
			return nil, spec, newAsyncMediaValidationError("invalid_omni_task_type", "model %s does not support omni_reference_task_type=%q (allowed: %s)", spec.ID, req.OmniTaskType, strings.Join(spec.AllowedOmniTaskTypes, ", "))
		}
		if req.OmniTaskType == "extend" && !req.HasVideoInput {
			return nil, spec, newAsyncMediaValidationError("extend_requires_reference_video", "omni_reference_task_type=extend requires at least one reference_video")
		}
		if req.OmniTaskType == "edit" && !req.HasVideoInput {
			return nil, spec, newAsyncMediaValidationError("edit_requires_reference_video", "omni_reference_task_type=edit requires at least one reference_video")
		}
	}

	return req, spec, nil
}

// ValidateAsyncAudioRequest parses and validates a seed-audio-1.5 request.
func ValidateAsyncAudioRequest(body []byte) (*ParsedAsyncAudioRequest, AsyncModelSpec, error) {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("invalid_request", "request body must be valid JSON")
	}
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("invalid_request", "request body must be a JSON object")
	}

	model := strings.TrimSpace(root.Get("model").String())
	if model == "" {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("missing_model", "model is required")
	}
	spec, ok := LookupAsyncModelSpec(model)
	if !ok || spec.MediaType != AsyncMediaTypeAudio {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("unsupported_model", "unsupported audio model %q", model)
	}

	req := &ParsedAsyncAudioRequest{
		Model:       spec.Name,
		RawModel:    model,
		Scenario:    strings.ToLower(strings.TrimSpace(root.Get("scenario").String())),
		Prompt:      strings.TrimSpace(root.Get("prompt").String()),
		VoiceID:     strings.TrimSpace(root.Get("voice_id").String()),
		ImageURLs:   dedupeNonEmptyStrings(extractURLList(root.Get("image_urls"))),
		AudioURLs:   dedupeNonEmptyStrings(extractURLList(root.Get("audio_urls"))),
		VideoURLs:   dedupeNonEmptyStrings(extractURLList(root.Get("video_urls"))),
		CallbackURL: strings.TrimSpace(root.Get("callback_url").String()),
	}

	if req.Prompt == "" {
		return nil, spec, newAsyncMediaValidationError("prompt_required", "prompt is required")
	}
	if req.CallbackURL != "" && !isPublicHTTPURL(req.CallbackURL) {
		return nil, spec, newAsyncMediaValidationError("invalid_callback_url", "callback_url must be an HTTP/HTTPS URL")
	}

	switch req.Scenario {
	case "text-reading":
		if req.VoiceID == "" {
			return nil, spec, newAsyncMediaValidationError("voice_id_required", "voice_id is required for text-reading scenario")
		}
		if utf8.RuneCountInString(req.Prompt) > 300 {
			return nil, spec, newAsyncMediaValidationError("prompt_too_long", "prompt must be <= 300 characters for text-reading scenario")
		}
		if len(req.ImageURLs) > 0 || len(req.AudioURLs) > 0 || len(req.VideoURLs) > 0 {
			return nil, spec, newAsyncMediaValidationError("media_not_allowed", "text-reading scenario does not accept image_urls, audio_urls, or video_urls")
		}
	case "omni-dubbing":
		if utf8.RuneCountInString(req.Prompt) > 10000 {
			return nil, spec, newAsyncMediaValidationError("prompt_too_long", "prompt must be <= 10000 characters for omni-dubbing scenario")
		}
		if len(req.ImageURLs) > 1 {
			return nil, spec, newAsyncMediaValidationError("too_many_images", "omni-dubbing allows at most 1 image_url")
		}
		if len(req.AudioURLs) > 6 {
			return nil, spec, newAsyncMediaValidationError("too_many_audios", "omni-dubbing allows at most 6 audio_urls")
		}
		if len(req.VideoURLs) > 1 {
			return nil, spec, newAsyncMediaValidationError("too_many_videos", "omni-dubbing allows at most 1 video_url")
		}
		if len(req.ImageURLs) > 0 && (len(req.AudioURLs) > 0 || len(req.VideoURLs) > 0) {
			return nil, spec, newAsyncMediaValidationError("conflicting_media_inputs", "image_urls cannot be combined with audio_urls or video_urls in omni-dubbing")
		}
	default:
		return nil, spec, newAsyncMediaValidationError("invalid_scenario", "scenario must be text-reading or omni-dubbing")
	}

	req.HasVideoInput = req.Scenario == "omni-dubbing" && len(req.VideoURLs) > 0
	return req, spec, nil
}

// ParseImagePixelSize parses "WxH" (case-insensitive) into positive width and height.
func ParseImagePixelSize(size string) (width, height int, ok bool) {
	s := strings.ToLower(strings.TrimSpace(size))
	if s == "" {
		return 0, 0, false
	}
	parts := strings.Split(s, "x")
	if len(parts) != 2 {
		return 0, 0, false
	}
	w, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

// ValidateAsyncImageRequest parses and validates an async image generation request
// (supporting both seedream-5.5 and muse-image-2.0 with separate model-specific rules).
func ValidateAsyncImageRequest(body []byte) (*ParsedAsyncImageRequest, AsyncModelSpec, error) {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("invalid_request", "request body must be valid JSON")
	}
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("invalid_request", "request body must be a JSON object")
	}

	model := strings.TrimSpace(root.Get("model").String())
	if model == "" {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("missing_model", "model is required")
	}
	spec, ok := LookupAsyncModelSpec(model)
	if !ok || spec.MediaType != AsyncMediaTypeImage {
		return nil, AsyncModelSpec{}, newAsyncMediaValidationError("unsupported_model", "unsupported image model %q", model)
	}

	if IsOairegboxMuseImageModel(spec.Name) {
		return validateMuseImageRequest(root, model, spec)
	}

	// ratio / aspect_ratio are explicitly forbidden on seedream-5.5.
	if strings.TrimSpace(root.Get("ratio").String()) != "" || strings.TrimSpace(root.Get("aspect_ratio").String()) != "" || strings.TrimSpace(root.Get("aspectRatio").String()) != "" {
		return nil, spec, newAsyncMediaValidationError("ratio_not_supported", "ratio is not supported; specify WxH in resolution or size instead")
	}

	req := &ParsedAsyncImageRequest{
		Model:    spec.Name,
		RawModel: model,
		Prompt:   strings.TrimSpace(root.Get("prompt").String()),
		N:        1,
	}

	// Resolution / size
	rawRes := strings.TrimSpace(firstNonEmptyGJSON(root, "resolution", "size"))
	if rawRes == "" {
		req.Resolution = spec.DefaultResolution
	} else {
		switch strings.ToUpper(rawRes) {
		case "1K":
			req.Resolution = "1K"
		case "1.5K":
			req.Resolution = "1.5K"
		case "2K":
			req.Resolution = "2K"
		default:
			w, h, parsed := ParseImagePixelSize(rawRes)
			if !parsed {
				return nil, spec, newAsyncMediaValidationError("invalid_resolution", "resolution %q must be 1K, 1.5K, 2K, or WxH", rawRes)
			}
			pixels := int64(w) * int64(h)
			if pixels < 921600 || pixels > AsyncImagePixelTier2KMax {
				return nil, spec, newAsyncMediaValidationError("resolution_out_of_range", "resolution %dx%d (%d px) is out of range [921600, %d]", w, h, pixels, AsyncImagePixelTier2KMax)
			}
			if w > 16*h || h > 16*w {
				return nil, spec, newAsyncMediaValidationError("aspect_ratio_out_of_range", "resolution %dx%d aspect ratio must be within 1:16 to 16:1", w, h)
			}
			req.Resolution = fmt.Sprintf("%dx%d", w, h)
			req.Width = w
			req.Height = h
			req.Pixels = pixels
		}
	}

	// Reference images (reference_images / image / images / image_urls)
	for _, key := range []string{"reference_images", "referenceImages", "image_urls", "imageUrls", "images", "image"} {
		req.ReferenceImageURLs = append(req.ReferenceImageURLs, extractURLList(root.Get(key))...)
	}
	req.ReferenceImageURLs = dedupeNonEmptyStrings(req.ReferenceImageURLs)
	if len(req.ReferenceImageURLs) > spec.MaxImages {
		return nil, spec, newAsyncMediaValidationError("too_many_reference_images", "seedream-5.5 allows at most %d reference_images", spec.MaxImages)
	}
	for _, imgURL := range req.ReferenceImageURLs {
		if !isPublicHTTPURL(imgURL) {
			return nil, spec, newAsyncMediaValidationError("invalid_reference_image_url", "reference_images must be public HTTP/HTTPS URLs")
		}
	}

	// provider_options.layer / layer
	if layerVal, exists := firstExistingGJSON(root, "provider_options.layer", "layer"); exists && layerVal.Type == gjson.True {
		req.Layer = true
	}
	if maxLayerVal, exists := firstExistingGJSON(root, "provider_options.layer_max_count", "layer_max_count"); exists && maxLayerVal.Type != gjson.Null {
		v, err := parseStrictIntGJSON(maxLayerVal)
		if err != nil {
			return nil, spec, newAsyncMediaValidationError("invalid_layer_max_count", "layer_max_count must be an integer")
		}
		req.LayerMaxCount = v
		req.LayerMaxProvided = true
	}

	// n
	if nVal := root.Get("n"); nVal.Exists() && nVal.Type != gjson.Null {
		v, err := parseStrictIntGJSON(nVal)
		if err != nil {
			return nil, spec, newAsyncMediaValidationError("invalid_n", "n must be an integer")
		}
		req.N = v
		req.NProvided = true
	}

	if req.Layer {
		if len(req.ReferenceImageURLs) != 1 {
			return nil, spec, newAsyncMediaValidationError("invalid_layer_reference_images", "layer decomposition requires exactly 1 reference image")
		}
		if req.LayerMaxProvided && (req.LayerMaxCount < 2 || req.LayerMaxCount > 30) {
			return nil, spec, newAsyncMediaValidationError("invalid_layer_max_count", "layer_max_count must be between 2 and 30")
		}
		if req.NProvided && req.N > 1 {
			return nil, spec, newAsyncMediaValidationError("layer_forbids_multiple_n", "layer decomposition does not support n > 1")
		}
		if req.N < 1 {
			return nil, spec, newAsyncMediaValidationError("invalid_n", "n must be >= 1")
		}
	} else {
		if req.Prompt == "" {
			return nil, spec, newAsyncMediaValidationError("prompt_required", "prompt is required when layer decomposition is not enabled")
		}
		if req.N < 1 || req.N > 16 {
			return nil, spec, newAsyncMediaValidationError("invalid_n", "n must be between 1 and 16")
		}
	}

	return req, spec, nil
}

func validateMuseImageRequest(root gjson.Result, rawModel string, spec AsyncModelSpec) (*ParsedAsyncImageRequest, AsyncModelSpec, error) {
	if root.Get("provider_options.layer").Type == gjson.True || root.Get("layer").Type == gjson.True {
		return nil, spec, newAsyncMediaValidationError("layer_not_supported", "model %s does not support layer decomposition", spec.ID)
	}

	req := &ParsedAsyncImageRequest{
		Model:          spec.Name,
		RawModel:       rawModel,
		Prompt:         strings.TrimSpace(root.Get("prompt").String()),
		NegativePrompt: strings.TrimSpace(root.Get("negative_prompt").String()),
		N:              1,
	}

	if req.Prompt == "" {
		return nil, spec, newAsyncMediaValidationError("prompt_required", "prompt is required for model %s", spec.ID)
	}

	// Reference images (reference_images / referenceImages / image_urls / imageUrls / images / image)
	for _, key := range []string{"reference_images", "referenceImages", "image_urls", "imageUrls", "images", "image"} {
		req.ReferenceImageURLs = append(req.ReferenceImageURLs, extractURLList(root.Get(key))...)
	}
	req.ReferenceImageURLs = dedupeNonEmptyStrings(req.ReferenceImageURLs)
	maxImages := spec.MaxImages
	if maxImages <= 0 {
		maxImages = 20
	}
	if len(req.ReferenceImageURLs) > maxImages {
		return nil, spec, newAsyncMediaValidationError("too_many_reference_images", "model %s allows at most %d reference images", spec.ID, maxImages)
	}
	for _, imgURL := range req.ReferenceImageURLs {
		if !isPublicHTTPURL(imgURL) {
			return nil, spec, newAsyncMediaValidationError("invalid_reference_image_url", "reference_images must be public HTTP/HTTPS URLs")
		}
	}

	// n: integer in [1, 4], default 1
	if nVal := root.Get("n"); nVal.Exists() && nVal.Type != gjson.Null {
		v, err := parseStrictIntGJSON(nVal)
		if err != nil {
			return nil, spec, newAsyncMediaValidationError("invalid_n", "n must be an integer")
		}
		req.N = v
		req.NProvided = true
	}
	if req.N < 1 || req.N > 4 {
		return nil, spec, newAsyncMediaValidationError("invalid_n", "n must be between 1 and 4 for model %s", spec.ID)
	}

	// aspect_ratio / aspectRatio / ratio / size (optional, must be in allowed ratios when provided)
	if rawRatio := strings.TrimSpace(firstNonEmptyGJSON(root, "aspect_ratio", "aspectRatio", "ratio", "size")); rawRatio != "" {
		normRatio := strings.ToLower(rawRatio)
		if !slices.Contains(spec.AllowedRatios, normRatio) {
			return nil, spec, newAsyncMediaValidationError("invalid_ratio", "model %s does not support aspect_ratio %q (allowed: %s)", spec.ID, rawRatio, strings.Join(spec.AllowedRatios, ", "))
		}
		req.AspectRatio = normRatio
	}

	// output_format (optional, png / jpeg / webp)
	if rawFormat := strings.TrimSpace(firstNonEmptyGJSON(root, "output_format", "outputFormat")); rawFormat != "" {
		normFormat := strings.ToLower(rawFormat)
		switch normFormat {
		case "png", "jpeg", "webp":
			req.OutputFormat = normFormat
		default:
			return nil, spec, newAsyncMediaValidationError("invalid_output_format", "model %s does not support output_format %q (allowed: png, jpeg, webp)", spec.ID, rawFormat)
		}
	}

	// seed (optional integer)
	if seedRes := root.Get("seed"); seedRes.Exists() && seedRes.Type != gjson.Null {
		val, err := parseStrictInt64GJSON(seedRes)
		if err != nil {
			return nil, spec, newAsyncMediaValidationError("invalid_seed", "seed must be an integer")
		}
		req.Seed = &val
	}

	return req, spec, nil
}

// ExtractReferenceVideoURLs extracts all reference video URLs from a raw video JSON payload.
func ExtractReferenceVideoURLs(body []byte) []string {
	parsed, err := ParseAsyncVideoRequest(body)
	if err != nil || parsed == nil {
		return nil
	}
	return parsed.ReferenceVideoURLs
}

func extractNestedMediaURL(item gjson.Result, field string) string {
	if v := strings.TrimSpace(item.Get(field + ".url").String()); v != "" {
		return v
	}
	if sub := item.Get(field); sub.Type == gjson.String {
		if v := strings.TrimSpace(sub.String()); v != "" {
			return v
		}
	}
	return strings.TrimSpace(item.Get("url").String())
}

func extractURLList(res gjson.Result) []string {
	if !res.Exists() || res.Type == gjson.Null {
		return nil
	}
	if res.Type == gjson.String {
		if v := strings.TrimSpace(res.String()); v != "" {
			return []string{v}
		}
		return nil
	}
	if res.IsObject() {
		if v := strings.TrimSpace(res.Get("url").String()); v != "" {
			return []string{v}
		}
		return nil
	}
	if !res.IsArray() {
		return nil
	}
	var out []string
	for _, item := range res.Array() {
		switch {
		case item.Type == gjson.String:
			if v := strings.TrimSpace(item.String()); v != "" {
				out = append(out, v)
			}
		case item.IsObject():
			if v := strings.TrimSpace(item.Get("url").String()); v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

func dedupeNonEmptyStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func firstNonEmptyGJSON(root gjson.Result, paths ...string) string {
	for _, p := range paths {
		r := root.Get(p)
		if r.Exists() && r.Type == gjson.String {
			if s := strings.TrimSpace(r.String()); s != "" {
				return s
			}
		}
	}
	return ""
}

func firstExistingGJSON(root gjson.Result, paths ...string) (gjson.Result, bool) {
	for _, p := range paths {
		r := root.Get(p)
		if r.Exists() {
			return r, true
		}
	}
	return gjson.Result{}, false
}

func parseStrictIntGJSON(r gjson.Result) (int, error) {
	v, err := parseStrictInt64GJSON(r)
	if err != nil {
		return 0, err
	}
	return int(v), nil
}

func parseStrictInt64GJSON(r gjson.Result) (int64, error) {
	switch r.Type {
	case gjson.Number:
		num := json.Number(r.Raw)
		if i, err := num.Int64(); err == nil {
			return i, nil
		}
		f := r.Float()
		if float64(int64(f)) == f {
			return int64(f), nil
		}
		return 0, errors.New("not an integer")
	case gjson.String:
		s := strings.TrimSpace(r.String())
		return strconv.ParseInt(s, 10, 64)
	default:
		return 0, errors.New("not an integer")
	}
}

func isPublicHTTPURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	return strings.TrimSpace(u.Host) != ""
}

// isSeedanceAssetURI checks whether raw is a valid Seedance asset library URI ("asset://<id>").
func isSeedanceAssetURI(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	const prefix = "asset://"
	if len(trimmed) <= len(prefix) || !strings.EqualFold(trimmed[:len(prefix)], prefix) {
		return false
	}
	rest := strings.TrimSpace(trimmed[len(prefix):])
	return rest != "" && !strings.ContainsAny(rest, " \t\r\n")
}

func isValidAsyncVideoMaterialURL(raw string, allowAssetURI bool) bool {
	if isPublicHTTPURL(raw) {
		return true
	}
	if allowAssetURI && isSeedanceAssetURI(raw) {
		return true
	}
	return false
}

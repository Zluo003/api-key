package service

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAsyncModelCatalogAllElevenModels(t *testing.T) {
	specs := ListAsyncModelSpecs()
	require.Len(t, specs, 11)

	expected := map[string]struct {
		mediaType       string
		platform        string
		defaultUpstream string
		alias           string
	}{
		"seedance-2.6-flash": {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.6-flash", "sdj-2.6-flash"},
		"seedance-2.6":       {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.6", "sdj-2.6"},
		"seedance-2.5":       {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.5", "sdj-2.5"},
		"seedance-2.5-flash": {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.5-flash", "sdj-2.5-flash"},
		"seedance-2.0":       {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.0", "sdj-2.0"},
		"seedance-2.0-fast":  {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.0-fast", "sdj-2.0-fast"},
		"seedance-2.0-mini":  {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.0-mini", "sdj-2.0-mini"},
		"happywan":           {AsyncMediaTypeVideo, PlatformAsyncVideo, "happywan", ""},
		"happywan-prime":     {AsyncMediaTypeVideo, PlatformAsyncVideo, "happywan-prime", ""},
		"seed-audio-1.5":     {AsyncMediaTypeAudio, PlatformAsyncAudio, "seed-audio-1.5", ""},
		"seedream-5.5":       {AsyncMediaTypeImage, PlatformAsyncImage, "seedream-5.5", ""},
	}

	for id, want := range expected {
		spec, ok := LookupAsyncModelSpec(id)
		require.True(t, ok, "missing model %s", id)
		require.Equal(t, id, spec.Name, id)
		require.Equal(t, id, spec.ID, id)
		require.Equal(t, want.mediaType, spec.MediaType, id)
		require.Equal(t, want.platform, spec.Platform, id)
		require.Equal(t, want.defaultUpstream, spec.DefaultUpstreamModel, id)
		require.Equal(t, id, CanonicalizeAsyncModelName(id))

		if want.alias != "" {
			aliasSpec, aliasOK := LookupAsyncModelSpec(want.alias)
			require.True(t, aliasOK, "missing alias %s", want.alias)
			require.Equal(t, id, aliasSpec.Name)
			require.Equal(t, want.defaultUpstream, aliasSpec.DefaultUpstreamModel)
			require.Equal(t, id, CanonicalizeAsyncModelName(want.alias))
			require.Equal(t, id, CanonicalizeAsyncModelName(" "+strings.ToUpper(want.alias)+" "))
		}
	}

	// Unknown model keeps trimmed lowercase
	require.Equal(t, "custom-video-v1", CanonicalizeAsyncModelName("  Custom-Video-V1  "))
	require.Equal(t, "", CanonicalizeAsyncModelName("   "))

	videoDefaults := DefaultAsyncModelIDs(PlatformAsyncVideo)
	require.Equal(t, []string{
		"seedance-2.6-flash",
		"seedance-2.6",
		"seedance-2.5",
		"seedance-2.5-flash",
		"seedance-2.0",
		"seedance-2.0-fast",
		"seedance-2.0-mini",
		"happywan",
		"happywan-prime",
	}, videoDefaults)
	require.Equal(t, []string{"seed-audio-1.5"}, DefaultAsyncModelIDs(PlatformAsyncAudio))
	require.Equal(t, []string{"seedream-5.5"}, DefaultAsyncModelIDs(PlatformAsyncImage))
}

func TestValidateAsyncVideoRequest_SDJ26Family(t *testing.T) {
	// seedance-2.6-flash: valid 1080p, 30s, extend with ref video
	req, spec, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.6-flash",
		"omni_reference_task_type": "extend",
		"content": [
			{"type": "text", "text": "continue flying"},
			{"type": "video_url", "role": "reference_video", "video_url": {"url": "https://cdn.example.com/a.mp4"}}
		],
		"resolution": "1080p",
		"duration": 30,
		"ratio": "16:9"
	}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6-flash", spec.Name)
	require.Equal(t, "seedance-2.6-flash", spec.ID)
	require.Equal(t, "sdj-2.6-flash", spec.DefaultUpstreamModel)
	require.Equal(t, "seedance-2.6-flash", req.Model)
	require.True(t, req.HasVideoInput)
	require.Equal(t, []string{"https://cdn.example.com/a.mp4"}, req.ReferenceVideoURLs)

	// Legacy alias sdj-2.6-flash also resolves to canonical seedance-2.6-flash
	reqAlias, specAlias, err := ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.6-flash","prompt":"hi","resolution":"720p","duration":5}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6-flash", reqAlias.Model)
	require.Equal(t, "sdj-2.6-flash", reqAlias.RawModel)
	require.Equal(t, "seedance-2.6-flash", specAlias.Name)

	// seedance-2.6-flash: forbids 4k, 480p, adaptive, draft, duration=-1
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","resolution":"4k"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","resolution":"480p"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","ratio":"adaptive"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","draft":true}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","duration":-1}`))
	require.Error(t, err)

	// seedance-2.6: supports 4k, forbids 480p, max total refs 50
	req, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6","prompt":"hi","resolution":"4k","duration":4}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6", req.Model)
	require.Equal(t, "4k", req.Resolution)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6","prompt":"hi","resolution":"480p"}`))
	require.Error(t, err)

	// seedance-2.6-flash total reference cap (10 imgs + 5 vids + 5 audios = 20 allowed; exceeding image cap 10 rejected)
	imgs11 := make([]string, 11)
	for i := range imgs11 {
		imgs11[i] = fmt.Sprintf(`"https://cdn.example.com/%d.jpg"`, i)
	}
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","reference_images":[` + strings.Join(imgs11, ",") + `]}`))
	require.Error(t, err)
}

func TestValidateAsyncVideoRequest_SDJ25Family(t *testing.T) {
	// sdj-2.5 supports draft=true (auto defaults to 480p) and draft_task_id (auto defaults to 1080p)
	req, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.5","prompt":"skyline","draft":true}`))
	require.NoError(t, err)
	require.Equal(t, "480p", req.Resolution)
	require.True(t, req.Draft)

	req, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.5","draft_task_id":"task_draft_1"}`))
	require.NoError(t, err)
	require.Equal(t, "1080p", req.Resolution)
	require.Equal(t, "task_draft_1", req.DraftTaskID)

	// draft upgrade forbids omni_reference_task_type
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.5","draft_task_id":"task_draft_1","resolution":"4k","omni_reference_task_type":"edit"}`))
	require.Error(t, err)

	// sdj-2.5 maps reference -> auto and allows duration=-1 & ratio=adaptive/auto
	req, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "sdj-2.5",
		"prompt": "test",
		"omni_reference_task_type": "reference",
		"referenceVideos": ["https://cdn.example.com/v1.mp4"],
		"duration": -1,
		"ratio": "adaptive"
	}`))
	require.NoError(t, err)
	require.Equal(t, "auto", req.OmniTaskType)
	require.Equal(t, -1, req.DurationSeconds)
	require.Equal(t, "adaptive", req.Ratio)
	require.True(t, req.HasVideoInput)

	// sdj-2.5-flash forbids extend and enforces reduced image limit (10) when video input is present
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "sdj-2.5-flash",
		"prompt": "test",
		"omni_reference_task_type": "extend",
		"video_urls": ["https://cdn.example.com/v1.mp4"]
	}`))
	require.Error(t, err)

	imgs11 := make([]string, 11)
	for i := range imgs11 {
		imgs11[i] = fmt.Sprintf(`"https://cdn.example.com/%d.jpg"`, i)
	}
	// Without video: 11 images allowed (cap 30)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.5-flash","prompt":"hi","referenceImages":[` + strings.Join(imgs11, ",") + `]}`))
	require.NoError(t, err)
	// With video: 11 images rejected (cap 10)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.5-flash","prompt":"hi","referenceImages":[` + strings.Join(imgs11, ",") + `],"videos":["https://cdn.example.com/v.mp4"]}`))
	require.Error(t, err)
}

func TestValidateAsyncVideoRequest_SDJ20Family(t *testing.T) {
	// sdj-2.0 forbids omni_reference_task_type and duration > 15
	_, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.0","prompt":"hi","omni_reference_task_type":"auto"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.0","prompt":"hi","duration":16}`))
	require.Error(t, err)

	// sdj-2.0-mini: duration 4 allowed without ref video, but >=5 required with ref video
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.0-mini","prompt":"hi","duration":4}`))
	require.NoError(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.0-mini","prompt":"hi","duration":4,"video_url":"https://cdn.example.com/v.mp4"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"sdj-2.0-mini","prompt":"hi","duration":5,"video_url":"https://cdn.example.com/v.mp4"}`))
	require.NoError(t, err)
}

func TestValidateAsyncVideoRequest_HappyWanFamily(t *testing.T) {
	for _, model := range []string{"happywan", "happywan-prime"} {
		// Requires prompt
		_, _, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q}`, model)))
		require.Error(t, err)

		// Forbids duration=-1 and duration > 45 and 4k
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","duration":-1}`, model)))
		require.Error(t, err)
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","duration":46}`, model)))
		require.Error(t, err)
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","resolution":"4k"}`, model)))
		require.Error(t, err)

		// adaptive ratio only allowed with reference video
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","ratio":"adaptive"}`, model)))
		require.Error(t, err)
		req, _, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","ratio":"adaptive","duration":45,"reference_videos":["https://cdn.example.com/v.mp4"]}`, model)))
		require.NoError(t, err)
		require.Equal(t, 45, req.DurationSeconds)
		require.True(t, req.HasVideoInput)

		// audio cannot be passed alone without image or video
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","reference_audios":["https://cdn.example.com/a.mp3"]}`, model)))
		require.Error(t, err)

		// extend requires reference video
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","omni_reference_task_type":"extend"}`, model)))
		require.Error(t, err)

		// first/last frame constraints
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","last_frame":"https://cdn.example.com/end.jpg"}`, model)))
		require.Error(t, err)
		_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"hi","first_frame":"https://cdn.example.com/start.jpg","reference_images":["https://cdn.example.com/ref.jpg"]}`, model)))
		require.Error(t, err)
	}
}

func TestValidateAsyncAudioRequest_SeedAudio15(t *testing.T) {
	// Valid text-reading
	req, spec, err := ValidateAsyncAudioRequest([]byte(`{
		"model": "seed-audio-1.5",
		"scenario": "text-reading",
		"voice_id": "6954271730848240136",
		"prompt": "Hello world"
	}`))
	require.NoError(t, err)
	require.Equal(t, "seed-audio-1.5", spec.ID)
	require.False(t, req.HasVideoInput)

	// text-reading missing voice_id
	_, _, err = ValidateAsyncAudioRequest([]byte(`{"model":"seed-audio-1.5","scenario":"text-reading","prompt":"hi"}`))
	require.Error(t, err)

	// text-reading forbids media
	_, _, err = ValidateAsyncAudioRequest([]byte(`{"model":"seed-audio-1.5","scenario":"text-reading","voice_id":"1","prompt":"hi","video_urls":["https://example.com/a.mp4"]}`))
	require.Error(t, err)

	// text-reading prompt > 300 chars
	_, _, err = ValidateAsyncAudioRequest([]byte(fmt.Sprintf(`{"model":"seed-audio-1.5","scenario":"text-reading","voice_id":"1","prompt":%q}`, strings.Repeat("你", 301))))
	require.Error(t, err)

	// omni-dubbing with video triggers HasVideoInput
	req, _, err = ValidateAsyncAudioRequest([]byte(`{
		"model": "seed-audio-1.5",
		"scenario": "omni-dubbing",
		"prompt": "dramatic narration",
		"video_urls": ["https://example.com/scene.mp4"],
		"audio_urls": ["https://example.com/a1.mp3"]
	}`))
	require.NoError(t, err)
	require.True(t, req.HasVideoInput)

	// omni-dubbing image_urls mutually exclusive with audio_urls/video_urls
	_, _, err = ValidateAsyncAudioRequest([]byte(`{
		"model": "seed-audio-1.5",
		"scenario": "omni-dubbing",
		"prompt": "narrate",
		"image_urls": ["https://example.com/img.png"],
		"video_urls": ["https://example.com/v.mp4"]
	}`))
	require.Error(t, err)
}

func TestValidateAsyncImageRequest_Seedream55(t *testing.T) {
	// Valid text-to-image with custom WxH
	req, spec, err := ValidateAsyncImageRequest([]byte(`{
		"model": "seedream-5.5",
		"prompt": "nordic coffee cup",
		"size": "2048x1152"
	}`))
	require.NoError(t, err)
	require.Equal(t, "seedream-5.5", spec.ID)
	require.Equal(t, "2048x1152", req.Resolution)
	require.Equal(t, int64(2048*1152), req.Pixels)

	// Forbids ratio / aspect_ratio
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"cup","ratio":"16:9"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"cup","aspect_ratio":"16:9"}`))
	require.Error(t, err)

	// Pixel bounds & aspect ratio bounds
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"cup","resolution":"500x500"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"cup","resolution":"3000x3000"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"cup","resolution":"5000x200"}`))
	require.Error(t, err)

	// Layer decomposition: prompt optional, requires exactly 1 reference image, layer_max_count 2..30, forbids n>1
	req, _, err = ValidateAsyncImageRequest([]byte(`{
		"model": "seedream-5.5",
		"resolution": "1K",
		"reference_images": ["https://example.com/poster.png"],
		"provider_options": {"layer": true, "layer_max_count": 5}
	}`))
	require.NoError(t, err)
	require.True(t, req.Layer)
	require.Equal(t, 5, req.LayerMaxCount)

	// Layer decomposition with 0 or 2 images fails
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","provider_options":{"layer":true}}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","reference_images":["https://a.com/1.png","https://a.com/2.png"],"provider_options":{"layer":true}}`))
	require.Error(t, err)
	// Layer decomposition forbids n > 1 and layer_max_count out of range
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","reference_images":["https://a.com/1.png"],"n":2,"provider_options":{"layer":true}}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","reference_images":["https://a.com/1.png"],"provider_options":{"layer":true,"layer_max_count":31}}`))
	require.Error(t, err)
	// Rejects non-HTTP reference URL (data:)
	_, _, err = ValidateAsyncImageRequest([]byte(`{"model":"seedream-5.5","prompt":"edit","reference_images":["data:image/png;base64,AAAA"]}`))
	require.Error(t, err)
}

func TestExtractReferenceVideoURLsAliases(t *testing.T) {
	urls := ExtractReferenceVideoURLs([]byte(`{
		"model": "sdj-2.5",
		"content": [{"type":"video_url","role":"reference_video","video_url":{"url":"https://a.com/1.mp4"}}],
		"reference_videos": ["https://a.com/2.mp4"],
		"referenceVideos": ["https://a.com/3.mp4"],
		"video_urls": ["https://a.com/4.mp4"],
		"videoUrls": ["https://a.com/5.mp4"],
		"videos": ["https://a.com/6.mp4"],
		"video_url": "https://a.com/1.mp4"
	}`))
	require.Equal(t, []string{
		"https://a.com/1.mp4",
		"https://a.com/2.mp4",
		"https://a.com/3.mp4",
		"https://a.com/4.mp4",
		"https://a.com/5.mp4",
		"https://a.com/6.mp4",
	}, urls)
}

func TestValidateAsyncVideoRequest_UnifiedTaskTypeAndOptionalFields(t *testing.T) {
	// 1. task_type as unified alias on seedance-2.5 maps reference -> auto
	req, spec, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.5",
		"prompt": "cinematic pan",
		"task_type": "reference",
		"reference_videos": ["https://cdn.example.com/v1.mp4"],
		"seed": 42,
		"watermark": false,
		"callback_url": "https://hooks.example.com/cb"
	}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.5", spec.Name)
	require.Equal(t, "auto", req.OmniTaskType)
	require.NotNil(t, req.Seed)
	require.Equal(t, int64(42), *req.Seed)
	require.NotNil(t, req.Watermark)
	require.False(t, *req.Watermark)
	require.Equal(t, "https://hooks.example.com/cb", req.CallbackURL)

	// 2. Both omni_reference_task_type and task_type matching (including reference <-> auto equivalence on 2.5)
	req, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.5",
		"prompt": "matching",
		"omni_reference_task_type": "auto",
		"task_type": "reference",
		"reference_videos": ["https://cdn.example.com/v1.mp4"]
	}`))
	require.NoError(t, err)
	require.Equal(t, "auto", req.OmniTaskType)

	// 3. Conflicting omni_reference_task_type and task_type rejected
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.6",
		"prompt": "conflict",
		"omni_reference_task_type": "edit",
		"task_type": "extend",
		"reference_videos": ["https://cdn.example.com/v1.mp4"]
	}`))
	var valErr *AsyncMediaValidationError
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "conflicting_task_type", valErr.Code)

	// 4. seedance-2.0 forbids task_type as well
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.0",
		"prompt": "hi",
		"task_type": "auto"
	}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "omni_task_type_not_supported", valErr.Code)

	// 5. Invalid callback_url rejected
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.6",
		"prompt": "hi",
		"callback_url": "ftp://invalid.example.com/cb"
	}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "invalid_callback_url", valErr.Code)

	// 6. content[] draft_task extracts draft_task_id
	req, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.5",
		"content": [{"type": "draft_task", "draft_task": {"id": "task_draft_99"}}],
		"resolution": "4k"
	}`))
	require.NoError(t, err)
	require.Equal(t, "task_draft_99", req.DraftTaskID)
	require.Equal(t, "4k", req.Resolution)
}

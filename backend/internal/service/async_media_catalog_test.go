package service

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAsyncModelCatalogAllThirteenModels(t *testing.T) {
	specs := ListAsyncModelSpecs()
	require.Len(t, specs, 13)

	expected := map[string]struct {
		mediaType       string
		platform        string
		defaultUpstream string
		aliases         []string
	}{
		"seedance-2.6-flash": {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.6-flash", []string{"sdj-2.6-flash"}},
		"seedance-2.6":       {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.6", []string{"sdj-2.6"}},
		"seedance-2.5":       {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.5", []string{"sdj-2.5"}},
		"seedance-2.5-flash": {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.5-flash", []string{"sdj-2.5-flash"}},
		"seedance-2.0":       {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.0", []string{"sdj-2.0"}},
		"seedance-2.0-fast":  {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.0-fast", []string{"sdj-2.0-fast"}},
		"seedance-2.0-mini":  {AsyncMediaTypeVideo, PlatformAsyncVideo, "sdj-2.0-mini", []string{"sdj-2.0-mini"}},
		"happywan":           {AsyncMediaTypeVideo, PlatformAsyncVideo, "happywan", nil},
		"happywan-prime":     {AsyncMediaTypeVideo, PlatformAsyncVideo, "happywan-prime", nil},
		"muse-video-2.0":     {AsyncMediaTypeVideo, PlatformAsyncVideo, "muse-video-2.0", []string{"musevideo-2.0", "muse_video_2.0"}},
		"seed-audio-1.5":     {AsyncMediaTypeAudio, PlatformAsyncAudio, "seed-audio-1.5", nil},
		"seedream-5.5":       {AsyncMediaTypeImage, PlatformAsyncImage, "seedream-5.5", nil},
		"muse-image-2.0":     {AsyncMediaTypeImage, PlatformAsyncImage, "muse-image-2.0", []string{"muse-image-2"}},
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

		for _, alias := range want.aliases {
			aliasSpec, aliasOK := LookupAsyncModelSpec(alias)
			require.True(t, aliasOK, "missing alias %s", alias)
			require.Equal(t, id, aliasSpec.Name)
			require.Equal(t, want.defaultUpstream, aliasSpec.DefaultUpstreamModel)
			require.Equal(t, id, CanonicalizeAsyncModelName(alias))
			require.Equal(t, id, CanonicalizeAsyncModelName(" "+strings.ToUpper(alias)+" "))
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
		"muse-video-2.0",
	}, videoDefaults)
	require.Equal(t, []string{"seed-audio-1.5"}, DefaultAsyncModelIDs(PlatformAsyncAudio))
	require.Equal(t, []string{"seedream-5.5", "muse-image-2.0"}, DefaultAsyncModelIDs(PlatformAsyncImage))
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
	require.Equal(t, []string{"480p", "720p", "1080p"}, specAlias.Resolutions)
	require.Equal(t, "720p", specAlias.DefaultResolution)

	// seedance-2.6-flash: supports 480p/720p/1080p (default 720p), forbids 4k, adaptive, draft; allows duration=-1
	reqDefaultRes, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi"}`))
	require.NoError(t, err)
	require.Equal(t, "720p", reqDefaultRes.Resolution)
	req480, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","resolution":"480p"}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6-flash", req480.Model)
	require.Equal(t, "480p", req480.Resolution)
	req480Official, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"doubao-seedance-2-6-flash-261215","content":[{"type":"text","text":"hi"}],"resolution":"480p"}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6-flash", req480Official.Model)
	require.Equal(t, "480p", req480Official.Resolution)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","resolution":"4k"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","ratio":"adaptive"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","draft":true}`))
	require.Error(t, err)
	reqAutoDur, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.6-flash","prompt":"hi","duration":-1}`))
	require.NoError(t, err)
	require.Equal(t, -1, reqAutoDur.DurationSeconds)
	require.True(t, reqAutoDur.DurationProvided)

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

func TestAsyncMediaCatalog_MuseVideo20Validation(t *testing.T) {
	TestAsyncModelCatalogAllThirteenModels(t)
	TestValidateAsyncVideoRequest_MuseVideo20(t)
}

func TestValidateAsyncVideoRequest_MuseVideo20(t *testing.T) {
	// 1. Canonical name & aliases normalize to muse-video-2.0 with defaults (720p, 5s, 16:9, output_only)
	for _, rawModel := range []string{"muse-video-2.0", "musevideo-2.0", "muse_video_2.0", " MUSEVIDEO-2.0 "} {
		req, spec, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"ocean sunrise"}`, rawModel)))
		require.NoError(t, err, rawModel)
		require.Equal(t, "muse-video-2.0", req.Model)
		require.Equal(t, "muse-video-2.0", spec.ID)
		require.Equal(t, "muse-video-2.0", spec.DefaultUpstreamModel)
		require.Equal(t, AsyncVideoUpstreamProtocolMuse, spec.UpstreamProtocol)
		require.Equal(t, VideoInputDurationRuleOutputOnly, spec.DefaultVideoBillingRule)
		require.Equal(t, "720p", req.Resolution)
		require.Equal(t, 5, req.DurationSeconds)
		require.Equal(t, "16:9", req.Ratio)
	}

	// 2. Resolution: only 720p is allowed
	for _, okRes := range []string{"720p", "720P", "720", "hd"} {
		req, _, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"hi","resolution":%q}`, okRes)))
		require.NoError(t, err, okRes)
		require.Equal(t, "720p", req.Resolution)
	}
	for _, badRes := range []string{"480p", "1080p", "4k", "2k"} {
		_, _, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"hi","resolution":%q}`, badRes)))
		require.Error(t, err, badRes)
	}

	// 3. Duration: 4..30 integer; forbids -1, <4, >30 (including 31 and 60)
	for _, okDur := range []int{4, 5, 10, 20, 30} {
		req, spec, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"hi","duration":%d}`, okDur)))
		require.NoError(t, err, okDur)
		require.Equal(t, okDur, req.DurationSeconds)
		require.Equal(t, 30, spec.MaxDurationSec)
	}
	_, _, errAutoDur := ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","duration":-1}`))
	var autoDurErr *AsyncMediaValidationError
	require.ErrorAs(t, errAutoDur, &autoDurErr)
	require.Equal(t, "auto_duration_not_supported", autoDurErr.Code)

	for _, badDur := range []int{0, 3, 31, 45, 60} {
		_, _, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"hi","duration":%d}`, badDur)))
		var durErr *AsyncMediaValidationError
		require.ErrorAs(t, err, &durErr, badDur)
		require.Equal(t, "invalid_duration", durErr.Code, badDur)
	}

	// 4. Ratios: 16:9, 9:16, 1:1, 4:3, 3:4, adaptive (without requiring ref video); forbids 21:9, auto & unknown
	museSpec, ok := LookupAsyncModelSpec("muse-video-2.0")
	require.True(t, ok)
	require.Equal(t, 30, museSpec.MaxDurationSec)
	require.Equal(t, []string{"16:9", "9:16", "1:1", "4:3", "3:4"}, museSpec.AllowedRatios)
	require.NotContains(t, museSpec.AllowedRatios, "21:9")
	require.True(t, museSpec.AllowAdaptiveRatio)

	for _, okRatio := range []string{"16:9", "9:16", "1:1", "4:3", "3:4", "adaptive", "ADAPTIVE"} {
		req, _, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"hi","ratio":%q}`, okRatio)))
		require.NoError(t, err, okRatio)
		require.Equal(t, strings.ToLower(okRatio), req.Ratio)
	}
	var ratioValErr *AsyncMediaValidationError
	_, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","ratio":"21:9"}`))
	require.ErrorAs(t, err, &ratioValErr)
	require.Equal(t, "invalid_ratio", ratioValErr.Code)

	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"musevideo-2.0","prompt":"hi","aspect_ratio":"21:9"}`))
	require.ErrorAs(t, err, &ratioValErr)
	require.Equal(t, "invalid_ratio", ratioValErr.Code)

	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","ratio":"auto"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","ratio":"2:1"}`))
	require.Error(t, err)

	// Other video models (e.g. seedance-* / happywan) still support 21:9
	for _, otherModel := range []string{"seedance-2.6", "seedance-2.0", "happywan"} {
		otherReq, _, otherErr := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":%q,"prompt":"wide shot","ratio":"21:9"}`, otherModel)))
		require.NoError(t, otherErr, otherModel)
		require.Equal(t, "21:9", otherReq.Ratio, otherModel)
	}

	// 5. Draft and omni task_type are forbidden
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","draft":true}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","task_type":"edit"}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","omni_reference_task_type":"extend"}`))
	require.Error(t, err)

	// 6. First/last frame constraints & mutual exclusion with reference assets; ratio cleared for first/last frame
	req, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "muse-video-2.0",
		"prompt": "smooth transition",
		"first_frame": "https://cdn.example.com/first.jpg",
		"last_frame": "https://cdn.example.com/last.jpg",
		"ratio": "16:9"
	}`))
	require.NoError(t, err)
	require.True(t, req.HasFirstOrLastFrame)
	require.Equal(t, []string{"https://cdn.example.com/first.jpg"}, req.FirstFrameURLs)
	require.Equal(t, []string{"https://cdn.example.com/last.jpg"}, req.LastFrameURLs)
	require.Empty(t, req.Ratio, "muse-video-2.0 must clear ratio when first/last frame is provided")

	// last_frame without first_frame rejected
	_, _, err = ValidateAsyncVideoRequest([]byte(`{"model":"muse-video-2.0","prompt":"hi","last_image":"https://cdn.example.com/last.jpg"}`))
	require.Error(t, err)

	// first/last frame mixed with reference images / videos / audios rejected with mixed_frame_and_reference
	var valErr *AsyncMediaValidationError
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "muse-video-2.0",
		"prompt": "bad mix",
		"first_image": "https://cdn.example.com/first.jpg",
		"referenceImages": ["https://cdn.example.com/ref.jpg"]
	}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "mixed_frame_and_reference", valErr.Code)

	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "muse-video-2.0",
		"prompt": "bad mix video",
		"first_frame": "https://cdn.example.com/first.jpg",
		"reference_videos": ["https://cdn.example.com/ref.mp4"]
	}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "mixed_frame_and_reference", valErr.Code)

	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "muse-video-2.0",
		"prompt": "bad mix audio",
		"first_frame": "https://cdn.example.com/first.jpg",
		"reference_audios": ["https://cdn.example.com/ref.mp3"]
	}`))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "mixed_frame_and_reference", valErr.Code)

	// 7. Reference asset caps: <=20 images, <=5 videos, <=5 audios, <=30 total
	makeURLs := func(prefix, ext string, n int) string {
		items := make([]string, n)
		for i := range items {
			items[i] = fmt.Sprintf(`"https://cdn.example.com/%s_%d.%s"`, prefix, i, ext)
		}
		return strings.Join(items, ",")
	}
	reqMax, specMax, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{
		"model": "muse-video-2.0",
		"prompt": "max assets",
		"referenceImages": [%s],
		"referenceVideos": [%s],
		"referenceAudios": [%s],
		"duration": 30
	}`, makeURLs("img", "jpg", 20), makeURLs("vid", "mp4", 5), makeURLs("aud", "mp3", 5))))
	require.NoError(t, err)
	require.Equal(t, 30, specMax.MaxTotalRefs)
	require.Len(t, reqMax.ReferenceImageURLs, 20)
	require.Len(t, reqMax.ReferenceVideoURLs, 5)
	require.Len(t, reqMax.ReferenceAudioURLs, 5)
	require.True(t, reqMax.HasVideoInput)

	_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"too many imgs","reference_images":[%s]}`, makeURLs("img", "jpg", 21))))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "too_many_reference_images", valErr.Code)

	_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"too many vids","reference_videos":[%s]}`, makeURLs("vid", "mp4", 6))))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "too_many_reference_videos", valErr.Code)

	_, _, err = ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{"model":"muse-video-2.0","prompt":"too many auds","reference_audios":[%s]}`, makeURLs("aud", "mp3", 6))))
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "too_many_reference_audios", valErr.Code)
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

func TestNewtokenSeedanceCatalogAndAssetURIValidation(t *testing.T) {
	expected := map[string]string{
		"seedance-2.0":       "doubao-seedance-2-0-260128",
		"seedance-2.0-fast":  "doubao-seedance-2-0-fast-260128",
		"seedance-2.0-mini":  "doubao-seedance-2-0-mini-260615",
		"seedance-2.5":       "doubao-seedance-2-5-260628",
		"seedance-2.5-flash": "doubao-seedance-2-5-flash-261115",
		"seedance-2.6":       "doubao-seedance-2-6-261215",
		"seedance-2.6-flash": "doubao-seedance-2-6-flash-261215",
	}
	require.Len(t, NewtokenSeedanceModelIDs(), 7)
	for canonical, official := range expected {
		gotOfficial, ok := LookupNewtokenUpstreamModel(canonical)
		require.True(t, ok, canonical)
		require.Equal(t, official, gotOfficial)
		require.True(t, IsNewtokenSeedanceModel(canonical))
		require.Equal(t, canonical, CanonicalizeAsyncModelName(official))
		require.Equal(t, official, DefaultAsyncUpstreamModelForAdapter(canonical, AsyncVideoUpstreamAdapterNewtoken))
	}
	for _, nonSeedance := range []string{"happywan", "happywan-prime", "muse-video-2.0", "seed-audio-1.5", "seedream-5.5"} {
		require.False(t, IsNewtokenSeedanceModel(nonSeedance))
	}

	// Seedance accepts asset:// URIs across image/video/audio references
	req, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-6-261215",
		"content": [
			{"type": "text", "text": "combine assets"},
			{"type": "image_url", "role": "reference_image", "image_url": {"url": "asset://ast-img-1"}},
			{"type": "video_url", "role": "reference_video", "video_url": {"url": "asset://ast-vid-1"}},
			{"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "asset://ast-aud-1"}}
		],
		"resolution": "1080p",
		"duration": -1
	}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6", req.Model)
	require.Equal(t, -1, req.DurationSeconds)
	require.Equal(t, []string{"asset://ast-img-1"}, req.ReferenceImageURLs)
	require.Equal(t, []string{"asset://ast-vid-1"}, req.ReferenceVideoURLs)
	require.Equal(t, []string{"asset://ast-aud-1"}, req.ReferenceAudioURLs)

	// Non-Seedance rejects asset:// URI; invalid schemes rejected for all models
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "happywan",
		"prompt": "test",
		"reference_images": ["asset://ast-img-1"]
	}`))
	require.Error(t, err)
	_, _, err = ValidateAsyncVideoRequest([]byte(`{
		"model": "seedance-2.6",
		"prompt": "test",
		"reference_images": ["ftp://example.com/a.jpg"]
	}`))
	require.Error(t, err)

	// DraftFlag distinguishes explicit false vs omitted vs true
	reqFalse, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.5","prompt":"hi","draft":false,"resolution":"720p"}`))
	require.NoError(t, err)
	require.NotNil(t, reqFalse.DraftFlag)
	require.False(t, *reqFalse.DraftFlag)
	require.False(t, reqFalse.Draft)

	reqOmitted, _, err := ValidateAsyncVideoRequest([]byte(`{"model":"seedance-2.5","prompt":"hi","resolution":"720p"}`))
	require.NoError(t, err)
	require.Nil(t, reqOmitted.DraftFlag)
}

func TestValidateAsyncVideoRequest_VolcengineOfficialContentAndDraftTaskAndImageRoleDefaults(t *testing.T) {
	// 1. All 7 official doubao-seedance-* model IDs parse and validate cleanly.
	officialModels := map[string]string{
		"doubao-seedance-2-6-flash-261215": "seedance-2.6-flash",
		"doubao-seedance-2-6-261215":       "seedance-2.6",
		"doubao-seedance-2-5-260628":       "seedance-2.5",
		"doubao-seedance-2-5-flash-261115": "seedance-2.5-flash",
		"doubao-seedance-2-0-260128":       "seedance-2.0",
		"doubao-seedance-2-0-fast-260128":  "seedance-2.0-fast",
		"doubao-seedance-2-0-mini-260615":  "seedance-2.0-mini",
	}
	for official, canonical := range officialModels {
		req, spec, err := ValidateAsyncVideoRequest([]byte(fmt.Sprintf(`{
			"model": %q,
			"content": [{"type": "text", "text": "volcengine official prompt"}],
			"resolution": "720p",
			"duration": 5,
			"ratio": "16:9"
		}`, official)))
		require.NoError(t, err, official)
		require.Equal(t, canonical, req.Model, official)
		require.Equal(t, canonical, spec.Name, official)
		require.Equal(t, official, req.RawModel, official)
	}

	// 2. seedance-2.5 official draft_task upgrade without any text item passes validation.
	reqDraft, specDraft, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-5-260628",
		"content": [{"type": "draft_task", "draft_task": {"id": "amv_draft_123"}}],
		"resolution": "1080p"
	}`))
	require.NoError(t, err)
	require.Equal(t, "seedance-2.5", reqDraft.Model)
	require.Equal(t, "seedance-2.5", specDraft.Name)
	require.Equal(t, "amv_draft_123", reqDraft.DraftTaskID)
	require.Equal(t, "1080p", reqDraft.Resolution)
	require.Empty(t, reqDraft.Prompt)

	// 3. Single content[].image_url without role defaults to first_frame (Volcengine I2V convention).
	reqSingleNoRole, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-6-261215",
		"content": [
			{"type": "text", "text": "gentle camera zoom"},
			{"type": "image_url", "image_url": {"url": "https://cdn.example.com/start.jpg"}}
		],
		"resolution": "720p"
	}`))
	require.NoError(t, err)
	require.Equal(t, []string{"https://cdn.example.com/start.jpg"}, reqSingleNoRole.FirstFrameURLs)
	require.Empty(t, reqSingleNoRole.ReferenceImageURLs)
	require.True(t, reqSingleNoRole.HasFirstOrLastFrame)

	// 4. First image without role paired with explicit role=last_frame passes as first_frame + last_frame.
	reqPairNoFirstRole, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-6-261215",
		"content": [
			{"type": "text", "text": "smooth morph"},
			{"type": "image_url", "image_url": {"url": "https://cdn.example.com/first.jpg"}},
			{"type": "image_url", "role": "last_frame", "image_url": {"url": "https://cdn.example.com/last.jpg"}}
		],
		"resolution": "720p"
	}`))
	require.NoError(t, err)
	require.Equal(t, []string{"https://cdn.example.com/first.jpg"}, reqPairNoFirstRole.FirstFrameURLs)
	require.Equal(t, []string{"https://cdn.example.com/last.jpg"}, reqPairNoFirstRole.LastFrameURLs)
	require.Empty(t, reqPairNoFirstRole.ReferenceImageURLs)

	// 5. Multiple content[].image_url items without role fall back to reference_image (omni-reference).
	reqMultiNoRole, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-6-261215",
		"content": [
			{"type": "text", "text": "combine both characters"},
			{"type": "image_url", "image_url": {"url": "https://cdn.example.com/a.jpg"}},
			{"type": "image_url", "image_url": {"url": "https://cdn.example.com/b.jpg"}}
		],
		"resolution": "720p"
	}`))
	require.NoError(t, err)
	require.Empty(t, reqMultiNoRole.FirstFrameURLs)
	require.Equal(t, []string{"https://cdn.example.com/a.jpg", "https://cdn.example.com/b.jpg"}, reqMultiNoRole.ReferenceImageURLs)

	// 6. Single unroled image accompanied by a reference_video falls back to reference_image (not mixed frame+ref).
	reqWithVideo, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-6-261215",
		"content": [
			{"type": "text", "text": "style transfer"},
			{"type": "image_url", "image_url": {"url": "https://cdn.example.com/style.jpg"}},
			{"type": "video_url", "role": "reference_video", "video_url": {"url": "https://cdn.example.com/clip.mp4"}}
		],
		"resolution": "720p"
	}`))
	require.NoError(t, err)
	require.Empty(t, reqWithVideo.FirstFrameURLs)
	require.Equal(t, []string{"https://cdn.example.com/style.jpg"}, reqWithVideo.ReferenceImageURLs)
	require.True(t, reqWithVideo.HasVideoInput)

	// 7. Single image with explicit role=reference_image stays reference_image.
	reqExplicitRef, _, err := ValidateAsyncVideoRequest([]byte(`{
		"model": "doubao-seedance-2-6-261215",
		"content": [
			{"type": "text", "text": "character consistency"},
			{"type": "image_url", "role": "reference_image", "image_url": {"url": "https://cdn.example.com/char.jpg"}}
		],
		"resolution": "720p"
	}`))
	require.NoError(t, err)
	require.Empty(t, reqExplicitRef.FirstFrameURLs)
	require.Equal(t, []string{"https://cdn.example.com/char.jpg"}, reqExplicitRef.ReferenceImageURLs)
}

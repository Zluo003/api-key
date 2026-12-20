package service

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type ossTestRoundTripFunc func(*http.Request) (*http.Response, error)

func (f ossTestRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func setupConfiguredOSSService(t *testing.T, update UpdateAsyncMediaSettingsInput) (*AliyunOSSDirectService, *AsyncMediaSettingsService) {
	t.Helper()
	settingsSvc, _ := newAsyncMediaSettingsFixture(true)
	_, err := settingsSvc.Update(t.Context(), update)
	require.NoError(t, err)

	svc := NewAliyunOSSDirectService(settingsSvc)
	fixedNow := time.Date(2026, 12, 19, 8, 30, 0, 0, time.UTC)
	svc.SetNowFunc(func() time.Time { return fixedNow })
	return svc, settingsSvc
}

func TestAliyunOSSDirect_PresignValidationAnd50MBHardCap(t *testing.T) {
	ctx := t.Context()
	svc, settingsSvc := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:                  "secret-media-bucket",
		OSSAccessKeyID:             "LTAI5tMasterAKID0001",
		OSSAccessKeySecret:         "MasterSecretValue0001",
		OSSCustomDomain:            "https://cdn.example.com",
		OSSMaxUploadBytes:          AsyncMediaMaxUploadBytes,
	})

	// 1. 超过 50MB 硬限制必须拦截。
	_, err := svc.PresignMediaUpload(ctx, 42, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeVideo,
		Filename:    "demo.mp4",
		ContentType: "video/mp4",
		FileSize:    AsyncMediaMaxUploadBytes + 1,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "50MB")

	// 2. 边界值刚好 50MB 允许通过。
	resp50MB, err := svc.PresignMediaUpload(ctx, 42, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeVideo,
		Filename:    "exact50m.mp4",
		ContentType: "video/mp4",
		FileSize:    AsyncMediaMaxUploadBytes,
	})
	require.NoError(t, err)
	require.Equal(t, AsyncMediaMaxUploadBytes, resp50MB.MaxSizeBytes)
	require.Equal(t, "52428800", resp50MB.Headers["Content-Length"])

	// 3. 若配置了更小上限（10MB），超过 10MB 同样拦截。
	_, err = settingsSvc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSEnabled:        true,
		OSSRegion:         "cn-hangzhou",
		OSSCustomDomain:   "https://cdn.example.com",
		OSSMaxUploadBytes: 10 * 1024 * 1024,
	})
	require.NoError(t, err)
	_, err = svc.PresignMediaUpload(ctx, 42, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "big.png",
		ContentType: "image/png",
		FileSize:    10*1024*1024 + 1,
	})
	require.Error(t, err)

	// 4. 非法 media_type / MIME / 扩展名 / 扩展名与 MIME 冲突 / 路径穿越 / 0 字节 全部拦截。
	invalidCases := []struct {
		name string
		req  MediaUploadPresignRequest
	}{
		{
			name: "invalid_media_type",
			req:  MediaUploadPresignRequest{MediaType: "document", Filename: "a.pdf", ContentType: "application/pdf", FileSize: 100},
		},
		{
			name: "disallowed_mime_for_image",
			req:  MediaUploadPresignRequest{MediaType: "image", Filename: "x.svg", ContentType: "image/svg+xml", FileSize: 100},
		},
		{
			name: "mime_media_type_mismatch",
			req:  MediaUploadPresignRequest{MediaType: "image", Filename: "clip.mp4", ContentType: "video/mp4", FileSize: 100},
		},
		{
			name: "dangerous_extension",
			req:  MediaUploadPresignRequest{MediaType: "image", Filename: "payload.html", ContentType: "image/png", FileSize: 100},
		},
		{
			name: "extension_mime_mismatch",
			req:  MediaUploadPresignRequest{MediaType: "image", Filename: "fake.jpg", ContentType: "image/png", FileSize: 100},
		},
		{
			name: "path_traversal_filename",
			req:  MediaUploadPresignRequest{MediaType: "image", Filename: "../../evil.png", ContentType: "image/png", FileSize: 100},
		},
		{
			name: "zero_file_size",
			req:  MediaUploadPresignRequest{MediaType: "audio", Filename: "a.mp3", ContentType: "audio/mpeg", FileSize: 0},
		},
		{
			name: "invalid_upload_mode",
			req:  MediaUploadPresignRequest{MediaType: "audio", Filename: "a.mp3", ContentType: "audio/mpeg", FileSize: 1024, UploadMode: "multipart"},
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, callErr := svc.PresignMediaUpload(ctx, 42, tc.req)
			require.Error(t, callErr)
		})
	}
}

func TestAliyunOSSDirect_PresignPutCustomDomainAndSignature(t *testing.T) {
	ctx := t.Context()
	const (
		rawBucket   = "hidden-internal-bucket"
		rawEndpoint = "https://oss-cn-shanghai.aliyuncs.com"
		rawAK       = "LTAI5tDirectAK0002"
		rawSK       = "DirectSecretKey0002"
	)

	svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:              true,
		OSSRegion:               "cn-shanghai",
		OSSEndpoint:             rawEndpoint,
		OSSBucket:               rawBucket,
		OSSAccessKeyID:          rawAK,
		OSSAccessKeySecret:      rawSK,
		OSSCustomDomain:         "https://media.mybrand.com",
		OSSPublicBaseURL:        "https://cdn.mybrand.com",
		OSSUploadPrefix:         "inputs",
		OSSPresignExpirySeconds: 600,
		OSSMaxUploadBytes:       AsyncMediaMaxUploadBytes,
	})

	resp, err := svc.PresignMediaUpload(ctx, 99, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "hero.webp",
		ContentType: "image/webp",
		FileSize:    204800,
		UploadMode:  MediaUploadModePut,
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, resp.Method)
	require.Equal(t, "image/webp", resp.Headers["Content-Type"])
	require.Equal(t, "204800", resp.Headers["Content-Length"])
	require.True(t, strings.HasPrefix(resp.PublicURL, "https://cdn.mybrand.com/inputs/image/2026/12/19/u99/"))
	require.True(t, strings.HasSuffix(resp.PublicURL, ".webp"))

	// 验证自定义域名彻底隐藏原生 Bucket 与 Endpoint。
	parsed, err := url.Parse(resp.UploadURL)
	require.NoError(t, err)
	require.Equal(t, "media.mybrand.com", parsed.Host)
	require.NotContains(t, resp.UploadURL, rawBucket)
	require.NotContains(t, resp.UploadURL, "oss-cn-shanghai.aliyuncs.com")
	require.NotContains(t, resp.UploadURL, rawSK)

	// 验证 OSS V4 Query 参数完整：x-oss-additional-headers 仅列非默认头 content-length;host（不含默认头 content-type）。
	q := parsed.Query()
	require.Equal(t, "OSS4-HMAC-SHA256", q.Get("x-oss-signature-version"))
	require.Equal(t, "content-length;host", q.Get("x-oss-additional-headers"))
	require.Equal(t, "600", q.Get("x-oss-expires"))
	require.Equal(t, "20261219T083000Z", q.Get("x-oss-date"))
	require.Equal(t, rawAK+"/20261219/cn-shanghai/oss/aliyun_v4_request", q.Get("x-oss-credential"))
	require.Len(t, q.Get("x-oss-signature"), 64)

	// 独立复算 OSS V4 CanonicalRequest 签名（含默认头 content-type + 附加头 content-length 与 CNAME host）。
	objectKey := strings.TrimPrefix(parsed.Path, "/")
	expectedCanonicalQuery := buildOSSV4CanonicalQuery(map[string]string{
		"x-oss-additional-headers": "content-length;host",
		"x-oss-credential":         q.Get("x-oss-credential"),
		"x-oss-date":               "20261219T083000Z",
		"x-oss-expires":            "600",
		"x-oss-signature-version":  "OSS4-HMAC-SHA256",
	})
	canonicalReq := strings.Join([]string{
		"PUT",
		"/" + rawBucket + "/" + objectKey,
		expectedCanonicalQuery,
		"content-length:204800\ncontent-type:image/webp\nhost:media.mybrand.com\n",
		"content-length;host",
		"UNSIGNED-PAYLOAD",
	}, "\n")
	sts := "OSS4-HMAC-SHA256\n20261219T083000Z\n20261219/cn-shanghai/oss/aliyun_v4_request\n" + sha256Hex([]byte(canonicalReq))
	expectedSig := hex.EncodeToString(hmacSHA256(deriveOSSV4SigningKey(rawSK, "20261219", "cn-shanghai"), []byte(sts)))
	require.Equal(t, expectedSig, q.Get("x-oss-signature"))

	// 同时验证未配置自定义域名时回落原生虚拟主机域名并正确签入 host:{bucket}.{endpoint}。
	nativeSvc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:              true,
		OSSRegion:               "cn-shanghai",
		OSSEndpoint:             rawEndpoint,
		OSSBucket:               rawBucket,
		OSSAccessKeyID:          rawAK,
		OSSAccessKeySecret:      rawSK,
		OSSPresignExpirySeconds: 600,
		OSSMaxUploadBytes:       AsyncMediaMaxUploadBytes,
	})
	nativeResp, err := nativeSvc.PresignMediaUpload(ctx, 99, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "hero.webp",
		ContentType: "image/webp",
		FileSize:    204800,
		UploadMode:  MediaUploadModePut,
	})
	require.NoError(t, err)
	nativeParsed, err := url.Parse(nativeResp.UploadURL)
	require.NoError(t, err)
	expectedNativeHost := rawBucket + ".oss-cn-shanghai.aliyuncs.com"
	require.Equal(t, expectedNativeHost, nativeParsed.Host)
	nativeQ := nativeParsed.Query()
	require.Equal(t, "content-length;host", nativeQ.Get("x-oss-additional-headers"))
	nativeObjectKey := strings.TrimPrefix(nativeParsed.Path, "/")
	nativeCanonicalQuery := buildOSSV4CanonicalQuery(map[string]string{
		"x-oss-additional-headers": "content-length;host",
		"x-oss-credential":         nativeQ.Get("x-oss-credential"),
		"x-oss-date":               "20261219T083000Z",
		"x-oss-expires":            "600",
		"x-oss-signature-version":  "OSS4-HMAC-SHA256",
	})
	nativeCanonicalReq := strings.Join([]string{
		"PUT",
		"/" + rawBucket + "/" + nativeObjectKey,
		nativeCanonicalQuery,
		"content-length:204800\ncontent-type:image/webp\nhost:" + expectedNativeHost + "\n",
		"content-length;host",
		"UNSIGNED-PAYLOAD",
	}, "\n")
	nativeSTS := "OSS4-HMAC-SHA256\n20261219T083000Z\n20261219/cn-shanghai/oss/aliyun_v4_request\n" + sha256Hex([]byte(nativeCanonicalReq))
	expectedNativeSig := hex.EncodeToString(hmacSHA256(deriveOSSV4SigningKey(rawSK, "20261219", "cn-shanghai"), []byte(nativeSTS)))
	require.Equal(t, expectedNativeSig, nativeQ.Get("x-oss-signature"))
}

func TestAliyunOSSDirect_PresignPostPolicyAndNoBucketLeak(t *testing.T) {
	ctx := t.Context()
	const (
		rawBucket = "ultra-private-oss-bucket"
		rawAK     = "LTAI5tPostAK0003"
		rawSK     = "PostSecretKey0003"
	)

	svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:              true,
		OSSRegion:               "cn-beijing",
		OSSEndpoint:             "https://oss-cn-beijing.aliyuncs.com",
		OSSBucket:               rawBucket,
		OSSAccessKeyID:          rawAK,
		OSSAccessKeySecret:      rawSK,
		OSSCustomDomain:         "https://upload.mybrand.com",
		OSSPresignExpirySeconds: 300,
		OSSMaxUploadBytes:       25 * 1024 * 1024,
	})

	resp, err := svc.PresignMediaUpload(ctx, 7, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeAudio,
		Filename:    "voice.wav",
		ContentType: "audio/wav",
		FileSize:    4 * 1024 * 1024,
		UploadMode:  MediaUploadModePost,
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, resp.Method)
	require.Equal(t, "https://upload.mybrand.com", resp.UploadURL)
	require.Nil(t, resp.Headers)
	require.NotEmpty(t, resp.FormFields)
	require.Equal(t, "audio/wav", resp.FormFields["Content-Type"])
	require.Equal(t, "OSS4-HMAC-SHA256", resp.FormFields["x-oss-signature-version"])

	// 解码 Base64 Policy 验证 content-length-range 且不泄露 Bucket。
	policyBytes, err := base64.StdEncoding.DecodeString(resp.FormFields["policy"])
	require.NoError(t, err)
	policyStr := string(policyBytes)
	require.NotContains(t, policyStr, rawBucket, "decoded PostObject policy must not leak bucket name")
	require.NotContains(t, policyStr, rawSK)

	var policy struct {
		Expiration string `json:"expiration"`
		Conditions []any  `json:"conditions"`
	}
	require.NoError(t, json.Unmarshal(policyBytes, &policy))
	require.Equal(t, "2026-12-19T08:35:00.000Z", policy.Expiration)

	foundKeyCond := false
	foundCTCond := false
	foundSizeRange := false
	for _, cond := range policy.Conditions {
		arr, ok := cond.([]any)
		if !ok || len(arr) != 3 {
			continue
		}
		switch arr[0] {
		case "eq":
			if arr[1] == "$key" && arr[2] == resp.FormFields["key"] {
				foundKeyCond = true
			}
			if arr[1] == "$Content-Type" && arr[2] == "audio/wav" {
				foundCTCond = true
			}
		case "content-length-range":
			minV, _ := arr[1].(float64)
			maxV, _ := arr[2].(float64)
			require.Equal(t, float64(1), minV)
			require.Equal(t, float64(25*1024*1024), maxV)
			require.LessOrEqual(t, int64(maxV), AsyncMediaMaxUploadBytes)
			foundSizeRange = true
		}
	}
	require.True(t, foundKeyCond, "missing exact key condition")
	require.True(t, foundCTCond, "missing exact Content-Type condition")
	require.True(t, foundSizeRange, "missing content-length-range condition")

	// 复算 PostObject V4 签名。
	expectedSig := hex.EncodeToString(hmacSHA256(
		deriveOSSV4SigningKey(rawSK, "20261219", "cn-beijing"),
		[]byte(resp.FormFields["policy"]),
	))
	require.Equal(t, expectedSig, resp.FormFields["x-oss-signature"])
}

func TestAliyunOSSDirect_STSAssumeRoleSingleObjectPolicyAndZeroLeak(t *testing.T) {
	ctx := t.Context()
	const (
		masterAK     = "LTAI5tLongTermMasterAK999"
		masterSK     = "LongTermMasterSecret999"
		roleARN      = "acs:ram::9876543210123456:role/sub2api-upload-only"
		rawBucket    = "zero-leak-bucket-prod"
		rawEndpoint  = "https://oss-cn-hangzhou.aliyuncs.com"
		stsTempAK    = "STS.NTShortLivedTempAK12345"
		stsTempSK    = "ShortLivedTempSecret98765"
		stsTempToken = "CAIS_TEMP_SECURITY_TOKEN_XYZ"
	)

	// 1. 开启 oss_require_sts 但未配置 RoleARN 时必须拒绝签发。
	svcRequireNoRole, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:         true,
		OSSRegion:          "cn-hangzhou",
		OSSEndpoint:        rawEndpoint,
		OSSBucket:          rawBucket,
		OSSAccessKeyID:     masterAK,
		OSSAccessKeySecret: masterSK,
		OSSCustomDomain:    "https://assets.example.com",
		OSSRequireSTS:      true,
	})
	_, err := svcRequireNoRole.PresignMediaUpload(ctx, 11, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "a.png",
		ContentType: "image/png",
		FileSize:    1024,
	})
	require.ErrorIs(t, err, ErrAsyncMediaSTSRequired)

	// 2. 配置 STS RoleARN 后进行端到端 Mock AssumeRole 验证（覆盖 PUT 和 POST）。
	svc, settingsSvc := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:         true,
		OSSRegion:          "cn-hangzhou",
		OSSEndpoint:        rawEndpoint,
		OSSBucket:          rawBucket,
		OSSAccessKeyID:     masterAK,
		OSSAccessKeySecret: masterSK,
		OSSSTSRoleARN:      roleARN,
		OSSCustomDomain:    "https://assets.example.com",
		OSSRequireSTS:      true,
	})

	var capturedPolicies []string
	var capturedDurations []string
	svc.SetSTSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, http.MethodPost, req.Method)
			require.Equal(t, "sts.cn-hangzhou.aliyuncs.com", req.URL.Host)
			rawBody, readErr := io.ReadAll(req.Body)
			require.NoError(t, readErr)
			values, parseErr := url.ParseQuery(string(rawBody))
			require.NoError(t, parseErr)

			require.Equal(t, "AssumeRole", values.Get("Action"))
			require.Equal(t, "2015-04-01", values.Get("Version"))
			require.Equal(t, masterAK, values.Get("AccessKeyId"))
			require.Equal(t, roleARN, values.Get("RoleArn"))
			require.Equal(t, "HMAC-SHA1", values.Get("SignatureMethod"))
			require.NotEmpty(t, values.Get("Signature"))

			// 校验 HMAC-SHA1 签名可被服务端复算。
			flat := make(map[string]string, len(values))
			for k, vs := range values {
				if k != "Signature" && len(vs) > 0 {
					flat[k] = vs[0]
				}
			}
			expectedRPC := signAliyunRPCHMACSHA1(masterSK+"&", "POST&%2F&"+aliyunPercentEncode(buildAliyunRPCCanonicalQuery(flat)))
			require.Equal(t, expectedRPC, values.Get("Signature"))

			capturedPolicies = append(capturedPolicies, values.Get("Policy"))
			capturedDurations = append(capturedDurations, values.Get("DurationSeconds"))

			respBody, _ := json.Marshal(map[string]any{
				"RequestId": "req-sts-1",
				"Credentials": map[string]any{
					"AccessKeyId":     stsTempAK,
					"AccessKeySecret": stsTempSK,
					"SecurityToken":   stsTempToken,
					"Expiration":      "2026-12-19T08:45:00Z",
				},
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewReader(respBody)),
			}, nil
		}),
	})

	// PUT 模式验证
	putResp, err := svc.PresignMediaUpload(ctx, 88, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeVideo,
		Filename:    "ref.mp4",
		ContentType: "video/mp4",
		FileSize:    5 * 1024 * 1024,
		UploadMode:  MediaUploadModePut,
	})
	require.NoError(t, err)
	putURL, err := url.Parse(putResp.UploadURL)
	require.NoError(t, err)
	require.Equal(t, stsTempToken, putURL.Query().Get("x-oss-security-token"))
	require.True(t, strings.HasPrefix(putURL.Query().Get("x-oss-credential"), stsTempAK+"/"))

	// POST 模式验证
	postResp, err := svc.PresignMediaUpload(ctx, 88, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "ref.png",
		ContentType: "image/png",
		FileSize:    2 * 1024 * 1024,
		UploadMode:  MediaUploadModePost,
	})
	require.NoError(t, err)
	require.Equal(t, stsTempToken, postResp.FormFields["x-oss-security-token"])
	require.True(t, strings.HasPrefix(postResp.FormFields["x-oss-credential"], stsTempAK+"/"))
	decodedPostPolicy, err := base64.StdEncoding.DecodeString(postResp.FormFields["policy"])
	require.NoError(t, err)
	require.Contains(t, string(decodedPostPolicy), stsTempToken)

	// 验证传给 STS 的 Policy 为精确单对象 oss:PutObject 最小权限。
	require.Len(t, capturedPolicies, 2)
	for i, p := range capturedPolicies {
		require.Equal(t, "900", capturedDurations[i])
		var doc struct {
			Version   string `json:"Version"`
			Statement []struct {
				Effect   string   `json:"Effect"`
				Action   []string `json:"Action"`
				Resource []string `json:"Resource"`
			} `json:"Statement"`
		}
		require.NoError(t, json.Unmarshal([]byte(p), &doc))
		require.Len(t, doc.Statement, 1)
		require.Equal(t, "Allow", doc.Statement[0].Effect)
		require.Equal(t, []string{"oss:PutObject"}, doc.Statement[0].Action)
		require.Len(t, doc.Statement[0].Resource, 1)
		res := doc.Statement[0].Resource[0]
		require.True(t, strings.HasPrefix(res, "acs:oss:*:*:"+rawBucket+"/async-inputs/"))
		require.False(t, strings.HasSuffix(res, "*"), "STS policy resource must target exact single object, not wildcard")
	}

	// 验证长期 AK / SK / RoleARN / 临时 SK / Bucket / Endpoint 均绝不出现在直传响应与脱敏 DTO 中！
	dto, err := settingsSvc.GetSettings(ctx)
	require.NoError(t, err)
	for name, payload := range map[string]any{
		"put_response":  putResp,
		"post_response": postResp,
		"settings_dto":  dto,
	} {
		raw, mErr := json.Marshal(payload)
		require.NoError(t, mErr)
		body := string(raw)
		for _, forbidden := range []string{masterAK, masterSK, roleARN, stsTempSK, rawBucket, "oss-cn-hangzhou.aliyuncs.com"} {
			require.NotContains(t, body, forbidden, "%s leaked secret %q", name, forbidden)
		}
	}
}

func TestAliyunOSSDirect_MirrorArtifactEndToEndAndSSRFBlocking(t *testing.T) {
	ctx := t.Context()
	const (
		rawBucket = "mirror-bucket-01"
		rawAK     = "LTAI5tMirrorAK0001"
		rawSK     = "MirrorSecretKey0001"
	)

	svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:                  rawBucket,
		OSSAccessKeyID:             rawAK,
		OSSAccessKeySecret:         rawSK,
		OSSCustomDomain:            "https://media.example.com",
		OSSArtifactPrefix:          "async-artifacts",
	})

	// 1. 端到端 Mock 上游公网下载 + Mock OSS V4 PUT 上传。
	fakeVideoBytes := []byte("\x00\x00\x00\x18ftypmp42fake-video-content-bytes")
	var uploadedPath string
	var uploadedContentType string
	var uploadedBody []byte
	var uploadedAuthHeader string
	var uploadedContentSHA string

	svc.SetDownloadHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, "https://upstream-cdn.example.com/gen/out.mp4", req.URL.String())
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"video/mp4"}},
				Body:       io.NopCloser(bytes.NewReader(fakeVideoBytes)),
			}, nil
		}),
	})
	svc.SetOSSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, http.MethodPut, req.Method)
			require.Equal(t, rawBucket+".oss-cn-hangzhou.aliyuncs.com", req.URL.Host)
			uploadedPath = req.URL.Path
			uploadedContentType = req.Header.Get("Content-Type")
			uploadedAuthHeader = req.Header.Get("Authorization")
			uploadedContentSHA = req.Header.Get("x-oss-content-sha256")
			uploadedBody, _ = io.ReadAll(req.Body)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}),
	})

	publicURL, err := svc.MirrorArtifactToOSS(ctx, "https://upstream-cdn.example.com/gen/out.mp4", AsyncMediaTypeVideo, "task_abc123", 0, ".mp4")
	require.NoError(t, err)
	require.Equal(t, "https://media.example.com/async-artifacts/video/2026/12/19/task_abc123/0.mp4", publicURL)
	require.Equal(t, "/async-artifacts/video/2026/12/19/task_abc123/0.mp4", uploadedPath)
	require.Equal(t, "video/mp4", uploadedContentType)
	require.Equal(t, fakeVideoBytes, uploadedBody)
	require.Equal(t, sha256Hex(fakeVideoBytes), uploadedContentSHA)
	require.True(t, strings.HasPrefix(uploadedAuthHeader, "OSS4-HMAC-SHA256 Credential="+rawAK+"/20261219/cn-hangzhou/oss/aliyun_v4_request,AdditionalHeaders=host,Signature="))

	// 2. 验证非媒体响应（text/html）被拒绝。
	svc.SetDownloadHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/html; charset=utf-8"}},
				Body:       io.NopCloser(strings.NewReader("<html>error</html>")),
			}, nil
		}),
	})
	_, err = svc.MirrorArtifactToOSS(ctx, "https://upstream-cdn.example.com/gen/out.png", AsyncMediaTypeImage, "task_html", 0, ".png")
	require.Error(t, err)

	// 3. 验证超出体积上限被拒绝。
	svc.SetArtifactMaxBytes(16)
	svc.SetDownloadHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"video/mp4"}},
				Body:       io.NopCloser(bytes.NewReader(bytes.Repeat([]byte("a"), 32))),
			}, nil
		}),
	})
	_, err = svc.MirrorArtifactToOSS(ctx, "https://upstream-cdn.example.com/gen/huge.mp4", AsyncMediaTypeVideo, "task_big", 0, ".mp4")
	require.Error(t, err)

	// 4. SSRF 防护拦截测试：使用默认防 SSRF 下载客户端，验证所有内网/回环/云元数据地址均被拦截。
	ssrfSvc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:         true,
		OSSRegion:          "cn-hangzhou",
		OSSEndpoint:        "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:          rawBucket,
		OSSAccessKeyID:     rawAK,
		OSSAccessKeySecret: rawSK,
	})
	blockedURLs := []string{
		"http://127.0.0.1/secret.mp4",
		"http://localhost:8080/internal.mp4",
		"http://169.254.169.254/latest/meta-data/iam",
		"http://10.0.0.1/private.mp4",
		"http://172.16.0.5/private.mp4",
		"http://192.168.1.10/private.mp4",
		"http://[::1]/loopback.mp4",
		"http://metadata.google.internal/computeMetadata/v1/",
		"file:///etc/passwd",
	}
	for _, u := range blockedURLs {
		_, ssrfErr := ssrfSvc.MirrorArtifactToOSS(ctx, u, AsyncMediaTypeVideo, "task_ssrf", 0, ".mp4")
		require.Error(t, ssrfErr, "URL %q must be blocked by SSRF policy", u)
	}

	// 5. 重定向跳向内网 IP 也必须被拦截。
	redirectClient := newAsyncMediaDownloadHTTPClient(nil)
	redirectClient.Transport = ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "public-redirect.example.com" {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"http://127.0.0.1/evil.mp4"}},
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}
		t.Fatalf("redirect to private host should have been blocked before RoundTrip: %s", req.URL.String())
		return nil, nil
	})
	ssrfSvc.SetDownloadHTTPClient(redirectClient)
	_, err = ssrfSvc.MirrorArtifactToOSS(ctx, "https://public-redirect.example.com/start.mp4", AsyncMediaTypeVideo, "task_redir", 0, ".mp4")
	require.ErrorIs(t, err, ErrAsyncMediaSSRFBlocked)
}

func TestAliyunOSSDirect_TestConnectionAndErrorSanitization(t *testing.T) {
	ctx := t.Context()
	const (
		rawAK       = "LTAI5tConnTestAK01"
		rawSK       = "ConnTestSecretValue01"
		rawRoleARN  = "acs:ram::1111222233334444:role/test-role"
		rawBucket   = "conn-test-bucket-01"
		rawEndpoint = "https://oss-cn-hangzhou.aliyuncs.com"
	)

	svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:         true,
		OSSRegion:          "cn-hangzhou",
		OSSEndpoint:        rawEndpoint,
		OSSBucket:          rawBucket,
		OSSAccessKeyID:     rawAK,
		OSSAccessKeySecret: rawSK,
		OSSSTSRoleARN:      rawRoleARN,
	})

	// 1. STS + HeadBucket 均成功。
	svc.SetSTSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			body, _ := json.Marshal(map[string]any{
				"Credentials": map[string]any{
					"AccessKeyId":     "STS.TestTempAK",
					"AccessKeySecret": "TestTempSK",
					"SecurityToken":   "TestTempToken",
					"Expiration":      "2026-12-19T09:00:00Z",
				},
			})
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
		}),
	})
	svc.SetOSSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, http.MethodHead, req.Method)
			require.Equal(t, rawBucket+".oss-cn-hangzhou.aliyuncs.com", req.URL.Host)
			require.True(t, strings.HasPrefix(req.Header.Get("Authorization"), "OSS4-HMAC-SHA256 "))
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
		}),
	})

	res := svc.TestOSSConnection(ctx, nil)
	require.True(t, res.OK)
	require.True(t, res.STSVerified)

	// 2. STS 返回包含敏感信息的错误时，返回消息必须彻底脱敏。
	svc.SetSTSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			errJSON, _ := json.Marshal(map[string]any{
				"Code":    "NoPermission",
				"Message": "Denied for AK " + rawAK + " secret " + rawSK + " role " + rawRoleARN + " bucket " + rawBucket + " endpoint " + rawEndpoint,
			})
			return &http.Response{StatusCode: http.StatusForbidden, Body: io.NopCloser(bytes.NewReader(errJSON))}, nil
		}),
	})
	resFail := svc.TestOSSConnection(ctx, nil)
	require.False(t, resFail.OK)
	require.False(t, resFail.STSVerified)
	for _, secret := range []string{rawAK, rawSK, rawRoleARN, rawBucket, rawEndpoint, "oss-cn-hangzhou.aliyuncs.com"} {
		require.NotContains(t, resFail.Message, secret, "TestOSSConnection error leaked %q", secret)
	}
	require.Contains(t, resFail.Message, "[REDACTED]")
}

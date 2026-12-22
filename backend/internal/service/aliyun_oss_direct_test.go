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

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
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
		OSSDirectUploadEnabled:     true,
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
		OSSEnabled:             true,
		OSSDirectUploadEnabled: true,
		OSSRegion:              "cn-hangzhou",
		OSSCustomDomain:        "https://cdn.example.com",
		OSSMaxUploadBytes:      10 * 1024 * 1024,
	})
	require.NoError(t, err)
	_, err = svc.PresignMediaUpload(ctx, 42, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "big.png",
		ContentType: "image/png",
		FileSize:    10*1024*1024 + 1,
	})
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))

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
		OSSDirectUploadEnabled:  true,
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
		OSSDirectUploadEnabled:  true,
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
		OSSDirectUploadEnabled:  true,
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
		OSSEnabled:             true,
		OSSDirectUploadEnabled: true,
		OSSRegion:              "cn-hangzhou",
		OSSEndpoint:            rawEndpoint,
		OSSBucket:              rawBucket,
		OSSAccessKeyID:         masterAK,
		OSSAccessKeySecret:     masterSK,
		OSSCustomDomain:        "https://assets.example.com",
		OSSRequireSTS:          true,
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
		OSSEnabled:             true,
		OSSDirectUploadEnabled: true,
		OSSRegion:              "cn-hangzhou",
		OSSEndpoint:            rawEndpoint,
		OSSBucket:              rawBucket,
		OSSAccessKeyID:         masterAK,
		OSSAccessKeySecret:     masterSK,
		OSSSTSRoleARN:          roleARN,
		OSSCustomDomain:        "https://assets.example.com",
		OSSRequireSTS:          true,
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

	// 验证长期 AK / SK / RoleARN / 临时 SK / Bucket / Endpoint 均绝不出现在直传响应中，
	// 管理端 DTO 绝不泄露 AK / SK / RoleARN / 临时 SK（仅管理员可见明文 oss_endpoint 与 oss_bucket）。
	dto, err := settingsSvc.GetSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, rawEndpoint, dto.OSSEndpoint)
	require.Equal(t, rawBucket, dto.OSSBucket)
	for name, payload := range map[string]any{
		"put_response":  putResp,
		"post_response": postResp,
	} {
		raw, mErr := json.Marshal(payload)
		require.NoError(t, mErr)
		body := string(raw)
		for _, forbidden := range []string{masterAK, masterSK, roleARN, stsTempSK, rawBucket, "oss-cn-hangzhou.aliyuncs.com"} {
			require.NotContains(t, body, forbidden, "%s leaked secret %q", name, forbidden)
		}
	}
	dtoRaw, mErr := json.Marshal(dto)
	require.NoError(t, mErr)
	for _, forbidden := range []string{masterAK, masterSK, roleARN, stsTempSK} {
		require.NotContains(t, string(dtoRaw), forbidden, "settings_dto leaked secret %q", forbidden)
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
	require.Equal(t, "UNSIGNED-PAYLOAD", uploadedContentSHA)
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

	// 1. STS + GetBucketLocation (GET /?location) 均成功，并精确复算 V4 签名与 UNSIGNED-PAYLOAD。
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
			expectedHost := rawBucket + ".oss-cn-hangzhou.aliyuncs.com"
			require.Equal(t, http.MethodGet, req.Method)
			require.Equal(t, expectedHost, req.URL.Host)
			require.Equal(t, expectedHost, req.Host)
			require.Equal(t, "/", req.URL.Path)
			require.Equal(t, "location", req.URL.RawQuery)
			require.Equal(t, "UNSIGNED-PAYLOAD", req.Header.Get("x-oss-content-sha256"))
			require.Equal(t, "20261219T083000Z", req.Header.Get("x-oss-date"))

			// 独立复算 GET /?location 的 OSS V4 签名（CanonicalURI="/<bucket>/", CanonicalQuery="location", HashedPayload="UNSIGNED-PAYLOAD"）。
			canonicalReq := strings.Join([]string{
				http.MethodGet,
				"/" + rawBucket + "/",
				"location",
				"host:" + expectedHost + "\nx-oss-content-sha256:UNSIGNED-PAYLOAD\nx-oss-date:20261219T083000Z\n",
				"host",
				"UNSIGNED-PAYLOAD",
			}, "\n")
			sts := "OSS4-HMAC-SHA256\n20261219T083000Z\n20261219/cn-hangzhou/oss/aliyun_v4_request\n" + sha256Hex([]byte(canonicalReq))
			expectedSig := hex.EncodeToString(hmacSHA256(deriveOSSV4SigningKey(rawSK, "20261219", "cn-hangzhou"), []byte(sts)))
			expectedAuth := "OSS4-HMAC-SHA256 Credential=" + rawAK + "/20261219/cn-hangzhou/oss/aliyun_v4_request,AdditionalHeaders=host,Signature=" + expectedSig
			require.Equal(t, expectedAuth, req.Header.Get("Authorization"))

			xmlBody := `<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>oss-cn-hangzhou</LocationConstraint>`
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(xmlBody))}, nil
		}),
	})

	res := svc.TestOSSConnection(ctx, nil)
	require.True(t, res.OK, res.Message)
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

func TestAliyunOSSDirect_AccelerateIndependentSwitchesAndV4Signatures(t *testing.T) {
	ctx := t.Context()
	const (
		rawBucket        = "accel-prod-bucket"
		rawRegion        = "cn-hangzhou"
		rawEndpoint      = "https://oss-cn-hangzhou.aliyuncs.com"
		rawAccelEndpoint = "https://oss-accelerate-overseas.aliyuncs.com"
		rawAK            = "LTAI5tAccelAK0001"
		rawSK            = "AccelSecretKey0001"
		normalCustom     = "https://normal-upload.example.com"
		normalPublic     = "https://normal-cdn.example.com"
		accelCustom      = "https://accel-upload.example.com"
		accelPublic      = "https://accel-cdn.example.com"
	)

	type scenario struct {
		name               string
		userUpload         bool
		upstreamDownload   bool
		serverFetch        bool
		userDownload       bool
		accelEndpoint      string
		accelCustomDomain  string
		accelPublicBaseURL string
		wantUploadHost     string
		wantPresignPubPref string
		wantServerPutHost  string
		wantMirrorPubPref  string
	}

	cases := []scenario{
		{
			name:               "all_off",
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_user_upload_with_accel_custom_domain",
			userUpload:         true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "accel-upload.example.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_user_upload_default_global_accelerate_fallback",
			userUpload:         true,
			accelEndpoint:      "",
			accelCustomDomain:  "",
			accelPublicBaseURL: "",
			wantUploadHost:     rawBucket + ".oss-accelerate.aliyuncs.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_upstream_download_with_accel_public_url",
			upstreamDownload:   true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: accelPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_upstream_download_fallback_to_accel_custom_domain",
			upstreamDownload:   true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: "",
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: accelCustom + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_upstream_download_fallback_to_overseas_accel_endpoint",
			upstreamDownload:   true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  "",
			accelPublicBaseURL: "",
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: "https://" + rawBucket + ".oss-accelerate-overseas.aliyuncs.com/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_server_fetch_default_global_accelerate",
			serverFetch:        true,
			accelEndpoint:      "",
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-accelerate.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_server_fetch_overseas_accelerate",
			serverFetch:        true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-accelerate-overseas.aliyuncs.com",
			wantMirrorPubPref:  normalPublic + "/async-artifacts/",
		},
		{
			name:               "only_user_download_with_accel_public_url",
			userDownload:       true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  accelPublic + "/async-artifacts/",
		},
		{
			name:               "only_user_download_fallback_to_accel_endpoint",
			userDownload:       true,
			accelEndpoint:      "",
			accelCustomDomain:  "",
			accelPublicBaseURL: "",
			wantUploadHost:     "normal-upload.example.com",
			wantPresignPubPref: normalPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
			wantMirrorPubPref:  "https://" + rawBucket + ".oss-accelerate.aliyuncs.com/async-artifacts/",
		},
		{
			name:               "all_on",
			userUpload:         true,
			upstreamDownload:   true,
			serverFetch:        true,
			userDownload:       true,
			accelEndpoint:      rawAccelEndpoint,
			accelCustomDomain:  accelCustom,
			accelPublicBaseURL: accelPublic,
			wantUploadHost:     "accel-upload.example.com",
			wantPresignPubPref: accelPublic + "/async-inputs/",
			wantServerPutHost:  rawBucket + ".oss-accelerate-overseas.aliyuncs.com",
			wantMirrorPubPref:  accelPublic + "/async-artifacts/",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
				GlobalArtifactDeliveryMode:    AsyncArtifactDeliveryModeOSSMirror,
				OSSEnabled:                    true,
				OSSDirectUploadEnabled:        true,
				OSSRegion:                     rawRegion,
				OSSEndpoint:                   rawEndpoint,
				OSSBucket:                     rawBucket,
				OSSAccessKeyID:                rawAK,
				OSSAccessKeySecret:            rawSK,
				OSSCustomDomain:               normalCustom,
				OSSPublicBaseURL:              normalPublic,
				OSSAccelerateEndpoint:         strPtr(tc.accelEndpoint),
				OSSAccelerateCustomDomain:     strPtr(tc.accelCustomDomain),
				OSSAcceleratePublicBaseURL:    strPtr(tc.accelPublicBaseURL),
				OSSAccelerateUserUpload:       boolPtr(tc.userUpload),
				OSSAccelerateUpstreamDownload: boolPtr(tc.upstreamDownload),
				OSSAccelerateServerFetch:      boolPtr(tc.serverFetch),
				OSSAccelerateUserDownload:     boolPtr(tc.userDownload),
				OSSPresignExpirySeconds:       600,
				OSSMaxUploadBytes:             AsyncMediaMaxUploadBytes,
			})

			// 1. 验证 Presign PUT（场景 1 用户上传 + 场景 2 上游下载）及 OSS V4 签名复算。
			putResp, err := svc.PresignMediaUpload(ctx, 55, MediaUploadPresignRequest{
				MediaType:   AsyncMediaTypeImage,
				Filename:    "sample.png",
				ContentType: "image/png",
				FileSize:    4096,
				UploadMode:  MediaUploadModePut,
			})
			require.NoError(t, err)
			parsedPut, err := url.Parse(putResp.UploadURL)
			require.NoError(t, err)
			require.Equal(t, tc.wantUploadHost, parsedPut.Host)
			require.True(t, strings.HasPrefix(putResp.PublicURL, tc.wantPresignPubPref),
				"got public_url %q, want prefix %q", putResp.PublicURL, tc.wantPresignPubPref)

			// 验证 OSS V4 CredentialScope 始终保持真实 Bucket 区域 cn-hangzhou（绝非 accelerate）。
			q := parsedPut.Query()
			require.Equal(t, rawAK+"/20261219/"+rawRegion+"/oss/aliyun_v4_request", q.Get("x-oss-credential"))
			require.NotContains(t, q.Get("x-oss-credential"), "/accelerate/")

			objectKey := strings.TrimPrefix(parsedPut.Path, "/")
			expectedPutQuery := buildOSSV4CanonicalQuery(map[string]string{
				"x-oss-additional-headers": "content-length;host",
				"x-oss-credential":         q.Get("x-oss-credential"),
				"x-oss-date":               "20261219T083000Z",
				"x-oss-expires":            "600",
				"x-oss-signature-version":  "OSS4-HMAC-SHA256",
			})
			expectedPutCanonical := strings.Join([]string{
				http.MethodPut,
				"/" + rawBucket + "/" + objectKey,
				expectedPutQuery,
				"content-length:4096\ncontent-type:image/png\nhost:" + tc.wantUploadHost + "\n",
				"content-length;host",
				"UNSIGNED-PAYLOAD",
			}, "\n")
			expectedPutSTS := "OSS4-HMAC-SHA256\n20261219T083000Z\n20261219/" + rawRegion + "/oss/aliyun_v4_request\n" + sha256Hex([]byte(expectedPutCanonical))
			expectedPutSig := hex.EncodeToString(hmacSHA256(deriveOSSV4SigningKey(rawSK, "20261219", rawRegion), []byte(expectedPutSTS)))
			require.Equal(t, expectedPutSig, q.Get("x-oss-signature"))

			// 2. 验证 Presign PostObject（场景 1 + 场景 2）及 OSS V4 签名复算与零泄露。
			postResp, err := svc.PresignMediaUpload(ctx, 55, MediaUploadPresignRequest{
				MediaType:   AsyncMediaTypeVideo,
				Filename:    "clip.mp4",
				ContentType: "video/mp4",
				FileSize:    102400,
				UploadMode:  MediaUploadModePost,
			})
			require.NoError(t, err)
			parsedPost, err := url.Parse(postResp.UploadURL)
			require.NoError(t, err)
			require.Equal(t, tc.wantUploadHost, parsedPost.Host)
			require.True(t, strings.HasPrefix(postResp.PublicURL, tc.wantPresignPubPref))
			require.Equal(t, rawAK+"/20261219/"+rawRegion+"/oss/aliyun_v4_request", postResp.FormFields["x-oss-credential"])
			expectedPostSig := hex.EncodeToString(hmacSHA256(
				deriveOSSV4SigningKey(rawSK, "20261219", rawRegion),
				[]byte(postResp.FormFields["policy"]),
			))
			require.Equal(t, expectedPostSig, postResp.FormFields["x-oss-signature"])
			decodedPolicy, err := base64.StdEncoding.DecodeString(postResp.FormFields["policy"])
			require.NoError(t, err)
			require.NotContains(t, string(decodedPolicy), rawBucket)
			require.NotContains(t, string(decodedPolicy), rawSK)

			// 配置了加速自定义域名且开启对应加速开关时，直传响应零敏感配置泄露（不暴露 Bucket/原生 Endpoint/加速 Endpoint/AK/SK）。
			if tc.userUpload && tc.accelCustomDomain != "" && (!tc.upstreamDownload || tc.accelPublicBaseURL != "" || tc.accelCustomDomain != "") {
				for _, respObj := range []any{putResp, postResp} {
					rawResp, mErr := json.Marshal(respObj)
					require.NoError(t, mErr)
					for _, secret := range []string{rawSK, rawBucket, "oss-cn-hangzhou.aliyuncs.com", "oss-accelerate-overseas.aliyuncs.com"} {
						require.NotContains(t, string(rawResp), secret)
					}
				}
			}

			// 3. 验证 MirrorArtifactToOSS（场景 3 服务器捞回上传 + 场景 4 用户下载）及服务端 PUT OSS V4 签名复算。
			payload := []byte("fake-mirrored-video-data-for-accel-test")
			var capturedPutHost, capturedPutReqHost, capturedPutPath, capturedPutAuth, capturedPutSHA string
			svc.SetDownloadHTTPClient(&http.Client{
				Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"video/mp4"}},
						Body:       io.NopCloser(bytes.NewReader(payload)),
					}, nil
				}),
			})
			svc.SetOSSHTTPClient(&http.Client{
				Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
					capturedPutHost = req.URL.Host
					capturedPutReqHost = req.Host
					capturedPutPath = req.URL.Path
					capturedPutAuth = req.Header.Get("Authorization")
					capturedPutSHA = req.Header.Get("x-oss-content-sha256")
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{},
						Body:       io.NopCloser(strings.NewReader("")),
					}, nil
				}),
			})

			mirroredURL, err := svc.MirrorArtifactToOSS(ctx, "https://upstream.example.com/out.mp4", AsyncMediaTypeVideo, "task_accel_01", 0, ".mp4")
			require.NoError(t, err)
			require.Equal(t, tc.wantServerPutHost, capturedPutHost)
			require.Equal(t, tc.wantServerPutHost, capturedPutReqHost)
			require.Equal(t, "UNSIGNED-PAYLOAD", capturedPutSHA)
			require.True(t, strings.HasPrefix(mirroredURL, tc.wantMirrorPubPref),
				"got mirrored URL %q, want prefix %q", mirroredURL, tc.wantMirrorPubPref)

			// 独立复算服务端 PUT 请求的 OSS V4 Authorization 签名（HashedPayload 固定为 UNSIGNED-PAYLOAD，host 为实际写入 Host，Region 为真实 cn-hangzhou）。
			serverCanonical := strings.Join([]string{
				http.MethodPut,
				"/" + rawBucket + capturedPutPath,
				"",
				"content-type:video/mp4\nhost:" + tc.wantServerPutHost + "\nx-oss-content-sha256:UNSIGNED-PAYLOAD\nx-oss-date:20261219T083000Z\n",
				"host",
				"UNSIGNED-PAYLOAD",
			}, "\n")
			serverSTS := "OSS4-HMAC-SHA256\n20261219T083000Z\n20261219/" + rawRegion + "/oss/aliyun_v4_request\n" + sha256Hex([]byte(serverCanonical))
			expectedServerSig := hex.EncodeToString(hmacSHA256(deriveOSSV4SigningKey(rawSK, "20261219", rawRegion), []byte(serverSTS)))
			expectedAuth := "OSS4-HMAC-SHA256 Credential=" + rawAK + "/20261219/" + rawRegion + "/oss/aliyun_v4_request,AdditionalHeaders=host,Signature=" + expectedServerSig
			require.Equal(t, expectedAuth, capturedPutAuth)
		})
	}
}

func TestAliyunOSSDirect_TestConnectionVerifiesAccelerateEndpointAndSanitizes(t *testing.T) {
	ctx := t.Context()
	const (
		rawAK            = "LTAI5tAccelTestAK01"
		rawSK            = "AccelTestSecret01"
		rawBucket        = "accel-conn-bucket-01"
		rawEndpoint      = "https://oss-cn-hangzhou.aliyuncs.com"
		rawAccelEndpoint = "https://oss-accelerate-overseas.aliyuncs.com"
	)

	// 1. 仅开启某一个加速开关时，TestOSSConnection 会依次校验常规端点与加速端点（使用真实 oss_region 签名）。
	svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:                true,
		OSSRegion:                 "cn-hangzhou",
		OSSEndpoint:               rawEndpoint,
		OSSBucket:                 rawBucket,
		OSSAccessKeyID:            rawAK,
		OSSAccessKeySecret:        rawSK,
		OSSAccelerateEndpoint:     strPtr(rawAccelEndpoint),
		OSSAccelerateUserDownload: boolPtr(true),
	})

	var probedHosts []string
	svc.SetOSSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, http.MethodGet, req.Method)
			require.Equal(t, "location", req.URL.RawQuery)
			require.Equal(t, "UNSIGNED-PAYLOAD", req.Header.Get("x-oss-content-sha256"))
			require.Equal(t, req.URL.Host, req.Host)
			require.Contains(t, req.Header.Get("Authorization"), "/20261219/cn-hangzhou/oss/aliyun_v4_request")
			probedHosts = append(probedHosts, req.URL.Host)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`<LocationConstraint>oss-cn-hangzhou</LocationConstraint>`)),
			}, nil
		}),
	})

	res := svc.TestOSSConnection(ctx, nil)
	require.True(t, res.OK, res.Message)
	require.False(t, res.STSVerified)
	require.True(t, res.AccelerateVerified)
	require.Equal(t, []string{
		rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
		rawBucket + ".oss-accelerate-overseas.aliyuncs.com",
	}, probedHosts)

	// 2. 草稿覆盖：清空加速端点时回落默认全球加速端点 https://oss-accelerate.aliyuncs.com。
	probedHosts = nil
	resDefault := svc.TestOSSConnection(ctx, &UpdateAsyncMediaSettingsInput{
		OSSRegion:                  "cn-hangzhou",
		ClearOSSAccelerateEndpoint: boolPtr(true),
		OSSAccelerateServerFetch:   boolPtr(true),
	})
	require.True(t, resDefault.OK, resDefault.Message)
	require.True(t, resDefault.AccelerateVerified)
	require.Equal(t, []string{
		rawBucket + ".oss-cn-hangzhou.aliyuncs.com",
		rawBucket + ".oss-accelerate.aliyuncs.com",
	}, probedHosts)

	// 3. 加速端点探测失败且错误中包含敏感信息时必须返回 ok=false, accelerate_verified=false 并彻底脱敏。
	svc.SetOSSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Host == rawBucket+".oss-cn-hangzhou.aliyuncs.com" {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`<LocationConstraint>oss-cn-hangzhou</LocationConstraint>`)),
				}, nil
			}
			return nil, io.ErrUnexpectedEOF
		}),
	})
	resAccelFail := svc.TestOSSConnection(ctx, nil)
	require.False(t, resAccelFail.OK)
	require.False(t, resAccelFail.AccelerateVerified)
	require.Contains(t, resAccelFail.Message, "OSS accelerate endpoint check failed")

	// 含自定义加速端点、Bucket、AK/SK 的错误文案必须脱敏。
	sanitized := sanitizeOSSErrorMessage(
		"dial tcp "+rawBucket+"."+strings.TrimPrefix(rawAccelEndpoint, "https://")+" failed with "+rawAK+" "+rawSK,
		&AsyncMediaConfig{
			OSSBucket:             rawBucket,
			OSSAccessKeyID:        rawAK,
			OSSAccessKeySecret:    rawSK,
			OSSEndpoint:           rawEndpoint,
			OSSAccelerateEndpoint: rawAccelEndpoint,
		},
	)
	for _, secret := range []string{rawAK, rawSK, rawBucket, rawAccelEndpoint, "oss-accelerate-overseas.aliyuncs.com"} {
		require.NotContains(t, sanitized, secret)
	}
	require.Contains(t, sanitized, "[REDACTED]")
}

func TestAliyunOSSDirect_ProbeXMLErrorsAccessDeniedFallbackAndRegionMismatch(t *testing.T) {
	ctx := t.Context()
	const (
		rawAK       = "LTAI5tProbeAK0001"
		rawSK       = "ProbeSecretValue0001"
		rawRoleARN  = "acs:ram::1234567890123456:role/probe-role"
		rawBucket   = "probe-test-bucket-01"
		rawEndpoint = "https://oss-cn-hangzhou.aliyuncs.com"
	)

	svc, _ := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		OSSEnabled:         true,
		OSSRegion:          "cn-hangzhou",
		OSSEndpoint:        rawEndpoint,
		OSSBucket:          rawBucket,
		OSSAccessKeyID:     rawAK,
		OSSAccessKeySecret: rawSK,
	})

	// 1. OSS XML 错误响应（400 / 403 SignatureDoesNotMatch / 403 InvalidAccessKeyId / 404 NoSuchBucket）：
	//    精确解析 Code 与 Message，绝不触发兜底，且彻底脱敏 AK/SK/RoleARN/Bucket/Endpoint。
	xmlErrorCases := []struct {
		name       string
		statusCode int
		code       string
		message    string
	}{
		{
			name:       "http_400_invalid_argument",
			statusCode: http.StatusBadRequest,
			code:       "InvalidArgument",
			message:    "Bad header for AK " + rawAK + " secret " + rawSK + " bucket " + rawBucket,
		},
		{
			name:       "http_403_signature_does_not_match_no_fallback",
			statusCode: http.StatusForbidden,
			code:       "SignatureDoesNotMatch",
			message:    "The request signature we calculated does not match for " + rawAK + " " + rawRoleARN + " at " + rawEndpoint,
		},
		{
			name:       "http_403_invalid_access_key_id_no_fallback",
			statusCode: http.StatusForbidden,
			code:       "InvalidAccessKeyId",
			message:    "The OSS Access Key Id " + rawAK + " does not exist in our records.",
		},
		{
			name:       "http_404_no_such_bucket",
			statusCode: http.StatusNotFound,
			code:       "NoSuchBucket",
			message:    "The specified bucket " + rawBucket + " does not exist.",
		},
	}

	for _, tc := range xmlErrorCases {
		t.Run(tc.name, func(t *testing.T) {
			callCount := 0
			svc.SetOSSHTTPClient(&http.Client{
				Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
					callCount++
					require.Equal(t, http.MethodGet, req.Method)
					require.Equal(t, "location", req.URL.RawQuery)
					xmlResp := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>` + tc.code + `</Code><Message>` + tc.message + `</Message><RequestId>REQ-12345</RequestId></Error>`
					return &http.Response{
						StatusCode: tc.statusCode,
						Body:       io.NopCloser(strings.NewReader(xmlResp)),
					}, nil
				}),
			})

			res := svc.TestOSSConnection(ctx, nil)
			require.False(t, res.OK)
			require.Equal(t, 1, callCount, "non-AccessDenied error must not trigger ListObjectsV2 fallback")
			require.Contains(t, res.Message, "OSS bucket connection check failed:")
			require.Contains(t, res.Message, tc.code)
			for _, secret := range []string{rawAK, rawSK, rawBucket, rawEndpoint, "oss-cn-hangzhou.aliyuncs.com"} {
				require.NotContains(t, res.Message, secret, "error message leaked %q", secret)
			}
		})
	}

	// 2. GET /?location 返回 403 AccessDenied 时，自动兜底探测 GET /?list-type=2&max-keys=1 且校验 V4 签名复算，返回 200 视为通过。
	t.Run("403_access_denied_fallback_list_objects_v2_success", func(t *testing.T) {
		var queries []string
		svc.SetOSSHTTPClient(&http.Client{
			Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				require.Equal(t, http.MethodGet, req.Method)
				require.Equal(t, "UNSIGNED-PAYLOAD", req.Header.Get("x-oss-content-sha256"))
				queries = append(queries, req.URL.RawQuery)
				if req.URL.RawQuery == "location" {
					xmlErr := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>You have no right to access this object because of bucket acl.</Message><RequestId>REQ-LOC-403</RequestId></Error>`
					return &http.Response{StatusCode: http.StatusForbidden, Body: io.NopCloser(strings.NewReader(xmlErr))}, nil
				}
				// 校验兜底请求 URL 参数与 OSS V4 签名精确复算。
				expectedHost := rawBucket + ".oss-cn-hangzhou.aliyuncs.com"
				require.Equal(t, "list-type=2&max-keys=1", req.URL.RawQuery)
				require.Equal(t, expectedHost, req.Host)
				canonicalReq := strings.Join([]string{
					http.MethodGet,
					"/" + rawBucket + "/",
					"list-type=2&max-keys=1",
					"host:" + expectedHost + "\nx-oss-content-sha256:UNSIGNED-PAYLOAD\nx-oss-date:20261219T083000Z\n",
					"host",
					"UNSIGNED-PAYLOAD",
				}, "\n")
				sts := "OSS4-HMAC-SHA256\n20261219T083000Z\n20261219/cn-hangzhou/oss/aliyun_v4_request\n" + sha256Hex([]byte(canonicalReq))
				expectedSig := hex.EncodeToString(hmacSHA256(deriveOSSV4SigningKey(rawSK, "20261219", "cn-hangzhou"), []byte(sts)))
				expectedAuth := "OSS4-HMAC-SHA256 Credential=" + rawAK + "/20261219/cn-hangzhou/oss/aliyun_v4_request,AdditionalHeaders=host,Signature=" + expectedSig
				require.Equal(t, expectedAuth, req.Header.Get("Authorization"))

				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult></ListBucketResult>`)),
				}, nil
			}),
		})

		res := svc.TestOSSConnection(ctx, nil)
		require.True(t, res.OK, res.Message)
		require.Equal(t, []string{"location", "list-type=2&max-keys=1"}, queries)
	})

	// 3. GET /?location 与兜底 GET /?list-type=2&max-keys=1 均返回 403 AccessDenied 时，给出清晰 RAM 权限指引并脱敏。
	t.Run("403_access_denied_fallback_also_denied_guidance", func(t *testing.T) {
		var queries []string
		svc.SetOSSHTTPClient(&http.Client{
			Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				queries = append(queries, req.URL.RawQuery)
				xmlErr := `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>RAM user ` + rawAK + ` denied on ` + rawBucket + `</Message><RequestId>REQ-DENIED</RequestId></Error>`
				return &http.Response{StatusCode: http.StatusForbidden, Body: io.NopCloser(strings.NewReader(xmlErr))}, nil
			}),
		})

		res := svc.TestOSSConnection(ctx, nil)
		require.False(t, res.OK)
		require.Equal(t, []string{"location", "list-type=2&max-keys=1"}, queries)
		require.Contains(t, res.Message, "AccessDenied")
		require.Contains(t, res.Message, "oss:GetBucketLocation")
		require.Contains(t, res.Message, "oss:ListObjects")
		require.NotContains(t, res.Message, rawAK)
		require.NotContains(t, res.Message, rawBucket)
	})

	// 4. LocationConstraint 区域不匹配时明确提示，空响应体 200 时兼容通过。
	t.Run("location_constraint_region_mismatch", func(t *testing.T) {
		svc.SetOSSHTTPClient(&http.Client{
			Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>oss-cn-beijing</LocationConstraint>`)),
				}, nil
			}),
		})

		res := svc.TestOSSConnection(ctx, nil)
		require.False(t, res.OK)
		require.Contains(t, res.Message, "region mismatch")
		require.Contains(t, res.Message, "cn-hangzhou")
		require.Contains(t, res.Message, "cn-beijing")
	})

	t.Run("location_constraint_empty_body_200_passes", func(t *testing.T) {
		svc.SetOSSHTTPClient(&http.Client{
			Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}),
		})

		res := svc.TestOSSConnection(ctx, nil)
		require.True(t, res.OK, res.Message)
	})
}

func TestAliyunOSSDirect_DirectUploadToggleBlocksPresignWithoutAffectingMirrorOrTestConn(t *testing.T) {
	ctx := t.Context()
	const (
		rawBucket   = "toggle-secret-bucket-01"
		rawEndpoint = "https://oss-cn-hangzhou.aliyuncs.com"
		rawAK       = "LTAI5tToggleAK0001"
		rawSK       = "ToggleSecretKey0001"
		rawRoleARN  = "acs:ram::1234567890123456:role/toggle-upload-role"
	)

	// 1. OSSEnabled=true 且 OSSDirectUploadEnabled=false（默认关闭）：
	//    直传预签名必须第一时间返回 403 ErrAsyncMediaDirectUploadDisabled，零 STS/OSS 请求且零配置泄露。
	svc, settingsSvc := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     false,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                rawEndpoint,
		OSSBucket:                  rawBucket,
		OSSAccessKeyID:             rawAK,
		OSSAccessKeySecret:         rawSK,
		OSSSTSRoleARN:              rawRoleARN,
		OSSCustomDomain:            "https://media.example.com",
		OSSArtifactPrefix:          "async-artifacts",
	})

	stsCalls := 0
	ossCalls := 0
	svc.SetSTSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			stsCalls++
			t.Fatalf("STS must not be called when oss_direct_upload_enabled is false")
			return nil, nil
		}),
	})
	svc.SetOSSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			ossCalls++
			t.Fatalf("OSS must not be called during PresignMediaUpload when oss_direct_upload_enabled is false")
			return nil, nil
		}),
	})

	presignCases := []MediaUploadPresignRequest{
		{
			MediaType:   AsyncMediaTypeVideo,
			Filename:    "ref.mp4",
			ContentType: "video/mp4",
			FileSize:    1024 * 1024,
			UploadMode:  MediaUploadModePut,
		},
		{
			MediaType:   AsyncMediaTypeImage,
			Filename:    "ref.png",
			ContentType: "image/png",
			FileSize:    2048,
			UploadMode:  MediaUploadModePost,
		},
		{
			// 即使参数非法，也必须在参数校验前第一时间按开关关闭拦截为 403。
			MediaType:   "invalid",
			Filename:    "../../evil.exe",
			ContentType: "application/octet-stream",
			FileSize:    AsyncMediaMaxUploadBytes + 999,
		},
	}
	for _, req := range presignCases {
		resp, err := svc.PresignMediaUpload(ctx, 42, req)
		require.Nil(t, resp)
		require.ErrorIs(t, err, ErrAsyncMediaDirectUploadDisabled)
		require.Equal(t, http.StatusForbidden, infraerrors.Code(err))
		require.Equal(t, "ASYNC_MEDIA_DIRECT_UPLOAD_DISABLED", infraerrors.Reason(err))
		errMsg := err.Error()
		for _, secret := range []string{rawBucket, rawEndpoint, "oss-cn-hangzhou.aliyuncs.com", rawAK, rawSK, rawRoleARN} {
			require.NotContains(t, errMsg, secret)
		}
	}
	require.Equal(t, 0, stsCalls)
	require.Equal(t, 0, ossCalls)

	// 2. 在 OSSDirectUploadEnabled=false 下，上游产物转存 MirrorArtifactToOSS 依然正常工作。
	mirrorPutCalled := 0
	svc.SetDownloadHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"video/mp4"}},
				Body:       io.NopCloser(bytes.NewReader([]byte("mirrored-video-bytes"))),
			}, nil
		}),
	})
	svc.SetOSSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Method == http.MethodPut {
				mirrorPutCalled++
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}
			// TestOSSConnection: GET /?location
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>oss-cn-hangzhou</LocationConstraint>`)),
			}, nil
		}),
	})

	publicURL, err := svc.MirrorArtifactToOSS(ctx, "https://upstream.example.com/out.mp4", AsyncMediaTypeVideo, "task_mirror_ok", 0, ".mp4")
	require.NoError(t, err)
	require.Equal(t, 1, mirrorPutCalled)
	require.Equal(t, "https://media.example.com/async-artifacts/video/2026/12/19/task_mirror_ok/0.mp4", publicURL)

	// 3. 在 OSSDirectUploadEnabled=false 下，管理端 TestOSSConnection 依然正常通过。
	svc.SetSTSHTTPClient(&http.Client{
		Transport: ossTestRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			body, _ := json.Marshal(map[string]any{
				"Credentials": map[string]any{
					"AccessKeyId":     "STS.ToggleTempAK",
					"AccessKeySecret": "ToggleTempSK",
					"SecurityToken":   "ToggleTempToken",
					"Expiration":      "2026-12-19T09:00:00Z",
				},
			})
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
		}),
	})
	connRes := svc.TestOSSConnection(ctx, nil)
	require.True(t, connRes.OK, connRes.Message)
	require.True(t, connRes.STSVerified)

	// 4. 开启 OSSDirectUploadEnabled=true 后，PresignMediaUpload 正常签发。
	_, err = settingsSvc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     true,
		OSSRegion:                  "cn-hangzhou",
		OSSCustomDomain:            "https://media.example.com",
	})
	require.NoError(t, err)

	presigned, err := svc.PresignMediaUpload(ctx, 42, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "ref.png",
		ContentType: "image/png",
		FileSize:    4096,
	})
	require.NoError(t, err)
	require.NotNil(t, presigned)
	require.NotEmpty(t, presigned.UploadURL)
	require.True(t, strings.HasPrefix(presigned.PublicURL, "https://media.example.com/async-inputs/image/"))

	// 5. 若 OSSEnabled=false 但 OSSDirectUploadEnabled=true，则返回 503 ErrAsyncMediaOSSNotEnabled。
	_, err = settingsSvc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSEnabled:                 false,
		OSSDirectUploadEnabled:     true,
		OSSRegion:                  "cn-hangzhou",
	})
	require.NoError(t, err)

	_, err = svc.PresignMediaUpload(ctx, 42, MediaUploadPresignRequest{
		MediaType:   AsyncMediaTypeImage,
		Filename:    "ref.png",
		ContentType: "image/png",
		FileSize:    4096,
	})
	require.ErrorIs(t, err, ErrAsyncMediaOSSNotEnabled)
}

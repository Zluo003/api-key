package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // Aliyun STS RPC 2015-04-01 mandates HMAC-SHA1
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

const (
	// AsyncMediaTypeImage 图片异步媒体类型。
	AsyncMediaTypeImage = "image"
	// AsyncMediaTypeVideo 视频异步媒体类型。
	AsyncMediaTypeVideo = "video"
	// AsyncMediaTypeAudio 音频异步媒体类型。
	AsyncMediaTypeAudio = "audio"

	// MediaUploadModePut 阿里云 OSS V4 Query Presigned PUT 直传模式（默认）。
	MediaUploadModePut = "put"
	// MediaUploadModePost 阿里云 OSS V4 PostObject 表单直传模式。
	MediaUploadModePost = "post"

	aliyunOSSV4SignatureVersion = "OSS4-HMAC-SHA256"
	aliyunOSSV4RequestSuffix    = "aliyun_v4_request"
	aliyunOSSV4UnsignedPayload  = "UNSIGNED-PAYLOAD"
	aliyunSTSV4MinDurationSec   = 900
	aliyunSTSAPIVersion         = "2015-04-01"

	defaultAsyncArtifactMirrorMaxBytes  int64 = 512 * 1024 * 1024 // 512 MiB 上游产物下载上限
	defaultAsyncArtifactDownloadTimeout       = 300 * time.Second
	defaultAsyncOSSUploadTimeout              = 300 * time.Second
	ossErrorBodyReadLimit                     = 4096
)

var safeTaskIDSegmentPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

type mediaContentRule struct {
	defaultExt  string
	allowedExts map[string]struct{}
}

// allowedUploadContentRules 按 media_type 严格限定允许直传的 MIME 与安全扩展名白名单。
var allowedUploadContentRules = map[string]map[string]mediaContentRule{
	AsyncMediaTypeImage: {
		"image/jpeg": {defaultExt: ".jpg", allowedExts: setOf(".jpg", ".jpeg")},
		"image/png":  {defaultExt: ".png", allowedExts: setOf(".png")},
		"image/webp": {defaultExt: ".webp", allowedExts: setOf(".webp")},
		"image/gif":  {defaultExt: ".gif", allowedExts: setOf(".gif")},
	},
	AsyncMediaTypeVideo: {
		"video/mp4":       {defaultExt: ".mp4", allowedExts: setOf(".mp4")},
		"video/quicktime": {defaultExt: ".mov", allowedExts: setOf(".mov")},
		"video/webm":      {defaultExt: ".webm", allowedExts: setOf(".webm")},
	},
	AsyncMediaTypeAudio: {
		"audio/mpeg":  {defaultExt: ".mp3", allowedExts: setOf(".mp3")},
		"audio/mp3":   {defaultExt: ".mp3", allowedExts: setOf(".mp3")},
		"audio/wav":   {defaultExt: ".wav", allowedExts: setOf(".wav")},
		"audio/x-wav": {defaultExt: ".wav", allowedExts: setOf(".wav")},
		"audio/ogg":   {defaultExt: ".ogg", allowedExts: setOf(".ogg")},
		"audio/mp4":   {defaultExt: ".m4a", allowedExts: setOf(".m4a")},
		"audio/aac":   {defaultExt: ".aac", allowedExts: setOf(".aac")},
		"audio/flac":  {defaultExt: ".flac", allowedExts: setOf(".flac")},
	},
}

var allowedArtifactExtByMediaType = map[string]map[string]string{
	AsyncMediaTypeImage: {
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
		".gif":  "image/gif",
	},
	AsyncMediaTypeVideo: {
		".mp4":  "video/mp4",
		".mov":  "video/quicktime",
		".webm": "video/webm",
	},
	AsyncMediaTypeAudio: {
		".mp3":  "audio/mpeg",
		".wav":  "audio/wav",
		".ogg":  "audio/ogg",
		".m4a":  "audio/mp4",
		".aac":  "audio/aac",
		".flac": "audio/flac",
	},
}

func setOf(items ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(items))
	for _, it := range items {
		m[it] = struct{}{}
	}
	return m
}

// MediaUploadPresignRequest 是请求签发阿里云 OSS 直传凭证的入参。
type MediaUploadPresignRequest struct {
	MediaType   string `json:"media_type"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	FileSize    int64  `json:"file_size"`
	UploadMode  string `json:"upload_mode,omitempty"`
}

// MediaUploadPresignResponse 是下发给下游客户端的直传响应。
// 严禁包含任何 bucket / endpoint / region / role_arn / access_key_secret 字段。
type MediaUploadPresignResponse struct {
	UploadID     string            `json:"upload_id"`
	Method       string            `json:"method"`
	UploadURL    string            `json:"upload_url"`
	Headers      map[string]string `json:"headers,omitempty"`
	FormFields   map[string]string `json:"form_fields,omitempty"`
	PublicURL    string            `json:"public_url"`
	MediaType    string            `json:"media_type"`
	MaxSizeBytes int64             `json:"max_size_bytes"`
	ExpiresAt    time.Time         `json:"expires_at"`
}

// TestOSSConnectionResult 是管理端测试阿里云 OSS 连通性的返回结构。
type TestOSSConnectionResult struct {
	OK                 bool   `json:"ok"`
	STSVerified        bool   `json:"sts_verified"`
	AccelerateVerified bool   `json:"accelerate_verified"`
	Message            string `json:"message"`
}

// ossSigningCredentials 保存一次签名使用的凭证（长期 RAM 凭证或 STS 短效临时凭证）。
type ossSigningCredentials struct {
	AccessKeyID     string
	AccessKeySecret string
	SecurityToken   string
}

// AliyunOSSDirectService 提供零配置泄露的阿里云 OSS 直传签发、上游产物转存与连通性测试。
// 全程使用纯 Go 标准库实现 STS AssumeRole 与 OSS V4 签名，不引入外部重型 SDK。
type AliyunOSSDirectService struct {
	settings           *AsyncMediaSettingsService
	stsHTTPClient      *http.Client
	ossHTTPClient      *http.Client
	downloadHTTPClient *http.Client
	nowFunc            func() time.Time
	artifactMaxBytes   int64
}

// NewAliyunOSSDirectService 构造阿里云 OSS 直传与产物转存服务。
func NewAliyunOSSDirectService(settings *AsyncMediaSettingsService) *AliyunOSSDirectService {
	return &AliyunOSSDirectService{
		settings:           settings,
		stsHTTPClient:      &http.Client{Timeout: 15 * time.Second},
		ossHTTPClient:      &http.Client{Timeout: defaultAsyncOSSUploadTimeout},
		downloadHTTPClient: newAsyncMediaDownloadHTTPClient(http.ProxyFromEnvironment),
		nowFunc:            time.Now,
		artifactMaxBytes:   defaultAsyncArtifactMirrorMaxBytes,
	}
}

// SetSTSHTTPClient 注入用于 STS AssumeRole 调用的 HTTP 客户端（便于单测 mock）。
func (s *AliyunOSSDirectService) SetSTSHTTPClient(client *http.Client) {
	if s != nil && client != nil {
		s.stsHTTPClient = client
	}
}

// SetOSSHTTPClient 注入用于 OSS PUT / Bucket 连通性探测调用的 HTTP 客户端（便于单测 mock）。
func (s *AliyunOSSDirectService) SetOSSHTTPClient(client *http.Client) {
	if s != nil && client != nil {
		s.ossHTTPClient = client
	}
}

// SetDownloadHTTPClient 注入用于下载上游产物的 HTTP 客户端（便于单测 mock）。
func (s *AliyunOSSDirectService) SetDownloadHTTPClient(client *http.Client) {
	if s != nil && client != nil {
		s.downloadHTTPClient = client
	}
}

// SetNowFunc 注入时钟函数（便于单测固定签名时间）。
func (s *AliyunOSSDirectService) SetNowFunc(fn func() time.Time) {
	if s != nil && fn != nil {
		s.nowFunc = fn
	}
}

// SetArtifactMaxBytes 配置上游产物转存时的最大下载字节数（便于单测）。
func (s *AliyunOSSDirectService) SetArtifactMaxBytes(maxBytes int64) {
	if s != nil && maxBytes > 0 {
		s.artifactMaxBytes = maxBytes
	}
}

func (s *AliyunOSSDirectService) nowUTC() time.Time {
	if s != nil && s.nowFunc != nil {
		return s.nowFunc().UTC()
	}
	return time.Now().UTC()
}

// newAsyncMediaDownloadHTTPClient 返回仅允许访问公网地址的防 SSRF HTTP 下载客户端。
// 复用 imageDownloadTransport，在 DNS/Socket 层与重定向每一跳均拒绝内网、回环、链路本地及云元数据地址。
func newAsyncMediaDownloadHTTPClient(proxy func(*http.Request) (*url.URL, error)) *http.Client {
	direct := newImageDownloadBaseTransport(imageDownloadDialControl)
	proxied := newImageDownloadBaseTransport(nil)
	proxied.Proxy = proxy
	return &http.Client{
		Timeout:   defaultAsyncArtifactDownloadTimeout,
		Transport: &imageDownloadTransport{direct: direct, proxied: proxied, proxy: proxy, resolvesPrivate: isPrivateOrLoopbackHost},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if err := validateUpstreamArtifactURL(req.URL.String()); err != nil {
				return err
			}
			return nil
		},
	}
}

// PresignMediaUpload 签发单对象最小权限短效阿里云 OSS 直传凭证（PUT 预签名 URL 或 PostObject 表单）。
func (s *AliyunOSSDirectService) PresignMediaUpload(
	ctx context.Context,
	userID int64,
	req MediaUploadPresignRequest,
) (*MediaUploadPresignResponse, error) {
	if s == nil || s.settings == nil {
		return nil, ErrAsyncMediaOSSNotEnabled
	}
	if userID <= 0 {
		return nil, infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPLOAD_REQUEST", "invalid user_id")
	}

	cfg, err := s.settings.GetEffectiveConfig(ctx)
	if err != nil {
		return nil, err
	}
	if cfg == nil || !cfg.OSSDirectUploadEnabled {
		return nil, ErrAsyncMediaDirectUploadDisabled
	}
	if !cfg.OSSActive() {
		return nil, ErrAsyncMediaOSSNotEnabled
	}

	mediaType, contentType, ext, uploadMode, effectiveMax, err := validateMediaUploadPresignRequest(req, cfg)
	if err != nil {
		return nil, err
	}

	if cfg.OSSRequireSTS && strings.TrimSpace(cfg.OSSSTSRoleARN) == "" {
		return nil, ErrAsyncMediaSTSRequired
	}

	now := s.nowUTC()
	uploadID := "up_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	objectKey := buildUploadObjectKey(cfg.OSSUploadPrefix, mediaType, userID, uploadID, ext, now)

	creds := ossSigningCredentials{
		AccessKeyID:     cfg.OSSAccessKeyID,
		AccessKeySecret: cfg.OSSAccessKeySecret,
	}
	if strings.TrimSpace(cfg.OSSSTSRoleARN) != "" {
		sessionName := fmt.Sprintf("sub2api-up-u%d", userID)
		stsCreds, stsErr := s.assumeRoleForObject(ctx, cfg, objectKey, sessionName)
		if stsErr != nil {
			return nil, infraerrors.ServiceUnavailable(
				"ASYNC_MEDIA_STS_ERROR",
				"failed to obtain temporary OSS upload credentials: "+sanitizeOSSErrorMessage(stsErr.Error(), cfg),
			)
		}
		creds = stsCreds
	}

	expirySec := cfg.EffectivePresignExpirySeconds()
	expiresAt := now.Add(time.Duration(expirySec) * time.Second)
	// 场景 2 · 上游下载：控制返回给下游、用于提交给上游模型拉取参考素材的 public_url 是否走传输加速。
	publicURL, err := buildOSSPublicURL(cfg, objectKey, cfg.OSSAccelerateUpstreamDownload)
	if err != nil {
		return nil, infraerrors.InternalServer("ASYNC_MEDIA_OSS_URL_ERROR", sanitizeOSSErrorMessage(err.Error(), cfg))
	}

	// 场景 1 · 用户上传：控制直传 upload_url（PUT/POST）是否走传输加速（独立于上游下载开关）。
	if uploadMode == MediaUploadModePost {
		uploadURL, formFields, signErr := buildOSSV4PostObject(cfg, creds, objectKey, contentType, effectiveMax, now, expiresAt, cfg.OSSAccelerateUserUpload)
		if signErr != nil {
			return nil, infraerrors.InternalServer("ASYNC_MEDIA_SIGN_ERROR", sanitizeOSSErrorMessage(signErr.Error(), cfg))
		}
		return &MediaUploadPresignResponse{
			UploadID:     uploadID,
			Method:       http.MethodPost,
			UploadURL:    uploadURL,
			FormFields:   formFields,
			PublicURL:    publicURL,
			MediaType:    mediaType,
			MaxSizeBytes: effectiveMax,
			ExpiresAt:    expiresAt,
		}, nil
	}

	uploadURL, signErr := buildOSSV4PresignedPutURL(cfg, creds, objectKey, contentType, req.FileSize, now, expirySec, cfg.OSSAccelerateUserUpload)
	if signErr != nil {
		return nil, infraerrors.InternalServer("ASYNC_MEDIA_SIGN_ERROR", sanitizeOSSErrorMessage(signErr.Error(), cfg))
	}
	return &MediaUploadPresignResponse{
		UploadID:  uploadID,
		Method:    http.MethodPut,
		UploadURL: uploadURL,
		Headers: map[string]string{
			"Content-Type":   contentType,
			"Content-Length": strconv.FormatInt(req.FileSize, 10),
		},
		PublicURL:    publicURL,
		MediaType:    mediaType,
		MaxSizeBytes: effectiveMax,
		ExpiresAt:    expiresAt,
	}, nil
}

// MirrorArtifactToOSS 从上游临时链接安全下载产物（防 SSRF）并经 OSS V4 签名 PUT 转存到阿里云 OSS，返回公开链接。
func (s *AliyunOSSDirectService) MirrorArtifactToOSS(
	ctx context.Context,
	upstreamURL, mediaType, taskID string,
	index int,
	extHint string,
) (string, error) {
	if s == nil || s.settings == nil {
		return "", ErrAsyncMediaOSSNotEnabled
	}
	cfg, err := s.settings.GetEffectiveConfig(ctx)
	if err != nil {
		return "", err
	}
	if !cfg.OSSActive() {
		return "", ErrAsyncMediaOSSNotEnabled
	}

	normalizedMediaType := strings.ToLower(strings.TrimSpace(mediaType))
	if _, ok := allowedArtifactExtByMediaType[normalizedMediaType]; !ok {
		return "", infraerrors.BadRequest("ASYNC_MEDIA_INVALID_MEDIA_TYPE", "unsupported media_type for artifact mirroring")
	}
	cleanTaskID := strings.TrimSpace(taskID)
	if !safeTaskIDSegmentPattern.MatchString(cleanTaskID) {
		return "", infraerrors.BadRequest("ASYNC_MEDIA_INVALID_TASK_ID", "invalid task_id for artifact mirroring")
	}
	if index < 0 {
		return "", infraerrors.BadRequest("ASYNC_MEDIA_INVALID_INDEX", "artifact index must be >= 0")
	}
	if err := validateUpstreamArtifactURL(upstreamURL); err != nil {
		return "", err
	}

	data, contentType, err := s.downloadUpstreamArtifact(ctx, upstreamURL, normalizedMediaType)
	if err != nil {
		return "", err
	}
	ext, resolvedCT := resolveMirroredArtifactExtAndType(normalizedMediaType, contentType, extHint, upstreamURL)

	now := s.nowUTC()
	objectKey := buildArtifactObjectKey(cfg.OSSArtifactPrefix, normalizedMediaType, cleanTaskID, index, ext, now)

	// 场景 3 · 服务器捞回上游产物：putObjectToOSS 依据 oss_accelerate_server_fetch 选择写入端点。
	if err := s.putObjectToOSS(ctx, cfg, objectKey, resolvedCT, data, now); err != nil {
		return "", infraerrors.ServiceUnavailable(
			"ASYNC_MEDIA_MIRROR_UPLOAD_FAILED",
			"failed to upload mirrored artifact to OSS: "+sanitizeOSSErrorMessage(err.Error(), cfg),
		)
	}
	// 场景 4 · 用户下载：交付给下游用户的生成产物链接依据 oss_accelerate_user_download 独立路由。
	publicURL, err := buildOSSPublicURL(cfg, objectKey, cfg.OSSAccelerateUserDownload)
	if err != nil {
		return "", infraerrors.InternalServer("ASYNC_MEDIA_OSS_URL_ERROR", sanitizeOSSErrorMessage(err.Error(), cfg))
	}
	return publicURL, nil
}

// TestOSSConnection 测试阿里云 OSS 连通性与（如已配置）STS AssumeRole 签发能力。
// 错误信息经过严格脱敏，绝不暴露 AK/SK/RoleARN/Bucket/Endpoint。
func (s *AliyunOSSDirectService) TestOSSConnection(
	ctx context.Context,
	draft *UpdateAsyncMediaSettingsInput,
) *TestOSSConnectionResult {
	if s == nil || s.settings == nil {
		return &TestOSSConnectionResult{
			OK:      false,
			Message: "async media settings service is unavailable",
		}
	}

	cfg, err := s.settings.ResolveEffectiveConfigWithDraft(ctx, draft)
	if err != nil {
		return &TestOSSConnectionResult{
			OK:      false,
			Message: sanitizeOSSErrorMessage(err.Error(), nil),
		}
	}

	missing := missingOSSRequiredFields(cfg)
	if len(missing) > 0 {
		return &TestOSSConnectionResult{
			OK:      false,
			Message: "incomplete OSS configuration: missing " + strings.Join(missing, ", "),
		}
	}
	// 对配置格式进行校验（跳过 oss_enabled 门禁以便在启用前即可先测试连通性）。
	testCfg := cfg.Clone()
	testCfg.OSSEnabled = false
	if err := validateAsyncMediaConfig(testCfg); err != nil {
		return &TestOSSConnectionResult{
			OK:      false,
			Message: sanitizeOSSErrorMessage(err.Error(), cfg),
		}
	}

	if cfg.OSSRequireSTS && strings.TrimSpace(cfg.OSSSTSRoleARN) == "" {
		return &TestOSSConnectionResult{
			OK:          false,
			STSVerified: false,
			Message:     ErrAsyncMediaSTSRequired.Message,
		}
	}

	now := s.nowUTC()
	stsVerified := false
	if strings.TrimSpace(cfg.OSSSTSRoleARN) != "" {
		testKey := fmt.Sprintf("%s/_connectivity_test/%s.tmp",
			strings.Trim(cfg.OSSUploadPrefix, "/"),
			strings.ReplaceAll(uuid.NewString(), "-", ""),
		)
		stsCreds, stsErr := s.assumeRoleForObject(ctx, cfg, testKey, "sub2api-conn-test")
		if stsErr != nil {
			return &TestOSSConnectionResult{
				OK:          false,
				STSVerified: false,
				Message:     "STS AssumeRole failed: " + sanitizeOSSErrorMessage(stsErr.Error(), cfg),
			}
		}
		if _, signErr := buildOSSV4PresignedPutURL(cfg, stsCreds, testKey, "application/octet-stream", 1, now, cfg.EffectivePresignExpirySeconds(), cfg.OSSAccelerateUserUpload); signErr != nil {
			return &TestOSSConnectionResult{
				OK:          false,
				STSVerified: false,
				Message:     "STS presign verification failed: " + sanitizeOSSErrorMessage(signErr.Error(), cfg),
			}
		}
		stsVerified = true
	}

	if err := s.probeOSSBucket(ctx, cfg, now, false); err != nil {
		return &TestOSSConnectionResult{
			OK:          false,
			STSVerified: stsVerified,
			Message:     "OSS bucket connection check failed: " + sanitizeOSSErrorMessage(err.Error(), cfg),
		}
	}

	accelerateVerified := false
	if cfg.HasAnyOSSAccelerateEnabled() {
		if cfg.OSSAccelerateUserUpload {
			if _, urlErr := resolveOSSUploadBaseURL(cfg, true); urlErr != nil {
				return &TestOSSConnectionResult{
					OK:                 false,
					STSVerified:        stsVerified,
					AccelerateVerified: false,
					Message:            "OSS accelerate upload domain check failed: " + sanitizeOSSErrorMessage(urlErr.Error(), cfg),
				}
			}
		}
		if cfg.OSSAccelerateUpstreamDownload || cfg.OSSAccelerateUserDownload {
			if _, urlErr := buildOSSPublicURL(cfg, "connectivity-check", true); urlErr != nil {
				return &TestOSSConnectionResult{
					OK:                 false,
					STSVerified:        stsVerified,
					AccelerateVerified: false,
					Message:            "OSS accelerate public URL check failed: " + sanitizeOSSErrorMessage(urlErr.Error(), cfg),
				}
			}
		}
		if err := s.probeOSSBucket(ctx, cfg, now, true); err != nil {
			return &TestOSSConnectionResult{
				OK:                 false,
				STSVerified:        stsVerified,
				AccelerateVerified: false,
				Message:            "OSS accelerate endpoint check failed: " + sanitizeOSSErrorMessage(err.Error(), cfg),
			}
		}
		accelerateVerified = true
	}

	switch {
	case stsVerified && accelerateVerified:
		return &TestOSSConnectionResult{
			OK:                 true,
			STSVerified:        true,
			AccelerateVerified: true,
			Message:            "OSS bucket connection, transfer acceleration and STS AssumeRole verified",
		}
	case accelerateVerified:
		return &TestOSSConnectionResult{
			OK:                 true,
			STSVerified:        false,
			AccelerateVerified: true,
			Message:            "OSS bucket connection and transfer acceleration verified",
		}
	case stsVerified:
		return &TestOSSConnectionResult{
			OK:                 true,
			STSVerified:        true,
			AccelerateVerified: false,
			Message:            "OSS bucket connection and STS AssumeRole verified",
		}
	default:
		return &TestOSSConnectionResult{
			OK:                 true,
			STSVerified:        false,
			AccelerateVerified: false,
			Message:            "OSS bucket connection verified",
		}
	}
}

func missingOSSRequiredFields(cfg *AsyncMediaConfig) []string {
	if cfg == nil {
		return []string{"oss_region", "oss_endpoint", "oss_bucket", "oss_access_key_id", "oss_access_key_secret"}
	}
	var missing []string
	if strings.TrimSpace(cfg.OSSRegion) == "" {
		missing = append(missing, "oss_region")
	}
	if strings.TrimSpace(cfg.OSSEndpoint) == "" {
		missing = append(missing, "oss_endpoint")
	}
	if strings.TrimSpace(cfg.OSSBucket) == "" {
		missing = append(missing, "oss_bucket")
	}
	if strings.TrimSpace(cfg.OSSAccessKeyID) == "" {
		missing = append(missing, "oss_access_key_id")
	}
	if strings.TrimSpace(cfg.OSSAccessKeySecret) == "" {
		missing = append(missing, "oss_access_key_secret")
	}
	return missing
}

func validateMediaUploadPresignRequest(
	req MediaUploadPresignRequest,
	cfg *AsyncMediaConfig,
) (mediaType, contentType, ext, uploadMode string, effectiveMax int64, err error) {
	mediaType = strings.ToLower(strings.TrimSpace(req.MediaType))
	rulesByMIME, ok := allowedUploadContentRules[mediaType]
	if !ok {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			"media_type must be one of image, video, audio",
		)
	}

	rawCT := strings.TrimSpace(req.ContentType)
	if rawCT == "" {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			"content_type is required",
		)
	}
	parsedCT, _, parseErr := mime.ParseMediaType(rawCT)
	if parseErr != nil {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			"invalid content_type format",
		)
	}
	contentType = strings.ToLower(strings.TrimSpace(parsedCT))
	rule, ok := rulesByMIME[contentType]
	if !ok {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			fmt.Sprintf("content_type %q is not allowed for media_type %q", contentType, mediaType),
		)
	}

	ext, err = extractSafeUploadExtension(req.Filename, rule)
	if err != nil {
		return "", "", "", "", 0, err
	}

	effectiveMax = cfg.EffectiveMaxUploadBytes()
	if effectiveMax > AsyncMediaMaxUploadBytes {
		effectiveMax = AsyncMediaMaxUploadBytes
	}
	if req.FileSize <= 0 {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			"file_size must be greater than 0",
		)
	}
	if req.FileSize > effectiveMax || req.FileSize > AsyncMediaMaxUploadBytes {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_UPLOAD_TOO_LARGE",
			fmt.Sprintf("file_size %d exceeds maximum allowed %d bytes (hard limit 50MB)", req.FileSize, effectiveMax),
		)
	}

	uploadMode = strings.ToLower(strings.TrimSpace(req.UploadMode))
	if uploadMode == "" {
		uploadMode = MediaUploadModePut
	}
	if uploadMode != MediaUploadModePut && uploadMode != MediaUploadModePost {
		return "", "", "", "", 0, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			"upload_mode must be put or post",
		)
	}

	return mediaType, contentType, ext, uploadMode, effectiveMax, nil
}

func extractSafeUploadExtension(filename string, rule mediaContentRule) (string, error) {
	trimmed := strings.TrimSpace(filename)
	if trimmed == "" {
		return rule.defaultExt, nil
	}
	if strings.Contains(trimmed, "..") || strings.ContainsAny(trimmed, "/\\\x00") {
		return "", infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			"filename must not contain path separators or traversal sequences",
		)
	}
	ext := strings.ToLower(filepath.Ext(trimmed))
	if ext == "" {
		return rule.defaultExt, nil
	}
	if _, ok := rule.allowedExts[ext]; !ok {
		return "", infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
			fmt.Sprintf("file extension %q is not allowed for the specified content_type", ext),
		)
	}
	return ext, nil
}

func buildUploadObjectKey(prefix, mediaType string, userID int64, uploadID, ext string, now time.Time) string {
	cleanPrefix := strings.Trim(strings.TrimSpace(prefix), "/")
	if cleanPrefix == "" {
		cleanPrefix = DefaultAsyncMediaUploadPrefix
	}
	return fmt.Sprintf("%s/%s/%04d/%02d/%02d/u%d/%s%s",
		cleanPrefix, mediaType, now.Year(), int(now.Month()), now.Day(), userID, uploadID, ext,
	)
}

func buildArtifactObjectKey(prefix, mediaType, taskID string, index int, ext string, now time.Time) string {
	cleanPrefix := strings.Trim(strings.TrimSpace(prefix), "/")
	if cleanPrefix == "" {
		cleanPrefix = DefaultAsyncMediaArtifactPrefix
	}
	return fmt.Sprintf("%s/%s/%04d/%02d/%02d/%s/%d%s",
		cleanPrefix, mediaType, now.Year(), int(now.Month()), now.Day(), taskID, index, ext,
	)
}

// ─── 阿里云 STS AssumeRole（纯 Go stdlib RPC + HMAC-SHA1） ───

type aliyunSTSAssumeRoleResponse struct {
	RequestID   string `json:"RequestId"`
	Code        string `json:"Code"`
	Message     string `json:"Message"`
	Credentials *struct {
		AccessKeyID     string `json:"AccessKeyId"`
		AccessKeySecret string `json:"AccessKeySecret"`
		SecurityToken   string `json:"SecurityToken"`
		Expiration      string `json:"Expiration"`
	} `json:"Credentials"`
}

// buildSingleObjectPutPolicy 构造最小权限单对象 PutObject STS 策略 JSON。
func buildSingleObjectPutPolicy(bucket, objectKey string) (string, error) {
	resource := fmt.Sprintf("acs:oss:*:*:%s/%s", bucket, strings.TrimLeft(objectKey, "/"))
	policy := map[string]any{
		"Version": "1",
		"Statement": []map[string]any{
			{
				"Effect":   "Allow",
				"Action":   []string{"oss:PutObject"},
				"Resource": []string{resource},
			},
		},
	}
	raw, err := json.Marshal(policy)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *AliyunOSSDirectService) assumeRoleForObject(
	ctx context.Context,
	cfg *AsyncMediaConfig,
	objectKey, roleSessionName string,
) (ossSigningCredentials, error) {
	policyJSON, err := buildSingleObjectPutPolicy(cfg.OSSBucket, objectKey)
	if err != nil {
		return ossSigningCredentials{}, err
	}

	now := s.nowUTC()
	params := map[string]string{
		"Action":           "AssumeRole",
		"Version":          aliyunSTSAPIVersion,
		"Format":           "JSON",
		"AccessKeyId":      cfg.OSSAccessKeyID,
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureVersion": "1.0",
		"SignatureNonce":   uuid.NewString(),
		"Timestamp":        now.Format("2006-01-02T15:04:05Z"),
		"RoleArn":          cfg.OSSSTSRoleARN,
		"RoleSessionName":  sanitizeRoleSessionName(roleSessionName),
		"DurationSeconds":  strconv.Itoa(aliyunSTSV4MinDurationSec),
		"Policy":           policyJSON,
	}

	canonicalQuery := buildAliyunRPCCanonicalQuery(params)
	stringToSign := "POST&%2F&" + aliyunPercentEncode(canonicalQuery)
	sig := signAliyunRPCHMACSHA1(cfg.OSSAccessKeySecret+"&", stringToSign)
	formBody := canonicalQuery + "&Signature=" + aliyunPercentEncode(sig)

	endpoint := cfg.EffectiveSTSEndpoint()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/", strings.NewReader(formBody))
	if err != nil {
		return ossSigningCredentials{}, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("Accept", "application/json")

	client := s.stsHTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return ossSigningCredentials{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ossSigningCredentials{}, err
	}

	var parsed aliyunSTSAssumeRoleResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ossSigningCredentials{}, fmt.Errorf("unexpected STS response status %d", resp.StatusCode)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		code := strings.TrimSpace(parsed.Code)
		msg := strings.TrimSpace(parsed.Message)
		if code != "" || msg != "" {
			return ossSigningCredentials{}, fmt.Errorf("STS error %d (%s): %s", resp.StatusCode, code, msg)
		}
		return ossSigningCredentials{}, fmt.Errorf("STS error status %d", resp.StatusCode)
	}
	if parsed.Credentials == nil ||
		strings.TrimSpace(parsed.Credentials.AccessKeyID) == "" ||
		strings.TrimSpace(parsed.Credentials.AccessKeySecret) == "" ||
		strings.TrimSpace(parsed.Credentials.SecurityToken) == "" {
		return ossSigningCredentials{}, errors.New("STS response missing temporary credentials")
	}
	return ossSigningCredentials{
		AccessKeyID:     strings.TrimSpace(parsed.Credentials.AccessKeyID),
		AccessKeySecret: strings.TrimSpace(parsed.Credentials.AccessKeySecret),
		SecurityToken:   strings.TrimSpace(parsed.Credentials.SecurityToken),
	}, nil
}

func sanitizeRoleSessionName(name string) string {
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '.' || r == '@' || r == '-' || r == '_' || r == '=' {
			_, _ = b.WriteRune(r)
		}
		if b.Len() >= 64 {
			break
		}
	}
	out := b.String()
	if len(out) < 2 {
		return "sub2api-upload"
	}
	return out
}

func buildAliyunRPCCanonicalQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "Signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, aliyunPercentEncode(k)+"="+aliyunPercentEncode(params[k]))
	}
	return strings.Join(parts, "&")
}

func signAliyunRPCHMACSHA1(key, data string) string {
	mac := hmac.New(sha1.New, []byte(key))
	_, _ = mac.Write([]byte(data))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// ─── 阿里云 OSS V4 签名（OSS4-HMAC-SHA256，纯 Go stdlib） ───

func deriveOSSV4SigningKey(secret, dateStamp, region string) []byte {
	kDate := hmacSHA256([]byte("aliyun_v4"+secret), []byte(dateStamp))
	kRegion := hmacSHA256(kDate, []byte(region))
	kService := hmacSHA256(kRegion, []byte("oss"))
	return hmacSHA256(kService, []byte(aliyunOSSV4RequestSuffix))
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// resolveOSSAccelerateEndpoint 解析阿里云 OSS 传输加速端点。
// 若已配置 oss_accelerate_endpoint 则使用之，否则回落默认全球传输加速端点 https://oss-accelerate.aliyuncs.com。
func resolveOSSAccelerateEndpoint(cfg *AsyncMediaConfig) string {
	if cfg != nil && strings.TrimSpace(cfg.OSSAccelerateEndpoint) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.OSSAccelerateEndpoint), "/")
	}
	return DefaultOSSAccelerateEndpoint
}

// resolveOSSUploadBaseURL 解析直传使用的基底 URL（优先使用自定义域名隐藏原生 Bucket/Endpoint）。
// 当 useAccelerate=true 时使用加速自定义域名或传输加速虚拟主机域名；
// 当 useAccelerate=false 时保持常规自定义域名或原生虚拟主机域名。
func resolveOSSUploadBaseURL(cfg *AsyncMediaConfig, useAccelerate bool) (string, error) {
	if useAccelerate {
		if strings.TrimSpace(cfg.OSSAccelerateCustomDomain) != "" {
			return strings.TrimRight(strings.TrimSpace(cfg.OSSAccelerateCustomDomain), "/"), nil
		}
		return buildOSSAccelerateVirtualHostedBaseURL(cfg)
	}
	if strings.TrimSpace(cfg.OSSCustomDomain) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.OSSCustomDomain), "/"), nil
	}
	return buildOSSVirtualHostedBaseURL(cfg)
}

// buildOSSVirtualHostedBaseURLForEndpoint 按指定端点构造虚拟主机域名：scheme://{bucket}.{endpoint_host}。
func buildOSSVirtualHostedBaseURLForEndpoint(endpoint, bucket string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || strings.TrimSpace(parsed.Host) == "" {
		return "", errors.New("invalid OSS endpoint")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "" {
		scheme = "https"
	}
	host := parsed.Host
	bucket = strings.TrimSpace(bucket)
	if bucket == "" {
		return "", errors.New("OSS bucket is empty")
	}
	// 若 endpoint 已带 bucket 前缀则不重复拼接。
	if !strings.HasPrefix(strings.ToLower(host), strings.ToLower(bucket)+".") {
		host = bucket + "." + host
	}
	return scheme + "://" + host, nil
}

// buildOSSVirtualHostedBaseURL 构造原生常规虚拟主机域名：scheme://{bucket}.{endpoint_host}。
func buildOSSVirtualHostedBaseURL(cfg *AsyncMediaConfig) (string, error) {
	return buildOSSVirtualHostedBaseURLForEndpoint(cfg.OSSEndpoint, cfg.OSSBucket)
}

// buildOSSAccelerateVirtualHostedBaseURL 构造传输加速虚拟主机域名：scheme://{bucket}.{accelerate_endpoint_host}。
func buildOSSAccelerateVirtualHostedBaseURL(cfg *AsyncMediaConfig) (string, error) {
	return buildOSSVirtualHostedBaseURLForEndpoint(resolveOSSAccelerateEndpoint(cfg), cfg.OSSBucket)
}

// buildOSSPublicURL 构造公网访问链接。
// 当 useAccelerate=true 时：优先 oss_accelerate_public_base_url → oss_accelerate_custom_domain → 传输加速虚拟主机域名；
// 当 useAccelerate=false 时：优先 oss_public_base_url → oss_custom_domain → 常规虚拟主机域名。
func buildOSSPublicURL(cfg *AsyncMediaConfig, objectKey string, useAccelerate bool) (string, error) {
	var base string
	if useAccelerate {
		base = strings.TrimRight(strings.TrimSpace(cfg.OSSAcceleratePublicBaseURL), "/")
		if base == "" {
			base = strings.TrimRight(strings.TrimSpace(cfg.OSSAccelerateCustomDomain), "/")
		}
		if base == "" {
			var err error
			base, err = buildOSSAccelerateVirtualHostedBaseURL(cfg)
			if err != nil {
				return "", err
			}
		}
	} else {
		base = strings.TrimRight(strings.TrimSpace(cfg.OSSPublicBaseURL), "/")
		if base == "" {
			base = strings.TrimRight(strings.TrimSpace(cfg.OSSCustomDomain), "/")
		}
		if base == "" {
			var err error
			base, err = buildOSSVirtualHostedBaseURL(cfg)
			if err != nil {
				return "", err
			}
		}
	}
	return base + "/" + ossURIEncode(strings.TrimLeft(objectKey, "/"), false), nil
}

// buildOSSV4PresignedPutURL 构造阿里云 OSS V4 Query Presigned PUT URL。
// 按阿里云 OSS V4 规范：content-type 属默认签名头仅写入 CanonicalHeaders（不重复列入 x-oss-additional-headers），
// content-length 与 host 写入 CanonicalHeaders 并通过 x-oss-additional-headers=content-length;host 强制 OSS 校验
// 精确体积（<=50MB）与目标 Host（CNAME 自定义域名、传输加速域名或原生虚拟主机域名）。
// 走传输加速时，CredentialScope 中的 Region 必须保持 Bucket 真实区域 cfg.OSSRegion，绝不可使用 accelerate。
func buildOSSV4PresignedPutURL(
	cfg *AsyncMediaConfig,
	creds ossSigningCredentials,
	objectKey, contentType string,
	contentLength int64,
	now time.Time,
	expirySeconds int,
	useAccelerate bool,
) (string, error) {
	baseURL, err := resolveOSSUploadBaseURL(cfg, useAccelerate)
	if err != nil {
		return "", err
	}
	parsedBase, err := url.Parse(baseURL)
	if err != nil || strings.TrimSpace(parsedBase.Host) == "" {
		return "", errors.New("invalid OSS upload base URL")
	}
	uploadHost := strings.TrimSpace(parsedBase.Host)

	region := normalizeOSSRegion(cfg.OSSRegion)
	if region == "" {
		return "", errors.New("OSS region is empty")
	}
	bucket := strings.TrimSpace(cfg.OSSBucket)
	if bucket == "" {
		return "", errors.New("OSS bucket is empty")
	}

	dateStamp := now.UTC().Format("20060102")
	isoDate := now.UTC().Format("20060102T150405Z")
	scope := fmt.Sprintf("%s/%s/oss/%s", dateStamp, region, aliyunOSSV4RequestSuffix)
	credential := creds.AccessKeyID + "/" + scope
	additionalHeaders := "content-length;host"

	queryParams := map[string]string{
		"x-oss-signature-version":  aliyunOSSV4SignatureVersion,
		"x-oss-credential":         credential,
		"x-oss-date":               isoDate,
		"x-oss-expires":            strconv.Itoa(expirySeconds),
		"x-oss-additional-headers": additionalHeaders,
	}
	if strings.TrimSpace(creds.SecurityToken) != "" {
		queryParams["x-oss-security-token"] = creds.SecurityToken
	}

	canonicalURI := "/" + ossURIEncode(bucket, true) + "/" + ossURIEncode(strings.TrimLeft(objectKey, "/"), false)
	canonicalQuery := buildOSSV4CanonicalQuery(queryParams)
	canonicalHeaders := fmt.Sprintf(
		"content-length:%d\ncontent-type:%s\nhost:%s\n",
		contentLength,
		strings.TrimSpace(contentType),
		uploadHost,
	)

	canonicalRequest := strings.Join([]string{
		http.MethodPut,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		additionalHeaders,
		aliyunOSSV4UnsignedPayload,
	}, "\n")

	stringToSign := strings.Join([]string{
		aliyunOSSV4SignatureVersion,
		isoDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := deriveOSSV4SigningKey(creds.AccessKeySecret, dateStamp, region)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	encodedObjectPath := ossURIEncode(strings.TrimLeft(objectKey, "/"), false)
	fullQuery := canonicalQuery + "&x-oss-signature=" + signature
	return baseURL + "/" + encodedObjectPath + "?" + fullQuery, nil
}

// buildOSSV4PostObject 构造阿里云 OSS V4 PostObject 表单直传参数。
// Policy 严禁包含 bucket 名称（防止 Base64 解码泄露 Bucket），并原生强制 content-length-range <= effectiveMaxBytes（<=50MB）。
// 走传输加速时，CredentialScope 中的 Region 必须保持 Bucket 真实区域 cfg.OSSRegion。
func buildOSSV4PostObject(
	cfg *AsyncMediaConfig,
	creds ossSigningCredentials,
	objectKey, contentType string,
	effectiveMaxBytes int64,
	now, expiresAt time.Time,
	useAccelerate bool,
) (string, map[string]string, error) {
	if effectiveMaxBytes <= 0 || effectiveMaxBytes > AsyncMediaMaxUploadBytes {
		effectiveMaxBytes = AsyncMediaMaxUploadBytes
	}
	uploadURL, err := resolveOSSUploadBaseURL(cfg, useAccelerate)
	if err != nil {
		return "", nil, err
	}
	region := normalizeOSSRegion(cfg.OSSRegion)
	if region == "" {
		return "", nil, errors.New("OSS region is empty")
	}

	dateStamp := now.UTC().Format("20060102")
	isoDate := now.UTC().Format("20060102T150405Z")
	scope := fmt.Sprintf("%s/%s/oss/%s", dateStamp, region, aliyunOSSV4RequestSuffix)
	credential := creds.AccessKeyID + "/" + scope

	conditions := []any{
		[]any{"eq", "$key", objectKey},
		[]any{"eq", "$Content-Type", contentType},
		[]any{"content-length-range", int64(1), effectiveMaxBytes},
		[]any{"eq", "$x-oss-signature-version", aliyunOSSV4SignatureVersion},
		[]any{"eq", "$x-oss-credential", credential},
		[]any{"eq", "$x-oss-date", isoDate},
		[]any{"eq", "$success_action_status", "200"},
	}
	if strings.TrimSpace(creds.SecurityToken) != "" {
		conditions = append(conditions, []any{"eq", "$x-oss-security-token", creds.SecurityToken})
	}

	policyDoc := map[string]any{
		"expiration": expiresAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		"conditions": conditions,
	}
	policyJSON, err := json.Marshal(policyDoc)
	if err != nil {
		return "", nil, err
	}
	policyBase64 := base64.StdEncoding.EncodeToString(policyJSON)

	signingKey := deriveOSSV4SigningKey(creds.AccessKeySecret, dateStamp, region)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(policyBase64)))

	fields := map[string]string{
		"key":                     objectKey,
		"Content-Type":            contentType,
		"policy":                  policyBase64,
		"x-oss-signature-version": aliyunOSSV4SignatureVersion,
		"x-oss-credential":        credential,
		"x-oss-date":              isoDate,
		"x-oss-signature":         signature,
		"success_action_status":   "200",
	}
	if strings.TrimSpace(creds.SecurityToken) != "" {
		fields["x-oss-security-token"] = creds.SecurityToken
	}

	return uploadURL, fields, nil
}

// signOSSV4RequestHeader 为服务端直连 OSS 的 HTTP 请求（PUT Object / GetBucketLocation / ListObjectsV2）生成 OSS V4 Authorization 头。
// 按阿里云 OSS V4 官方规范，x-oss-content-sha256 与 CanonicalRequest 末行 HashedPayload 仅支持固定字面量 "UNSIGNED-PAYLOAD"。
func signOSSV4RequestHeader(
	req *http.Request,
	cfg *AsyncMediaConfig,
	creds ossSigningCredentials,
	canonicalObjectPath string,
	now time.Time,
) error {
	region := normalizeOSSRegion(cfg.OSSRegion)
	if region == "" {
		return errors.New("OSS region is empty")
	}
	bucket := strings.TrimSpace(cfg.OSSBucket)
	if bucket == "" {
		return errors.New("OSS bucket is empty")
	}
	dateStamp := now.UTC().Format("20060102")
	isoDate := now.UTC().Format("20060102T150405Z")
	scope := fmt.Sprintf("%s/%s/oss/%s", dateStamp, region, aliyunOSSV4RequestSuffix)
	credential := creds.AccessKeyID + "/" + scope

	req.Header.Set("x-oss-date", isoDate)
	req.Header.Set("x-oss-content-sha256", aliyunOSSV4UnsignedPayload)
	if st := strings.TrimSpace(creds.SecurityToken); st != "" {
		req.Header.Set("x-oss-security-token", st)
	}

	hostHeader := strings.TrimSpace(req.Host)
	if hostHeader == "" && req.URL != nil {
		hostHeader = strings.TrimSpace(req.URL.Host)
	}
	if hostHeader == "" {
		return errors.New("OSS request host is empty")
	}
	// 显式对齐 req.Host，确保 Go http.Client 实际发出的 Host 请求头与 V4 签名完全一致。
	req.Host = hostHeader

	// OSS V4 CanonicalHeaders：默认包含 content-type、content-md5 及全部 x-oss-*，附加签名 host。
	canonicalHeaderMap := map[string]string{
		"host": hostHeader,
	}
	for k, vals := range req.Header {
		lowK := strings.ToLower(k)
		if lowK != "content-type" && lowK != "content-md5" && !strings.HasPrefix(lowK, "x-oss-") {
			continue
		}
		trimmedVals := make([]string, 0, len(vals))
		for _, v := range vals {
			trimmedVals = append(trimmedVals, strings.TrimSpace(v))
		}
		if joined := strings.Join(trimmedVals, ","); joined != "" {
			canonicalHeaderMap[lowK] = joined
		}
	}

	headerKeys := make([]string, 0, len(canonicalHeaderMap))
	for k := range canonicalHeaderMap {
		headerKeys = append(headerKeys, k)
	}
	sort.Strings(headerKeys)
	var headerBuf strings.Builder
	for _, k := range headerKeys {
		_, _ = headerBuf.WriteString(k)
		_ = headerBuf.WriteByte(':')
		_, _ = headerBuf.WriteString(canonicalHeaderMap[k])
		_ = headerBuf.WriteByte('\n')
	}

	cleanObjectPath := strings.TrimLeft(canonicalObjectPath, "/")
	canonicalURI := "/" + ossURIEncode(bucket, true) + "/"
	if cleanObjectPath != "" {
		canonicalURI += cleanObjectPath
	}
	canonicalQuery := ""
	if req.URL != nil && req.URL.RawQuery != "" {
		rawValues, err := url.ParseQuery(req.URL.RawQuery)
		if err != nil {
			return fmt.Errorf("parse OSS query string: %w", err)
		}
		flat := make(map[string]string, len(rawValues))
		for k, vals := range rawValues {
			if len(vals) > 0 {
				flat[k] = vals[0]
			} else {
				flat[k] = ""
			}
		}
		canonicalQuery = buildOSSV4CanonicalQuery(flat)
	}

	additionalHeaders := "host"
	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		canonicalQuery,
		headerBuf.String(),
		additionalHeaders,
		aliyunOSSV4UnsignedPayload,
	}, "\n")

	stringToSign := strings.Join([]string{
		aliyunOSSV4SignatureVersion,
		isoDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := deriveOSSV4SigningKey(creds.AccessKeySecret, dateStamp, region)
	signature := hex.EncodeToString(hmacSHA256(signingKey, []byte(stringToSign)))

	authValue := fmt.Sprintf("%s Credential=%s,AdditionalHeaders=%s,Signature=%s",
		aliyunOSSV4SignatureVersion, credential, additionalHeaders, signature,
	)
	req.Header.Set("Authorization", authValue)
	return nil
}

type ossErrorXMLResponse struct {
	XMLName   xml.Name `xml:"Error"`
	Code      string   `xml:"Code"`
	Message   string   `xml:"Message"`
	RequestID string   `xml:"RequestId"`
}

type ossLocationConstraintResponse struct {
	XMLName  xml.Name `xml:"LocationConstraint"`
	Location string   `xml:",chardata"`
}

func parseOSSErrorXML(body []byte) (code, message, requestID string) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return "", "", ""
	}
	var parsed ossErrorXMLResponse
	if err := xml.Unmarshal(trimmed, &parsed); err != nil {
		return "", "", ""
	}
	return strings.TrimSpace(parsed.Code), strings.TrimSpace(parsed.Message), strings.TrimSpace(parsed.RequestID)
}

func parseOSSLocationConstraint(body []byte) string {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return ""
	}
	var parsed ossLocationConstraintResponse
	if err := xml.Unmarshal(trimmed, &parsed); err != nil {
		return ""
	}
	return normalizeOSSRegion(parsed.Location)
}

func formatOSSHTTPError(operation string, statusCode int, body []byte, cfg *AsyncMediaConfig) error {
	code, msg, _ := parseOSSErrorXML(body)
	cleanCode := ""
	if code != "" {
		cleanCode = sanitizeOSSErrorMessage(code, cfg)
	}
	cleanMsg := ""
	if msg != "" {
		cleanMsg = sanitizeOSSErrorMessage(msg, cfg)
	}

	switch {
	case cleanCode != "" && cleanMsg != "":
		return fmt.Errorf("OSS %s failed (HTTP %d, %s): %s", operation, statusCode, cleanCode, cleanMsg)
	case cleanCode != "":
		return fmt.Errorf("OSS %s failed (HTTP %d, %s)", operation, statusCode, cleanCode)
	case cleanMsg != "":
		return fmt.Errorf("OSS %s failed (HTTP %d): %s", operation, statusCode, cleanMsg)
	}

	raw := strings.TrimSpace(string(body))
	if raw != "" {
		return fmt.Errorf("OSS %s failed (HTTP %d): %s", operation, statusCode, sanitizeOSSErrorMessage(raw, cfg))
	}
	return fmt.Errorf("OSS %s failed (HTTP %d)", operation, statusCode)
}

func (s *AliyunOSSDirectService) putObjectToOSS(
	ctx context.Context,
	cfg *AsyncMediaConfig,
	objectKey, contentType string,
	data []byte,
	now time.Time,
) error {
	var (
		baseURL string
		err     error
	)
	if cfg.OSSAccelerateServerFetch {
		baseURL, err = buildOSSAccelerateVirtualHostedBaseURL(cfg)
	} else {
		baseURL, err = buildOSSVirtualHostedBaseURL(cfg)
	}
	if err != nil {
		return err
	}
	encodedKey := ossURIEncode(strings.TrimLeft(objectKey, "/"), false)
	targetURL := baseURL + "/" + encodedKey

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, targetURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", contentType)

	creds := ossSigningCredentials{
		AccessKeyID:     cfg.OSSAccessKeyID,
		AccessKeySecret: cfg.OSSAccessKeySecret,
	}
	if err := signOSSV4RequestHeader(req, cfg, creds, encodedKey, now); err != nil {
		return err
	}

	client := s.ossHTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultAsyncOSSUploadTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, ossErrorBodyReadLimit))
		return formatOSSHTTPError("PutObject", resp.StatusCode, errBody, cfg)
	}
	return nil
}

func (s *AliyunOSSDirectService) doSignedOSSBucketGet(
	ctx context.Context,
	cfg *AsyncMediaConfig,
	creds ossSigningCredentials,
	targetURL string,
	now time.Time,
) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, nil, err
	}
	if err := signOSSV4RequestHeader(req, cfg, creds, "", now); err != nil {
		return 0, nil, err
	}

	client := s.ossHTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, ossErrorBodyReadLimit))
	if readErr != nil {
		return resp.StatusCode, nil, readErr
	}
	return resp.StatusCode, body, nil
}

// probeOSSBucket 使用阿里云 OSS 官方 GetBucketLocation (GET /?location) 探测 Bucket 连通性与地域一致性；
// 若因 RAM 子账号缺少 oss:GetBucketLocation 权限返回 403 AccessDenied，则自动尝试 ListObjectsV2 (GET /?list-type=2&max-keys=1) 兜底验证。
func (s *AliyunOSSDirectService) probeOSSBucket(ctx context.Context, cfg *AsyncMediaConfig, now time.Time, useAccelerate bool) error {
	var (
		baseURL string
		err     error
	)
	if useAccelerate {
		baseURL, err = buildOSSAccelerateVirtualHostedBaseURL(cfg)
	} else {
		baseURL, err = buildOSSVirtualHostedBaseURL(cfg)
	}
	if err != nil {
		return err
	}

	creds := ossSigningCredentials{
		AccessKeyID:     cfg.OSSAccessKeyID,
		AccessKeySecret: cfg.OSSAccessKeySecret,
	}

	status, body, err := s.doSignedOSSBucketGet(ctx, cfg, creds, baseURL+"/?location", now)
	if err != nil {
		return err
	}
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		actualRegion := parseOSSLocationConstraint(body)
		expectedRegion := normalizeOSSRegion(cfg.OSSRegion)
		if actualRegion != "" && expectedRegion != "" && actualRegion != expectedRegion {
			return fmt.Errorf("OSS bucket region mismatch: configured %q, bucket actual location is %q", expectedRegion, actualRegion)
		}
		return nil
	}

	// 仅在 403 AccessDenied 时触发兜底，SignatureDoesNotMatch / InvalidAccessKeyId 等鉴权错误必须立即返回。
	if status == http.StatusForbidden {
		errCode, _, _ := parseOSSErrorXML(body)
		if errCode == "AccessDenied" {
			fbStatus, fbBody, fbErr := s.doSignedOSSBucketGet(ctx, cfg, creds, baseURL+"/?list-type=2&max-keys=1", now)
			if fbErr != nil {
				return fbErr
			}
			if fbStatus >= http.StatusOK && fbStatus < http.StatusMultipleChoices {
				return nil
			}
			if fbStatus == http.StatusForbidden {
				fbCode, fbMsg, _ := parseOSSErrorXML(fbBody)
				if fbCode == "AccessDenied" {
					if fbMsg != "" {
						cleanDetail := sanitizeOSSErrorMessage(fbMsg, cfg)
						if len(cleanDetail) > 160 {
							cleanDetail = cleanDetail[:160] + "..."
						}
						return fmt.Errorf(
							"OSS GetBucketLocation and ListObjectsV2 both failed (HTTP 403, AccessDenied): please grant oss:GetBucketLocation or oss:ListObjects permission (%s)",
							cleanDetail,
						)
					}
					return errors.New("OSS GetBucketLocation and ListObjectsV2 both failed (HTTP 403, AccessDenied): please grant oss:GetBucketLocation or oss:ListObjects permission")
				}
			}
			return formatOSSHTTPError("ListObjectsV2", fbStatus, fbBody, cfg)
		}
	}

	return formatOSSHTTPError("GetBucketLocation", status, body, cfg)
}

// ─── 上游产物防 SSRF 安全下载 ───

func validateUpstreamArtifactURL(rawURL string) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_URL", "upstream artifact URL is empty")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_URL", "upstream artifact URL is malformed")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_URL", "upstream artifact URL must use http or https")
	}
	host := parsed.Hostname()
	if host == "" {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_URL", "upstream artifact URL missing host")
	}
	if isBlockedImageDownloadHost(host) {
		return ErrAsyncMediaSSRFBlocked
	}
	return nil
}

func (s *AliyunOSSDirectService) downloadUpstreamArtifact(
	ctx context.Context,
	upstreamURL, mediaType string,
) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstreamURL, nil)
	if err != nil {
		return nil, "", infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_URL", "invalid upstream artifact URL")
	}
	client := s.downloadHTTPClient
	if client == nil {
		client = newAsyncMediaDownloadHTTPClient(http.ProxyFromEnvironment)
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrAsyncMediaSSRFBlocked) || isSSRFBlockError(err) {
			return nil, "", ErrAsyncMediaSSRFBlocked
		}
		return nil, "", infraerrors.ServiceUnavailable("ASYNC_MEDIA_MIRROR_DOWNLOAD_FAILED", "failed to download upstream artifact").WithCause(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, "", infraerrors.ServiceUnavailable(
			"ASYNC_MEDIA_MIRROR_DOWNLOAD_FAILED",
			fmt.Sprintf("upstream artifact returned status %d", resp.StatusCode),
		)
	}

	limit := s.artifactMaxBytes
	if limit <= 0 {
		limit = defaultAsyncArtifactMirrorMaxBytes
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", infraerrors.ServiceUnavailable("ASYNC_MEDIA_MIRROR_DOWNLOAD_FAILED", "failed to read upstream artifact body").WithCause(err)
	}
	if int64(len(data)) > limit {
		return nil, "", infraerrors.BadRequest(
			"ASYNC_MEDIA_ARTIFACT_TOO_LARGE",
			fmt.Sprintf("upstream artifact exceeds maximum mirror size (%d bytes)", limit),
		)
	}
	if len(data) == 0 {
		return nil, "", infraerrors.ServiceUnavailable("ASYNC_MEDIA_MIRROR_DOWNLOAD_FAILED", "upstream artifact body is empty")
	}

	contentType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if contentType == "" || contentType == "application/octet-stream" {
		sniffed := strings.ToLower(strings.TrimSpace(strings.Split(http.DetectContentType(data), ";")[0]))
		if sniffed != "" && sniffed != "application/octet-stream" {
			contentType = sniffed
		}
	}
	// 拒绝明显的非媒体错误页（如上游返回 text/html 或 application/json 错误体）。
	if strings.HasPrefix(contentType, "text/") || contentType == "application/json" || contentType == "application/xml" {
		return nil, "", infraerrors.ServiceUnavailable(
			"ASYNC_MEDIA_MIRROR_INVALID_CONTENT",
			fmt.Sprintf("upstream artifact content-type %q is not valid %s media", contentType, mediaType),
		)
	}
	return data, contentType, nil
}

func isSSRFBlockError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not allowed for image download") ||
		strings.Contains(msg, "image url host is not allowed") ||
		strings.Contains(msg, "blocked by ssrf policy")
}

func resolveMirroredArtifactExtAndType(mediaType, contentType, extHint, upstreamURL string) (string, string) {
	allowed := allowedArtifactExtByMediaType[mediaType]
	cleanHint := strings.ToLower(strings.TrimSpace(extHint))
	if cleanHint != "" && !strings.HasPrefix(cleanHint, ".") {
		cleanHint = "." + cleanHint
	}
	if ct, ok := allowed[cleanHint]; ok {
		if strings.HasPrefix(contentType, mediaType+"/") {
			return cleanHint, contentType
		}
		return cleanHint, ct
	}

	if rules, ok := allowedUploadContentRules[mediaType]; ok {
		if rule, found := rules[contentType]; found {
			return rule.defaultExt, contentType
		}
	}

	if parsed, err := url.Parse(upstreamURL); err == nil {
		urlExt := strings.ToLower(path.Ext(parsed.Path))
		if ct, ok := allowed[urlExt]; ok {
			if strings.HasPrefix(contentType, mediaType+"/") {
				return urlExt, contentType
			}
			return urlExt, ct
		}
	}

	switch mediaType {
	case AsyncMediaTypeVideo:
		return ".mp4", "video/mp4"
	case AsyncMediaTypeAudio:
		return ".mp3", "audio/mpeg"
	default:
		return ".png", "image/png"
	}
}

// ─── 编码与错误脱敏辅助函数 ───

func buildOSSV4CanonicalQuery(params map[string]string) string {
	type queryKV struct {
		encKey string
		encVal string
	}
	items := make([]queryKV, 0, len(params))
	for k, v := range params {
		encKey := ossURIEncode(k, true)
		encVal := ""
		if v != "" {
			encVal = ossURIEncode(v, true)
		}
		items = append(items, queryKV{encKey: encKey, encVal: encVal})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].encKey != items[j].encKey {
			return items[i].encKey < items[j].encKey
		}
		return items[i].encVal < items[j].encVal
	})
	parts := make([]string, 0, len(items))
	for _, it := range items {
		if it.encVal == "" {
			parts = append(parts, it.encKey)
		} else {
			parts = append(parts, it.encKey+"="+it.encVal)
		}
	}
	return strings.Join(parts, "&")
}

// ossURIEncode 按 RFC 3986 进行百分比编码（用于 OSS V4 CanonicalURI 与 CanonicalQueryString）。
func ossURIEncode(s string, encodeSlash bool) string {
	var b strings.Builder
	b.Grow(len(s) + 16)
	const upperHex = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' ||
			(!encodeSlash && c == '/') {
			_ = b.WriteByte(c)
		} else {
			_ = b.WriteByte('%')
			_ = b.WriteByte(upperHex[c>>4])
			_ = b.WriteByte(upperHex[c&0x0F])
		}
	}
	return b.String()
}

// aliyunPercentEncode 实现阿里云 RPC 签名规范的特殊 URL 编码（RFC 3986，保留 ~，编码空格为 %20）。
func aliyunPercentEncode(s string) string {
	return ossURIEncode(s, true)
}

// sanitizeOSSErrorMessage 对错误消息脱敏，确保任何敏感凭证、RoleARN、Bucket、Endpoint 绝不泄露到响应中。
func sanitizeOSSErrorMessage(raw string, cfg *AsyncMediaConfig) string {
	msg := strings.TrimSpace(raw)
	if msg == "" {
		return "unknown OSS error"
	}
	if cfg != nil {
		secrets := []string{
			cfg.OSSAccessKeySecret,
			cfg.OSSAccessKeyID,
			cfg.OSSSTSRoleARN,
			cfg.OSSEndpoint,
			cfg.OSSAccelerateEndpoint,
			cfg.OSSBucket,
		}
		if parsed, err := url.Parse(cfg.OSSEndpoint); err == nil && parsed.Host != "" {
			secrets = append(secrets, parsed.Host)
		}
		if parsed, err := url.Parse(cfg.OSSAccelerateEndpoint); err == nil && parsed.Host != "" {
			secrets = append(secrets, parsed.Host)
		}
		// 先替换更长的敏感字符串，避免子串残留。
		sort.Slice(secrets, func(i, j int) bool {
			return len(secrets[i]) > len(secrets[j])
		})
		for _, sec := range secrets {
			sec = strings.TrimSpace(sec)
			if len(sec) >= 3 {
				msg = strings.ReplaceAll(msg, sec, "[REDACTED]")
			}
		}
	}
	if len(msg) > 400 {
		msg = msg[:400] + "..."
	}
	return msg
}

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	// SettingKeyAsyncMediaConfig 是 settings 表中保存全局异步产物交付策略与阿里云 OSS 配置的独立键。
	SettingKeyAsyncMediaConfig = "async_media_config"

	// AsyncArtifactDeliveryModePassthrough 直接透传上游产物链接（默认）。
	AsyncArtifactDeliveryModePassthrough = "passthrough"
	// AsyncArtifactDeliveryModeOSSMirror 将上游产物转存至本系统配置的阿里云 OSS 后下发公网链接。
	AsyncArtifactDeliveryModeOSSMirror = "oss_mirror"
	// AsyncArtifactDeliveryModeProxy 通过网关内容端点代理上游产物。
	AsyncArtifactDeliveryModeProxy = "proxy"

	// AsyncMediaMaxUploadBytes 是参考素材单文件直传的硬上限（50 MB，绝不可突破）。
	AsyncMediaMaxUploadBytes int64 = 50 * 1024 * 1024

	// DefaultAsyncMediaUploadPrefix 默认参考素材直传对象前缀。
	DefaultAsyncMediaUploadPrefix = "async-inputs"
	// DefaultAsyncMediaArtifactPrefix 默认上游产物转存对象前缀。
	DefaultAsyncMediaArtifactPrefix = "async-artifacts"

	// DefaultAsyncMediaPresignExpirySeconds 默认直传预签名有效期（秒）。
	DefaultAsyncMediaPresignExpirySeconds = 600
	// MinAsyncMediaPresignExpirySeconds 允许的最短直传预签名有效期（秒）。
	MinAsyncMediaPresignExpirySeconds = 60
	// MaxAsyncMediaPresignExpirySeconds 允许的最长直传预签名有效期（秒）。
	MaxAsyncMediaPresignExpirySeconds = 1800

	// DefaultOSSAccelerateEndpoint 默认阿里云 OSS 全球传输加速端点。
	DefaultOSSAccelerateEndpoint = "https://oss-accelerate.aliyuncs.com"
)

var (
	// ErrAsyncMediaInvalidConfig 表示异步媒体/OSS 配置项校验失败。
	ErrAsyncMediaInvalidConfig = infraerrors.BadRequest(
		"ASYNC_MEDIA_INVALID_CONFIG",
		"invalid async media configuration",
	)
	// ErrAsyncMediaUploadTooLarge 表示文件体积或上传大小上限超过 50MB 硬限制。
	ErrAsyncMediaUploadTooLarge = infraerrors.BadRequest(
		"ASYNC_MEDIA_UPLOAD_TOO_LARGE",
		"upload size exceeds the 50MB maximum limit",
	)
	// ErrAsyncMediaOSSNotEnabled 表示未启用或未完整配置阿里云 OSS。
	ErrAsyncMediaOSSNotEnabled = infraerrors.ServiceUnavailable(
		"ASYNC_MEDIA_OSS_UNAVAILABLE",
		"async media OSS direct upload is not enabled or configured",
	)
	// ErrAsyncMediaDirectUploadDisabled 表示未开启下游参考素材 OSS 直传预签名开关。
	ErrAsyncMediaDirectUploadDisabled = infraerrors.Forbidden(
		"ASYNC_MEDIA_DIRECT_UPLOAD_DISABLED",
		"reference media direct upload is disabled; please provide a publicly accessible HTTP/HTTPS URL instead",
	)
	// ErrAsyncMediaSTSRequired 表示开启了 oss_require_sts 但未配置 STS Role ARN。
	ErrAsyncMediaSTSRequired = infraerrors.BadRequest(
		"ASYNC_MEDIA_STS_REQUIRED",
		"STS role ARN is required when oss_require_sts is enabled",
	)
	// ErrAsyncMediaInvalidUploadRequest 表示直传预签名请求参数非法。
	ErrAsyncMediaInvalidUploadRequest = infraerrors.BadRequest(
		"ASYNC_MEDIA_INVALID_UPLOAD_REQUEST",
		"invalid media upload presign request",
	)
	// ErrAsyncMediaSSRFBlocked 表示上游产物地址命中 SSRF 防护策略。
	ErrAsyncMediaSSRFBlocked = infraerrors.Forbidden(
		"ASYNC_MEDIA_SSRF_BLOCKED",
		"upstream artifact URL is blocked by SSRF policy",
	)
)

var (
	ossBucketNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
	ossRegionPattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}[a-z0-9]$`)
)

// AsyncMediaConfig 是服务端完整配置（落库时敏感字段为 AES-256-GCM 密文；
// 经 GetEffectiveConfig 返回给服务端内部使用时为明文，严禁直接序列化返回给客户端）。
type AsyncMediaConfig struct {
	GlobalArtifactDeliveryMode    string `json:"global_artifact_delivery_mode"`
	OSSEnabled                    bool   `json:"oss_enabled"`
	OSSDirectUploadEnabled        bool   `json:"oss_direct_upload_enabled"`
	OSSRegion                     string `json:"oss_region"`
	OSSEndpoint                   string `json:"oss_endpoint,omitempty"`
	OSSBucket                     string `json:"oss_bucket,omitempty"`
	OSSAccessKeyID                string `json:"oss_access_key_id,omitempty"`
	OSSAccessKeySecret            string `json:"oss_access_key_secret,omitempty"`
	OSSSTSRoleARN                 string `json:"oss_sts_role_arn,omitempty"`
	OSSSTSEndpoint                string `json:"oss_sts_endpoint,omitempty"`
	OSSCustomDomain               string `json:"oss_custom_domain,omitempty"`
	OSSPublicBaseURL              string `json:"oss_public_base_url,omitempty"`
	OSSAccelerateEndpoint         string `json:"oss_accelerate_endpoint,omitempty"`
	OSSAccelerateCustomDomain     string `json:"oss_accelerate_custom_domain,omitempty"`
	OSSAcceleratePublicBaseURL    string `json:"oss_accelerate_public_base_url,omitempty"`
	OSSAccelerateUserUpload       bool   `json:"oss_accelerate_user_upload"`
	OSSAccelerateUserDownload     bool   `json:"oss_accelerate_user_download"`
	OSSAccelerateUpstreamDownload bool   `json:"oss_accelerate_upstream_download"`
	OSSAccelerateServerFetch      bool   `json:"oss_accelerate_server_fetch"`
	OSSUploadPrefix               string `json:"oss_upload_prefix"`
	OSSArtifactPrefix             string `json:"oss_artifact_prefix"`
	OSSPresignExpirySeconds       int    `json:"oss_presign_expiry_seconds"`
	OSSMaxUploadBytes             int64  `json:"oss_max_upload_bytes"`
	OSSRequireSTS                 bool   `json:"oss_require_sts"`
}

// Clone 返回配置的深拷贝，防止调用方修改进程内缓存实例。
func (c *AsyncMediaConfig) Clone() *AsyncMediaConfig {
	if c == nil {
		return nil
	}
	cp := *c
	return &cp
}

// EffectiveMaxUploadBytes 返回受 50MB 硬上限约束的单文件上传体积上限。
func (c *AsyncMediaConfig) EffectiveMaxUploadBytes() int64 {
	if c == nil || c.OSSMaxUploadBytes <= 0 || c.OSSMaxUploadBytes > AsyncMediaMaxUploadBytes {
		return AsyncMediaMaxUploadBytes
	}
	return c.OSSMaxUploadBytes
}

// EffectivePresignExpirySeconds 返回规范化后的直传预签名有效期（60~1800 秒）。
func (c *AsyncMediaConfig) EffectivePresignExpirySeconds() int {
	if c == nil || c.OSSPresignExpirySeconds <= 0 {
		return DefaultAsyncMediaPresignExpirySeconds
	}
	if c.OSSPresignExpirySeconds < MinAsyncMediaPresignExpirySeconds {
		return MinAsyncMediaPresignExpirySeconds
	}
	if c.OSSPresignExpirySeconds > MaxAsyncMediaPresignExpirySeconds {
		return MaxAsyncMediaPresignExpirySeconds
	}
	return c.OSSPresignExpirySeconds
}

// EffectiveSTSEndpoint 返回阿里云 STS 端点地址。
func (c *AsyncMediaConfig) EffectiveSTSEndpoint() string {
	if c != nil && strings.TrimSpace(c.OSSSTSEndpoint) != "" {
		return strings.TrimRight(strings.TrimSpace(c.OSSSTSEndpoint), "/")
	}
	if c != nil && strings.TrimSpace(c.OSSRegion) != "" {
		return "https://sts." + normalizeOSSRegion(c.OSSRegion) + ".aliyuncs.com"
	}
	return "https://sts.aliyuncs.com"
}

// IsOSSConfigured 报告 OSS 必要基础凭证与目标信息是否齐全。
func (c *AsyncMediaConfig) IsOSSConfigured() bool {
	if c == nil {
		return false
	}
	return strings.TrimSpace(c.OSSRegion) != "" &&
		strings.TrimSpace(c.OSSEndpoint) != "" &&
		strings.TrimSpace(c.OSSBucket) != "" &&
		strings.TrimSpace(c.OSSAccessKeyID) != "" &&
		strings.TrimSpace(c.OSSAccessKeySecret) != ""
}

// OSSActive 报告阿里云 OSS 是否已启用且配置完整。
func (c *AsyncMediaConfig) OSSActive() bool {
	return c != nil && c.OSSEnabled && c.IsOSSConfigured()
}

// HasAnyOSSAccelerateEnabled 报告是否开启了任意一项阿里云 OSS 传输加速开关。
func (c *AsyncMediaConfig) HasAnyOSSAccelerateEnabled() bool {
	if c == nil {
		return false
	}
	return c.OSSAccelerateUserUpload ||
		c.OSSAccelerateUserDownload ||
		c.OSSAccelerateUpstreamDownload ||
		c.OSSAccelerateServerFetch
}

// AsyncMediaSettingsDTO 是管理端 GET 返回的配置视图。
// 严禁包含任何明文 AccessKeyId / AccessKeySecret / STS RoleARN；
// 仅面向管理员返回明文 oss_endpoint、oss_accelerate_endpoint 与 oss_bucket 以便核对和编辑，同时保留脱敏与配置态字段兼容。
type AsyncMediaSettingsDTO struct {
	GlobalArtifactDeliveryMode      string `json:"global_artifact_delivery_mode"`
	OSSEnabled                      bool   `json:"oss_enabled"`
	OSSDirectUploadEnabled          bool   `json:"oss_direct_upload_enabled"`
	OSSRegion                       string `json:"oss_region"`
	OSSEndpoint                     string `json:"oss_endpoint"`
	OSSEndpointMasked               string `json:"oss_endpoint_masked"`
	OSSEndpointConfigured           bool   `json:"oss_endpoint_configured"`
	OSSBucket                       string `json:"oss_bucket"`
	OSSBucketMasked                 string `json:"oss_bucket_masked"`
	OSSBucketConfigured             bool   `json:"oss_bucket_configured"`
	OSSAccessKeyIDConfigured        bool   `json:"oss_access_key_id_configured"`
	OSSAccessKeySecretConfigured    bool   `json:"oss_access_key_secret_configured"`
	OSSSTSRoleARNConfigured         bool   `json:"oss_sts_role_arn_configured"`
	OSSSTSEndpoint                  string `json:"oss_sts_endpoint"`
	OSSCustomDomain                 string `json:"oss_custom_domain"`
	OSSPublicBaseURL                string `json:"oss_public_base_url"`
	OSSAccelerateEndpoint           string `json:"oss_accelerate_endpoint"`
	OSSAccelerateEndpointMasked     string `json:"oss_accelerate_endpoint_masked"`
	OSSAccelerateEndpointConfigured bool   `json:"oss_accelerate_endpoint_configured"`
	OSSAccelerateCustomDomain       string `json:"oss_accelerate_custom_domain"`
	OSSAcceleratePublicBaseURL      string `json:"oss_accelerate_public_base_url"`
	OSSAccelerateUserUpload         bool   `json:"oss_accelerate_user_upload"`
	OSSAccelerateUserDownload       bool   `json:"oss_accelerate_user_download"`
	OSSAccelerateUpstreamDownload   bool   `json:"oss_accelerate_upstream_download"`
	OSSAccelerateServerFetch        bool   `json:"oss_accelerate_server_fetch"`
	OSSUploadPrefix                 string `json:"oss_upload_prefix"`
	OSSArtifactPrefix               string `json:"oss_artifact_prefix"`
	OSSPresignExpirySeconds         int    `json:"oss_presign_expiry_seconds"`
	OSSMaxUploadBytes               int64  `json:"oss_max_upload_bytes"`
	OSSRequireSTS                   bool   `json:"oss_require_sts"`
	EncryptionKeyConfigured         bool   `json:"encryption_key_configured"`
}

// UpdateAsyncMediaSettingsInput 是管理端 PUT 更新配置时的入参。
// 敏感字段传入空字符串表示保留已存储密文；clear_oss_sts_role_arn=true 时清除已配置的 STS RoleARN；
// oss_accelerate_endpoint 为 nil 时保留原值，显式传空串或 clear_oss_accelerate_endpoint=true 时清空回落默认全球加速端点。
type UpdateAsyncMediaSettingsInput struct {
	GlobalArtifactDeliveryMode    string  `json:"global_artifact_delivery_mode"`
	OSSEnabled                    bool    `json:"oss_enabled"`
	OSSDirectUploadEnabled        bool    `json:"oss_direct_upload_enabled"`
	OSSRegion                     string  `json:"oss_region"`
	OSSEndpoint                   string  `json:"oss_endpoint"`
	OSSBucket                     string  `json:"oss_bucket"`
	OSSAccessKeyID                string  `json:"oss_access_key_id"`
	OSSAccessKeySecret            string  `json:"oss_access_key_secret"`
	OSSSTSRoleARN                 string  `json:"oss_sts_role_arn"`
	ClearOSSSTSRoleARN            bool    `json:"clear_oss_sts_role_arn"`
	OSSSTSEndpoint                string  `json:"oss_sts_endpoint"`
	OSSCustomDomain               string  `json:"oss_custom_domain"`
	OSSPublicBaseURL              string  `json:"oss_public_base_url"`
	OSSAccelerateEndpoint         *string `json:"oss_accelerate_endpoint,omitempty"`
	ClearOSSAccelerateEndpoint    *bool   `json:"clear_oss_accelerate_endpoint,omitempty"`
	OSSAccelerateCustomDomain     *string `json:"oss_accelerate_custom_domain,omitempty"`
	OSSAcceleratePublicBaseURL    *string `json:"oss_accelerate_public_base_url,omitempty"`
	OSSAccelerateUserUpload       *bool   `json:"oss_accelerate_user_upload,omitempty"`
	OSSAccelerateUserDownload     *bool   `json:"oss_accelerate_user_download,omitempty"`
	OSSAccelerateUpstreamDownload *bool   `json:"oss_accelerate_upstream_download,omitempty"`
	OSSAccelerateServerFetch      *bool   `json:"oss_accelerate_server_fetch,omitempty"`
	OSSUploadPrefix               string  `json:"oss_upload_prefix"`
	OSSArtifactPrefix             string  `json:"oss_artifact_prefix"`
	OSSPresignExpirySeconds       int     `json:"oss_presign_expiry_seconds"`
	OSSMaxUploadBytes             int64   `json:"oss_max_upload_bytes"`
	OSSRequireSTS                 bool    `json:"oss_require_sts"`
}

// AsyncMediaSettingsService 读写全局异步产物交付策略与阿里云 OSS 加密配置。
// 进程内缓存解密后的配置，保存更新后立即失效，无需重启生效。
type AsyncMediaSettingsService struct {
	settingRepo             SettingRepository
	encryptor               SecretEncryptor
	encryptionKeyConfigured bool

	mu     sync.RWMutex
	loaded bool
	cached *AsyncMediaConfig
}

// NewAsyncMediaSettingsService 构造全局异步媒体配置服务。
func NewAsyncMediaSettingsService(
	settingRepo SettingRepository,
	encryptor SecretEncryptor,
	cfg *config.Config,
) *AsyncMediaSettingsService {
	keyConfigured := cfg != nil && cfg.Totp.EncryptionKeyConfigured
	return &AsyncMediaSettingsService{
		settingRepo:             settingRepo,
		encryptor:               encryptor,
		encryptionKeyConfigured: keyConfigured,
	}
}

// EncryptionKeyConfigured 报告是否配置了持久化的静态加密密钥。
func (s *AsyncMediaSettingsService) EncryptionKeyConfigured() bool {
	return s != nil && s.encryptionKeyConfigured && s.encryptor != nil
}

// Invalidate 清空进程内缓存，使后续请求重新从数据库读取最新配置。
func (s *AsyncMediaSettingsService) Invalidate() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.loaded = false
	s.cached = nil
	s.mu.Unlock()
}

// GetSettings 返回管理端脱敏后的配置视图。
func (s *AsyncMediaSettingsService) GetSettings(ctx context.Context) (*AsyncMediaSettingsDTO, error) {
	cfg, err := s.GetEffectiveConfig(ctx)
	if err != nil {
		return nil, err
	}
	return s.toDTO(cfg), nil
}

// GetGlobalArtifactDeliveryMode 返回全局产物交付策略（未配置时默认 passthrough）。
func (s *AsyncMediaSettingsService) GetGlobalArtifactDeliveryMode(ctx context.Context) string {
	cfg, err := s.GetEffectiveConfig(ctx)
	if err != nil || cfg == nil || cfg.GlobalArtifactDeliveryMode == "" {
		return AsyncArtifactDeliveryModePassthrough
	}
	return cfg.GlobalArtifactDeliveryMode
}

// GetEffectiveConfig 返回解密后的完整服务端配置（带进程内缓存，仅限服务端内部使用）。
func (s *AsyncMediaSettingsService) GetEffectiveConfig(ctx context.Context) (*AsyncMediaConfig, error) {
	if s == nil {
		return defaultAsyncMediaConfig(), nil
	}

	s.mu.RLock()
	if s.loaded && s.cached != nil {
		out := s.cached.Clone()
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loaded && s.cached != nil {
		return s.cached.Clone(), nil
	}

	raw, err := s.loadRaw(ctx)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		def := defaultAsyncMediaConfig()
		s.cached = def
		s.loaded = true
		return def.Clone(), nil
	}

	decrypted, err := s.decryptStoredConfig(raw)
	if err != nil {
		return nil, err
	}
	applyAsyncMediaConfigDefaults(decrypted)
	s.cached = decrypted
	s.loaded = true
	return decrypted.Clone(), nil
}

// ResolveEffectiveConfigWithDraft 将可选的草稿覆盖合并到已保存的解密配置上，供连通性测试使用。
func (s *AsyncMediaSettingsService) ResolveEffectiveConfigWithDraft(
	ctx context.Context,
	draft *UpdateAsyncMediaSettingsInput,
) (*AsyncMediaConfig, error) {
	existing, err := s.GetEffectiveConfig(ctx)
	if err != nil {
		return nil, err
	}
	if draft == nil {
		return existing, nil
	}
	merged, err := mergeAsyncMediaDraft(existing, draft)
	if err != nil {
		return nil, err
	}
	return merged, nil
}

// Update 校验、加密并持久化异步媒体与阿里云 OSS 配置，随后失效进程内缓存。
func (s *AsyncMediaSettingsService) Update(
	ctx context.Context,
	input UpdateAsyncMediaSettingsInput,
) (*AsyncMediaSettingsDTO, error) {
	if s == nil || s.settingRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_SETTINGS_UNAVAILABLE", "setting repository is not configured")
	}

	existingRaw, err := s.loadRaw(ctx)
	if err != nil {
		return nil, err
	}
	var existingDecrypted *AsyncMediaConfig
	if existingRaw != nil {
		existingDecrypted, err = s.decryptStoredConfig(existingRaw)
		if err != nil {
			return nil, err
		}
	} else {
		existingDecrypted = defaultAsyncMediaConfig()
	}

	plain, err := mergeAsyncMediaDraft(existingDecrypted, &input)
	if err != nil {
		return nil, err
	}
	if err := validateAsyncMediaConfig(plain); err != nil {
		return nil, err
	}

	toStore := *plain
	// 6 个加密落库字段分别处理：若本次未提交新明文且已有密文则保留原密文；若与已存明文一致且已有密文则复用原密文；
	// 若提交新明文则强校验静态加密密钥。
	encryptField := func(incomingPlain, existingPlain, existingCipher string, clear bool) (string, error) {
		if clear {
			return "", nil
		}
		trimmed := strings.TrimSpace(incomingPlain)
		if trimmed == "" {
			return existingCipher, nil
		}
		if existingCipher != "" && trimmed == strings.TrimSpace(existingPlain) {
			return existingCipher, nil
		}
		if !s.EncryptionKeyConfigured() {
			return "", ErrSecretEncryptionKeyNotConfigured
		}
		cipherText, encErr := s.encryptor.Encrypt(trimmed)
		if encErr != nil {
			return "", fmt.Errorf("encrypt async media secret: %w", encErr)
		}
		return cipherText, nil
	}

	var prevEndpoint, prevAccelerateEndpoint, prevBucket, prevAK, prevSK, prevRoleARN string
	if existingRaw != nil {
		prevEndpoint = existingRaw.OSSEndpoint
		prevAccelerateEndpoint = existingRaw.OSSAccelerateEndpoint
		prevBucket = existingRaw.OSSBucket
		prevAK = existingRaw.OSSAccessKeyID
		prevSK = existingRaw.OSSAccessKeySecret
		prevRoleARN = existingRaw.OSSSTSRoleARN
	}

	var incomingAccelEndpoint string
	clearAccelEndpoint := input.ClearOSSAccelerateEndpoint != nil && *input.ClearOSSAccelerateEndpoint
	if !clearAccelEndpoint && input.OSSAccelerateEndpoint != nil {
		incomingAccelEndpoint = normalizeOptionalURL(*input.OSSAccelerateEndpoint)
		if incomingAccelEndpoint == "" {
			clearAccelEndpoint = true
		}
	}

	if toStore.OSSEndpoint, err = encryptField(normalizeOptionalURL(input.OSSEndpoint), existingDecrypted.OSSEndpoint, prevEndpoint, false); err != nil {
		return nil, err
	}
	if toStore.OSSAccelerateEndpoint, err = encryptField(incomingAccelEndpoint, existingDecrypted.OSSAccelerateEndpoint, prevAccelerateEndpoint, clearAccelEndpoint); err != nil {
		return nil, err
	}
	if toStore.OSSBucket, err = encryptField(strings.ToLower(strings.TrimSpace(input.OSSBucket)), existingDecrypted.OSSBucket, prevBucket, false); err != nil {
		return nil, err
	}
	if toStore.OSSAccessKeyID, err = encryptField(input.OSSAccessKeyID, existingDecrypted.OSSAccessKeyID, prevAK, false); err != nil {
		return nil, err
	}
	if toStore.OSSAccessKeySecret, err = encryptField(input.OSSAccessKeySecret, existingDecrypted.OSSAccessKeySecret, prevSK, false); err != nil {
		return nil, err
	}
	if toStore.OSSSTSRoleARN, err = encryptField(input.OSSSTSRoleARN, existingDecrypted.OSSSTSRoleARN, prevRoleARN, input.ClearOSSSTSRoleARN); err != nil {
		return nil, err
	}

	encoded, err := json.Marshal(toStore)
	if err != nil {
		return nil, fmt.Errorf("marshal async media config: %w", err)
	}
	if err := s.settingRepo.Set(ctx, SettingKeyAsyncMediaConfig, string(encoded)); err != nil {
		return nil, fmt.Errorf("save async media config: %w", err)
	}

	s.Invalidate()
	return s.toDTO(plain), nil
}

func (s *AsyncMediaSettingsService) loadRaw(ctx context.Context) (*AsyncMediaConfig, error) {
	if s == nil || s.settingRepo == nil {
		return nil, nil //nolint:nilnil // no repository means default config
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyAsyncMediaConfig)
	if err != nil {
		if err == ErrSettingNotFound {
			return nil, nil //nolint:nilnil // unset setting falls back to defaults
		}
		return nil, fmt.Errorf("load async media config: %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return nil, nil //nolint:nilnil // empty setting falls back to defaults
	}
	var stored AsyncMediaConfig
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil, fmt.Errorf("parse async media config: %w", err)
	}
	return &stored, nil
}

func (s *AsyncMediaSettingsService) decryptStoredConfig(stored *AsyncMediaConfig) (*AsyncMediaConfig, error) {
	if stored == nil {
		return defaultAsyncMediaConfig(), nil
	}
	out := *stored
	decryptField := func(name, cipherText string) (string, error) {
		if strings.TrimSpace(cipherText) == "" {
			return "", nil
		}
		if s.encryptor == nil {
			return "", infraerrors.InternalServer("ASYNC_MEDIA_DECRYPT_FAILED", fmt.Sprintf("encryptor is unavailable for %s", name))
		}
		plain, err := s.encryptor.Decrypt(cipherText)
		if err != nil {
			return "", infraerrors.InternalServer("ASYNC_MEDIA_DECRYPT_FAILED", fmt.Sprintf("failed to decrypt %s", name)).WithCause(err)
		}
		return strings.TrimSpace(plain), nil
	}

	var err error
	if out.OSSEndpoint, err = decryptField("oss_endpoint", stored.OSSEndpoint); err != nil {
		return nil, err
	}
	if out.OSSAccelerateEndpoint, err = decryptField("oss_accelerate_endpoint", stored.OSSAccelerateEndpoint); err != nil {
		return nil, err
	}
	if out.OSSBucket, err = decryptField("oss_bucket", stored.OSSBucket); err != nil {
		return nil, err
	}
	if out.OSSAccessKeyID, err = decryptField("oss_access_key_id", stored.OSSAccessKeyID); err != nil {
		return nil, err
	}
	if out.OSSAccessKeySecret, err = decryptField("oss_access_key_secret", stored.OSSAccessKeySecret); err != nil {
		return nil, err
	}
	if out.OSSSTSRoleARN, err = decryptField("oss_sts_role_arn", stored.OSSSTSRoleARN); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *AsyncMediaSettingsService) toDTO(cfg *AsyncMediaConfig) *AsyncMediaSettingsDTO {
	if cfg == nil {
		cfg = defaultAsyncMediaConfig()
	}
	return &AsyncMediaSettingsDTO{
		GlobalArtifactDeliveryMode:      cfg.GlobalArtifactDeliveryMode,
		OSSEnabled:                      cfg.OSSEnabled,
		OSSDirectUploadEnabled:          cfg.OSSDirectUploadEnabled,
		OSSRegion:                       cfg.OSSRegion,
		OSSEndpoint:                     cfg.OSSEndpoint,
		OSSEndpointMasked:               maskOSSEndpoint(cfg.OSSEndpoint),
		OSSEndpointConfigured:           strings.TrimSpace(cfg.OSSEndpoint) != "",
		OSSBucket:                       cfg.OSSBucket,
		OSSBucketMasked:                 maskOSSBucket(cfg.OSSBucket),
		OSSBucketConfigured:             strings.TrimSpace(cfg.OSSBucket) != "",
		OSSAccessKeyIDConfigured:        strings.TrimSpace(cfg.OSSAccessKeyID) != "",
		OSSAccessKeySecretConfigured:    strings.TrimSpace(cfg.OSSAccessKeySecret) != "",
		OSSSTSRoleARNConfigured:         strings.TrimSpace(cfg.OSSSTSRoleARN) != "",
		OSSSTSEndpoint:                  cfg.OSSSTSEndpoint,
		OSSCustomDomain:                 cfg.OSSCustomDomain,
		OSSPublicBaseURL:                cfg.OSSPublicBaseURL,
		OSSAccelerateEndpoint:           cfg.OSSAccelerateEndpoint,
		OSSAccelerateEndpointMasked:     maskOSSEndpoint(cfg.OSSAccelerateEndpoint),
		OSSAccelerateEndpointConfigured: strings.TrimSpace(cfg.OSSAccelerateEndpoint) != "",
		OSSAccelerateCustomDomain:       cfg.OSSAccelerateCustomDomain,
		OSSAcceleratePublicBaseURL:      cfg.OSSAcceleratePublicBaseURL,
		OSSAccelerateUserUpload:         cfg.OSSAccelerateUserUpload,
		OSSAccelerateUserDownload:       cfg.OSSAccelerateUserDownload,
		OSSAccelerateUpstreamDownload:   cfg.OSSAccelerateUpstreamDownload,
		OSSAccelerateServerFetch:        cfg.OSSAccelerateServerFetch,
		OSSUploadPrefix:                 cfg.OSSUploadPrefix,
		OSSArtifactPrefix:               cfg.OSSArtifactPrefix,
		OSSPresignExpirySeconds:         cfg.EffectivePresignExpirySeconds(),
		OSSMaxUploadBytes:               cfg.EffectiveMaxUploadBytes(),
		OSSRequireSTS:                   cfg.OSSRequireSTS,
		EncryptionKeyConfigured:         s.EncryptionKeyConfigured(),
	}
}

func defaultAsyncMediaConfig() *AsyncMediaConfig {
	return &AsyncMediaConfig{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSDirectUploadEnabled:     false,
		OSSUploadPrefix:            DefaultAsyncMediaUploadPrefix,
		OSSArtifactPrefix:          DefaultAsyncMediaArtifactPrefix,
		OSSPresignExpirySeconds:    DefaultAsyncMediaPresignExpirySeconds,
		OSSMaxUploadBytes:          AsyncMediaMaxUploadBytes,
	}
}

func applyAsyncMediaConfigDefaults(cfg *AsyncMediaConfig) {
	if cfg == nil {
		return
	}
	if strings.TrimSpace(cfg.GlobalArtifactDeliveryMode) == "" {
		cfg.GlobalArtifactDeliveryMode = AsyncArtifactDeliveryModePassthrough
	}
	if strings.TrimSpace(cfg.OSSUploadPrefix) == "" {
		cfg.OSSUploadPrefix = DefaultAsyncMediaUploadPrefix
	}
	if strings.TrimSpace(cfg.OSSArtifactPrefix) == "" {
		cfg.OSSArtifactPrefix = DefaultAsyncMediaArtifactPrefix
	}
	if cfg.OSSPresignExpirySeconds <= 0 {
		cfg.OSSPresignExpirySeconds = DefaultAsyncMediaPresignExpirySeconds
	}
	if cfg.OSSMaxUploadBytes <= 0 {
		cfg.OSSMaxUploadBytes = AsyncMediaMaxUploadBytes
	}
	if cfg.OSSMaxUploadBytes > AsyncMediaMaxUploadBytes {
		cfg.OSSMaxUploadBytes = AsyncMediaMaxUploadBytes
	}
}

func mergeAsyncMediaDraft(existing *AsyncMediaConfig, input *UpdateAsyncMediaSettingsInput) (*AsyncMediaConfig, error) {
	if existing == nil {
		existing = defaultAsyncMediaConfig()
	}
	if input == nil {
		return existing.Clone(), nil
	}

	mode := strings.ToLower(strings.TrimSpace(input.GlobalArtifactDeliveryMode))
	if mode == "" {
		mode = AsyncArtifactDeliveryModePassthrough
	}

	maxUploadBytes := input.OSSMaxUploadBytes
	if maxUploadBytes == 0 {
		maxUploadBytes = AsyncMediaMaxUploadBytes
	}
	if maxUploadBytes < 0 {
		return nil, ErrAsyncMediaInvalidConfig.WithCause(fmt.Errorf("oss_max_upload_bytes must be positive"))
	}
	if maxUploadBytes > AsyncMediaMaxUploadBytes {
		return nil, infraerrors.BadRequest(
			"ASYNC_MEDIA_UPLOAD_TOO_LARGE",
			fmt.Sprintf("oss_max_upload_bytes cannot exceed %d bytes (50MB)", AsyncMediaMaxUploadBytes),
		)
	}

	expiry := input.OSSPresignExpirySeconds
	if expiry == 0 {
		expiry = DefaultAsyncMediaPresignExpirySeconds
	}
	if expiry < MinAsyncMediaPresignExpirySeconds || expiry > MaxAsyncMediaPresignExpirySeconds {
		return nil, infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_CONFIG",
			fmt.Sprintf("oss_presign_expiry_seconds must be between %d and %d", MinAsyncMediaPresignExpirySeconds, MaxAsyncMediaPresignExpirySeconds),
		)
	}

	uploadPrefix, err := normalizeOSSKeyPrefix(input.OSSUploadPrefix, DefaultAsyncMediaUploadPrefix)
	if err != nil {
		return nil, infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_upload_prefix: "+err.Error())
	}
	artifactPrefix, err := normalizeOSSKeyPrefix(input.OSSArtifactPrefix, DefaultAsyncMediaArtifactPrefix)
	if err != nil {
		return nil, infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_artifact_prefix: "+err.Error())
	}

	out := &AsyncMediaConfig{
		GlobalArtifactDeliveryMode:    mode,
		OSSEnabled:                    input.OSSEnabled,
		OSSDirectUploadEnabled:        input.OSSDirectUploadEnabled,
		OSSRegion:                     normalizeOSSRegion(input.OSSRegion),
		OSSEndpoint:                   existing.OSSEndpoint,
		OSSBucket:                     existing.OSSBucket,
		OSSAccessKeyID:                existing.OSSAccessKeyID,
		OSSAccessKeySecret:            existing.OSSAccessKeySecret,
		OSSSTSRoleARN:                 existing.OSSSTSRoleARN,
		OSSSTSEndpoint:                normalizeOptionalURL(input.OSSSTSEndpoint),
		OSSCustomDomain:               normalizeOptionalURL(input.OSSCustomDomain),
		OSSPublicBaseURL:              normalizeOptionalURL(input.OSSPublicBaseURL),
		OSSAccelerateEndpoint:         existing.OSSAccelerateEndpoint,
		OSSAccelerateCustomDomain:     existing.OSSAccelerateCustomDomain,
		OSSAcceleratePublicBaseURL:    existing.OSSAcceleratePublicBaseURL,
		OSSAccelerateUserUpload:       existing.OSSAccelerateUserUpload,
		OSSAccelerateUserDownload:     existing.OSSAccelerateUserDownload,
		OSSAccelerateUpstreamDownload: existing.OSSAccelerateUpstreamDownload,
		OSSAccelerateServerFetch:      existing.OSSAccelerateServerFetch,
		OSSUploadPrefix:               uploadPrefix,
		OSSArtifactPrefix:             artifactPrefix,
		OSSPresignExpirySeconds:       expiry,
		OSSMaxUploadBytes:             maxUploadBytes,
		OSSRequireSTS:                 input.OSSRequireSTS,
	}

	if v := normalizeOptionalURL(input.OSSEndpoint); v != "" {
		out.OSSEndpoint = v
	}
	if v := strings.ToLower(strings.TrimSpace(input.OSSBucket)); v != "" {
		out.OSSBucket = v
	}
	if v := strings.TrimSpace(input.OSSAccessKeyID); v != "" {
		out.OSSAccessKeyID = v
	}
	if v := strings.TrimSpace(input.OSSAccessKeySecret); v != "" {
		out.OSSAccessKeySecret = v
	}
	if input.ClearOSSSTSRoleARN {
		out.OSSSTSRoleARN = ""
	} else if v := strings.TrimSpace(input.OSSSTSRoleARN); v != "" {
		out.OSSSTSRoleARN = v
	}

	if input.ClearOSSAccelerateEndpoint != nil && *input.ClearOSSAccelerateEndpoint {
		out.OSSAccelerateEndpoint = ""
	} else if input.OSSAccelerateEndpoint != nil {
		out.OSSAccelerateEndpoint = normalizeOptionalURL(*input.OSSAccelerateEndpoint)
	}
	if input.OSSAccelerateCustomDomain != nil {
		out.OSSAccelerateCustomDomain = normalizeOptionalURL(*input.OSSAccelerateCustomDomain)
	}
	if input.OSSAcceleratePublicBaseURL != nil {
		out.OSSAcceleratePublicBaseURL = normalizeOptionalURL(*input.OSSAcceleratePublicBaseURL)
	}
	if input.OSSAccelerateUserUpload != nil {
		out.OSSAccelerateUserUpload = *input.OSSAccelerateUserUpload
	}
	if input.OSSAccelerateUserDownload != nil {
		out.OSSAccelerateUserDownload = *input.OSSAccelerateUserDownload
	}
	if input.OSSAccelerateUpstreamDownload != nil {
		out.OSSAccelerateUpstreamDownload = *input.OSSAccelerateUpstreamDownload
	}
	if input.OSSAccelerateServerFetch != nil {
		out.OSSAccelerateServerFetch = *input.OSSAccelerateServerFetch
	}

	return out, nil
}

func validateAsyncMediaConfig(cfg *AsyncMediaConfig) error {
	if cfg == nil {
		return ErrAsyncMediaInvalidConfig
	}
	switch cfg.GlobalArtifactDeliveryMode {
	case AsyncArtifactDeliveryModePassthrough, AsyncArtifactDeliveryModeOSSMirror, AsyncArtifactDeliveryModeProxy:
	default:
		return infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_CONFIG",
			"global_artifact_delivery_mode must be one of passthrough, oss_mirror, proxy",
		)
	}

	if cfg.OSSMaxUploadBytes <= 0 || cfg.OSSMaxUploadBytes > AsyncMediaMaxUploadBytes {
		return infraerrors.BadRequest(
			"ASYNC_MEDIA_UPLOAD_TOO_LARGE",
			fmt.Sprintf("oss_max_upload_bytes must be between 1 and %d bytes (50MB)", AsyncMediaMaxUploadBytes),
		)
	}
	if cfg.OSSPresignExpirySeconds < MinAsyncMediaPresignExpirySeconds || cfg.OSSPresignExpirySeconds > MaxAsyncMediaPresignExpirySeconds {
		return infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_CONFIG",
			fmt.Sprintf("oss_presign_expiry_seconds must be between %d and %d", MinAsyncMediaPresignExpirySeconds, MaxAsyncMediaPresignExpirySeconds),
		)
	}

	if cfg.OSSRegion != "" && !ossRegionPattern.MatchString(cfg.OSSRegion) {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_region format")
	}
	if cfg.OSSBucket != "" && !ossBucketNamePattern.MatchString(cfg.OSSBucket) {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_bucket format")
	}
	if cfg.OSSEndpoint != "" {
		if err := validateHTTPBaseURL(cfg.OSSEndpoint, false); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_endpoint: "+err.Error())
		}
	}
	if cfg.OSSSTSEndpoint != "" {
		if err := validateHTTPBaseURL(cfg.OSSSTSEndpoint, false); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_sts_endpoint: "+err.Error())
		}
	}
	if cfg.OSSCustomDomain != "" {
		if err := validateHTTPBaseURL(cfg.OSSCustomDomain, false); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_custom_domain: "+err.Error())
		}
	}
	if cfg.OSSPublicBaseURL != "" {
		if err := validateHTTPBaseURL(cfg.OSSPublicBaseURL, true); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_public_base_url: "+err.Error())
		}
	}
	if cfg.OSSAccelerateEndpoint != "" {
		if err := validateHTTPBaseURL(cfg.OSSAccelerateEndpoint, false); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_accelerate_endpoint: "+err.Error())
		}
	}
	if cfg.OSSAccelerateCustomDomain != "" {
		if err := validateHTTPBaseURL(cfg.OSSAccelerateCustomDomain, false); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_accelerate_custom_domain: "+err.Error())
		}
	}
	if cfg.OSSAcceleratePublicBaseURL != "" {
		if err := validateHTTPBaseURL(cfg.OSSAcceleratePublicBaseURL, true); err != nil {
			return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_accelerate_public_base_url: "+err.Error())
		}
	}
	if cfg.OSSSTSRoleARN != "" && !strings.HasPrefix(cfg.OSSSTSRoleARN, "acs:ram::") {
		return infraerrors.BadRequest("ASYNC_MEDIA_INVALID_CONFIG", "invalid oss_sts_role_arn: must start with acs:ram::")
	}

	if cfg.OSSEnabled && !cfg.IsOSSConfigured() {
		return infraerrors.BadRequest(
			"ASYNC_MEDIA_INVALID_CONFIG",
			"oss_region, oss_endpoint, oss_bucket, oss_access_key_id and oss_access_key_secret are required when oss_enabled is true",
		)
	}

	return nil
}

func normalizeOSSRegion(region string) string {
	r := strings.ToLower(strings.TrimSpace(region))
	r = strings.TrimPrefix(r, "oss-")
	return r
}

func normalizeOptionalURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	return strings.TrimRight(s, "/")
}

func validateHTTPBaseURL(raw string, allowPath bool) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("malformed URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return fmt.Errorf("scheme must be http or https")
	}
	host := strings.TrimSpace(parsed.Hostname())
	if strings.TrimSpace(parsed.Host) == "" || host == "" {
		return fmt.Errorf("host is required")
	}
	if isBlockedImageDownloadHost(host) {
		return fmt.Errorf("private, loopback, or metadata host is not allowed")
	}
	if parsed.User != nil {
		return fmt.Errorf("userinfo is not allowed in URL")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("query and fragment are not allowed")
	}
	if !allowPath && parsed.Path != "" && parsed.Path != "/" {
		return fmt.Errorf("path is not allowed")
	}
	return nil
}

func normalizeOSSKeyPrefix(raw, fallback string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return fallback, nil
	}
	p = strings.Trim(p, "/")
	if p == "" {
		return fallback, nil
	}
	if strings.Contains(p, "..") || strings.Contains(p, "\\") || strings.ContainsAny(p, "?#\r\n\t ") {
		return "", fmt.Errorf("contains disallowed characters")
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", fmt.Errorf("contains empty or dot segment")
		}
	}
	return p, nil
}

// maskOSSBucket 对 Bucket 名称脱敏，用于脱敏兼容字段展示。
func maskOSSBucket(bucket string) string {
	b := strings.TrimSpace(bucket)
	if b == "" {
		return ""
	}
	if len(b) <= 4 {
		return "****"
	}
	if len(b) <= 6 {
		return b[:1] + "****" + b[len(b)-1:]
	}
	return b[:2] + "****" + b[len(b)-2:]
}

// maskOSSEndpoint 对 OSS Endpoint 脱敏，隐藏完整主机名与地域/内网细节。
func maskOSSEndpoint(endpoint string) string {
	e := strings.TrimSpace(endpoint)
	if e == "" {
		return ""
	}
	parsed, err := url.Parse(e)
	if err != nil || parsed.Host == "" {
		return "****"
	}
	host := parsed.Hostname()
	scheme := parsed.Scheme
	if scheme == "" {
		scheme = "https"
	}
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return scheme + "://****"
	}
	tld := parts[len(parts)-1]
	first := parts[0]
	prefix := ""
	if len(first) >= 2 {
		prefix = first[:2]
	} else if len(first) == 1 {
		prefix = first[:1]
	}
	return fmt.Sprintf("%s://%s****.%s", scheme, prefix, tld)
}

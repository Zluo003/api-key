package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type asyncMediaTestSettingRepo struct {
	mu       sync.Mutex
	values   map[string]string
	getCount int
}

func newAsyncMediaTestSettingRepo() *asyncMediaTestSettingRepo {
	return &asyncMediaTestSettingRepo{values: map[string]string{}}
}

func (r *asyncMediaTestSettingRepo) Get(context.Context, string) (*Setting, error) { return nil, nil }

func (r *asyncMediaTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.getCount++
	v, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (r *asyncMediaTestSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}

func (r *asyncMediaTestSettingRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (r *asyncMediaTestSettingRepo) SetMultiple(context.Context, map[string]string) error { return nil }
func (r *asyncMediaTestSettingRepo) GetAll(context.Context) (map[string]string, error) {
	return map[string]string{}, nil
}
func (r *asyncMediaTestSettingRepo) Delete(context.Context, string) error { return nil }

func (r *asyncMediaTestSettingRepo) rawValue(key string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.values[key]
}

func (r *asyncMediaTestSettingRepo) reads() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.getCount
}

type asyncMediaTestEncryptor struct{}

func (asyncMediaTestEncryptor) Encrypt(plaintext string) (string, error) {
	return "cipher::" + plaintext, nil
}

func (asyncMediaTestEncryptor) Decrypt(ciphertext string) (string, error) {
	plain, ok := strings.CutPrefix(ciphertext, "cipher::")
	if !ok {
		return "", errors.New("invalid ciphertext")
	}
	return plain, nil
}

func newAsyncMediaSettingsFixture(keyConfigured bool) (*AsyncMediaSettingsService, *asyncMediaTestSettingRepo) {
	repo := newAsyncMediaTestSettingRepo()
	cfg := &config.Config{
		Totp: config.TotpConfig{EncryptionKeyConfigured: keyConfigured},
	}
	return NewAsyncMediaSettingsService(repo, asyncMediaTestEncryptor{}, cfg), repo
}

func TestAsyncMediaSettings_DefaultsAndEncryptionGuard(t *testing.T) {
	ctx := t.Context()

	// 未配置静态加密密钥时：默认读取正常，但提交敏感字段必须被拒绝。
	svcNoKey, _ := newAsyncMediaSettingsFixture(false)
	dto, err := svcNoKey.GetSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryModePassthrough, dto.GlobalArtifactDeliveryMode)
	require.False(t, dto.OSSEnabled)
	require.False(t, dto.OSSDirectUploadEnabled)
	require.Equal(t, DefaultAsyncMediaUploadPrefix, dto.OSSUploadPrefix)
	require.Equal(t, DefaultAsyncMediaArtifactPrefix, dto.OSSArtifactPrefix)
	require.Equal(t, DefaultAsyncMediaPresignExpirySeconds, dto.OSSPresignExpirySeconds)
	require.Equal(t, AsyncMediaMaxUploadBytes, dto.OSSMaxUploadBytes)
	require.False(t, dto.EncryptionKeyConfigured)

	// 无敏感字段时允许更新非敏感策略。
	updated, err := svcNoKey.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeProxy,
		OSSMaxUploadBytes:          20 * 1024 * 1024,
	})
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryModeProxy, updated.GlobalArtifactDeliveryMode)
	require.Equal(t, int64(20*1024*1024), updated.OSSMaxUploadBytes)

	// 写入敏感 OSS 凭证必须拒绝并返回 ErrSecretEncryptionKeyNotConfigured。
	_, err = svcNoKey.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:                  "my-secret-bucket",
		OSSAccessKeyID:             "LTAI5tSecretAKID1234",
		OSSAccessKeySecret:         "SuperSecretKeyValue9999",
	})
	require.ErrorIs(t, err, ErrSecretEncryptionKeyNotConfigured)

	// 写入加密存储的 oss_accelerate_endpoint 在未配置静态加密密钥时同样必须被拒绝。
	accelEp := "https://oss-accelerate-overseas.aliyuncs.com"
	_, err = svcNoKey.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSAccelerateEndpoint:      &accelEp,
	})
	require.ErrorIs(t, err, ErrSecretEncryptionKeyNotConfigured)
}

func TestAsyncMediaSettings_EncryptPersistMaskAndCacheInvalidation(t *testing.T) {
	ctx := t.Context()
	svc, repo := newAsyncMediaSettingsFixture(true)

	const (
		rawEndpoint = "https://oss-cn-hangzhou.aliyuncs.com"
		rawBucket   = "prod-media-secret-bucket"
		rawAK       = "LTAI5tMasterAccessKey1234"
		rawSK       = "MasterSecretKeyValue567890"
		rawRoleARN  = "acs:ram::1234567890123456:role/oss-direct-upload-role"
	)

	dto, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "oss-cn-hangzhou", // 验证自动剥离 oss- 前缀
		OSSEndpoint:                rawEndpoint,
		OSSBucket:                  rawBucket,
		OSSAccessKeyID:             rawAK,
		OSSAccessKeySecret:         rawSK,
		OSSSTSRoleARN:              rawRoleARN,
		OSSCustomDomain:            "https://media.example.com/",
		OSSUploadPrefix:            "/custom-inputs/",
		OSSArtifactPrefix:          "/custom-artifacts/",
		OSSPresignExpirySeconds:    900,
		OSSMaxUploadBytes:          AsyncMediaMaxUploadBytes,
		OSSRequireSTS:              true,
	})
	require.NoError(t, err)
	require.Equal(t, "cn-hangzhou", dto.OSSRegion)
	require.Equal(t, "https://media.example.com", dto.OSSCustomDomain)
	require.Equal(t, "custom-inputs", dto.OSSUploadPrefix)
	require.Equal(t, "custom-artifacts", dto.OSSArtifactPrefix)
	require.Equal(t, rawEndpoint, dto.OSSEndpoint)
	require.Equal(t, rawBucket, dto.OSSBucket)
	require.True(t, dto.OSSEndpointConfigured)
	require.True(t, dto.OSSBucketConfigured)
	require.True(t, dto.OSSAccessKeyIDConfigured)
	require.True(t, dto.OSSAccessKeySecretConfigured)
	require.True(t, dto.OSSSTSRoleARNConfigured)
	require.True(t, dto.EncryptionKeyConfigured)
	require.NotEmpty(t, dto.OSSEndpointMasked)
	require.NotEmpty(t, dto.OSSBucketMasked)

	// 1. 验证管理端 DTO 序列化后严禁泄露任何明文密钥/RoleARN（仅管理员可见明文 oss_endpoint / oss_accelerate_endpoint / oss_bucket）。
	dtoBytes, err := json.Marshal(dto)
	require.NoError(t, err)
	dtoJSON := string(dtoBytes)
	require.Contains(t, dtoJSON, `"oss_endpoint":"`+rawEndpoint+`"`)
	require.Contains(t, dtoJSON, `"oss_bucket":"`+rawBucket+`"`)
	for _, secret := range []string{rawAK, rawSK, rawRoleARN} {
		require.NotContains(t, dtoJSON, secret, "DTO JSON must not leak %q", secret)
	}

	// 2. 验证落库 JSON 中 5 个敏感字段均已加密存储。
	storedRaw := repo.rawValue(SettingKeyAsyncMediaConfig)
	require.NotEmpty(t, storedRaw)
	var stored AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(storedRaw), &stored))
	require.Equal(t, "cipher::"+rawEndpoint, stored.OSSEndpoint)
	require.Equal(t, "cipher::"+rawBucket, stored.OSSBucket)
	require.Equal(t, "cipher::"+rawAK, stored.OSSAccessKeyID)
	require.Equal(t, "cipher::"+rawSK, stored.OSSAccessKeySecret)
	require.Equal(t, "cipher::"+rawRoleARN, stored.OSSSTSRoleARN)

	// 3. 验证进程内缓存命中（连续读取不重复查 DB）。
	readsBefore := repo.reads()
	eff1, err := svc.GetEffectiveConfig(ctx)
	require.NoError(t, err)
	eff2, err := svc.GetEffectiveConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, readsBefore+1, repo.reads())
	require.Equal(t, rawEndpoint, eff1.OSSEndpoint)
	require.Equal(t, rawBucket, eff1.OSSBucket)
	require.Equal(t, rawAK, eff1.OSSAccessKeyID)
	require.Equal(t, rawSK, eff1.OSSAccessKeySecret)
	require.Equal(t, rawRoleARN, eff1.OSSSTSRoleARN)
	require.Equal(t, eff1.OSSBucket, eff2.OSSBucket)

	// 4. 验证二次局部更新（敏感字段留空）保留原有密文且立即失效缓存，clear_oss_sts_role_arn 生效。
	dto2, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSCustomDomain:            "https://media2.example.com",
		OSSMaxUploadBytes:          30 * 1024 * 1024,
		ClearOSSSTSRoleARN:         true,
	})
	require.NoError(t, err)
	require.Equal(t, rawBucket, dto2.OSSBucket)
	require.True(t, dto2.OSSEndpointConfigured)
	require.True(t, dto2.OSSBucketConfigured)
	require.True(t, dto2.OSSAccessKeyIDConfigured)
	require.True(t, dto2.OSSAccessKeySecretConfigured)
	require.False(t, dto2.OSSSTSRoleARNConfigured)

	// 缓存已失效，立即读到新配置，同时原有密文完整保留。
	eff3, err := svc.GetEffectiveConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryModePassthrough, eff3.GlobalArtifactDeliveryMode)
	require.Equal(t, "https://media2.example.com", eff3.OSSCustomDomain)
	require.Equal(t, int64(30*1024*1024), eff3.OSSMaxUploadBytes)
	require.Equal(t, rawBucket, eff3.OSSBucket)
	require.Equal(t, rawAK, eff3.OSSAccessKeyID)
	require.Equal(t, rawSK, eff3.OSSAccessKeySecret)
	require.Empty(t, eff3.OSSSTSRoleARN)

	storedRaw2 := repo.rawValue(SettingKeyAsyncMediaConfig)
	var stored2 AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(storedRaw2), &stored2))
	require.Equal(t, "cipher::"+rawBucket, stored2.OSSBucket)
	require.Equal(t, "cipher::"+rawSK, stored2.OSSAccessKeySecret)
	require.Empty(t, stored2.OSSSTSRoleARN)

	// 5. 验证管理员提交新的 oss_bucket（带大小写与前后空白）时归一化小写、加密落库并明文回显。
	dto3, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSBucket:                  "  Updated-Media-Bucket-02  ",
		OSSCustomDomain:            "https://media2.example.com",
	})
	require.NoError(t, err)
	require.Equal(t, "updated-media-bucket-02", dto3.OSSBucket)
	require.True(t, dto3.OSSBucketConfigured)
	require.NotEmpty(t, dto3.OSSBucketMasked)
	var stored3 AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(repo.rawValue(SettingKeyAsyncMediaConfig)), &stored3))
	require.Equal(t, "cipher::updated-media-bucket-02", stored3.OSSBucket)
}

func TestAsyncMediaSettings_RejectsOver50MBAndInvalidConfig(t *testing.T) {
	ctx := t.Context()
	svc, _ := newAsyncMediaSettingsFixture(true)

	// 超过 50MB（52428801 字节）必须被硬拦截。
	_, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSMaxUploadBytes:          AsyncMediaMaxUploadBytes + 1,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "50MB")

	// 负数大小上限拦截。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSMaxUploadBytes:          -1,
	})
	require.Error(t, err)

	// 非法交付模式拦截。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: "invalid_mode",
	})
	require.Error(t, err)

	// 非法预签名有效期（<60 或 >1800）拦截。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSPresignExpirySeconds: 30,
	})
	require.Error(t, err)
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSPresignExpirySeconds: 3600,
	})
	require.Error(t, err)

	// 非法前缀路径穿越拦截。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSUploadPrefix: "../escape",
	})
	require.Error(t, err)

	// 非法 RoleARN 格式拦截。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSSTSRoleARN: "arn:aws:iam::123456:role/wrong",
	})
	require.Error(t, err)

	// 启用 OSS 但凭证不全拦截。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSEnabled: true,
		OSSRegion:  "cn-hangzhou",
	})
	require.Error(t, err)
}

func TestAsyncMediaSettings_AccelerateConfigEncryptClearMaskAndCompat(t *testing.T) {
	ctx := t.Context()
	svc, repo := newAsyncMediaSettingsFixture(true)

	// 1. 向后兼容：模拟数据库中存在旧版 JSON（无任何 oss_accelerate_* 字段）。
	legacyStored := `{
		"global_artifact_delivery_mode": "oss_mirror",
		"oss_enabled": true,
		"oss_region": "cn-hangzhou",
		"oss_endpoint": "cipher::https://oss-cn-hangzhou.aliyuncs.com",
		"oss_bucket": "cipher::legacy-bucket-01",
		"oss_access_key_id": "cipher::LTAI5tLegacyAK",
		"oss_access_key_secret": "cipher::LegacySK123456"
	}`
	require.NoError(t, repo.Set(ctx, SettingKeyAsyncMediaConfig, legacyStored))
	svc.Invalidate()

	legacyDTO, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, "https://oss-cn-hangzhou.aliyuncs.com", legacyDTO.OSSEndpoint)
	require.Equal(t, "legacy-bucket-01", legacyDTO.OSSBucket)
	require.False(t, legacyDTO.OSSDirectUploadEnabled)
	require.False(t, legacyDTO.OSSAccelerateEndpointConfigured)
	require.Empty(t, legacyDTO.OSSAccelerateEndpoint)
	require.Empty(t, legacyDTO.OSSAccelerateEndpointMasked)
	require.Empty(t, legacyDTO.OSSAccelerateCustomDomain)
	require.Empty(t, legacyDTO.OSSAcceleratePublicBaseURL)
	require.False(t, legacyDTO.OSSAccelerateUserUpload)
	require.False(t, legacyDTO.OSSAccelerateUserDownload)
	require.False(t, legacyDTO.OSSAccelerateUpstreamDownload)
	require.False(t, legacyDTO.OSSAccelerateServerFetch)

	// 2. 配置传输加速端点、加速自定义域名、加速公网域名及独立开关。
	const rawAccelEp = "https://oss-accelerate-overseas.aliyuncs.com"
	dto, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode:    AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                    true,
		OSSRegion:                     "cn-hangzhou",
		OSSAccelerateEndpoint:         strPtr(rawAccelEp + "/"),
		OSSAccelerateCustomDomain:     strPtr("https://accel-media.example.com/"),
		OSSAcceleratePublicBaseURL:    strPtr("https://accel-cdn.example.com/media/"),
		OSSAccelerateUserUpload:       boolPtr(true),
		OSSAccelerateUserDownload:     boolPtr(false),
		OSSAccelerateUpstreamDownload: boolPtr(true),
		OSSAccelerateServerFetch:      boolPtr(false),
	})
	require.NoError(t, err)
	require.Equal(t, rawAccelEp, dto.OSSAccelerateEndpoint)
	require.True(t, dto.OSSAccelerateEndpointConfigured)
	require.NotEmpty(t, dto.OSSAccelerateEndpointMasked)
	require.Equal(t, "https://accel-media.example.com", dto.OSSAccelerateCustomDomain)
	require.Equal(t, "https://accel-cdn.example.com/media", dto.OSSAcceleratePublicBaseURL)
	require.True(t, dto.OSSAccelerateUserUpload)
	require.False(t, dto.OSSAccelerateUserDownload)
	require.True(t, dto.OSSAccelerateUpstreamDownload)
	require.False(t, dto.OSSAccelerateServerFetch)

	// 校验落库时 oss_accelerate_endpoint 为加密密文且不影响其他凭证。
	var stored AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(repo.rawValue(SettingKeyAsyncMediaConfig)), &stored))
	require.Equal(t, "cipher::"+rawAccelEp, stored.OSSAccelerateEndpoint)
	require.Equal(t, "cipher::https://oss-cn-hangzhou.aliyuncs.com", stored.OSSEndpoint)
	require.Equal(t, "cipher::LTAI5tLegacyAK", stored.OSSAccessKeyID)
	require.Equal(t, "cipher::LegacySK123456", stored.OSSAccessKeySecret)
	require.True(t, stored.OSSAccelerateUserUpload)
	require.False(t, stored.OSSAccelerateUserDownload)
	require.True(t, stored.OSSAccelerateUpstreamDownload)
	require.False(t, stored.OSSAccelerateServerFetch)

	// 校验管理端 DTO 仍绝不泄露 AK / SK 明文，且正确回显明文 oss_bucket。
	require.Equal(t, "legacy-bucket-01", dto.OSSBucket)
	dtoBytes, err := json.Marshal(dto)
	require.NoError(t, err)
	require.Contains(t, string(dtoBytes), `"oss_bucket":"legacy-bucket-01"`)
	for _, secret := range []string{"LTAI5tLegacyAK", "LegacySK123456"} {
		require.NotContains(t, string(dtoBytes), secret)
	}

	// 3. 省略加速字段（nil）更新其他字段时，完整保留已存储的加速端点密文与开关。
	dtoKeep, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSUploadPrefix:            "inputs-v2",
	})
	require.NoError(t, err)
	require.Equal(t, rawAccelEp, dtoKeep.OSSAccelerateEndpoint)
	require.True(t, dtoKeep.OSSAccelerateEndpointConfigured)
	require.Equal(t, "https://accel-media.example.com", dtoKeep.OSSAccelerateCustomDomain)
	require.Equal(t, "https://accel-cdn.example.com/media", dtoKeep.OSSAcceleratePublicBaseURL)
	require.True(t, dtoKeep.OSSAccelerateUserUpload)
	require.True(t, dtoKeep.OSSAccelerateUpstreamDownload)

	// 4. 显式 clear_oss_accelerate_endpoint=true 清空回落默认全球加速端点。
	dtoCleared, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		ClearOSSAccelerateEndpoint: boolPtr(true),
		OSSAccelerateServerFetch:   boolPtr(true),
	})
	require.NoError(t, err)
	require.Empty(t, dtoCleared.OSSAccelerateEndpoint)
	require.Empty(t, dtoCleared.OSSAccelerateEndpointMasked)
	require.False(t, dtoCleared.OSSAccelerateEndpointConfigured)
	require.True(t, dtoCleared.OSSAccelerateServerFetch)

	effCleared, err := svc.GetEffectiveConfig(ctx)
	require.NoError(t, err)
	require.Empty(t, effCleared.OSSAccelerateEndpoint)
	require.Equal(t, DefaultOSSAccelerateEndpoint, resolveOSSAccelerateEndpoint(effCleared))

	// 5. 再次写入自定义加速端点后，通过显式传空串（管理端文本框清空）同样清空回落默认。
	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSAccelerateEndpoint:      strPtr("https://oss-accelerate.aliyuncs.com"),
	})
	require.NoError(t, err)
	dtoClearedByEmpty, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSAccelerateEndpoint:      strPtr(""),
	})
	require.NoError(t, err)
	require.Empty(t, dtoClearedByEmpty.OSSAccelerateEndpoint)
	require.False(t, dtoClearedByEmpty.OSSAccelerateEndpointConfigured)

	// 6. 管理端修改常规 oss_endpoint 传入新值即加密更新并回显。
	const newEndpoint = "https://oss-cn-shanghai.aliyuncs.com"
	dtoNewEp, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-shanghai",
		OSSEndpoint:                newEndpoint,
	})
	require.NoError(t, err)
	require.Equal(t, newEndpoint, dtoNewEp.OSSEndpoint)
	var storedNewEp AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(repo.rawValue(SettingKeyAsyncMediaConfig)), &storedNewEp))
	require.Equal(t, "cipher::"+newEndpoint, storedNewEp.OSSEndpoint)
}

func TestAsyncMediaSettings_RejectsInvalidAccelerateURLs(t *testing.T) {
	ctx := t.Context()
	svc, _ := newAsyncMediaSettingsFixture(true)

	invalidURLs := []string{
		"ftp://oss-accelerate.aliyuncs.com",
		"file:///etc/passwd",
		"https://user:pass@oss-accelerate.aliyuncs.com",
		"http://127.0.0.1",
		"https://localhost",
		"https://10.0.0.1",
		"https://172.16.0.10",
		"https://192.168.1.5",
		"http://169.254.169.254",
		"https://[::1]",
		"https://metadata.google.internal",
		"https://oss-accelerate.aliyuncs.com?foo=bar",
		"https://oss-accelerate.aliyuncs.com#frag",
	}

	for _, bad := range invalidURLs {
		t.Run("accelerate_endpoint/"+bad, func(t *testing.T) {
			_, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
				OSSAccelerateEndpoint: strPtr(bad),
			})
			require.Error(t, err)
		})
		t.Run("accelerate_custom_domain/"+bad, func(t *testing.T) {
			_, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
				OSSAccelerateCustomDomain: strPtr(bad),
			})
			require.Error(t, err)
		})
		t.Run("accelerate_public_base_url/"+bad, func(t *testing.T) {
			_, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
				OSSAcceleratePublicBaseURL: strPtr(bad),
			})
			require.Error(t, err)
		})
	}

	// oss_accelerate_endpoint 和 oss_accelerate_custom_domain 不允许携带路径；oss_accelerate_public_base_url 允许携带路径前缀。
	_, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSAccelerateEndpoint: strPtr("https://oss-accelerate.aliyuncs.com/subpath"),
	})
	require.Error(t, err)

	_, err = svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSAccelerateCustomDomain: strPtr("https://accel.example.com/subpath"),
	})
	require.Error(t, err)

	dto, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		OSSAcceleratePublicBaseURL: strPtr("https://accel-cdn.example.com/media-prefix/"),
	})
	require.NoError(t, err)
	require.Equal(t, "https://accel-cdn.example.com/media-prefix", dto.OSSAcceleratePublicBaseURL)
}

func TestAsyncMediaSettings_DirectUploadToggleDefaultsAndPersistence(t *testing.T) {
	ctx := t.Context()
	svc, repo := newAsyncMediaSettingsFixture(true)

	// 1. 默认配置 oss_direct_upload_enabled 为 false。
	defDTO, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	require.False(t, defDTO.OSSDirectUploadEnabled)
	defEff, err := svc.GetEffectiveConfig(ctx)
	require.NoError(t, err)
	require.False(t, defEff.OSSDirectUploadEnabled)

	// 2. 老数据 JSON 无 oss_direct_upload_enabled 字段时反序列化自动为 false。
	legacyJSON := `{
		"global_artifact_delivery_mode": "oss_mirror",
		"oss_enabled": true,
		"oss_region": "cn-hangzhou",
		"oss_endpoint": "cipher::https://oss-cn-hangzhou.aliyuncs.com",
		"oss_bucket": "cipher::legacy-direct-bucket",
		"oss_access_key_id": "cipher::LTAI5tLegacyAK001",
		"oss_access_key_secret": "cipher::LegacySK001"
	}`
	require.NoError(t, repo.Set(ctx, SettingKeyAsyncMediaConfig, legacyJSON))
	svc.Invalidate()

	legacyDTO, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	require.True(t, legacyDTO.OSSEnabled)
	require.False(t, legacyDTO.OSSDirectUploadEnabled)

	// 3. 生产最常见组合：oss_enabled=true 且 oss_direct_upload_enabled=false 正常保存持久化。
	dtoMirrorOnly, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     false,
		OSSRegion:                  "cn-hangzhou",
	})
	require.NoError(t, err)
	require.True(t, dtoMirrorOnly.OSSEnabled)
	require.False(t, dtoMirrorOnly.OSSDirectUploadEnabled)

	effMirrorOnly, err := svc.GetEffectiveConfig(ctx)
	require.NoError(t, err)
	require.True(t, effMirrorOnly.OSSEnabled)
	require.False(t, effMirrorOnly.OSSDirectUploadEnabled)

	// 4. 开启 oss_direct_upload_enabled=true 后往返持久化生效，再关闭恢复 false。
	dtoEnabled, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     true,
		OSSRegion:                  "cn-hangzhou",
	})
	require.NoError(t, err)
	require.True(t, dtoEnabled.OSSDirectUploadEnabled)

	svc.Invalidate()
	reloaded, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	require.True(t, reloaded.OSSDirectUploadEnabled)

	var stored AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(repo.rawValue(SettingKeyAsyncMediaConfig)), &stored))
	require.True(t, stored.OSSDirectUploadEnabled)

	// 5. oss_enabled=false 时无论 oss_direct_upload_enabled=false 还是 true 均允许正常保存。
	dtoDisabledAll, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSEnabled:                 false,
		OSSDirectUploadEnabled:     false,
		OSSRegion:                  "cn-hangzhou",
	})
	require.NoError(t, err)
	require.False(t, dtoDisabledAll.OSSEnabled)
	require.False(t, dtoDisabledAll.OSSDirectUploadEnabled)

	dtoOSSOffDirectOn, err := svc.Update(ctx, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModePassthrough,
		OSSEnabled:                 false,
		OSSDirectUploadEnabled:     true,
		OSSRegion:                  "cn-hangzhou",
	})
	require.NoError(t, err)
	require.False(t, dtoOSSOffDirectOn.OSSEnabled)
	require.True(t, dtoOSSOffDirectOn.OSSDirectUploadEnabled)
}

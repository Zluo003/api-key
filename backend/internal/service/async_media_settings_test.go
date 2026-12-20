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
	require.True(t, dto.OSSEndpointConfigured)
	require.True(t, dto.OSSBucketConfigured)
	require.True(t, dto.OSSAccessKeyIDConfigured)
	require.True(t, dto.OSSAccessKeySecretConfigured)
	require.True(t, dto.OSSSTSRoleARNConfigured)
	require.True(t, dto.EncryptionKeyConfigured)
	require.NotEmpty(t, dto.OSSEndpointMasked)
	require.NotEmpty(t, dto.OSSBucketMasked)

	// 1. 验证管理端 DTO 序列化后严禁泄露任何明文敏感信息。
	dtoBytes, err := json.Marshal(dto)
	require.NoError(t, err)
	dtoJSON := string(dtoBytes)
	for _, secret := range []string{rawAK, rawSK, rawRoleARN, rawBucket, "oss-cn-hangzhou.aliyuncs.com"} {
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
	require.Equal(t, rawAK, eff3.OSSAccessKeyID)
	require.Equal(t, rawSK, eff3.OSSAccessKeySecret)
	require.Empty(t, eff3.OSSSTSRoleARN)

	storedRaw2 := repo.rawValue(SettingKeyAsyncMediaConfig)
	var stored2 AsyncMediaConfig
	require.NoError(t, json.Unmarshal([]byte(storedRaw2), &stored2))
	require.Equal(t, "cipher::"+rawSK, stored2.OSSAccessKeySecret)
	require.Empty(t, stored2.OSSSTSRoleARN)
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

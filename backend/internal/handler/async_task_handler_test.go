package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAsyncTaskUserAndAdminHandlers_DesensitizationAndStepUp(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	gid := int64(10)
	aid := int64(101)
	_, err := taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID:         "task_demo_001",
		UpstreamTaskID: "up_demo_001",
		MediaType:      service.AsyncMediaTypeVideo,
		Platform:       service.PlatformAsyncVideo,
		Model:          "sdj-2.6",
		UpstreamModel:  "sdj-2.6",
		UserID:         42,
		APIKeyID:       9,
		GroupID:        &gid,
		AccountID:      &aid,
		Status:         service.AsyncTaskStatusCompleted,
		Progress:       100,
		HoldAmount:     2.0,
		ActualCost:     1.5,
		BillingStatus:  service.AsyncTaskBillingStatusSettled,
		DeliveryMode:   service.AsyncArtifactDeliveryModeOSSMirror,
		ArtifactURLs: []service.AsyncMediaArtifact{
			{URL: "https://cdn.example.com/artifacts/video/task_demo_001/0.mp4", Kind: "video", Duration: 5},
		},
		UpstreamArtifactURLs: []service.AsyncMediaArtifact{
			{URL: "https://secret-upstream.internal/raw.mp4", Kind: "video", Duration: 5},
		},
	})
	require.NoError(t, err)

	settingRepo := &stubSettingRepo{data: map[string]string{}}
	settingsCfg := &config.Config{}
	settingsCfg.Totp.EncryptionKeyConfigured = true
	settingsSvc := service.NewAsyncMediaSettingsService(settingRepo, &stubEncryptor{}, settingsCfg)
	ossSvc := service.NewAliyunOSSDirectService(settingsSvc)

	// 模拟 OSS GetBucketLocation (GET /?location) 成功，便于 test-oss 返回 OK=true
	ossTestSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RawQuery != "location" || r.Header.Get("x-oss-content-sha256") != "UNSIGNED-PAYLOAD" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>oss-cn-hangzhou</LocationConstraint>`))
	}))
	defer ossTestSrv.Close()
	ossSvc.SetOSSHTTPClient(&http.Client{
		Transport: stubRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = "http"
			cloned.URL.Host = strings.TrimPrefix(ossTestSrv.URL, "http://")
			return http.DefaultTransport.RoundTrip(cloned)
		}),
	})

	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{
		101: {ID: 101, Name: "prod-sdj-account", Platform: service.PlatformAsyncVideo},
	}}
	groupRepo := &stubGroupRepo{groups: map[int64]*service.Group{
		10: {ID: 10, Name: "vip-video-group", Platform: service.PlatformAsyncVideo},
	}}
	userRepo := &stubUserRepo{users: map[int64]*service.User{
		42: {ID: 42, Email: "alice@example.com"},
	}}

	gwSvc := service.NewAsyncMediaGatewayService(taskRepo, nil, settingsSvc, ossSvc, accRepo, groupRepo, nil, nil, nil, nil, nil)

	userTaskHandler := handler.NewAsyncTaskUserHandler(gwSvc, groupRepo)
	adminTaskHandler := admin.NewAsyncTaskHandler(gwSvc, userRepo, groupRepo, accRepo)
	adminSettingHandler := admin.NewAsyncMediaSettingHandler(settingsSvc, ossSvc)

	r := gin.New()
	v1 := r.Group("/api/v1")

	handlers := &handler.Handlers{
		AsyncTaskUser: userTaskHandler,
		Admin: &handler.AdminHandlers{
			AsyncTask:         adminTaskHandler,
			AsyncMediaSetting: adminSettingHandler,
		},
	}

	jwtAuth := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		uid := int64(42)
		if c.GetHeader("X-Test-User") == "99" {
			uid = 99
		}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid})
		c.Next()
	})
	adminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
		c.Next()
	})
	auditLog := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	stepUpAuth := middleware.StepUpAuthMiddleware(func(c *gin.Context) {
		if c.GetHeader("X-Step-Up") != "verified" {
			middleware.AbortWithError(c, http.StatusForbidden, "STEP_UP_REQUIRED", "TOTP step-up verification required")
			return
		}
		c.Next()
	})

	routes.RegisterUserRoutes(v1, handlers, jwtAuth, auditLog, nil, nil)
	routes.RegisterAdminRoutes(v1, handlers, adminAuth, auditLog, stepUpAuth, nil, nil)

	// 1. 用户列表与详情：严禁泄露 upstream_artifacts / account_id / account_name / user_email / delivery_mode / sdj-*，且返回规范化模型名与 artifacts
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/async-tasks", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	userListBody := rec.Body.String()
	require.Contains(t, userListBody, `"artifacts"`)
	require.Contains(t, userListBody, `"vip-video-group"`)
	require.Contains(t, userListBody, `"seedance-2.6"`)
	require.NotContains(t, userListBody, "upstream_artifacts")
	require.NotContains(t, userListBody, "secret-upstream.internal")
	require.NotContains(t, userListBody, "account_id")
	require.NotContains(t, userListBody, "account_name")
	require.NotContains(t, userListBody, "prod-sdj-account")
	require.NotContains(t, userListBody, "user_email")
	require.NotContains(t, userListBody, "alice@example.com")
	require.NotContains(t, userListBody, "delivery_mode")
	require.NotContains(t, userListBody, "oss_mirror")
	require.NotContains(t, userListBody, "sdj-")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/async-tasks/task_demo_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	userDetailBody := rec.Body.String()
	require.Contains(t, userDetailBody, `"seedance-2.6"`)
	require.NotContains(t, userDetailBody, "upstream_artifacts")
	require.NotContains(t, userDetailBody, "account_id")
	require.NotContains(t, userDetailBody, "delivery_mode")
	require.NotContains(t, userDetailBody, "oss_mirror")
	require.NotContains(t, userDetailBody, "sdj-")

	// 2. 跨用户访问他人任务返回 403
	reqOther := httptest.NewRequest(http.MethodGet, "/api/v1/async-tasks/task_demo_001", nil)
	reqOther.Header.Set("X-Test-User", "99")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqOther)
	require.Equal(t, http.StatusForbidden, rec.Code)

	// 3. 管理端列表与详情：包含 user_email / group_name / account_id / account_name / delivery_mode / artifacts / upstream_artifacts
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/async-tasks?media_type=video&user_id=42&account_id=101&group_id=10", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	adminListBody := rec.Body.String()
	require.Contains(t, adminListBody, `"alice@example.com"`)
	require.Contains(t, adminListBody, `"vip-video-group"`)
	require.Contains(t, adminListBody, `"prod-sdj-account"`)
	require.Contains(t, adminListBody, `"delivery_mode":"oss_mirror"`)
	require.Contains(t, adminListBody, `"upstream_artifacts"`)
	require.Contains(t, adminListBody, `"https://secret-upstream.internal/raw.mp4"`)

	// 4. 管理端设置：PUT /api/v1/admin/settings/async-media 必须经过 stepUpAuth 校验
	updatePayload := `{
		"global_artifact_delivery_mode": "oss_mirror",
		"oss_enabled": true,
		"oss_region": "cn-hangzhou",
		"oss_endpoint": "https://oss-cn-hangzhou.aliyuncs.com",
		"oss_bucket": "admin-oss-bucket",
		"oss_access_key_id": "LTAI5tAdminKey001",
		"oss_access_key_secret": "AdminSuperSecret001",
		"oss_custom_domain": "https://cdn.example.com",
		"oss_accelerate_endpoint": "https://oss-accelerate-overseas.aliyuncs.com",
		"oss_accelerate_custom_domain": "https://accel.example.com",
		"oss_accelerate_public_base_url": "https://accel-cdn.example.com",
		"oss_accelerate_user_upload": true,
		"oss_accelerate_user_download": false,
		"oss_accelerate_upstream_download": true,
		"oss_accelerate_server_fetch": false,
		"oss_max_upload_bytes": 52428800
	}`
	reqNoStepUp := httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings/async-media", strings.NewReader(updatePayload))
	reqNoStepUp.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqNoStepUp)
	require.Equal(t, http.StatusForbidden, rec.Code, "未通过 stepUpAuth 修改异步媒体/OSS 配置必须被拦截")

	reqWithStepUp := httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings/async-media", strings.NewReader(updatePayload))
	reqWithStepUp.Header.Set("Content-Type", "application/json")
	reqWithStepUp.Header.Set("X-Step-Up", "verified")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqWithStepUp)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	putBody := rec.Body.String()
	require.NotContains(t, putBody, "AdminSuperSecret001", "管理端响应严禁回显 AK Secret 明文")
	require.NotContains(t, putBody, "LTAI5tAdminKey001", "管理端响应严禁回显 AK ID 明文")
	require.Contains(t, putBody, `"oss_bucket":"admin-oss-bucket"`)
	require.Contains(t, putBody, `"oss_direct_upload_enabled":false`)
	require.Contains(t, putBody, `"oss_bucket_configured":true`)
	require.Contains(t, putBody, `"oss_access_key_secret_configured":true`)
	require.Contains(t, putBody, `"oss_endpoint":"https://oss-cn-hangzhou.aliyuncs.com"`)
	require.Contains(t, putBody, `"oss_accelerate_endpoint":"https://oss-accelerate-overseas.aliyuncs.com"`)
	require.Contains(t, putBody, `"oss_accelerate_endpoint_configured":true`)
	require.Contains(t, putBody, `"oss_accelerate_custom_domain":"https://accel.example.com"`)
	require.Contains(t, putBody, `"oss_accelerate_public_base_url":"https://accel-cdn.example.com"`)
	require.Contains(t, putBody, `"oss_accelerate_user_upload":true`)
	require.Contains(t, putBody, `"oss_accelerate_user_download":false`)
	require.Contains(t, putBody, `"oss_accelerate_upstream_download":true`)
	require.Contains(t, putBody, `"oss_accelerate_server_fetch":false`)

	// 5. GET /api/v1/admin/settings/async-media 与 POST /test-oss（无需 stepUpAuth，仅走 adminAuth）
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings/async-media", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	getBody := rec.Body.String()
	require.Contains(t, getBody, `"global_artifact_delivery_mode":"oss_mirror"`)
	require.Contains(t, getBody, `"oss_direct_upload_enabled":false`)
	require.Contains(t, getBody, `"oss_endpoint":"https://oss-cn-hangzhou.aliyuncs.com"`)
	require.Contains(t, getBody, `"oss_bucket":"admin-oss-bucket"`)
	require.Contains(t, getBody, `"oss_accelerate_endpoint":"https://oss-accelerate-overseas.aliyuncs.com"`)
	require.Contains(t, getBody, `"oss_accelerate_user_upload":true`)
	require.Contains(t, getBody, `"oss_accelerate_upstream_download":true`)

	reqTestOSS := httptest.NewRequest(http.MethodPost, "/api/v1/admin/settings/async-media/test-oss", strings.NewReader(`{}`))
	reqTestOSS.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqTestOSS)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var testResp struct {
		Code int `json:"code"`
		Data struct {
			OK                 bool   `json:"ok"`
			AccelerateVerified bool   `json:"accelerate_verified"`
			Message            string `json:"message"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &testResp))
	require.True(t, testResp.Data.OK, rec.Body.String())
	require.True(t, testResp.Data.AccelerateVerified, rec.Body.String())

	// 5b. 管理端开启/关闭 oss_direct_upload_enabled 的 PUT/GET 往返持久化验证
	enableDirectPayload := `{
		"global_artifact_delivery_mode": "oss_mirror",
		"oss_enabled": true,
		"oss_direct_upload_enabled": true,
		"oss_region": "cn-hangzhou",
		"oss_custom_domain": "https://cdn.example.com",
		"oss_max_upload_bytes": 52428800
	}`
	reqEnableDirect := httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings/async-media", strings.NewReader(enableDirectPayload))
	reqEnableDirect.Header.Set("Content-Type", "application/json")
	reqEnableDirect.Header.Set("X-Step-Up", "verified")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqEnableDirect)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"oss_direct_upload_enabled":true`)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings/async-media", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"oss_direct_upload_enabled":true`)

	disableDirectPayload := `{
		"global_artifact_delivery_mode": "oss_mirror",
		"oss_enabled": true,
		"oss_direct_upload_enabled": false,
		"oss_region": "cn-hangzhou",
		"oss_custom_domain": "https://cdn.example.com",
		"oss_max_upload_bytes": 52428800
	}`
	reqDisableDirect := httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings/async-media", strings.NewReader(disableDirectPayload))
	reqDisableDirect.Header.Set("Content-Type", "application/json")
	reqDisableDirect.Header.Set("X-Step-Up", "verified")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqDisableDirect)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"oss_direct_upload_enabled":false`)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings/async-media", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"oss_direct_upload_enabled":false`)

	// 6. 网页用户面板不再暴露参考素材直传预签名路由（仅保留网关侧 /v1/media/upload-presign 与 /v1/uploads/presign）
	reqPresign := httptest.NewRequest(http.MethodPost, "/api/v1/async-tasks/upload-presign", strings.NewReader(`{
		"media_type": "image",
		"filename": "photo.png",
		"content_type": "image/png",
		"file_size": 2048
	}`))
	reqPresign.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqPresign)
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())

	// 7. 按 Token 结算任务：管理端和用户端 DTO 均返回 total_tokens 与 billing_rule="per_token"，
	//    且用户端严格剥离 request_summary["upstream_adapter"]，绝不泄露 "newtoken"
	_, err = taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID:         "task_token_001",
		UpstreamTaskID: "ultra720_tok_001",
		MediaType:      service.AsyncMediaTypeVideo,
		Platform:       service.PlatformAsyncVideo,
		Model:          "seedance-2.5",
		UpstreamModel:  "doubao-seedance-2-5-260628",
		UserID:         42,
		APIKeyID:       9,
		GroupID:        &gid,
		AccountID:      &aid,
		Status:         service.AsyncTaskStatusCompleted,
		Progress:       100,
		BillingRule:    service.VideoBillingModePerToken,
		UnitPrice:      70,
		HoldAmount:     9.24,
		ActualCost:     6.53562,
		BillingStatus:  service.AsyncTaskBillingStatusSettled,
		DeliveryMode:   service.AsyncArtifactDeliveryModePassthrough,
		RequestSummary: map[string]any{
			"resolution":       "720p",
			"billing_mode":     service.VideoBillingModePerToken,
			"upstream_adapter": service.AsyncVideoUpstreamAdapterNewtoken,
			"total_tokens":     int64(93366),
		},
		UpstreamResponse: map[string]any{
			"usage": map[string]any{
				"total_tokens":      93366,
				"completion_tokens": 93366,
			},
		},
	})
	require.NoError(t, err)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/async-tasks/task_token_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	tokUserBody := rec.Body.String()
	require.Contains(t, tokUserBody, `"total_tokens":93366`)
	require.Contains(t, tokUserBody, `"billing_rule":"per_token"`)
	require.NotContains(t, tokUserBody, "upstream_adapter")
	require.NotContains(t, tokUserBody, "newtoken")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/async-tasks/task_token_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	tokAdminBody := rec.Body.String()
	require.Contains(t, tokAdminBody, `"total_tokens":93366`)
	require.Contains(t, tokAdminBody, `"billing_rule":"per_token"`)

	// 8. Oairegbox Muse 任务：用户端 DTO 严格剥离 request_summary["upstream_adapter"]，绝不泄露 "oairegbox"
	_, err = taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID:         "task_muse_001",
		UpstreamTaskID: "muse_oai_001",
		MediaType:      service.AsyncMediaTypeVideo,
		Platform:       service.PlatformAsyncVideo,
		Model:          "muse-video-2.0",
		UpstreamModel:  "muse-video-2.0",
		UserID:         42,
		APIKeyID:       9,
		GroupID:        &gid,
		AccountID:      &aid,
		Status:         service.AsyncTaskStatusCompleted,
		Progress:       100,
		BillingRule:    service.VideoInputDurationRuleOutputOnly,
		BillingSeconds: 15,
		UnitPrice:      0.10,
		HoldAmount:     1.5,
		ActualCost:     1.5,
		BillingStatus:  service.AsyncTaskBillingStatusSettled,
		DeliveryMode:   service.AsyncArtifactDeliveryModePassthrough,
		RequestSummary: map[string]any{
			"resolution":       "720p",
			"ratio":            "16:9",
			"duration":         15,
			"upstream_adapter": service.AsyncVideoUpstreamAdapterOairegbox,
		},
	})
	require.NoError(t, err)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/async-tasks/task_muse_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	oaiUserBody := rec.Body.String()
	require.Contains(t, oaiUserBody, `"model":"muse-video-2.0"`)
	require.NotContains(t, oaiUserBody, "upstream_adapter")
	require.NotContains(t, oaiUserBody, "oairegbox")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/async-tasks/task_muse_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	oaiAdminBody := rec.Body.String()
	require.Contains(t, oaiAdminBody, `"upstream_adapter":"oairegbox"`)

	// 9. Oairegbox Muse Image 2.0 任务：用户端 DTO 严格剥离 upstream_adapter 且绝不泄露 oairegbox
	_, err = taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID:         "task_muse_img_001",
		UpstreamTaskID: "muse_img_oai_001",
		MediaType:      service.AsyncMediaTypeImage,
		Platform:       service.PlatformAsyncImage,
		Model:          "muse-image-2.0",
		UpstreamModel:  "muse-image-2.0",
		UserID:         42,
		APIKeyID:       9,
		GroupID:        &gid,
		AccountID:      &aid,
		Status:         service.AsyncTaskStatusCompleted,
		Progress:       100,
		BillingRule:    "image_per_image",
		UnitPrice:      0.03,
		HoldAmount:     0.06,
		ActualCost:     0.06,
		BillingStatus:  service.AsyncTaskBillingStatusSettled,
		DeliveryMode:   service.AsyncArtifactDeliveryModePassthrough,
		RequestSummary: map[string]any{
			"aspect_ratio":     "16:9",
			"n":                2,
			"upstream_adapter": service.AsyncVideoUpstreamAdapterOairegbox,
		},
	})
	require.NoError(t, err)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/async-tasks/task_muse_img_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	museImgUserBody := rec.Body.String()
	require.Contains(t, museImgUserBody, `"model":"muse-image-2.0"`)
	require.Contains(t, museImgUserBody, `"billing_rule":"image_per_image"`)
	require.NotContains(t, museImgUserBody, "upstream_adapter")
	require.NotContains(t, museImgUserBody, "oairegbox")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/async-tasks/task_muse_img_001", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	museImgAdminBody := rec.Body.String()
	require.Contains(t, museImgAdminBody, `"upstream_adapter":"oairegbox"`)
}

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// ─── handler_test 共享内存替身 ───

type stubTaskRepo struct {
	mu    sync.Mutex
	seq   int64
	tasks map[string]*service.AsyncMediaTask
}

func newStubTaskRepo() *stubTaskRepo {
	return &stubTaskRepo{tasks: make(map[string]*service.AsyncMediaTask)}
}

func (r *stubTaskRepo) copyTask(t *service.AsyncMediaTask) *service.AsyncMediaTask {
	if t == nil {
		return nil
	}
	cp := *t
	if t.ArtifactURLs != nil {
		cp.ArtifactURLs = append([]service.AsyncMediaArtifact(nil), t.ArtifactURLs...)
	}
	if t.UpstreamArtifactURLs != nil {
		cp.UpstreamArtifactURLs = append([]service.AsyncMediaArtifact(nil), t.UpstreamArtifactURLs...)
	}
	if t.RequestSummary != nil {
		cp.RequestSummary = make(map[string]any, len(t.RequestSummary))
		for k, v := range t.RequestSummary {
			cp.RequestSummary[k] = v
		}
	}
	return &cp
}

func (r *stubTaskRepo) Create(_ context.Context, task *service.AsyncMediaTask) (*service.AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[task.TaskID]; ok {
		return nil, service.ErrAsyncMediaTaskExists
	}
	r.seq++
	cp := r.copyTask(task)
	cp.ID = r.seq
	now := time.Now().UTC()
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.tasks[cp.TaskID] = cp
	return r.copyTask(cp), nil
}

func (r *stubTaskRepo) GetByTaskID(_ context.Context, taskID string) (*service.AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	return r.copyTask(t), nil
}

func (r *stubTaskRepo) GetByIdempotencyKey(_ context.Context, userID int64, key string) (*service.AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.tasks {
		if t.UserID == userID && t.IdempotencyKey != nil && *t.IdempotencyKey == key {
			return r.copyTask(t), nil
		}
	}
	return nil, service.ErrAsyncMediaTaskNotFound
}

func (r *stubTaskRepo) UpdateStatusAndResult(_ context.Context, taskID string, in *service.AsyncMediaTaskUpdateStatusInput) (*service.AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	if in.Status != "" {
		t.Status = in.Status
	}
	if in.Progress != nil {
		t.Progress = *in.Progress
	}
	if in.RequestSummary != nil {
		t.RequestSummary = make(map[string]any, len(in.RequestSummary))
		for k, v := range in.RequestSummary {
			t.RequestSummary[k] = v
		}
	}
	if in.InputVideoDurationSeconds != nil {
		t.InputVideoDurationSeconds = *in.InputVideoDurationSeconds
	}
	if in.ActualDurationSeconds != nil {
		t.ActualDurationSeconds = *in.ActualDurationSeconds
	}
	if in.BillingSeconds != nil {
		t.BillingSeconds = *in.BillingSeconds
	}
	if in.BillingRule != nil {
		t.BillingRule = *in.BillingRule
	}
	if in.UnitPrice != nil {
		t.UnitPrice = *in.UnitPrice
	}
	if in.DeliveryMode != nil {
		t.DeliveryMode = *in.DeliveryMode
	}
	if in.ArtifactURLs != nil {
		t.ArtifactURLs = append([]service.AsyncMediaArtifact(nil), (*in.ArtifactURLs)...)
	}
	if in.UpstreamArtifactURLs != nil {
		t.UpstreamArtifactURLs = append([]service.AsyncMediaArtifact(nil), (*in.UpstreamArtifactURLs)...)
	}
	if in.UpstreamResponse != nil {
		t.UpstreamResponse = in.UpstreamResponse
	}
	if in.ErrorCode != nil {
		t.ErrorCode = *in.ErrorCode
	}
	if in.ErrorMessage != nil {
		t.ErrorMessage = *in.ErrorMessage
	}
	if in.CompletedAt != nil {
		t.CompletedAt = in.CompletedAt
	}
	t.UpdatedAt = time.Now().UTC()
	return r.copyTask(t), nil
}

func (r *stubTaskRepo) UpdateBillingSettled(_ context.Context, taskID string, in *service.AsyncMediaTaskBillingSettlementInput) (*service.AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	t.BillingStatus = in.BillingStatus
	if in.ActualCost != nil {
		t.ActualCost = *in.ActualCost
	}
	if in.BillingSeconds != nil {
		t.BillingSeconds = *in.BillingSeconds
	}
	if in.InputVideoDurationSeconds != nil {
		t.InputVideoDurationSeconds = *in.InputVideoDurationSeconds
	}
	if in.ActualDurationSeconds != nil {
		t.ActualDurationSeconds = *in.ActualDurationSeconds
	}
	t.UpdatedAt = time.Now().UTC()
	return r.copyTask(t), nil
}

func (r *stubTaskRepo) ListAdmin(_ context.Context, filter service.AsyncMediaTaskListFilter) (*service.AsyncMediaTaskListResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var items []*service.AsyncMediaTask
	for _, t := range r.tasks {
		if filter.MediaType != "" && t.MediaType != filter.MediaType {
			continue
		}
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Model != "" {
			if filter.ModelExact {
				if service.CanonicalizeAsyncModelName(t.Model) != service.CanonicalizeAsyncModelName(filter.Model) {
					continue
				}
			} else if !strings.Contains(strings.ToLower(t.Model), strings.ToLower(filter.Model)) {
				continue
			}
		}
		if filter.TaskID != "" && t.TaskID != filter.TaskID {
			continue
		}
		if filter.UserID != nil && t.UserID != *filter.UserID {
			continue
		}
		if filter.AccountID != nil && (t.AccountID == nil || *t.AccountID != *filter.AccountID) {
			continue
		}
		if filter.GroupID != nil && (t.GroupID == nil || *t.GroupID != *filter.GroupID) {
			continue
		}
		items = append(items, r.copyTask(t))
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.After(items[j].CreatedAt)
		}
		return items[i].ID > items[j].ID
	})
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	total := int64(len(items))
	start := (page - 1) * pageSize
	if start >= len(items) {
		items = []*service.AsyncMediaTask{}
	} else {
		end := start + pageSize
		if end > len(items) {
			end = len(items)
		}
		items = items[start:end]
	}
	pages := 0
	if total > 0 {
		pages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return &service.AsyncMediaTaskListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}, nil
}

func (r *stubTaskRepo) ListByUser(ctx context.Context, userID int64, filter service.AsyncMediaTaskListFilter) (*service.AsyncMediaTaskListResult, error) {
	filter.UserID = &userID
	return r.ListAdmin(ctx, filter)
}

func (r *stubTaskRepo) ListPendingForPoll(_ context.Context, _ int) ([]*service.AsyncMediaTask, error) {
	return nil, nil
}

type stubBillingRepo struct {
	mu      sync.Mutex
	balance map[int64]float64
	frozen  map[int64]float64
}

func (b *stubBillingRepo) ReserveAsyncTaskBalance(_ context.Context, userID int64, holdAmount float64, _ string) (*service.AsyncTaskBalanceResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.balance[userID] < holdAmount {
		return nil, service.ErrInsufficientBalance
	}
	b.balance[userID] -= holdAmount
	b.frozen[userID] += holdAmount
	return &service.AsyncTaskBalanceResult{Applied: true}, nil
}

func (b *stubBillingRepo) SettleAsyncTaskBalance(_ context.Context, userID int64, holdAmount, actualAmount float64, _ string) (*service.AsyncTaskBalanceResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.frozen[userID] -= holdAmount
	b.balance[userID] += (holdAmount - actualAmount)
	return &service.AsyncTaskBalanceResult{Applied: true}, nil
}

func (b *stubBillingRepo) ReleaseAsyncTaskBalance(_ context.Context, userID int64, holdAmount float64, _ string) (*service.AsyncTaskBalanceResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.frozen[userID] -= holdAmount
	b.balance[userID] += holdAmount
	return &service.AsyncTaskBalanceResult{Applied: true}, nil
}

type stubAccountRepo struct {
	service.AccountRepository
	accounts map[int64]*service.Account
}

func (r *stubAccountRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	a, ok := r.accounts[id]
	if !ok {
		return nil, service.ErrAccountNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *stubAccountRepo) GetByIDs(_ context.Context, ids []int64) ([]*service.Account, error) {
	out := make([]*service.Account, 0, len(ids))
	for _, id := range ids {
		if a, ok := r.accounts[id]; ok {
			cp := *a
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *stubAccountRepo) ListSchedulableByGroupID(_ context.Context, _ int64) ([]service.Account, error) {
	var out []service.Account
	for _, a := range r.accounts {
		if a.IsSchedulable() {
			out = append(out, *a)
		}
	}
	return out, nil
}

func (r *stubAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, _ int64, platform string) ([]service.Account, error) {
	return r.ListSchedulableByPlatform(context.Background(), platform)
}

func (r *stubAccountRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	var out []service.Account
	for _, a := range r.accounts {
		if a.Platform == platform && a.IsSchedulable() {
			out = append(out, *a)
		}
	}
	return out, nil
}

func (r *stubAccountRepo) UpdateLastUsed(_ context.Context, _ int64) error { return nil }

type stubGroupRepo struct {
	service.GroupRepository
	groups map[int64]*service.Group
}

func (r *stubGroupRepo) GetByIDLite(_ context.Context, id int64) (*service.Group, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, service.ErrGroupNotFound
	}
	cp := *g
	return &cp, nil
}

type stubUserRepo struct {
	service.UserRepository
	users map[int64]*service.User
}

func (r *stubUserRepo) GetByIDIncludeDeleted(_ context.Context, id int64) (*service.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, service.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

type stubSettingRepo struct {
	service.SettingRepository
	mu   sync.Mutex
	data map[string]string
}

func (r *stubSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.data[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return v, nil
}

func (r *stubSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[key] = value
	return nil
}

type stubEncryptor struct{}

func (e *stubEncryptor) Encrypt(plaintext string) (string, error) { return "enc:" + plaintext, nil }
func (e *stubEncryptor) Decrypt(ciphertext string) (string, error) {
	return strings.TrimPrefix(ciphertext, "enc:"), nil
}

type stubHTTPUpstream struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (s *stubHTTPUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	return s.fn(req)
}
func (s *stubHTTPUpstream) DoWithTLS(req *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return s.fn(req)
}

type stubRoundTripFunc func(*http.Request) (*http.Response, error)

func (f stubRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func makeJSONResp(status int, body any) *http.Response {
	raw, _ := json.Marshal(body)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(raw)),
	}
}

// ─── 端到端网关 HTTP Mock 测试 ───

func TestAsyncMediaGatewayHandler_AllMediaEndpoints_Presign_AndRouteCoexistence(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var proxyAuthSeen string
	proxyMediaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyAuthSeen = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write([]byte("proxied-video-bytes"))
	}))
	defer proxyMediaSrv.Close()

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{
		balance: map[int64]float64{10: 100.0, 11: 0.01},
		frozen:  map[int64]float64{},
	}

	settingRepo := &stubSettingRepo{data: map[string]string{}}
	settingsCfg := &config.Config{}
	settingsCfg.Totp.EncryptionKeyConfigured = true
	settingsSvc := service.NewAsyncMediaSettingsService(settingRepo, &stubEncryptor{}, settingsCfg)
	_, err := settingsSvc.Update(context.Background(), service.UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: service.AsyncArtifactDeliveryModeProxy,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     true,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:                  "my-secret-bucket-999",
		OSSAccessKeyID:             "LTAI5tSUPERSECRETKEY",
		OSSAccessKeySecret:         "SUPERSECRETOSSVAL999",
		OSSCustomDomain:            "https://cdn.example.com",
		OSSMaxUploadBytes:          service.AsyncMediaMaxUploadBytes,
	})
	require.NoError(t, err)
	ossSvc := service.NewAliyunOSSDirectService(settingsSvc)

	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{
		1: {
			ID: 1, Name: "vid-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "vid-key"},
			Extra: map[string]any{"async_config": map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryFollowGlobal,
				"video_pricing":          map[string]any{"without_video_input_price_per_sec": 0.2},
			}},
		},
		2: {
			ID: 2, Name: "aud-acc", Platform: service.PlatformAsyncAudio, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "aud-key"},
			Extra: map[string]any{"async_config": map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"audio_pricing":          map[string]any{"without_video_input_price_per_sec": 0.05},
			}},
		},
		3: {
			ID: 3, Name: "img-acc", Platform: service.PlatformAsyncImage, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "img-key"},
			Extra: map[string]any{"async_config": map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"image_pricing":          map[string]any{"price_1k": 0.1, "price_2k": 0.2, "default_price": 0.3},
			}},
		},
	}}

	var upstreamVideoModels []string
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && req.URL.Path == "/v1/videos":
				rawBody, _ := io.ReadAll(req.Body)
				var payload map[string]any
				_ = json.Unmarshal(rawBody, &payload)
				if m, ok := payload["model"].(string); ok {
					upstreamVideoModels = append(upstreamVideoModels, m)
				}
				return makeJSONResp(http.StatusOK, map[string]any{"task_id": "up_v_1", "status": "queued"}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/up_v_1":
				return makeJSONResp(http.StatusOK, map[string]any{
					"task_id":   "up_v_1",
					"status":    "completed",
					"progress":  100,
					"video_url": "https://upstream-cdn.example.com/v1.mp4",
					"usage":     map[string]any{"output_video_duration": 5.0},
				}), nil
			case req.Method == http.MethodPost && req.URL.Path == "/v1/audio/generations":
				return makeJSONResp(http.StatusOK, map[string]any{
					"code": 200,
					"data": []map[string]any{{"status": "submitted", "task_id": "up_a_1"}},
				}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/audio/tasks/up_a_1":
				return makeJSONResp(http.StatusOK, map[string]any{
					"code": 200,
					"data": map[string]any{
						"task_id":  "up_a_1",
						"status":   "completed",
						"progress": 100,
						"result":   map[string]any{"audios": []map[string]any{{"url": "https://upstream-cdn.example.com/a1.mp3", "duration": 6.2}}},
						"usage":    map[string]any{"output_audio_duration": 6.2},
					},
				}), nil
			case req.Method == http.MethodPost && req.URL.Path == "/v1/images/tasks":
				return makeJSONResp(http.StatusAccepted, map[string]any{"task_id": "up_i_1", "status": "queued"}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/images/tasks/up_i_1":
				return makeJSONResp(http.StatusOK, map[string]any{
					"task_id":  "up_i_1",
					"status":   "completed",
					"progress": 100,
					"images": []map[string]any{
						{"url": "https://upstream-cdn.example.com/l0.png", "size": "1024x1024", "layer": map[string]any{"index": 0, "label": "background"}},
						{"url": "https://upstream-cdn.example.com/l1.png", "size": "2048x2048", "layer": map[string]any{"index": 1, "label": "subject"}},
					},
				}), nil
			default:
				return makeJSONResp(http.StatusNotFound, map[string]any{"error": "not found"}), nil
			}
		},
	}

	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, settingsSvc, ossSvc, accRepo,
		&stubGroupRepo{groups: map[int64]*service.Group{
			10: {ID: 10, Name: "async-video", Platform: service.PlatformAsyncVideo, RateMultiplier: 1.0},
			20: {ID: 20, Name: "async-audio", Platform: service.PlatformAsyncAudio, RateMultiplier: 1.0},
			30: {ID: 30, Name: "async-image", Platform: service.PlatformAsyncImage, RateMultiplier: 1.0},
		}},
		nil, nil, nil, upstream, nil,
	)
	gwSvc.SetDownloadHTTPClient(&http.Client{
		Transport: stubRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = "http"
			cloned.URL.Host = strings.TrimPrefix(proxyMediaSrv.URL, "http://")
			return http.DefaultTransport.RoundTrip(cloned)
		}),
	})

	asyncGatewayHandler := handler.NewAsyncMediaGatewayHandler(gwSvc, ossSvc, nil)

	// 准备多平台 API Key 上下文注入中间件（按 X-Test-Platform 切换分组平台，含模型白名单验证预签名不受影响）
	groupsByPlatform := map[string]*service.Group{
		service.PlatformAsyncVideo: {ID: 10, Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0, ModelAllowlist: service.GroupModelAllowlist{Enabled: true, Models: []string{"seedance-2.6", "happywan"}}},
		service.PlatformAsyncAudio: {ID: 20, Platform: service.PlatformAsyncAudio, Status: service.StatusActive, RateMultiplier: 1.0},
		service.PlatformAsyncImage: {ID: 30, Platform: service.PlatformAsyncImage, Status: service.StatusActive, RateMultiplier: 1.0},
		service.PlatformOpenAI:     {ID: 40, Platform: service.PlatformOpenAI, Status: service.StatusActive, RateMultiplier: 1.0},
		service.PlatformGrok:       {ID: 50, Platform: service.PlatformGrok, Status: service.StatusActive, RateMultiplier: 1.0},
	}

	apiKeyAuth := middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
		platform := c.GetHeader("X-Test-Platform")
		if platform == "" {
			platform = service.PlatformAsyncVideo
		}
		grp := groupsByPlatform[platform]
		uid := int64(10)
		if c.GetHeader("X-Test-Low-Balance") == "1" {
			uid = 11
		}
		gid := grp.ID
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{
			ID:      99,
			UserID:  uid,
			GroupID: &gid,
			Group:   grp,
		})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid, Concurrency: 10})
		c.Next()
	})

	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 10 * 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 10 * 1024 * 1024

	r := gin.New()
	handlers := &handler.Handlers{
		Gateway:           &handler.GatewayHandler{},
		OpenAIGateway:     &handler.OpenAIGatewayHandler{},
		AsyncImage:        handler.NewAsyncImageHandler(nil, nil),
		BatchImage:        &handler.BatchImageHandler{},
		AsyncMediaGateway: asyncGatewayHandler,
	}
	routes.RegisterGatewayRoutes(r, handlers, apiKeyAuth, nil, nil, nil, nil, nil, cfg)

	doReq := func(method, target, platform, body string, extraHeaders map[string]string) *httptest.ResponseRecorder {
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, reader)
		req.Header.Set("Authorization", "Bearer sk-sub2api-client-secret")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Platform", platform)
		for k, v := range extraHeaders {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. 视频：POST /v1/videos 使用标准名 seedance-2.6 -> 上游自动发 sdj-2.6，下游统一返回 model=seedance-2.6
	rec := doReq(http.MethodPost, "/v1/videos", service.PlatformAsyncVideo, `{"model":"seedance-2.6","prompt":"ocean sunset","resolution":"720p","duration":5}`, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var vidCreated map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &vidCreated))
	vidTaskID, ok := vidCreated["task_id"].(string)
	require.True(t, ok)
	require.True(t, strings.HasPrefix(vidTaskID, "task_"))
	require.Equal(t, "seedance-2.6", vidCreated["model"])
	require.Equal(t, []string{"sdj-2.6"}, upstreamVideoModels)

	// 查询 /v1/videos/:id -> proxy 模式改写 URL 为 /v1/videos/{task_id}/content 且返回标准名 seedance-2.6，严禁泄露内部配置
	rec = doReq(http.MethodGet, "/v1/videos/"+vidTaskID, service.PlatformAsyncVideo, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	vidDetailRaw := rec.Body.String()
	require.NotContains(t, vidDetailRaw, "account_id")
	require.NotContains(t, vidDetailRaw, "upstream_model")
	require.NotContains(t, vidDetailRaw, "delivery_mode")
	require.NotContains(t, vidDetailRaw, "upstream_artifacts")
	require.NotContains(t, vidDetailRaw, "sdj-")
	require.NotContains(t, vidDetailRaw, "my-secret-bucket-999")
	require.NotContains(t, vidDetailRaw, "SUPERSECRETOSSVAL999")
	var vidDetail map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &vidDetail))
	require.Equal(t, "seedance-2.6", vidDetail["model"])
	require.Equal(t, "completed", vidDetail["status"])
	require.Equal(t, "/v1/videos/"+vidTaskID+"/content", vidDetail["video_url"])

	// 查询 Ark 兼容入口 /api/v3/contents/generations/tasks/:id
	rec = doReq(http.MethodGet, "/api/v3/contents/generations/tasks/"+vidTaskID, service.PlatformAsyncVideo, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var arkDetail map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &arkDetail))
	require.Equal(t, "seedance-2.6", arkDetail["model"])
	require.Equal(t, "succeeded", arkDetail["status"])
	arkContent, ok := arkDetail["content"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "/v1/videos/"+vidTaskID+"/content", arkContent["video_url"])

	// 统一查询入口 /v1/tasks/:id
	rec = doReq(http.MethodGet, "/v1/tasks/"+vidTaskID, service.PlatformAsyncVideo, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"model":"seedance-2.6"`)

	// 内容代理下载：返回原始字节且绝不透传客户端 Authorization
	rec = doReq(http.MethodGet, "/v1/videos/"+vidTaskID+"/content", service.PlatformAsyncVideo, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "proxied-video-bytes", rec.Body.String())
	require.Empty(t, proxyAuthSeen, "代理模式下载绝不能把本站 Authorization 头透传给上游 CDN")

	// 2. 视频兼容入口 POST/GET /v1/video/generations（兼容旧别名 sdj-2.6 同样放行并规范返回 seedance-2.6）+ 余额不足返回 402 + 参数校验返回 400
	rec = doReq(http.MethodPost, "/v1/video/generations", service.PlatformAsyncVideo, `{"model":"sdj-2.6","prompt":"legacy alias","resolution":"720p","duration":5}`, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"model":"seedance-2.6"`)

	rec = doReq(http.MethodPost, "/v1/video/generations", service.PlatformAsyncVideo, `{"model":"seedance-2.6","prompt":"bad","resolution":"480p","duration":5}`, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code, "seedance-2.6 不支持 480p 应返回 400")

	rec = doReq(http.MethodPost, "/v1/videos", service.PlatformAsyncVideo, `{"model":"seedance-2.6","prompt":"no money","resolution":"720p","duration":5}`, map[string]string{"X-Test-Low-Balance": "1"})
	require.Equal(t, http.StatusPaymentRequired, rec.Code, "余额不足应返回 HTTP 402")

	// 3. 音频：POST /v1/audio/generations -> GET /v1/audio/tasks/:id -> GET /content (302 跳转)
	rec = doReq(http.MethodPost, "/v1/audio/generations", service.PlatformAsyncAudio, `{"model":"seed-audio-1.5","scenario":"text-reading","prompt":"你好世界","voice_id":"zh_female_1"}`, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var audCreate struct {
		Code int `json:"code"`
		Data []struct {
			Status string `json:"status"`
			TaskID string `json:"task_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &audCreate))
	require.Equal(t, 200, audCreate.Code)
	require.Len(t, audCreate.Data, 1)
	audTaskID := audCreate.Data[0].TaskID

	rec = doReq(http.MethodGet, "/v1/audio/tasks/"+audTaskID, service.PlatformAsyncAudio, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"code":200`)
	require.Contains(t, rec.Body.String(), `"https://upstream-cdn.example.com/a1.mp3"`)

	rec = doReq(http.MethodGet, "/v1/audio/tasks/"+audTaskID+"/content", service.PlatformAsyncAudio, "", nil)
	require.Equal(t, http.StatusFound, rec.Code)
	require.Equal(t, "https://upstream-cdn.example.com/a1.mp3", rec.Header().Get("Location"))

	// 4. 图片（seedream-5.5）：POST /v1/images/tasks 返回 202，GET 保留 layer 元数据，content?index=1 跳转第 2 张图层
	rec = doReq(http.MethodPost, "/v1/images/tasks", service.PlatformAsyncImage, `{"model":"seedream-5.5","prompt":"layered cat","size":"2K","image":["https://files.example.com/cat.png"],"provider_options":{"layer":true}}`, nil)
	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	var imgCreate map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &imgCreate))
	imgTaskID, ok := imgCreate["task_id"].(string)
	require.True(t, ok)

	rec = doReq(http.MethodGet, "/v1/images/tasks/"+imgTaskID, service.PlatformAsyncImage, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"background"`)
	require.Contains(t, rec.Body.String(), `"subject"`)

	rec = doReq(http.MethodGet, "/v1/images/generations/"+imgTaskID, service.PlatformAsyncImage, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"background"`)

	// 兼容入口 POST /v1/images/generations 和 POST /v1/images/edits（异步图片分组）
	rec = doReq(http.MethodPost, "/v1/images/generations", service.PlatformAsyncImage, `{"model":"seedream-5.5","prompt":"poster","size":"2K"}`, nil)
	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	rec = doReq(http.MethodPost, "/v1/images/edits", service.PlatformAsyncImage, `{"model":"seedream-5.5","prompt":"edit poster","size":"2K","image":["https://files.example.com/cat.png"]}`, nil)
	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())

	rec = doReq(http.MethodGet, "/v1/images/"+imgTaskID+"/content?index=1", service.PlatformAsyncImage, "", nil)
	require.Equal(t, http.StatusFound, rec.Code)
	require.Equal(t, "https://upstream-cdn.example.com/l1.png", rec.Header().Get("Location"))

	// 5. 参考素材直传预签名：位于 groupModelAllowlist 之前（即使分组开启白名单也放行），≤50MB 成功、>50MB 400、零配置泄露
	for _, presignPath := range []string{"/v1/media/upload-presign", "/v1/uploads/presign"} {
		rec = doReq(http.MethodPost, presignPath, service.PlatformAsyncVideo, `{"media_type":"video","filename":"ref.mp4","content_type":"video/mp4","file_size":1048576}`, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		bodyStr := rec.Body.String()
		require.Contains(t, bodyStr, `"upload_url"`)
		require.Contains(t, bodyStr, `"public_url"`)
		require.NotContains(t, bodyStr, "SUPERSECRETOSSVAL999")
		require.NotContains(t, bodyStr, "my-secret-bucket-999")
		require.NotContains(t, bodyStr, "oss-cn-hangzhou.aliyuncs.com")

		// 超过 50MB 拦截
		rec = doReq(http.MethodPost, presignPath, service.PlatformAsyncVideo, `{"media_type":"video","filename":"huge.mp4","content_type":"video/mp4","file_size":52428801}`, nil)
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	// 6. 路由共存验证：非异步平台不误入异步 Handler（例如 OpenAI 访问不存在的 AsyncImage 任务回落原有 AsyncImage.Get -> 404）
	rec = doReq(http.MethodGet, "/v1/images/tasks/imgtask_legacy_not_in_pg", service.PlatformOpenAI, "", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Contains(t, rec.Body.String(), "async image tasks are not enabled")
}

func TestAsyncMediaGatewayHandler_ModelsEndpoint_ReturnsStandardPublicNames(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &stubGroupScopedAccountRepo{
		byGroup: map[int64][]service.Account{
			101: {
				{
					ID: 1, Name: "legacy-subset", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true,
					Credentials: map[string]any{
						"api_key": "k1",
						"model_mapping": map[string]any{
							"sdj-2.0":      "sdj-2.0",
							"sdj-2.0-fast": "sdj-2.0-fast",
						},
					},
				},
			},
			102: {
				{
					ID: 2, Name: "unmapped-full", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k2"},
				},
			},
			103: {
				{
					ID: 3, Name: "audio-full", Platform: service.PlatformAsyncAudio, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k3"},
				},
			},
			104: {
				{
					ID: 4, Name: "image-full", Platform: service.PlatformAsyncImage, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k4"},
				},
			},
			105: {
				{
					ID: 5, Name: "image-oairegbox", Platform: service.PlatformAsyncImage, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true,
					Credentials: map[string]any{"api_key": "k5"},
					Extra: map[string]any{
						service.AsyncAccountConfigExtraKey: map[string]any{
							"upstream_adapter": service.AsyncVideoUpstreamAdapterOairegbox,
						},
					},
				},
			},
		},
	}
	cfg := &config.Config{}
	coreGateway := service.NewGatewayService(repo, nil, nil, nil, nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	gwHandler := handler.NewGatewayHandler(coreGateway, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg, nil)

	queryModels := func(group *service.Group) []string {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
		gid := group.ID
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 1, GroupID: &gid, Group: group})
		gwHandler.Models(c)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.NotContains(t, rec.Body.String(), `"sdj-`, "never expose upstream sdj-* IDs to downstream")

		var resp struct {
			Object string `json:"object"`
			Data   []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, "list", resp.Object)
		ids := make([]string, 0, len(resp.Data))
		for _, item := range resp.Data {
			ids = append(ids, item.ID)
		}
		return ids
	}

	// 1. Legacy sdj-* subset account -> returns canonical seedance-2.0 & seedance-2.0-fast only
	idsSubset := queryModels(&service.Group{ID: 101, Platform: service.PlatformAsyncVideo, Status: service.StatusActive})
	require.Equal(t, []string{"seedance-2.0", "seedance-2.0-fast"}, idsSubset)

	// 2. Unmapped async_video account -> returns all 10 standard video models (no claude-*, no sdj-*)
	idsFull := queryModels(&service.Group{ID: 102, Platform: service.PlatformAsyncVideo, Status: service.StatusActive})
	require.Equal(t, service.DefaultAsyncModelIDs(service.PlatformAsyncVideo), idsFull)
	require.Contains(t, idsFull, "muse-video-2.0")

	// 3. Legacy allowlist entry "sdj-2.6" -> canonicalized to "seedance-2.6" without exposing sdj-*
	idsAllowlist := queryModels(&service.Group{
		ID:             102,
		Platform:       service.PlatformAsyncVideo,
		Status:         service.StatusActive,
		ModelAllowlist: service.GroupModelAllowlist{Enabled: true, Models: []string{"sdj-2.6", "happywan"}},
	})
	require.Equal(t, []string{"seedance-2.6", "happywan"}, idsAllowlist)

	// 4. Async audio & image groups -> adapter-isolated standard audio/image models
	require.Equal(t, []string{"seed-audio-1.5"}, queryModels(&service.Group{ID: 103, Platform: service.PlatformAsyncAudio, Status: service.StatusActive}))
	require.Equal(t, []string{"seedream-5.5"}, queryModels(&service.Group{ID: 104, Platform: service.PlatformAsyncImage, Status: service.StatusActive}))
	require.Equal(t, []string{"muse-image-2.0"}, queryModels(&service.Group{ID: 105, Platform: service.PlatformAsyncImage, Status: service.StatusActive}))
}

func TestAsyncMediaGatewayHandler_AntiLossUnpricedModelReturnsHTTP400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{balance: map[int64]float64{10: 100.0}, frozen: map[int64]float64{}}
	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{
		1: {
			ID: 1, Name: "clean-vid-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "vid-key"},
		},
	}}
	group := &service.Group{
		ID: 10, Name: "per-model-only", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
		AsyncPricingConfig: &service.AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*service.AsyncVideoPricing{
				"seedance-2.6": {
					VideoInputDurationRule: service.VideoInputDurationRuleOutputOnly,
					ResolutionPrices: map[string]service.VideoResolutionPricing{
						"720p": {WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.338)},
					},
				},
			},
		},
	}
	upstreamCalled := false
	upstream := &stubHTTPUpstream{
		fn: func(_ *http.Request) (*http.Response, error) {
			upstreamCalled = true
			return makeJSONResp(http.StatusOK, map[string]any{"task_id": "up_1", "status": "queued"}), nil
		},
	}
	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil, accRepo,
		&stubGroupRepo{groups: map[int64]*service.Group{10: group}},
		nil, nil, nil, upstream, nil,
	)
	h := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	r := gin.New()
	gid := group.ID
	r.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 99, UserID: 10, GroupID: &gid, Group: group})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10, Concurrency: 10})
		c.Next()
	})
	r.POST("/v1/videos", h.CreateVideo)

	// Unpriced 4k on seedance-2.6 -> HTTP 400 pricing_not_configured, upstream never called
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(`{"model":"seedance-2.6","prompt":"4k","resolution":"4k","duration":5}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"pricing_not_configured"`)
	require.Contains(t, rec.Body.String(), `seedance-2.6`)
	require.Contains(t, rec.Body.String(), `4k`)
	require.False(t, upstreamCalled)
}

type stubGroupScopedAccountRepo struct {
	service.AccountRepository
	byGroup map[int64][]service.Account
}

func (r *stubGroupScopedAccountRepo) ListSchedulableByGroupID(_ context.Context, groupID int64) ([]service.Account, error) {
	return append([]service.Account(nil), r.byGroup[groupID]...), nil
}

func TestAsyncMediaGatewayHandler_UnifiedVideoQueryResponseUsageAndArkDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{
		balance: map[int64]float64{10: 100.0},
		frozen:  map[int64]float64{},
	}
	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{
		1: {
			ID: 1, Name: "vid-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "vid-key"},
		},
	}}
	vidGroup := &service.Group{
		ID: 10, Name: "async-video", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
		AsyncPricingConfig: &service.AsyncGroupPricingConfig{
			VideoPricing: &service.AsyncVideoPricing{
				WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.2),
				WithVideoInputPricePerSec:    service.AsyncPricePtr(0.3),
			},
		},
	}

	var pollStatus string
	var capturedBody map[string]any
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && req.URL.Path == "/v1/videos":
				raw, _ := io.ReadAll(req.Body)
				_ = json.Unmarshal(raw, &capturedBody)
				return makeJSONResp(http.StatusOK, map[string]any{"task_id": "up_unified_1", "status": "queued"}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/up_unified_1":
				if pollStatus == "in_progress" {
					return makeJSONResp(http.StatusOK, map[string]any{
						"task_id":  "up_unified_1",
						"status":   "in_progress",
						"progress": 45,
					}), nil
				}
				return makeJSONResp(http.StatusOK, map[string]any{
					"task_id":      "up_unified_1",
					"status":       "completed",
					"progress":     100,
					"video_url":    "https://cdn.example.com/final.mp4",
					"jm_video_url": "https://cdn.example.com/jm-final.mp4",
					"usage":        map[string]any{"output_video_duration": 6.0},
				}), nil
			default:
				return makeJSONResp(http.StatusNotFound, map[string]any{"error": "not found"}), nil
			}
		},
	}

	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil, accRepo,
		&stubGroupRepo{groups: map[int64]*service.Group{10: vidGroup}},
		nil, nil, nil, upstream, nil,
	)
	asyncHandler := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	apiKeyAuth := middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
		uid := int64(10)
		if c.GetHeader("X-Test-User") == "other" {
			uid = 99
		}
		gid := vidGroup.ID
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 99, UserID: uid, GroupID: &gid, Group: vidGroup})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid, Concurrency: 10})
		c.Next()
	})
	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 10 * 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 10 * 1024 * 1024

	r := gin.New()
	routes.RegisterGatewayRoutes(r, &handler.Handlers{
		Gateway:           &handler.GatewayHandler{},
		OpenAIGateway:     &handler.OpenAIGatewayHandler{},
		AsyncImage:        handler.NewAsyncImageHandler(nil, nil),
		BatchImage:        &handler.BatchImageHandler{},
		AsyncMediaGateway: asyncHandler,
	}, apiKeyAuth, nil, nil, nil, nil, nil, cfg)

	// 1. 提交使用统一 task_type 与顶层别名，验证上游收到标准 content[] + omni_reference_task_type=auto
	req := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(`{
		"model": "seedance-2.5",
		"prompt": "sunrise",
		"task_type": "reference",
		"resolution": "720P",
		"aspect_ratio": "16:9",
		"seconds": 6
	}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "sdj-2.5", capturedBody["model"])
	require.Equal(t, "auto", capturedBody["omni_reference_task_type"])
	require.Equal(t, "720p", capturedBody["resolution"])
	require.NotContains(t, capturedBody, "task_type")
	require.NotContains(t, capturedBody, "prompt")

	var created map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	taskID, ok := created["task_id"].(string)
	require.True(t, ok)

	// 2. 进行中查询：video_count 必须为 0、billing_rule 为 output_only、artifacts 为空数组、error 为 null、completed_at 为 null
	pollStatus = "in_progress"
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/videos/"+taskID, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var inProg map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &inProg))
	require.Equal(t, "video", inProg["object"])
	require.Equal(t, "seedance-2.5", inProg["model"])
	require.Equal(t, "in_progress", inProg["status"])
	require.Equal(t, "720p", inProg["resolution"])
	require.Equal(t, "16:9", inProg["ratio"])
	require.Equal(t, float64(6), inProg["duration"])
	require.Equal(t, float64(6), inProg["seconds"])
	require.Empty(t, inProg["artifacts"])
	_, hasErrorKey := inProg["error"]
	require.True(t, hasErrorKey)
	require.Nil(t, inProg["error"])
	_, hasVideoURL := inProg["video_url"]
	require.False(t, hasVideoURL, "未完成时不应返回 video_url")
	usageInProg, ok := inProg["usage"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(0), usageInProg["video_count"], "进行中任务 video_count 必须为 0")
	require.Equal(t, service.VideoInputDurationRuleOutputOnly, usageInProg["billing_rule"])

	// 3. 完成后查询：video_count=1（jm_video 不重复计数）、artifacts 包含完整产物数组、video_url 存在
	pollStatus = "completed"
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/videos/"+taskID, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var doneResp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doneResp))
	require.Equal(t, "completed", doneResp["status"])
	require.Equal(t, "https://cdn.example.com/final.mp4", doneResp["video_url"])
	require.Equal(t, "https://cdn.example.com/jm-final.mp4", doneResp["jm_video_url"])
	require.NotNil(t, doneResp["completed_at"])
	arts, ok := doneResp["artifacts"].([]any)
	require.True(t, ok)
	require.Len(t, arts, 2)
	usageDone, ok := doneResp["usage"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(1), usageDone["video_count"], "完成后 video_count 按主视频产物计为 1")
	require.Equal(t, service.VideoInputDurationRuleOutputOnly, usageDone["billing_rule"])

	// 4. DELETE /api/v3/contents/generations/tasks/:task_id 对异步任务优雅返回 405，不误路由到 Ark；跨用户返回 403
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v3/contents/generations/tasks/"+taskID, nil))
	require.Equal(t, http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"task_cancel_not_supported"`)

	otherDelReq := httptest.NewRequest(http.MethodDelete, "/api/v3/contents/generations/tasks/"+taskID, nil)
	otherDelReq.Header.Set("X-Test-User", "other")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, otherDelReq)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

func TestAsyncMediaGatewayHandler_MuseVideo20UnifiedEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{
		balance: map[int64]float64{10: 50.0},
		frozen:  map[int64]float64{},
	}
	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{
		1: {
			ID: 1, Name: "muse-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "muse-key"},
		},
	}}
	vidGroup := &service.Group{
		ID: 10, Name: "async-video", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
		AsyncPricingConfig: &service.AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*service.AsyncVideoPricing{
				"muse-video-2.0": {
					VideoInputDurationRule: service.VideoInputDurationRuleOutputOnly,
					ResolutionPrices: map[string]service.VideoResolutionPricing{
						"720p": {
							WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.07),
							WithVideoInputPricePerSec:    service.AsyncPricePtr(0.07),
						},
					},
				},
			},
		},
	}

	var submitIdx int
	var capturedBodies []map[string]any
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && req.URL.Path == "/v1/videos":
				submitIdx++
				raw, _ := io.ReadAll(req.Body)
				var body map[string]any
				_ = json.Unmarshal(raw, &body)
				capturedBodies = append(capturedBodies, body)
				return makeJSONResp(http.StatusOK, map[string]any{
					"id":     "up_muse_" + strconv.Itoa(submitIdx),
					"status": "queued",
				}), nil
			case req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/v1/videos/up_muse_"):
				return makeJSONResp(http.StatusOK, map[string]any{
					"id":         strings.TrimPrefix(req.URL.Path, "/v1/videos/"),
					"status":     "completed",
					"progress":   100,
					"url":        "https://cdn.mai-token.com/muse-output.mp4",
					"duration":   5,
					"resolution": "720p",
				}), nil
			default:
				return makeJSONResp(http.StatusNotFound, map[string]any{"error": "not found"}), nil
			}
		},
	}

	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil, accRepo,
		&stubGroupRepo{groups: map[int64]*service.Group{10: vidGroup}},
		nil, nil, nil, upstream, nil,
	)
	asyncHandler := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	apiKeyAuth := middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
		gid := vidGroup.ID
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 99, UserID: 10, GroupID: &gid, Group: vidGroup})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10, Concurrency: 10})
		c.Next()
	})
	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 10 * 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 10 * 1024 * 1024

	r := gin.New()
	routes.RegisterGatewayRoutes(r, &handler.Handlers{
		Gateway:           &handler.GatewayHandler{},
		OpenAIGateway:     &handler.OpenAIGatewayHandler{},
		AsyncImage:        handler.NewAsyncImageHandler(nil, nil),
		BatchImage:        &handler.BatchImageHandler{},
		AsyncMediaGateway: asyncHandler,
	}, apiKeyAuth, nil, nil, nil, nil, nil, cfg)

	// 1. POST /v1/videos with content[] first/last frame + alias musevideo-2.0 -> upstream gets first_image/last_image without ratio
	req := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(`{
		"model": "musevideo-2.0",
		"content": [
			{"type": "text", "text": "首尾帧过渡"},
			{"type": "image_url", "role": "first_frame", "image_url": {"url": "https://example.com/first.jpg"}},
			{"type": "image_url", "role": "last_frame", "image_url": {"url": "https://example.com/last.jpg"}}
		],
		"resolution": "720p",
		"duration": 5,
		"ratio": "16:9"
	}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var created map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	require.Equal(t, "muse-video-2.0", created["model"])
	taskID, ok := created["task_id"].(string)
	require.True(t, ok)

	require.Len(t, capturedBodies, 1)
	require.Equal(t, "muse-video-2.0", capturedBodies[0]["model"])
	require.Equal(t, "https://example.com/first.jpg", capturedBodies[0]["first_image"])
	require.Equal(t, "https://example.com/last.jpg", capturedBodies[0]["last_image"])
	require.NotContains(t, capturedBodies[0], "ratio")
	require.NotContains(t, capturedBodies[0], "content")

	// 2. Unified query endpoints all return canonical model=muse-video-2.0 & video_url extracted from upstream "url"
	for _, queryPath := range []string{
		"/v1/videos/" + taskID,
		"/v1/video/generations/" + taskID,
		"/api/v3/contents/generations/tasks/" + taskID,
		"/v1/tasks/" + taskID,
	} {
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, queryPath, nil))
		require.Equal(t, http.StatusOK, rec.Code, queryPath+": "+rec.Body.String())
		var detail map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
		require.Equal(t, "muse-video-2.0", detail["model"], queryPath)
		require.Equal(t, "https://cdn.mai-token.com/muse-output.mp4", detail["video_url"], queryPath)
	}

	// 3. GET /v1/videos/:task_id/content redirects to delivered artifact URL
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/videos/"+taskID+"/content", nil))
	require.Equal(t, http.StatusFound, rec.Code)
	require.Equal(t, "https://cdn.mai-token.com/muse-output.mp4", rec.Header().Get("Location"))

	// 4. Compatible submit endpoints POST /v1/video/generations & POST /api/v3/contents/generations/tasks also work cleanly
	reqGen := httptest.NewRequest(http.MethodPost, "/v1/video/generations", strings.NewReader(`{
		"model": "muse_video_2.0",
		"prompt": "multimodal ref",
		"reference_images": ["https://example.com/ref.jpg"],
		"reference_videos": ["https://example.com/ref.mp4"],
		"reference_audios": ["https://example.com/ref.mp3"],
		"duration": 10,
		"ratio": "9:16"
	}`))
	reqGen.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqGen)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, capturedBodies, 2)
	require.Equal(t, []any{"https://example.com/ref.jpg"}, capturedBodies[1]["referenceImages"])
	require.Equal(t, []any{"https://example.com/ref.mp4"}, capturedBodies[1]["referenceVideos"])
	require.Equal(t, []any{"https://example.com/ref.mp3"}, capturedBodies[1]["referenceAudios"])
	require.Equal(t, "9:16", capturedBodies[1]["ratio"])

	// 4b. POST /api/v3/contents/generations/tasks is restricted to Seedance official-relay groups:
	//     muse-video-2.0 must receive HTTP 400 protocol_not_supported without leaking internal adapter names.
	reqArk := httptest.NewRequest(http.MethodPost, "/api/v3/contents/generations/tasks", strings.NewReader(`{
		"model": "muse-video-2.0",
		"content": [{"type": "text", "text": "ark compat text-to-video"}],
		"duration": 30,
		"resolution": "720p"
	}`))
	reqArk.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqArk)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	arkBodyLower := strings.ToLower(rec.Body.String())
	require.NotContains(t, arkBodyLower, "newtoken")
	require.NotContains(t, arkBodyLower, "maitoken")
	require.NotContains(t, arkBodyLower, "oairegbox")
	require.NotContains(t, arkBodyLower, "upstream_adapter")
	var arkErrResp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &arkErrResp))
	arkErrObj, ok := arkErrResp["error"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "protocol_not_supported", arkErrObj["code"])
	require.Len(t, capturedBodies, 2, "protocol_not_supported must not call upstream")

	// 5. Unsupported 21:9 ratio & >30s durations (31s / 60s) on muse-video-2.0 return HTTP 400 validation error without calling upstream
	reqBadRatio := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(`{
		"model": "muse-video-2.0",
		"prompt": "ultrawide not supported",
		"ratio": "21:9",
		"duration": 5,
		"resolution": "720p"
	}`))
	reqBadRatio.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, reqBadRatio)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	var errResp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
	errObj, ok := errResp["error"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "invalid_ratio", errObj["code"])

	for _, badDur := range []int{31, 60} {
		reqBadDur := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(
			`{"model":"muse-video-2.0","prompt":"too long","duration":`+strconv.Itoa(badDur)+`,"resolution":"720p"}`,
		))
		reqBadDur.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, reqBadDur)
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		var durErrResp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &durErrResp))
		durErrObj, ok := durErrResp["error"].(map[string]any)
		require.True(t, ok)
		require.Equal(t, "invalid_duration", durErrObj["code"])
	}
	require.Len(t, capturedBodies, 2, "invalid ratio or duration must not trigger upstream submission")
}

func TestAsyncMediaGatewayHandler_NewtokenPerTokenUsageAndLastFrame(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	gid := int64(77)
	acc := &service.Account{
		ID:          707,
		Platform:    service.PlatformAsyncVideo,
		Type:        service.AccountTypeAPIKey,
		Status:      service.StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-newtoken", "base_url": "https://api.newtoken.club"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
			},
		},
	}
	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{707: acc}}
	group := &service.Group{
		ID:             gid,
		Platform:       service.PlatformAsyncVideo,
		RateMultiplier: 1.0,
		AsyncPricingConfig: &service.AsyncGroupPricingConfig{
			VideoModelPrices: map[string]*service.AsyncVideoPricing{
				"seedance-2.5": {
					BillingMode:                            service.VideoBillingModePerToken,
					WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(70),
				},
			},
		},
	}
	groupRepo := &stubGroupRepo{groups: map[int64]*service.Group{gid: group}}
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/api/v3/contents/generations/tasks" {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(`{"id":"ultra720_gw_01"}`)),
				}, nil
			}
			if req.Method == http.MethodGet && req.URL.Path == "/api/v3/contents/generations/tasks/ultra720_gw_01" {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body: io.NopCloser(strings.NewReader(`{
						"id": "ultra720_gw_01",
						"model": "doubao-seedance-2-5-260628",
						"status": "succeeded",
						"resolution": "720p",
						"duration": 6,
						"content": {
							"video_url": "https://cdn.example.com/nt_video.mp4",
							"last_frame_url": "https://cdn.example.com/nt_last.png"
						},
						"usage": {
							"completion_tokens": 93366,
							"total_tokens": 93366
						}
					}`)),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"error":"unexpected path"}`)),
			}, nil
		},
	}
	gwSvc := service.NewAsyncMediaGatewayService(taskRepo, nil, nil, nil, accRepo, groupRepo, nil, nil, nil, upstream, nil)
	h := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 55, UserID: 42, GroupID: &gid, Group: group})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		c.Next()
	})
	r.POST("/v1/videos", h.CreateVideo)
	r.GET("/v1/videos/:request_id", h.GetVideo)
	r.GET("/api/v3/contents/generations/tasks/:task_id", h.GetVideoArkTask)

	// Submit via unified /v1/videos
	reqCreate := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(`{
		"model": "seedance-2.5",
		"prompt": "ocean sunset",
		"resolution": "720p",
		"duration": 6
	}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, reqCreate)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var createResp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &createResp))
	taskID, ok := createResp["task_id"].(string)
	require.True(t, ok)
	require.NotEmpty(t, taskID)

	// Query via /v1/videos/:request_id -> usage includes total_tokens, completion_tokens, billing_rule=per_token, video_count=1
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/videos/"+taskID, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var queryResp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &queryResp))
	require.Equal(t, "completed", queryResp["status"])
	require.Equal(t, "https://cdn.example.com/nt_video.mp4", queryResp["video_url"])
	usageObj, ok := queryResp["usage"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(93366), usageObj["total_tokens"])
	require.Equal(t, float64(93366), usageObj["completion_tokens"])
	require.Equal(t, "per_token", usageObj["billing_rule"])
	require.Equal(t, float64(1), usageObj["video_count"], "last_frame image artifact must not inflate video_count")
	require.NotContains(t, rec.Body.String(), "upstream_adapter")
	require.NotContains(t, rec.Body.String(), "newtoken")

	// Query via Ark compat route -> content.last_frame_url + usage.total_tokens present
	recArk := httptest.NewRecorder()
	r.ServeHTTP(recArk, httptest.NewRequest(http.MethodGet, "/api/v3/contents/generations/tasks/"+taskID, nil))
	require.Equal(t, http.StatusOK, recArk.Code, recArk.Body.String())
	var arkResp map[string]any
	require.NoError(t, json.Unmarshal(recArk.Body.Bytes(), &arkResp))
	contentObj, ok := arkResp["content"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "https://cdn.example.com/nt_video.mp4", contentObj["video_url"])
	require.Equal(t, "https://cdn.example.com/nt_last.png", contentObj["last_frame_url"])
	arkUsage, ok := arkResp["usage"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(93366), arkUsage["total_tokens"])
}

func TestAsyncMediaGatewayHandler_MuseImage20UnifiedEndpointsAndSyncFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{balance: map[int64]float64{10: 50.0}, frozen: map[int64]float64{}}
	accRepo := &stubAccountRepo{accounts: map[int64]*service.Account{
		31: {
			ID: 31, Name: "oai-muse-img", Platform: service.PlatformAsyncImage, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true,
			Credentials: map[string]any{"api_key": "sk-oai-muse-img"},
			Extra: map[string]any{
				service.AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       service.AsyncVideoUpstreamAdapterOairegbox,
				},
			},
		},
	}}
	group := &service.Group{
		ID: 310, Name: "async-image-oai", Platform: service.PlatformAsyncImage, Status: service.StatusActive, RateMultiplier: 1.0,
		AsyncPricingConfig: &service.AsyncGroupPricingConfig{
			ImageModelPrices: map[string]*service.AsyncImagePricing{
				"muse-image-2.0": {
					DefaultPrice: service.AsyncPricePtr(0.03),
				},
			},
		},
	}

	syncMode := false
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && req.URL.String() == "https://api.oairegbox.cc/v1/images/generations":
				if syncMode {
					return makeJSONResp(http.StatusOK, map[string]any{
						"created": 1735689600,
						"data": []map[string]any{
							{"url": "https://cdn.example.com/sync_1.png"},
							{"url": "https://cdn.example.com/sync_2.png"},
						},
					}), nil
				}
				return makeJSONResp(http.StatusOK, map[string]any{
					"id":       "oai_img_async_1",
					"status":   "queued",
					"progress": 0,
				}), nil
			case req.Method == http.MethodGet && req.URL.String() == "https://api.oairegbox.cc/v1/images/generations/oai_img_async_1":
				return makeJSONResp(http.StatusOK, map[string]any{
					"id":       "oai_img_async_1",
					"status":   "completed",
					"progress": 100,
					"data": []map[string]any{
						{"url": "https://cdn.example.com/async_1.png"},
						{"url": "https://cdn.example.com/async_2.png"},
					},
				}), nil
			default:
				return makeJSONResp(http.StatusNotFound, map[string]any{"error": "unexpected path " + req.URL.String()}), nil
			}
		},
	}

	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil, accRepo,
		&stubGroupRepo{groups: map[int64]*service.Group{310: group}},
		nil, nil, nil, upstream, nil,
	)
	h := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	r := gin.New()
	gid := group.ID
	r.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 77, UserID: 10, GroupID: &gid, Group: group})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10, Concurrency: 10})
		c.Next()
	})
	r.POST("/v1/images/tasks", h.CreateImage)
	r.POST("/v1/images/generations", h.CreateImage)
	r.POST("/v1/images/edits", h.CreateImage)
	r.GET("/v1/images/tasks/:task_id", h.GetImageTask)
	r.GET("/v1/images/:task_id/content", h.GetImageContent)
	r.GET("/v1/tasks/:task_id", h.GetTask)

	// 1. Standard async submit via /v1/images/tasks -> 202, query via /v1/images/tasks/:id & /v1/tasks/:id, content?index=1
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/images/tasks", strings.NewReader(`{"model":"muse-image-2","prompt":"studio portrait","aspect_ratio":"3:4","n":2}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	require.NotContains(t, strings.ToLower(rec.Body.String()), "oairegbox")
	var createResp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &createResp))
	require.Equal(t, "muse-image-2.0", createResp["model"])
	taskID, _ := createResp["task_id"].(string)
	require.NotEmpty(t, taskID)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/images/tasks/"+taskID, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, strings.ToLower(rec.Body.String()), "oairegbox")
	require.NotContains(t, rec.Body.String(), "upstream_adapter")
	require.Contains(t, rec.Body.String(), "https://cdn.example.com/async_2.png")

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/tasks/"+taskID, nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"status":"completed"`)

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/images/"+taskID+"/content?index=1", nil))
	require.Equal(t, http.StatusFound, rec.Code)
	require.Equal(t, "https://cdn.example.com/async_2.png", rec.Header().Get("Location"))

	// 2. Compat endpoints /v1/images/generations & /v1/images/edits with immediate sync fallback -> 202 + completed immediately
	syncMode = true
	for _, endpoint := range []string{"/v1/images/generations", "/v1/images/edits"} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, endpoint, strings.NewReader(`{"model":"muse-image-2.0","prompt":"sync edit","images":["https://files.example.com/a.png"],"n":2}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusAccepted, rec.Code, endpoint+": "+rec.Body.String())
		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, "completed", resp["status"])
		require.Equal(t, float64(100), resp["progress"])
		syncTaskID, _ := resp["task_id"].(string)

		recGet := httptest.NewRecorder()
		r.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/v1/images/tasks/"+syncTaskID, nil))
		require.Equal(t, http.StatusOK, recGet.Code, recGet.Body.String())
		require.Contains(t, recGet.Body.String(), "https://cdn.example.com/sync_1.png")
		require.Contains(t, recGet.Body.String(), "https://cdn.example.com/sync_2.png")
	}
}

type stubMultiGroupAccountRepo struct {
	service.AccountRepository
	byGroup map[int64][]service.Account
	byID    map[int64]*service.Account
}

func (r *stubMultiGroupAccountRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	a, ok := r.byID[id]
	if !ok {
		return nil, service.ErrAccountNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *stubMultiGroupAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, groupID int64, platform string) ([]service.Account, error) {
	var out []service.Account
	for _, a := range r.byGroup[groupID] {
		if a.Platform == platform && a.IsSchedulable() {
			out = append(out, a)
		}
	}
	return out, nil
}

func (r *stubMultiGroupAccountRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	var out []service.Account
	for _, a := range r.byID {
		if a.Platform == platform && a.IsSchedulable() {
			out = append(out, *a)
		}
	}
	return out, nil
}

func (r *stubMultiGroupAccountRepo) UpdateLastUsed(_ context.Context, _ int64) error { return nil }

func assertNoInternalAdapterLeak(t *testing.T, body string) {
	t.Helper()
	lower := strings.ToLower(body)
	for _, forbidden := range []string{"newtoken", "maitoken", "oairegbox", "upstream_adapter", "account_id"} {
		require.NotContains(t, lower, forbidden, "response must never leak %q: %s", forbidden, body)
	}
}

func TestAsyncMediaGatewayHandler_VolcengineOfficialProtocolDualAccessGatingAndList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{
		balance: map[int64]float64{10: 500.0, 20: 500.0},
		frozen:  map[int64]float64{},
	}

	ntAcc := service.Account{
		ID: 801, Name: "seedance-official-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 10,
		Credentials: map[string]any{"api_key": "sk-nt-801", "base_url": "https://official.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
			},
		},
	}
	defaultAcc := service.Account{
		ID: 802, Name: "default-relay-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 1,
		Credentials: map[string]any{"api_key": "sk-default-802", "base_url": "https://default.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterDefault,
			},
		},
	}
	oaiAcc := service.Account{
		ID: 803, Name: "muse-relay-acc", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 1,
		Credentials: map[string]any{"api_key": "sk-muse-803", "base_url": "https://muse.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterOairegbox,
			},
		},
	}

	accRepo := &stubMultiGroupAccountRepo{
		byGroup: map[int64][]service.Account{
			100: {ntAcc},             // Seedance 官转分组
			200: {defaultAcc},        // 普通默认视频分组
			300: {oaiAcc},            // Muse 视频分组
			400: {defaultAcc, ntAcc}, // 混合分组（default 优先级更高，官转优先级更低）
		},
		byID: map[int64]*service.Account{
			801: &ntAcc,
			802: &defaultAcc,
			803: &oaiAcc,
		},
	}

	perTokenPricing := &service.AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*service.AsyncVideoPricing{
			"seedance-2.6": {
				BillingMode:                            service.VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(50),
			},
			"seedance-2.6-flash": {
				BillingMode:                            service.VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(30),
			},
			"seedance-2.5": {
				BillingMode:                            service.VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(70),
			},
			"muse-video-2.0": {
				WithoutVideoInputPricePerSec: service.AsyncPricePtr(0.07),
			},
		},
	}
	groups := map[int64]*service.Group{
		100: {
			ID: 100, Name: "Seedance-官转", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
			ModelAllowlist:     service.GroupModelAllowlist{Enabled: true, Models: []string{"seedance-2.6", "seedance-2.6-flash", "seedance-2.5"}},
			AsyncPricingConfig: perTokenPricing,
		},
		200: {
			ID: 200, Name: "Seedance-普通", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
			AsyncPricingConfig: perTokenPricing,
		},
		300: {
			ID: 300, Name: "Muse-视频", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
			AsyncPricingConfig: perTokenPricing,
		},
		400: {
			ID: 400, Name: "Seedance-混合", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0,
			AsyncPricingConfig: perTokenPricing,
		},
	}

	var mu sync.Mutex
	var upstreamSeq int
	var upstreamCalls []string
	pollStateByUpID := map[string]int{}
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			defer mu.Unlock()
			upstreamCalls = append(upstreamCalls, req.Method+" "+req.URL.String())
			switch {
			case req.Method == http.MethodPost && req.URL.Host == "official.example.com" && req.URL.Path == "/api/v3/contents/generations/tasks":
				upstreamSeq++
				upID := "cgt_up_" + strconv.Itoa(upstreamSeq)
				return makeJSONResp(http.StatusOK, map[string]any{"id": upID, "status": "queued"}), nil
			case req.Method == http.MethodGet && req.URL.Host == "official.example.com" && strings.HasPrefix(req.URL.Path, "/api/v3/contents/generations/tasks/"):
				upID := strings.TrimPrefix(req.URL.Path, "/api/v3/contents/generations/tasks/")
				pollStateByUpID[upID]++
				if upID == "cgt_up_2" && pollStateByUpID[upID] == 1 {
					return makeJSONResp(http.StatusOK, map[string]any{
						"id":         upID,
						"status":     "processing",
						"progress":   45,
						"resolution": "720p",
						"duration":   5,
					}), nil
				}
				return makeJSONResp(http.StatusOK, map[string]any{
					"id":         upID,
					"status":     "succeeded",
					"progress":   100,
					"resolution": "720p",
					"duration":   5,
					"content": map[string]any{
						"video_url":      "https://cdn.example.com/" + upID + ".mp4",
						"last_frame_url": "https://cdn.example.com/" + upID + "_last.png",
					},
					"usage": map[string]any{
						"completion_tokens": 100000,
						"total_tokens":      100000,
					},
				}), nil
			case req.Method == http.MethodPost && req.URL.Host == "default.example.com" && req.URL.Path == "/v1/videos":
				upstreamSeq++
				return makeJSONResp(http.StatusOK, map[string]any{"task_id": "def_up_" + strconv.Itoa(upstreamSeq), "status": "queued"}), nil
			default:
				return makeJSONResp(http.StatusNotFound, map[string]any{"error": "unexpected " + req.URL.String()}), nil
			}
		},
	}

	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil, accRepo,
		&stubGroupRepo{groups: groups},
		nil, nil, nil, upstream, nil,
	)
	asyncHandler := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	apiKeyAuth := middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
		gid, _ := strconv.ParseInt(c.GetHeader("X-Test-Group"), 10, 64)
		if gid == 0 {
			gid = 100
		}
		uid, _ := strconv.ParseInt(c.GetHeader("X-Test-User"), 10, 64)
		if uid == 0 {
			uid = 10
		}
		grp := groups[gid]
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 700 + uid, UserID: uid, GroupID: &gid, Group: grp})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid, Concurrency: 10})
		c.Next()
	})
	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 10 * 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 10 * 1024 * 1024

	r := gin.New()
	routes.RegisterGatewayRoutes(r, &handler.Handlers{
		Gateway:           &handler.GatewayHandler{},
		OpenAIGateway:     &handler.OpenAIGatewayHandler{},
		AsyncImage:        handler.NewAsyncImageHandler(nil, nil),
		BatchImage:        &handler.BatchImageHandler{},
		AsyncMediaGateway: asyncHandler,
	}, apiKeyAuth, nil, nil, nil, nil, nil, cfg)

	doReq := func(method, target string, groupID, userID int64, body string) *httptest.ResponseRecorder {
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, reader)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Group", strconv.FormatInt(groupID, 10))
		req.Header.Set("X-Test-User", strconv.FormatInt(userID, 10))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. 同一官转账号通过统一协议 POST /v1/videos 提交 -> 查询 -> 按 Token 结算（100,000 tokens * 50/1M = 5.0）
	rec := doReq(http.MethodPost, "/v1/videos", 100, 10, `{"model":"seedance-2.6","prompt":"unified flow","resolution":"720p","duration":5}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assertNoInternalAdapterLeak(t, rec.Body.String())
	var unifiedCreated map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unifiedCreated))
	unifiedTaskID, _ := unifiedCreated["task_id"].(string)
	require.Equal(t, "seedance-2.6", unifiedCreated["model"])

	rec = doReq(http.MethodGet, "/v1/videos/"+unifiedTaskID, 100, 10, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assertNoInternalAdapterLeak(t, rec.Body.String())
	var unifiedDetail map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unifiedDetail))
	require.Equal(t, "completed", unifiedDetail["status"])
	unifiedUsage, ok := unifiedDetail["usage"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(100000), unifiedUsage["total_tokens"])
	require.Equal(t, float64(100000), unifiedUsage["completion_tokens"])
	require.InDelta(t, 495.0, billingRepo.balance[10], 1e-6)

	// 2. 同一官转账号通过火山官方协议 POST /api/v3/contents/generations/tasks 传 doubao-seedance-2-5-260628（白名单放行）
	//    -> 查询依次经过 running -> succeeded -> 按 Token 结算（100,000 tokens * 70/1M = 7.0）
	rec = doReq(http.MethodPost, "/api/v3/contents/generations/tasks", 100, 10, `{
		"model": "doubao-seedance-2-5-260628",
		"content": [{"type": "text", "text": "volc official flow"}],
		"resolution": "720p",
		"duration": 5
	}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assertNoInternalAdapterLeak(t, rec.Body.String())
	var arkCreated map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &arkCreated))
	arkTaskID, _ := arkCreated["id"].(string)
	require.Equal(t, arkTaskID, arkCreated["task_id"])
	require.Equal(t, "seedance-2.5", arkCreated["model"])
	require.Equal(t, "queued", arkCreated["status"])

	// 首次轮询：processing -> 对外统一为 running
	rec = doReq(http.MethodGet, "/api/v3/contents/generations/tasks/"+arkTaskID, 100, 10, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assertNoInternalAdapterLeak(t, rec.Body.String())
	var arkRunning map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &arkRunning))
	require.Equal(t, "running", arkRunning["status"])

	// 二次轮询：succeeded + content.video_url + content.last_frame_url + usage.total_tokens/completion_tokens
	rec = doReq(http.MethodGet, "/api/v3/contents/generations/tasks/"+arkTaskID, 100, 10, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assertNoInternalAdapterLeak(t, rec.Body.String())
	var arkDone map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &arkDone))
	require.Equal(t, "succeeded", arkDone["status"])
	require.Equal(t, "seedance-2.5", arkDone["model"])
	arkContent, ok := arkDone["content"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "https://cdn.example.com/cgt_up_2.mp4", arkContent["video_url"])
	require.Equal(t, "https://cdn.example.com/cgt_up_2_last.png", arkContent["last_frame_url"])
	arkUsage, ok := arkDone["usage"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(100000), arkUsage["total_tokens"])
	require.Equal(t, float64(100000), arkUsage["completion_tokens"])
	require.InDelta(t, 488.0, billingRepo.balance[10], 1e-6)

	// 3. 非官转分组（普通 default 分组 200、Muse 分组 300）调用火山官方协议（含全部前缀别名）返回 400 protocol_not_supported 且零内部词泄露
	for _, prefix := range []string{"/api/v3", "/v3", "/v1", ""} {
		recDef := doReq(http.MethodPost, prefix+"/contents/generations/tasks", 200, 10, `{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"blocked"}],"resolution":"720p"}`)
		require.Equal(t, http.StatusBadRequest, recDef.Code, prefix+": "+recDef.Body.String())
		assertNoInternalAdapterLeak(t, recDef.Body.String())
		require.Contains(t, recDef.Body.String(), `"protocol_not_supported"`)

		recMuse := doReq(http.MethodPost, prefix+"/contents/generations/tasks", 300, 10, `{"model":"muse-video-2.0","content":[{"type":"text","text":"blocked"}],"resolution":"720p"}`)
		require.Equal(t, http.StatusBadRequest, recMuse.Code, prefix+": "+recMuse.Body.String())
		assertNoInternalAdapterLeak(t, recMuse.Body.String())
		require.Contains(t, recMuse.Body.String(), `"protocol_not_supported"`)
	}
	// 普通 default 分组调用统一协议 POST /v1/videos 仍正常走 default 上游
	recDefUnified := doReq(http.MethodPost, "/v1/videos", 200, 10, `{"model":"seedance-2.6","prompt":"ok on default","resolution":"720p","duration":5}`)
	require.Equal(t, http.StatusOK, recDefUnified.Code, recDefUnified.Body.String())
	require.Contains(t, upstreamCalls[len(upstreamCalls)-1], "https://default.example.com/v1/videos")

	// 4. 混合分组 400（同时含高优 default 与低优 official 账号）调 POST /api/v3/contents/generations/tasks 精准路由到 official 账号
	recMixed := doReq(http.MethodPost, "/api/v3/contents/generations/tasks", 400, 10, `{"model":"doubao-seedance-2-6-flash-261215","content":[{"type":"text","text":"mixed group"}],"resolution":"720p"}`)
	require.Equal(t, http.StatusOK, recMixed.Code, recMixed.Body.String())
	assertNoInternalAdapterLeak(t, recMixed.Body.String())
	require.Equal(t, "POST https://official.example.com/api/v3/contents/generations/tasks", upstreamCalls[len(upstreamCalls)-1])

	// 5. 准备额外任务用于 GET /api/v3/contents/generations/tasks 列表分页、状态筛选、模型筛选、媒体类型与用户隔离测试
	_, err := taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID: "task_u10_running", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo,
		Model: "seedance-2.6-flash", UserID: 10, Status: service.AsyncTaskStatusInProgress, Progress: 50,
		RequestSummary: map[string]any{"resolution": "720p", "ratio": "16:9", "upstream_adapter": service.AsyncVideoUpstreamAdapterNewtoken},
	})
	require.NoError(t, err)
	_, err = taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID: "task_u10_failed", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo,
		Model: "seedance-2.6", UserID: 10, Status: service.AsyncTaskStatusFailed, ErrorCode: "upstream_failed", ErrorMessage: "generation failed",
		RequestSummary: map[string]any{"resolution": "1080p", "ratio": "16:9"},
	})
	require.NoError(t, err)
	_, err = taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID: "task_u10_audio_should_hide", MediaType: service.AsyncMediaTypeAudio, Platform: service.PlatformAsyncAudio,
		Model: "seed-audio-1.5", UserID: 10, Status: service.AsyncTaskStatusCompleted,
	})
	require.NoError(t, err)
	_, err = taskRepo.Create(context.Background(), &service.AsyncMediaTask{
		TaskID: "task_u20_other_user", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo,
		Model: "seedance-2.6", UserID: 20, Status: service.AsyncTaskStatusCompleted,
	})
	require.NoError(t, err)

	// 5a. 全部 4 个前缀别名都支持列表查询，默认 page_num=1, page_size=10，且严格用户隔离与媒体类型隔离
	for _, prefix := range []string{"/api/v3", "/v3", "/v1", ""} {
		recList := doReq(http.MethodGet, prefix+"/contents/generations/tasks", 100, 10, "")
		require.Equal(t, http.StatusOK, recList.Code, prefix+": "+recList.Body.String())
		assertNoInternalAdapterLeak(t, recList.Body.String())
		require.NotContains(t, recList.Body.String(), "task_u20_other_user")
		require.NotContains(t, recList.Body.String(), "task_u10_audio_should_hide")
		var listResp struct {
			Items    []map[string]any `json:"items"`
			Total    int64            `json:"total"`
			PageNum  int              `json:"page_num"`
			PageSize int              `json:"page_size"`
		}
		require.NoError(t, json.Unmarshal(recList.Body.Bytes(), &listResp))
		require.Equal(t, int64(6), listResp.Total)
		require.Equal(t, 1, listResp.PageNum)
		require.Equal(t, 10, listResp.PageSize)
		require.Len(t, listResp.Items, 6)
	}

	// 5b. 分页参数：page_num=2&page_size=2 以及 page_size>100 上限钳位到 100
	recPage2 := doReq(http.MethodGet, "/api/v3/contents/generations/tasks?page_num=2&page_size=2", 100, 10, "")
	require.Equal(t, http.StatusOK, recPage2.Code, recPage2.Body.String())
	var page2Resp struct {
		Items    []map[string]any `json:"items"`
		Total    int64            `json:"total"`
		PageNum  int              `json:"page_num"`
		PageSize int              `json:"page_size"`
	}
	require.NoError(t, json.Unmarshal(recPage2.Body.Bytes(), &page2Resp))
	require.Equal(t, int64(6), page2Resp.Total)
	require.Equal(t, 2, page2Resp.PageNum)
	require.Equal(t, 2, page2Resp.PageSize)
	require.Len(t, page2Resp.Items, 2)

	recClamped := doReq(http.MethodGet, "/api/v3/contents/generations/tasks?page_num=0&page_size=250", 100, 10, "")
	require.Equal(t, http.StatusOK, recClamped.Code, recClamped.Body.String())
	var clampedResp map[string]any
	require.NoError(t, json.Unmarshal(recClamped.Body.Bytes(), &clampedResp))
	require.Equal(t, float64(1), clampedResp["page_num"])
	require.Equal(t, float64(100), clampedResp["page_size"])

	// 5c. 状态筛选：filter[Status]=running / processing / in_progress -> 命中 running；filter.status=succeeded / status=failed；非法状态返回 400
	for _, query := range []string{"filter[Status]=running", "filter.status=processing", "status=in_progress"} {
		recRun := doReq(http.MethodGet, "/api/v3/contents/generations/tasks?"+query, 100, 10, "")
		require.Equal(t, http.StatusOK, recRun.Code, query+": "+recRun.Body.String())
		var runResp struct {
			Items []map[string]any `json:"items"`
			Total int64            `json:"total"`
		}
		require.NoError(t, json.Unmarshal(recRun.Body.Bytes(), &runResp))
		require.Equal(t, int64(1), runResp.Total, query)
		require.Equal(t, "task_u10_running", runResp.Items[0]["id"])
		require.Equal(t, "running", runResp.Items[0]["status"])
	}

	recSucc := doReq(http.MethodGet, "/api/v3/contents/generations/tasks?filter[Status]=succeeded", 100, 10, "")
	require.Equal(t, http.StatusOK, recSucc.Code, recSucc.Body.String())
	var succResp struct {
		Items []map[string]any `json:"items"`
		Total int64            `json:"total"`
	}
	require.NoError(t, json.Unmarshal(recSucc.Body.Bytes(), &succResp))
	require.Equal(t, int64(2), succResp.Total)
	for _, item := range succResp.Items {
		require.Equal(t, "succeeded", item["status"])
		usageObj, ok := item["usage"].(map[string]any)
		require.True(t, ok)
		require.Equal(t, float64(100000), usageObj["total_tokens"])
		require.Equal(t, float64(100000), usageObj["completion_tokens"])
	}

	recBadStatus := doReq(http.MethodGet, "/api/v3/contents/generations/tasks?filter[Status]=unknown", 100, 10, "")
	require.Equal(t, http.StatusBadRequest, recBadStatus.Code, recBadStatus.Body.String())
	require.Contains(t, recBadStatus.Body.String(), `"invalid_status"`)

	// 5d. 模型筛选：filter[Model]=doubao-seedance-2-6-261215 归一化为 seedance-2.6，精确匹配且不混入 seedance-2.6-flash
	for _, query := range []string{"filter[Model]=doubao-seedance-2-6-261215", "filter.model=seedance-2.6", "model=doubao-seedance-2-6-261215"} {
		recMod := doReq(http.MethodGet, "/api/v3/contents/generations/tasks?"+query, 100, 10, "")
		require.Equal(t, http.StatusOK, recMod.Code, query+": "+recMod.Body.String())
		var modResp struct {
			Items []map[string]any `json:"items"`
			Total int64            `json:"total"`
		}
		require.NoError(t, json.Unmarshal(recMod.Body.Bytes(), &modResp))
		require.Equal(t, int64(3), modResp.Total, query)
		for _, item := range modResp.Items {
			require.Equal(t, "seedance-2.6", item["model"], query)
		}
	}

	// 5e. 用户 20 只能看到自己的 1 条任务，严禁越权看到用户 10 的任务
	recU20 := doReq(http.MethodGet, "/api/v3/contents/generations/tasks", 100, 20, "")
	require.Equal(t, http.StatusOK, recU20.Code, recU20.Body.String())
	var u20Resp struct {
		Items []map[string]any `json:"items"`
		Total int64            `json:"total"`
	}
	require.NoError(t, json.Unmarshal(recU20.Body.Bytes(), &u20Resp))
	require.Equal(t, int64(1), u20Resp.Total)
	require.Equal(t, "task_u20_other_user", u20Resp.Items[0]["id"])
}

func TestAsyncMediaGatewayHandler_AccountModelResolutionsEnforcementAndRouting(t *testing.T) {
	gin.SetMode(gin.TestMode)

	taskRepo := newStubTaskRepo()
	billingRepo := &stubBillingRepo{
		balance: map[int64]float64{10: 500.0},
		frozen:  map[int64]float64{},
	}

	singleAcc := service.Account{
		ID: 901, Name: "single-720-only", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 1,
		Credentials: map[string]any{"api_key": "sk-single", "base_url": "https://single.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
				"model_resolutions": map[string]any{
					"seedance-2.6":       []string{"720p"},
					"seedance-2.5":       []string{"720p"},
					"seedance-2.6-flash": []string{"720p", "1080p"},
				},
			},
		},
	}
	splitAccA := service.Account{
		ID: 902, Name: "split-a-720", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 1,
		Credentials: map[string]any{"api_key": "sk-split-a", "base_url": "https://split-a.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
				"model_resolutions": map[string]any{
					"seedance-2.5":       []string{"720p"},
					"seedance-2.6-flash": []string{"480p", "720p"},
				},
			},
		},
	}
	splitAccB := service.Account{
		ID: 903, Name: "split-b-1080-4k", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 5,
		Credentials: map[string]any{"api_key": "sk-split-b", "base_url": "https://split-b.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
				"model_resolutions": map[string]any{
					"seedance-2.5":       []string{"1080p", "4k"},
					"seedance-2.6-flash": []string{"1080p"},
				},
			},
		},
	}
	mixedDefaultAcc := service.Account{
		ID: 904, Name: "mixed-default-4k", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 1,
		Credentials: map[string]any{"api_key": "sk-mixed-def", "base_url": "https://mixed-def.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterDefault,
				"model_resolutions": map[string]any{
					"seedance-2.6": []string{"720p", "1080p", "4k"},
				},
			},
		},
	}
	mixedNewtokenAcc := service.Account{
		ID: 905, Name: "mixed-official-720", Platform: service.PlatformAsyncVideo, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Priority: 5,
		Credentials: map[string]any{"api_key": "sk-mixed-nt", "base_url": "https://mixed-nt.example.com"},
		Extra: map[string]any{
			service.AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": service.AsyncArtifactDeliveryPassthrough,
				"upstream_adapter":       service.AsyncVideoUpstreamAdapterNewtoken,
				"model_resolutions": map[string]any{
					"seedance-2.6": []string{"720p"},
				},
			},
		},
	}

	accRepo := &stubMultiGroupAccountRepo{
		byGroup: map[int64][]service.Account{
			501: {singleAcc},
			502: {splitAccA, splitAccB},
			503: {mixedDefaultAcc, mixedNewtokenAcc},
		},
		byID: map[int64]*service.Account{
			901: &singleAcc,
			902: &splitAccA,
			903: &splitAccB,
			904: &mixedDefaultAcc,
			905: &mixedNewtokenAcc,
		},
	}

	pricing := &service.AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*service.AsyncVideoPricing{
			"seedance-2.6": {
				BillingMode:                            service.VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(50),
			},
			"seedance-2.5": {
				BillingMode:                            service.VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(70),
			},
			"seedance-2.6-flash": {
				BillingMode:                            service.VideoBillingModePerToken,
				WithoutVideoInputPricePerMillionTokens: service.AsyncPricePtr(40),
			},
		},
	}
	groups := map[int64]*service.Group{
		501: {ID: 501, Name: "single-720", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0, AsyncPricingConfig: pricing},
		502: {ID: 502, Name: "split-res", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0, AsyncPricingConfig: pricing},
		503: {ID: 503, Name: "mixed-adapter", Platform: service.PlatformAsyncVideo, Status: service.StatusActive, RateMultiplier: 1.0, AsyncPricingConfig: pricing},
	}

	var mu sync.Mutex
	var upstreamCalls []string
	upstream := &stubHTTPUpstream{
		fn: func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			defer mu.Unlock()
			upstreamCalls = append(upstreamCalls, req.Method+" "+req.URL.String())
			return makeJSONResp(http.StatusOK, map[string]any{
				"id":     "up_res_" + strconv.Itoa(len(upstreamCalls)),
				"status": "queued",
			}), nil
		},
	}

	gwSvc := service.NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil, accRepo,
		&stubGroupRepo{groups: groups},
		nil, nil, nil, upstream, nil,
	)
	asyncHandler := handler.NewAsyncMediaGatewayHandler(gwSvc, nil, nil)

	apiKeyAuth := middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
		gid, _ := strconv.ParseInt(c.GetHeader("X-Test-Group"), 10, 64)
		grp := groups[gid]
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 710, UserID: 10, GroupID: &gid, Group: grp})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10, Concurrency: 10})
		c.Next()
	})
	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 10 * 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 10 * 1024 * 1024

	r := gin.New()
	routes.RegisterGatewayRoutes(r, &handler.Handlers{
		Gateway:           &handler.GatewayHandler{},
		OpenAIGateway:     &handler.OpenAIGatewayHandler{},
		AsyncImage:        handler.NewAsyncImageHandler(nil, nil),
		BatchImage:        &handler.BatchImageHandler{},
		AsyncMediaGateway: asyncHandler,
	}, apiKeyAuth, nil, nil, nil, nil, nil, cfg)

	doPost := func(path string, groupID int64, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Group", strconv.FormatInt(groupID, 10))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	assertRejectedResolution := func(t *testing.T, rec *httptest.ResponseRecorder, expectedSupport string) {
		t.Helper()
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		assertNoInternalAdapterLeak(t, rec.Body.String())
		require.NotContains(t, rec.Body.String(), "账号")
		var errResp struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
		require.Equal(t, "invalid_resolution", errResp.Error.Code)
		require.Contains(t, errResp.Error.Message, "该分组不支持此分辨率")
		if expectedSupport != "" {
			require.Contains(t, errResp.Error.Message, expectedSupport)
		}
	}

	// 1. Group 501 (720p only): 720p succeeds on /v1/videos, /v1/video/generations, and /api/v3/contents/generations/tasks
	for _, ep := range []string{"/v1/videos", "/v1/video/generations", "/api/v3/contents/generations/tasks"} {
		rec := doPost(ep, 501, `{"model":"seedance-2.6","content":[{"type":"text","text":"ok 720p"}],"resolution":"720p","duration":5}`)
		require.Equal(t, http.StatusOK, rec.Code, ep+": "+rec.Body.String())
	}
	balAfterOK := billingRepo.balance[10]
	frozenAfterOK := billingRepo.frozen[10]
	callsAfterOK := len(upstreamCalls)

	// 1b. Group 501 rejects 1080p and 4k on all endpoints, plus seedance-2.5 draft=true (480p), with 0 balance change and 0 upstream calls
	for _, tc := range []struct {
		ep   string
		body string
	}{
		{"/v1/videos", `{"model":"seedance-2.6","prompt":"no 1080p","resolution":"1080p","duration":5}`},
		{"/v1/video/generations", `{"model":"seedance-2.6","prompt":"no 4k","resolution":"4k","duration":5}`},
		{"/api/v3/contents/generations/tasks", `{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"no 1080p"}],"resolution":"1080p","duration":5}`},
		{"/api/v3/contents/generations/tasks", `{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"no 4k"}],"resolution":"4k","duration":5}`},
		{"/v1/videos", `{"model":"seedance-2.5","prompt":"draft","draft":true,"duration":5}`},
		{"/api/v3/contents/generations/tasks", `{"model":"doubao-seedance-2-5-260628","content":[{"type":"text","text":"draft"}],"draft":true,"duration":5}`},
	} {
		rec := doPost(tc.ep, 501, tc.body)
		assertRejectedResolution(t, rec, "720p")
		require.InDelta(t, balAfterOK, billingRepo.balance[10], 1e-8)
		require.InDelta(t, frozenAfterOK, billingRepo.frozen[10], 1e-8)
		require.Equal(t, callsAfterOK, len(upstreamCalls))
	}

	// 2. Group 502 (Acc A=720p, Acc B=1080p/4k): 720p hits A, 1080p hits B, 480p rejected with union "720p, 1080p, 4k"
	recA := doPost("/v1/videos", 502, `{"model":"seedance-2.5","prompt":"hit A","resolution":"720p","duration":5}`)
	require.Equal(t, http.StatusOK, recA.Code, recA.Body.String())
	require.Contains(t, upstreamCalls[len(upstreamCalls)-1], "https://split-a.example.com/")

	recB := doPost("/api/v3/contents/generations/tasks", 502, `{"model":"doubao-seedance-2-5-260628","content":[{"type":"text","text":"hit B"}],"resolution":"1080p","duration":5}`)
	require.Equal(t, http.StatusOK, recB.Code, recB.Body.String())
	require.Contains(t, upstreamCalls[len(upstreamCalls)-1], "https://split-b.example.com/")

	balBefore480 := billingRepo.balance[10]
	callsBefore480 := len(upstreamCalls)
	rec480 := doPost("/api/v3/contents/generations/tasks", 502, `{"model":"doubao-seedance-2-5-260628","content":[{"type":"text","text":"reject 480"}],"resolution":"480p","duration":5}`)
	assertRejectedResolution(t, rec480, "720p, 1080p, 4k")
	require.InDelta(t, balBefore480, billingRepo.balance[10], 1e-8)
	require.Equal(t, callsBefore480, len(upstreamCalls))

	// 3. Group 503 (mixed: default has 4k, official only 720p):
	//    Volc official endpoint requesting 4k returns 400 "该分组不支持此分辨率" (0 upstream calls, 0 balance change)
	balBeforeMixed := billingRepo.balance[10]
	callsBeforeMixed := len(upstreamCalls)
	recMixed4k := doPost("/api/v3/contents/generations/tasks", 503, `{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"mixed 4k"}],"resolution":"4k","duration":5}`)
	assertRejectedResolution(t, recMixed4k, "720p")
	require.InDelta(t, balBeforeMixed, billingRepo.balance[10], 1e-8)
	require.Equal(t, callsBeforeMixed, len(upstreamCalls))

	//    Unified /v1/videos requesting 4k on group 503 routes to default account and succeeds
	recMixedUnified := doPost("/v1/videos", 503, `{"model":"seedance-2.6","prompt":"mixed unified 4k","resolution":"4k","duration":5}`)
	require.Equal(t, http.StatusOK, recMixedUnified.Code, recMixedUnified.Body.String())
	require.Contains(t, upstreamCalls[len(upstreamCalls)-1], "https://mixed-def.example.com/v1/videos")

	// 4. seedance-2.6-flash 480p:
	//    - Group 502 (Acc A enables 480p/720p on seedance-2.6-flash): succeeds on both /v1/videos and /api/v3/contents/generations/tasks
	for _, tc := range []struct {
		ep   string
		body string
	}{
		{"/v1/videos", `{"model":"seedance-2.6-flash","prompt":"flash 480p unified","resolution":"480p","duration":5}`},
		{"/v1/videos", `{"model":"sdj-2.6-flash","prompt":"flash 480p alias","resolution":"480p","duration":5}`},
		{"/api/v3/contents/generations/tasks", `{"model":"doubao-seedance-2-6-flash-261215","content":[{"type":"text","text":"flash 480p official"}],"resolution":"480p","duration":5}`},
	} {
		rec := doPost(tc.ep, 502, tc.body)
		require.Equal(t, http.StatusOK, rec.Code, tc.ep+": "+rec.Body.String())
		require.Contains(t, upstreamCalls[len(upstreamCalls)-1], "https://split-a.example.com/")
	}

	//    - Group 501 (disables 480p on seedance-2.6-flash, only allows 720p/1080p): rejects 480p on both endpoints with 0 balance change and 0 upstream calls
	balBeforeFlash480Reject := billingRepo.balance[10]
	frozenBeforeFlash480Reject := billingRepo.frozen[10]
	callsBeforeFlash480Reject := len(upstreamCalls)
	for _, tc := range []struct {
		ep   string
		body string
	}{
		{"/v1/videos", `{"model":"seedance-2.6-flash","prompt":"flash 480p blocked","resolution":"480p","duration":5}`},
		{"/api/v3/contents/generations/tasks", `{"model":"doubao-seedance-2-6-flash-261215","content":[{"type":"text","text":"flash 480p blocked"}],"resolution":"480p","duration":5}`},
	} {
		rec := doPost(tc.ep, 501, tc.body)
		assertRejectedResolution(t, rec, "720p, 1080p")
		require.InDelta(t, balBeforeFlash480Reject, billingRepo.balance[10], 1e-8)
		require.InDelta(t, frozenBeforeFlash480Reject, billingRepo.frozen[10], 1e-8)
		require.Equal(t, callsBeforeFlash480Reject, len(upstreamCalls))
	}
}

func TestAsyncMediaGatewayHandler_PresignDirectUploadToggle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		rawBucket   = "gw-secret-bucket-999"
		rawEndpoint = "https://oss-cn-hangzhou.aliyuncs.com"
		rawAK       = "LTAI5tGWSecretAK999"
		rawSK       = "GWSecretKeyVal999"
		rawRoleARN  = "acs:ram::1234567890123456:role/gw-upload-role"
	)

	settingRepo := &stubSettingRepo{data: map[string]string{}}
	settingsCfg := &config.Config{}
	settingsCfg.Totp.EncryptionKeyConfigured = true
	settingsSvc := service.NewAsyncMediaSettingsService(settingRepo, &stubEncryptor{}, settingsCfg)

	// 1. OSSEnabled=true 且 OSSDirectUploadEnabled=false（默认关闭）。
	_, err := settingsSvc.Update(context.Background(), service.UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: service.AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     false,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                rawEndpoint,
		OSSBucket:                  rawBucket,
		OSSAccessKeyID:             rawAK,
		OSSAccessKeySecret:         rawSK,
		OSSSTSRoleARN:              rawRoleARN,
		OSSCustomDomain:            "https://cdn.example.com",
		OSSMaxUploadBytes:          service.AsyncMediaMaxUploadBytes,
	})
	require.NoError(t, err)

	ossSvc := service.NewAliyunOSSDirectService(settingsSvc)
	stsCalls := 0
	ossCalls := 0
	ossSvc.SetSTSHTTPClient(&http.Client{
		Transport: stubRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			stsCalls++
			t.Fatalf("STS must not be invoked when oss_direct_upload_enabled is false")
			return nil, nil
		}),
	})
	ossSvc.SetOSSHTTPClient(&http.Client{
		Transport: stubRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			ossCalls++
			t.Fatalf("OSS must not be invoked when oss_direct_upload_enabled is false")
			return nil, nil
		}),
	})

	asyncGatewayHandler := handler.NewAsyncMediaGatewayHandler(nil, ossSvc, nil)
	apiKeyAuth := middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
		gid := int64(10)
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{
			ID:      99,
			UserID:  10,
			GroupID: &gid,
			Group:   &service.Group{ID: 10, Platform: service.PlatformAsyncVideo, Status: service.StatusActive},
		})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10, Concurrency: 10})
		c.Next()
	})

	cfg := &config.Config{}
	cfg.Gateway.MaxBodySize = 10 * 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 10 * 1024 * 1024

	r := gin.New()
	handlers := &handler.Handlers{
		Gateway:           &handler.GatewayHandler{},
		OpenAIGateway:     &handler.OpenAIGatewayHandler{},
		AsyncImage:        handler.NewAsyncImageHandler(nil, nil),
		BatchImage:        &handler.BatchImageHandler{},
		AsyncMediaGateway: asyncGatewayHandler,
	}
	routes.RegisterGatewayRoutes(r, handlers, apiKeyAuth, nil, nil, nil, nil, nil, cfg)

	doPresign := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"media_type":"video","filename":"ref.mp4","content_type":"video/mp4","file_size":1048576}`))
		req.Header.Set("Authorization", "Bearer sk-sub2api-test")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 关闭时：/v1/media/upload-presign 与 /v1/uploads/presign 均返回 403，不触发 STS/OSS 且零配置泄露。
	for _, presignPath := range []string{"/v1/media/upload-presign", "/v1/uploads/presign"} {
		rec := doPresign(presignPath)
		require.Equal(t, http.StatusForbidden, rec.Code, presignPath+": "+rec.Body.String())

		var errResp struct {
			Error struct {
				Type    string `json:"type"`
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errResp))
		require.Equal(t, "permission_error", errResp.Error.Type)
		require.Equal(t, "ASYNC_MEDIA_DIRECT_UPLOAD_DISABLED", errResp.Error.Code)
		require.Equal(t, "reference media direct upload is disabled; please provide a publicly accessible HTTP/HTTPS URL instead", errResp.Error.Message)

		bodyStr := rec.Body.String()
		for _, secret := range []string{rawBucket, rawEndpoint, "oss-cn-hangzhou.aliyuncs.com", rawAK, rawSK, rawRoleARN} {
			require.NotContains(t, bodyStr, secret)
		}
	}
	require.Equal(t, 0, stsCalls)
	require.Equal(t, 0, ossCalls)

	// 2. 开启 OSSDirectUploadEnabled=true（清空 RoleARN 走直接签名便于测试）：两条路由均正常返回 200。
	_, err = settingsSvc.Update(context.Background(), service.UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: service.AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSDirectUploadEnabled:     true,
		OSSRegion:                  "cn-hangzhou",
		OSSCustomDomain:            "https://cdn.example.com",
		ClearOSSSTSRoleARN:         true,
	})
	require.NoError(t, err)

	for _, presignPath := range []string{"/v1/media/upload-presign", "/v1/uploads/presign"} {
		rec := doPresign(presignPath)
		require.Equal(t, http.StatusOK, rec.Code, presignPath+": "+rec.Body.String())
		bodyStr := rec.Body.String()
		require.Contains(t, bodyStr, `"upload_url"`)
		require.Contains(t, bodyStr, `"public_url"`)
		require.NotContains(t, bodyStr, rawBucket)
		require.NotContains(t, bodyStr, rawSK)
	}
}

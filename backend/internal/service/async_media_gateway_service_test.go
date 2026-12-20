package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
)

// ─── 内存测试替身 ───

type memAsyncMediaTaskRepo struct {
	mu    sync.Mutex
	seq   int64
	tasks map[string]*AsyncMediaTask
}

func newMemAsyncMediaTaskRepo() *memAsyncMediaTaskRepo {
	return &memAsyncMediaTaskRepo{tasks: make(map[string]*AsyncMediaTask)}
}

func (r *memAsyncMediaTaskRepo) clone(t *AsyncMediaTask) *AsyncMediaTask {
	if t == nil {
		return nil
	}
	cp := *t
	cp.ArtifactURLs = cloneArtifacts(t.ArtifactURLs)
	cp.UpstreamArtifactURLs = cloneArtifacts(t.UpstreamArtifactURLs)
	if t.RequestSummary != nil {
		cp.RequestSummary = make(map[string]any, len(t.RequestSummary))
		for k, v := range t.RequestSummary {
			cp.RequestSummary[k] = v
		}
	}
	return &cp
}

func (r *memAsyncMediaTaskRepo) Create(_ context.Context, task *AsyncMediaTask) (*AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tasks[task.TaskID]; exists {
		return nil, ErrAsyncMediaTaskExists
	}
	if task.IdempotencyKey != nil && *task.IdempotencyKey != "" {
		for _, existing := range r.tasks {
			if existing.UserID == task.UserID && existing.IdempotencyKey != nil && *existing.IdempotencyKey == *task.IdempotencyKey {
				return nil, ErrAsyncMediaTaskExists
			}
		}
	}
	r.seq++
	cp := r.clone(task)
	cp.ID = r.seq
	now := time.Now().UTC()
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.tasks[cp.TaskID] = cp
	return r.clone(cp), nil
}

func (r *memAsyncMediaTaskRepo) GetByTaskID(_ context.Context, taskID string) (*AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, ErrAsyncMediaTaskNotFound
	}
	return r.clone(t), nil
}

func (r *memAsyncMediaTaskRepo) GetByIdempotencyKey(_ context.Context, userID int64, key string) (*AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.tasks {
		if t.UserID == userID && t.IdempotencyKey != nil && *t.IdempotencyKey == key {
			return r.clone(t), nil
		}
	}
	return nil, ErrAsyncMediaTaskNotFound
}

func (r *memAsyncMediaTaskRepo) UpdateStatusAndResult(_ context.Context, taskID string, in *AsyncMediaTaskUpdateStatusInput) (*AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, ErrAsyncMediaTaskNotFound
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
		t.ArtifactURLs = cloneArtifacts(*in.ArtifactURLs)
	}
	if in.UpstreamArtifactURLs != nil {
		t.UpstreamArtifactURLs = cloneArtifacts(*in.UpstreamArtifactURLs)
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
	return r.clone(t), nil
}

func (r *memAsyncMediaTaskRepo) UpdateBillingSettled(_ context.Context, taskID string, in *AsyncMediaTaskBillingSettlementInput) (*AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, ErrAsyncMediaTaskNotFound
	}
	if len(in.ExpectedBillingStatuses) > 0 {
		matched := false
		for _, exp := range in.ExpectedBillingStatuses {
			if t.BillingStatus == exp {
				matched = true
				break
			}
		}
		if !matched {
			return nil, ErrAsyncMediaTaskBillingConflict
		}
	}
	t.BillingStatus = in.BillingStatus
	if in.HoldAmount != nil {
		t.HoldAmount = *in.HoldAmount
	}
	if in.ActualCost != nil {
		t.ActualCost = *in.ActualCost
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
	if in.InputVideoDurationSeconds != nil {
		t.InputVideoDurationSeconds = *in.InputVideoDurationSeconds
	}
	if in.ActualDurationSeconds != nil {
		t.ActualDurationSeconds = *in.ActualDurationSeconds
	}
	t.UpdatedAt = time.Now().UTC()
	return r.clone(t), nil
}

func (r *memAsyncMediaTaskRepo) ListAdmin(_ context.Context, _ AsyncMediaTaskListFilter) (*AsyncMediaTaskListResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]*AsyncMediaTask, 0, len(r.tasks))
	for _, t := range r.tasks {
		items = append(items, r.clone(t))
	}
	return &AsyncMediaTaskListResult{Items: items, Total: int64(len(items)), Page: 1, PageSize: 20, Pages: 1}, nil
}

func (r *memAsyncMediaTaskRepo) ListByUser(_ context.Context, userID int64, _ AsyncMediaTaskListFilter) (*AsyncMediaTaskListResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]*AsyncMediaTask, 0)
	for _, t := range r.tasks {
		if t.UserID == userID {
			items = append(items, r.clone(t))
		}
	}
	return &AsyncMediaTaskListResult{Items: items, Total: int64(len(items)), Page: 1, PageSize: 20, Pages: 1}, nil
}

func (r *memAsyncMediaTaskRepo) ListPendingForPoll(_ context.Context, limit int) ([]*AsyncMediaTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var items []*AsyncMediaTask
	for _, t := range r.tasks {
		if t.Status == AsyncTaskStatusQueued || t.Status == AsyncTaskStatusInProgress || t.BillingStatus == AsyncTaskBillingStatusHeld {
			items = append(items, r.clone(t))
			if limit > 0 && len(items) >= limit {
				break
			}
		}
	}
	return items, nil
}

type memAsyncTaskBillingRepo struct {
	mu           sync.Mutex
	balance      map[int64]float64
	frozen       map[int64]float64
	heldKeys     map[string]bool
	settledKeys  map[string]bool
	releasedKeys map[string]bool
	reserveCalls int
	settleCalls  int
	releaseCalls int
}

func newMemAsyncTaskBillingRepo(initial map[int64]float64) *memAsyncTaskBillingRepo {
	bal := make(map[int64]float64, len(initial))
	for k, v := range initial {
		bal[k] = v
	}
	return &memAsyncTaskBillingRepo{
		balance:      bal,
		frozen:       make(map[int64]float64),
		heldKeys:     make(map[string]bool),
		settledKeys:  make(map[string]bool),
		releasedKeys: make(map[string]bool),
	}
}

func (b *memAsyncTaskBillingRepo) ReserveAsyncTaskBalance(_ context.Context, userID int64, holdAmount float64, dedupKey string) (*AsyncTaskBalanceResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reserveCalls++
	if b.heldKeys[dedupKey] {
		return &AsyncTaskBalanceResult{Applied: false}, nil
	}
	hold := QuantizeUsageBillingAmount(holdAmount)
	if b.balance[userID] < hold {
		return nil, ErrInsufficientBalance
	}
	b.balance[userID] = QuantizeUsageBillingAmount(b.balance[userID] - hold)
	b.frozen[userID] = QuantizeUsageBillingAmount(b.frozen[userID] + hold)
	b.heldKeys[dedupKey] = true
	nb, nf := b.balance[userID], b.frozen[userID]
	return &AsyncTaskBalanceResult{Applied: true, NewBalance: &nb, FrozenBalance: &nf}, nil
}

func (b *memAsyncTaskBillingRepo) SettleAsyncTaskBalance(_ context.Context, userID int64, holdAmount, actualAmount float64, dedupKey string) (*AsyncTaskBalanceResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.settleCalls++
	if b.settledKeys[dedupKey] {
		return &AsyncTaskBalanceResult{Applied: false}, nil
	}
	if b.releasedKeys[dedupKey] {
		return nil, ErrAsyncTaskBillingAlreadyReleased
	}
	hold := QuantizeUsageBillingAmount(holdAmount)
	actual := QuantizeUsageBillingAmount(actualAmount)
	b.frozen[userID] = QuantizeUsageBillingAmount(b.frozen[userID] - hold)
	diff := QuantizeUsageBillingAmount(hold - actual)
	b.balance[userID] = QuantizeUsageBillingAmount(b.balance[userID] + diff)
	b.settledKeys[dedupKey] = true
	nb, nf := b.balance[userID], b.frozen[userID]
	return &AsyncTaskBalanceResult{Applied: true, NewBalance: &nb, FrozenBalance: &nf}, nil
}

func (b *memAsyncTaskBillingRepo) ReleaseAsyncTaskBalance(_ context.Context, userID int64, holdAmount float64, dedupKey string) (*AsyncTaskBalanceResult, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.releaseCalls++
	if b.releasedKeys[dedupKey] {
		return &AsyncTaskBalanceResult{Applied: false}, nil
	}
	if b.settledKeys[dedupKey] {
		return nil, ErrAsyncTaskBillingAlreadySettled
	}
	hold := QuantizeUsageBillingAmount(holdAmount)
	if !b.heldKeys[dedupKey] {
		return &AsyncTaskBalanceResult{Applied: false}, nil
	}
	b.frozen[userID] = QuantizeUsageBillingAmount(b.frozen[userID] - hold)
	b.balance[userID] = QuantizeUsageBillingAmount(b.balance[userID] + hold)
	b.releasedKeys[dedupKey] = true
	nb, nf := b.balance[userID], b.frozen[userID]
	return &AsyncTaskBalanceResult{Applied: true, NewBalance: &nb, FrozenBalance: &nf}, nil
}

type fakeAsyncAccountRepo struct {
	AccountRepository
	mu       sync.Mutex
	accounts map[int64]*Account
}

func newFakeAsyncAccountRepo(accs ...*Account) *fakeAsyncAccountRepo {
	m := make(map[int64]*Account, len(accs))
	for _, a := range accs {
		cp := *a
		m[a.ID] = &cp
	}
	return &fakeAsyncAccountRepo{accounts: m}
}

func (r *fakeAsyncAccountRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.accounts[id]
	if !ok {
		return nil, ErrAccountNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *fakeAsyncAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, _ int64, platform string) ([]Account, error) {
	return r.ListSchedulableByPlatform(context.Background(), platform)
}

func (r *fakeAsyncAccountRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Account
	for _, a := range r.accounts {
		if a.Platform == platform && a.IsSchedulable() {
			out = append(out, *a)
		}
	}
	return out, nil
}

func (r *fakeAsyncAccountRepo) UpdateLastUsed(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a, ok := r.accounts[id]; ok {
		now := time.Now().UTC()
		a.LastUsedAt = &now
	}
	return nil
}

type fakeAsyncGroupRepo struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *fakeAsyncGroupRepo) GetByIDLite(_ context.Context, id int64) (*Group, error) {
	if g, ok := r.groups[id]; ok {
		cp := *g
		return &cp, nil
	}
	return nil, ErrGroupNotFound
}

type fakeAsyncUsageLogRepo struct {
	UsageLogRepository
	mu   sync.Mutex
	logs []*UsageLog
}

func (r *fakeAsyncUsageLogRepo) Create(_ context.Context, log *UsageLog) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.logs {
		if existing.RequestID == log.RequestID && existing.APIKeyID == log.APIKeyID {
			return false, nil
		}
	}
	cp := *log
	r.logs = append(r.logs, &cp)
	return true, nil
}

type fakeHTTPUpstream struct {
	doFn func(req *http.Request, proxyURL string, accountID int64) (*http.Response, error)
}

func (f *fakeHTTPUpstream) Do(req *http.Request, proxyURL string, accountID int64, _ int) (*http.Response, error) {
	return f.doFn(req, proxyURL, accountID)
}

func (f *fakeHTTPUpstream) DoWithTLS(req *http.Request, proxyURL string, accountID int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return f.doFn(req, proxyURL, accountID)
}

func jsonHTTPResponse(status int, body any) *http.Response {
	raw, _ := json.Marshal(body)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(raw)),
	}
}

// buildMinimalMP4 构造携带真实 moov -> mvhd 原子的最小合法 MP4 二进制，支持 v0/v1 与 moov 放文件尾。
func buildMinimalMP4(version byte, timescale uint32, duration uint64, moovAtTail bool) []byte {
	var mvhdPayload []byte
	if version == 0 {
		mvhdPayload = make([]byte, 100)
		mvhdPayload[0] = 0
		binary.BigEndian.PutUint32(mvhdPayload[12:16], timescale)
		binary.BigEndian.PutUint32(mvhdPayload[16:20], uint32(duration))
	} else {
		mvhdPayload = make([]byte, 112)
		mvhdPayload[0] = 1
		binary.BigEndian.PutUint32(mvhdPayload[20:24], timescale)
		binary.BigEndian.PutUint64(mvhdPayload[24:32], duration)
	}
	mvhdBox := wrapISOBox("mvhd", mvhdPayload)
	moovBox := wrapISOBox("moov", mvhdBox)
	ftypBox := wrapISOBox("ftyp", []byte("isom\x00\x00\x02\x00isommp41"))
	mdatBox := wrapISOBox("mdat", bytes.Repeat([]byte{0xAA}, 80*1024)) // > 64KB 迫使尾部 Range 探测

	var out bytes.Buffer
	_, _ = out.Write(ftypBox)
	if moovAtTail {
		_, _ = out.Write(mdatBox)
		_, _ = out.Write(moovBox)
	} else {
		_, _ = out.Write(moovBox)
		_, _ = out.Write(mdatBox)
	}
	return out.Bytes()
}

func wrapISOBox(boxType string, payload []byte) []byte {
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], uint32(len(buf)))
	copy(buf[4:8], boxType)
	copy(buf[8:], payload)
	return buf
}

// ─── 测试用例 ───

func TestParseMP4DurationSeconds_Version0Version1AndTailSlice(t *testing.T) {
	mp4V0 := buildMinimalMP4(0, 1000, 7400, false)
	dur, ok := parseMP4DurationSeconds(mp4V0)
	require.True(t, ok)
	require.InDelta(t, 7.4, dur, 0.001)

	mp4V1 := buildMinimalMP4(1, 90000, 90000*12+45000, false)
	dur, ok = parseMP4DurationSeconds(mp4V1)
	require.True(t, ok)
	require.InDelta(t, 12.5, dur, 0.001)

	// 模拟从文件尾部截断切片（首字节落在 mdat 内部）
	mp4Tail := buildMinimalMP4(0, 1000, 8600, true)
	tailSlice := mp4Tail[len(mp4Tail)-1024:]
	dur, ok = parseMP4DurationSeconds(tailSlice)
	require.True(t, ok)
	require.InDelta(t, 8.6, dur, 0.001)
}

func TestAsyncMediaGatewayService_VideoSDJ_OutputOnly_SettleAndIdempotent(t *testing.T) {
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})
	usageRepo := &fakeAsyncUsageLogRepo{}
	groupID := int64(1)

	videoAcc := &Account{
		ID:          101,
		Name:        "sdj-acc",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Priority:    10,
		Credentials: map[string]any{
			"api_key":  "up-video-key",
			"base_url": "https://upstream.example.com",
		},
		Extra: map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"video_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.1,
					"with_video_input_price_per_sec":    0.2,
					"video_input_duration_rule":         VideoInputDurationRuleOutputOnly,
					"resolution_prices": map[string]any{
						"1080p": map[string]any{
							"without_video_input_price_per_sec": 0.3,
							"with_video_input_price_per_sec":    0.5,
						},
					},
				},
			},
		},
	}

	var pollCalls int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			require.Equal(t, "Bearer up-video-key", req.Header.Get("Authorization"))
			if req.Method == http.MethodPost && req.URL.Path == "/v1/videos" {
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":       "up_vid_1",
					"task_id":  "up_vid_1",
					"status":   "queued",
					"progress": 0,
				}), nil
			}
			if req.Method == http.MethodGet && req.URL.Path == "/v1/videos/up_vid_1" {
				pollCalls++
				// 上游返回 output=8s, input=12s；但 sdj-2.6 为 output_only，只能按 8s 结算！
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":           "up_vid_1",
					"status":       "completed",
					"progress":     100,
					"video_url":    "https://cdn.example.com/out.mp4",
					"jm_video_url": "https://cdn.example.com/out_jm.mp4",
					"usage": map[string]any{
						"output_video_duration": 8.0,
						"input_video_duration":  12.0,
					},
				}), nil
			}
			return jsonHTTPResponse(http.StatusNotFound, map[string]any{"error": "unexpected"}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo,
		billingRepo,
		nil,
		nil,
		newFakeAsyncAccountRepo(videoAcc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{1: {ID: 1, Name: "video-grp", RateMultiplier: 1.5}}},
		nil,
		usageRepo,
		nil,
		upstream,
		nil,
	)

	reqBody := []byte(`{
		"model": "sdj-2.6",
		"prompt": "cyberpunk rain street",
		"resolution": "1080p",
		"duration": 10,
		"ratio": "16:9",
		"video_urls": ["https://files.example.com/ref.mp4"]
	}`)
	created, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID:          10,
		APIKeyID:        20,
		GroupID:         &groupID,
		IdempotencyKey:  "idem-sdj-1",
		RequestEndpoint: "/v1/videos",
		RawBody:         reqBody,
	})
	require.NoError(t, err)
	// 预扣：10s * 0.5(1080p有视频输入) * 1.5(倍率) = 7.5（不加参考视频时长！）
	require.InDelta(t, 7.5, created.HoldAmount, 1e-6)
	require.Equal(t, AsyncTaskBillingStatusHeld, created.BillingStatus)
	require.Equal(t, VideoInputDurationRuleOutputOnly, created.BillingRule)
	require.InDelta(t, 92.5, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 7.5, billingRepo.frozen[10], 1e-6)

	// 幂等重放：绝不重复建单扣费
	replayed, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID:          10,
		APIKeyID:        20,
		GroupID:         &groupID,
		IdempotencyKey:  "idem-sdj-1",
		RequestEndpoint: "/v1/videos",
		RawBody:         reqBody,
	})
	require.NoError(t, err)
	require.Equal(t, created.TaskID, replayed.TaskID)
	require.Equal(t, 1, billingRepo.reserveCalls)

	// 同步完成：8s * 0.5 * 1.5 = 6.0，退还 1.5 差额！
	synced, err := svc.SyncTask(context.Background(), created.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusCompleted, synced.Status)
	require.Equal(t, AsyncTaskBillingStatusSettled, synced.BillingStatus)
	require.Equal(t, 8, synced.BillingSeconds)
	require.InDelta(t, 6.0, synced.ActualCost, 1e-6)
	require.InDelta(t, 94.0, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)
	require.Len(t, synced.ArtifactURLs, 2) // video + jm_video_url
	require.Equal(t, "https://cdn.example.com/out.mp4", synced.ArtifactURLs[0].URL)
	require.Equal(t, "https://cdn.example.com/out_jm.mp4", synced.ArtifactURLs[1].URL)

	// 校验 usage_logs 写入
	require.Len(t, usageRepo.logs, 1)
	require.Equal(t, AsyncTaskUsageRequestIDPrefix+created.TaskID, usageRepo.logs[0].RequestID)
	require.InDelta(t, 4.0, usageRepo.logs[0].TotalCost, 1e-6)
	require.InDelta(t, 6.0, usageRepo.logs[0].ActualCost, 1e-6)

	// 二次同步强幂等：不再请求上游、不重复结算、不重复写 usage_log
	_, err = svc.SyncTask(context.Background(), created.TaskID)
	require.NoError(t, err)
	require.Equal(t, 1, pollCalls)
	require.Equal(t, 1, billingRepo.settleCalls)
	require.Len(t, usageRepo.logs, 1)
}

func TestAsyncMediaGatewayService_VideoHappyWan_OutputPlusInput_MP4TailProbe(t *testing.T) {
	mp4Bytes := buildMinimalMP4(0, 1000, 7400, true) // 7.4s，moov 在文件尾
	var rangeRequests int
	mp4Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			rangeRequests++
		}
		http.ServeContent(w, r, "ref.mp4", time.Unix(0, 0), bytes.NewReader(mp4Bytes))
	}))
	defer mp4Server.Close()

	// 改写测试 URL 使用公网占位域名，通过自定义 Transport 路由到 mp4Server（绕过 validateUpstreamArtifactURL 域名白名单检查）。
	testTransport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		cloned := req.Clone(req.Context())
		cloned.URL.Scheme = "http"
		cloned.URL.Host = strings.TrimPrefix(mp4Server.URL, "http://")
		return http.DefaultTransport.RoundTrip(cloned)
	})

	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 50.0})
	groupID := int64(2)

	hwAcc := &Account{
		ID:          102,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":  "up-hw-key",
			"base_url": "https://upstream.example.com",
		},
		Extra: map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"video_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.2,
					"with_video_input_price_per_sec":    0.4,
					"video_input_duration_rule":         VideoInputDurationRuleOutputPlusInput,
				},
			},
		},
	}

	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost {
				return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": "up_hw_1", "status": "queued"}), nil
			}
			// 完成时实际输出 6s，输入参考视频实际 7.6s -> round(7.6)=8 -> 总计 14s
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"task_id":   "up_hw_1",
				"status":    "completed",
				"progress":  100,
				"video_url": "https://cdn.example.com/hw.mp4",
				"usage": map[string]any{
					"output_video_duration": 6.0,
					"input_video_duration":  7.6,
				},
			}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo,
		billingRepo,
		nil,
		nil,
		newFakeAsyncAccountRepo(hwAcc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{2: {ID: 2, RateMultiplier: 1.0}}},
		nil,
		nil,
		nil,
		upstream,
		nil,
	)
	svc.SetDownloadHTTPClient(&http.Client{Transport: testTransport})

	created, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID:          10,
		APIKeyID:        20,
		GroupID:         &groupID,
		RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{
			"model": "happywan-prime",
			"prompt": "follow motion",
			"resolution": "720p",
			"duration": 5,
			"video_urls": ["https://media.example.com/ref_tail.mp4"]
		}`),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, rangeRequests, 2, "moov 在文件尾应触发头+尾两次 Range 探测")
	// 预扣：output(5) + round(7.4)=7 => 12s * 0.4 = 4.8
	require.InDelta(t, 7.4, created.InputVideoDurationSeconds, 0.01)
	require.Equal(t, 12, created.BillingSeconds)
	require.InDelta(t, 4.8, created.HoldAmount, 1e-6)

	// 结算：output(6) + round(7.6)=8 => 14s * 0.4 = 5.6（少补 0.8！），且上游返回的 input_video_duration=7.6 精确写回任务记录
	synced, err := svc.SyncTask(context.Background(), created.TaskID)
	require.NoError(t, err)
	require.InDelta(t, 7.6, synced.InputVideoDurationSeconds, 0.001)
	require.Equal(t, 14, synced.BillingSeconds)
	require.InDelta(t, 5.6, synced.ActualCost, 1e-6)
	require.InDelta(t, 44.4, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)
}

func TestAsyncMediaGatewayService_SubmitVideo_SSRFBlockedOnPrivateRefVideo(t *testing.T) {
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 50.0})
	groupID := int64(2)

	hwAcc := &Account{
		ID:          102,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "k"},
		Extra: map[string]any{
			"async_config": map[string]any{
				"video_pricing": map[string]any{
					"with_video_input_price_per_sec": 0.4,
					"video_input_duration_rule":      VideoInputDurationRuleOutputPlusInput,
				},
			},
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo,
		billingRepo,
		nil,
		nil,
		newFakeAsyncAccountRepo(hwAcc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{2: {ID: 2, RateMultiplier: 1.0}}},
		nil,
		nil,
		nil,
		&fakeHTTPUpstream{doFn: func(*http.Request, string, int64) (*http.Response, error) {
			t.Fatal("SSRF URL should be rejected before upstream submission")
			return nil, nil
		}},
		nil,
	)

	_, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID:          10,
		APIKeyID:        20,
		GroupID:         &groupID,
		RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{
			"model": "happywan",
			"prompt": "ssrf test",
			"resolution": "720p",
			"duration": 5,
			"video_urls": ["http://169.254.169.254/latest/meta-data/"]
		}`),
	})
	require.Error(t, err)
	require.ErrorIs(t, err, ErrAsyncMediaSSRFBlocked)
	require.Equal(t, 0, billingRepo.reserveCalls)
}

func TestAsyncMediaGatewayService_AudioSeedAudio15_CeilSettlement(t *testing.T) {
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 20.0})
	groupID := int64(3)

	audioAcc := &Account{
		ID:          201,
		Platform:    PlatformAsyncAudio,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "up-audio-key"},
		Extra: map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"audio_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.05,
					"with_video_input_price_per_sec":    0.10,
				},
			},
		},
	}

	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/v1/audio/generations" {
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"code": 200,
					"data": []map[string]any{{"status": "submitted", "task_id": "up_aud_1"}},
				}), nil
			}
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"code": 200,
				"data": map[string]any{
					"id":       "up_aud_1",
					"task_id":  "up_aud_1",
					"status":   "completed",
					"progress": 100,
					"result": map[string]any{
						"audios": []map[string]any{{"url": "https://cdn.example.com/a.mp3", "duration": 13.06}},
					},
					"usage": map[string]any{"output_audio_duration": 13.06},
				},
			}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(audioAcc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{3: {ID: 3, RateMultiplier: 1.0}}},
		nil, nil, nil, upstream, nil,
	)

	created, err := svc.SubmitAudio(context.Background(), AsyncMediaSubmitInput{
		UserID:          10,
		APIKeyID:        20,
		GroupID:         &groupID,
		RequestEndpoint: "/v1/audio/generations",
		RawBody: []byte(`{
			"model": "seed-audio-1.5",
			"scenario": "omni-dubbing",
			"prompt": "一段很短的旁白",
			"video_urls": ["https://files.example.com/clip.mp4"]
		}`),
	})
	require.NoError(t, err)
	require.True(t, created.HasVideoInput)
	// 7 runes / 4 = 2 -> min 5s * 0.10 = 0.50
	require.InDelta(t, 0.50, created.HoldAmount, 1e-6)

	synced, err := svc.SyncTask(context.Background(), created.TaskID)
	require.NoError(t, err)
	// 结算：ceil(13.06) = 14s * 0.10 = 1.40，且 billing_rule 对齐前端枚举 audio_ceil_sec
	require.Equal(t, "audio_ceil_sec", created.BillingRule)
	require.Equal(t, "audio_ceil_sec", synced.BillingRule)
	require.Equal(t, 14, synced.BillingSeconds)
	require.InDelta(t, 1.40, synced.ActualCost, 1e-6)
	require.InDelta(t, 18.60, billingRepo.balance[10], 1e-6)
	require.Len(t, synced.ArtifactURLs, 1)
	require.Equal(t, "https://cdn.example.com/a.mp3", synced.ArtifactURLs[0].URL)
}

func TestAsyncMediaGatewayService_ImageSeedream55_LayerAndPixelTiers(t *testing.T) {
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 10.0})
	groupID := int64(4)

	imgAcc := &Account{
		ID:          301,
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "up-img-key"},
		Extra: map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"image_pricing": map[string]any{
					"reference_image_price": 0.05,
					"price_1k":              0.10,
					"price_2k":              0.20,
					"default_price":         0.40,
				},
			},
		},
	}

	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/v1/images/tasks" {
				return jsonHTTPResponse(http.StatusAccepted, map[string]any{
					"id":      "up_img_1",
					"task_id": "up_img_1",
					"status":  "queued",
				}), nil
			}
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"id":       "up_img_1",
				"status":   "completed",
				"progress": 100,
				"images": []map[string]any{
					{"url": "https://cdn.example.com/bg.png", "size": "1024x1024", "layer": map[string]any{"index": 0, "name": "background", "z_index": 0}},
					{"url": "https://cdn.example.com/fg.png", "size": "2048x2048", "layer": map[string]any{"index": 1, "label": "subject", "z_index": 1}},
					{"url": "https://cdn.example.com/4k.png", "size": "4096x2160", "layer": map[string]any{"index": 2, "label": "overlay", "z_index": 2}},
				},
			}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(imgAcc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{4: {ID: 4, RateMultiplier: 1.0}}},
		nil, nil, nil, upstream, nil,
	)

	created, err := svc.SubmitImage(context.Background(), AsyncMediaSubmitInput{
		UserID:          10,
		APIKeyID:        20,
		GroupID:         &groupID,
		RequestEndpoint: "/v1/images/tasks",
		RawBody: []byte(`{
			"model": "seedream-5.5",
			"prompt": "layered product poster",
			"size": "2K",
			"image": ["https://files.example.com/ref.png"],
			"provider_options": {"layer": true, "layer_max_count": 4}
		}`),
	})
	require.NoError(t, err)
	// 预扣：1*0.05 + 4*0.20 = 0.85
	require.InDelta(t, 0.85, created.HoldAmount, 1e-6)

	synced, err := svc.SyncTask(context.Background(), created.TaskID)
	require.NoError(t, err)
	// 结算：1*0.05 + 1K(0.10) + 2K(0.20) + 4K(0.40) = 0.75（退还 0.10！），且 billing_rule 对齐 image_tier、layer.name 回落生效
	require.Equal(t, "image_tier", created.BillingRule)
	require.Equal(t, "image_tier", synced.BillingRule)
	require.InDelta(t, 0.75, synced.ActualCost, 1e-6)
	require.InDelta(t, 9.25, billingRepo.balance[10], 1e-6)
	require.Len(t, synced.ArtifactURLs, 3)
	require.Equal(t, "layer", synced.ArtifactURLs[0].Kind)
	require.Equal(t, "background", synced.ArtifactURLs[0].Label)
	require.Equal(t, "subject", synced.ArtifactURLs[1].Label)
	require.Equal(t, float64(1), synced.ArtifactURLs[1].Layer["z_index"])
}

func TestAsyncMediaGatewayService_DeliveryModes_FollowGlobal_OSSMirrorAndProxy(t *testing.T) {
	// 1. 准备 Mock 上游产物与 Mock OSS PutObject 端点
	var putCalled int
	var lastPutAuth, lastPutPath string
	var artifactSeenAuth string

	mediaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			putCalled++
			lastPutAuth = r.Header.Get("Authorization")
			lastPutPath = r.URL.Path
			w.WriteHeader(http.StatusOK)
			return
		}
		artifactSeenAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write([]byte("fake-mp4-stream-payload"))
	}))
	defer mediaServer.Close()

	// 将公网测试域名重定向至 mediaServer
	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = "http"
			cloned.URL.Host = strings.TrimPrefix(mediaServer.URL, "http://")
			return http.DefaultTransport.RoundTrip(cloned)
		}),
	}

	// 初始化设置服务与 OSS 服务
	ossSvc, settingsSvc := setupConfiguredOSSService(t, UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeOSSMirror,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:                  "demo-bucket",
		OSSAccessKeyID:             "LTAI5tTestAccessKey",
		OSSAccessKeySecret:         "TestSecretKey123456",
		OSSCustomDomain:            "https://cdn.my-oss.example.com",
		OSSArtifactPrefix:          "artifacts",
	})
	ossSvc.SetOSSHTTPClient(mockClient)
	ossSvc.SetDownloadHTTPClient(mockClient)

	followGlobalAcc := &Account{
		ID:          401,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "k"},
		Extra: map[string]any{
			"async_config": map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryFollowGlobal,
				"video_pricing":          map[string]any{"without_video_input_price_per_sec": 0.1},
			},
		},
	}

	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost {
				return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": "up_m_1", "status": "queued"}), nil
			}
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"task_id":   "up_m_1",
				"status":    "completed",
				"progress":  100,
				"video_url": "https://upstream-cdn.example.com/raw.mp4",
				"usage":     map[string]any{"output_video_duration": 5.0},
			}), nil
		},
	}

	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 20.0})
	groupID := int64(5)

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, settingsSvc, ossSvc,
		newFakeAsyncAccountRepo(followGlobalAcc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{5: {ID: 5, RateMultiplier: 1.0}}},
		nil, nil, nil, upstream, nil,
	)
	svc.SetDownloadHTTPClient(mockClient)

	// 场景 A：follow_global -> oss_mirror
	t1, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &groupID, RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{"model":"sdj-2.6","prompt":"oss mirror","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	s1, err := svc.SyncTask(context.Background(), t1.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryModeOSSMirror, s1.DeliveryMode)
	require.Equal(t, 1, putCalled)
	require.Contains(t, lastPutAuth, "OSS4-HMAC-SHA256")
	require.Contains(t, lastPutPath, "/artifacts/video/")
	require.True(t, strings.HasPrefix(s1.ArtifactURLs[0].URL, "https://cdn.my-oss.example.com/artifacts/video/"))
	require.Equal(t, "https://upstream-cdn.example.com/raw.mp4", s1.UpstreamArtifactURLs[0].URL)

	// 场景 B：切换全局策略为 proxy -> 返回本站 /v1/videos/{task_id}/content 且代理下载不泄露本站 Authorization
	_, err = settingsSvc.Update(context.Background(), UpdateAsyncMediaSettingsInput{
		GlobalArtifactDeliveryMode: AsyncArtifactDeliveryModeProxy,
		OSSEnabled:                 true,
		OSSRegion:                  "cn-hangzhou",
		OSSEndpoint:                "https://oss-cn-hangzhou.aliyuncs.com",
		OSSBucket:                  "demo-bucket",
		OSSCustomDomain:            "https://cdn.my-oss.example.com",
	})
	require.NoError(t, err)

	t2, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &groupID, RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{"model":"sdj-2.6","prompt":"proxy delivery","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	s2, err := svc.SyncTask(context.Background(), t2.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryModeProxy, s2.DeliveryMode)
	require.Equal(t, fmt.Sprintf("/v1/videos/%s/content", t2.TaskID), s2.ArtifactURLs[0].URL)

	resolved, err := svc.ResolveContentDelivery(context.Background(), 10, false, AsyncMediaTypeVideo, t2.TaskID, 0)
	require.NoError(t, err)
	require.Equal(t, AsyncArtifactDeliveryModeProxy, resolved.Mode)
	resp, err := svc.OpenProxyArtifact(context.Background(), resolved.UpstreamURL)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "fake-mp4-stream-payload", string(data))
	require.Empty(t, artifactSeenAuth, "proxy 下载绝不能向上游 CDN 透传任何 Authorization 头")
}

func TestAsyncMediaGatewayService_FailureRefunds_InsufficientBalance_AndPoller(t *testing.T) {
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{
		10: 5.0,
		11: 0.1, // 余额不足用户
	})
	groupID := int64(6)

	var seenUpstreamModel string
	mode := "submit_fail"
	acc := &Account{
		ID:          501,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key": "k",
			"model_mapping": map[string]any{
				"sdj-2.6-flash": "upstream-sdj-flash-v2",
			},
		},
		Extra: map[string]any{
			"async_config": map[string]any{
				"video_pricing": map[string]any{"without_video_input_price_per_sec": 0.2},
			},
		},
	}

	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost {
				body, _ := io.ReadAll(req.Body)
				var m map[string]any
				_ = json.Unmarshal(body, &m)
				seenUpstreamModel, _ = m["model"].(string)
				if mode == "submit_fail" {
					return jsonHTTPResponse(http.StatusInternalServerError, map[string]any{"error": "upstream boom"}), nil
				}
				return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": "up_fail_1", "status": "queued"}), nil
			}
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"task_id": "up_fail_1",
				"status":  "failed",
				"error":   map[string]any{"code": "content_policy", "message": "blocked"},
			}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(acc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{6: {ID: 6, RateMultiplier: 1.0}}},
		nil, nil, nil, upstream, nil,
	)

	// 1. 余额不足 -> 拦截且不调上游
	_, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID: 11, APIKeyID: 21, GroupID: &groupID, RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{"model":"sdj-2.6-flash","prompt":"low bal","resolution":"720p","duration":5}`),
	})
	require.ErrorIs(t, err, ErrInsufficientBalance)

	// 2. 上游提交失败 -> 100% 退还预扣额度，验证 model_mapping 替换生效
	_, err = svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &groupID, RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{"model":"sdj-2.6-flash","prompt":"fail submit","resolution":"720p","duration":5}`),
	})
	require.Error(t, err)
	require.Equal(t, "upstream-sdj-flash-v2", seenUpstreamModel)
	require.InDelta(t, 5.0, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)

	// 3. 上游轮询失败 -> 后台轮询器自动同步并 100% 退还预扣额度
	mode = "poll_fail"
	created, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &groupID, RequestEndpoint: "/v1/videos",
		RawBody: []byte(`{"model":"sdj-2.6-flash","prompt":"fail later","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 4.0, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 1.0, billingRepo.frozen[10], 1e-6)

	polled := svc.PollOnce(context.Background())
	require.Equal(t, 1, polled)

	after, err := svc.GetTaskForUser(context.Background(), 10, created.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, after.Status)
	require.Equal(t, AsyncTaskBillingStatusRefunded, after.BillingStatus)
	require.Equal(t, "content_policy", after.ErrorCode)
	require.InDelta(t, 5.0, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)

	// 验证 Start + Stop 优雅停机不泄漏/不阻塞
	svc.SetPollConfig(10*time.Millisecond, 10, 2)
	pollerCtx, cancel := context.WithCancel(context.Background())
	svc.Start(pollerCtx)
	time.Sleep(25 * time.Millisecond)
	cancel()
	svc.Stop()
}

func TestAsyncMediaGatewayService_ArkContentPassthroughAndReusableDownloadClient(t *testing.T) {
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 50.0})
	groupID := int64(7)

	acc := &Account{
		ID:          601,
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key": "k",
			"model_mapping": map[string]any{
				"sdj-2.6": "mapped-sdj-2.6",
			},
		},
		Extra: map[string]any{
			"async_config": map[string]any{
				"video_pricing": map[string]any{"without_video_input_price_per_sec": 0.1},
			},
		},
	}

	var sentBody map[string]any
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			raw, _ := io.ReadAll(req.Body)
			require.NoError(t, json.Unmarshal(raw, &sentBody))
			return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": "up_ark_1", "status": "queued"}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(acc),
		&fakeAsyncGroupRepo{groups: map[int64]*Group{7: {ID: 7, RateMultiplier: 1.0}}},
		nil, nil, nil, upstream, nil,
	)

	// 验证 downloadHTTPClient 在构造时已初始化并重复复用，不会每次新建连接池。
	c1 := svc.getDownloadHTTPClient()
	c2 := svc.getDownloadHTTPClient()
	require.NotNil(t, c1)
	require.Same(t, c1, c2)

	// 验证 Ark content[] 提交仅重写 model，绝不向顶层重复拷贝 prompt/image_urls/video_urls。
	arkPayload := []byte(`{
		"model": "sdj-2.6",
		"resolution": "720p",
		"duration": 5,
		"content": [
			{"type": "text", "text": "a flying dragon"},
			{"type": "image_url", "image_url": {"url": "https://files.example.com/dragon.png"}}
		]
	}`)
	_, err := svc.SubmitVideo(context.Background(), AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &groupID,
		RequestEndpoint: "/api/v3/contents/generations/tasks",
		RawBody:         arkPayload,
	})
	require.NoError(t, err)
	require.Equal(t, "mapped-sdj-2.6", sentBody["model"])
	require.NotNil(t, sentBody["content"])
	_, hasTopPrompt := sentBody["prompt"]
	_, hasTopImages := sentBody["image_urls"]
	_, hasTopVideos := sentBody["video_urls"]
	require.False(t, hasTopPrompt, "不应把 content[] 中的 text 复制到顶层 prompt")
	require.False(t, hasTopImages, "不应把 content[] 中的图片复制到顶层 image_urls")
	require.False(t, hasTopVideos, "不应把 content[] 中的视频复制到顶层 video_urls")
}

func TestAsyncMediaGatewayService_GroupPricingOnly_VideoSDJHappyWan_AudioAndImage(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 200.0})
	usageRepo := &fakeAsyncUsageLogRepo{}

	videoGroupID := int64(10)
	audioGroupID := int64(20)
	imageGroupID := int64(30)

	// 账号仅配置 artifact_delivery_mode，完全不配置任何价格字段！
	videoAcc := &Account{
		ID:          701,
		Name:        "clean-video-acc",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "vk", "base_url": "https://upstream.example.com"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}
	audioAcc := &Account{
		ID:          702,
		Name:        "clean-audio-acc",
		Platform:    PlatformAsyncAudio,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "ak", "base_url": "https://upstream.example.com"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}
	imageAcc := &Account{
		ID:          703,
		Name:        "clean-image-acc",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "ik", "base_url": "https://upstream.example.com"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}

	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			videoGroupID: {
				ID:             videoGroupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoPricing: &AsyncVideoPricing{
						WithoutVideoInputPricePerSec: float64Ptr(0.338),
						WithVideoInputPricePerSec:    float64Ptr(0.494),
						VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
						ResolutionPrices: map[string]VideoResolutionPricing{
							"720p": {
								WithoutVideoInputPricePerSec: float64Ptr(0.338),
								WithVideoInputPricePerSec:    float64Ptr(0.494),
							},
							"1080p": {
								WithoutVideoInputPricePerSec: float64Ptr(1.235),
								WithVideoInputPricePerSec:    float64Ptr(2.47),
							},
						},
					},
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"seedance-2.6-flash": {
							WithoutVideoInputPricePerSec: float64Ptr(0.078),
							WithVideoInputPricePerSec:    float64Ptr(0.156),
							VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
						},
						"happywan": {
							WithoutVideoInputPricePerSec: float64Ptr(0.25),
							WithVideoInputPricePerSec:    float64Ptr(0.50),
							VideoInputDurationRule:       VideoInputDurationRuleOutputPlusInput,
						},
					},
				},
			},
			audioGroupID: {
				ID:             audioGroupID,
				Platform:       PlatformAsyncAudio,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					AudioPricing: &AsyncAudioPricing{
						WithoutVideoInputPricePerSec: float64Ptr(0.02),
						WithVideoInputPricePerSec:    float64Ptr(0.04),
					},
				},
			},
			imageGroupID: {
				ID:             imageGroupID,
				Platform:       PlatformAsyncImage,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImagePricing: &AsyncImagePricing{
						ReferenceImagePrice: float64Ptr(0.02),
						Price1K:             float64Ptr(0.10),
						Price2K:             float64Ptr(0.20),
						DefaultPrice:        float64Ptr(0.10),
					},
				},
			},
		},
	}

	// 构造 5s 真实 MP4 用于 HappyWan 参考视频探测
	mp4Ref := buildMinimalMP4(0, 1000, 5000, false)
	mp4Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		http.ServeContent(w, r, "ref.mp4", time.Now(), bytes.NewReader(mp4Ref))
	}))
	defer mp4Srv.Close()

	var submitSeq int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && req.URL.Path == "/v1/videos":
				submitSeq++
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"task_id": fmt.Sprintf("up_v_%d", submitSeq),
					"status":  "queued",
				}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/up_v_1":
				// sdj-2.6: output=8s, input=12s (output_only -> 计 8s)
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":    "completed",
					"video_url": "https://cdn.example.com/sdj26.mp4",
					"usage":     map[string]any{"output_video_duration": 8.0, "input_video_duration": 12.0},
				}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/up_v_2":
				// sdj-2.6-flash: output=10s
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":    "completed",
					"video_url": "https://cdn.example.com/flash.mp4",
					"usage":     map[string]any{"output_video_duration": 10.0},
				}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/up_v_3":
				// happywan: output=5s, input=4.67s -> round(4.67)=5 -> 5+5=10s
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":    "completed",
					"video_url": "https://cdn.example.com/hw.mp4",
					"usage":     map[string]any{"output_video_duration": 5.0, "input_video_duration": 4.67},
				}), nil
			case req.Method == http.MethodPost && req.URL.Path == "/v1/audio/generations":
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"code": 200,
					"data": []map[string]any{{"task_id": "up_a_1", "status": "submitted"}},
				}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/audio/tasks/up_a_1":
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"data": map[string]any{
						"status": "completed",
						"usage":  map[string]any{"output_audio_duration": 13.06},
						"result": map[string]any{"audios": []map[string]any{{"url": "https://cdn.example.com/a.mp3", "duration": 13.06}}},
					},
				}), nil
			case req.Method == http.MethodPost && req.URL.Path == "/v1/images/tasks":
				return jsonHTTPResponse(http.StatusAccepted, map[string]any{"task_id": "up_i_1", "status": "queued"}), nil
			case req.Method == http.MethodGet && req.URL.Path == "/v1/images/tasks/up_i_1":
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status": "completed",
					"images": []map[string]any{
						{"url": "https://cdn.example.com/i1.png", "size": "1024x1024"},
						{"url": "https://cdn.example.com/i2.png", "size": "2048x2048"},
					},
				}), nil
			default:
				return jsonHTTPResponse(http.StatusNotFound, map[string]any{"error": "unexpected"}), nil
			}
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(videoAcc, audioAcc, imageAcc),
		groupRepo,
		nil, usageRepo, nil, upstream, nil,
	)
	// 允许本地测试服务模拟公网 MP4 Range 探测
	svc.SetDownloadHTTPClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = "http"
			cloned.URL.Host = strings.TrimPrefix(mp4Srv.URL, "http://")
			return http.DefaultTransport.RoundTrip(cloned)
		}),
	})

	// 1) SDJ 2.6（走分组默认 video_pricing，1080p 含参考视频 2.47/s，output_only）
	tSDJ, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &videoGroupID,
		RawBody: []byte(`{"model":"sdj-2.6","prompt":"city","resolution":"1080p","duration":5,"video_urls":["https://files.example.com/ref.mp4"]}`),
	})
	require.NoError(t, err)
	require.Equal(t, VideoInputDurationRuleOutputOnly, tSDJ.BillingRule)
	require.Equal(t, 5, tSDJ.BillingSeconds)
	require.InDelta(t, 2.47, tSDJ.UnitPrice, 1e-9)
	require.InDelta(t, 12.35, tSDJ.HoldAmount, 1e-8)

	settledSDJ, err := svc.SyncTask(ctx, tSDJ.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskBillingStatusSettled, settledSDJ.BillingStatus)
	require.Equal(t, 8, settledSDJ.BillingSeconds)
	require.InDelta(t, 19.76, settledSDJ.ActualCost, 1e-8)

	// 2) 同分组内 sdj-2.6-flash（走 video_model_prices["sdj-2.6-flash"] 覆盖价 0.078/s，而非分组 720p 的 0.338/s！）
	tFlash, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &videoGroupID,
		RawBody: []byte(`{"model":"sdj-2.6-flash","prompt":"fast","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 0.078, tFlash.UnitPrice, 1e-9)
	require.InDelta(t, 0.39, tFlash.HoldAmount, 1e-8)

	settledFlash, err := svc.SyncTask(ctx, tFlash.TaskID)
	require.NoError(t, err)
	require.Equal(t, 10, settledFlash.BillingSeconds)
	require.InDelta(t, 0.78, settledFlash.ActualCost, 1e-8)

	// 3) 同分组内 happywan（走 video_model_prices["happywan"] 覆盖价 0.50/s + output_plus_input）
	tHW, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &videoGroupID,
		RawBody: []byte(`{"model":"happywan","prompt":"dance","resolution":"720p","duration":5,"video_urls":["https://files.example.com/ref.mp4"]}`),
	})
	require.NoError(t, err)
	require.Equal(t, VideoInputDurationRuleOutputPlusInput, tHW.BillingRule)
	require.Equal(t, 10, tHW.BillingSeconds) // 5s output + 5s probed MP4 input
	require.InDelta(t, 0.50, tHW.UnitPrice, 1e-9)
	require.InDelta(t, 5.0, tHW.HoldAmount, 1e-8)

	settledHW, err := svc.SyncTask(ctx, tHW.TaskID)
	require.NoError(t, err)
	require.Equal(t, 10, settledHW.BillingSeconds) // 5s output + round(4.67)=5s input
	require.InDelta(t, 5.0, settledHW.ActualCost, 1e-8)

	// 4) 音频分组定价（账号无价格，仅分组配置 0.02 / 0.04，ceil(13.06)=14s）
	tAudio, err := svc.SubmitAudio(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &audioGroupID,
		RawBody: []byte(`{"model":"seed-audio-1.5","scenario":"omni-dubbing","prompt":"你好世界","voice_id":"zh_1","video_urls":["https://files.example.com/v.mp4"]}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 0.04, tAudio.UnitPrice, 1e-9)
	require.InDelta(t, 0.20, tAudio.HoldAmount, 1e-8) // min 5s * 0.04

	settledAudio, err := svc.SyncTask(ctx, tAudio.TaskID)
	require.NoError(t, err)
	require.Equal(t, 14, settledAudio.BillingSeconds)
	require.InDelta(t, 0.56, settledAudio.ActualCost, 1e-8)

	// 5) 图片分组定价（账号无价格，仅分组配置 ref=0.02, 1K=0.10, 2K=0.20）
	tImage, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &imageGroupID,
		RawBody: []byte(`{"model":"seedream-5.5","prompt":"poster","size":"1K","image":["https://files.example.com/a.png"],"provider_options":{"layer":true,"layer_max_count":4}}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 0.42, tImage.HoldAmount, 1e-8) // 1*0.02 + 4*0.10

	settledImage, err := svc.SyncTask(ctx, tImage.TaskID)
	require.NoError(t, err)
	require.InDelta(t, 0.32, settledImage.ActualCost, 1e-8) // 1*0.02 + 0.10 + 0.20

	// 总扣除余额校对：19.76 + 0.78 + 5.00 + 0.56 + 0.32 = 26.42
	require.InDelta(t, 200.0-26.42, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)
}

func TestAsyncMediaGatewayService_LegacyAccountPricingFallbackAndGroupPrecedence(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})

	pricedGroupID := int64(1)
	legacyGroupID := int64(2)

	legacyAcc := &Account{
		ID:          801,
		Name:        "legacy-video-acc",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "vk", "base_url": "https://upstream.example.com"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
				"video_pricing": map[string]any{
					"without_video_input_price_per_sec": 0.10,
					"with_video_input_price_per_sec":    0.20,
					"video_input_duration_rule":         VideoInputDurationRuleOutputOnly,
				},
			},
		},
	}

	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			pricedGroupID: {
				ID:             pricedGroupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoPricing: &AsyncVideoPricing{
						WithoutVideoInputPricePerSec: float64Ptr(0.50),
						WithVideoInputPricePerSec:    float64Ptr(0.80),
						VideoInputDurationRule:       VideoInputDurationRuleOutputOnly,
					},
				},
			},
			legacyGroupID: {
				ID:             legacyGroupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				// AsyncPricingConfig == nil -> 兼容回落至旧账号 extra.async_config
			},
		},
	}

	var seq int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/v1/videos" {
				seq++
				return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": fmt.Sprintf("up_fb_%d", seq), "status": "queued"}), nil
			}
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"status":    "completed",
				"video_url": "https://cdn.example.com/v.mp4",
				"usage":     map[string]any{"output_video_duration": 6.0},
			}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(legacyAcc),
		groupRepo,
		nil, nil, nil, upstream, nil,
	)

	// 分组已配置定价 -> 分组 0.50/s 优先于旧账号 0.10/s
	tGroup, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &pricedGroupID,
		RawBody: []byte(`{"model":"sdj-2.6","prompt":"a","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 2.50, tGroup.HoldAmount, 1e-8)
	sGroup, err := svc.SyncTask(ctx, tGroup.TaskID)
	require.NoError(t, err)
	require.InDelta(t, 3.00, sGroup.ActualCost, 1e-8)

	// 分组未配置定价 -> 平滑回落至旧账号 0.10/s
	tLegacy, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &legacyGroupID,
		RawBody: []byte(`{"model":"sdj-2.6","prompt":"b","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	require.Equal(t, "seedance-2.6", tLegacy.Model)
	require.Equal(t, "sdj-2.6", tLegacy.UpstreamModel)
	require.InDelta(t, 0.50, tLegacy.HoldAmount, 1e-8)
	sLegacy, err := svc.SyncTask(ctx, tLegacy.TaskID)
	require.NoError(t, err)
	require.InDelta(t, 0.60, sLegacy.ActualCost, 1e-8)
}

func TestAsyncMediaGatewayService_StandardSeedanceNames_UpstreamMappingAndCompatibility(t *testing.T) {
	ctx := context.Background()
	groupID := int64(50)

	newTestSvc := func(acc *Account, seenModels *[]string) *AsyncMediaGatewayService {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 500.0})
		groupRepo := &fakeAsyncGroupRepo{
			groups: map[int64]*Group{
				groupID: {
					ID:             groupID,
					Platform:       PlatformAsyncVideo,
					RateMultiplier: 1.0,
					AsyncPricingConfig: &AsyncGroupPricingConfig{
						VideoModelPrices: map[string]*AsyncVideoPricing{
							"seedance-2.0": {
								WithoutVideoInputPricePerSec: float64Ptr(0.10),
							},
							"seedance-2.0-fast": {
								WithoutVideoInputPricePerSec: float64Ptr(0.08),
							},
							"seedance-2.6": {
								WithoutVideoInputPricePerSec: float64Ptr(0.30),
							},
						},
					},
				},
			},
		}
		var seq int
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				raw, _ := io.ReadAll(req.Body)
				var payload map[string]any
				_ = json.Unmarshal(raw, &payload)
				if m, ok := payload["model"].(string); ok {
					*seenModels = append(*seenModels, m)
				}
				seq++
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"task_id": fmt.Sprintf("up_std_%d", seq),
					"status":  "queued",
				}), nil
			},
		}
		return NewAsyncMediaGatewayService(
			taskRepo, billingRepo, nil, nil,
			newFakeAsyncAccountRepo(acc), groupRepo,
			nil, nil, nil, upstream, nil,
		)
	}

	// 1. Unmapped account: seedance-2.0 / seedance-2.0-fast / seedance-2.6 automatically map to sdj-* upstream,
	//    while task.Model stays canonical seedance-*
	var unmappedSeen []string
	unmappedAcc := &Account{
		ID: 901, Name: "unmapped-acc", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"api_key": "k1"},
	}
	svc1 := newTestSvc(unmappedAcc, &unmappedSeen)
	for _, tc := range []struct {
		reqModel     string
		wantModel    string
		wantUpstream string
	}{
		{"seedance-2.0", "seedance-2.0", "sdj-2.0"},
		{"seedance-2.0-fast", "seedance-2.0-fast", "sdj-2.0-fast"},
		{"seedance-2.6", "seedance-2.6", "sdj-2.6"},
		{"sdj-2.6", "seedance-2.6", "sdj-2.6"},
	} {
		task, err := svc1.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(fmt.Sprintf(`{"model":%q,"prompt":"sunset","resolution":"720p","duration":5}`, tc.reqModel)),
		})
		require.NoError(t, err, tc.reqModel)
		require.Equal(t, tc.wantModel, task.Model, tc.reqModel)
		require.Equal(t, tc.wantUpstream, task.UpstreamModel, tc.reqModel)
	}
	require.Equal(t, []string{"sdj-2.0", "sdj-2.0-fast", "sdj-2.6", "sdj-2.6"}, unmappedSeen)

	// 2. Explicit custom mapping vs identity mapping vs legacy alias mapping on account
	var mappedSeen []string
	mappedAcc := &Account{
		ID: 902, Name: "mapped-acc", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{
			"api_key": "k2",
			"model_mapping": map[string]any{
				"seedance-2.0":      "custom-upstream-id", // explicit override respected
				"seedance-2.0-fast": "seedance-2.0-fast",  // identity mapping falls back to sdj-2.0-fast
				"sdj-2.6":           "sdj-2.6",            // legacy key still matches seedance-2.6 request
			},
		},
	}
	svc2 := newTestSvc(mappedAcc, &mappedSeen)
	for _, tc := range []struct {
		reqModel     string
		wantUpstream string
	}{
		{"seedance-2.0", "custom-upstream-id"},
		{"seedance-2.0-fast", "sdj-2.0-fast"},
		{"seedance-2.6", "sdj-2.6"},
	} {
		task, err := svc2.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(fmt.Sprintf(`{"model":%q,"prompt":"sunset","resolution":"720p","duration":5}`, tc.reqModel)),
		})
		require.NoError(t, err, tc.reqModel)
		require.Equal(t, tc.reqModel, task.Model)
		require.Equal(t, tc.wantUpstream, task.UpstreamModel)
	}
	require.Equal(t, []string{"custom-upstream-id", "sdj-2.0-fast", "sdj-2.6"}, mappedSeen)
}

func TestAsyncMediaGatewayService_AntiLossUnpricedRejectionAndExplicitZero(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})

	vidGroupID := int64(60)
	audGroupID := int64(61)
	imgGroupID := int64(62)

	vidAcc := &Account{
		ID: 910, Name: "vid", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "vk"},
	}
	audAcc := &Account{
		ID: 911, Name: "aud", Platform: PlatformAsyncAudio, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "ak"},
	}
	imgAcc := &Account{
		ID: 912, Name: "img", Platform: PlatformAsyncImage, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "ik"},
	}

	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			vidGroupID: {
				ID:             vidGroupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					// Per-model pricing ONLY (no global VideoPricing fallback):
					// - seedance-2.6 only prices 720p (without video input) -> 4k and with-video-input MUST fail 400!
					// - seedance-2.0 explicitly configures 0.0 for free testing -> MUST succeed at 0 cost!
					// - seedance-2.5 is omitted -> MUST fail 400!
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"seedance-2.6": {
							VideoInputDurationRule: VideoInputDurationRuleOutputOnly,
							ResolutionPrices: map[string]VideoResolutionPricing{
								"720p": {WithoutVideoInputPricePerSec: float64Ptr(0.338)},
							},
						},
						"seedance-2.0": {
							WithoutVideoInputPricePerSec: float64Ptr(0.0),
						},
					},
				},
			},
			audGroupID: {
				ID:             audGroupID,
				Platform:       PlatformAsyncAudio,
				RateMultiplier: 1.0,
				// No pricing configured at all
			},
			imgGroupID: {
				ID:             imgGroupID,
				Platform:       PlatformAsyncImage,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						// Only 1K configured (no 2K, no default) -> 2K MUST fail 400!
						"seedream-5.5": {Price1K: float64Ptr(0.10)},
					},
				},
			},
		},
	}

	var upstreamCalls int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			upstreamCalls++
			return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": fmt.Sprintf("up_al_%d", upstreamCalls), "status": "queued"}), nil
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(vidAcc, audAcc, imgAcc),
		groupRepo,
		nil, nil, nil, upstream, nil,
	)

	// 1. Unpriced 4k tier on seedance-2.6 -> rejected 400 before upstream or billing
	_, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &vidGroupID,
		RawBody: []byte(`{"model":"seedance-2.6","prompt":"4k test","resolution":"4k","duration":5}`),
	})
	var valErr *AsyncMediaValidationError
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Contains(t, valErr.Message, "seedance-2.6")
	require.Contains(t, valErr.Message, "4k")
	require.Equal(t, 0, upstreamCalls)
	require.Equal(t, 0, billingRepo.reserveCalls)

	// 2. Unpriced with-video-input direction on seedance-2.6 720p -> rejected 400
	_, err = svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &vidGroupID,
		RawBody: []byte(`{"model":"seedance-2.6","prompt":"ref test","resolution":"720p","duration":5,"video_urls":["https://files.example.com/a.mp4"]}`),
	})
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Equal(t, 0, upstreamCalls)

	// 3. Unpriced model seedance-2.5 in the same group -> rejected 400
	_, err = svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &vidGroupID,
		RawBody: []byte(`{"model":"seedance-2.5","prompt":"other model","resolution":"720p","duration":5}`),
	})
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Equal(t, 0, upstreamCalls)

	// 4. Unpriced audio group -> rejected 400
	_, err = svc.SubmitAudio(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &audGroupID,
		RawBody: []byte(`{"model":"seed-audio-1.5","scenario":"text-reading","voice_id":"v1","prompt":"hello"}`),
	})
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Equal(t, 0, upstreamCalls)

	// 5. Unpriced 2K tier on seedream-5.5 -> rejected 400
	_, err = svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &imgGroupID,
		RawBody: []byte(`{"model":"seedream-5.5","prompt":"poster","size":"2K"}`),
	})
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Equal(t, 0, upstreamCalls)

	// 6. Explicitly configured 0.0 price (free test) on seedance-2.0 -> succeeds at 0 cost!
	freeTask, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &vidGroupID,
		RawBody: []byte(`{"model":"seedance-2.0","prompt":"free test","resolution":"720p","duration":5}`),
	})
	require.NoError(t, err)
	require.Equal(t, "seedance-2.0", freeTask.Model)
	require.Equal(t, "sdj-2.0", freeTask.UpstreamModel)
	require.InDelta(t, 0.0, freeTask.HoldAmount, 1e-9)
	require.Equal(t, 1, upstreamCalls)
}

func TestBuildVideoUpstreamPayload_UnifiedNormalizationAndDeduplication(t *testing.T) {
	mustMap := func(t *testing.T, v any) map[string]any {
		t.Helper()
		m, ok := v.(map[string]any)
		require.True(t, ok)
		return m
	}
	mustSlice := func(t *testing.T, v any) []any {
		t.Helper()
		s, ok := v.([]any)
		require.True(t, ok)
		return s
	}

	t.Run("top-level aliases converted cleanly to content[] without legacy fields", func(t *testing.T) {
		raw := []byte(`{
			"model": "seedance-2.5",
			"prompt": "cinematic night street",
			"reference_images": ["https://cdn.example.com/char.png"],
			"referenceVideos": ["https://cdn.example.com/motion.mp4"],
			"audio_urls": ["https://cdn.example.com/bgm.mp3"],
			"quality": "4K",
			"aspect_ratio": "ADAPTIVE",
			"seconds": "10",
			"task_type": "reference",
			"generateAudio": true,
			"seed": 12345,
			"watermark": false,
			"callback_url": "https://hooks.example.com/video"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "sdj-2.5")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))

		require.Equal(t, "sdj-2.5", out["model"])
		require.Equal(t, "4k", out["resolution"])
		require.Equal(t, "adaptive", out["ratio"])
		require.Equal(t, float64(10), out["duration"])
		require.Equal(t, "auto", out["omni_reference_task_type"])
		require.Equal(t, true, out["generate_audio"])
		require.Equal(t, float64(12345), out["seed"])
		require.Equal(t, false, out["watermark"])
		require.Equal(t, "https://hooks.example.com/video", out["callback_url"])

		// Legacy aliases must be stripped so upstream never double-counts or rejects aliases.
		for _, forbidden := range []string{
			"prompt", "reference_images", "referenceVideos", "audio_urls",
			"quality", "aspect_ratio", "seconds", "task_type", "generateAudio",
		} {
			_, exists := out[forbidden]
			require.Falsef(t, exists, "upstream payload must not retain legacy alias %q", forbidden)
		}

		content := mustSlice(t, out["content"])
		require.Len(t, content, 4)
		require.Equal(t, "text", mustMap(t, content[0])["type"])
		require.Equal(t, "cinematic night street", mustMap(t, content[0])["text"])
		require.Equal(t, "reference_image", mustMap(t, content[1])["role"])
		require.Equal(t, "reference_video", mustMap(t, content[2])["role"])
		require.Equal(t, "reference_audio", mustMap(t, content[3])["role"])
	})

	t.Run("content[] + duplicate top-level aliases deduplicated while preserving content[] order", func(t *testing.T) {
		raw := []byte(`{
			"model": "happywan",
			"prompt": "follow motion",
			"content": [
				{"type": "video_url", "role": "reference_video", "video_url": {"url": "https://cdn.example.com/v1.mp4"}},
				{"type": "text", "text": "follow motion"},
				{"type": "image_url", "role": "reference_image", "image_url": {"url": "https://cdn.example.com/img1.png"}}
			],
			"reference_videos": ["https://cdn.example.com/v1.mp4", "https://cdn.example.com/v2.mp4"],
			"reference_images": ["https://cdn.example.com/img1.png"],
			"resolution": "1080P",
			"ratio": "16:9",
			"duration": 12,
			"task_type": "extend"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "happywan")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, "happywan", out["model"])
		require.Equal(t, "1080p", out["resolution"])
		require.Equal(t, "extend", out["omni_reference_task_type"])
		_, hasTopPrompt := out["prompt"]
		require.False(t, hasTopPrompt)
		_, hasTopRefVid := out["reference_videos"]
		require.False(t, hasTopRefVid)

		content := mustSlice(t, out["content"])
		// Order preserved: v1, text, img1, then non-duplicate v2
		require.Len(t, content, 4)
		require.Equal(t, "https://cdn.example.com/v1.mp4", mustMap(t, mustMap(t, content[0])["video_url"])["url"])
		require.Equal(t, "text", mustMap(t, content[1])["type"])
		require.Equal(t, "https://cdn.example.com/img1.png", mustMap(t, mustMap(t, content[2])["image_url"])["url"])
		require.Equal(t, "https://cdn.example.com/v2.mp4", mustMap(t, mustMap(t, content[3])["video_url"])["url"])
	})

	t.Run("first_frame and last_frame top-level aliases become canonical content[] roles", func(t *testing.T) {
		raw := []byte(`{
			"model": "seedance-2.0",
			"prompt": "sunrise to sunset",
			"first_frame": "https://cdn.example.com/first.jpg",
			"last_frame": "https://cdn.example.com/last.jpg",
			"resolution": "720p",
			"duration": 6
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "sdj-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, "sdj-2.0", out["model"])
		_, hasOmniType := out["omni_reference_task_type"]
		require.False(t, hasOmniType, "seedance-2.0 must omit omni_reference_task_type")
		_, hasFirstTop := out["first_frame"]
		require.False(t, hasFirstTop)

		content := mustSlice(t, out["content"])
		require.Len(t, content, 3)
		require.Equal(t, "text", mustMap(t, content[0])["type"])
		require.Equal(t, "first_frame", mustMap(t, content[1])["role"])
		require.Equal(t, "last_frame", mustMap(t, content[2])["role"])
	})

	t.Run("seedance-2.5 draft_task_id upgrade emits minimal clean payload", func(t *testing.T) {
		raw := []byte(`{
			"model": "seedance-2.5",
			"content": [{"type": "draft_task", "draft_task": {"id": "task_draft_123"}}],
			"resolution": "4K",
			"watermark": false,
			"callback_url": "https://hooks.example.com/upgrade"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "sdj-2.5")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, "sdj-2.5", out["model"])
		require.Equal(t, "task_draft_123", out["draft_task_id"])
		require.Equal(t, "4k", out["resolution"])
		require.Equal(t, false, out["watermark"])
		require.Equal(t, "https://hooks.example.com/upgrade", out["callback_url"])
		for _, forbidden := range []string{"content", "ratio", "duration", "draft", "omni_reference_task_type", "generate_audio"} {
			_, exists := out[forbidden]
			require.Falsef(t, exists, "draft upgrade payload must not contain %q", forbidden)
		}
	})
}

func TestAsyncMediaGatewayService_ImageLayerPriceSubmitAndSettle(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 50.0})
	usageRepo := &fakeAsyncUsageLogRepo{}

	layerOnlyGroupID := int64(401)
	fullPricedGroupID := int64(402)
	freeLayerGroupID := int64(403)
	legacyPartialGroupID := int64(404)

	imgAcc := &Account{
		ID:          901,
		Name:        "seedream-acc",
		Platform:    PlatformAsyncImage,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"api_key": "sk-img"},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}

	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			layerOnlyGroupID: {
				ID:             layerOnlyGroupID,
				Platform:       PlatformAsyncImage,
				RateMultiplier: 1.5,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						// 仅配置 layer_price + reference_image_price（无像素分档）
						"seedream-5.5": {
							ReferenceImagePrice: float64Ptr(0.02),
							LayerPrice:          float64Ptr(0.05),
						},
					},
				},
			},
			fullPricedGroupID: {
				ID:             fullPricedGroupID,
				Platform:       PlatformAsyncImage,
				RateMultiplier: 2.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						// 同时配置像素分档与图层拆解单价
						"seedream-5.5": {
							ReferenceImagePrice: float64Ptr(0.01),
							Price1K:             float64Ptr(0.10),
							Price2K:             float64Ptr(0.25),
							DefaultPrice:        float64Ptr(0.40),
							LayerPrice:          float64Ptr(0.04),
						},
					},
				},
			},
			freeLayerGroupID: {
				ID:             freeLayerGroupID,
				Platform:       PlatformAsyncImage,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						// 显式 0 元图层拆解单价（即使配了 price_1k 也必须按 0 元计费）
						"seedream-5.5": {
							Price1K:    float64Ptr(0.10),
							LayerPrice: float64Ptr(0.0),
						},
					},
				},
			},
			legacyPartialGroupID: {
				ID:             legacyPartialGroupID,
				Platform:       PlatformAsyncImage,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					ImageModelPrices: map[string]*AsyncImagePricing{
						// 未配 layer_price，且仅配了 1K（无 2K 与 default_price）
						"seedream-5.5": {
							Price1K: float64Ptr(0.10),
						},
					},
				},
			},
		},
	}

	var submitCount int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/v1/images/tasks" {
				submitCount++
				return jsonHTTPResponse(http.StatusAccepted, map[string]any{
					"task_id": fmt.Sprintf("up_layer_%d", submitCount),
					"status":  "queued",
				}), nil
			}
			switch req.URL.Path {
			case "/v1/images/tasks/up_layer_1":
				// 实际拆出 3 层（混合 1K/2K/无尺寸） -> 退还 5 层预扣
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":   "completed",
					"progress": 100,
					"images": []map[string]any{
						{"url": "https://cdn.example.com/l0.png", "size": "1024x1024", "layer": map[string]any{"index": 0, "label": "bg"}},
						{"url": "https://cdn.example.com/l1.png", "size": "2048x2048", "layer": map[string]any{"index": 1, "label": "fg"}},
						{"url": "https://cdn.example.com/l2.png", "layer": map[string]any{"index": 2, "label": "text"}},
					},
				}), nil
			case "/v1/images/tasks/up_layer_2":
				// 预扣 3 层，实际拆出 5 层 -> 补扣 2 层差额！
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":   "completed",
					"progress": 100,
					"images": []map[string]any{
						{"url": "https://cdn.example.com/a0.png", "size": "1024x1024", "layer": map[string]any{"index": 0}},
						{"url": "https://cdn.example.com/a1.png", "size": "2048x2048", "layer": map[string]any{"index": 1}},
						{"url": "https://cdn.example.com/a2.png", "size": "4096x2160", "layer": map[string]any{"index": 2}},
						{"url": "https://cdn.example.com/a3.png", "size": "2048x2048", "layer": map[string]any{"index": 3}},
						{"url": "https://cdn.example.com/a4.png", "size": "1024x1024", "layer": map[string]any{"index": 4}},
					},
				}), nil
			case "/v1/images/tasks/up_layer_3":
				// 普通生图（非图层拆解），返回 1 张 1K + 1 张 2K
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":   "completed",
					"progress": 100,
					"images": []map[string]any{
						{"url": "https://cdn.example.com/n0.png", "size": "1024x1024"},
						{"url": "https://cdn.example.com/n1.png", "size": "2048x2048"},
					},
				}), nil
			case "/v1/images/tasks/up_layer_4":
				// 显式 0 元图层拆解返回 4 层
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"status":   "completed",
					"progress": 100,
					"images": []map[string]any{
						{"url": "https://cdn.example.com/z0.png", "size": "1024x1024"},
						{"url": "https://cdn.example.com/z1.png", "size": "1024x1024"},
						{"url": "https://cdn.example.com/z2.png", "size": "1024x1024"},
						{"url": "https://cdn.example.com/z3.png", "size": "1024x1024"},
					},
				}), nil
			default:
				return jsonHTTPResponse(http.StatusNotFound, map[string]any{"error": "unexpected"}), nil
			}
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(imgAcc),
		groupRepo,
		nil, usageRepo, nil, upstream, nil,
	)

	// 1. 仅配 layer_price 的分组：普通生图被 400 pricing_not_configured 拦截，防止漏配像素分档
	_, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &layerOnlyGroupID,
		RawBody: []byte(`{"model":"seedream-5.5","prompt":"normal poster","size":"2K"}`),
	})
	var valErr *AsyncMediaValidationError
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Equal(t, 0, submitCount)

	// 2. 仅配 layer_price 的分组：图层拆解（未传 layer_max_count -> 默认 8 层预扣）+ 实际 3 层多退结算
	t1, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &layerOnlyGroupID,
		RawBody: []byte(`{
			"model": "seedream-5.5",
			"size": "2K",
			"image": ["https://files.example.com/ref.png"],
			"provider_options": {"layer": true}
		}`),
	})
	require.NoError(t, err)
	require.Equal(t, true, t1.RequestSummary["layer"])
	require.InDelta(t, 0.05, t1.UnitPrice, 1e-9)
	// 预扣：(1*0.02 + 8*0.05) * 1.5 = 0.63
	require.InDelta(t, 0.63, t1.HoldAmount, 1e-8)

	s1, err := svc.SyncTask(ctx, t1.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskBillingStatusSettled, s1.BillingStatus)
	require.InDelta(t, 0.05, s1.UnitPrice, 1e-9)
	// 结算：(1*0.02 + 3*0.05) * 1.5 = 0.255（退还 0.375）
	require.InDelta(t, 0.255, s1.ActualCost, 1e-8)
	require.InDelta(t, 50.0-0.255, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)
	require.Len(t, usageRepo.logs, 1)
	require.Equal(t, 3, usageRepo.logs[0].ImageCount)
	require.InDelta(t, 0.255, usageRepo.logs[0].ActualCost, 1e-8)

	// 3. 同时配像素分档与 layer_price：图层拆解优先走 layer_price，预扣 3 层、实际 5 层精准补扣！
	t2, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &fullPricedGroupID,
		RawBody: []byte(`{
			"model": "seedream-5.5",
			"size": "2K",
			"image": ["https://files.example.com/ref2.png"],
			"provider_options": {"layer": true, "layer_max_count": 3}
		}`),
	})
	require.NoError(t, err)
	require.Equal(t, true, t2.RequestSummary["layer"])
	require.InDelta(t, 0.04, t2.UnitPrice, 1e-9)
	// 预扣：(1*0.01 + 3*0.04) * 2.0 = 0.26（不走 price_2k=0.25）
	require.InDelta(t, 0.26, t2.HoldAmount, 1e-8)

	s2, err := svc.SyncTask(ctx, t2.TaskID)
	require.NoError(t, err)
	require.InDelta(t, 0.04, s2.UnitPrice, 1e-9)
	// 结算：(1*0.01 + 5*0.04) * 2.0 = 0.42（少补 0.16！）
	require.InDelta(t, 0.42, s2.ActualCost, 1e-8)
	require.InDelta(t, 50.0-0.255-0.42, billingRepo.balance[10], 1e-6)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-6)

	// 4. 同分组普通生图（layer=false）：仍严格走像素分档（2K=0.25 预扣，1K+2K 结算）
	t3, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &fullPricedGroupID,
		RawBody: []byte(`{
			"model": "seedream-5.5",
			"prompt": "product shot",
			"size": "2K",
			"n": 2,
			"image": ["https://files.example.com/ref3.png"]
		}`),
	})
	require.NoError(t, err)
	require.Equal(t, false, t3.RequestSummary["layer"])
	require.InDelta(t, 0.25, t3.UnitPrice, 1e-9)
	// 预扣：(1*0.01 + 2*0.25) * 2.0 = 1.02
	require.InDelta(t, 1.02, t3.HoldAmount, 1e-8)

	s3, err := svc.SyncTask(ctx, t3.TaskID)
	require.NoError(t, err)
	// 结算：(1*0.01 + 0.10 + 0.25) * 2.0 = 0.72
	require.InDelta(t, 0.72, s3.ActualCost, 1e-8)
	require.InDelta(t, 50.0-0.255-0.42-0.72, billingRepo.balance[10], 1e-6)

	// 5. 显式 0 元 layer_price（同时配了 price_1k=0.10）：严格按 0 元放行与结算
	t4, err := svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &freeLayerGroupID,
		RawBody: []byte(`{
			"model": "seedream-5.5",
			"size": "1K",
			"image": ["https://files.example.com/ref4.png"],
			"provider_options": {"layer": true, "layer_max_count": 4}
		}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 0.0, t4.UnitPrice, 1e-9)
	require.InDelta(t, 0.0, t4.HoldAmount, 1e-9)

	s4, err := svc.SyncTask(ctx, t4.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskBillingStatusSettled, s4.BillingStatus)
	require.InDelta(t, 0.0, s4.ActualCost, 1e-9)
	require.InDelta(t, 50.0-0.255-0.42-0.72, billingRepo.balance[10], 1e-6)

	// 6. 未配 layer_price 且请求分辨率档位（2K）与 default_price 均未配 -> 400 pricing_not_configured
	_, err = svc.SubmitImage(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &legacyPartialGroupID,
		RawBody: []byte(`{
			"model": "seedream-5.5",
			"size": "2K",
			"image": ["https://files.example.com/ref5.png"],
			"provider_options": {"layer": true}
		}`),
	})
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Equal(t, 4, submitCount)
}

func TestAsyncMediaBuildVideoUpstreamPayload_MuseVideo20(t *testing.T) {
	t.Run("text-to-video from top-level aliases translates to clean Muse JSON", func(t *testing.T) {
		raw := []byte(`{
			"model": "musevideo-2.0",
			"prompt": "清晨阳光洒在平静的海面上",
			"seconds": 8,
			"quality": "720P",
			"aspect_ratio": "16:9",
			"seed": 42,
			"watermark": false
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)
		require.Equal(t, "muse-video-2.0", parsed.Model)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":      "muse-video-2.0",
			"prompt":     "清晨阳光洒在平静的海面上",
			"duration":   float64(8),
			"resolution": "720p",
			"ratio":      "16:9",
		}, out)
	})

	t.Run("text-to-video from content[] strips content and sets prompt", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse-video-2.0",
			"content": [{"type": "text", "text": "海浪慢动作镜头"}],
			"duration": 30,
			"resolution": "720p",
			"ratio": "adaptive"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":      "muse-video-2.0",
			"prompt":     "海浪慢动作镜头",
			"duration":   float64(30),
			"resolution": "720p",
			"ratio":      "adaptive",
		}, out)
		require.NotContains(t, out, "content")
	})

	t.Run("multimodal reference from content[] maps to camelCase referenceImages/referenceVideos/referenceAudios", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse-video-2.0",
			"content": [
				{"type": "text", "text": "结合参考图主体与风格生成连续镜头"},
				{"type": "image_url", "role": "reference_image", "image_url": {"url": "https://example.com/1.jpg"}},
				{"type": "video_url", "role": "reference_video", "video_url": {"url": "https://example.com/1.mp4"}},
				{"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://example.com/1.mp3"}}
			],
			"duration": 10,
			"resolution": "720p",
			"ratio": "16:9"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":           "muse-video-2.0",
			"prompt":          "结合参考图主体与风格生成连续镜头",
			"duration":        float64(10),
			"resolution":      "720p",
			"ratio":           "16:9",
			"referenceImages": []any{"https://example.com/1.jpg"},
			"referenceVideos": []any{"https://example.com/1.mp4"},
			"referenceAudios": []any{"https://example.com/1.mp3"},
		}, out)
		for _, forbidden := range []string{"content", "reference_images", "reference_videos", "reference_audios", "task_type", "omni_reference_task_type"} {
			require.NotContains(t, out, forbidden)
		}
	})

	t.Run("multimodal reference from snake_case top-level omits empty reference arrays", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse_video_2.0",
			"prompt": "仅参考图与视频",
			"reference_images": ["https://example.com/img1.jpg", "https://example.com/img2.jpg"],
			"reference_videos": ["https://example.com/vid1.mp4"],
			"seconds": 12,
			"ratio": "9:16"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":           "muse-video-2.0",
			"prompt":          "仅参考图与视频",
			"duration":        float64(12),
			"resolution":      "720p",
			"ratio":           "9:16",
			"referenceImages": []any{"https://example.com/img1.jpg", "https://example.com/img2.jpg"},
			"referenceVideos": []any{"https://example.com/vid1.mp4"},
		}, out)
		require.NotContains(t, out, "referenceAudios")
		require.NotContains(t, out, "seconds")
		require.NotContains(t, out, "reference_images")
		require.NotContains(t, out, "reference_videos")
	})

	t.Run("first/last frame from content[] maps to first_image/last_image and strips ratio", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse-video-2.0",
			"content": [
				{"type": "text", "text": "从首帧自然平滑过渡到尾帧"},
				{"type": "image_url", "role": "first_frame", "image_url": {"url": "https://example.com/first.jpg"}},
				{"type": "image_url", "role": "last_frame", "image_url": {"url": "https://example.com/last.jpg"}}
			],
			"duration": 5,
			"resolution": "720p",
			"ratio": "16:9"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":       "muse-video-2.0",
			"prompt":      "从首帧自然平滑过渡到尾帧",
			"duration":    float64(5),
			"resolution":  "720p",
			"first_image": "https://example.com/first.jpg",
			"last_image":  "https://example.com/last.jpg",
		}, out)
		require.NotContains(t, out, "ratio", "first/last frame mode MUST omit ratio for Muse Video 2.0")
		require.NotContains(t, out, "first_frame")
		require.NotContains(t, out, "last_frame")
		require.NotContains(t, out, "content")
	})

	t.Run("first frame only from top-level omits last_image and ratio", func(t *testing.T) {
		raw := []byte(`{
			"model": "muse-video-2.0",
			"prompt": "单首帧起镜",
			"first_frame": "https://example.com/start.jpg",
			"duration": 6,
			"ratio": "9:16"
		}`)
		parsed, spec, err := ValidateAsyncVideoRequest(raw)
		require.NoError(t, err)

		outBytes, err := buildVideoUpstreamPayload(raw, parsed, spec, "muse-video-2.0")
		require.NoError(t, err)

		var out map[string]any
		require.NoError(t, json.Unmarshal(outBytes, &out))
		require.Equal(t, map[string]any{
			"model":       "muse-video-2.0",
			"prompt":      "单首帧起镜",
			"duration":    float64(6),
			"resolution":  "720p",
			"first_image": "https://example.com/start.jpg",
		}, out)
		require.NotContains(t, out, "last_image")
		require.NotContains(t, out, "ratio")
	})
}

func TestAsyncMediaGatewayService_MuseVideo20SubmitPollSettleAndRefund(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 50.0})
	usageRepo := &fakeAsyncUsageLogRepo{}

	pricedGroupID := int64(501)
	unpricedGroupID := int64(502)

	acc := &Account{
		ID:          950,
		Name:        "muse-video-acc",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":  "sk-muse-key",
			"base_url": "https://api.mai-token.com",
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}

	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			pricedGroupID: {
				ID:             pricedGroupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"muse-video-2.0": {
							VideoInputDurationRule: VideoInputDurationRuleOutputOnly,
							ResolutionPrices: map[string]VideoResolutionPricing{
								"720p": {
									WithoutVideoInputPricePerSec: AsyncPricePtr(0.07),
									WithVideoInputPricePerSec:    AsyncPricePtr(0.07),
								},
							},
						},
					},
				},
			},
			unpricedGroupID: {
				ID:             unpricedGroupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
			},
		},
	}

	var submitSeq int
	var capturedBodies []map[string]any
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && req.URL.Path == "/v1/videos":
				submitSeq++
				raw, _ := io.ReadAll(req.Body)
				var parsed map[string]any
				_ = json.Unmarshal(raw, &parsed)
				capturedBodies = append(capturedBodies, parsed)
				// Muse Video 2.0 upstream returns "id" (not "task_id").
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":     fmt.Sprintf("muse_up_%d", submitSeq),
					"status": "queued",
				}), nil

			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/muse_up_1":
				// Completed with top-level "url" field.
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":         "muse_up_1",
					"status":     "completed",
					"progress":   100,
					"url":        "https://cdn.mai-token.com/muse_1.mp4",
					"duration":   10,
					"resolution": "720p",
				}), nil

			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/muse_up_2":
				// Completed with "video_url" field (no explicit duration -> uses requested duration).
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":        "muse_up_2",
					"status":    "completed",
					"video_url": "https://cdn.mai-token.com/muse_2.mp4",
				}), nil

			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/muse_up_3":
				// Completed with "artifacts" array.
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":     "muse_up_3",
					"status": "completed",
					"artifacts": []map[string]any{
						{"url": "https://cdn.mai-token.com/muse_3.mp4", "kind": "video", "size": "720p", "duration": 6},
					},
				}), nil

			case req.Method == http.MethodGet && req.URL.Path == "/v1/videos/muse_up_4":
				// Failed -> full refund.
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":     "muse_up_4",
					"status": "failed",
					"error":  map[string]any{"message": "upstream generation failed"},
				}), nil
			default:
				return jsonHTTPResponse(http.StatusNotFound, map[string]any{"error": "not found"}), nil
			}
		},
	}

	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		&fakeAsyncAccountRepo{accounts: map[int64]*Account{950: acc}},
		groupRepo, nil, usageRepo, nil, upstream, nil,
	)

	// 1. Unpriced group -> anti-loss HTTP 400 pricing_not_configured, upstream never called
	_, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &unpricedGroupID,
		RawBody: []byte(`{"model":"muse-video-2.0","prompt":"no price","duration":5}`),
	})
	var valErr *AsyncMediaValidationError
	require.ErrorAs(t, err, &valErr)
	require.Equal(t, "pricing_not_configured", valErr.Code)
	require.Empty(t, capturedBodies)

	// 2. Multimodal reference (alias musevideo-2.0) -> submit returns "id", poll returns top-level "url", billed output_only (10s * 0.07 = 0.70)
	t1, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &pricedGroupID,
		RawBody: []byte(`{
			"model": "musevideo-2.0",
			"prompt": "follow video motion",
			"duration": 10,
			"resolution": "720p",
			"ratio": "16:9",
			"reference_images": ["https://files.example.com/1.jpg"],
			"reference_videos": ["https://files.example.com/1.mp4"],
			"reference_audios": ["https://files.example.com/1.mp3"]
		}`),
	})
	require.NoError(t, err)
	require.Equal(t, "muse-video-2.0", t1.Model)
	require.Equal(t, "muse-video-2.0", t1.UpstreamModel)
	require.Equal(t, "muse_up_1", t1.UpstreamTaskID)
	require.InDelta(t, 0.70, t1.HoldAmount, 1e-8)
	require.Equal(t, []any{"https://files.example.com/1.jpg"}, capturedBodies[0]["referenceImages"])
	require.Equal(t, []any{"https://files.example.com/1.mp4"}, capturedBodies[0]["referenceVideos"])
	require.Equal(t, []any{"https://files.example.com/1.mp3"}, capturedBodies[0]["referenceAudios"])

	s1, err := svc.SyncTask(ctx, t1.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusCompleted, s1.Status)
	require.Equal(t, AsyncTaskBillingStatusSettled, s1.BillingStatus)
	require.Len(t, s1.ArtifactURLs, 1)
	require.Equal(t, "https://cdn.mai-token.com/muse_1.mp4", s1.ArtifactURLs[0].URL)
	require.Equal(t, 10, s1.BillingSeconds)
	require.Equal(t, VideoInputDurationRuleOutputOnly, s1.BillingRule)
	require.InDelta(t, 0.70, s1.ActualCost, 1e-8)

	// 3. First/last frame with ratio passed -> ratio stripped upstream, poll returns "video_url", billed 5s * 0.07 = 0.35
	t2, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &pricedGroupID,
		RawBody: []byte(`{
			"model": "muse-video-2.0",
			"prompt": "frame morph",
			"first_frame": "https://files.example.com/first.jpg",
			"last_frame": "https://files.example.com/last.jpg",
			"ratio": "16:9",
			"duration": 5
		}`),
	})
	require.NoError(t, err)
	require.Equal(t, "https://files.example.com/first.jpg", capturedBodies[1]["first_image"])
	require.Equal(t, "https://files.example.com/last.jpg", capturedBodies[1]["last_image"])
	require.NotContains(t, capturedBodies[1], "ratio")

	s2, err := svc.SyncTask(ctx, t2.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusCompleted, s2.Status)
	require.Len(t, s2.ArtifactURLs, 1)
	require.Equal(t, "https://cdn.mai-token.com/muse_2.mp4", s2.ArtifactURLs[0].URL)
	require.InDelta(t, 0.35, s2.ActualCost, 1e-8)

	// 4. Poll returns "artifacts" array -> extracted & settled (6s * 0.07 = 0.42)
	t3, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &pricedGroupID,
		RawBody: []byte(`{"model":"muse-video-2.0","prompt":"artifacts test","duration":6}`),
	})
	require.NoError(t, err)
	s3, err := svc.SyncTask(ctx, t3.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusCompleted, s3.Status)
	require.Len(t, s3.ArtifactURLs, 1)
	require.Equal(t, "https://cdn.mai-token.com/muse_3.mp4", s3.ArtifactURLs[0].URL)
	require.InDelta(t, 0.42, s3.ActualCost, 1e-8)

	// 5. Failed task -> error.message extracted & 100% refunded
	balBeforeFail := billingRepo.balance[10]
	t4, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
		UserID: 10, APIKeyID: 20, GroupID: &pricedGroupID,
		RawBody: []byte(`{"model":"muse-video-2.0","prompt":"will fail","duration":20}`),
	})
	require.NoError(t, err)
	require.InDelta(t, 1.40, t4.HoldAmount, 1e-8)
	require.InDelta(t, balBeforeFail-1.40, billingRepo.balance[10], 1e-8)

	s4, err := svc.SyncTask(ctx, t4.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, s4.Status)
	require.Equal(t, "upstream generation failed", s4.ErrorMessage)
	require.Equal(t, AsyncTaskBillingStatusRefunded, s4.BillingStatus)
	require.InDelta(t, 0.0, s4.ActualCost, 1e-9)
	require.InDelta(t, balBeforeFail, billingRepo.balance[10], 1e-8)
}

func TestAsyncMediaGatewayService_VideoTimeoutConfigAndDefaults(t *testing.T) {
	// 1. 默认禁用网关主动超时（0 = 完全以上游终态为准）
	svcNilCfg := NewAsyncMediaGatewayService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	require.Equal(t, time.Duration(0), svcNilCfg.VideoTaskTimeout())

	svcZeroCfg := NewAsyncMediaGatewayService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, &config.Config{})
	require.Equal(t, time.Duration(0), svcZeroCfg.VideoTaskTimeout())

	// 2. 可通过 cfg.Gateway.AsyncVideoTaskTimeoutSeconds 显式开启兜底超时
	svc2h := NewAsyncMediaGatewayService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, &config.Config{
		Gateway: config.GatewayConfig{AsyncVideoTaskTimeoutSeconds: 7200},
	})
	require.Equal(t, 2*time.Hour, svc2h.VideoTaskTimeout())

	// 3. SetVideoTaskTimeout 支持动态调整与 <=0 关闭
	svc2h.SetVideoTaskTimeout(90 * time.Minute)
	require.Equal(t, 90*time.Minute, svc2h.VideoTaskTimeout())
	svc2h.SetVideoTaskTimeout(0)
	require.Equal(t, time.Duration(0), svc2h.VideoTaskTimeout())
	svc2h.SetVideoTaskTimeout(-5 * time.Second)
	require.Equal(t, time.Duration(0), svc2h.VideoTaskTimeout())

	// 4. 验证后台轮询与大视频 OSS 转存超时常量未被短窗口掐断
	require.Equal(t, 120*time.Second, defaultAsyncMediaUpstreamTimeout)
	require.Equal(t, 10*time.Minute, defaultAsyncMediaPollRoundTimeout)
	require.Equal(t, 10*time.Minute, defaultAsyncMediaTaskSyncTimeout)
	require.Equal(t, 300*time.Second, defaultAsyncArtifactDownloadTimeout)
	require.Equal(t, 300*time.Second, defaultAsyncOSSUploadTimeout)
}

func TestAsyncMediaGatewayService_VideoTimeoutDisabled_NeverTimesOutBeforeUpstream(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})
	groupID := int64(701)

	acc := &Account{
		ID:          970,
		Name:        "video-no-timeout-acc",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":  "sk-video-key",
			"base_url": "https://upstream.example.com",
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}
	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			groupID: {
				ID:             groupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"muse-video-2.0": {
							VideoInputDurationRule: VideoInputDurationRuleOutputOnly,
							ResolutionPrices: map[string]VideoResolutionPricing{
								"720p": {
									WithoutVideoInputPricePerSec: AsyncPricePtr(0.1),
									WithVideoInputPricePerSec:    AsyncPricePtr(0.1),
								},
							},
						},
					},
				},
			},
		},
	}

	pollResponses := map[string]func() (*http.Response, error){}
	var seq int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/v1/videos" {
				seq++
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":     fmt.Sprintf("up_long_%d", seq),
					"status": "queued",
				}), nil
			}
			if req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/v1/videos/") {
				upID := strings.TrimPrefix(req.URL.Path, "/v1/videos/")
				if fn, ok := pollResponses[upID]; ok {
					return fn()
				}
			}
			return jsonHTTPResponse(http.StatusNotFound, map[string]any{"error": "unexpected"}), nil
		},
	}

	baseTime := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	now := baseTime
	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(acc), groupRepo, nil, nil, nil, upstream, &config.Config{},
	)
	svc.SetNowFunc(func() time.Time { return now })
	require.Equal(t, time.Duration(0), svc.VideoTaskTimeout())

	submit := func() *AsyncMediaTask {
		task, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"muse-video-2.0","prompt":"long video","duration":10,"resolution":"720p"}`),
		})
		require.NoError(t, err)
		taskRepo.mu.Lock()
		taskRepo.tasks[task.TaskID].CreatedAt = baseTime
		taskRepo.mu.Unlock()
		return task
	}

	// 1. 默认禁用主动超时：即使任务已运行 10 小时，只要上游仍返回 in_progress 或单次轮询网络/5xx 报错，绝不判定超时或误退费
	tLong := submit()
	require.InDelta(t, 1.0, tLong.HoldAmount, 1e-8)
	require.InDelta(t, 99.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 1.0, billingRepo.frozen[10], 1e-8)

	now = baseTime.Add(10 * time.Hour)
	pollResponses[tLong.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, map[string]any{
			"id":       tLong.UpstreamTaskID,
			"status":   "in_progress",
			"progress": 65,
		}), nil
	}
	synced, err := svc.SyncTask(ctx, tLong.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusInProgress, synced.Status)
	require.Equal(t, 65, synced.Progress)
	require.Nil(t, synced.CompletedAt)
	require.Empty(t, synced.ErrorCode)
	require.Equal(t, AsyncTaskBillingStatusHeld, synced.BillingStatus)
	require.InDelta(t, 99.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 1.0, billingRepo.frozen[10], 1e-8)

	// 10 小时后遇到上游网络抖动/5xx：仅返回错误，保留任务等待下轮轮询，绝不转 failed 或退费
	pollResponses[tLong.UpstreamTaskID] = func() (*http.Response, error) {
		return nil, errors.New("temporary dial timeout")
	}
	_, err = svc.SyncTask(ctx, tLong.TaskID)
	require.Error(t, err)
	stored, err := taskRepo.GetByTaskID(ctx, tLong.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusInProgress, stored.Status)
	require.Nil(t, stored.CompletedAt)
	require.Equal(t, AsyncTaskBillingStatusHeld, stored.BillingStatus)
	require.InDelta(t, 99.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 1.0, billingRepo.frozen[10], 1e-8)

	// 2. 只有上游自身明确返回 timeout / expired / failed 时，网关才同步为 failed 并 100% 全额退费
	pollResponses[tLong.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, map[string]any{
			"id":     tLong.UpstreamTaskID,
			"status": "timeout",
		}), nil
	}
	timedOutByUpstream, err := svc.SyncTask(ctx, tLong.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, timedOutByUpstream.Status)
	require.Equal(t, "upstream_timeout", timedOutByUpstream.ErrorCode)
	require.NotNil(t, timedOutByUpstream.CompletedAt)
	require.Equal(t, AsyncTaskBillingStatusRefunded, timedOutByUpstream.BillingStatus)
	require.InDelta(t, 100.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)

	// 上游返回 expired -> failed + 100% 退费
	tExpired := submit()
	pollResponses[tExpired.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, map[string]any{
			"id":     tExpired.UpstreamTaskID,
			"status": "expired",
		}), nil
	}
	expiredRes, err := svc.SyncTask(ctx, tExpired.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, expiredRes.Status)
	require.Equal(t, "upstream_expired", expiredRes.ErrorCode)
	require.NotNil(t, expiredRes.CompletedAt)
	require.Equal(t, AsyncTaskBillingStatusRefunded, expiredRes.BillingStatus)
	require.InDelta(t, 100.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)

	// 上游返回 failed -> failed + 100% 退费
	tFailed := submit()
	pollResponses[tFailed.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, map[string]any{
			"id":     tFailed.UpstreamTaskID,
			"status": "failed",
			"error":  map[string]any{"code": "upstream_render_failed", "message": "render failed"},
		}), nil
	}
	failedRes, err := svc.SyncTask(ctx, tFailed.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, failedRes.Status)
	require.Equal(t, "upstream_render_failed", failedRes.ErrorCode)
	require.Equal(t, "render failed", failedRes.ErrorMessage)
	require.Equal(t, AsyncTaskBillingStatusRefunded, failedRes.BillingStatus)
	require.InDelta(t, 100.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)
}

func TestAsyncMediaGatewayService_VideoOptionalFallbackTimeout_2Hours(t *testing.T) {
	ctx := context.Background()
	taskRepo := newMemAsyncMediaTaskRepo()
	billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})
	groupID := int64(702)

	acc := &Account{
		ID:          971,
		Name:        "video-fallback-timeout-acc",
		Platform:    PlatformAsyncVideo,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"api_key":  "sk-video-key",
			"base_url": "https://upstream.example.com",
		},
		Extra: map[string]any{
			AsyncAccountConfigExtraKey: map[string]any{
				"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
			},
		},
	}
	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			groupID: {
				ID:             groupID,
				Platform:       PlatformAsyncVideo,
				RateMultiplier: 1.0,
				AsyncPricingConfig: &AsyncGroupPricingConfig{
					VideoModelPrices: map[string]*AsyncVideoPricing{
						"muse-video-2.0": {
							VideoInputDurationRule: VideoInputDurationRuleOutputOnly,
							ResolutionPrices: map[string]VideoResolutionPricing{
								"720p": {
									WithoutVideoInputPricePerSec: AsyncPricePtr(0.2),
									WithVideoInputPricePerSec:    AsyncPricePtr(0.2),
								},
							},
						},
					},
				},
			},
		},
	}

	pollResponses := map[string]func() (*http.Response, error){}
	var seq int
	upstream := &fakeHTTPUpstream{
		doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
			if req.Method == http.MethodPost && req.URL.Path == "/v1/videos" {
				seq++
				return jsonHTTPResponse(http.StatusOK, map[string]any{
					"id":     fmt.Sprintf("up_opt_%d", seq),
					"status": "queued",
				}), nil
			}
			if req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/v1/videos/") {
				upID := strings.TrimPrefix(req.URL.Path, "/v1/videos/")
				if fn, ok := pollResponses[upID]; ok {
					return fn()
				}
			}
			return jsonHTTPResponse(http.StatusNotFound, map[string]any{"error": "unexpected"}), nil
		},
	}

	baseTime := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	now := baseTime
	svc := NewAsyncMediaGatewayService(
		taskRepo, billingRepo, nil, nil,
		newFakeAsyncAccountRepo(acc), groupRepo, nil, nil, nil, upstream, &config.Config{
			Gateway: config.GatewayConfig{AsyncVideoTaskTimeoutSeconds: 7200},
		},
	)
	svc.SetNowFunc(func() time.Time { return now })
	require.Equal(t, 2*time.Hour, svc.VideoTaskTimeout())

	submit := func() *AsyncMediaTask {
		task, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"muse-video-2.0","prompt":"timeout test","duration":10,"resolution":"720p"}`),
		})
		require.NoError(t, err)
		taskRepo.mu.Lock()
		taskRepo.tasks[task.TaskID].CreatedAt = baseTime
		taskRepo.mu.Unlock()
		return task
	}

	// 1. 创建 1h59m 后仍为 in_progress：未达 2h，绝不超时、不退费
	t1 := submit()
	now = baseTime.Add(1*time.Hour + 59*time.Minute)
	pollResponses[t1.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, map[string]any{
			"id":       t1.UpstreamTaskID,
			"status":   "in_progress",
			"progress": 80,
		}), nil
	}
	r1, err := svc.SyncTask(ctx, t1.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusInProgress, r1.Status)
	require.Equal(t, 80, r1.Progress)
	require.Nil(t, r1.CompletedAt)
	require.Equal(t, AsyncTaskBillingStatusHeld, r1.BillingStatus)
	require.InDelta(t, 98.0, billingRepo.balance[10], 1e-8)

	// 2. 超过 2h 且最后一次上游查询仍返回 in_progress：自动转 failed(task_timeout) + 100% 全额退费
	now = baseTime.Add(2*time.Hour + time.Minute)
	r1TimedOut, err := svc.SyncTask(ctx, t1.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, r1TimedOut.Status)
	require.Equal(t, "task_timeout", r1TimedOut.ErrorCode)
	require.Equal(t, "async video generation timed out after 2h0m0s", r1TimedOut.ErrorMessage)
	require.NotNil(t, r1TimedOut.CompletedAt)
	require.True(t, r1TimedOut.CompletedAt.Equal(now))
	require.Equal(t, AsyncTaskBillingStatusRefunded, r1TimedOut.BillingStatus)
	require.InDelta(t, 100.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)

	// 3. 超过 2h 且最后一次上游查询报网络/5xx 错误：自动转 failed(task_timeout) + 100% 全额退费
	t2 := submit()
	pollResponses[t2.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusBadGateway, map[string]any{"error": "bad gateway"}), nil
	}
	r2TimedOut, err := svc.SyncTask(ctx, t2.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusFailed, r2TimedOut.Status)
	require.Equal(t, "task_timeout", r2TimedOut.ErrorCode)
	require.NotNil(t, r2TimedOut.CompletedAt)
	require.Equal(t, AsyncTaskBillingStatusRefunded, r2TimedOut.BillingStatus)
	require.InDelta(t, 100.0, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)

	// 4. 超过 2h 但最后一次上游查询正好返回 completed：优先按上游真实终态正常交付与结算，不误判超时
	t3 := submit()
	pollResponses[t3.UpstreamTaskID] = func() (*http.Response, error) {
		return jsonHTTPResponse(http.StatusOK, map[string]any{
			"id":        t3.UpstreamTaskID,
			"status":    "completed",
			"progress":  100,
			"video_url": "https://cdn.example.com/just_in_time.mp4",
			"duration":  8,
		}), nil
	}
	r3Completed, err := svc.SyncTask(ctx, t3.TaskID)
	require.NoError(t, err)
	require.Equal(t, AsyncTaskStatusCompleted, r3Completed.Status)
	require.Empty(t, r3Completed.ErrorCode)
	require.Equal(t, AsyncTaskBillingStatusSettled, r3Completed.BillingStatus)
	require.Len(t, r3Completed.ArtifactURLs, 1)
	require.Equal(t, "https://cdn.example.com/just_in_time.mp4", r3Completed.ArtifactURLs[0].URL)
	// 预扣 10s * 0.2 = 2.0，实际 8s * 0.2 = 1.6，多退 0.4 -> 余额 98.4
	require.InDelta(t, 1.6, r3Completed.ActualCost, 1e-8)
	require.InDelta(t, 98.4, billingRepo.balance[10], 1e-8)
	require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)
}

func assertNoAsyncResolutionInternalLeak(t *testing.T, msg string) {
	t.Helper()
	lower := strings.ToLower(msg)
	for _, forbidden := range []string{"newtoken", "maitoken", "oairegbox", "upstream_adapter", "account_id", "账号"} {
		require.NotContains(t, lower, forbidden, "error message must never leak %q: %s", forbidden, msg)
	}
}

func TestAsyncMediaGatewayService_AccountModelResolutionRoutingAndRejection(t *testing.T) {
	ctx := context.Background()
	groupID := int64(810)

	pricingCfg := &AsyncGroupPricingConfig{
		VideoModelPrices: map[string]*AsyncVideoPricing{
			"seedance-2.6": {
				WithoutVideoInputPricePerSec: AsyncPricePtr(0.3),
			},
			"seedance-2.5": {
				WithoutVideoInputPricePerSec: AsyncPricePtr(0.3),
			},
		},
	}
	groupRepo := &fakeAsyncGroupRepo{
		groups: map[int64]*Group{
			groupID: {
				ID:                 groupID,
				Platform:           PlatformAsyncVideo,
				RateMultiplier:     1.0,
				AsyncPricingConfig: pricingCfg,
			},
		},
	}

	t.Run("single_account_720p_only_allows_720p_and_rejects_1080p_4k_and_draft_480p", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})
		acc := &Account{
			ID: 1001, Name: "acc-720-only", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Priority: 1,
			Credentials: map[string]any{"api_key": "sk-720", "base_url": "https://upstream.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
					"model_resolutions": map[string]any{
						"seedance-2.6": []string{"720p"},
						"seedance-2.5": []string{"720p"},
					},
				},
			},
		}

		var upstreamCalls int
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				upstreamCalls++
				return jsonHTTPResponse(http.StatusOK, map[string]any{"id": fmt.Sprintf("up_%d", upstreamCalls), "status": "queued"}), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, newFakeAsyncAccountRepo(acc), groupRepo, nil, nil, nil, upstream, nil)

		// 1. 720p succeeds
		task, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"seedance-2.6","prompt":"ok 720p","resolution":"720p","duration":5}`),
		})
		require.NoError(t, err)
		require.NotNil(t, task)
		require.Equal(t, 1, upstreamCalls)
		balAfterOK := billingRepo.balance[10]
		frozenAfterOK := billingRepo.frozen[10]

		// 2. 1080p / 4k on unified & Volc official adapters + seedance-2.5 draft=true (resolved to 480p)
		rejectCases := []struct {
			name            string
			requiredAdapter string
			body            string
			expectModel     string
			expectRes       string
		}{
			{
				name:            "unified_1080p",
				requiredAdapter: "",
				body:            `{"model":"seedance-2.6","prompt":"reject 1080p","resolution":"1080p","duration":5}`,
				expectModel:     "seedance-2.6",
				expectRes:       "1080p",
			},
			{
				name:            "official_4k",
				requiredAdapter: AsyncVideoUpstreamAdapterNewtoken,
				body:            `{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"reject 4k"}],"resolution":"4k","duration":5}`,
				expectModel:     "seedance-2.6",
				expectRes:       "4k",
			},
			{
				name:            "seedance_2_5_draft_true_480p",
				requiredAdapter: "",
				body:            `{"model":"seedance-2.5","prompt":"draft mode","draft":true,"duration":5}`,
				expectModel:     "seedance-2.5",
				expectRes:       "480p",
			},
		}
		for _, tc := range rejectCases {
			t.Run(tc.name, func(t *testing.T) {
				callsBefore := upstreamCalls
				res, submitErr := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
					UserID: 10, APIKeyID: 20, GroupID: &groupID,
					RequiredUpstreamAdapter: tc.requiredAdapter,
					RawBody:                 []byte(tc.body),
				})
				require.Nil(t, res)
				require.Error(t, submitErr)
				var valErr *AsyncMediaValidationError
				require.ErrorAs(t, submitErr, &valErr)
				require.Equal(t, "invalid_resolution", valErr.Code)
				require.Contains(t, valErr.Message, "该分组不支持此分辨率")
				require.Contains(t, valErr.Message, tc.expectModel)
				require.Contains(t, valErr.Message, tc.expectRes)
				require.Contains(t, valErr.Message, "720p")
				assertNoAsyncResolutionInternalLeak(t, valErr.Message)
				require.Equal(t, callsBefore, upstreamCalls, "must not call upstream when resolution rejected")
				require.InDelta(t, balAfterOK, billingRepo.balance[10], 1e-8, "must not deduct balance")
				require.InDelta(t, frozenAfterOK, billingRepo.frozen[10], 1e-8, "must not freeze balance")
			})
		}
	})

	t.Run("multi_account_same_group_splits_by_resolution", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})
		accA := &Account{
			ID: 2001, Name: "acc-a-720", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Priority: 1,
			Credentials: map[string]any{"api_key": "sk-a", "base_url": "https://acc-a.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"model_resolutions": map[string]any{
						"seedance-2.5": []string{"720p"},
					},
				},
			},
		}
		accB := &Account{
			ID: 2002, Name: "acc-b-1080-4k", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Priority: 5,
			Credentials: map[string]any{"api_key": "sk-b", "base_url": "https://acc-b.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"model_resolutions": map[string]any{
						"seedance-2.5": []string{"1080p", "4k"},
					},
				},
			},
		}

		var hosts []string
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				hosts = append(hosts, req.URL.Host)
				return jsonHTTPResponse(http.StatusOK, map[string]any{"task_id": fmt.Sprintf("up_%d", len(hosts)), "status": "queued"}), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, newFakeAsyncAccountRepo(accA, accB), groupRepo, nil, nil, nil, upstream, nil)

		// 720p routes to Acc A
		t720, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"seedance-2.5","prompt":"720p","resolution":"720p","duration":5}`),
		})
		require.NoError(t, err)
		require.NotNil(t, t720.AccountID)
		require.Equal(t, accA.ID, *t720.AccountID)
		require.Equal(t, "acc-a.example.com", hosts[len(hosts)-1])

		// 1080p routes to Acc B (despite lower priority than Acc A)
		t1080, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"seedance-2.5","prompt":"1080p","resolution":"1080p","duration":5}`),
		})
		require.NoError(t, err)
		require.NotNil(t, t1080.AccountID)
		require.Equal(t, accB.ID, *t1080.AccountID)
		require.Equal(t, "acc-b.example.com", hosts[len(hosts)-1])

		// 4k also routes to Acc B
		t4k, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"seedance-2.5","prompt":"4k","resolution":"4k","duration":5}`),
		})
		require.NoError(t, err)
		require.NotNil(t, t4k.AccountID)
		require.Equal(t, accB.ID, *t4k.AccountID)
		require.Equal(t, "acc-b.example.com", hosts[len(hosts)-1])

		// 480p is disabled on both A and B -> rejected with union "720p, 1080p, 4k", no balance hold, no upstream request
		balBefore := billingRepo.balance[10]
		callsBefore := len(hosts)
		_, err = svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"seedance-2.5","prompt":"480p","resolution":"480p","duration":5}`),
		})
		require.Error(t, err)
		var valErr *AsyncMediaValidationError
		require.ErrorAs(t, err, &valErr)
		require.Equal(t, "invalid_resolution", valErr.Code)
		require.Contains(t, valErr.Message, "该分组不支持此分辨率")
		require.Contains(t, valErr.Message, "720p, 1080p, 4k")
		assertNoAsyncResolutionInternalLeak(t, valErr.Message)
		require.Equal(t, callsBefore, len(hosts))
		require.InDelta(t, balBefore, billingRepo.balance[10], 1e-8)
	})

	t.Run("mixed_adapter_group_official_endpoint_only_considers_newtoken_resolutions", func(t *testing.T) {
		taskRepo := newMemAsyncMediaTaskRepo()
		billingRepo := newMemAsyncTaskBillingRepo(map[int64]float64{10: 100.0})
		defaultAcc := &Account{
			ID: 3001, Name: "default-4k", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Priority: 1,
			Credentials: map[string]any{"api_key": "sk-def", "base_url": "https://default.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterDefault,
					"model_resolutions": map[string]any{
						"seedance-2.6": []string{"720p", "1080p", "4k"},
					},
				},
			},
		}
		ntAcc := &Account{
			ID: 3002, Name: "official-720-only", Platform: PlatformAsyncVideo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Priority: 5,
			Credentials: map[string]any{"api_key": "sk-nt", "base_url": "https://official.example.com"},
			Extra: map[string]any{
				AsyncAccountConfigExtraKey: map[string]any{
					"artifact_delivery_mode": AsyncArtifactDeliveryPassthrough,
					"upstream_adapter":       AsyncVideoUpstreamAdapterNewtoken,
					"model_resolutions": map[string]any{
						"seedance-2.6": []string{"720p"},
					},
				},
			},
		}

		var hosts []string
		upstream := &fakeHTTPUpstream{
			doFn: func(req *http.Request, _ string, _ int64) (*http.Response, error) {
				hosts = append(hosts, req.URL.Host)
				return jsonHTTPResponse(http.StatusOK, map[string]any{"id": fmt.Sprintf("up_%d", len(hosts)), "status": "queued"}), nil
			},
		}
		svc := NewAsyncMediaGatewayService(taskRepo, billingRepo, nil, nil, newFakeAsyncAccountRepo(defaultAcc, ntAcc), groupRepo, nil, nil, nil, upstream, nil)

		// Volc official protocol requesting 4k must reject (newtoken account only allows 720p)
		_, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RequiredUpstreamAdapter: AsyncVideoUpstreamAdapterNewtoken,
			RawBody:                 []byte(`{"model":"doubao-seedance-2-6-261215","content":[{"type":"text","text":"4k official"}],"resolution":"4k","duration":5}`),
		})
		require.Error(t, err)
		var valErr *AsyncMediaValidationError
		require.ErrorAs(t, err, &valErr)
		require.Equal(t, "invalid_resolution", valErr.Code)
		require.Contains(t, valErr.Message, "该分组不支持此分辨率")
		require.Contains(t, valErr.Message, "当前分组支持：720p")
		assertNoAsyncResolutionInternalLeak(t, valErr.Message)
		require.Empty(t, hosts)
		require.InDelta(t, 100.0, billingRepo.balance[10], 1e-8)
		require.InDelta(t, 0.0, billingRepo.frozen[10], 1e-8)

		// Unified protocol requesting 4k succeeds via default account
		tUnified, err := svc.SubmitVideo(ctx, AsyncMediaSubmitInput{
			UserID: 10, APIKeyID: 20, GroupID: &groupID,
			RawBody: []byte(`{"model":"seedance-2.6","prompt":"4k unified","resolution":"4k","duration":5}`),
		})
		require.NoError(t, err)
		require.NotNil(t, tUnified.AccountID)
		require.Equal(t, defaultAcc.ID, *tUnified.AccountID)
		require.Equal(t, []string{"default.example.com"}, hosts)
	})
}

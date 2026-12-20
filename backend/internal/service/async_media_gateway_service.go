package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const (
	// DefaultAsyncMediaUpstreamBaseURL 是异步多模态账号未显式配置 base_url 时的默认上游地址。
	DefaultAsyncMediaUpstreamBaseURL = "https://api.mai-token.com"
	// DefaultOairegboxUpstreamBaseURL 是 upstream_adapter == "oairegbox" 账号未显式配置 base_url 时的默认上游地址。
	DefaultOairegboxUpstreamBaseURL = "https://api.oairegbox.cc"
	// AsyncTaskUsageRequestIDPrefix 是异步多模态任务写入 usage_logs 时的强制 request_id 前缀。
	AsyncTaskUsageRequestIDPrefix = "async_task:"

	defaultAsyncMediaPollInterval           = 5 * time.Second
	defaultAsyncMediaPollBatchSize          = 20
	defaultAsyncMediaPollConcurrency        = 4
	defaultAsyncMediaUpstreamTimeout        = 120 * time.Second
	defaultAsyncMediaPollRoundTimeout       = 10 * time.Minute
	defaultAsyncMediaTaskSyncTimeout        = 10 * time.Minute
	defaultAsyncVideoTaskTimeout            = time.Duration(0)
	defaultMP4ProbeTimeout                  = 12 * time.Second
	defaultMP4ProbeChunkBytes         int64 = 64 * 1024
	defaultMP4ProbeTailChunkBytes     int64 = 256 * 1024
	defaultMP4ProbeFallbackBytes      int64 = 2 * 1024 * 1024
	maxAsyncUpstreamResponseBytes     int64 = 8 * 1024 * 1024
	maxAsyncPromptSummaryRunes              = 500
	minAudioHoldEstimateSeconds             = 5
	audioEstimateRunesPerSecond             = 4
)

var (
	// ErrAsyncMediaNoAvailableAccount 表示当前分组下没有可调度的对应异步平台账号。
	ErrAsyncMediaNoAvailableAccount = infraerrors.ServiceUnavailable(
		"ASYNC_MEDIA_NO_AVAILABLE_ACCOUNT",
		"no available async media account for requested model",
	)
	// ErrAsyncMediaTaskForbidden 表示当前用户无权访问目标异步任务。
	ErrAsyncMediaTaskForbidden = infraerrors.Forbidden(
		"ASYNC_MEDIA_TASK_FORBIDDEN",
		"access to this async media task is forbidden",
	)
	// ErrAsyncMediaArtifactNotReady 表示任务尚未完成或尚无可下载产物。
	ErrAsyncMediaArtifactNotReady = infraerrors.New(
		http.StatusConflict,
		"ASYNC_MEDIA_ARTIFACT_NOT_READY",
		"async media task artifact is not ready",
	)
	// ErrAsyncMediaArtifactIndexOutOfRange 表示请求的产物索引越界。
	ErrAsyncMediaArtifactIndexOutOfRange = infraerrors.NotFound(
		"ASYNC_MEDIA_ARTIFACT_NOT_FOUND",
		"async media artifact index out of range",
	)
)

// AsyncMediaSubmitInput 描述提交异步视频/音频/图片任务所需的上下文参数。
type AsyncMediaSubmitInput struct {
	UserID                  int64
	APIKeyID                int64
	GroupID                 *int64
	Group                   *Group
	RateMultiplier          float64
	IdempotencyKey          string
	RequestEndpoint         string
	RequiredUpstreamAdapter string
	RawBody                 []byte
}

// AsyncMediaUpstreamError 封装上游返回的非 2xx 错误信息，便于网关层透传合理状态码与错误消息。
type AsyncMediaUpstreamError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *AsyncMediaUpstreamError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("upstream returned status %d", e.StatusCode)
}

// AsyncMediaContentResolution 描述内容下载端点的交付判定结果。
type AsyncMediaContentResolution struct {
	Task        *AsyncMediaTask
	Artifact    AsyncMediaArtifact
	Mode        string // "proxy" 或 "redirect"
	RedirectURL string
	UpstreamURL string
}

type asyncTaskLockEntry struct {
	mu   sync.Mutex
	refs int
}

// AsyncMediaGatewayService 负责 13 款异步多模态生成模型的统一提交、预扣、轮询同步、
// 产物交付（透传 / 阿里云 OSS 转存 / 代理下载）、多退少补/全额退款结算与后台轮询。
type AsyncMediaGatewayService struct {
	taskRepo        AsyncMediaTaskRepository
	billingRepo     AsyncTaskBillingRepository
	settingsService *AsyncMediaSettingsService
	ossService      *AliyunOSSDirectService
	accountRepo     AccountRepository
	groupRepo       GroupRepository
	proxyRepo       ProxyRepository
	usageLogRepo    UsageLogRepository
	billingCache    *BillingCacheService
	httpUpstream    HTTPUpstream
	cfg             *config.Config

	downloadHTTPClient *http.Client
	pollInterval       time.Duration
	pollBatchSize      int
	pollConcurrency    int
	videoTaskTimeout   time.Duration
	nowFunc            func() time.Time

	taskLockMu sync.Mutex
	taskLocks  map[string]*asyncTaskLockEntry
	rrCounter  atomic.Uint64

	pollerMu     sync.Mutex
	pollerStop   chan struct{}
	pollerDone   chan struct{}
	pollerCancel context.CancelFunc
	pollerWG     sync.WaitGroup
}

// NewAsyncMediaGatewayService 创建异步多模态网关核心服务。
func NewAsyncMediaGatewayService(
	taskRepo AsyncMediaTaskRepository,
	billingRepo AsyncTaskBillingRepository,
	settingsService *AsyncMediaSettingsService,
	ossService *AliyunOSSDirectService,
	accountRepo AccountRepository,
	groupRepo GroupRepository,
	proxyRepo ProxyRepository,
	usageLogRepo UsageLogRepository,
	billingCache *BillingCacheService,
	httpUpstream HTTPUpstream,
	cfg *config.Config,
) *AsyncMediaGatewayService {
	videoTaskTimeout := defaultAsyncVideoTaskTimeout
	if cfg != nil && cfg.Gateway.AsyncVideoTaskTimeoutSeconds > 0 {
		videoTaskTimeout = time.Duration(cfg.Gateway.AsyncVideoTaskTimeoutSeconds) * time.Second
	}
	return &AsyncMediaGatewayService{
		taskRepo:           taskRepo,
		billingRepo:        billingRepo,
		settingsService:    settingsService,
		ossService:         ossService,
		accountRepo:        accountRepo,
		groupRepo:          groupRepo,
		proxyRepo:          proxyRepo,
		usageLogRepo:       usageLogRepo,
		billingCache:       billingCache,
		httpUpstream:       httpUpstream,
		cfg:                cfg,
		downloadHTTPClient: newAsyncMediaDownloadHTTPClient(http.ProxyFromEnvironment),
		pollInterval:       defaultAsyncMediaPollInterval,
		pollBatchSize:      defaultAsyncMediaPollBatchSize,
		pollConcurrency:    defaultAsyncMediaPollConcurrency,
		videoTaskTimeout:   videoTaskTimeout,
		nowFunc:            time.Now,
		taskLocks:          make(map[string]*asyncTaskLockEntry),
	}
}

// SetDownloadHTTPClient 允许测试注入自定义 HTTP 客户端（用于 MP4 探测与代理流式下载）。
func (s *AsyncMediaGatewayService) SetDownloadHTTPClient(client *http.Client) {
	if s != nil {
		s.downloadHTTPClient = client
	}
}

// SetVideoTaskTimeout 设置异步视频任务的网关侧可选兜底超时；<=0 表示禁用网关主动超时（完全以上游终态为准）。
func (s *AsyncMediaGatewayService) SetVideoTaskTimeout(d time.Duration) {
	if s == nil {
		return
	}
	if d <= 0 {
		s.videoTaskTimeout = 0
		return
	}
	s.videoTaskTimeout = d
}

// VideoTaskTimeout 返回当前生效的异步视频任务网关侧兜底超时；0 表示禁用网关主动超时。
func (s *AsyncMediaGatewayService) VideoTaskTimeout() time.Duration {
	if s == nil || s.videoTaskTimeout <= 0 {
		return 0
	}
	return s.videoTaskTimeout
}

// SetNowFunc 注入时钟函数（主要用于单元测试）。
func (s *AsyncMediaGatewayService) SetNowFunc(fn func() time.Time) {
	if s != nil && fn != nil {
		s.nowFunc = fn
	}
}

func (s *AsyncMediaGatewayService) nowUTC() time.Time {
	if s != nil && s.nowFunc != nil {
		return s.nowFunc().UTC()
	}
	return time.Now().UTC()
}

// SetPollConfig 自定义后台轮询间隔、批次大小与并发上限（主要用于测试和调优）。
func (s *AsyncMediaGatewayService) SetPollConfig(interval time.Duration, batchSize, concurrency int) {
	if s == nil {
		return
	}
	if interval > 0 {
		s.pollInterval = interval
	}
	if batchSize > 0 {
		s.pollBatchSize = batchSize
	}
	if concurrency > 0 {
		s.pollConcurrency = concurrency
	}
}

func (s *AsyncMediaGatewayService) getDownloadHTTPClient() *http.Client {
	if s != nil && s.downloadHTTPClient != nil {
		return s.downloadHTTPClient
	}
	return newAsyncMediaDownloadHTTPClient(http.ProxyFromEnvironment)
}

func (s *AsyncMediaGatewayService) lockTask(taskID string) func() {
	s.taskLockMu.Lock()
	entry, ok := s.taskLocks[taskID]
	if !ok {
		entry = &asyncTaskLockEntry{}
		s.taskLocks[taskID] = entry
	}
	entry.refs++
	s.taskLockMu.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		s.taskLockMu.Lock()
		entry.refs--
		if entry.refs <= 0 {
			delete(s.taskLocks, taskID)
		}
		s.taskLockMu.Unlock()
	}
}

// Start 启动后台异步任务状态轮询器（重复调用幂等）。
func (s *AsyncMediaGatewayService) Start(ctx context.Context) {
	if s == nil || s.taskRepo == nil {
		return
	}
	s.pollerMu.Lock()
	if s.pollerStop != nil {
		s.pollerMu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	runCtx, runCancel := context.WithCancel(ctx)
	s.pollerStop = stopCh
	s.pollerDone = doneCh
	s.pollerCancel = runCancel
	interval := s.pollInterval
	if interval <= 0 {
		interval = defaultAsyncMediaPollInterval
	}
	s.pollerWG.Add(1)
	s.pollerMu.Unlock()

	go func() {
		defer s.pollerWG.Done()
		defer close(doneCh)
		defer runCancel()

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-runCtx.Done():
				return
			case <-ticker.C:
				pollCtx, cancel := context.WithTimeout(runCtx, defaultAsyncMediaPollRoundTimeout)
				s.PollOnce(pollCtx)
				cancel()
			}
		}
	}()
}

// Stop 优雅停止后台轮询器并等待当前轮次收尾。
func (s *AsyncMediaGatewayService) Stop() {
	if s == nil {
		return
	}
	s.pollerMu.Lock()
	stopCh := s.pollerStop
	cancel := s.pollerCancel
	if stopCh == nil {
		s.pollerMu.Unlock()
		return
	}
	s.pollerStop = nil
	s.pollerCancel = nil
	close(stopCh)
	s.pollerMu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.pollerWG.Wait()
}

// PollOnce 执行单轮未终态异步任务有界并发扫描与同步，返回本轮尝试同步的任务数。
func (s *AsyncMediaGatewayService) PollOnce(ctx context.Context) int {
	if s == nil || s.taskRepo == nil {
		return 0
	}
	limit := s.pollBatchSize
	if limit <= 0 {
		limit = defaultAsyncMediaPollBatchSize
	}
	tasks, err := s.taskRepo.ListPendingForPoll(ctx, limit)
	if err != nil {
		logger.LegacyPrintf("service.async_media_gateway", "[AsyncMediaPoller] list pending tasks failed: %v", err)
		return 0
	}
	if len(tasks) == 0 {
		return 0
	}

	concurrency := s.pollConcurrency
	if concurrency <= 0 {
		concurrency = defaultAsyncMediaPollConcurrency
	}
	if concurrency > len(tasks) {
		concurrency = len(tasks)
	}

	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for _, t := range tasks {
		if t == nil || strings.TrimSpace(t.TaskID) == "" {
			continue
		}
		if ctx.Err() != nil {
			break
		}
		taskID := t.TaskID
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			syncCtx, cancel := context.WithTimeout(ctx, defaultAsyncMediaTaskSyncTimeout)
			defer cancel()
			if _, syncErr := s.SyncTask(syncCtx, taskID); syncErr != nil {
				logger.LegacyPrintf("service.async_media_gateway", "[AsyncMediaPoller] sync task %s failed: %v", taskID, syncErr)
			}
		}()
	}
	wg.Wait()
	return len(tasks)
}

// HasTask 轻量判断 task_id 是否属于 async_media_tasks（供重叠路径分流使用）。
func (s *AsyncMediaGatewayService) HasTask(ctx context.Context, taskID string) (bool, error) {
	if s == nil || s.taskRepo == nil {
		return false, nil
	}
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return false, nil
	}
	task, err := s.taskRepo.GetByTaskID(ctx, taskID)
	if err != nil {
		if errors.Is(err, ErrAsyncMediaTaskNotFound) {
			return false, nil
		}
		return false, err
	}
	return task != nil, nil
}

// ─── 提交任务（Video / Audio / Image） ───

// SubmitVideo 校验、预扣并向上游提交异步视频生成任务（支持 10 款 Seedance / HappyWan / Muse Video 模型）。
func (s *AsyncMediaGatewayService) SubmitVideo(ctx context.Context, input AsyncMediaSubmitInput) (*AsyncMediaTask, error) {
	if err := s.ensureSubmitDeps(); err != nil {
		return nil, err
	}
	if existing, found, err := s.checkIdempotency(ctx, input.UserID, input.IdempotencyKey); err != nil {
		return nil, err
	} else if found {
		return existing, nil
	}

	parsed, spec, err := ValidateAsyncVideoRequest(input.RawBody)
	if err != nil {
		return nil, err
	}

	requiredAdapter := strings.ToLower(strings.TrimSpace(input.RequiredUpstreamAdapter))
	if requiredAdapter == AsyncVideoUpstreamAdapterNewtoken && !IsNewtokenSeedanceModel(parsed.Model) {
		return nil, newAsyncMediaValidationError(
			"protocol_not_supported",
			"Volcengine official protocol (/api/v3/contents/generations/tasks) is only supported for Seedance official-relay groups; please use POST /v1/videos instead",
		)
	}

	account, asyncCfg, err := s.selectAsyncAccount(ctx, input.GroupID, PlatformAsyncVideo, parsed.Model, requiredAdapter, parsed.Resolution)
	if err != nil {
		return nil, err
	}

	group, err := s.resolveSubmitGroup(ctx, input)
	if err != nil {
		return nil, err
	}
	rateMultiplier := resolveRateMultiplierWithGroup(group, input.RateMultiplier)
	videoPricing := ResolveEffectiveAsyncVideoPricing(group, account, parsed.Model)
	billingMode := videoPricing.EffectiveBillingMode()
	adapter := asyncCfg.EffectiveUpstreamAdapter()

	var (
		estOutputSec       int
		inputVideoTotalSec float64
		estimatedTokens    int64
		holdAmount         float64
		billingSeconds     int
		billingRule        string
		unitPrice          float64
	)

	if billingMode == VideoBillingModePerToken {
		tokenUnitPrice, priced := videoPricing.LookupVideoTokenUnitPrice(parsed.Resolution, parsed.HasVideoInput)
		if !priced {
			if parsed.HasVideoInput {
				return nil, newAsyncMediaValidationError(
					"pricing_not_configured",
					"token pricing is not configured for model %q (%s, with video input) in this group",
					parsed.Model,
					parsed.Resolution,
				)
			}
			return nil, newAsyncMediaValidationError(
				"pricing_not_configured",
				"token pricing is not configured for model %q (%s) in this group",
				parsed.Model,
				parsed.Resolution,
			)
		}

		// 按 Token 预扣估算时长：duration > 0 用请求时长；duration == -1 或 0 用模型 MaxDurationSec（或保守 10s）。
		estOutputSec = parsed.DurationSeconds
		if estOutputSec <= 0 {
			estOutputSec = spec.MaxDurationSec
			if estOutputSec <= 0 {
				estOutputSec = 10
			}
		}

		if parsed.HasVideoInput {
			probedSec, probeErr := s.probeReferenceVideosDuration(ctx, parsed.ReferenceVideoURLs, input.RawBody)
			if probeErr != nil {
				if errors.Is(probeErr, ErrAsyncMediaSSRFBlocked) {
					return nil, probeErr
				}
				logger.LegacyPrintf("service.async_media_gateway", "[SubmitVideo] per-token reference video duration probe fallback (model=%s): %v", parsed.Model, probeErr)
			} else {
				inputVideoTotalSec = probedSec
			}
		}

		estimatedTokens = EstimateVideoHoldTokens(parsed.Resolution, float64(estOutputSec), inputVideoTotalSec)
		tokenHoldCalc := CalculateVideoTokenCostWithUnitPrice(parsed.Resolution, estimatedTokens, tokenUnitPrice, rateMultiplier)
		holdAmount = tokenHoldCalc.ActualCost
		billingSeconds = 0
		billingRule = VideoBillingModePerToken
		unitPrice = tokenUnitPrice
	} else {
		if _, priced := videoPricing.LookupVideoUnitPrice(parsed.Resolution, parsed.HasVideoInput); !priced {
			if parsed.HasVideoInput {
				return nil, newAsyncMediaValidationError(
					"pricing_not_configured",
					"pricing is not configured for model %q (%s, with video input) in this group",
					parsed.Model,
					parsed.Resolution,
				)
			}
			return nil, newAsyncMediaValidationError(
				"pricing_not_configured",
				"pricing is not configured for model %q (%s) in this group",
				parsed.Model,
				parsed.Resolution,
			)
		}
		billingRule = ResolveVideoInputDurationRule(videoPricing, parsed.Model)

		// 计算提交前用于预扣的请求时长（若 duration == -1 则先按模型默认时长预扣，完成时按上游实际时长多退少补）。
		estOutputSec = parsed.DurationSeconds
		if estOutputSec <= 0 {
			estOutputSec = spec.DefaultDurationSec
			if estOutputSec <= 0 {
				estOutputSec = 5
			}
		}

		// 若携带参考视频且生效计费规则为 output_plus_input，使用纯 Go 防 SSRF 解析器探测参考视频总时长。
		if parsed.HasVideoInput && billingRule == VideoInputDurationRuleOutputPlusInput {
			probedSec, probeErr := s.probeReferenceVideosDuration(ctx, parsed.ReferenceVideoURLs, input.RawBody)
			if probeErr != nil {
				// SSRF 拦截必须立即硬拒绝，绝不放行。
				if errors.Is(probeErr, ErrAsyncMediaSSRFBlocked) {
					return nil, probeErr
				}
				// 非 SSRF 探测失败时（例如 WebM/MKV 或临时不支持 Range）安全回落，等待上游返回 input_video_duration 精确结算。
				logger.LegacyPrintf("service.async_media_gateway", "[SubmitVideo] reference video duration probe fallback (model=%s): %v", parsed.Model, probeErr)
			} else {
				inputVideoTotalSec = probedSec
			}
		}

		holdCalc := CalculateVideoCost(
			videoPricing,
			parsed.Model,
			parsed.Resolution,
			float64(estOutputSec),
			inputVideoTotalSec,
			parsed.HasVideoInput,
			rateMultiplier,
		)
		holdAmount = holdCalc.ActualCost
		billingSeconds = holdCalc.BillingSeconds
		billingRule = holdCalc.BillingRule
		unitPrice = holdCalc.UnitPrice
	}

	taskID := generateAsyncMediaTaskID()
	held, err := s.reserveBalance(ctx, input.UserID, holdAmount, taskID)
	if err != nil {
		return nil, err
	}

	upstreamModel := resolveUpstreamMappedModel(account, parsed.Model, parsed.RawModel)
	upstreamEndpoint := "/v1/videos"
	var upstreamBody []byte
	switch adapter {
	case AsyncVideoUpstreamAdapterNewtoken:
		upstreamEndpoint = "/api/v3/contents/generations/tasks"
		resolvedDraftTaskID := parsed.DraftTaskID
		if spec.AllowDraft && resolvedDraftTaskID != "" {
			resolvedDraftTaskID = s.resolveNewtokenDraftTaskID(ctx, input.UserID, resolvedDraftTaskID)
		}
		upstreamBody, err = buildNewtokenSeedanceUpstreamPayload(input.RawBody, parsed, spec, upstreamModel, resolvedDraftTaskID)
	case AsyncVideoUpstreamAdapterOairegbox:
		upstreamEndpoint = "/v1/videos"
		upstreamBody, err = buildOairegboxMuseVideoUpstreamPayload(input.RawBody, parsed, spec, upstreamModel)
	default:
		upstreamBody, err = buildVideoUpstreamPayload(input.RawBody, parsed, spec, upstreamModel)
	}
	if err != nil {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
		return nil, err
	}

	respBody, err := s.doUpstreamJSON(ctx, account, http.MethodPost, upstreamEndpoint, upstreamBody)
	if err != nil {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
		return nil, err
	}

	upstreamTaskID, status, progress, rawRespMap := parseVideoSubmitResponse(respBody)
	if upstreamTaskID == "" {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UPSTREAM_INVALID_RESPONSE", "upstream video submit response missing task_id")
	}

	summary := map[string]any{
		"prompt":                truncateRunes(parsed.Prompt, maxAsyncPromptSummaryRunes),
		"resolution":            parsed.Resolution,
		"ratio":                 parsed.Ratio,
		"duration":              parsed.DurationSeconds,
		"omni_task_type":        parsed.OmniTaskType,
		"draft":                 parsed.Draft,
		"reference_image_count": len(parsed.ReferenceImageURLs) + len(parsed.FirstFrameURLs) + len(parsed.LastFrameURLs),
		"reference_video_count": len(parsed.ReferenceVideoURLs),
		"reference_audio_count": len(parsed.ReferenceAudioURLs),
	}
	if adapter == AsyncVideoUpstreamAdapterNewtoken || adapter == AsyncVideoUpstreamAdapterOairegbox {
		summary["upstream_adapter"] = adapter
	}
	if billingMode == VideoBillingModePerToken {
		summary["billing_mode"] = VideoBillingModePerToken
		summary["estimated_tokens"] = estimatedTokens
	}

	billingStatus := AsyncTaskBillingStatusNone
	if held && holdAmount > 0 {
		billingStatus = AsyncTaskBillingStatusHeld
	}
	deliveryMode := s.resolveEffectiveDeliveryMode(ctx, asyncCfg)
	accountID := account.ID

	task := &AsyncMediaTask{
		TaskID:                    taskID,
		UpstreamTaskID:            upstreamTaskID,
		IdempotencyKey:            optionalTrimmedStringPtr(input.IdempotencyKey),
		MediaType:                 AsyncMediaTypeVideo,
		Platform:                  PlatformAsyncVideo,
		Model:                     parsed.Model,
		UpstreamModel:             upstreamModel,
		UserID:                    input.UserID,
		APIKeyID:                  input.APIKeyID,
		GroupID:                   input.GroupID,
		AccountID:                 &accountID,
		Status:                    status,
		Progress:                  progress,
		RequestEndpoint:           strings.TrimSpace(input.RequestEndpoint),
		RequestSummary:            summary,
		HasVideoInput:             parsed.HasVideoInput,
		InputVideoDurationSeconds: inputVideoTotalSec,
		InputImageCount:           len(parsed.ReferenceImageURLs),
		RequestedDurationSeconds:  estOutputSec,
		BillingSeconds:            billingSeconds,
		BillingRule:               billingRule,
		UnitPrice:                 unitPrice,
		RateMultiplier:            rateMultiplier,
		HoldAmount:                holdAmount,
		BillingStatus:             billingStatus,
		DeliveryMode:              deliveryMode,
		ArtifactURLs:              []AsyncMediaArtifact{},
		UpstreamArtifactURLs:      []AsyncMediaArtifact{},
		UpstreamResponse:          rawRespMap,
	}

	created, err := s.createTaskOrFallbackIdempotency(ctx, task, held)
	if err != nil {
		return nil, err
	}
	_ = s.accountRepo.UpdateLastUsed(ctx, account.ID)
	return created, nil
}

// SubmitAudio 校验、预扣并向上游提交异步音频生成任务（seed-audio-1.5）。
func (s *AsyncMediaGatewayService) SubmitAudio(ctx context.Context, input AsyncMediaSubmitInput) (*AsyncMediaTask, error) {
	if err := s.ensureSubmitDeps(); err != nil {
		return nil, err
	}
	if existing, found, err := s.checkIdempotency(ctx, input.UserID, input.IdempotencyKey); err != nil {
		return nil, err
	} else if found {
		return existing, nil
	}

	parsed, _, err := ValidateAsyncAudioRequest(input.RawBody)
	if err != nil {
		return nil, err
	}

	account, asyncCfg, err := s.selectAsyncAccount(ctx, input.GroupID, PlatformAsyncAudio, parsed.Model, "", "")
	if err != nil {
		return nil, err
	}

	group, err := s.resolveSubmitGroup(ctx, input)
	if err != nil {
		return nil, err
	}
	rateMultiplier := resolveRateMultiplierWithGroup(group, input.RateMultiplier)
	audioPricing := ResolveEffectiveAsyncAudioPricing(group, account, parsed.Model)
	if _, priced := LookupAudioUnitPrice(audioPricing, parsed.HasVideoInput); !priced {
		if parsed.HasVideoInput {
			return nil, newAsyncMediaValidationError(
				"pricing_not_configured",
				"pricing is not configured for model %q (with video input) in this group",
				parsed.Model,
			)
		}
		return nil, newAsyncMediaValidationError(
			"pricing_not_configured",
			"pricing is not configured for model %q in this group",
			parsed.Model,
		)
	}
	estSeconds := estimateAudioHoldSeconds(parsed.Prompt)
	holdCalc := CalculateAudioCost(audioPricing, float64(estSeconds), parsed.HasVideoInput, rateMultiplier)

	taskID := generateAsyncMediaTaskID()
	held, err := s.reserveBalance(ctx, input.UserID, holdCalc.ActualCost, taskID)
	if err != nil {
		return nil, err
	}

	upstreamModel := resolveUpstreamMappedModel(account, parsed.Model, parsed.RawModel)
	upstreamBody, err := rewritePayloadModel(input.RawBody, upstreamModel)
	if err != nil {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdCalc.ActualCost, taskID, held)
		return nil, err
	}

	respBody, err := s.doUpstreamJSON(ctx, account, http.MethodPost, "/v1/audio/generations", upstreamBody)
	if err != nil {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdCalc.ActualCost, taskID, held)
		return nil, err
	}

	upstreamTaskID, status, progress, rawRespMap := parseAudioSubmitResponse(respBody)
	if upstreamTaskID == "" {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdCalc.ActualCost, taskID, held)
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UPSTREAM_INVALID_RESPONSE", "upstream audio submit response missing task_id")
	}

	summary := map[string]any{
		"prompt":                truncateRunes(parsed.Prompt, maxAsyncPromptSummaryRunes),
		"scenario":              parsed.Scenario,
		"voice_id":              parsed.VoiceID,
		"reference_image_count": len(parsed.ImageURLs),
		"reference_audio_count": len(parsed.AudioURLs),
		"reference_video_count": len(parsed.VideoURLs),
	}

	billingStatus := AsyncTaskBillingStatusNone
	if held && holdCalc.ActualCost > 0 {
		billingStatus = AsyncTaskBillingStatusHeld
	}
	deliveryMode := s.resolveEffectiveDeliveryMode(ctx, asyncCfg)
	accountID := account.ID

	task := &AsyncMediaTask{
		TaskID:                   taskID,
		UpstreamTaskID:           upstreamTaskID,
		IdempotencyKey:           optionalTrimmedStringPtr(input.IdempotencyKey),
		MediaType:                AsyncMediaTypeAudio,
		Platform:                 PlatformAsyncAudio,
		Model:                    parsed.Model,
		UpstreamModel:            upstreamModel,
		UserID:                   input.UserID,
		APIKeyID:                 input.APIKeyID,
		GroupID:                  input.GroupID,
		AccountID:                &accountID,
		Status:                   status,
		Progress:                 progress,
		RequestEndpoint:          strings.TrimSpace(input.RequestEndpoint),
		RequestSummary:           summary,
		HasVideoInput:            parsed.HasVideoInput,
		InputImageCount:          len(parsed.ImageURLs),
		RequestedDurationSeconds: estSeconds,
		BillingSeconds:           holdCalc.BillingSeconds,
		BillingRule:              "audio_ceil_sec",
		UnitPrice:                holdCalc.UnitPrice,
		RateMultiplier:           rateMultiplier,
		HoldAmount:               holdCalc.ActualCost,
		BillingStatus:            billingStatus,
		DeliveryMode:             deliveryMode,
		ArtifactURLs:             []AsyncMediaArtifact{},
		UpstreamArtifactURLs:     []AsyncMediaArtifact{},
		UpstreamResponse:         rawRespMap,
	}

	created, err := s.createTaskOrFallbackIdempotency(ctx, task, held)
	if err != nil {
		return nil, err
	}
	_ = s.accountRepo.UpdateLastUsed(ctx, account.ID)
	return created, nil
}

// SubmitImage 校验、预扣并向上游提交异步图片生成任务（seedream-5.5 含图层拆解，以及 muse-image-2.0）。
func (s *AsyncMediaGatewayService) SubmitImage(ctx context.Context, input AsyncMediaSubmitInput) (*AsyncMediaTask, error) {
	if err := s.ensureSubmitDeps(); err != nil {
		return nil, err
	}
	if existing, found, err := s.checkIdempotency(ctx, input.UserID, input.IdempotencyKey); err != nil {
		return nil, err
	} else if found {
		return existing, nil
	}

	parsed, _, err := ValidateAsyncImageRequest(input.RawBody)
	if err != nil {
		return nil, err
	}

	account, asyncCfg, err := s.selectAsyncAccount(ctx, input.GroupID, PlatformAsyncImage, parsed.Model, "", "")
	if err != nil {
		return nil, err
	}

	group, err := s.resolveSubmitGroup(ctx, input)
	if err != nil {
		return nil, err
	}
	rateMultiplier := resolveRateMultiplierWithGroup(group, input.RateMultiplier)
	imagePricing := ResolveEffectiveAsyncImagePricing(group, account, parsed.Model)
	adapter := asyncCfg.EffectiveUpstreamAdapter()
	isFlatPricing := IsFlatPerImageAsyncModel(parsed.Model)

	var (
		unitPrice   float64
		priced      bool
		holdAmount  float64
		billingRule string
	)
	if isFlatPricing {
		unitPrice, priced = LookupFlatImageUnitPrice(imagePricing)
		if !priced {
			return nil, newAsyncMediaValidationError(
				"pricing_not_configured",
				"pricing is not configured for model %q in this group",
				parsed.Model,
			)
		}
		holdAmount = EstimateFlatImageHoldCost(
			imagePricing,
			len(parsed.ReferenceImageURLs),
			parsed.N,
			rateMultiplier,
		)
		billingRule = "image_per_image"
	} else {
		if parsed.Layer {
			unitPrice, priced = LookupImageLayerUnitPrice(imagePricing, parsed.Resolution)
			if !priced {
				return nil, newAsyncMediaValidationError(
					"pricing_not_configured",
					"pricing is not configured for model %q (layer, %s) in this group",
					parsed.Model,
					parsed.Resolution,
				)
			}
		} else {
			unitPrice, priced = LookupImageOutputUnitPrice(imagePricing, parsed.Resolution)
			if !priced {
				return nil, newAsyncMediaValidationError(
					"pricing_not_configured",
					"pricing is not configured for model %q (%s) in this group",
					parsed.Model,
					parsed.Resolution,
				)
			}
		}
		holdAmount = EstimateImageHoldCost(
			imagePricing,
			len(parsed.ReferenceImageURLs),
			parsed.Resolution,
			parsed.N,
			parsed.Layer,
			parsed.LayerMaxCount,
			rateMultiplier,
		)
		billingRule = "image_tier"
	}

	taskID := generateAsyncMediaTaskID()
	held, err := s.reserveBalance(ctx, input.UserID, holdAmount, taskID)
	if err != nil {
		return nil, err
	}

	upstreamModel := resolveUpstreamMappedModel(account, parsed.Model, parsed.RawModel)
	upstreamEndpoint := "/v1/images/tasks"
	var upstreamBody []byte
	if adapter == AsyncVideoUpstreamAdapterOairegbox {
		upstreamEndpoint = "/v1/images/generations"
		upstreamBody, err = buildOairegboxMuseImageUpstreamPayload(input.RawBody, parsed, upstreamModel)
	} else {
		upstreamBody, err = rewritePayloadModel(input.RawBody, upstreamModel)
	}
	if err != nil {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
		return nil, err
	}

	respBody, err := s.doUpstreamJSON(ctx, account, http.MethodPost, upstreamEndpoint, upstreamBody)
	if err != nil {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
		return nil, err
	}

	submitParsed := parseImageSubmitResponseDetailed(respBody, adapter == AsyncVideoUpstreamAdapterOairegbox)
	if !submitParsed.immediateCompleted && submitParsed.upstreamTaskID == "" {
		s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UPSTREAM_INVALID_RESPONSE", "upstream image submit response missing task_id")
	}
	if submitParsed.immediateCompleted && submitParsed.upstreamTaskID == "" {
		submitParsed.upstreamTaskID = taskID
	}

	var summary map[string]any
	if isFlatPricing {
		summary = map[string]any{
			"prompt":                truncateRunes(parsed.Prompt, maxAsyncPromptSummaryRunes),
			"n":                     parsed.N,
			"reference_image_count": len(parsed.ReferenceImageURLs),
		}
		if parsed.AspectRatio != "" {
			summary["aspect_ratio"] = parsed.AspectRatio
			summary["ratio"] = parsed.AspectRatio
		}
		if parsed.OutputFormat != "" {
			summary["output_format"] = parsed.OutputFormat
		}
	} else {
		summary = map[string]any{
			"prompt":                truncateRunes(parsed.Prompt, maxAsyncPromptSummaryRunes),
			"resolution":            parsed.Resolution,
			"n":                     parsed.N,
			"layer":                 parsed.Layer,
			"layer_max_count":       parsed.LayerMaxCount,
			"reference_image_count": len(parsed.ReferenceImageURLs),
		}
	}
	if adapter == AsyncVideoUpstreamAdapterOairegbox {
		summary["upstream_adapter"] = adapter
	}

	billingStatus := AsyncTaskBillingStatusNone
	if held && holdAmount > 0 {
		billingStatus = AsyncTaskBillingStatusHeld
	}
	deliveryMode := s.resolveEffectiveDeliveryMode(ctx, asyncCfg)
	accountID := account.ID

	task := &AsyncMediaTask{
		TaskID:               taskID,
		UpstreamTaskID:       submitParsed.upstreamTaskID,
		IdempotencyKey:       optionalTrimmedStringPtr(input.IdempotencyKey),
		MediaType:            AsyncMediaTypeImage,
		Platform:             PlatformAsyncImage,
		Model:                parsed.Model,
		UpstreamModel:        upstreamModel,
		UserID:               input.UserID,
		APIKeyID:             input.APIKeyID,
		GroupID:              input.GroupID,
		AccountID:            &accountID,
		Status:               submitParsed.status,
		Progress:             submitParsed.progress,
		RequestEndpoint:      strings.TrimSpace(input.RequestEndpoint),
		RequestSummary:       summary,
		InputImageCount:      len(parsed.ReferenceImageURLs),
		BillingRule:          billingRule,
		UnitPrice:            unitPrice,
		RateMultiplier:       rateMultiplier,
		HoldAmount:           holdAmount,
		BillingStatus:        billingStatus,
		DeliveryMode:         deliveryMode,
		ArtifactURLs:         []AsyncMediaArtifact{},
		UpstreamArtifactURLs: []AsyncMediaArtifact{},
		UpstreamResponse:     submitParsed.raw,
	}

	if submitParsed.immediateCompleted {
		deliveredArts, deliverErr := s.deliverArtifacts(ctx, task, deliveryMode, submitParsed.artifacts)
		if deliverErr != nil {
			s.releaseBalanceBestEffort(ctx, input.UserID, holdAmount, taskID, held)
			return nil, deliverErr
		}
		now := s.nowUTC()
		polled := parsedUpstreamPollResult{
			Status:      AsyncTaskStatusCompleted,
			Progress:    100,
			Artifacts:   submitParsed.artifacts,
			RawResponse: submitParsed.raw,
		}
		calc := s.calculateCompletedBilling(task, group, account, polled, submitParsed.artifacts)
		task.Status = AsyncTaskStatusCompleted
		task.Progress = 100
		task.BillingRule = calc.billingRule
		task.UnitPrice = calc.unitPrice
		task.ArtifactURLs = deliveredArts
		task.UpstreamArtifactURLs = submitParsed.artifacts
		task.CompletedAt = &now

		created, err := s.createTaskOrFallbackIdempotency(ctx, task, held)
		if err != nil {
			return nil, err
		}
		if created.TaskID == task.TaskID {
			settled, settleErr := s.settleCompletedTask(ctx, created, account, calc)
			if settleErr != nil {
				logger.LegacyPrintf("service.async_media_gateway", "[SubmitImage] immediate settle failed for task %s: %v", created.TaskID, settleErr)
			} else if settled != nil {
				created = settled
			}
		}
		_ = s.accountRepo.UpdateLastUsed(ctx, account.ID)
		return created, nil
	}

	created, err := s.createTaskOrFallbackIdempotency(ctx, task, held)
	if err != nil {
		return nil, err
	}
	_ = s.accountRepo.UpdateLastUsed(ctx, account.ID)
	return created, nil
}

// ─── 查询与轮询同步 ───

// QueryGatewayTask 在网关查询任务详情：校验归属与媒体类型（如指定），若未终态且 refresh=true 则即时向原账号上游同步一次。
func (s *AsyncMediaGatewayService) QueryGatewayTask(
	ctx context.Context,
	userID int64,
	expectedMediaType string,
	taskID string,
	refresh bool,
) (*AsyncMediaTask, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	task, err := s.taskRepo.GetByTaskID(ctx, strings.TrimSpace(taskID))
	if err != nil {
		return nil, err
	}
	if task.UserID != userID {
		return nil, ErrAsyncMediaTaskForbidden
	}
	if expectedMediaType != "" && task.MediaType != expectedMediaType {
		return nil, ErrAsyncMediaTaskNotFound
	}
	if refresh && needsTaskSync(task) {
		synced, syncErr := s.SyncTask(ctx, task.TaskID)
		if syncErr != nil {
			// 上游临时网络抖动时，网关查询仍可返回当前最新快照（除非已是本地校验类硬错误）。
			logger.LegacyPrintf("service.async_media_gateway", "[QueryGatewayTask] refresh task %s failed, returning cached state: %v", task.TaskID, syncErr)
			return task, nil
		}
		return synced, nil
	}
	return task, nil
}

// GetTaskForUser 查询当前用户的异步任务详情（严格校验 UserID 归属）。
func (s *AsyncMediaGatewayService) GetTaskForUser(ctx context.Context, userID int64, taskID string) (*AsyncMediaTask, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	task, err := s.taskRepo.GetByTaskID(ctx, strings.TrimSpace(taskID))
	if err != nil {
		return nil, err
	}
	if task.UserID != userID {
		return nil, ErrAsyncMediaTaskForbidden
	}
	return task, nil
}

// ListTasksForUser 分页查询当前用户的异步任务列表。
func (s *AsyncMediaGatewayService) ListTasksForUser(
	ctx context.Context,
	userID int64,
	filter AsyncMediaTaskListFilter,
) (*AsyncMediaTaskListResult, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	return s.taskRepo.ListByUser(ctx, userID, filter)
}

// SyncTaskForUser 手动触发当前用户自有异步任务的一次上游同步。
func (s *AsyncMediaGatewayService) SyncTaskForUser(ctx context.Context, userID int64, taskID string) (*AsyncMediaTask, error) {
	task, err := s.GetTaskForUser(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}
	return s.SyncTask(ctx, task.TaskID)
}

// GetTaskForAdmin 管理员查询任意异步任务详情。
func (s *AsyncMediaGatewayService) GetTaskForAdmin(ctx context.Context, taskID string) (*AsyncMediaTask, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	return s.taskRepo.GetByTaskID(ctx, strings.TrimSpace(taskID))
}

// ListTasksForAdmin 管理员分页筛选查询全部异步任务。
func (s *AsyncMediaGatewayService) ListTasksForAdmin(
	ctx context.Context,
	filter AsyncMediaTaskListFilter,
) (*AsyncMediaTaskListResult, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	return s.taskRepo.ListAdmin(ctx, filter)
}

// SyncTask 回落原提交账号向上游同步单个异步任务状态、完成产物交付并在终态执行强幂等结算或全额退款。
func (s *AsyncMediaGatewayService) SyncTask(ctx context.Context, taskID string) (*AsyncMediaTask, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, ErrAsyncMediaTaskNotFound
	}

	unlock := s.lockTask(taskID)
	defer unlock()

	task, err := s.taskRepo.GetByTaskID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if !needsTaskSync(task) {
		return task, nil
	}

	account, asyncCfg, err := s.loadBoundAccount(ctx, task)
	if err != nil {
		return nil, err
	}

	// 若配置了正数的网关侧异步视频可选兜底超时且任务已超期，仍先向原账号做最后一次尽力而为的上游查询；
	// 默认 videoTaskTimeout == 0 时绝不触发网关主动超时，完全以上游返回的终态为准。
	timeout := s.VideoTaskTimeout()
	videoTimedOut := task.MediaType == AsyncMediaTypeVideo &&
		!isTerminalAsyncTaskStatus(task.Status) &&
		timeout > 0 &&
		!task.CreatedAt.IsZero() &&
		s.nowUTC().Sub(task.CreatedAt) >= timeout

	// 若任务尚未进入终态，向原提交账号对应的上游轮询状态。
	var polled parsedUpstreamPollResult
	if !isTerminalAsyncTaskStatus(task.Status) {
		upstreamAdapter := resolveTaskUpstreamAdapter(task, asyncCfg)
		queryPath, pathErr := buildUpstreamPollPath(task.MediaType, upstreamAdapter, task.UpstreamTaskID)
		if pathErr != nil {
			return nil, pathErr
		}
		respBody, reqErr := s.doUpstreamJSON(ctx, account, http.MethodGet, queryPath, nil)
		if reqErr != nil {
			if videoTimedOut {
				return s.failTimedOutVideoTask(ctx, task, timeout, nil)
			}
			return nil, reqErr
		}
		polled = parseUpstreamPollResponse(task.MediaType, respBody)
	} else {
		// 已经处于终态但处于补做产物交付或补做账务结算场景。
		storedTotalTokens, storedCompletionTokens := ExtractAsyncTaskTokenUsage(task)
		polled = parsedUpstreamPollResult{
			Status:            task.Status,
			Progress:          task.Progress,
			OutputDurationSec: task.ActualDurationSeconds,
			InputVideoSec:     task.InputVideoDurationSeconds,
			TotalTokens:       storedTotalTokens,
			CompletionTokens:  storedCompletionTokens,
			Artifacts:         cloneArtifacts(task.UpstreamArtifactURLs),
			ErrorCode:         task.ErrorCode,
			ErrorMessage:      task.ErrorMessage,
			RawResponse:       task.UpstreamResponse,
		}
	}

	if polled.Status == "" {
		polled.Status = task.Status
	}

	switch polled.Status {
	case AsyncTaskStatusQueued, AsyncTaskStatusInProgress:
		if videoTimedOut {
			return s.failTimedOutVideoTask(ctx, task, timeout, &polled)
		}
		prog := polled.Progress
		updated, updErr := s.taskRepo.UpdateStatusAndResult(ctx, task.TaskID, &AsyncMediaTaskUpdateStatusInput{
			Status:           polled.Status,
			Progress:         &prog,
			UpstreamResponse: polled.RawResponse,
		})
		if updErr != nil {
			return nil, updErr
		}
		return updated, nil

	case AsyncTaskStatusFailed:
		now := s.nowUTC()
		errCode := polled.ErrorCode
		errMsg := polled.ErrorMessage
		prog := polled.Progress
		updated, updErr := s.taskRepo.UpdateStatusAndResult(ctx, task.TaskID, &AsyncMediaTaskUpdateStatusInput{
			Status:           AsyncTaskStatusFailed,
			Progress:         &prog,
			UpstreamResponse: polled.RawResponse,
			ErrorCode:        &errCode,
			ErrorMessage:     &errMsg,
			CompletedAt:      &now,
		})
		if updErr != nil {
			return nil, updErr
		}
		return s.settleFailedTask(ctx, updated)

	case AsyncTaskStatusCompleted:
		effectiveMode := s.resolveEffectiveDeliveryMode(ctx, asyncCfg)
		upstreamArts := polled.Artifacts
		if len(upstreamArts) == 0 && len(task.UpstreamArtifactURLs) > 0 {
			upstreamArts = cloneArtifacts(task.UpstreamArtifactURLs)
		}

		// 若已按相同交付模式生成过交付产物，直接复用，防止重复向 OSS 镜像上传。
		var deliveredArts []AsyncMediaArtifact
		if task.DeliveryMode == effectiveMode && len(task.ArtifactURLs) > 0 && len(task.ArtifactURLs) == len(upstreamArts) {
			deliveredArts = cloneArtifacts(task.ArtifactURLs)
		} else {
			deliveredArts, err = s.deliverArtifacts(ctx, task, effectiveMode, upstreamArts)
			if err != nil {
				return nil, err
			}
		}

		group, grpErr := s.loadGroupForBilling(ctx, task.GroupID)
		if grpErr != nil {
			return nil, grpErr
		}
		calc := s.calculateCompletedBilling(task, group, account, polled, upstreamArts)
		now := s.nowUTC()
		prog := 100
		actualDur := calc.actualDurationSec
		billingSec := calc.billingSeconds
		billingRule := calc.billingRule
		unitPrice := calc.unitPrice
		var inputVideoDurPtr *float64
		if calc.inputVideoDurationSec > 0 {
			v := calc.inputVideoDurationSec
			inputVideoDurPtr = &v
		}

		var updatedSummary map[string]any
		if calc.totalTokens > 0 || calc.completionTokens > 0 {
			updatedSummary = cloneSummaryMap(task.RequestSummary)
			if calc.totalTokens > 0 {
				updatedSummary["total_tokens"] = calc.totalTokens
			}
			if calc.completionTokens > 0 {
				updatedSummary["completion_tokens"] = calc.completionTokens
			}
		}

		updated, updErr := s.taskRepo.UpdateStatusAndResult(ctx, task.TaskID, &AsyncMediaTaskUpdateStatusInput{
			Status:                    AsyncTaskStatusCompleted,
			Progress:                  &prog,
			RequestSummary:            updatedSummary,
			InputVideoDurationSeconds: inputVideoDurPtr,
			ActualDurationSeconds:     &actualDur,
			BillingSeconds:            &billingSec,
			BillingRule:               &billingRule,
			UnitPrice:                 &unitPrice,
			DeliveryMode:              &effectiveMode,
			ArtifactURLs:              &deliveredArts,
			UpstreamArtifactURLs:      &upstreamArts,
			UpstreamResponse:          polled.RawResponse,
			CompletedAt:               &now,
		})
		if updErr != nil {
			return nil, updErr
		}
		return s.settleCompletedTask(ctx, updated, account, calc)

	default:
		return task, nil
	}
}

func (s *AsyncMediaGatewayService) failTimedOutVideoTask(
	ctx context.Context,
	task *AsyncMediaTask,
	timeout time.Duration,
	polled *parsedUpstreamPollResult,
) (*AsyncMediaTask, error) {
	now := s.nowUTC()
	errCode := "task_timeout"
	errMsg := fmt.Sprintf("async video generation timed out after %s", timeout)
	updIn := &AsyncMediaTaskUpdateStatusInput{
		Status:       AsyncTaskStatusFailed,
		ErrorCode:    &errCode,
		ErrorMessage: &errMsg,
		CompletedAt:  &now,
	}
	if polled != nil {
		prog := polled.Progress
		updIn.Progress = &prog
		updIn.UpstreamResponse = polled.RawResponse
	}
	updated, updErr := s.taskRepo.UpdateStatusAndResult(ctx, task.TaskID, updIn)
	if updErr != nil {
		return nil, updErr
	}
	return s.settleFailedTask(ctx, updated)
}

// ─── 内容下载解析与防 SSRF 代理流 ───

// ResolveContentDelivery 校验归属与终态，并解析 /content 端点应该 302 跳转还是服务端防 SSRF 代理流式转发。
func (s *AsyncMediaGatewayService) ResolveContentDelivery(
	ctx context.Context,
	userID int64,
	isAdmin bool,
	expectedMediaType string,
	taskID string,
	artifactIndex int,
) (*AsyncMediaContentResolution, error) {
	if s == nil || s.taskRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media task repository is unavailable")
	}
	task, err := s.taskRepo.GetByTaskID(ctx, strings.TrimSpace(taskID))
	if err != nil {
		return nil, err
	}
	if !isAdmin && task.UserID != userID {
		return nil, ErrAsyncMediaTaskForbidden
	}
	if expectedMediaType != "" && task.MediaType != expectedMediaType {
		return nil, ErrAsyncMediaTaskNotFound
	}
	if task.Status != AsyncTaskStatusCompleted {
		return nil, ErrAsyncMediaArtifactNotReady
	}
	if artifactIndex < 0 {
		return nil, ErrAsyncMediaArtifactIndexOutOfRange
	}

	if task.DeliveryMode == AsyncArtifactDeliveryModeProxy {
		if artifactIndex >= len(task.UpstreamArtifactURLs) {
			return nil, ErrAsyncMediaArtifactIndexOutOfRange
		}
		upstreamArt := task.UpstreamArtifactURLs[artifactIndex]
		if strings.TrimSpace(upstreamArt.URL) == "" {
			return nil, ErrAsyncMediaArtifactNotReady
		}
		if err := validateUpstreamArtifactURL(upstreamArt.URL); err != nil {
			return nil, err
		}
		return &AsyncMediaContentResolution{
			Task:        task,
			Artifact:    upstreamArt,
			Mode:        AsyncArtifactDeliveryModeProxy,
			UpstreamURL: upstreamArt.URL,
		}, nil
	}

	if artifactIndex >= len(task.ArtifactURLs) {
		return nil, ErrAsyncMediaArtifactIndexOutOfRange
	}
	art := task.ArtifactURLs[artifactIndex]
	if strings.TrimSpace(art.URL) == "" {
		return nil, ErrAsyncMediaArtifactNotReady
	}
	return &AsyncMediaContentResolution{
		Task:        task,
		Artifact:    art,
		Mode:        "redirect",
		RedirectURL: art.URL,
	}, nil
}

// OpenProxyArtifact 使用防 SSRF HTTP 客户端流式打开上游产物，绝不附带本站 Authorization 头。
func (s *AsyncMediaGatewayService) OpenProxyArtifact(ctx context.Context, upstreamURL string) (*http.Response, error) {
	if err := validateUpstreamArtifactURL(upstreamURL); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstreamURL, nil)
	if err != nil {
		return nil, infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_URL", "invalid upstream artifact URL")
	}
	resp, err := s.getDownloadHTTPClient().Do(req)
	if err != nil {
		if errors.Is(err, ErrAsyncMediaSSRFBlocked) || isSSRFBlockError(err) {
			return nil, ErrAsyncMediaSSRFBlocked
		}
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_PROXY_DOWNLOAD_FAILED", "failed to fetch upstream artifact").WithCause(err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_ = resp.Body.Close()
		return nil, infraerrors.ServiceUnavailable(
			"ASYNC_MEDIA_PROXY_DOWNLOAD_FAILED",
			fmt.Sprintf("upstream artifact returned status %d", resp.StatusCode),
		)
	}
	return resp, nil
}

// ─── 账务结算、退款与 UsageLog ───

type completedBillingCalc struct {
	inputVideoDurationSec float64
	actualDurationSec     float64
	billingSeconds        int
	billingRule           string
	unitPrice             float64
	baseCost              float64
	actualCost            float64
	totalTokens           int64
	completionTokens      int64
	outputSizes           []string
}

func (s *AsyncMediaGatewayService) calculateCompletedBilling(
	task *AsyncMediaTask,
	group *Group,
	account *Account,
	polled parsedUpstreamPollResult,
	upstreamArts []AsyncMediaArtifact,
) completedBillingCalc {
	rate := task.RateMultiplier
	if rate < 0 {
		rate = 1.0
	}

	switch task.MediaType {
	case AsyncMediaTypeVideo:
		res := stringFromSummary(task.RequestSummary, "resolution")
		if res == "" && polled.Resolution != "" {
			if normRes, ok := NormalizeAsyncVideoResolution(polled.Resolution); ok {
				res = normRes
			}
		}
		if res == "" {
			res = "720p"
		}
		outputSec := polled.OutputDurationSec
		if outputSec <= 0 && len(upstreamArts) > 0 && upstreamArts[0].Duration > 0 {
			outputSec = upstreamArts[0].Duration
		}
		if outputSec <= 0 && task.RequestedDurationSeconds > 0 {
			outputSec = float64(task.RequestedDurationSeconds)
		}
		inputSec := polled.InputVideoSec
		if inputSec <= 0 {
			inputSec = task.InputVideoDurationSeconds
		}
		videoPricing := ResolveEffectiveAsyncVideoPricing(group, account, task.Model)
		if isPerTokenVideoTask(task) {
			unitPrice, ok := videoPricing.LookupVideoTokenUnitPrice(res, task.HasVideoInput)
			if !ok {
				unitPrice = task.UnitPrice
			}
			totalTokens := polled.TotalTokens
			completionTokens := polled.CompletionTokens
			if totalTokens <= 0 && completionTokens > 0 {
				totalTokens = completionTokens
			}
			if totalTokens <= 0 {
				totalTokens = int64FromSummary(task.RequestSummary, "estimated_tokens")
			}
			if completionTokens <= 0 && totalTokens > 0 {
				completionTokens = totalTokens
			}
			tokCalc := CalculateVideoTokenCostWithUnitPrice(res, totalTokens, unitPrice, rate)
			return completedBillingCalc{
				inputVideoDurationSec: inputSec,
				actualDurationSec:     outputSec,
				billingSeconds:        0,
				billingRule:           VideoBillingModePerToken,
				unitPrice:             tokCalc.UnitPrice,
				baseCost:              tokCalc.BaseCost,
				actualCost:            tokCalc.ActualCost,
				totalTokens:           totalTokens,
				completionTokens:      completionTokens,
			}
		}

		resCalc := CalculateVideoCost(
			videoPricing,
			task.Model,
			res,
			outputSec,
			inputSec,
			task.HasVideoInput,
			rate,
		)
		return completedBillingCalc{
			inputVideoDurationSec: inputSec,
			actualDurationSec:     outputSec,
			billingSeconds:        resCalc.BillingSeconds,
			billingRule:           resCalc.BillingRule,
			unitPrice:             resCalc.UnitPrice,
			baseCost:              resCalc.BaseCost,
			actualCost:            resCalc.ActualCost,
			totalTokens:           polled.TotalTokens,
			completionTokens:      polled.CompletionTokens,
		}

	case AsyncMediaTypeAudio:
		outputSec := polled.OutputDurationSec
		if outputSec <= 0 {
			for _, art := range upstreamArts {
				if art.Duration > 0 {
					outputSec += art.Duration
				}
			}
		}
		if outputSec <= 0 && task.RequestedDurationSeconds > 0 {
			outputSec = float64(task.RequestedDurationSeconds)
		}
		audioPricing := ResolveEffectiveAsyncAudioPricing(group, account, task.Model)
		resCalc := CalculateAudioCost(audioPricing, outputSec, task.HasVideoInput, rate)
		return completedBillingCalc{
			actualDurationSec: outputSec,
			billingSeconds:    resCalc.BillingSeconds,
			billingRule:       "audio_ceil_sec",
			unitPrice:         resCalc.UnitPrice,
			baseCost:          resCalc.BaseCost,
			actualCost:        resCalc.ActualCost,
		}

	case AsyncMediaTypeImage:
		imagePricing := ResolveEffectiveAsyncImagePricing(group, account, task.Model)
		if IsFlatPerImageAsyncModel(task.Model) || task.BillingRule == "image_per_image" {
			actualCount := len(upstreamArts)
			unitPrice, priced := LookupFlatImageUnitPrice(imagePricing)
			if !priced {
				unitPrice = task.UnitPrice
				if imagePricing == nil {
					imagePricing = &AsyncImagePricing{}
				} else {
					imagePricing = cloneAsyncImagePricing(imagePricing)
				}
				imagePricing.DefaultPrice = AsyncPricePtr(unitPrice)
			}
			fallbackRatio := stringFromSummary(task.RequestSummary, "aspect_ratio")
			if fallbackRatio == "" {
				fallbackRatio = stringFromSummary(task.RequestSummary, "ratio")
			}
			sizes := make([]string, 0, actualCount)
			for _, art := range upstreamArts {
				sz := strings.TrimSpace(art.Size)
				if sz == "" {
					sz = fallbackRatio
				}
				sizes = append(sizes, sz)
			}
			resCalc := CalculateFlatImageCost(imagePricing, task.InputImageCount, actualCount, rate)
			return completedBillingCalc{
				billingRule: "image_per_image",
				unitPrice:   unitPrice,
				baseCost:    resCalc.BaseCost,
				actualCost:  resCalc.ActualCost,
				outputSizes: sizes,
			}
		}

		fallbackRes := stringFromSummary(task.RequestSummary, "resolution")
		isLayer := boolFromSummary(task.RequestSummary, "layer")
		sizes := make([]string, 0, len(upstreamArts))
		for _, art := range upstreamArts {
			sz := strings.TrimSpace(art.Size)
			if sz == "" {
				sz = fallbackRes
			}
			sizes = append(sizes, sz)
		}
		if len(sizes) == 0 && fallbackRes != "" {
			sizes = append(sizes, fallbackRes)
		}
		resCalc := CalculateImageCostWithLayer(imagePricing, task.InputImageCount, sizes, isLayer, rate)
		unitPrice := ResolveImageOutputUnitPrice(imagePricing, fallbackRes)
		if isLayer {
			unitPrice = ResolveImageLayerUnitPrice(imagePricing, fallbackRes)
		}
		return completedBillingCalc{
			billingRule: "image_tier",
			unitPrice:   unitPrice,
			baseCost:    resCalc.BaseCost,
			actualCost:  resCalc.ActualCost,
			outputSizes: sizes,
		}

	default:
		return completedBillingCalc{
			billingRule: task.BillingRule,
			unitPrice:   task.UnitPrice,
			baseCost:    task.HoldAmount,
			actualCost:  task.HoldAmount,
		}
	}
}

func (s *AsyncMediaGatewayService) settleCompletedTask(
	ctx context.Context,
	task *AsyncMediaTask,
	account *Account,
	calc completedBillingCalc,
) (*AsyncMediaTask, error) {
	if task.BillingStatus == AsyncTaskBillingStatusSettled || task.BillingStatus == AsyncTaskBillingStatusRefunded {
		return task, nil
	}

	if s.billingRepo != nil && (task.HoldAmount > 0 || calc.actualCost > 0) {
		if _, err := s.billingRepo.SettleAsyncTaskBalance(ctx, task.UserID, task.HoldAmount, calc.actualCost, task.TaskID); err != nil {
			if !errors.Is(err, ErrAsyncTaskBillingAlreadyReleased) {
				return nil, err
			}
		}
		s.invalidateUserBalanceCache(ctx, task.UserID)
	}

	actualCost := calc.actualCost
	billingSec := calc.billingSeconds
	billingRule := calc.billingRule
	unitPrice := calc.unitPrice
	actualDur := calc.actualDurationSec
	var inputVideoDurPtr *float64
	if calc.inputVideoDurationSec > 0 {
		v := calc.inputVideoDurationSec
		inputVideoDurPtr = &v
	}

	settled, err := s.taskRepo.UpdateBillingSettled(ctx, task.TaskID, &AsyncMediaTaskBillingSettlementInput{
		BillingStatus:             AsyncTaskBillingStatusSettled,
		ActualCost:                &actualCost,
		BillingSeconds:            &billingSec,
		BillingRule:               &billingRule,
		UnitPrice:                 &unitPrice,
		InputVideoDurationSeconds: inputVideoDurPtr,
		ActualDurationSeconds:     &actualDur,
		ExpectedBillingStatuses:   []string{AsyncTaskBillingStatusHeld, AsyncTaskBillingStatusNone},
	})
	if err != nil {
		if errors.Is(err, ErrAsyncMediaTaskBillingConflict) {
			return s.taskRepo.GetByTaskID(ctx, task.TaskID)
		}
		return nil, err
	}

	s.recordUsageLog(ctx, settled, account, calc)
	return settled, nil
}

func (s *AsyncMediaGatewayService) settleFailedTask(ctx context.Context, task *AsyncMediaTask) (*AsyncMediaTask, error) {
	if task.BillingStatus == AsyncTaskBillingStatusRefunded || task.BillingStatus == AsyncTaskBillingStatusSettled {
		return task, nil
	}

	if s.billingRepo != nil && task.HoldAmount > 0 {
		if _, err := s.billingRepo.ReleaseAsyncTaskBalance(ctx, task.UserID, task.HoldAmount, task.TaskID); err != nil {
			if !errors.Is(err, ErrAsyncTaskBillingAlreadySettled) {
				return nil, err
			}
		}
		s.invalidateUserBalanceCache(ctx, task.UserID)
	}

	zero := 0.0
	released, err := s.taskRepo.UpdateBillingSettled(ctx, task.TaskID, &AsyncMediaTaskBillingSettlementInput{
		BillingStatus:           AsyncTaskBillingStatusRefunded,
		ActualCost:              &zero,
		ExpectedBillingStatuses: []string{AsyncTaskBillingStatusHeld, AsyncTaskBillingStatusNone},
	})
	if err != nil {
		if errors.Is(err, ErrAsyncMediaTaskBillingConflict) {
			return s.taskRepo.GetByTaskID(ctx, task.TaskID)
		}
		return nil, err
	}
	return released, nil
}

func (s *AsyncMediaGatewayService) recordUsageLog(
	ctx context.Context,
	task *AsyncMediaTask,
	account *Account,
	calc completedBillingCalc,
) {
	if s.usageLogRepo == nil || task == nil {
		return
	}
	var accountID int64
	if task.AccountID != nil {
		accountID = *task.AccountID
	} else if account != nil {
		accountID = account.ID
	}
	mediaType := task.MediaType
	billingMode := "async_" + task.MediaType
	var upstreamModelPtr *string
	if task.UpstreamModel != "" && task.UpstreamModel != task.Model {
		um := task.UpstreamModel
		upstreamModelPtr = &um
	}
	var inboundPtr *string
	if task.RequestEndpoint != "" {
		ep := task.RequestEndpoint
		inboundPtr = &ep
	}
	upstreamEP := upstreamSubmitEndpointForTask(task)
	upstreamEPPtr := &upstreamEP

	logEntry := &UsageLog{
		UserID:           task.UserID,
		APIKeyID:         task.APIKeyID,
		AccountID:        accountID,
		RequestID:        AsyncTaskUsageRequestIDPrefix + task.TaskID,
		Model:            task.Model,
		RequestedModel:   task.Model,
		UpstreamModel:    upstreamModelPtr,
		GroupID:          task.GroupID,
		InboundEndpoint:  inboundPtr,
		UpstreamEndpoint: upstreamEPPtr,
		BillingMode:      &billingMode,
		MediaType:        &mediaType,
		TotalCost:        calc.baseCost,
		ActualCost:       calc.actualCost,
		RateMultiplier:   task.RateMultiplier,
		BillingType:      BillingTypeBalance,
		RequestType:      RequestTypeSync,
		CreatedAt:        time.Now().UTC(),
	}

	switch task.MediaType {
	case AsyncMediaTypeVideo:
		logEntry.VideoCount = 1
		if res := stringFromSummary(task.RequestSummary, "resolution"); res != "" {
			logEntry.VideoResolution = &res
		}
		if calc.billingSeconds > 0 {
			sec := calc.billingSeconds
			logEntry.VideoDurationSeconds = &sec
		}
		if calc.totalTokens > 0 {
			logEntry.OutputTokens = int(calc.totalTokens)
		}
	case AsyncMediaTypeImage:
		count := len(calc.outputSizes)
		if count <= 0 {
			count = len(task.ArtifactURLs)
		}
		if count <= 0 {
			count = 1
		}
		logEntry.ImageCount = count
		if res := stringFromSummary(task.RequestSummary, "resolution"); res != "" {
			logEntry.ImageSize = &res
		} else if ratio := stringFromSummary(task.RequestSummary, "aspect_ratio"); ratio != "" {
			logEntry.ImageSize = &ratio
		}
		if len(calc.outputSizes) > 0 {
			breakdown := make(map[string]int)
			for _, sz := range calc.outputSizes {
				if sz != "" {
					breakdown[sz]++
				}
			}
			if len(breakdown) > 0 {
				logEntry.ImageSizeBreakdown = breakdown
			}
		}
	}

	if _, err := s.usageLogRepo.Create(ctx, logEntry); err != nil {
		logger.LegacyPrintf("service.async_media_gateway", "[AsyncMediaGateway] record usage log failed for task %s: %v", task.TaskID, err)
	}
}

// ─── 产物交付（passthrough / oss_mirror / proxy） ───

func (s *AsyncMediaGatewayService) resolveEffectiveDeliveryMode(ctx context.Context, asyncCfg *AsyncAccountConfig) string {
	if asyncCfg != nil && strings.EqualFold(strings.TrimSpace(asyncCfg.ArtifactDeliveryMode), AsyncArtifactDeliveryModePassthrough) {
		return AsyncArtifactDeliveryModePassthrough
	}
	if s.settingsService != nil {
		mode := s.settingsService.GetGlobalArtifactDeliveryMode(ctx)
		switch mode {
		case AsyncArtifactDeliveryModePassthrough, AsyncArtifactDeliveryModeOSSMirror, AsyncArtifactDeliveryModeProxy:
			return mode
		}
	}
	return AsyncArtifactDeliveryModePassthrough
}

func (s *AsyncMediaGatewayService) deliverArtifacts(
	ctx context.Context,
	task *AsyncMediaTask,
	deliveryMode string,
	upstreamArts []AsyncMediaArtifact,
) ([]AsyncMediaArtifact, error) {
	if len(upstreamArts) == 0 {
		return []AsyncMediaArtifact{}, nil
	}
	out := make([]AsyncMediaArtifact, 0, len(upstreamArts))
	for i, art := range upstreamArts {
		cloned := cloneArtifact(art)

		switch deliveryMode {
		case AsyncArtifactDeliveryModePassthrough:
			out = append(out, cloned)

		case AsyncArtifactDeliveryModeOSSMirror:
			if s.ossService == nil {
				return nil, ErrAsyncMediaOSSNotEnabled
			}
			mirroredURL, err := s.ossService.MirrorArtifactToOSS(ctx, art.URL, task.MediaType, task.TaskID, i, "")
			if err != nil {
				return nil, err
			}
			cloned.URL = mirroredURL
			out = append(out, cloned)

		case AsyncArtifactDeliveryModeProxy:
			cloned.URL = buildProxyContentPath(task.MediaType, task.TaskID, i)
			out = append(out, cloned)

		default:
			out = append(out, cloned)
		}
	}
	return out, nil
}

func buildProxyContentPath(mediaType, taskID string, index int) string {
	var base string
	switch mediaType {
	case AsyncMediaTypeVideo:
		base = fmt.Sprintf("/v1/videos/%s/content", taskID)
	case AsyncMediaTypeAudio:
		base = fmt.Sprintf("/v1/audio/tasks/%s/content", taskID)
	case AsyncMediaTypeImage:
		base = fmt.Sprintf("/v1/images/%s/content", taskID)
	default:
		base = fmt.Sprintf("/v1/videos/%s/content", taskID)
	}
	if index > 0 {
		return fmt.Sprintf("%s?index=%d", base, index)
	}
	return base
}

// ─── 选号、上游 HTTP 调用与预扣/退还辅助 ───

func (s *AsyncMediaGatewayService) ensureSubmitDeps() error {
	if s == nil || s.taskRepo == nil || s.accountRepo == nil || s.httpUpstream == nil {
		return infraerrors.ServiceUnavailable("ASYNC_MEDIA_UNAVAILABLE", "async media gateway service is not properly initialized")
	}
	return nil
}

func (s *AsyncMediaGatewayService) checkIdempotency(
	ctx context.Context,
	userID int64,
	idempotencyKey string,
) (*AsyncMediaTask, bool, error) {
	key := strings.TrimSpace(idempotencyKey)
	if key == "" {
		return nil, false, nil
	}
	existing, err := s.taskRepo.GetByIdempotencyKey(ctx, userID, key)
	if err != nil {
		if errors.Is(err, ErrAsyncMediaTaskNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if existing != nil {
		return existing, true, nil
	}
	return nil, false, nil
}

func (s *AsyncMediaGatewayService) createTaskOrFallbackIdempotency(
	ctx context.Context,
	task *AsyncMediaTask,
	held bool,
) (*AsyncMediaTask, error) {
	created, err := s.taskRepo.Create(ctx, task)
	if err != nil {
		// 并发幂等碰撞兜底：若刚被同 (user_id, idempotency_key) 抢先落库，退还本次重复冻结并返回已有任务。
		if errors.Is(err, ErrAsyncMediaTaskExists) && task.IdempotencyKey != nil && *task.IdempotencyKey != "" {
			s.releaseBalanceBestEffort(ctx, task.UserID, task.HoldAmount, task.TaskID, held)
			if existing, lookupErr := s.taskRepo.GetByIdempotencyKey(ctx, task.UserID, *task.IdempotencyKey); lookupErr == nil && existing != nil {
				return existing, nil
			}
		}
		s.releaseBalanceBestEffort(ctx, task.UserID, task.HoldAmount, task.TaskID, held)
		return nil, err
	}
	return created, nil
}

func (s *AsyncMediaGatewayService) reserveBalance(
	ctx context.Context,
	userID int64,
	holdAmount float64,
	taskID string,
) (bool, error) {
	amount := QuantizeUsageBillingAmount(holdAmount)
	if amount <= 0 || s.billingRepo == nil {
		return false, nil
	}
	res, err := s.billingRepo.ReserveAsyncTaskBalance(ctx, userID, amount, taskID)
	if err != nil {
		return false, err
	}
	s.invalidateUserBalanceCache(ctx, userID)
	return res != nil && res.Applied, nil
}

func (s *AsyncMediaGatewayService) releaseBalanceBestEffort(
	ctx context.Context,
	userID int64,
	holdAmount float64,
	taskID string,
	held bool,
) {
	if !held || holdAmount <= 0 || s.billingRepo == nil {
		return
	}
	releaseCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := s.billingRepo.ReleaseAsyncTaskBalance(releaseCtx, userID, holdAmount, taskID); err != nil {
		logger.LegacyPrintf("service.async_media_gateway", "[AsyncMediaGateway] release balance failed task=%s user=%d amount=%f: %v", taskID, userID, holdAmount, err)
		return
	}
	s.invalidateUserBalanceCache(releaseCtx, userID)
}

func (s *AsyncMediaGatewayService) invalidateUserBalanceCache(ctx context.Context, userID int64) {
	if s.billingCache == nil || userID <= 0 {
		return
	}
	_ = s.billingCache.InvalidateUserBalance(ctx, userID)
}

func (s *AsyncMediaGatewayService) loadGroupForBilling(ctx context.Context, groupID *int64) (*Group, error) {
	if s == nil || s.groupRepo == nil || groupID == nil || *groupID <= 0 {
		return nil, nil
	}
	grp, err := s.groupRepo.GetByIDLite(ctx, *groupID)
	if err != nil {
		if errors.Is(err, ErrGroupNotFound) {
			logger.LegacyPrintf("service.async_media_gateway", "[AsyncMediaGateway] group %d not found during billing, falling back to account pricing", *groupID)
			return nil, nil
		}
		return nil, err
	}
	return grp, nil
}

func (s *AsyncMediaGatewayService) resolveSubmitGroup(ctx context.Context, input AsyncMediaSubmitInput) (*Group, error) {
	grp, err := s.loadGroupForBilling(ctx, input.GroupID)
	if err != nil {
		return nil, err
	}
	if grp != nil {
		return grp, nil
	}
	return input.Group, nil
}

func resolveRateMultiplierWithGroup(group *Group, provided float64) float64 {
	if provided > 0 {
		return provided
	}
	if group != nil && group.RateMultiplier > 0 {
		return group.RateMultiplier
	}
	return 1.0
}

func (s *AsyncMediaGatewayService) selectAsyncAccount(
	ctx context.Context,
	groupID *int64,
	platform string,
	requestedModel string,
	requiredAdapter string,
	requiredResolution string,
) (*Account, *AsyncAccountConfig, error) {
	var accounts []Account
	var err error
	if groupID != nil && *groupID > 0 {
		accounts, err = s.accountRepo.ListSchedulableByGroupIDAndPlatform(ctx, *groupID, platform)
	} else {
		accounts, err = s.accountRepo.ListSchedulableByPlatform(ctx, platform)
	}
	if err != nil {
		return nil, nil, err
	}

	requiredAdapter = strings.ToLower(strings.TrimSpace(requiredAdapter))
	modelCandidates := make([]*Account, 0, len(accounts))
	for i := range accounts {
		acc := accounts[i]
		if !acc.IsSchedulable() {
			continue
		}
		if acc.Platform != platform {
			continue
		}
		if strings.TrimSpace(acc.GetCredential("api_key")) == "" {
			continue
		}
		if !acc.IsModelSupported(requestedModel) {
			continue
		}
		if requiredAdapter != "" {
			cfg, cfgErr := GetAsyncAccountConfig(&acc)
			if cfgErr != nil || cfg == nil || cfg.EffectiveUpstreamAdapter() != requiredAdapter {
				continue
			}
		}
		accCopy := acc
		modelCandidates = append(modelCandidates, &accCopy)
	}

	if len(modelCandidates) == 0 {
		if requiredAdapter == AsyncVideoUpstreamAdapterNewtoken {
			return nil, nil, newAsyncMediaValidationError(
				"protocol_not_supported",
				"Volcengine official protocol (/api/v3/contents/generations/tasks) is only available for Seedance official-relay groups; please switch to a Seedance official-relay group or use POST /v1/videos",
			)
		}
		return nil, nil, ErrAsyncMediaNoAvailableAccount
	}

	candidates := modelCandidates
	requiredResolution = strings.ToLower(strings.TrimSpace(requiredResolution))
	if platform == PlatformAsyncVideo && requiredResolution != "" {
		resolutionCandidates := make([]*Account, 0, len(modelCandidates))
		for _, acc := range modelCandidates {
			if acc.IsAsyncModelResolutionSupported(requestedModel, requiredResolution) {
				resolutionCandidates = append(resolutionCandidates, acc)
			}
		}
		if len(resolutionCandidates) == 0 {
			canonicalModel := CanonicalizeAsyncModelName(requestedModel)
			if canonicalModel == "" {
				canonicalModel = strings.TrimSpace(requestedModel)
			}
			enabledResolutions := unionAsyncAccountModelResolutions(canonicalModel, modelCandidates)
			if len(enabledResolutions) > 0 {
				return nil, nil, newAsyncMediaValidationError(
					"invalid_resolution",
					"该分组不支持此分辨率（模型 %s 不支持 %s，当前分组支持：%s）",
					canonicalModel,
					requiredResolution,
					strings.Join(enabledResolutions, ", "),
				)
			}
			return nil, nil, newAsyncMediaValidationError("invalid_resolution", "该分组不支持此分辨率")
		}
		candidates = resolutionCandidates
	}

	// 按优先级升序挑选最高优先级桶，桶内结合 LastUsedAt 升序与原子轮询实现负载均衡。
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}
		if a.LastUsedAt == nil && b.LastUsedAt != nil {
			return true
		}
		if a.LastUsedAt != nil && b.LastUsedAt == nil {
			return false
		}
		if a.LastUsedAt != nil && b.LastUsedAt != nil && !a.LastUsedAt.Equal(*b.LastUsedAt) {
			return a.LastUsedAt.Before(*b.LastUsedAt)
		}
		return a.ID < b.ID
	})

	selected := candidates[0]
	// 当多个同优先级账号均尚无 LastUsedAt 记录时，使用原子轮询均匀分配初始流量。
	if selected.LastUsedAt == nil {
		tieCount := 1
		for tieCount < len(candidates) && candidates[tieCount].Priority == selected.Priority && candidates[tieCount].LastUsedAt == nil {
			tieCount++
		}
		if tieCount > 1 {
			idx := int((s.rrCounter.Add(1) - 1) % uint64(tieCount))
			selected = candidates[idx]
		}
	}
	if selected.ProxyID != nil && *selected.ProxyID > 0 && selected.Proxy == nil && s.proxyRepo != nil {
		if proxy, proxyErr := s.proxyRepo.GetByID(ctx, *selected.ProxyID); proxyErr == nil && proxy != nil {
			selected.Proxy = proxy
		}
	}

	asyncCfg, err := GetAsyncAccountConfig(selected)
	if err != nil {
		return nil, nil, err
	}
	return selected, asyncCfg, nil
}

func (s *AsyncMediaGatewayService) loadBoundAccount(ctx context.Context, task *AsyncMediaTask) (*Account, *AsyncAccountConfig, error) {
	if task.AccountID == nil || *task.AccountID <= 0 {
		return nil, nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_ACCOUNT_MISSING", "async media task has no bound account")
	}
	acc, err := s.accountRepo.GetByID(ctx, *task.AccountID)
	if err != nil {
		return nil, nil, err
	}
	if acc.ProxyID != nil && *acc.ProxyID > 0 && acc.Proxy == nil && s.proxyRepo != nil {
		if proxy, proxyErr := s.proxyRepo.GetByID(ctx, *acc.ProxyID); proxyErr == nil && proxy != nil {
			acc.Proxy = proxy
		}
	}
	asyncCfg, err := GetAsyncAccountConfig(acc)
	if err != nil {
		return nil, nil, err
	}
	return acc, asyncCfg, nil
}

func (s *AsyncMediaGatewayService) doUpstreamJSON(
	ctx context.Context,
	account *Account,
	method string,
	endpointPath string,
	payload []byte,
) ([]byte, error) {
	baseURL := resolveAsyncAccountBaseURL(account)
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	if apiKey == "" {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_ACCOUNT_INVALID", "bound async media account missing api_key")
	}
	targetURL := baseURL + endpointPath

	var bodyReader io.Reader
	if len(payload) > 0 {
		bodyReader = bytes.NewReader(payload)
	}
	reqCtx, cancel := context.WithTimeout(ctx, defaultAsyncMediaUpstreamTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, method, targetURL, bodyReader)
	if err != nil {
		return nil, infraerrors.InternalServer("ASYNC_MEDIA_UPSTREAM_REQUEST_ERROR", "failed to build upstream request").WithCause(err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")
	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	account.ApplyHeaderOverrides(reqCtx, req.Header)

	var proxyURL string
	if account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	resp, err := s.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UPSTREAM_UNAVAILABLE", "upstream request failed").WithCause(err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, readErr := io.ReadAll(io.LimitReader(resp.Body, maxAsyncUpstreamResponseBytes))
	if readErr != nil {
		return nil, infraerrors.ServiceUnavailable("ASYNC_MEDIA_UPSTREAM_READ_ERROR", "failed to read upstream response").WithCause(readErr)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		code, msg := extractUpstreamErrorFields(respBody, resp.StatusCode)
		return nil, &AsyncMediaUpstreamError{
			StatusCode: resp.StatusCode,
			Code:       code,
			Message:    msg,
		}
	}

	return respBody, nil
}

func resolveAsyncAccountBaseURL(account *Account) string {
	if account != nil {
		if raw := strings.TrimRight(strings.TrimSpace(account.GetCredential("base_url")), "/"); raw != "" {
			return raw
		}
		if (account.Platform == PlatformAsyncVideo || account.Platform == PlatformAsyncImage) &&
			account.GetAsyncUpstreamAdapter() == AsyncVideoUpstreamAdapterOairegbox {
			return DefaultOairegboxUpstreamBaseURL
		}
	}
	return DefaultAsyncMediaUpstreamBaseURL
}

func resolveUpstreamMappedModel(account *Account, canonicalModel, rawModel string) string {
	spec, hasSpec := LookupAsyncModelSpec(canonicalModel)
	if !hasSpec && strings.TrimSpace(rawModel) != "" {
		spec, hasSpec = LookupAsyncModelSpec(rawModel)
	}

	adapter := ""
	if account != nil {
		adapter = account.GetAsyncUpstreamAdapter()
	}
	isNewtoken := adapter == AsyncVideoUpstreamAdapterNewtoken

	defaultUpstream := strings.TrimSpace(canonicalModel)
	if hasSpec {
		defaultUpstream = DefaultAsyncUpstreamModelForAdapter(spec.Name, adapter)
	}

	if account == nil {
		return defaultUpstream
	}

	mapping := account.GetModelMapping()
	if len(mapping) == 0 {
		return defaultUpstream
	}

	// Build prioritized candidate keys: canonical spec name -> raw requested model -> legacy aliases.
	candidates := make([]string, 0, 5)
	addCandidate := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		for _, existing := range candidates {
			if existing == v {
				return
			}
		}
		candidates = append(candidates, v)
	}
	if hasSpec {
		addCandidate(spec.Name)
	}
	addCandidate(canonicalModel)
	addCandidate(rawModel)
	if hasSpec {
		for _, alias := range spec.Aliases {
			addCandidate(alias)
		}
	}

	// 1. Exact key match (prioritizing canonical name, then raw model, then aliases).
	var mapped string
	var matched bool
	for _, cand := range candidates {
		if target, ok := mapping[cand]; ok {
			mapped = strings.TrimSpace(target)
			matched = true
			break
		}
	}

	// 2. Case-insensitive / canonicalized exact key match (prefer canonical key over alias key).
	if !matched {
		targetCanon := CanonicalizeAsyncModelName(canonicalModel)
		for _, k := range sortedCanonicalPriorityKeys(mapping) {
			if CanonicalizeAsyncModelName(k) == targetCanon {
				mapped = strings.TrimSpace(mapping[k])
				matched = true
			}
		}
	}

	// 3. Wildcard match.
	if !matched {
		for _, cand := range candidates {
			if target, ok := matchWildcardMappingResult(mapping, cand); ok {
				mapped = strings.TrimSpace(target)
				matched = true
				break
			}
		}
	}

	if !matched || mapped == "" || strings.Contains(mapped, "*") {
		return defaultUpstream
	}

	// If mapping resolves back to the public canonical name (e.g. "seedance-2.0": "seedance-2.0"
	// or wildcard passthrough) while the adapter defines a distinct upstream model ID, automatically
	// translate to the adapter's default upstream model. For newtoken accounts, also translate
	// legacy "sdj-*" aliases to the official "doubao-seedance-*" ID.
	if hasSpec && defaultUpstream != "" {
		if strings.EqualFold(mapped, spec.Name) {
			return defaultUpstream
		}
		if isNewtoken && spec.DefaultUpstreamModel != "" && strings.EqualFold(mapped, spec.DefaultUpstreamModel) {
			return defaultUpstream
		}
	}
	return mapped
}

func (s *AsyncMediaGatewayService) resolveNewtokenDraftTaskID(ctx context.Context, userID int64, draftTaskID string) string {
	trimmed := strings.TrimSpace(draftTaskID)
	if trimmed == "" || s == nil || s.taskRepo == nil {
		return trimmed
	}
	draftTask, err := s.taskRepo.GetByTaskID(ctx, trimmed)
	if err != nil || draftTask == nil {
		return trimmed
	}
	// 仅替换归属当前用户的站内任务 ID，防止跨用户引用他人草稿。
	if draftTask.UserID != userID {
		return trimmed
	}
	if upID := strings.TrimSpace(draftTask.UpstreamTaskID); upID != "" {
		return upID
	}
	return trimmed
}

// buildNewtokenSeedanceUpstreamPayload 按 NewToken 官方 Seedance 任务协议
// (POST /api/v3/contents/generations/tasks) 构造上游请求体。
func buildNewtokenSeedanceUpstreamPayload(
	rawBody []byte,
	parsed *ParsedAsyncVideoRequest,
	spec AsyncModelSpec,
	upstreamModel string,
	resolvedDraftTaskID string,
) ([]byte, error) {
	if parsed == nil {
		return rewritePayloadModel(rawBody, upstreamModel)
	}
	root := gjson.ParseBytes(rawBody)
	payload := make(map[string]any, 16)
	payload["model"] = upstreamModel

	// 按官方文档 resolution 为必填，省略会返回 invalid_resolution。
	res := strings.ToLower(strings.TrimSpace(parsed.Resolution))
	if res == "" {
		res = strings.ToLower(strings.TrimSpace(spec.DefaultResolution))
	}
	if res == "" {
		res = "720p"
	}
	payload["resolution"] = res

	isDraftUpgrade := spec.AllowDraft && strings.TrimSpace(resolvedDraftTaskID) != ""
	content := buildNormalizedVideoContent(root, parsed)
	if isDraftUpgrade {
		content = append(content, map[string]any{
			"type":       "draft_task",
			"draft_task": map[string]any{"id": strings.TrimSpace(resolvedDraftTaskID)},
		})
	}
	if len(content) > 0 {
		payload["content"] = content
	}

	// ratio 仅转发官方支持的 6 种比例，adaptive / auto 一律省略避免上游报错。
	if isNewtokenSupportedRatio(parsed.Ratio) {
		payload["ratio"] = strings.ToLower(strings.TrimSpace(parsed.Ratio))
	}

	// duration：普通请求存在或非零时透传；草稿升级仅在显式提供时透传。
	if isDraftUpgrade {
		if parsed.DurationProvided && parsed.DurationSeconds != 0 {
			payload["duration"] = parsed.DurationSeconds
		}
	} else if parsed.DurationProvided || parsed.DurationSeconds != 0 {
		payload["duration"] = parsed.DurationSeconds
	}

	// draft 仅 seedance-2.5 且显式传入（true 或 false）时转发，省略时不发送。
	if spec.AllowDraft && !isDraftUpgrade && parsed.DraftFlag != nil {
		payload["draft"] = *parsed.DraftFlag
	}

	// omni_reference_task_type 仅 seedance-2.5 / seedance-2.6 / seedance-2.6-flash 且携带参考视频时转发。
	if !isDraftUpgrade && parsed.HasVideoInput && newtokenSupportsOmniReferenceTaskType(spec.Name) && isNewtokenSupportedOmniTaskType(parsed.OmniTaskType) {
		payload["omni_reference_task_type"] = strings.ToLower(strings.TrimSpace(parsed.OmniTaskType))
	}

	if parsed.GenerateAudio != nil {
		payload["generate_audio"] = *parsed.GenerateAudio
	}
	if parsed.Seed != nil {
		payload["seed"] = *parsed.Seed
	}
	if parsed.Watermark != nil {
		payload["watermark"] = *parsed.Watermark
	}

	copyOptionalJSONFields(payload, root,
		"output_format",
		"return_last_frame",
		"priority",
		"execution_expires_after",
		"tools",
		"safety_identifier",
	)
	return json.Marshal(payload)
}

func isNewtokenSupportedRatio(ratio string) bool {
	switch strings.ToLower(strings.TrimSpace(ratio)) {
	case "16:9", "9:16", "1:1", "21:9", "4:3", "3:4":
		return true
	default:
		return false
	}
}

func newtokenSupportsOmniReferenceTaskType(canonicalModel string) bool {
	switch CanonicalizeAsyncModelName(canonicalModel) {
	case "seedance-2.5", "seedance-2.6", "seedance-2.6-flash":
		return true
	default:
		return false
	}
}

func isNewtokenSupportedOmniTaskType(taskType string) bool {
	switch strings.ToLower(strings.TrimSpace(taskType)) {
	case "auto", "reference", "edit", "extend":
		return true
	default:
		return false
	}
}

// buildOairegboxMuseVideoUpstreamPayload 按 Oairegbox Muse Video 2.0 协议
// (POST /v1/videos) 将统一下游视频请求精准转译为上游 JSON：
//   - seconds 严格以字符串形式发送（例如 "5" / "15" / "30"），绝不发送整型 duration；
//   - aspect_ratio 仅透传 16:9 / 9:16 / 1:1 / 4:3 / 3:4（严禁 21:9，adaptive 或首尾帧场景省略）；
//   - 参考素材统一使用 snake_case（first_frame / last_frame / reference_images / reference_videos / reference_audios）；
//   - 始终固定写入 style_preset="none" 与 skill_preset="none"，绝不透传下游任何画风或电影学技能字段。
func buildOairegboxMuseVideoUpstreamPayload(
	rawBody []byte,
	parsed *ParsedAsyncVideoRequest,
	spec AsyncModelSpec,
	upstreamModel string,
) ([]byte, error) {
	if parsed == nil {
		return nil, newAsyncMediaValidationError("invalid_request", "parsed video request is required")
	}
	root := gjson.ParseBytes(rawBody)
	payload := make(map[string]any, 16)

	model := strings.TrimSpace(upstreamModel)
	if model == "" {
		model = "muse-video-2.0"
	}
	payload["model"] = model
	if parsed.Prompt != "" {
		payload["prompt"] = parsed.Prompt
	}

	sec := parsed.DurationSeconds
	if sec <= 0 {
		sec = spec.DefaultDurationSec
	}
	if sec > 0 {
		payload["seconds"] = strconv.Itoa(sec)
	}

	hasFirstOrLastFrame := parsed.HasFirstOrLastFrame || len(parsed.FirstFrameURLs) > 0 || len(parsed.LastFrameURLs) > 0
	if !hasFirstOrLastFrame && isOairegboxMuseSupportedAspectRatio(parsed.Ratio) {
		payload["aspect_ratio"] = strings.ToLower(strings.TrimSpace(parsed.Ratio))
	}

	if len(parsed.FirstFrameURLs) > 0 {
		payload["first_frame"] = parsed.FirstFrameURLs[0]
	}
	if len(parsed.LastFrameURLs) > 0 {
		payload["last_frame"] = parsed.LastFrameURLs[0]
	}
	if !hasFirstOrLastFrame {
		if len(parsed.ReferenceImageURLs) > 0 {
			payload["reference_images"] = parsed.ReferenceImageURLs
		}
		if len(parsed.ReferenceVideoURLs) > 0 {
			payload["reference_videos"] = parsed.ReferenceVideoURLs
		}
		if len(parsed.ReferenceAudioURLs) > 0 {
			payload["reference_audios"] = parsed.ReferenceAudioURLs
		}
	}

	if parsed.Seed != nil {
		payload["seed"] = *parsed.Seed
	} else {
		copyOptionalJSONFields(payload, root, "seed")
	}

	copyOptionalJSONFields(payload, root,
		"negative_prompt",
		"camera_motion",
		"motion",
		"previous_video",
		"mute_voice",
		"mute_speech",
		"mute_character",
		"silent_speech",
		"no_speech",
		"mute",
		"prompt_policy",
		"use_proxy",
	)

	// 强制关闭 Oairegbox 上游内置视觉画风与电影学运镜/导演技能注入，100% 按用户原始 prompt 与参考素材执行。
	payload["style_preset"] = "none"
	payload["skill_preset"] = "none"

	return json.Marshal(payload)
}

func isOairegboxMuseSupportedAspectRatio(ratio string) bool {
	switch strings.ToLower(strings.TrimSpace(ratio)) {
	case "16:9", "9:16", "1:1", "4:3", "3:4":
		return true
	default:
		return false
	}
}

// buildOairegboxMuseImageUpstreamPayload 按 Oairegbox Muse Image 2.0 协议
// (POST /v1/images/generations) 将统一下游异步图片请求精准转译为上游 JSON：
//   - 始终写入 response_format="url" 与 async=true；
//   - 仅透传上游认可字段（model / prompt / aspect_ratio / images / n / output_format / negative_prompt / seed）；
//   - 严禁转发 style / style_preset / custom_style / skill_preset / layer / provider_options。
func buildOairegboxMuseImageUpstreamPayload(
	rawBody []byte,
	parsed *ParsedAsyncImageRequest,
	upstreamModel string,
) ([]byte, error) {
	if parsed == nil {
		return nil, newAsyncMediaValidationError("invalid_request", "parsed image request is required")
	}
	payload := make(map[string]any, 10)

	model := strings.TrimSpace(upstreamModel)
	if model == "" {
		model = "muse-image-2.0"
	}
	payload["model"] = model
	payload["prompt"] = parsed.Prompt

	if parsed.AspectRatio != "" {
		payload["aspect_ratio"] = parsed.AspectRatio
	}
	if len(parsed.ReferenceImageURLs) > 0 {
		payload["images"] = parsed.ReferenceImageURLs
	}
	n := parsed.N
	if n <= 0 {
		n = 1
	}
	payload["n"] = n

	if parsed.OutputFormat != "" {
		payload["output_format"] = parsed.OutputFormat
	}
	if parsed.NegativePrompt != "" {
		payload["negative_prompt"] = parsed.NegativePrompt
	} else if len(rawBody) > 0 {
		if np := strings.TrimSpace(gjson.GetBytes(rawBody, "negative_prompt").String()); np != "" {
			payload["negative_prompt"] = np
		}
	}
	if parsed.Seed != nil {
		payload["seed"] = *parsed.Seed
	} else if len(rawBody) > 0 {
		root := gjson.ParseBytes(rawBody)
		copyOptionalJSONFields(payload, root, "seed")
	}

	payload["response_format"] = "url"
	payload["async"] = true
	return json.Marshal(payload)
}

func rewritePayloadModel(rawBody []byte, model string) ([]byte, error) {
	if len(rawBody) == 0 {
		return rawBody, nil
	}
	updated, err := sjson.SetBytes(rawBody, "model", model)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// buildVideoUpstreamPayload 将校验并规范化后的统一下游视频请求干净重写为上游标准格式：
//   - 对 Muse Video 2.0（AsyncVideoUpstreamProtocolMuse）转译为平铺 JSON（model/prompt/duration/resolution，
//     首尾帧映射 first_image/last_image 并严格剥离 ratio，多参考映射驼峰 referenceImages/referenceVideos/referenceAudios）；
//   - 对 Seedance / HappyWan 统一归一为无重复的 content[]（若原请求已为干净 content[] 则保留原顺序，同时移除所有冗余顶层别名）；
//   - 绝不同时保留 content[] 与顶层媒体别名，杜绝上游重复计费或重复算参考视频时长。
func buildVideoUpstreamPayload(
	rawBody []byte,
	parsed *ParsedAsyncVideoRequest,
	spec AsyncModelSpec,
	upstreamModel string,
) ([]byte, error) {
	if parsed == nil {
		return rewritePayloadModel(rawBody, upstreamModel)
	}
	if spec.UpstreamProtocol == AsyncVideoUpstreamProtocolMuse {
		return buildMuseVideoUpstreamPayload(parsed, upstreamModel)
	}
	root := gjson.ParseBytes(rawBody)
	payload := make(map[string]any, 14)
	payload["model"] = upstreamModel
	if parsed.Resolution != "" {
		payload["resolution"] = parsed.Resolution
	}
	if parsed.Seed != nil {
		payload["seed"] = *parsed.Seed
	}
	if parsed.Watermark != nil {
		payload["watermark"] = *parsed.Watermark
	}
	if parsed.CallbackURL != "" {
		payload["callback_url"] = parsed.CallbackURL
	}

	// 样片升级正片请求仅携带 draft_task_id + resolution 与允许透传的控制字段，不写 content/ratio/duration/omni_reference_task_type。
	if parsed.DraftTaskID != "" {
		payload["draft_task_id"] = parsed.DraftTaskID
		copyOptionalJSONFields(payload, root,
			"return_last_frame",
			"output_format",
			"video_format",
			"service_tier",
			"execution_expires_after",
			"priority",
		)
		return json.Marshal(payload)
	}

	if content := buildNormalizedVideoContent(root, parsed); len(content) > 0 {
		payload["content"] = content
	}
	if parsed.Ratio != "" {
		payload["ratio"] = parsed.Ratio
	}
	if parsed.DurationProvided || parsed.DurationSeconds != 0 {
		payload["duration"] = parsed.DurationSeconds
	}
	if !spec.ForbidOmniTaskType && parsed.OmniTaskType != "" {
		payload["omni_reference_task_type"] = parsed.OmniTaskType
	}
	if parsed.GenerateAudio != nil {
		payload["generate_audio"] = *parsed.GenerateAudio
	}
	if spec.AllowDraft && parsed.Draft {
		payload["draft"] = true
	}

	copyOptionalJSONFields(payload, root,
		"return_last_frame",
		"camera_fixed",
		"output_format",
		"video_format",
		"frames",
		"tools",
		"service_tier",
		"execution_expires_after",
		"negative_prompt",
		"fps",
		"prompt_extend",
		"priority",
	)
	return json.Marshal(payload)
}

// buildMuseVideoUpstreamPayload 将统一下游视频请求精准转译为 Muse Video 2.0 上游期望的干净 JSON。
//   - 仅透传上游认可的字段，绝不发送 content / task_type / seconds / first_frame / last_frame / reference_images 等多余字段；
//   - 首尾帧模式映射为 first_image / last_image，并严格省略 ratio（即使下游传了 ratio 也剥离）；
//   - 多参考素材模式映射为驼峰 referenceImages / referenceVideos / referenceAudios（非空才传），并透传合法 ratio。
func buildMuseVideoUpstreamPayload(parsed *ParsedAsyncVideoRequest, upstreamModel string) ([]byte, error) {
	payload := make(map[string]any, 8)
	payload["model"] = upstreamModel
	if parsed.Prompt != "" {
		payload["prompt"] = parsed.Prompt
	}
	if parsed.DurationProvided || parsed.DurationSeconds > 0 {
		payload["duration"] = parsed.DurationSeconds
	}
	if parsed.Resolution != "" {
		payload["resolution"] = parsed.Resolution
	}

	if parsed.HasFirstOrLastFrame {
		if len(parsed.FirstFrameURLs) > 0 {
			payload["first_image"] = parsed.FirstFrameURLs[0]
		}
		if len(parsed.LastFrameURLs) > 0 {
			payload["last_image"] = parsed.LastFrameURLs[0]
		}
	} else {
		if parsed.Ratio != "" {
			payload["ratio"] = parsed.Ratio
		}
		if len(parsed.ReferenceImageURLs) > 0 {
			payload["referenceImages"] = parsed.ReferenceImageURLs
		}
		if len(parsed.ReferenceVideoURLs) > 0 {
			payload["referenceVideos"] = parsed.ReferenceVideoURLs
		}
		if len(parsed.ReferenceAudioURLs) > 0 {
			payload["referenceAudios"] = parsed.ReferenceAudioURLs
		}
	}

	return json.Marshal(payload)
}

func buildNormalizedVideoContent(root gjson.Result, parsed *ParsedAsyncVideoRequest) []map[string]any {
	items := make([]map[string]any, 0, 4)
	seenText := make(map[string]struct{})
	seenFirstFrame := make(map[string]struct{})
	seenLastFrame := make(map[string]struct{})
	seenRefImages := make(map[string]struct{})
	seenRefVideos := make(map[string]struct{})
	seenRefAudios := make(map[string]struct{})

	// 1. 若原请求已传 content[]，严格按原顺序规范化并去重（确保 @图1/@视频1 序号不被打乱）。
	if content := root.Get("content"); content.Exists() && content.IsArray() {
		for _, item := range content.Array() {
			itemType := strings.ToLower(strings.TrimSpace(item.Get("type").String()))
			role := strings.ToLower(strings.TrimSpace(item.Get("role").String()))
			switch itemType {
			case "text":
				txt := strings.TrimSpace(item.Get("text").String())
				if txt == "" {
					continue
				}
				if _, dup := seenText[txt]; dup {
					continue
				}
				seenText[txt] = struct{}{}
				items = append(items, map[string]any{
					"type": "text",
					"text": txt,
				})
			case "image_url", "image":
				u := extractNestedMediaURL(item, "image_url")
				if u == "" {
					continue
				}
				effectiveRole := role
				if effectiveRole == "" && parsed != nil && slices.Contains(parsed.FirstFrameURLs, u) {
					effectiveRole = "first_frame"
				}
				switch effectiveRole {
				case "first_frame", "firstframe", "first_image", "firstimage":
					if _, dup := seenFirstFrame[u]; dup {
						continue
					}
					seenFirstFrame[u] = struct{}{}
					items = append(items, map[string]any{
						"type":      "image_url",
						"role":      "first_frame",
						"image_url": map[string]any{"url": u},
					})
				case "last_frame", "lastframe", "last_image", "lastimage":
					if _, dup := seenLastFrame[u]; dup {
						continue
					}
					seenLastFrame[u] = struct{}{}
					items = append(items, map[string]any{
						"type":      "image_url",
						"role":      "last_frame",
						"image_url": map[string]any{"url": u},
					})
				default:
					if _, dup := seenRefImages[u]; dup {
						continue
					}
					seenRefImages[u] = struct{}{}
					items = append(items, map[string]any{
						"type":      "image_url",
						"role":      "reference_image",
						"image_url": map[string]any{"url": u},
					})
				}
			case "video_url", "video":
				u := extractNestedMediaURL(item, "video_url")
				if u == "" {
					continue
				}
				if _, dup := seenRefVideos[u]; dup {
					continue
				}
				seenRefVideos[u] = struct{}{}
				items = append(items, map[string]any{
					"type":      "video_url",
					"role":      "reference_video",
					"video_url": map[string]any{"url": u},
				})
			case "audio_url", "audio":
				u := extractNestedMediaURL(item, "audio_url")
				if u == "" {
					continue
				}
				if _, dup := seenRefAudios[u]; dup {
					continue
				}
				seenRefAudios[u] = struct{}{}
				items = append(items, map[string]any{
					"type":      "audio_url",
					"role":      "reference_audio",
					"audio_url": map[string]any{"url": u},
				})
			}
		}
	}

	// 2. 补充顶层 prompt（未与 content[].text 重复时纳入；若原 content 无 text 则置于首位）。
	if topPrompt := strings.TrimSpace(root.Get("prompt").String()); topPrompt != "" {
		if _, dup := seenText[topPrompt]; !dup {
			textItem := map[string]any{
				"type": "text",
				"text": topPrompt,
			}
			if len(seenText) == 0 {
				items = append([]map[string]any{textItem}, items...)
			} else {
				items = append(items, textItem)
			}
			seenText[topPrompt] = struct{}{}
		}
	}

	// 3. 补充仅由顶层便捷字段提供的媒体素材（已收录在 content[] 中的绝不重复追加）。
	for _, u := range parsed.FirstFrameURLs {
		if _, dup := seenFirstFrame[u]; dup {
			continue
		}
		seenFirstFrame[u] = struct{}{}
		items = append(items, map[string]any{
			"type":      "image_url",
			"role":      "first_frame",
			"image_url": map[string]any{"url": u},
		})
	}
	for _, u := range parsed.LastFrameURLs {
		if _, dup := seenLastFrame[u]; dup {
			continue
		}
		seenLastFrame[u] = struct{}{}
		items = append(items, map[string]any{
			"type":      "image_url",
			"role":      "last_frame",
			"image_url": map[string]any{"url": u},
		})
	}
	for _, u := range parsed.ReferenceImageURLs {
		if _, dup := seenRefImages[u]; dup {
			continue
		}
		seenRefImages[u] = struct{}{}
		items = append(items, map[string]any{
			"type":      "image_url",
			"role":      "reference_image",
			"image_url": map[string]any{"url": u},
		})
	}
	for _, u := range parsed.ReferenceVideoURLs {
		if _, dup := seenRefVideos[u]; dup {
			continue
		}
		seenRefVideos[u] = struct{}{}
		items = append(items, map[string]any{
			"type":      "video_url",
			"role":      "reference_video",
			"video_url": map[string]any{"url": u},
		})
	}
	for _, u := range parsed.ReferenceAudioURLs {
		if _, dup := seenRefAudios[u]; dup {
			continue
		}
		seenRefAudios[u] = struct{}{}
		items = append(items, map[string]any{
			"type":      "audio_url",
			"role":      "reference_audio",
			"audio_url": map[string]any{"url": u},
		})
	}

	return items
}

func copyOptionalJSONFields(dst map[string]any, root gjson.Result, keys ...string) {
	for _, key := range keys {
		res := root.Get(key)
		if !res.Exists() || res.Type == gjson.Null {
			continue
		}
		var val any
		if err := json.Unmarshal([]byte(res.Raw), &val); err == nil && val != nil {
			dst[key] = val
		}
	}
}

// ─── 纯 Go 防 SSRF 轻量 MP4/MOV mvhd 时长探测 ───

func (s *AsyncMediaGatewayService) probeReferenceVideosDuration(
	ctx context.Context,
	videoURLs []string,
	rawBody []byte,
) (float64, error) {
	if len(videoURLs) == 0 {
		return 0, nil
	}
	// 过滤出 HTTP(S) URL 并预先校验全部非 asset:// URL 防 SSRF，任一命中私网/回环/元数据立即拒绝。
	httpURLs := make([]string, 0, len(videoURLs))
	for _, rawURL := range videoURLs {
		if isSeedanceAssetURI(rawURL) {
			continue
		}
		if err := validateUpstreamArtifactURL(rawURL); err != nil {
			return 0, err
		}
		httpURLs = append(httpURLs, rawURL)
	}

	var total float64
	var probeErr error
	for _, rawURL := range httpURLs {
		dur, err := s.ProbeMP4DurationSeconds(ctx, rawURL)
		if err != nil {
			if errors.Is(err, ErrAsyncMediaSSRFBlocked) {
				return 0, err
			}
			probeErr = err
			break
		}
		total += dur
	}
	if probeErr == nil && total > 0 {
		return total, nil
	}

	// 若请求体显式提供了 input_video_duration / reference_video_duration，回退使用请求显式声明值。
	if explicit := gjson.GetBytes(rawBody, "input_video_duration").Float(); explicit > 0 {
		return explicit, nil
	}
	if explicit := gjson.GetBytes(rawBody, "reference_video_duration").Float(); explicit > 0 {
		return explicit, nil
	}
	if len(httpURLs) == 0 {
		return 0, nil
	}
	return 0, probeErr
}

// ProbeMP4DurationSeconds 通过带防 SSRF 保护的轻量 Range 请求解析 MP4/MOV mvhd 原子时长（秒）。
func (s *AsyncMediaGatewayService) ProbeMP4DurationSeconds(ctx context.Context, rawURL string) (float64, error) {
	if err := validateUpstreamArtifactURL(rawURL); err != nil {
		return 0, err
	}
	probeCtx, cancel := context.WithTimeout(ctx, defaultMP4ProbeTimeout)
	defer cancel()

	client := s.getDownloadHTTPClient()

	// 第一步：Range 请求头部 64KB，优先命中 fast-start MP4（moov 在文件头）。
	headData, totalSize, isPartial, err := fetchRangeChunk(probeCtx, client, rawURL, 0, defaultMP4ProbeChunkBytes-1, defaultMP4ProbeFallbackBytes)
	if err != nil {
		return 0, err
	}
	if dur, ok := parseMP4DurationSeconds(headData); ok {
		return dur, nil
	}

	// 第二步：若服务器支持 206 Range 且文件大于已读头部，探测文件尾部 256KB（moov 在文件尾）。
	if isPartial && totalSize > int64(len(headData)) {
		tailStart := totalSize - defaultMP4ProbeTailChunkBytes
		if tailStart < int64(len(headData)) {
			tailStart = int64(len(headData))
		}
		tailData, _, _, tailErr := fetchRangeChunk(probeCtx, client, rawURL, tailStart, totalSize-1, defaultMP4ProbeTailChunkBytes)
		if tailErr != nil {
			if errors.Is(tailErr, ErrAsyncMediaSSRFBlocked) {
				return 0, tailErr
			}
		} else if dur, ok := parseMP4DurationSeconds(tailData); ok {
			return dur, nil
		}
	}

	return 0, fmt.Errorf("unable to extract mvhd duration from video URL")
}

func fetchRangeChunk(
	ctx context.Context,
	client *http.Client,
	rawURL string,
	start, end int64,
	fallbackLimit int64,
) (data []byte, totalSize int64, isPartial bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, false, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrAsyncMediaSSRFBlocked) || isSSRFBlockError(err) {
			return nil, 0, false, ErrAsyncMediaSSRFBlocked
		}
		return nil, 0, false, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return nil, 0, false, fmt.Errorf("video probe HTTP status %d", resp.StatusCode)
	}

	maxRead := fallbackLimit
	if resp.StatusCode == http.StatusPartialContent {
		isPartial = true
		maxRead = (end - start + 1)
		if maxRead <= 0 || maxRead > fallbackLimit {
			maxRead = fallbackLimit
		}
		totalSize = parseContentRangeTotal(resp.Header.Get("Content-Range"))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRead))
	if err != nil {
		return nil, 0, isPartial, err
	}
	return body, totalSize, isPartial, nil
}

func parseContentRangeTotal(header string) int64 {
	// 形如 "bytes 0-65535/1048576"
	idx := strings.LastIndex(header, "/")
	if idx < 0 || idx+1 >= len(header) {
		return 0
	}
	totalStr := strings.TrimSpace(header[idx+1:])
	if totalStr == "*" {
		return 0
	}
	total, err := strconv.ParseInt(totalStr, 10, 64)
	if err != nil || total <= 0 {
		return 0
	}
	return total
}

// parseMP4DurationSeconds 从 MP4/MOV 字节切片中解析 moov -> mvhd 原子的时长（秒）。
// 同时支持从文件头顺序遍历顶层 box，以及从尾部截断切片扫描合法的 moov / mvhd box。
func parseMP4DurationSeconds(data []byte) (float64, bool) {
	if len(data) < 28 {
		return 0, false
	}
	// 1. 标准顶层 ISO BMFF box 遍历。
	if dur, ok := walkISOBoxesForMVHD(data, 0); ok {
		return dur, true
	}
	// 2. 当数据来自文件尾部 Range 切片时，首字节可能落在前一个 mdat box 中间，
	// 直接扫描 "moov" 或 "mvhd" box 标记并做严格结构校验。
	if dur, ok := scanTaggedBoxForMVHD(data, "moov"); ok {
		return dur, true
	}
	if dur, ok := scanDirectMVHD(data); ok {
		return dur, true
	}
	return 0, false
}

func walkISOBoxesForMVHD(buf []byte, depth int) (float64, bool) {
	if depth > 4 {
		return 0, false
	}
	offset := 0
	for offset+8 <= len(buf) {
		size32 := binary.BigEndian.Uint32(buf[offset : offset+4])
		boxType := string(buf[offset+4 : offset+8])

		headerLen := 8
		var boxSize int64
		switch size32 {
		case 0:
			boxSize = int64(len(buf) - offset)
		case 1:
			if offset+16 > len(buf) {
				return 0, false
			}
			boxSize = int64(binary.BigEndian.Uint64(buf[offset+8 : offset+16]))
			headerLen = 16
		default:
			boxSize = int64(size32)
		}
		if boxSize < int64(headerLen) {
			return 0, false
		}

		payloadStart := offset + headerLen
		boxEnd := offset + int(boxSize)
		if boxEnd < payloadStart || boxEnd > len(buf) {
			// 允许被截断的 moov box 在已有切片内尝试查找 mvhd。
			if boxType == "moov" && payloadStart < len(buf) {
				if dur, ok := walkISOBoxesForMVHD(buf[payloadStart:], depth+1); ok {
					return dur, true
				}
			}
			return 0, false
		}

		payload := buf[payloadStart:boxEnd]
		switch boxType {
		case "mvhd":
			if dur, ok := parseMVHDPayload(payload); ok {
				return dur, true
			}
		case "moov":
			if dur, ok := walkISOBoxesForMVHD(payload, depth+1); ok {
				return dur, true
			}
		}

		offset = boxEnd
	}
	return 0, false
}

func scanTaggedBoxForMVHD(data []byte, tag string) (float64, bool) {
	needle := []byte(tag)
	searchFrom := 4
	for searchFrom < len(data) {
		idx := bytes.Index(data[searchFrom:], needle)
		if idx < 0 {
			return 0, false
		}
		pos := searchFrom + idx - 4
		if dur, ok := walkISOBoxesForMVHD(data[pos:], 0); ok {
			return dur, true
		}
		searchFrom = pos + 8
	}
	return 0, false
}

func scanDirectMVHD(data []byte) (float64, bool) {
	needle := []byte("mvhd")
	searchFrom := 4
	for searchFrom < len(data) {
		idx := bytes.Index(data[searchFrom:], needle)
		if idx < 0 {
			return 0, false
		}
		pos := searchFrom + idx - 4
		if pos+8 <= len(data) {
			size32 := binary.BigEndian.Uint32(data[pos : pos+4])
			// 典型 mvhd 盒大小为 108 (v0) 或 120 (v1) 字节。
			if size32 >= 28 && size32 <= 256 && pos+int(size32) <= len(data) {
				if dur, ok := parseMVHDPayload(data[pos+8 : pos+int(size32)]); ok {
					return dur, true
				}
			}
		}
		searchFrom = pos + 8
	}
	return 0, false
}

func parseMVHDPayload(payload []byte) (float64, bool) {
	if len(payload) < 20 {
		return 0, false
	}
	version := payload[0]
	var timescale uint32
	var duration uint64
	switch version {
	case 0:
		if len(payload) < 20 {
			return 0, false
		}
		timescale = binary.BigEndian.Uint32(payload[12:16])
		duration = uint64(binary.BigEndian.Uint32(payload[16:20]))
	case 1:
		if len(payload) < 32 {
			return 0, false
		}
		timescale = binary.BigEndian.Uint32(payload[20:24])
		duration = binary.BigEndian.Uint64(payload[24:32])
	default:
		return 0, false
	}
	if timescale == 0 || duration == 0 {
		return 0, false
	}
	seconds := float64(duration) / float64(timescale)
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds <= 0 || seconds > 36000 {
		return 0, false
	}
	return seconds, true
}

// ─── 上游响应解析（Video / Audio / Image） ───

type parsedUpstreamPollResult struct {
	Status            string
	Progress          int
	OutputDurationSec float64
	InputVideoSec     float64
	TotalTokens       int64
	CompletionTokens  int64
	Resolution        string
	Artifacts         []AsyncMediaArtifact
	ErrorCode         string
	ErrorMessage      string
	RawResponse       map[string]any
}

func parseVideoSubmitResponse(body []byte) (upstreamTaskID, status string, progress int, raw map[string]any) {
	raw = unmarshalJSONMap(body)
	root := gjson.ParseBytes(body)
	upstreamTaskID = firstNonEmptyGJSON(root, "task_id", "id", "data.task_id", "data.id")
	status = normalizeUpstreamStatus(firstNonEmptyGJSON(root, "status", "data.status"))
	if status == "" {
		status = AsyncTaskStatusQueued
	}
	progress = int(firstIntGJSON(root, "progress", "data.progress"))
	return upstreamTaskID, status, progress, raw
}

func parseAudioSubmitResponse(body []byte) (upstreamTaskID, status string, progress int, raw map[string]any) {
	raw = unmarshalJSONMap(body)
	root := gjson.ParseBytes(body)
	upstreamTaskID = firstNonEmptyGJSON(root, "data.0.task_id", "data.0.id", "data.task_id", "data.id", "task_id", "id")
	status = normalizeUpstreamStatus(firstNonEmptyGJSON(root, "data.0.status", "data.status", "status"))
	if status == "" {
		status = AsyncTaskStatusQueued
	}
	progress = int(firstIntGJSON(root, "data.0.progress", "data.progress", "progress"))
	return upstreamTaskID, status, progress, raw
}

type parsedImageSubmitResult struct {
	upstreamTaskID     string
	status             string
	progress           int
	immediateCompleted bool
	artifacts          []AsyncMediaArtifact
	raw                map[string]any
}

func parseImageSubmitResponseDetailed(body []byte, allowImmediateArtifacts bool) parsedImageSubmitResult {
	raw := unmarshalJSONMap(body)
	root := gjson.ParseBytes(body)
	upstreamTaskID := firstNonEmptyGJSON(root, "task_id", "id", "data.task_id", "data.id")
	rawStatus := firstNonEmptyGJSON(root, "status", "data.status")
	status := normalizeUpstreamStatus(rawStatus)
	progress := int(firstIntGJSON(root, "progress", "data.progress"))

	var artifacts []AsyncMediaArtifact
	if allowImmediateArtifacts {
		artifacts = extractImageArtifacts(root)
	}
	immediateCompleted := allowImmediateArtifacts &&
		len(artifacts) > 0 &&
		status != AsyncTaskStatusQueued &&
		status != AsyncTaskStatusInProgress &&
		status != AsyncTaskStatusFailed
	if immediateCompleted {
		status = AsyncTaskStatusCompleted
		progress = 100
	} else if status == "" {
		status = AsyncTaskStatusQueued
	}
	return parsedImageSubmitResult{
		upstreamTaskID:     upstreamTaskID,
		status:             status,
		progress:           progress,
		immediateCompleted: immediateCompleted,
		artifacts:          artifacts,
		raw:                raw,
	}
}

func resolveTaskUpstreamAdapter(task *AsyncMediaTask, asyncCfg *AsyncAccountConfig) string {
	if task != nil {
		if adapter := strings.ToLower(strings.TrimSpace(stringFromSummary(task.RequestSummary, "upstream_adapter"))); adapter != "" {
			switch adapter {
			case AsyncVideoUpstreamAdapterNewtoken:
				return AsyncVideoUpstreamAdapterNewtoken
			case AsyncVideoUpstreamAdapterOairegbox:
				return AsyncVideoUpstreamAdapterOairegbox
			default:
				return AsyncVideoUpstreamAdapterDefault
			}
		}
	}
	if task != nil && asyncCfg != nil {
		switch task.MediaType {
		case AsyncMediaTypeVideo:
			return asyncCfg.EffectiveUpstreamAdapter()
		case AsyncMediaTypeImage:
			if asyncCfg.EffectiveUpstreamAdapter() == AsyncVideoUpstreamAdapterOairegbox {
				return AsyncVideoUpstreamAdapterOairegbox
			}
		}
	}
	return AsyncVideoUpstreamAdapterDefault
}

func buildUpstreamPollPath(mediaType, upstreamAdapter, upstreamTaskID string) (string, error) {
	escaped := url.PathEscape(strings.TrimSpace(upstreamTaskID))
	if escaped == "" {
		return "", infraerrors.BadRequest("ASYNC_MEDIA_INVALID_UPSTREAM_TASK_ID", "missing upstream_task_id")
	}
	switch mediaType {
	case AsyncMediaTypeVideo:
		if upstreamAdapter == AsyncVideoUpstreamAdapterNewtoken {
			return "/api/v3/contents/generations/tasks/" + escaped, nil
		}
		return "/v1/videos/" + escaped, nil
	case AsyncMediaTypeAudio:
		return "/v1/audio/tasks/" + escaped, nil
	case AsyncMediaTypeImage:
		if upstreamAdapter == AsyncVideoUpstreamAdapterOairegbox {
			return "/v1/images/generations/" + escaped, nil
		}
		return "/v1/images/tasks/" + escaped, nil
	default:
		return "", infraerrors.BadRequest("ASYNC_MEDIA_INVALID_MEDIA_TYPE", "unsupported media_type")
	}
}

func upstreamSubmitEndpointForTask(task *AsyncMediaTask) string {
	if task == nil {
		return "/v1/videos"
	}
	adapter := resolveTaskUpstreamAdapter(task, nil)
	if task.MediaType == AsyncMediaTypeVideo && adapter == AsyncVideoUpstreamAdapterNewtoken {
		return "/api/v3/contents/generations/tasks"
	}
	if task.MediaType == AsyncMediaTypeImage && adapter == AsyncVideoUpstreamAdapterOairegbox {
		return "/v1/images/generations"
	}
	return upstreamSubmitEndpointForMediaType(task.MediaType)
}

func upstreamSubmitEndpointForMediaType(mediaType string) string {
	switch mediaType {
	case AsyncMediaTypeVideo:
		return "/v1/videos"
	case AsyncMediaTypeAudio:
		return "/v1/audio/generations"
	case AsyncMediaTypeImage:
		return "/v1/images/tasks"
	default:
		return "/v1/videos"
	}
}

func parseUpstreamPollResponse(mediaType string, body []byte) parsedUpstreamPollResult {
	res := parsedUpstreamPollResult{
		RawResponse: unmarshalJSONMap(body),
	}
	root := gjson.ParseBytes(body)

	switch mediaType {
	case AsyncMediaTypeVideo:
		rawStatus := firstNonEmptyGJSON(root, "status", "data.status")
		res.Status = normalizeUpstreamStatus(rawStatus)
		res.Progress = clampProgress(int(firstIntGJSON(root, "progress", "data.progress")), res.Status)
		res.OutputDurationSec = firstPositiveFloatGJSON(root,
			"usage.output_video_duration",
			"data.usage.output_video_duration",
			"usage.duration",
			"data.usage.duration",
			"duration",
			"seconds",
			"usage.seconds",
			"data.duration",
			"data.seconds",
		)
		res.InputVideoSec = firstPositiveFloatGJSON(root,
			"usage.input_video_duration",
			"data.usage.input_video_duration",
			"input_video_duration",
		)
		res.TotalTokens = firstPositiveInt64GJSON(root,
			"usage.total_tokens",
			"data.usage.total_tokens",
			"total_tokens",
		)
		res.CompletionTokens = firstPositiveInt64GJSON(root,
			"usage.completion_tokens",
			"data.usage.completion_tokens",
			"completion_tokens",
		)
		videoURL := firstNonEmptyGJSON(root,
			"video_url",
			"url",
			"result_url",
			"data.result_url",
			"data.video_url",
			"data.url",
			"data.0.video_url",
			"data.0.url",
			"content.video_url",
			"content.url",
			"metadata.url",
			"share_url",
			"data.share_url",
			"data.0.share_url",
		)
		jmURL := firstNonEmptyGJSON(root, "jm_video_url", "metadata.jm_video_url", "data.jm_video_url")
		lastFrameURL := firstNonEmptyGJSON(root, "content.last_frame_url", "last_frame_url", "data.content.last_frame_url")
		resolution := firstNonEmptyGJSON(root, "resolution", "data.resolution")
		res.Resolution = resolution
		seenURLs := make(map[string]struct{}, 4)
		if videoURL != "" {
			seenURLs[videoURL] = struct{}{}
			res.Artifacts = append(res.Artifacts, AsyncMediaArtifact{
				URL:      videoURL,
				Kind:     AsyncMediaTypeVideo,
				Size:     resolution,
				Duration: res.OutputDurationSec,
			})
		}
		if jmURL != "" && jmURL != videoURL {
			seenURLs[jmURL] = struct{}{}
			res.Artifacts = append(res.Artifacts, AsyncMediaArtifact{
				URL:      jmURL,
				Kind:     "jm_video",
				Label:    "jm_video_url",
				Size:     resolution,
				Duration: res.OutputDurationSec,
			})
		}
		if lastFrameURL != "" {
			if _, dup := seenURLs[lastFrameURL]; !dup {
				seenURLs[lastFrameURL] = struct{}{}
				res.Artifacts = append(res.Artifacts, AsyncMediaArtifact{
					URL:   lastFrameURL,
					Kind:  AsyncMediaTypeImage,
					Label: "last_frame",
					Size:  resolution,
				})
			}
		}
		for _, art := range extractVideoArtifacts(root, resolution, res.OutputDurationSec) {
			if _, dup := seenURLs[art.URL]; dup {
				continue
			}
			seenURLs[art.URL] = struct{}{}
			res.Artifacts = append(res.Artifacts, art)
		}
		res.ErrorCode, res.ErrorMessage = extractPollError(root)
		if res.Status == AsyncTaskStatusFailed && res.ErrorCode == "" && res.ErrorMessage == "" {
			if code, msg := fallbackTerminalStatusError(rawStatus); code != "" {
				res.ErrorCode = code
				res.ErrorMessage = msg
			}
		}

	case AsyncMediaTypeAudio:
		dataNode := root.Get("data")
		if !dataNode.Exists() || !dataNode.IsObject() {
			dataNode = root
		}
		rawStatus := firstNonEmptyGJSON(dataNode, "status")
		res.Status = normalizeUpstreamStatus(rawStatus)
		res.Progress = clampProgress(int(firstIntGJSON(dataNode, "progress")), res.Status)
		res.OutputDurationSec = firstPositiveFloatGJSON(dataNode,
			"usage.output_audio_duration",
			"usage.seconds",
			"duration",
		)
		audios := dataNode.Get("result.audios")
		if !audios.IsArray() {
			audios = dataNode.Get("audios")
		}
		var sumDur float64
		if audios.IsArray() {
			audios.ForEach(func(_, item gjson.Result) bool {
				u := strings.TrimSpace(item.Get("url").String())
				if u == "" {
					return true
				}
				dur := item.Get("duration").Float()
				if dur > 0 {
					sumDur += dur
				}
				res.Artifacts = append(res.Artifacts, AsyncMediaArtifact{
					URL:      u,
					Kind:     AsyncMediaTypeAudio,
					Duration: dur,
				})
				return true
			})
		}
		if res.OutputDurationSec <= 0 && sumDur > 0 {
			res.OutputDurationSec = sumDur
		}
		res.ErrorCode, res.ErrorMessage = extractPollError(dataNode)
		if res.Status == AsyncTaskStatusFailed && res.ErrorCode == "" && res.ErrorMessage == "" {
			if code, msg := fallbackTerminalStatusError(rawStatus); code != "" {
				res.ErrorCode = code
				res.ErrorMessage = msg
			}
		}

	case AsyncMediaTypeImage:
		rawStatus := firstNonEmptyGJSON(root, "status", "data.status")
		res.Status = normalizeUpstreamStatus(rawStatus)
		res.Artifacts = extractImageArtifacts(root)
		res.ErrorCode, res.ErrorMessage = extractPollError(root)
		if res.Status == "" && len(res.Artifacts) > 0 && res.ErrorCode == "" && res.ErrorMessage == "" {
			res.Status = AsyncTaskStatusCompleted
		}
		res.Progress = clampProgress(int(firstIntGJSON(root, "progress", "data.progress")), res.Status)
		if res.Status == AsyncTaskStatusFailed && res.ErrorCode == "" && res.ErrorMessage == "" {
			if code, msg := fallbackTerminalStatusError(rawStatus); code != "" {
				res.ErrorCode = code
				res.ErrorMessage = msg
			}
		}
	}

	return res
}

func extractVideoArtifacts(root gjson.Result, fallbackResolution string, fallbackDuration float64) []AsyncMediaArtifact {
	candidates := []string{"artifacts", "data.artifacts"}
	for _, field := range candidates {
		arr := root.Get(field)
		if !arr.IsArray() {
			continue
		}
		var arts []AsyncMediaArtifact
		arr.ForEach(func(_, item gjson.Result) bool {
			var u string
			switch {
			case item.Type == gjson.String:
				u = strings.TrimSpace(item.String())
			case item.IsObject():
				u = firstNonEmptyGJSON(item, "url", "video_url")
			}
			if u == "" {
				return true
			}
			kind := AsyncMediaTypeVideo
			label := ""
			size := fallbackResolution
			dur := fallbackDuration
			if item.IsObject() {
				if k := strings.TrimSpace(item.Get("kind").String()); k != "" {
					kind = k
				}
				label = strings.TrimSpace(item.Get("label").String())
				if sz := strings.TrimSpace(item.Get("size").String()); sz != "" {
					size = sz
				} else if sz := strings.TrimSpace(item.Get("resolution").String()); sz != "" {
					size = sz
				}
				if d := item.Get("duration").Float(); d > 0 && !math.IsNaN(d) && !math.IsInf(d, 0) {
					dur = d
				}
			}
			arts = append(arts, AsyncMediaArtifact{
				URL:      u,
				Kind:     kind,
				Label:    label,
				Size:     size,
				Duration: dur,
			})
			return true
		})
		if len(arts) > 0 {
			return arts
		}
	}
	return nil
}

func extractImageArtifacts(root gjson.Result) []AsyncMediaArtifact {
	candidates := []string{"images", "data", "result.images", "data.images", "data.data"}
	for _, field := range candidates {
		arr := root.Get(field)
		if !arr.IsArray() {
			continue
		}
		var arts []AsyncMediaArtifact
		arr.ForEach(func(_, item gjson.Result) bool {
			u := firstNonEmptyGJSON(item, "url", "image_url")
			if u == "" && item.Type == gjson.String {
				u = strings.TrimSpace(item.String())
			}
			if u == "" {
				return true
			}
			art := AsyncMediaArtifact{
				URL:  u,
				Kind: AsyncMediaTypeImage,
				Size: strings.TrimSpace(item.Get("size").String()),
			}
			if layerNode := item.Get("layer"); layerNode.Exists() && layerNode.IsObject() {
				var layerMap map[string]any
				if err := json.Unmarshal([]byte(layerNode.Raw), &layerMap); err == nil && len(layerMap) > 0 {
					art.Kind = "layer"
					art.Layer = layerMap
					if lbl := firstNonEmptyGJSON(layerNode, "label", "name"); lbl != "" {
						art.Label = lbl
					}
				}
			}
			if art.Label == "" {
				if lbl := strings.TrimSpace(item.Get("label").String()); lbl != "" {
					art.Label = lbl
				}
			}
			arts = append(arts, art)
			return true
		})
		if len(arts) > 0 {
			return arts
		}
	}

	for _, field := range []string{"urls", "data.urls", "result.urls"} {
		if urls := root.Get(field); urls.IsArray() {
			var arts []AsyncMediaArtifact
			urls.ForEach(func(_, item gjson.Result) bool {
				u := strings.TrimSpace(item.String())
				if u == "" {
					return true
				}
				arts = append(arts, AsyncMediaArtifact{
					URL:  u,
					Kind: AsyncMediaTypeImage,
				})
				return true
			})
			if len(arts) > 0 {
				return arts
			}
		}
	}

	if singleURL := firstNonEmptyGJSON(root, "url", "image_url", "result_url", "data.url", "data.image_url", "data.result_url"); singleURL != "" {
		return []AsyncMediaArtifact{
			{
				URL:  singleURL,
				Kind: AsyncMediaTypeImage,
				Size: firstNonEmptyGJSON(root, "size", "data.size"),
			},
		}
	}
	return nil
}

func normalizeUpstreamStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "queued", "pending", "submitted", "waiting", "created":
		return AsyncTaskStatusQueued
	case "in_progress", "processing", "running", "generating":
		return AsyncTaskStatusInProgress
	case "completed", "succeeded", "success", "done", "finished":
		return AsyncTaskStatusCompleted
	case "failed", "error", "cancelled", "canceled", "expired", "timeout":
		return AsyncTaskStatusFailed
	default:
		return ""
	}
}

func isTerminalAsyncTaskStatus(status string) bool {
	return status == AsyncTaskStatusCompleted || status == AsyncTaskStatusFailed
}

func needsTaskSync(task *AsyncMediaTask) bool {
	if task == nil {
		return false
	}
	if !isTerminalAsyncTaskStatus(task.Status) {
		return true
	}
	// 已进入终态但账务未结算/未释放，需补做幂等结算/退款。
	if task.BillingStatus == AsyncTaskBillingStatusHeld || task.BillingStatus == AsyncTaskBillingStatusNone {
		return true
	}
	// 已完成且有上游产物但尚未生成交付产物（例如此前 OSS 转存短暂失败）。
	if task.Status == AsyncTaskStatusCompleted && len(task.UpstreamArtifactURLs) > 0 && len(task.ArtifactURLs) == 0 {
		return true
	}
	return false
}

func clampProgress(progress int, status string) int {
	if status == AsyncTaskStatusCompleted {
		return 100
	}
	if progress < 0 {
		return 0
	}
	if progress > 100 {
		return 100
	}
	return progress
}

func fallbackTerminalStatusError(rawStatus string) (string, string) {
	switch strings.ToLower(strings.TrimSpace(rawStatus)) {
	case "timeout":
		return "upstream_timeout", "upstream task timed out"
	case "expired":
		return "upstream_expired", "upstream task expired"
	case "cancelled", "canceled":
		return "upstream_cancelled", "upstream task was cancelled"
	default:
		return "", ""
	}
}

func extractPollError(node gjson.Result) (code, message string) {
	errNode := node.Get("error")
	if !errNode.Exists() || errNode.Type == gjson.Null {
		errNode = node.Get("data.error")
	}
	if !errNode.Exists() || errNode.Type == gjson.Null {
		return "", ""
	}
	if errNode.Type == gjson.String {
		return "upstream_error", strings.TrimSpace(errNode.String())
	}
	code = firstNonEmptyGJSON(errNode, "code", "type")
	message = firstNonEmptyGJSON(errNode, "message", "msg", "detail")
	if code == "" && message != "" {
		code = "upstream_error"
	}
	return code, message
}

func extractUpstreamErrorFields(body []byte, statusCode int) (code, message string) {
	root := gjson.ParseBytes(body)
	code = firstNonEmptyGJSON(root, "error.code", "error.type", "code")
	message = firstNonEmptyGJSON(root, "error.message", "message", "msg", "detail")
	if errStr := root.Get("error"); message == "" && errStr.Type == gjson.String {
		message = strings.TrimSpace(errStr.String())
	}
	if message == "" {
		trimmed := strings.TrimSpace(string(body))
		if len(trimmed) > 300 {
			trimmed = trimmed[:300] + "..."
		}
		if trimmed != "" {
			message = trimmed
		} else {
			message = fmt.Sprintf("upstream returned HTTP %d", statusCode)
		}
	}
	if code == "" {
		code = fmt.Sprintf("upstream_http_%d", statusCode)
	}
	return code, message
}

func estimateAudioHoldSeconds(prompt string) int {
	runeCount := utf8.RuneCountInString(strings.TrimSpace(prompt))
	if runeCount <= 0 {
		return minAudioHoldEstimateSeconds
	}
	est := int(math.Ceil(float64(runeCount) / float64(audioEstimateRunesPerSecond)))
	if est < minAudioHoldEstimateSeconds {
		return minAudioHoldEstimateSeconds
	}
	return est
}

func generateAsyncMediaTaskID() string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("task_%d", time.Now().UnixNano())
	}
	return "task_" + hex.EncodeToString(raw[:])
}

func truncateRunes(s string, maxRunes int) string {
	trimmed := strings.TrimSpace(s)
	if maxRunes <= 0 || utf8.RuneCountInString(trimmed) <= maxRunes {
		return trimmed
	}
	runes := []rune(trimmed)
	return string(runes[:maxRunes])
}

func unmarshalJSONMap(body []byte) map[string]any {
	if len(body) == 0 {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil
	}
	return out
}

func firstIntGJSON(root gjson.Result, paths ...string) int64 {
	for _, p := range paths {
		r := root.Get(p)
		if r.Exists() && r.Type != gjson.Null {
			return r.Int()
		}
	}
	return 0
}

func firstPositiveFloatGJSON(root gjson.Result, paths ...string) float64 {
	for _, p := range paths {
		r := root.Get(p)
		if r.Exists() && r.Type != gjson.Null {
			if v := r.Float(); v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
				return v
			}
		}
	}
	return 0
}

func firstPositiveInt64GJSON(root gjson.Result, paths ...string) int64 {
	for _, p := range paths {
		r := root.Get(p)
		if r.Exists() && r.Type != gjson.Null {
			if v := r.Int(); v > 0 {
				return v
			}
		}
	}
	return 0
}

func isPerTokenVideoTask(task *AsyncMediaTask) bool {
	if task == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(task.BillingRule), VideoBillingModePerToken) {
		return true
	}
	return strings.EqualFold(stringFromSummary(task.RequestSummary, "billing_mode"), VideoBillingModePerToken)
}

func cloneSummaryMap(summary map[string]any) map[string]any {
	out := make(map[string]any, len(summary)+2)
	for k, v := range summary {
		out[k] = v
	}
	return out
}

func int64FromAny(v any) int64 {
	if v == nil {
		return 0
	}
	switch n := v.(type) {
	case int:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	case uint:
		return int64(n)
	case uint32:
		return int64(n)
	case uint64:
		if n > math.MaxInt64 {
			return 0
		}
		return int64(n)
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0
		}
		return int64(f)
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return 0
		}
		return int64(n)
	case json.Number:
		if iv, err := n.Int64(); err == nil {
			return iv
		}
		if fv, err := n.Float64(); err == nil && !math.IsNaN(fv) && !math.IsInf(fv, 0) {
			return int64(fv)
		}
		return 0
	case string:
		iv, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		if err == nil {
			return iv
		}
		return 0
	default:
		return 0
	}
}

func int64FromSummary(summary map[string]any, key string) int64 {
	if summary == nil {
		return 0
	}
	return int64FromAny(summary[key])
}

func nestedInt64FromMap(m map[string]any, keys ...string) int64 {
	cur := any(m)
	for _, key := range keys {
		asMap, ok := cur.(map[string]any)
		if !ok || asMap == nil {
			return 0
		}
		cur = asMap[key]
	}
	return int64FromAny(cur)
}

// ExtractAsyncTaskTokenUsage extracts total_tokens and completion_tokens from task.RequestSummary
// with fallback to task.UpstreamResponse["usage"] / task.UpstreamResponse["data"]["usage"].
func ExtractAsyncTaskTokenUsage(task *AsyncMediaTask) (totalTokens, completionTokens int64) {
	if task == nil {
		return 0, 0
	}
	totalTokens = int64FromSummary(task.RequestSummary, "total_tokens")
	completionTokens = int64FromSummary(task.RequestSummary, "completion_tokens")
	if totalTokens <= 0 && task.UpstreamResponse != nil {
		if v := nestedInt64FromMap(task.UpstreamResponse, "usage", "total_tokens"); v > 0 {
			totalTokens = v
		} else if v := nestedInt64FromMap(task.UpstreamResponse, "data", "usage", "total_tokens"); v > 0 {
			totalTokens = v
		}
	}
	if completionTokens <= 0 && task.UpstreamResponse != nil {
		if v := nestedInt64FromMap(task.UpstreamResponse, "usage", "completion_tokens"); v > 0 {
			completionTokens = v
		} else if v := nestedInt64FromMap(task.UpstreamResponse, "data", "usage", "completion_tokens"); v > 0 {
			completionTokens = v
		}
	}
	if totalTokens <= 0 && completionTokens > 0 {
		totalTokens = completionTokens
	}
	return totalTokens, completionTokens
}

// ExtractAsyncTaskTotalTokens returns the effective total_tokens count for an async media task.
func ExtractAsyncTaskTotalTokens(task *AsyncMediaTask) int64 {
	total, _ := ExtractAsyncTaskTokenUsage(task)
	return total
}

func stringFromSummary(summary map[string]any, key string) string {
	if summary == nil {
		return ""
	}
	v, ok := summary[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func boolFromSummary(summary map[string]any, key string) bool {
	if summary == nil {
		return false
	}
	v, ok := summary[key]
	if !ok || v == nil {
		return false
	}
	switch b := v.(type) {
	case bool:
		return b
	case string:
		return strings.EqualFold(strings.TrimSpace(b), "true")
	default:
		return false
	}
}

func cloneArtifacts(in []AsyncMediaArtifact) []AsyncMediaArtifact {
	if len(in) == 0 {
		return []AsyncMediaArtifact{}
	}
	out := make([]AsyncMediaArtifact, len(in))
	for i := range in {
		out[i] = cloneArtifact(in[i])
	}
	return out
}

func cloneArtifact(in AsyncMediaArtifact) AsyncMediaArtifact {
	out := in
	if len(in.Layer) > 0 {
		layer := make(map[string]any, len(in.Layer))
		for k, v := range in.Layer {
			layer[k] = v
		}
		out.Layer = layer
	}
	return out
}

// GuessContentTypeFromArtifact 根据媒体类型或产物 URL 扩展名推导默认 Content-Type（代理流回落用）。
func GuessContentTypeFromArtifact(mediaType, rawURL string) string {
	if parsed, err := url.Parse(strings.TrimSpace(rawURL)); err == nil {
		switch strings.ToLower(path.Ext(parsed.Path)) {
		case ".mp4":
			return "video/mp4"
		case ".webm":
			return "video/webm"
		case ".mov":
			return "video/quicktime"
		case ".mp3":
			return "audio/mpeg"
		case ".wav":
			return "audio/wav"
		case ".ogg":
			return "audio/ogg"
		case ".flac":
			return "audio/flac"
		case ".png":
			return "image/png"
		case ".jpg", ".jpeg":
			return "image/jpeg"
		case ".webp":
			return "image/webp"
		}
	}
	switch mediaType {
	case AsyncMediaTypeVideo:
		return "video/mp4"
	case AsyncMediaTypeAudio:
		return "audio/mpeg"
	case AsyncMediaTypeImage:
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

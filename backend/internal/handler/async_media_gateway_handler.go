package handler

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

// AsyncMediaGatewayHandler 处理 13 款异步多模态生成模型的网关 HTTP 入口与参考素材直传预签名。
type AsyncMediaGatewayHandler struct {
	gatewayService *service.AsyncMediaGatewayService
	ossService     *service.AliyunOSSDirectService
	coreGateway    *service.GatewayService
	openAI         *OpenAIGatewayHandler
}

// NewAsyncMediaGatewayHandler 创建异步多模态网关 Handler。
func NewAsyncMediaGatewayHandler(
	gatewayService *service.AsyncMediaGatewayService,
	ossService *service.AliyunOSSDirectService,
	coreGateway *service.GatewayService,
) *AsyncMediaGatewayHandler {
	return &AsyncMediaGatewayHandler{
		gatewayService: gatewayService,
		ossService:     ossService,
		coreGateway:    coreGateway,
	}
}

// SetOpenAIGatewayHandler 注入 OpenAIGatewayHandler 以复用统一提示词安全审计门禁。
func (h *AsyncMediaGatewayHandler) SetOpenAIGatewayHandler(openAI *OpenAIGatewayHandler) {
	if h != nil {
		h.openAI = openAI
	}
}

// HasTask 判断 taskID 是否属于 async_media_tasks（供重叠路由 GET 请求分流）。
func (h *AsyncMediaGatewayHandler) HasTask(ctx context.Context, taskID string) bool {
	if h == nil || h.gatewayService == nil {
		return false
	}
	ok, err := h.gatewayService.HasTask(ctx, taskID)
	return err == nil && ok
}

// ─── 视频网关端点 ───

// CreateVideo 处理 POST /v1/videos
func (h *AsyncMediaGatewayHandler) CreateVideo(c *gin.Context) {
	task, ok := h.submitMedia(c, service.AsyncMediaTypeVideo, "")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, formatVideoSubmitResponse(task))
}

// CreateVideoGenerations 处理 POST /v1/video/generations（兼容入口）
func (h *AsyncMediaGatewayHandler) CreateVideoGenerations(c *gin.Context) {
	task, ok := h.submitMedia(c, service.AsyncMediaTypeVideo, "")
	if !ok {
		return
	}
	resp := formatVideoSubmitResponse(task)
	resp["data"] = map[string]any{
		"task_id":  task.TaskID,
		"id":       task.TaskID,
		"model":    publicAsyncModelName(task.Model),
		"status":   task.Status,
		"progress": task.Progress,
	}
	c.JSON(http.StatusOK, resp)
}

// CreateVideoArkTask 处理 POST /api/v3/contents/generations/tasks（火山官方协议入口，仅限 Seedance 官转分组）
func (h *AsyncMediaGatewayHandler) CreateVideoArkTask(c *gin.Context) {
	task, ok := h.submitMedia(c, service.AsyncMediaTypeVideo, service.AsyncVideoUpstreamAdapterNewtoken)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, map[string]any{
		"id":       task.TaskID,
		"task_id":  task.TaskID,
		"model":    publicAsyncModelName(task.Model),
		"status":   mapArkVideoStatus(task.Status),
		"progress": task.Progress,
	})
}

// GetVideo 处理 GET /v1/videos/:request_id
func (h *AsyncMediaGatewayHandler) GetVideo(c *gin.Context) {
	task, ok := h.queryGatewayTask(c, service.AsyncMediaTypeVideo)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, formatVideoQueryResponse(task))
}

// GetVideoGenerations 处理 GET /v1/video/generations/:task_id
func (h *AsyncMediaGatewayHandler) GetVideoGenerations(c *gin.Context) {
	task, ok := h.queryGatewayTask(c, service.AsyncMediaTypeVideo)
	if !ok {
		return
	}
	videoURL, jmURL := extractDeliveredVideoURLs(task)
	artifacts := formatVideoArtifacts(task)
	durationVal := resolvedVideoDisplayDuration(task)
	dataObj := map[string]any{
		"task_id":    task.TaskID,
		"id":         task.TaskID,
		"model":      publicAsyncModelName(task.Model),
		"status":     task.Status,
		"progress":   task.Progress,
		"resolution": summaryString(task.RequestSummary, "resolution"),
		"ratio":      summaryString(task.RequestSummary, "ratio"),
		"duration":   durationVal,
		"seconds":    durationVal,
		"result_url": videoURL,
		"video_url":  videoURL,
		"artifacts":  artifacts,
		"usage":      formatVideoUsage(task),
		"error":      nil,
	}
	if jmURL != "" {
		dataObj["jm_video_url"] = jmURL
	}
	if task.ErrorMessage != "" || task.ErrorCode != "" {
		dataObj["error"] = map[string]any{"code": task.ErrorCode, "message": task.ErrorMessage}
	}

	resp := formatVideoQueryResponse(task)
	resp["data"] = dataObj
	c.JSON(http.StatusOK, resp)
}

// GetVideoArkTask 处理 GET /api/v3/contents/generations/tasks/:task_id
func (h *AsyncMediaGatewayHandler) GetVideoArkTask(c *gin.Context) {
	task, ok := h.queryGatewayTask(c, service.AsyncMediaTypeVideo)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, formatVideoArkTaskResponse(task))
}

// ListVideoArkTasks 处理 GET /api/v3/contents/generations/tasks（及 /v3、/v1、根路径别名）
func (h *AsyncMediaGatewayHandler) ListVideoArkTasks(c *gin.Context) {
	if h == nil || h.gatewayService == nil {
		h.writeGatewayError(c, http.StatusServiceUnavailable, "service_unavailable", "async_media_unavailable", "async media gateway service is unavailable")
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "user context not found")
		return
	}

	pageNum := 1
	if rawPage := strings.TrimSpace(c.Query("page_num")); rawPage != "" {
		if parsed, err := strconv.Atoi(rawPage); err == nil && parsed >= 1 {
			pageNum = parsed
		}
	}
	pageSize := 10
	if rawSize := strings.TrimSpace(c.Query("page_size")); rawSize != "" {
		if parsed, err := strconv.Atoi(rawSize); err == nil && parsed >= 1 {
			if parsed > 100 {
				parsed = 100
			}
			pageSize = parsed
		}
	}
	if pageNum > math.MaxInt/pageSize {
		pageNum = math.MaxInt / pageSize
	}

	var mappedStatus string
	if rawStatus := firstNonEmptyQuery(c, "filter[Status]", "filter[status]", "filter.status", "filter.Status", "status"); rawStatus != "" {
		switch strings.ToLower(rawStatus) {
		case "queued":
			mappedStatus = service.AsyncTaskStatusQueued
		case "running", "processing", "in_progress":
			mappedStatus = service.AsyncTaskStatusInProgress
		case "succeeded", "completed":
			mappedStatus = service.AsyncTaskStatusCompleted
		case "failed":
			mappedStatus = service.AsyncTaskStatusFailed
		default:
			h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "invalid_status", "unsupported status filter; allowed values: queued, running, succeeded, failed")
			return
		}
	}

	var canonicalModel string
	if rawModel := firstNonEmptyQuery(c, "filter[Model]", "filter[model]", "filter.model", "filter.Model", "model"); rawModel != "" {
		canonicalModel = service.CanonicalizeAsyncModelName(rawModel)
	}

	result, err := h.gatewayService.ListTasksForUser(c.Request.Context(), subject.UserID, service.AsyncMediaTaskListFilter{
		Page:       pageNum,
		PageSize:   pageSize,
		MediaType:  service.AsyncMediaTypeVideo,
		Status:     mappedStatus,
		Model:      canonicalModel,
		ModelExact: canonicalModel != "",
	})
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	items := make([]map[string]any, 0, len(result.Items))
	for _, task := range result.Items {
		if task == nil {
			continue
		}
		items = append(items, formatVideoArkTaskResponse(task))
	}
	c.JSON(http.StatusOK, map[string]any{
		"items":     items,
		"total":     result.Total,
		"page_num":  pageNum,
		"page_size": pageSize,
	})
}

// DeleteVideoArkTask 处理 DELETE /api/v3/contents/generations/tasks/:task_id（及前缀别名）。
// 异步视频任务归属校验通过后清晰返回 405 Method Not Allowed（不支持取消/删除），避免误路由至 Seedance Ark。
func (h *AsyncMediaGatewayHandler) DeleteVideoArkTask(c *gin.Context) {
	if h == nil || h.gatewayService == nil {
		h.writeGatewayError(c, http.StatusServiceUnavailable, "service_unavailable", "async_media_unavailable", "async media gateway service is unavailable")
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "user context not found")
		return
	}
	taskID := extractTaskIDParam(c)
	if taskID == "" {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "missing_task_id", "task_id is required")
		return
	}
	if _, err := h.gatewayService.QueryGatewayTask(c.Request.Context(), subject.UserID, service.AsyncMediaTypeVideo, taskID, false); err != nil {
		h.handleServiceError(c, err)
		return
	}
	h.writeGatewayError(c, http.StatusMethodNotAllowed, "method_not_allowed", "task_cancel_not_supported", "async video tasks do not support cancellation or deletion")
}

// GetVideoContent 处理 GET /v1/videos/:request_id/content
func (h *AsyncMediaGatewayHandler) GetVideoContent(c *gin.Context) {
	h.serveContent(c, service.AsyncMediaTypeVideo)
}

// ─── 音频网关端点（seed-audio-1.5） ───

// CreateAudio 处理 POST /v1/audio/generations
func (h *AsyncMediaGatewayHandler) CreateAudio(c *gin.Context) {
	task, ok := h.submitMedia(c, service.AsyncMediaTypeAudio, "")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, map[string]any{
		"code": 200,
		"data": []map[string]any{
			{
				"status":  "submitted",
				"task_id": task.TaskID,
			},
		},
	})
}

// GetAudioTask 处理 GET /v1/audio/tasks/:task_id
func (h *AsyncMediaGatewayHandler) GetAudioTask(c *gin.Context) {
	task, ok := h.queryGatewayTask(c, service.AsyncMediaTypeAudio)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, formatAudioQueryResponse(task))
}

// GetAudioContent 处理 GET /v1/audio/tasks/:task_id/content
func (h *AsyncMediaGatewayHandler) GetAudioContent(c *gin.Context) {
	h.serveContent(c, service.AsyncMediaTypeAudio)
}

// ─── 图片网关端点（seedream-5.5 / muse-image-2.0） ───

// CreateImage 处理 POST /v1/images/tasks、/v1/images/generations、/v1/images/edits
func (h *AsyncMediaGatewayHandler) CreateImage(c *gin.Context) {
	task, ok := h.submitMedia(c, service.AsyncMediaTypeImage, "")
	if !ok {
		return
	}
	c.JSON(http.StatusAccepted, map[string]any{
		"id":       task.TaskID,
		"task_id":  task.TaskID,
		"object":   "image.generation.task",
		"model":    publicAsyncModelName(task.Model),
		"status":   task.Status,
		"progress": task.Progress,
	})
}

// GetImageTask 处理 GET /v1/images/tasks/:task_id、GET /v1/images/generations/:task_id
func (h *AsyncMediaGatewayHandler) GetImageTask(c *gin.Context) {
	task, ok := h.queryGatewayTask(c, service.AsyncMediaTypeImage)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, formatImageQueryResponse(task))
}

// GetImageContent 处理 GET /v1/images/:task_id/content
func (h *AsyncMediaGatewayHandler) GetImageContent(c *gin.Context) {
	h.serveContent(c, service.AsyncMediaTypeImage)
}

// ─── 统一任务查询与参考素材直传预签名 ───

// GetTask 处理 GET /v1/tasks/:task_id（按媒体类型自动匹配响应协议）
func (h *AsyncMediaGatewayHandler) GetTask(c *gin.Context) {
	task, ok := h.queryGatewayTask(c, "")
	if !ok {
		return
	}
	switch task.MediaType {
	case service.AsyncMediaTypeAudio:
		c.JSON(http.StatusOK, formatAudioQueryResponse(task))
	case service.AsyncMediaTypeImage:
		c.JSON(http.StatusOK, formatImageQueryResponse(task))
	default:
		c.JSON(http.StatusOK, formatVideoQueryResponse(task))
	}
}

// PresignUpload 处理 POST /v1/media/upload-presign 与 POST /v1/uploads/presign
// 挂载在 apiKeyAuth 之后、groupModelAllowlist 之前，严禁泄露任何 OSS 配置。
func (h *AsyncMediaGatewayHandler) PresignUpload(c *gin.Context) {
	if h == nil || h.ossService == nil {
		h.writeGatewayError(c, http.StatusServiceUnavailable, "service_unavailable", "oss_unavailable", "media upload presign service is unavailable")
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "invalid API key or user context")
		return
	}

	var req service.MediaUploadPresignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "invalid_json", "invalid request body: "+err.Error())
		return
	}

	resp, err := h.ossService.PresignMediaUpload(c.Request.Context(), subject.UserID, req)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ─── 内部共享实现 ───

func (h *AsyncMediaGatewayHandler) submitMedia(c *gin.Context, mediaType, requiredUpstreamAdapter string) (*service.AsyncMediaTask, bool) {
	if h == nil || h.gatewayService == nil {
		h.writeGatewayError(c, http.StatusServiceUnavailable, "service_unavailable", "async_media_unavailable", "async media gateway service is unavailable")
		return nil, false
	}
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || apiKey == nil {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "invalid API key")
		return nil, false
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "user context not found")
		return nil, false
	}

	body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "body_read_error", "failed to read request body")
		return nil, false
	}
	if len(body) == 0 {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "empty_body", "request body is empty")
		return nil, false
	}

	if h.openAI != nil {
		model := strings.TrimSpace(gjson.GetBytes(body, "model").String())
		reqLog := requestLogger(
			c,
			"handler.async_media_gateway.submit",
			zap.Int64("user_id", subject.UserID),
			zap.Int64("api_key_id", apiKey.ID),
			zap.String("media_type", mediaType),
			zap.String("model", model),
		)
		if decision := h.openAI.checkSecurityAudit(c, reqLog, apiKey, subject, service.ContentModerationProtocolOpenAIImages, model, body); decision != nil && !decision.AllowNextStage {
			h.openAI.openAISecurityAuditError(c, decision)
			return nil, false
		}
	}

	rateMultiplier := 1.0
	if apiKey.Group != nil && apiKey.Group.RateMultiplier > 0 {
		rateMultiplier = apiKey.Group.RateMultiplier
	}
	if apiKey.GroupID != nil && *apiKey.GroupID > 0 && h.coreGateway != nil {
		rateMultiplier = h.coreGateway.ResolveUserGroupRateMultiplier(c.Request.Context(), subject.UserID, *apiKey.GroupID, rateMultiplier)
	}

	input := service.AsyncMediaSubmitInput{
		UserID:                  subject.UserID,
		APIKeyID:                apiKey.ID,
		GroupID:                 apiKey.GroupID,
		Group:                   apiKey.Group,
		RateMultiplier:          rateMultiplier,
		IdempotencyKey:          strings.TrimSpace(c.GetHeader("Idempotency-Key")),
		RequestEndpoint:         c.Request.URL.Path,
		RequiredUpstreamAdapter: requiredUpstreamAdapter,
		RawBody:                 body,
	}

	var task *service.AsyncMediaTask
	switch mediaType {
	case service.AsyncMediaTypeVideo:
		task, err = h.gatewayService.SubmitVideo(c.Request.Context(), input)
	case service.AsyncMediaTypeAudio:
		task, err = h.gatewayService.SubmitAudio(c.Request.Context(), input)
	case service.AsyncMediaTypeImage:
		task, err = h.gatewayService.SubmitImage(c.Request.Context(), input)
	default:
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "invalid_media_type", "unsupported media type")
		return nil, false
	}
	if err != nil {
		h.handleServiceError(c, err)
		return nil, false
	}
	return task, true
}

func (h *AsyncMediaGatewayHandler) queryGatewayTask(c *gin.Context, expectedMediaType string) (*service.AsyncMediaTask, bool) {
	if h == nil || h.gatewayService == nil {
		h.writeGatewayError(c, http.StatusServiceUnavailable, "service_unavailable", "async_media_unavailable", "async media gateway service is unavailable")
		return nil, false
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "user context not found")
		return nil, false
	}
	taskID := extractTaskIDParam(c)
	if taskID == "" {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "missing_task_id", "task_id is required")
		return nil, false
	}
	task, err := h.gatewayService.QueryGatewayTask(c.Request.Context(), subject.UserID, expectedMediaType, taskID, true)
	if err != nil {
		h.handleServiceError(c, err)
		return nil, false
	}
	return task, true
}

func (h *AsyncMediaGatewayHandler) serveContent(c *gin.Context, expectedMediaType string) {
	if h == nil || h.gatewayService == nil {
		h.writeGatewayError(c, http.StatusServiceUnavailable, "service_unavailable", "async_media_unavailable", "async media gateway service is unavailable")
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		h.writeGatewayError(c, http.StatusUnauthorized, "authentication_error", "unauthorized", "user context not found")
		return
	}
	taskID := extractTaskIDParam(c)
	if taskID == "" {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "missing_task_id", "task_id is required")
		return
	}

	artifactIdx := 0
	if rawIdx := strings.TrimSpace(c.Query("index")); rawIdx != "" {
		parsedIdx, parseErr := strconv.Atoi(rawIdx)
		if parseErr != nil || parsedIdx < 0 {
			h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", "invalid_index", "index must be a non-negative integer")
			return
		}
		artifactIdx = parsedIdx
	}

	res, err := h.gatewayService.ResolveContentDelivery(
		c.Request.Context(),
		subject.UserID,
		false,
		expectedMediaType,
		taskID,
		artifactIdx,
	)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	if res.Mode != service.AsyncArtifactDeliveryModeProxy {
		c.Redirect(http.StatusFound, res.RedirectURL)
		return
	}

	upstreamResp, err := h.gatewayService.OpenProxyArtifact(c.Request.Context(), res.UpstreamURL)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}
	defer func() { _ = upstreamResp.Body.Close() }()

	contentType := strings.TrimSpace(upstreamResp.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = service.GuessContentTypeFromArtifact(res.Task.MediaType, res.UpstreamURL)
	}
	c.Header("Content-Type", contentType)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=300")
	if cl := strings.TrimSpace(upstreamResp.Header.Get("Content-Length")); cl != "" {
		c.Header("Content-Length", cl)
	}
	if cd := strings.TrimSpace(upstreamResp.Header.Get("Content-Disposition")); cd != "" {
		c.Header("Content-Disposition", cd)
	}
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, upstreamResp.Body)
}

func (h *AsyncMediaGatewayHandler) handleServiceError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, service.ErrInsufficientBalance) {
		h.writeGatewayError(c, http.StatusPaymentRequired, "insufficient_balance", "insufficient_balance", "insufficient balance to submit async media task")
		return
	}
	var valErr *service.AsyncMediaValidationError
	if errors.As(err, &valErr) {
		h.writeGatewayError(c, http.StatusBadRequest, "invalid_request_error", valErr.Code, valErr.Message)
		return
	}
	var upErr *service.AsyncMediaUpstreamError
	if errors.As(err, &upErr) {
		status := upErr.StatusCode
		if status < 400 || status >= 600 {
			status = http.StatusBadGateway
		}
		h.writeGatewayError(c, status, "upstream_error", upErr.Code, upErr.Message)
		return
	}
	statusCode, appStatus := infraerrors.ToHTTP(err)
	errType := "api_error"
	switch statusCode {
	case http.StatusBadRequest:
		errType = "invalid_request_error"
	case http.StatusUnauthorized:
		errType = "authentication_error"
	case http.StatusForbidden:
		errType = "permission_error"
	case http.StatusNotFound:
		errType = "not_found_error"
	case http.StatusConflict:
		errType = "conflict_error"
	case http.StatusServiceUnavailable:
		errType = "service_unavailable"
	}
	h.writeGatewayError(c, statusCode, errType, appStatus.Reason, appStatus.Message)
}

func (h *AsyncMediaGatewayHandler) writeGatewayError(c *gin.Context, statusCode int, errType, code, message string) {
	if code == "" {
		code = errType
	}
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"type":    errType,
			"code":    code,
			"message": message,
		},
	})
}

func extractTaskIDParam(c *gin.Context) string {
	for _, key := range []string{"task_id", "request_id", "id"} {
		if v := strings.TrimSpace(c.Param(key)); v != "" {
			return v
		}
	}
	return ""
}

func firstNonEmptyQuery(c *gin.Context, keys ...string) string {
	for _, key := range keys {
		if v := strings.TrimSpace(c.Query(key)); v != "" {
			return v
		}
	}
	return ""
}

// ─── 响应格式化辅助 ───

func publicAsyncModelName(model string) string {
	if canon := service.CanonicalizeAsyncModelName(model); canon != "" {
		return canon
	}
	return strings.TrimSpace(model)
}

func formatVideoSubmitResponse(task *service.AsyncMediaTask) map[string]any {
	return map[string]any{
		"id":         task.TaskID,
		"task_id":    task.TaskID,
		"object":     "video",
		"model":      publicAsyncModelName(task.Model),
		"status":     task.Status,
		"progress":   task.Progress,
		"created_at": task.CreatedAt.Unix(),
	}
}

func formatVideoQueryResponse(task *service.AsyncMediaTask) map[string]any {
	videoURL, jmURL := extractDeliveredVideoURLs(task)
	durationVal := resolvedVideoDisplayDuration(task)
	resp := map[string]any{
		"id":           task.TaskID,
		"task_id":      task.TaskID,
		"object":       "video",
		"model":        publicAsyncModelName(task.Model),
		"status":       task.Status,
		"progress":     task.Progress,
		"resolution":   summaryString(task.RequestSummary, "resolution"),
		"ratio":        summaryString(task.RequestSummary, "ratio"),
		"duration":     durationVal,
		"seconds":      durationVal,
		"artifacts":    formatVideoArtifacts(task),
		"usage":        formatVideoUsage(task),
		"error":        nil,
		"created_at":   task.CreatedAt.Unix(),
		"completed_at": nil,
	}
	if task.CompletedAt != nil {
		resp["completed_at"] = task.CompletedAt.Unix()
	}
	if videoURL != "" {
		resp["video_url"] = videoURL
		meta := map[string]any{"url": videoURL}
		if jmURL != "" {
			resp["jm_video_url"] = jmURL
			meta["jm_video_url"] = jmURL
		}
		resp["metadata"] = meta
	}
	if task.ErrorMessage != "" || task.ErrorCode != "" {
		resp["error"] = map[string]any{
			"code":    task.ErrorCode,
			"message": task.ErrorMessage,
		}
	}
	return resp
}

func resolvedVideoDisplayDuration(task *service.AsyncMediaTask) any {
	if task == nil {
		return 0
	}
	if task.ActualDurationSeconds > 0 {
		return task.ActualDurationSeconds
	}
	if task.RequestedDurationSeconds > 0 {
		return task.RequestedDurationSeconds
	}
	return 0
}

func formatVideoArtifacts(task *service.AsyncMediaTask) []map[string]any {
	if task == nil || len(task.ArtifactURLs) == 0 {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(task.ArtifactURLs))
	for _, art := range task.ArtifactURLs {
		u := strings.TrimSpace(art.URL)
		if u == "" {
			continue
		}
		kind := strings.TrimSpace(art.Kind)
		if kind == "" {
			kind = service.AsyncMediaTypeVideo
		}
		item := map[string]any{
			"url":  u,
			"kind": kind,
		}
		if art.Label != "" {
			item["label"] = art.Label
		}
		if art.Size != "" {
			item["size"] = art.Size
		}
		if art.Duration > 0 {
			item["duration"] = art.Duration
		}
		out = append(out, item)
	}
	return out
}

func formatVideoUsage(task *service.AsyncMediaTask) map[string]any {
	videoCount := 0
	if task != nil && task.Status == service.AsyncTaskStatusCompleted {
		for _, art := range task.ArtifactURLs {
			if strings.TrimSpace(art.URL) == "" {
				continue
			}
			if art.Kind != "" && art.Kind != service.AsyncMediaTypeVideo {
				continue
			}
			videoCount++
		}
		if videoCount == 0 {
			videoCount = 1
		}
	}
	billingRule := ""
	if task != nil {
		billingRule = strings.TrimSpace(task.BillingRule)
		if billingRule == "" {
			billingRule = service.ResolveVideoInputDurationRule(nil, task.Model)
		}
	}
	var actualDur, inputDur float64
	var billingSec int
	if task != nil {
		actualDur = task.ActualDurationSeconds
		inputDur = task.InputVideoDurationSeconds
		billingSec = task.BillingSeconds
	}
	usage := map[string]any{
		"output_video_duration": actualDur,
		"billing_seconds":       billingSec,
		"seconds":               billingSec,
		"video_count":           videoCount,
		"billing_rule":          billingRule,
	}
	if inputDur > 0 {
		usage["input_video_duration"] = inputDur
	}
	if totalTokens, completionTokens := service.ExtractAsyncTaskTokenUsage(task); totalTokens > 0 {
		usage["total_tokens"] = totalTokens
		if completionTokens <= 0 {
			completionTokens = totalTokens
		}
		usage["completion_tokens"] = completionTokens
	}
	return usage
}

func extractDeliveredVideoURLs(task *service.AsyncMediaTask) (videoURL, jmURL string) {
	if task == nil {
		return "", ""
	}
	for _, art := range task.ArtifactURLs {
		switch art.Kind {
		case "jm_video":
			if jmURL == "" {
				jmURL = art.URL
			}
		case "", service.AsyncMediaTypeVideo:
			if videoURL == "" {
				videoURL = art.URL
			}
		}
	}
	return videoURL, jmURL
}

func extractDeliveredLastFrameURL(task *service.AsyncMediaTask) string {
	if task == nil {
		return ""
	}
	for _, art := range task.ArtifactURLs {
		if art.Kind == service.AsyncMediaTypeImage && art.Label == "last_frame" && strings.TrimSpace(art.URL) != "" {
			return art.URL
		}
	}
	return ""
}

func formatVideoArkTaskResponse(task *service.AsyncMediaTask) map[string]any {
	videoURL, jmURL := extractDeliveredVideoURLs(task)
	contentObj := map[string]any{}
	if videoURL != "" {
		contentObj["video_url"] = videoURL
	}
	if jmURL != "" {
		contentObj["jm_video_url"] = jmURL
	}
	if lastFrameURL := extractDeliveredLastFrameURL(task); lastFrameURL != "" {
		contentObj["last_frame_url"] = lastFrameURL
	}
	durationVal := resolvedVideoDisplayDuration(task)

	resp := map[string]any{
		"id":           task.TaskID,
		"task_id":      task.TaskID,
		"object":       "video",
		"model":        publicAsyncModelName(task.Model),
		"status":       mapArkVideoStatus(task.Status),
		"progress":     task.Progress,
		"resolution":   summaryString(task.RequestSummary, "resolution"),
		"ratio":        summaryString(task.RequestSummary, "ratio"),
		"duration":     durationVal,
		"seconds":      durationVal,
		"created_at":   task.CreatedAt.Unix(),
		"updated_at":   task.UpdatedAt.Unix(),
		"completed_at": nil,
		"content":      contentObj,
		"artifacts":    formatVideoArtifacts(task),
		"usage":        formatVideoUsage(task),
		"error":        nil,
	}
	if videoURL != "" {
		resp["video_url"] = videoURL
	}
	if jmURL != "" {
		resp["jm_video_url"] = jmURL
	}
	if task.CompletedAt != nil {
		resp["completed_at"] = task.CompletedAt.Unix()
	}
	if task.ErrorMessage != "" || task.ErrorCode != "" {
		resp["error"] = map[string]any{"code": task.ErrorCode, "message": task.ErrorMessage}
	}
	return resp
}

func mapArkVideoStatus(status string) string {
	switch status {
	case service.AsyncTaskStatusCompleted:
		return "succeeded"
	case service.AsyncTaskStatusInProgress, "processing":
		return "running"
	default:
		return status
	}
}

func formatAudioQueryResponse(task *service.AsyncMediaTask) map[string]any {
	audios := make([]map[string]any, 0, len(task.ArtifactURLs))
	for _, art := range task.ArtifactURLs {
		item := map[string]any{
			"url": art.URL,
		}
		if art.Duration > 0 {
			item["duration"] = art.Duration
		}
		audios = append(audios, item)
	}

	dataObj := map[string]any{
		"id":       task.TaskID,
		"task_id":  task.TaskID,
		"model":    publicAsyncModelName(task.Model),
		"scenario": summaryString(task.RequestSummary, "scenario"),
		"status":   mapAudioStatus(task.Status),
		"progress": task.Progress,
		"created":  task.CreatedAt.Unix(),
		"result": map[string]any{
			"audios": audios,
		},
		"usage": map[string]any{
			"output_audio_duration": task.ActualDurationSeconds,
			"billing_seconds":       task.BillingSeconds,
			"seconds":               task.BillingSeconds,
			"audio_count":           len(audios),
		},
	}
	if task.CompletedAt != nil {
		dataObj["completed_at"] = task.CompletedAt.Unix()
	}
	if task.ErrorMessage != "" || task.ErrorCode != "" {
		dataObj["error"] = map[string]any{
			"code":    task.ErrorCode,
			"message": task.ErrorMessage,
		}
	} else {
		dataObj["error"] = nil
	}

	return map[string]any{
		"code": 200,
		"data": dataObj,
	}
}

func mapAudioStatus(status string) string {
	switch status {
	case service.AsyncTaskStatusQueued:
		return "pending"
	case service.AsyncTaskStatusInProgress:
		return "processing"
	default:
		return status
	}
}

func formatImageQueryResponse(task *service.AsyncMediaTask) map[string]any {
	images := make([]map[string]any, 0, len(task.ArtifactURLs))
	urls := make([]string, 0, len(task.ArtifactURLs))
	for _, art := range task.ArtifactURLs {
		item := map[string]any{
			"url": art.URL,
		}
		if art.Size != "" {
			item["size"] = art.Size
		}
		if art.Label != "" {
			item["label"] = art.Label
		}
		if len(art.Layer) > 0 {
			item["layer"] = art.Layer
		}
		images = append(images, item)
		urls = append(urls, art.URL)
	}

	resp := map[string]any{
		"id":         task.TaskID,
		"task_id":    task.TaskID,
		"object":     "image",
		"model":      publicAsyncModelName(task.Model),
		"status":     task.Status,
		"progress":   task.Progress,
		"created_at": task.CreatedAt.Unix(),
		"data":       images,
		"images":     images,
		"urls":       urls,
	}
	if task.CompletedAt != nil {
		resp["completed_at"] = task.CompletedAt.Unix()
	}
	if task.ErrorMessage != "" || task.ErrorCode != "" {
		resp["error"] = map[string]any{
			"code":    task.ErrorCode,
			"message": task.ErrorMessage,
		}
	} else {
		resp["error"] = nil
	}
	return resp
}

func summaryString(summary map[string]any, key string) string {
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
	return ""
}

package service

import (
	"context"
	"net/http"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrAsyncMediaTaskNotFound = infraerrors.NotFound(
		"ASYNC_MEDIA_TASK_NOT_FOUND",
		"async media task not found",
	)
	ErrAsyncMediaTaskExists = infraerrors.Conflict(
		"ASYNC_MEDIA_TASK_EXISTS",
		"async media task already exists",
	)
	ErrAsyncMediaTaskBillingConflict = infraerrors.New(
		http.StatusConflict,
		"ASYNC_MEDIA_TASK_BILLING_CONFLICT",
		"async media task billing status transition conflict",
	)
)

// AsyncMediaTask 表示持久化在 async_media_tasks 表中的异步多模态生成任务记录。
type AsyncMediaTask struct {
	ID                        int64                `json:"id"`
	TaskID                    string               `json:"task_id"`
	UpstreamTaskID            string               `json:"upstream_task_id"`
	IdempotencyKey            *string              `json:"idempotency_key,omitempty"`
	MediaType                 string               `json:"media_type"`
	Platform                  string               `json:"platform"`
	Model                     string               `json:"model"`
	UpstreamModel             string               `json:"upstream_model"`
	UserID                    int64                `json:"user_id"`
	APIKeyID                  int64                `json:"api_key_id"`
	GroupID                   *int64               `json:"group_id,omitempty"`
	AccountID                 *int64               `json:"account_id,omitempty"`
	Status                    string               `json:"status"`
	Progress                  int                  `json:"progress"`
	RequestEndpoint           string               `json:"request_endpoint"`
	RequestSummary            map[string]any       `json:"request_summary,omitempty"`
	HasVideoInput             bool                 `json:"has_video_input"`
	InputVideoDurationSeconds float64              `json:"input_video_duration_seconds"`
	InputImageCount           int                  `json:"input_image_count"`
	RequestedDurationSeconds  int                  `json:"requested_duration_seconds"`
	ActualDurationSeconds     float64              `json:"actual_duration_seconds"`
	BillingSeconds            int                  `json:"billing_seconds"`
	BillingRule               string               `json:"billing_rule"`
	UnitPrice                 float64              `json:"unit_price"`
	RateMultiplier            float64              `json:"rate_multiplier"`
	HoldAmount                float64              `json:"hold_amount"`
	ActualCost                float64              `json:"actual_cost"`
	BillingStatus             string               `json:"billing_status"`
	DeliveryMode              string               `json:"delivery_mode"`
	ArtifactURLs              []AsyncMediaArtifact `json:"artifact_urls"`
	UpstreamArtifactURLs      []AsyncMediaArtifact `json:"upstream_artifact_urls,omitempty"`
	UpstreamResponse          map[string]any       `json:"upstream_response,omitempty"`
	ErrorCode                 string               `json:"error_code,omitempty"`
	ErrorMessage              string               `json:"error_message,omitempty"`
	CreatedAt                 time.Time            `json:"created_at"`
	UpdatedAt                 time.Time            `json:"updated_at"`
	CompletedAt               *time.Time           `json:"completed_at,omitempty"`
}

// AsyncMediaTaskListFilter 定义异步任务分页与多条件筛选参数。
type AsyncMediaTaskListFilter struct {
	Page       int
	PageSize   int
	MediaType  string
	Status     string
	Model      string
	ModelExact bool
	TaskID     string
	UserID     *int64
	AccountID  *int64
	GroupID    *int64
	APIKeyID   *int64
	StartTime  *time.Time
	EndTime    *time.Time
}

// AsyncMediaTaskListResult 表示异步任务分页查询结果。
type AsyncMediaTaskListResult struct {
	Items    []*AsyncMediaTask `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Pages    int               `json:"pages"`
}

// AsyncMediaTaskUpdateStatusInput 定义任务状态、产物与上游响应的增量更新字段。
type AsyncMediaTaskUpdateStatusInput struct {
	UpstreamTaskID            *string
	Status                    string
	Progress                  *int
	RequestSummary            map[string]any
	InputVideoDurationSeconds *float64
	ActualDurationSeconds     *float64
	BillingSeconds            *int
	BillingRule               *string
	UnitPrice                 *float64
	DeliveryMode              *string
	ArtifactURLs              *[]AsyncMediaArtifact
	UpstreamArtifactURLs      *[]AsyncMediaArtifact
	UpstreamResponse          map[string]any
	ErrorCode                 *string
	ErrorMessage              *string
	CompletedAt               *time.Time
}

// AsyncMediaTaskBillingSettlementInput 定义任务账务结算/退款状态更新参数。
type AsyncMediaTaskBillingSettlementInput struct {
	BillingStatus             string
	HoldAmount                *float64
	ActualCost                *float64
	BillingSeconds            *int
	BillingRule               *string
	UnitPrice                 *float64
	InputVideoDurationSeconds *float64
	ActualDurationSeconds     *float64
	ExpectedBillingStatuses   []string
}

// AsyncMediaTaskRepository 定义异步多模态任务持久化仓储接口。
type AsyncMediaTaskRepository interface {
	Create(ctx context.Context, task *AsyncMediaTask) (*AsyncMediaTask, error)
	GetByTaskID(ctx context.Context, taskID string) (*AsyncMediaTask, error)
	GetByIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (*AsyncMediaTask, error)
	UpdateStatusAndResult(ctx context.Context, taskID string, input *AsyncMediaTaskUpdateStatusInput) (*AsyncMediaTask, error)
	UpdateBillingSettled(ctx context.Context, taskID string, input *AsyncMediaTaskBillingSettlementInput) (*AsyncMediaTask, error)
	ListAdmin(ctx context.Context, filter AsyncMediaTaskListFilter) (*AsyncMediaTaskListResult, error)
	ListByUser(ctx context.Context, userID int64, filter AsyncMediaTaskListFilter) (*AsyncMediaTaskListResult, error)
	ListPendingForPoll(ctx context.Context, limit int) ([]*AsyncMediaTask, error)
}

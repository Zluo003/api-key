package repository

import (
	"context"
	"math"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/asyncmediatask"
	"github.com/Wei-Shaw/sub2api/ent/predicate"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	defaultAsyncMediaTaskPageSize  = 20
	maxAsyncMediaTaskPageSize      = 100
	defaultAsyncMediaTaskPollLimit = 50
	maxAsyncMediaTaskPollLimit     = 500
)

type asyncMediaTaskRepository struct {
	client *dbent.Client
}

// NewAsyncMediaTaskRepository 创建基于 Ent 的异步多模态任务仓储。
func NewAsyncMediaTaskRepository(client *dbent.Client) service.AsyncMediaTaskRepository {
	return &asyncMediaTaskRepository{client: client}
}

func (r *asyncMediaTaskRepository) Create(ctx context.Context, task *service.AsyncMediaTask) (*service.AsyncMediaTask, error) {
	if task == nil {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	client := clientFromContext(ctx, r.client)

	status := strings.TrimSpace(task.Status)
	if status == "" {
		status = service.AsyncTaskStatusQueued
	}
	billingStatus := strings.TrimSpace(task.BillingStatus)
	if billingStatus == "" {
		billingStatus = service.AsyncTaskBillingStatusNone
	}
	deliveryMode := strings.TrimSpace(task.DeliveryMode)
	if deliveryMode == "" {
		deliveryMode = service.AsyncArtifactDeliveryModePassthrough
	}
	rateMultiplier := task.RateMultiplier
	if rateMultiplier <= 0 {
		rateMultiplier = 1.0
	}
	reqSummary := task.RequestSummary
	if reqSummary == nil {
		reqSummary = map[string]any{}
	}
	artifacts := cloneAsyncMediaArtifacts(task.ArtifactURLs)
	upstreamArtifacts := cloneAsyncMediaArtifacts(task.UpstreamArtifactURLs)

	builder := client.AsyncMediaTask.Create().
		SetTaskID(strings.TrimSpace(task.TaskID)).
		SetUpstreamTaskID(strings.TrimSpace(task.UpstreamTaskID)).
		SetMediaType(strings.TrimSpace(task.MediaType)).
		SetPlatform(strings.TrimSpace(task.Platform)).
		SetModel(strings.TrimSpace(task.Model)).
		SetUpstreamModel(strings.TrimSpace(task.UpstreamModel)).
		SetUserID(task.UserID).
		SetAPIKeyID(task.APIKeyID).
		SetStatus(status).
		SetProgress(task.Progress).
		SetRequestEndpoint(strings.TrimSpace(task.RequestEndpoint)).
		SetRequestSummary(reqSummary).
		SetHasVideoInput(task.HasVideoInput).
		SetInputVideoDurationSeconds(task.InputVideoDurationSeconds).
		SetInputImageCount(task.InputImageCount).
		SetRequestedDurationSeconds(task.RequestedDurationSeconds).
		SetActualDurationSeconds(task.ActualDurationSeconds).
		SetBillingSeconds(task.BillingSeconds).
		SetBillingRule(strings.TrimSpace(task.BillingRule)).
		SetUnitPrice(service.QuantizeUsageBillingAmount(task.UnitPrice)).
		SetRateMultiplier(rateMultiplier).
		SetHoldAmount(service.QuantizeUsageBillingAmount(task.HoldAmount)).
		SetActualCost(service.QuantizeUsageBillingAmount(task.ActualCost)).
		SetBillingStatus(billingStatus).
		SetDeliveryMode(deliveryMode).
		SetArtifactUrls(artifacts).
		SetUpstreamArtifactUrls(upstreamArtifacts).
		SetErrorCode(strings.TrimSpace(task.ErrorCode)).
		SetErrorMessage(task.ErrorMessage)

	if task.IdempotencyKey != nil {
		if trimmed := strings.TrimSpace(*task.IdempotencyKey); trimmed != "" {
			builder.SetIdempotencyKey(trimmed)
		}
	}
	if task.GroupID != nil {
		builder.SetGroupID(*task.GroupID)
	}
	if task.AccountID != nil {
		builder.SetAccountID(*task.AccountID)
	}
	if task.UpstreamResponse != nil {
		builder.SetUpstreamResponse(task.UpstreamResponse)
	}
	if task.CompletedAt != nil {
		builder.SetCompletedAt(*task.CompletedAt)
	}

	created, err := builder.Save(ctx)
	if err != nil {
		return nil, translatePersistenceError(err, nil, service.ErrAsyncMediaTaskExists)
	}
	return asyncMediaTaskEntityToService(created), nil
}

func (r *asyncMediaTaskRepository) GetByTaskID(ctx context.Context, taskID string) (*service.AsyncMediaTask, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	client := clientFromContext(ctx, r.client)
	m, err := client.AsyncMediaTask.Query().
		Where(asyncmediatask.TaskIDEQ(taskID)).
		Only(ctx)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrAsyncMediaTaskNotFound, nil)
	}
	return asyncMediaTaskEntityToService(m), nil
}

func (r *asyncMediaTaskRepository) GetByIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (*service.AsyncMediaTask, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if userID <= 0 || idempotencyKey == "" {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	client := clientFromContext(ctx, r.client)
	m, err := client.AsyncMediaTask.Query().
		Where(
			asyncmediatask.UserIDEQ(userID),
			asyncmediatask.IdempotencyKeyEQ(idempotencyKey),
		).
		Order(dbent.Desc(asyncmediatask.FieldID)).
		First(ctx)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrAsyncMediaTaskNotFound, nil)
	}
	return asyncMediaTaskEntityToService(m), nil
}

func (r *asyncMediaTaskRepository) UpdateStatusAndResult(ctx context.Context, taskID string, input *service.AsyncMediaTaskUpdateStatusInput) (*service.AsyncMediaTask, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	if input == nil {
		return r.GetByTaskID(ctx, taskID)
	}
	client := clientFromContext(ctx, r.client)
	upd := client.AsyncMediaTask.Update().Where(asyncmediatask.TaskIDEQ(taskID))

	if input.UpstreamTaskID != nil {
		upd.SetUpstreamTaskID(strings.TrimSpace(*input.UpstreamTaskID))
	}
	if s := strings.TrimSpace(input.Status); s != "" {
		upd.SetStatus(s)
	}
	if input.Progress != nil {
		upd.SetProgress(*input.Progress)
	}
	if input.RequestSummary != nil {
		upd.SetRequestSummary(input.RequestSummary)
	}
	if input.InputVideoDurationSeconds != nil {
		upd.SetInputVideoDurationSeconds(*input.InputVideoDurationSeconds)
	}
	if input.ActualDurationSeconds != nil {
		upd.SetActualDurationSeconds(*input.ActualDurationSeconds)
	}
	if input.BillingSeconds != nil {
		upd.SetBillingSeconds(*input.BillingSeconds)
	}
	if input.BillingRule != nil {
		upd.SetBillingRule(strings.TrimSpace(*input.BillingRule))
	}
	if input.UnitPrice != nil {
		upd.SetUnitPrice(service.QuantizeUsageBillingAmount(*input.UnitPrice))
	}
	if input.DeliveryMode != nil {
		upd.SetDeliveryMode(strings.TrimSpace(*input.DeliveryMode))
	}
	if input.ArtifactURLs != nil {
		upd.SetArtifactUrls(cloneAsyncMediaArtifacts(*input.ArtifactURLs))
	}
	if input.UpstreamArtifactURLs != nil {
		upd.SetUpstreamArtifactUrls(cloneAsyncMediaArtifacts(*input.UpstreamArtifactURLs))
	}
	if input.UpstreamResponse != nil {
		upd.SetUpstreamResponse(input.UpstreamResponse)
	}
	if input.ErrorCode != nil {
		upd.SetErrorCode(strings.TrimSpace(*input.ErrorCode))
	}
	if input.ErrorMessage != nil {
		upd.SetErrorMessage(*input.ErrorMessage)
	}
	if input.CompletedAt != nil {
		upd.SetCompletedAt(*input.CompletedAt)
	}

	affected, err := upd.Save(ctx)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	return r.GetByTaskID(ctx, taskID)
}

func (r *asyncMediaTaskRepository) UpdateBillingSettled(ctx context.Context, taskID string, input *service.AsyncMediaTaskBillingSettlementInput) (*service.AsyncMediaTask, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, service.ErrAsyncMediaTaskNotFound
	}
	if input == nil {
		return r.GetByTaskID(ctx, taskID)
	}
	client := clientFromContext(ctx, r.client)
	upd := client.AsyncMediaTask.Update().Where(asyncmediatask.TaskIDEQ(taskID))
	if len(input.ExpectedBillingStatuses) > 0 {
		upd = upd.Where(asyncmediatask.BillingStatusIn(input.ExpectedBillingStatuses...))
	}
	targetStatus := strings.TrimSpace(input.BillingStatus)
	if targetStatus != "" {
		upd.SetBillingStatus(targetStatus)
	}
	if input.HoldAmount != nil {
		upd.SetHoldAmount(service.QuantizeUsageBillingAmount(*input.HoldAmount))
	}
	if input.ActualCost != nil {
		upd.SetActualCost(service.QuantizeUsageBillingAmount(*input.ActualCost))
	}
	if input.BillingSeconds != nil {
		upd.SetBillingSeconds(*input.BillingSeconds)
	}
	if input.BillingRule != nil {
		upd.SetBillingRule(strings.TrimSpace(*input.BillingRule))
	}
	if input.UnitPrice != nil {
		upd.SetUnitPrice(service.QuantizeUsageBillingAmount(*input.UnitPrice))
	}
	if input.InputVideoDurationSeconds != nil {
		upd.SetInputVideoDurationSeconds(*input.InputVideoDurationSeconds)
	}
	if input.ActualDurationSeconds != nil {
		upd.SetActualDurationSeconds(*input.ActualDurationSeconds)
	}

	affected, err := upd.Save(ctx)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		existing, getErr := r.GetByTaskID(ctx, taskID)
		if getErr != nil {
			return nil, getErr
		}
		if targetStatus != "" && existing.BillingStatus == targetStatus {
			return existing, nil
		}
		return nil, service.ErrAsyncMediaTaskBillingConflict
	}
	return r.GetByTaskID(ctx, taskID)
}

func (r *asyncMediaTaskRepository) ListAdmin(ctx context.Context, filter service.AsyncMediaTaskListFilter) (*service.AsyncMediaTaskListResult, error) {
	return r.listWithFilter(ctx, filter)
}

func (r *asyncMediaTaskRepository) ListByUser(ctx context.Context, userID int64, filter service.AsyncMediaTaskListFilter) (*service.AsyncMediaTaskListResult, error) {
	uid := userID
	filter.UserID = &uid
	return r.listWithFilter(ctx, filter)
}

func (r *asyncMediaTaskRepository) listWithFilter(ctx context.Context, filter service.AsyncMediaTaskListFilter) (*service.AsyncMediaTaskListResult, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = defaultAsyncMediaTaskPageSize
	} else if pageSize > maxAsyncMediaTaskPageSize {
		pageSize = maxAsyncMediaTaskPageSize
	}

	client := clientFromContext(ctx, r.client)
	q := client.AsyncMediaTask.Query()

	if mt := strings.TrimSpace(filter.MediaType); mt != "" {
		q = q.Where(asyncmediatask.MediaTypeEQ(mt))
	}
	if st := strings.TrimSpace(filter.Status); st != "" {
		q = q.Where(asyncmediatask.StatusEQ(st))
	}
	if model := strings.TrimSpace(filter.Model); model != "" {
		if filter.ModelExact {
			q = q.Where(asyncMediaModelExactPredicate(model))
		} else {
			q = q.Where(asyncmediatask.ModelContainsFold(model))
		}
	}
	if taskID := strings.TrimSpace(filter.TaskID); taskID != "" {
		q = q.Where(asyncmediatask.TaskIDContainsFold(taskID))
	}
	if filter.UserID != nil {
		q = q.Where(asyncmediatask.UserIDEQ(*filter.UserID))
	}
	if filter.AccountID != nil {
		q = q.Where(asyncmediatask.AccountIDEQ(*filter.AccountID))
	}
	if filter.GroupID != nil {
		q = q.Where(asyncmediatask.GroupIDEQ(*filter.GroupID))
	}
	if filter.APIKeyID != nil {
		q = q.Where(asyncmediatask.APIKeyIDEQ(*filter.APIKeyID))
	}
	if filter.StartTime != nil {
		q = q.Where(asyncmediatask.CreatedAtGTE(*filter.StartTime))
	}
	if filter.EndTime != nil {
		q = q.Where(asyncmediatask.CreatedAtLTE(*filter.EndTime))
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := q.
		Order(dbent.Desc(asyncmediatask.FieldCreatedAt), dbent.Desc(asyncmediatask.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*service.AsyncMediaTask, 0, len(rows))
	for _, row := range rows {
		items = append(items, asyncMediaTaskEntityToService(row))
	}
	pages := 0
	if total > 0 {
		pages = int(math.Ceil(float64(total) / float64(pageSize)))
	}
	return &service.AsyncMediaTaskListResult{
		Items:    items,
		Total:    int64(total),
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}, nil
}

func (r *asyncMediaTaskRepository) ListPendingForPoll(ctx context.Context, limit int) ([]*service.AsyncMediaTask, error) {
	if limit <= 0 {
		limit = defaultAsyncMediaTaskPollLimit
	} else if limit > maxAsyncMediaTaskPollLimit {
		limit = maxAsyncMediaTaskPollLimit
	}
	client := clientFromContext(ctx, r.client)
	rows, err := client.AsyncMediaTask.Query().
		Where(asyncmediatask.Or(
			asyncmediatask.StatusIn(service.AsyncTaskStatusQueued, service.AsyncTaskStatusInProgress),
			asyncmediatask.BillingStatusEQ(service.AsyncTaskBillingStatusHeld),
		)).
		Order(dbent.Asc(asyncmediatask.FieldUpdatedAt), dbent.Asc(asyncmediatask.FieldID)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*service.AsyncMediaTask, 0, len(rows))
	for _, row := range rows {
		items = append(items, asyncMediaTaskEntityToService(row))
	}
	return items, nil
}

func asyncMediaModelExactPredicate(model string) predicate.AsyncMediaTask {
	if spec, ok := service.LookupAsyncModelSpec(model); ok {
		preds := make([]predicate.AsyncMediaTask, 0, 1+len(spec.Aliases))
		seen := make(map[string]struct{}, 1+len(spec.Aliases))
		add := func(v string) {
			v = strings.TrimSpace(v)
			if v == "" {
				return
			}
			key := strings.ToLower(v)
			if _, dup := seen[key]; dup {
				return
			}
			seen[key] = struct{}{}
			preds = append(preds, asyncmediatask.ModelEqualFold(v))
		}
		add(spec.Name)
		for _, alias := range spec.Aliases {
			add(alias)
		}
		if len(preds) == 1 {
			return preds[0]
		}
		if len(preds) > 1 {
			return asyncmediatask.Or(preds...)
		}
	}
	return asyncmediatask.ModelEqualFold(model)
}

func cloneAsyncMediaArtifacts(in []domain.AsyncMediaArtifact) []domain.AsyncMediaArtifact {
	if len(in) == 0 {
		return []domain.AsyncMediaArtifact{}
	}
	out := make([]domain.AsyncMediaArtifact, len(in))
	copy(out, in)
	return out
}

func asyncMediaTaskEntityToService(m *dbent.AsyncMediaTask) *service.AsyncMediaTask {
	if m == nil {
		return nil
	}
	return &service.AsyncMediaTask{
		ID:                        m.ID,
		TaskID:                    m.TaskID,
		UpstreamTaskID:            m.UpstreamTaskID,
		IdempotencyKey:            m.IdempotencyKey,
		MediaType:                 m.MediaType,
		Platform:                  m.Platform,
		Model:                     m.Model,
		UpstreamModel:             m.UpstreamModel,
		UserID:                    m.UserID,
		APIKeyID:                  m.APIKeyID,
		GroupID:                   m.GroupID,
		AccountID:                 m.AccountID,
		Status:                    m.Status,
		Progress:                  m.Progress,
		RequestEndpoint:           m.RequestEndpoint,
		RequestSummary:            m.RequestSummary,
		HasVideoInput:             m.HasVideoInput,
		InputVideoDurationSeconds: m.InputVideoDurationSeconds,
		InputImageCount:           m.InputImageCount,
		RequestedDurationSeconds:  m.RequestedDurationSeconds,
		ActualDurationSeconds:     m.ActualDurationSeconds,
		BillingSeconds:            m.BillingSeconds,
		BillingRule:               m.BillingRule,
		UnitPrice:                 m.UnitPrice,
		RateMultiplier:            m.RateMultiplier,
		HoldAmount:                m.HoldAmount,
		ActualCost:                m.ActualCost,
		BillingStatus:             m.BillingStatus,
		DeliveryMode:              m.DeliveryMode,
		ArtifactURLs:              cloneAsyncMediaArtifacts(m.ArtifactUrls),
		UpstreamArtifactURLs:      cloneAsyncMediaArtifacts(m.UpstreamArtifactUrls),
		UpstreamResponse:          m.UpstreamResponse,
		ErrorCode:                 m.ErrorCode,
		ErrorMessage:              m.ErrorMessage,
		CreatedAt:                 m.CreatedAt,
		UpdatedAt:                 m.UpdatedAt,
		CompletedAt:               m.CompletedAt,
	}
}

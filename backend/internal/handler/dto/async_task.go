package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// AsyncMediaTaskUserDTO 是用户端可见的异步任务响应结构。
// 严禁暴露 upstream_artifacts、account_id、account_name、user_email、delivery_mode 等内部运维与交付配置信息。
type AsyncMediaTaskUserDTO struct {
	ID                        int64                        `json:"id"`
	TaskID                    string                       `json:"task_id"`
	MediaType                 string                       `json:"media_type"`
	Platform                  string                       `json:"platform"`
	Model                     string                       `json:"model"`
	Status                    string                       `json:"status"`
	Progress                  int                          `json:"progress"`
	UserID                    int64                        `json:"user_id"`
	APIKeyID                  int64                        `json:"api_key_id"`
	GroupID                   int64                        `json:"group_id"`
	GroupName                 string                       `json:"group_name,omitempty"`
	HasVideoInput             bool                         `json:"has_video_input"`
	RequestedDurationSeconds  int                          `json:"requested_duration_seconds"`
	InputVideoDurationSeconds float64                      `json:"input_video_duration_seconds"`
	ActualDurationSeconds     float64                      `json:"actual_duration_seconds"`
	BillingSeconds            int                          `json:"billing_seconds"`
	TotalTokens               int64                        `json:"total_tokens,omitempty"`
	BillingRule               string                       `json:"billing_rule"`
	UnitPrice                 float64                      `json:"unit_price"`
	RateMultiplier            float64                      `json:"rate_multiplier"`
	HoldAmount                float64                      `json:"hold_amount"`
	ActualCost                float64                      `json:"actual_cost"`
	BillingStatus             string                       `json:"billing_status"`
	Artifacts                 []service.AsyncMediaArtifact `json:"artifacts"`
	RequestSummary            map[string]any               `json:"request_summary,omitempty"`
	ErrorCode                 string                       `json:"error_code,omitempty"`
	ErrorMessage              string                       `json:"error_message,omitempty"`
	CreatedAt                 time.Time                    `json:"created_at"`
	UpdatedAt                 time.Time                    `json:"updated_at"`
	CompletedAt               *time.Time                   `json:"completed_at,omitempty"`
}

// AsyncMediaTaskAdminDTO 是管理端可见的异步任务响应结构，包含归属用户、执行账号、内部交付策略与上游原始产物链接。
type AsyncMediaTaskAdminDTO struct {
	AsyncMediaTaskUserDTO
	UserEmail         string                       `json:"user_email,omitempty"`
	AccountID         *int64                       `json:"account_id"`
	AccountName       string                       `json:"account_name,omitempty"`
	DeliveryMode      string                       `json:"delivery_mode"`
	UpstreamArtifacts []service.AsyncMediaArtifact `json:"upstream_artifacts"`
}

// AsyncMediaTaskFromServiceUser 将领域 AsyncMediaTask 转换为用户端严格脱敏 DTO。
func AsyncMediaTaskFromServiceUser(task *service.AsyncMediaTask, groupName string) *AsyncMediaTaskUserDTO {
	if task == nil {
		return nil
	}
	var groupID int64
	if task.GroupID != nil {
		groupID = *task.GroupID
	}
	artifacts := task.ArtifactURLs
	if artifacts == nil {
		artifacts = []service.AsyncMediaArtifact{}
	}
	modelName := service.CanonicalizeAsyncModelName(task.Model)
	if modelName == "" {
		modelName = task.Model
	}
	return &AsyncMediaTaskUserDTO{
		ID:                        task.ID,
		TaskID:                    task.TaskID,
		MediaType:                 task.MediaType,
		Platform:                  task.Platform,
		Model:                     modelName,
		Status:                    task.Status,
		Progress:                  task.Progress,
		UserID:                    task.UserID,
		APIKeyID:                  task.APIKeyID,
		GroupID:                   groupID,
		GroupName:                 groupName,
		HasVideoInput:             task.HasVideoInput,
		RequestedDurationSeconds:  task.RequestedDurationSeconds,
		InputVideoDurationSeconds: task.InputVideoDurationSeconds,
		ActualDurationSeconds:     task.ActualDurationSeconds,
		BillingSeconds:            task.BillingSeconds,
		TotalTokens:               service.ExtractAsyncTaskTotalTokens(task),
		BillingRule:               task.BillingRule,
		UnitPrice:                 task.UnitPrice,
		RateMultiplier:            task.RateMultiplier,
		HoldAmount:                task.HoldAmount,
		ActualCost:                task.ActualCost,
		BillingStatus:             task.BillingStatus,
		Artifacts:                 artifacts,
		RequestSummary:            sanitizeUserRequestSummary(task.RequestSummary),
		ErrorCode:                 task.ErrorCode,
		ErrorMessage:              task.ErrorMessage,
		CreatedAt:                 task.CreatedAt,
		UpdatedAt:                 task.UpdatedAt,
		CompletedAt:               task.CompletedAt,
	}
}

func sanitizeUserRequestSummary(summary map[string]any) map[string]any {
	if len(summary) == 0 {
		return summary
	}
	if _, hasAdapter := summary["upstream_adapter"]; !hasAdapter {
		return summary
	}
	cleaned := make(map[string]any, len(summary)-1)
	for k, v := range summary {
		if k == "upstream_adapter" {
			continue
		}
		cleaned[k] = v
	}
	return cleaned
}

// AsyncMediaTaskFromServiceAdmin 将领域 AsyncMediaTask 转换为管理端完整 DTO。
func AsyncMediaTaskFromServiceAdmin(
	task *service.AsyncMediaTask,
	userEmail, groupName, accountName string,
) *AsyncMediaTaskAdminDTO {
	if task == nil {
		return nil
	}
	base := AsyncMediaTaskFromServiceUser(task, groupName)
	base.RequestSummary = task.RequestSummary
	upstream := task.UpstreamArtifactURLs
	if upstream == nil {
		upstream = []service.AsyncMediaArtifact{}
	}
	return &AsyncMediaTaskAdminDTO{
		AsyncMediaTaskUserDTO: *base,
		UserEmail:             userEmail,
		AccountID:             task.AccountID,
		AccountName:           accountName,
		DeliveryMode:          task.DeliveryMode,
		UpstreamArtifacts:     upstream,
	}
}

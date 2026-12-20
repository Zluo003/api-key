package repository

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

func newAsyncMediaTaskTestRepo(t *testing.T) service.AsyncMediaTaskRepository {
	t.Helper()
	dsn := fmt.Sprintf("file:%s_%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	return NewAsyncMediaTaskRepository(client)
}

func TestAsyncMediaTaskRepository_CRUDIdempotencyAndPoll(t *testing.T) {
	repo := newAsyncMediaTaskTestRepo(t)
	ctx := context.Background()

	idem := "idem-key-001"
	groupID := int64(11)
	accountID := int64(22)

	created, err := repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:                    "vid_001",
		UpstreamTaskID:            "up_vid_001",
		IdempotencyKey:            &idem,
		MediaType:                 service.AsyncMediaTypeVideo,
		Platform:                  service.PlatformAsyncVideo,
		Model:                     "sdj-2.6",
		UpstreamModel:             "sdj-2.6",
		UserID:                    101,
		APIKeyID:                  201,
		GroupID:                   &groupID,
		AccountID:                 &accountID,
		Status:                    service.AsyncTaskStatusQueued,
		RequestEndpoint:           "/v1/videos",
		RequestSummary:            map[string]any{"prompt": "sunset", "resolution": "1080p"},
		HasVideoInput:             true,
		InputVideoDurationSeconds: 5.4,
		RequestedDurationSeconds:  10,
		BillingRule:               service.VideoInputDurationRuleOutputOnly,
		UnitPrice:                 0.156,
		RateMultiplier:            1.2,
		HoldAmount:                1.872,
		BillingStatus:             service.AsyncTaskBillingStatusHeld,
		DeliveryMode:              service.AsyncArtifactDeliveryModePassthrough,
	})
	require.NoError(t, err)
	require.NotZero(t, created.ID)
	require.Equal(t, "vid_001", created.TaskID)
	require.Equal(t, service.AsyncTaskBillingStatusHeld, created.BillingStatus)

	// 重复 task_id 报错
	_, err = repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:    "vid_001",
		MediaType: service.AsyncMediaTypeVideo,
		Platform:  service.PlatformAsyncVideo,
		Model:     "sdj-2.6",
		UserID:    101,
	})
	require.ErrorIs(t, err, service.ErrAsyncMediaTaskExists)

	// GetByTaskID & GetByIdempotencyKey
	got, err := repo.GetByTaskID(ctx, "vid_001")
	require.NoError(t, err)
	require.Equal(t, "up_vid_001", got.UpstreamTaskID)

	gotIdem, err := repo.GetByIdempotencyKey(ctx, 101, idem)
	require.NoError(t, err)
	require.Equal(t, "vid_001", gotIdem.TaskID)

	_, err = repo.GetByIdempotencyKey(ctx, 999, idem)
	require.ErrorIs(t, err, service.ErrAsyncMediaTaskNotFound)

	// UpdateStatusAndResult
	progress := 100
	actualDur := 10.0
	billingSec := 10
	completedAt := time.Now().UTC().Truncate(time.Second)
	artifacts := []service.AsyncMediaArtifact{{URL: "https://cdn.example.com/a.mp4", Kind: "video", Duration: 10}}
	upstreamArtifacts := []service.AsyncMediaArtifact{{URL: "https://upstream.example.com/a.mp4", Kind: "video", Duration: 10}}
	updated, err := repo.UpdateStatusAndResult(ctx, "vid_001", &service.AsyncMediaTaskUpdateStatusInput{
		Status:                service.AsyncTaskStatusCompleted,
		Progress:              &progress,
		ActualDurationSeconds: &actualDur,
		BillingSeconds:        &billingSec,
		ArtifactURLs:          &artifacts,
		UpstreamArtifactURLs:  &upstreamArtifacts,
		UpstreamResponse:      map[string]any{"status": "succeeded"},
		CompletedAt:           &completedAt,
	})
	require.NoError(t, err)
	require.Equal(t, service.AsyncTaskStatusCompleted, updated.Status)
	require.Equal(t, 100, updated.Progress)
	require.Len(t, updated.ArtifactURLs, 1)
	require.Equal(t, "https://cdn.example.com/a.mp4", updated.ArtifactURLs[0].URL)
	require.NotNil(t, updated.CompletedAt)

	// UpdateBillingSettled CAS 成功 + 幂等重入 + 冲突拦截
	actualCost := 1.56
	settled, err := repo.UpdateBillingSettled(ctx, "vid_001", &service.AsyncMediaTaskBillingSettlementInput{
		BillingStatus:           service.AsyncTaskBillingStatusSettled,
		ActualCost:              &actualCost,
		ExpectedBillingStatuses: []string{service.AsyncTaskBillingStatusHeld},
	})
	require.NoError(t, err)
	require.Equal(t, service.AsyncTaskBillingStatusSettled, settled.BillingStatus)
	require.InDelta(t, 1.56, settled.ActualCost, 1e-8)

	// 幂等重入（已是 settled，再次请求转为 settled 仍返回当前记录）
	settledAgain, err := repo.UpdateBillingSettled(ctx, "vid_001", &service.AsyncMediaTaskBillingSettlementInput{
		BillingStatus:           service.AsyncTaskBillingStatusSettled,
		ActualCost:              &actualCost,
		ExpectedBillingStatuses: []string{service.AsyncTaskBillingStatusHeld},
	})
	require.NoError(t, err)
	require.Equal(t, service.AsyncTaskBillingStatusSettled, settledAgain.BillingStatus)

	// 已 settled 不能 CAS 转为 refunded
	_, err = repo.UpdateBillingSettled(ctx, "vid_001", &service.AsyncMediaTaskBillingSettlementInput{
		BillingStatus:           service.AsyncTaskBillingStatusRefunded,
		ExpectedBillingStatuses: []string{service.AsyncTaskBillingStatusHeld},
	})
	require.ErrorIs(t, err, service.ErrAsyncMediaTaskBillingConflict)

	// 创建更多任务用于 ListAdmin / ListByUser / ListPendingForPoll
	_, err = repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:    "aud_002",
		MediaType: service.AsyncMediaTypeAudio,
		Platform:  service.PlatformAsyncAudio,
		Model:     "seed-audio-1.5",
		UserID:    101,
		Status:    service.AsyncTaskStatusInProgress,
	})
	require.NoError(t, err)

	otherAcc := int64(33)
	_, err = repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:    "img_003",
		MediaType: service.AsyncMediaTypeImage,
		Platform:  service.PlatformAsyncImage,
		Model:     "seedream-5.5",
		UserID:    102,
		AccountID: &otherAcc,
		Status:    service.AsyncTaskStatusQueued,
	})
	require.NoError(t, err)

	// ListByUser 只能看到自己的任务
	userList, err := repo.ListByUser(ctx, 101, service.AsyncMediaTaskListFilter{Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Equal(t, int64(2), userList.Total)
	require.Len(t, userList.Items, 2)

	// ListAdmin 多条件筛选
	adminList, err := repo.ListAdmin(ctx, service.AsyncMediaTaskListFilter{
		MediaType: service.AsyncMediaTypeImage,
		AccountID: &otherAcc,
		Model:     "seedream",
		TaskID:    "img_",
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), adminList.Total)
	require.Equal(t, "img_003", adminList.Items[0].TaskID)

	// ListPendingForPoll 返回 queued / in_progress 以及终态但 billing_status=held 的待补偿任务
	pending, err := repo.ListPendingForPoll(ctx, 10)
	require.NoError(t, err)
	require.Len(t, pending, 2)
	taskIDs := []string{pending[0].TaskID, pending[1].TaskID}
	require.ElementsMatch(t, []string{"aud_002", "img_003"}, taskIDs)
}

func TestAsyncMediaTaskRepository_InputVideoDurationAndCrashRecoveryPoll(t *testing.T) {
	repo := newAsyncMediaTaskTestRepo(t)
	ctx := context.Background()

	// 1. 终态 completed 但 billing_status=held（模拟状态已落库后进程崩溃未结算）
	_, err := repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:        "vid_crash_completed",
		MediaType:     service.AsyncMediaTypeVideo,
		Platform:      service.PlatformAsyncVideo,
		Model:         "happywan",
		UserID:        201,
		Status:        service.AsyncTaskStatusCompleted,
		BillingStatus: service.AsyncTaskBillingStatusHeld,
		HoldAmount:    1.2,
	})
	require.NoError(t, err)

	// 2. 终态 failed 但 billing_status=held（模拟失败落库后尚未退款）
	_, err = repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:        "vid_crash_failed",
		MediaType:     service.AsyncMediaTypeVideo,
		Platform:      service.PlatformAsyncVideo,
		Model:         "happywan",
		UserID:        201,
		Status:        service.AsyncTaskStatusFailed,
		BillingStatus: service.AsyncTaskBillingStatusHeld,
		HoldAmount:    0.8,
	})
	require.NoError(t, err)

	// 3. 终态 failed 且已 refunded（不应被轮询捞出）
	_, err = repo.Create(ctx, &service.AsyncMediaTask{
		TaskID:        "vid_done_refunded",
		MediaType:     service.AsyncMediaTypeVideo,
		Platform:      service.PlatformAsyncVideo,
		Model:         "happywan",
		UserID:        201,
		Status:        service.AsyncTaskStatusFailed,
		BillingStatus: service.AsyncTaskBillingStatusRefunded,
	})
	require.NoError(t, err)

	// 4. UpdateStatusAndResult 回写 InputVideoDurationSeconds 与 RequestSummary（持久化 total_tokens）
	inDur1 := 6.4
	updated, err := repo.UpdateStatusAndResult(ctx, "vid_crash_completed", &service.AsyncMediaTaskUpdateStatusInput{
		InputVideoDurationSeconds: &inDur1,
		RequestSummary: map[string]any{
			"billing_mode":      service.VideoBillingModePerToken,
			"total_tokens":      int64(93366),
			"completion_tokens": int64(93366),
		},
	})
	require.NoError(t, err)
	require.InDelta(t, 6.4, updated.InputVideoDurationSeconds, 1e-6)
	require.Equal(t, int64(93366), service.ExtractAsyncTaskTotalTokens(updated))

	reloaded, err := repo.GetByTaskID(ctx, "vid_crash_completed")
	require.NoError(t, err)
	require.Equal(t, int64(93366), service.ExtractAsyncTaskTotalTokens(reloaded))

	// ListPendingForPoll 必须捞出上述两条终态 held 任务，忽略已 refunded 任务
	pending, err := repo.ListPendingForPoll(ctx, 20)
	require.NoError(t, err)
	gotIDs := make([]string, 0, len(pending))
	for _, item := range pending {
		gotIDs = append(gotIDs, item.TaskID)
	}
	require.ElementsMatch(t, []string{"vid_crash_completed", "vid_crash_failed"}, gotIDs)

	// 5. UpdateBillingSettled 回写 InputVideoDurationSeconds 并转为 settled 后不再被捞出
	inDur2 := 7.2
	actualCost := 1.5
	settled, err := repo.UpdateBillingSettled(ctx, "vid_crash_completed", &service.AsyncMediaTaskBillingSettlementInput{
		BillingStatus:             service.AsyncTaskBillingStatusSettled,
		ActualCost:                &actualCost,
		InputVideoDurationSeconds: &inDur2,
		ExpectedBillingStatuses:   []string{service.AsyncTaskBillingStatusHeld},
	})
	require.NoError(t, err)
	require.Equal(t, service.AsyncTaskBillingStatusSettled, settled.BillingStatus)
	require.InDelta(t, 7.2, settled.InputVideoDurationSeconds, 1e-6)

	pendingAfter, err := repo.ListPendingForPoll(ctx, 20)
	require.NoError(t, err)
	require.Len(t, pendingAfter, 1)
	require.Equal(t, "vid_crash_failed", pendingAfter[0].TaskID)
}

func TestAsyncMediaTaskRepository_ExactModelFilterAndPagination(t *testing.T) {
	repo := newAsyncMediaTaskTestRepo(t)
	ctx := context.Background()

	tasks := []*service.AsyncMediaTask{
		{TaskID: "vid_26_1", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo, Model: "seedance-2.6", UserID: 301, Status: service.AsyncTaskStatusCompleted},
		{TaskID: "vid_26_legacy", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo, Model: "sdj-2.6", UserID: 301, Status: service.AsyncTaskStatusCompleted},
		{TaskID: "vid_26_flash", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo, Model: "seedance-2.6-flash", UserID: 301, Status: service.AsyncTaskStatusCompleted},
		{TaskID: "vid_26_other_user", MediaType: service.AsyncMediaTypeVideo, Platform: service.PlatformAsyncVideo, Model: "seedance-2.6", UserID: 302, Status: service.AsyncTaskStatusCompleted},
	}
	for _, task := range tasks {
		_, err := repo.Create(ctx, task)
		require.NoError(t, err)
	}

	// Exact model filter matches seedance-2.6 and its legacy alias sdj-2.6 without matching seedance-2.6-flash or other users.
	exactRes, err := repo.ListByUser(ctx, 301, service.AsyncMediaTaskListFilter{
		Page:       1,
		PageSize:   10,
		MediaType:  service.AsyncMediaTypeVideo,
		Model:      "seedance-2.6",
		ModelExact: true,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), exactRes.Total)
	exactIDs := make([]string, 0, len(exactRes.Items))
	for _, item := range exactRes.Items {
		exactIDs = append(exactIDs, item.TaskID)
	}
	require.ElementsMatch(t, []string{"vid_26_1", "vid_26_legacy"}, exactIDs)

	// Non-exact (fuzzy) filter preserves existing contains-fold behavior for admin/user search.
	fuzzyRes, err := repo.ListByUser(ctx, 301, service.AsyncMediaTaskListFilter{
		Page:      1,
		PageSize:  10,
		MediaType: service.AsyncMediaTypeVideo,
		Model:     "seedance-2.6",
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), fuzzyRes.Total)
	fuzzyIDs := make([]string, 0, len(fuzzyRes.Items))
	for _, item := range fuzzyRes.Items {
		fuzzyIDs = append(fuzzyIDs, item.TaskID)
	}
	require.ElementsMatch(t, []string{"vid_26_1", "vid_26_flash"}, fuzzyIDs)
}

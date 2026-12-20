package admin

import (
	"context"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// AsyncTaskHandler 处理管理端全量异步多模态任务查询与手动同步。
type AsyncTaskHandler struct {
	gatewayService *service.AsyncMediaGatewayService
	userRepo       service.UserRepository
	groupRepo      service.GroupRepository
	accountRepo    service.AccountRepository
}

// NewAsyncTaskHandler 创建管理端异步任务 Handler。
func NewAsyncTaskHandler(
	gatewayService *service.AsyncMediaGatewayService,
	userRepo service.UserRepository,
	groupRepo service.GroupRepository,
	accountRepo service.AccountRepository,
) *AsyncTaskHandler {
	return &AsyncTaskHandler{
		gatewayService: gatewayService,
		userRepo:       userRepo,
		groupRepo:      groupRepo,
		accountRepo:    accountRepo,
	}
}

// List 管理端分页筛选异步多模态任务，并补充用户邮箱、分组名、执行账号名与上游原始产物。
// GET /api/v1/admin/async-tasks
func (h *AsyncTaskHandler) List(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	filter := service.AsyncMediaTaskListFilter{
		Page:      page,
		PageSize:  pageSize,
		MediaType: strings.TrimSpace(c.Query("media_type")),
		Status:    strings.TrimSpace(c.Query("status")),
		Model:     strings.TrimSpace(c.Query("model")),
		TaskID:    strings.TrimSpace(c.Query("task_id")),
	}

	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		filter.UserID = &v
	}
	if raw := strings.TrimSpace(c.Query("account_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			response.BadRequest(c, "Invalid account_id")
			return
		}
		filter.AccountID = &v
	}
	if raw := strings.TrimSpace(c.Query("group_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			response.BadRequest(c, "Invalid group_id")
			return
		}
		filter.GroupID = &v
	}

	result, err := h.gatewayService.ListTasksForAdmin(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	items := h.enrichAdminDTOs(c.Request.Context(), result.Items)
	response.Paginated(c, items, result.Total, result.Page, result.PageSize)
}

// Get 管理端查询单个异步任务完整详情。
// GET /api/v1/admin/async-tasks/:task_id
func (h *AsyncTaskHandler) Get(c *gin.Context) {
	taskID := strings.TrimSpace(c.Param("task_id"))
	if taskID == "" {
		response.BadRequest(c, "task_id is required")
		return
	}

	task, err := h.gatewayService.GetTaskForAdmin(c.Request.Context(), taskID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	items := h.enrichAdminDTOs(c.Request.Context(), []*service.AsyncMediaTask{task})
	if len(items) == 0 {
		response.ErrorFrom(c, service.ErrAsyncMediaTaskNotFound)
		return
	}
	response.Success(c, items[0])
}

// Sync 管理端手动触发单个异步任务的上游状态同步与结算检查。
// POST /api/v1/admin/async-tasks/:task_id/sync
func (h *AsyncTaskHandler) Sync(c *gin.Context) {
	taskID := strings.TrimSpace(c.Param("task_id"))
	if taskID == "" {
		response.BadRequest(c, "task_id is required")
		return
	}

	task, err := h.gatewayService.SyncTask(c.Request.Context(), taskID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	items := h.enrichAdminDTOs(c.Request.Context(), []*service.AsyncMediaTask{task})
	if len(items) == 0 {
		response.ErrorFrom(c, service.ErrAsyncMediaTaskNotFound)
		return
	}
	response.Success(c, items[0])
}

func (h *AsyncTaskHandler) enrichAdminDTOs(ctx context.Context, tasks []*service.AsyncMediaTask) []*dto.AsyncMediaTaskAdminDTO {
	if len(tasks) == 0 {
		return []*dto.AsyncMediaTaskAdminDTO{}
	}

	userEmails := make(map[int64]string)
	groupNames := make(map[int64]string)
	accountNames := make(map[int64]string)

	accountIDSet := make(map[int64]struct{})
	var accountIDs []int64

	for _, t := range tasks {
		if t == nil {
			continue
		}
		if t.UserID > 0 && h.userRepo != nil {
			if _, ok := userEmails[t.UserID]; !ok {
				if u, err := h.userRepo.GetByIDIncludeDeleted(ctx, t.UserID); err == nil && u != nil {
					userEmails[t.UserID] = u.Email
				} else {
					userEmails[t.UserID] = ""
				}
			}
		}
		if t.GroupID != nil && *t.GroupID > 0 && h.groupRepo != nil {
			gid := *t.GroupID
			if _, ok := groupNames[gid]; !ok {
				if g, err := h.groupRepo.GetByIDLite(ctx, gid); err == nil && g != nil {
					groupNames[gid] = g.Name
				} else {
					groupNames[gid] = ""
				}
			}
		}
		if t.AccountID != nil && *t.AccountID > 0 {
			aid := *t.AccountID
			if _, ok := accountIDSet[aid]; !ok {
				accountIDSet[aid] = struct{}{}
				accountIDs = append(accountIDs, aid)
			}
		}
	}

	if len(accountIDs) > 0 && h.accountRepo != nil {
		if accounts, err := h.accountRepo.GetByIDs(ctx, accountIDs); err == nil {
			for _, acc := range accounts {
				if acc != nil {
					accountNames[acc.ID] = acc.Name
				}
			}
		}
	}

	out := make([]*dto.AsyncMediaTaskAdminDTO, 0, len(tasks))
	for _, t := range tasks {
		if t == nil {
			continue
		}
		var groupName, accountName string
		if t.GroupID != nil {
			groupName = groupNames[*t.GroupID]
		}
		if t.AccountID != nil {
			accountName = accountNames[*t.AccountID]
		}
		out = append(out, dto.AsyncMediaTaskFromServiceAdmin(t, userEmails[t.UserID], groupName, accountName))
	}
	return out
}

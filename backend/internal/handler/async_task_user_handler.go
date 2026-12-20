package handler

import (
	"context"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// AsyncTaskUserHandler 处理用户面板异步任务查询与手动同步。
type AsyncTaskUserHandler struct {
	gatewayService *service.AsyncMediaGatewayService
	groupRepo      service.GroupRepository
}

// NewAsyncTaskUserHandler 创建用户侧异步任务 Handler。
func NewAsyncTaskUserHandler(
	gatewayService *service.AsyncMediaGatewayService,
	groupRepo service.GroupRepository,
) *AsyncTaskUserHandler {
	return &AsyncTaskUserHandler{
		gatewayService: gatewayService,
		groupRepo:      groupRepo,
	}
}

// List 查询当前登录用户的异步多模态任务分页列表（严格脱敏）。
// GET /api/v1/async-tasks
func (h *AsyncTaskUserHandler) List(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	page, pageSize := response.ParsePagination(c)
	filter := service.AsyncMediaTaskListFilter{
		Page:      page,
		PageSize:  pageSize,
		MediaType: strings.TrimSpace(c.Query("media_type")),
		Status:    strings.TrimSpace(c.Query("status")),
		Model:     strings.TrimSpace(c.Query("model")),
		TaskID:    strings.TrimSpace(c.Query("task_id")),
	}

	result, err := h.gatewayService.ListTasksForUser(c.Request.Context(), subject.UserID, filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	groupNames := h.resolveGroupNames(c.Request.Context(), result.Items)
	items := make([]*dto.AsyncMediaTaskUserDTO, 0, len(result.Items))
	for _, task := range result.Items {
		var groupName string
		if task != nil && task.GroupID != nil {
			groupName = groupNames[*task.GroupID]
		}
		items = append(items, dto.AsyncMediaTaskFromServiceUser(task, groupName))
	}

	response.Paginated(c, items, result.Total, result.Page, result.PageSize)
}

// Get 查询当前用户单个异步任务详情（严格脱敏，严禁泄露上游地址、账号信息与内部交付策略）。
// GET /api/v1/async-tasks/:task_id
func (h *AsyncTaskUserHandler) Get(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	taskID := strings.TrimSpace(c.Param("task_id"))
	if taskID == "" {
		response.BadRequest(c, "task_id is required")
		return
	}

	task, err := h.gatewayService.GetTaskForUser(c.Request.Context(), subject.UserID, taskID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	groupNames := h.resolveGroupNames(c.Request.Context(), []*service.AsyncMediaTask{task})
	var groupName string
	if task.GroupID != nil {
		groupName = groupNames[*task.GroupID]
	}
	response.Success(c, dto.AsyncMediaTaskFromServiceUser(task, groupName))
}

// Sync 手动同步当前用户的异步任务状态（严格脱敏）。
// POST /api/v1/async-tasks/:task_id/sync
func (h *AsyncTaskUserHandler) Sync(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	taskID := strings.TrimSpace(c.Param("task_id"))
	if taskID == "" {
		response.BadRequest(c, "task_id is required")
		return
	}

	task, err := h.gatewayService.SyncTaskForUser(c.Request.Context(), subject.UserID, taskID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	groupNames := h.resolveGroupNames(c.Request.Context(), []*service.AsyncMediaTask{task})
	var groupName string
	if task.GroupID != nil {
		groupName = groupNames[*task.GroupID]
	}
	response.Success(c, dto.AsyncMediaTaskFromServiceUser(task, groupName))
}

func (h *AsyncTaskUserHandler) resolveGroupNames(ctx context.Context, tasks []*service.AsyncMediaTask) map[int64]string {
	result := make(map[int64]string)
	if h == nil || h.groupRepo == nil || len(tasks) == 0 {
		return result
	}
	seen := make(map[int64]struct{})
	for _, t := range tasks {
		if t == nil || t.GroupID == nil || *t.GroupID <= 0 {
			continue
		}
		gid := *t.GroupID
		if _, ok := seen[gid]; ok {
			continue
		}
		seen[gid] = struct{}{}
		if grp, err := h.groupRepo.GetByIDLite(ctx, gid); err == nil && grp != nil {
			result[gid] = grp.Name
		}
	}
	return result
}

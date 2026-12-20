package admin

import (
	"bytes"
	"encoding/json"
	"io"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// AsyncMediaSettingHandler 管理异步多模态全局产物交付策略与阿里云 OSS 直传/镜像配置。
type AsyncMediaSettingHandler struct {
	settingsService *service.AsyncMediaSettingsService
	ossService      *service.AliyunOSSDirectService
}

// NewAsyncMediaSettingHandler 创建管理端异步媒体与 OSS 设置 Handler。
func NewAsyncMediaSettingHandler(
	settingsService *service.AsyncMediaSettingsService,
	ossService *service.AliyunOSSDirectService,
) *AsyncMediaSettingHandler {
	return &AsyncMediaSettingHandler{
		settingsService: settingsService,
		ossService:      ossService,
	}
}

// GetSettings 获取全局异步媒体与阿里云 OSS 脱敏配置。
// GET /api/v1/admin/settings/async-media
func (h *AsyncMediaSettingHandler) GetSettings(c *gin.Context) {
	if h == nil || h.settingsService == nil {
		response.ErrorFrom(c, service.ErrAsyncMediaOSSNotEnabled)
		return
	}
	dto, err := h.settingsService.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto)
}

// UpdateSettings 更新全局异步媒体与阿里云 OSS 配置（路由层强制挂 stepUpAuth TOTP 二次验证）。
// PUT /api/v1/admin/settings/async-media
func (h *AsyncMediaSettingHandler) UpdateSettings(c *gin.Context) {
	if h == nil || h.settingsService == nil {
		response.ErrorFrom(c, service.ErrAsyncMediaOSSNotEnabled)
		return
	}
	var input service.UpdateAsyncMediaSettingsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	dto, err := h.settingsService.Update(c.Request.Context(), input)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto)
}

// TestOSS 测试当前已保存或草稿阿里云 OSS 配置连通性与 STS 签发能力。
// POST /api/v1/admin/settings/async-media/test-oss
func (h *AsyncMediaSettingHandler) TestOSS(c *gin.Context) {
	if h == nil || h.ossService == nil {
		response.ErrorFrom(c, service.ErrAsyncMediaOSSNotEnabled)
		return
	}
	var draft *service.UpdateAsyncMediaSettingsInput
	if c.Request != nil && c.Request.Body != nil {
		raw, readErr := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
		if readErr != nil {
			response.BadRequest(c, "Invalid request: "+readErr.Error())
			return
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("{}")) && !bytes.Equal(trimmed, []byte("null")) {
			var body service.UpdateAsyncMediaSettingsInput
			if err := json.Unmarshal(trimmed, &body); err != nil {
				response.BadRequest(c, "Invalid request: "+err.Error())
				return
			}
			draft = &body
		}
	}
	result := h.ossService.TestOSSConnection(c.Request.Context(), draft)
	response.Success(c, result)
}

package dataanalysis

import (
	"net/http"
	"strings"

	"data-analysis/internal/apperror"
	"data-analysis/internal/response"

	"github.com/gin-gonic/gin"
)

// Handler 负责 HTTP 请求的参数绑定、服务调用和统一响应。
type Handler struct {
	service *Service
}

// NewHandler 创建 Handler。
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetOverview 处理在管概览统计接口。
func (h *Handler) GetOverview(c *gin.Context) {
	var query OverviewQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetOverview(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetPatientStructure 处理病人信息分类统计接口。
func (h *Handler) GetPatientStructure(c *gin.Context) {
	var query PatientStructureQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetPatientStructure(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetWardWarningRank 处理今日病区预警排行接口。
func (h *Handler) GetWardWarningRank(c *gin.Context) {
	var query WardWarningRankQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetWardWarningRank(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetManagedWardList 处理在管病区人数列表接口。
func (h *Handler) GetManagedWardList(c *gin.Context) {
	var query ManagedWardListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetManagedWardList(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetGlucoseAnalysis 处理血糖分析占比接口。
func (h *Handler) GetGlucoseAnalysis(c *gin.Context) {
	var query GlucoseAnalysisQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetGlucoseAnalysis(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetWardAbnormalRank 处理病区血糖异常排行接口。
func (h *Handler) GetWardAbnormalRank(c *gin.Context) {
	var query WardAbnormalRankQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetWardAbnormalRank(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// GetAbnormalPatientPanels 处理底部异常患者面板接口。
func (h *Handler) GetAbnormalPatientPanels(c *gin.Context) {
	var query AbnormalPatientPanelsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		h.handleBindingError(c, err)
		return
	}

	result, appErr := h.service.GetAbnormalPatientPanels(c.Request.Context(), query)
	if appErr != nil {
		h.handleAppError(c, appErr)
		return
	}

	response.Success(c, result)
}

// handleBindingError 将参数校验错误映射到统一业务错误码。
func (h *Handler) handleBindingError(c *gin.Context, err error) {
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "datetime"):
		h.handleAppError(c, apperror.New(apperror.CodeDateInvalid, "日期格式错误"))
	case strings.Contains(message, "oneof"):
		h.handleAppError(c, apperror.New(apperror.CodeEnumInvalid, "枚举值非法"))
	default:
		h.handleAppError(c, apperror.New(apperror.CodeParamInvalid, "参数校验失败"))
	}
}

// handleAppError 将业务错误码映射到 HTTP 状态码并返回统一响应。
func (h *Handler) handleAppError(c *gin.Context, appErr *apperror.AppError) {
	if appErr == nil {
		response.Error(c, http.StatusInternalServerError, apperror.CodeInternal, "系统内部错误")
		return
	}

	status := http.StatusInternalServerError
	switch appErr.Code {
	case apperror.CodeParamInvalid, apperror.CodeDateInvalid, apperror.CodeEnumInvalid:
		status = http.StatusBadRequest
	case apperror.CodeHospitalAbsent:
		status = http.StatusNotFound
	case apperror.CodeInternal:
		status = http.StatusInternalServerError
	default:
		status = http.StatusBadRequest
	}

	response.Error(c, status, appErr.Code, appErr.Message)
}

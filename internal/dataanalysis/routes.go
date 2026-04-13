package dataanalysis

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册数据分析模块全部 HTTP 路由。
func RegisterRoutes(r *gin.Engine, h *Handler) {
	group := r.Group("/api/v1/data-analysis")
	{
		group.GET("/overview", h.GetOverview)
		group.GET("/patient-structure", h.GetPatientStructure)
		group.GET("/ward-warning-rank", h.GetWardWarningRank)
		group.GET("/managed-ward-list", h.GetManagedWardList)
		group.GET("/glucose-analysis", h.GetGlucoseAnalysis)
		group.GET("/ward-abnormal-rank", h.GetWardAbnormalRank)
		group.GET("/abnormal-patient-panels", h.GetAbnormalPatientPanels)
	}
}

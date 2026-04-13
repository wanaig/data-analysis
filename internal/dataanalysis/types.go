package dataanalysis

// GlucoseThresholds 定义高低血糖及轻中重分级阈值。
type GlucoseThresholds struct {
	High         float64
	Low          float64
	HighModerate float64
	HighSevere   float64
	LowModerate  float64
	LowSevere    float64
}

// 业务范围与面板类型常量。
const (
	ScopeManaged  = "managed"
	ScopeHospital = "hospital"

	PanelTypeHigh24H          = "HIGH_24H"
	PanelTypeTodayWarning     = "TODAY_WARNING"
	PanelTypeUnmanagedWarning = "UNMANAGED_WARNING"
	PanelTypeLow24H           = "LOW_24H"
)

// 默认返回的面板顺序。
var defaultPanelTypes = []string{
	PanelTypeHigh24H,
	PanelTypeTodayWarning,
	PanelTypeUnmanagedWarning,
	PanelTypeLow24H,
}

// 面板类型到中文标题的映射。
var panelLabels = map[string]string{
	PanelTypeHigh24H:          "24h高血糖人数",
	PanelTypeTodayWarning:     "今日血糖预警人数",
	PanelTypeUnmanagedWarning: "血糖预警超标未管人数",
	PanelTypeLow24H:           "24h低血糖人数",
}

// OverviewQuery 是概览接口的查询参数。
type OverviewQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StatDate   string `form:"statDate" binding:"omitempty,datetime=2006-01-02"`
}

// PatientStructureQuery 是病人结构接口的查询参数。
type PatientStructureQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StartDate  string `form:"startDate" binding:"omitempty,datetime=2006-01-02"`
	EndDate    string `form:"endDate" binding:"omitempty,datetime=2006-01-02"`
}

// WardWarningRankQuery 是病区预警排行接口的查询参数。
type WardWarningRankQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StatDate   string `form:"statDate" binding:"omitempty,datetime=2006-01-02"`
	Limit      int    `form:"limit" binding:"omitempty,min=1,max=100"`
}

// ManagedWardListQuery 是在管病区列表接口的查询参数。
type ManagedWardListQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StatDate   string `form:"statDate" binding:"omitempty,datetime=2006-01-02"`
	Keyword    string `form:"keyword" binding:"omitempty,max=64"`
	PageNo     int    `form:"pageNo" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
}

// GlucoseAnalysisQuery 是血糖分析接口的查询参数。
type GlucoseAnalysisQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StatDate   string `form:"statDate" binding:"omitempty,datetime=2006-01-02"`
	Scope      string `form:"scope" binding:"required,oneof=managed hospital"`
}

// WardAbnormalRankQuery 是病区异常排行接口的查询参数。
type WardAbnormalRankQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StatDate   string `form:"statDate" binding:"omitempty,datetime=2006-01-02"`
	Limit      int    `form:"limit" binding:"omitempty,min=1,max=100"`
}

// AbnormalPatientPanelsQuery 是异常患者面板接口的查询参数。
type AbnormalPatientPanelsQuery struct {
	HospitalID string `form:"hospitalId" binding:"required,uuid"`
	StatDate   string `form:"statDate" binding:"omitempty,datetime=2006-01-02"`
	PanelTypes string `form:"panelTypes"`
	PageSize   int    `form:"pageSize" binding:"omitempty,min=1,max=50"`
}

// OverviewData 是概览接口返回的数据。
type OverviewData struct {
	TotalWardCount           int64 `json:"totalWardCount"`
	TotalManagedPatientCount int64 `json:"totalManagedPatientCount"`
	TodayManagedPatientCount int64 `json:"todayManagedPatientCount"`
	TodayManagedWardCount    int64 `json:"todayManagedWardCount"`
}

// DistributionItem 是通用分布项（性别分布、年龄分布等）。
type DistributionItem struct {
	Name  string  `json:"name,omitempty"`
	Range string  `json:"range,omitempty"`
	Count int64   `json:"count"`
	Ratio float64 `json:"ratio"`
}

// PatientStructureData 是病人结构接口返回数据。
type PatientStructureData struct {
	GenderDistribution []DistributionItem `json:"genderDistribution"`
	AgeDistribution    []DistributionItem `json:"ageDistribution"`
}

// WardWarningRankItem 是单个病区预警排行项。
type WardWarningRankItem struct {
	WardID       string `json:"wardId"`
	WardName     string `json:"wardName"`
	WarningCount int64  `json:"warningCount"`
	RankNo       int64  `json:"rankNo"`
}

// WardWarningRankData 是病区预警排行返回数据。
type WardWarningRankData struct {
	RankList []WardWarningRankItem `json:"rankList"`
}

// ManagedWardRecord 是在管病区列表的单条记录。
type ManagedWardRecord struct {
	WardID              string `json:"wardId"`
	WardName            string `json:"wardName"`
	ManagedPatientCount int64  `json:"managedPatientCount"`
}

// ManagedWardListData 是在管病区列表返回数据。
type ManagedWardListData struct {
	Total    int64               `json:"total"`
	PageNo   int                 `json:"pageNo"`
	PageSize int                 `json:"pageSize"`
	Records  []ManagedWardRecord `json:"records"`
}

// GlucoseSummaryItem 是血糖分析中的分项统计。
type GlucoseSummaryItem struct {
	Type  string  `json:"type"`
	Label string  `json:"label"`
	Count int64   `json:"count"`
	Ratio float64 `json:"ratio"`
}

// GlucoseAnalysisData 是血糖分析接口返回数据。
type GlucoseAnalysisData struct {
	Scope   string               `json:"scope"`
	Summary []GlucoseSummaryItem `json:"summary"`
}

// WardAbnormalRankItem 是单个病区异常排行项。
type WardAbnormalRankItem struct {
	WardID        string `json:"wardId"`
	WardName      string `json:"wardName"`
	AbnormalCount int64  `json:"abnormalCount"`
	RankNo        int64  `json:"rankNo"`
}

// WardAbnormalRankData 是病区异常排行返回数据。
type WardAbnormalRankData struct {
	RankList []WardAbnormalRankItem `json:"rankList"`
}

// AbnormalPanelRecord 是异常患者面板中的单条患者记录。
type AbnormalPanelRecord struct {
	PatientID    string `json:"patientId"`
	PatientName  string `json:"patientName"`
	Gender       string `json:"gender"`
	Age          int    `json:"age"`
	WardName     string `json:"wardName"`
	BedNo        string `json:"bedNo"`
	AbnormalDesc string `json:"abnormalDesc"`
	Severity     string `json:"severity"`
}

// AbnormalPanel 是某一类异常面板的数据。
type AbnormalPanel struct {
	Type    string                `json:"type"`
	Label   string                `json:"label"`
	Total   int64                 `json:"total"`
	Records []AbnormalPanelRecord `json:"records"`
}

// AbnormalPatientPanelsData 是异常患者面板接口返回数据。
type AbnormalPatientPanelsData struct {
	Panels []AbnormalPanel `json:"panels"`
}

package dataanalysis

import (
	"context"
	"strings"
	"time"

	"data-analysis/internal/apperror"
)

// Service 封装业务规则：参数默认值、日期处理、医院校验、调用仓储层。
type Service struct {
	repo       *Repository
	timezone   *time.Location
	thresholds GlucoseThresholds
}

// NewService 创建 Service，若未提供时区则回退到系统本地时区。
func NewService(repo *Repository, timezone *time.Location, thresholds GlucoseThresholds) *Service {
	if timezone == nil {
		timezone = time.Local
	}
	return &Service{
		repo:       repo,
		timezone:   timezone,
		thresholds: thresholds,
	}
}

// GetOverview 返回在管概览统计。
func (s *Service) GetOverview(ctx context.Context, query OverviewQuery) (OverviewData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return OverviewData{}, err
	}

	statDate, parseErr := s.parseDateOrToday(query.StatDate)
	if parseErr != nil {
		return OverviewData{}, parseErr
	}
	dayStart, dayEnd := s.dayRange(statDate)

	result, err := s.repo.GetOverview(ctx, query.HospitalID, dayStart, dayEnd)
	if err != nil {
		return OverviewData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	return result, nil
}

// GetPatientStructure 返回性别和年龄结构统计。
func (s *Service) GetPatientStructure(ctx context.Context, query PatientStructureQuery) (PatientStructureData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return PatientStructureData{}, err
	}

	start, end, parseErr := s.parseDateRange(query.StartDate, query.EndDate)
	if parseErr != nil {
		return PatientStructureData{}, parseErr
	}

	result, err := s.repo.GetPatientStructure(ctx, query.HospitalID, start, end)
	if err != nil {
		return PatientStructureData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	return result, nil
}

// GetWardWarningRank 返回病区预警人数排行。
func (s *Service) GetWardWarningRank(ctx context.Context, query WardWarningRankQuery) (WardWarningRankData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return WardWarningRankData{}, err
	}

	statDate, parseErr := s.parseDateOrToday(query.StatDate)
	if parseErr != nil {
		return WardWarningRankData{}, parseErr
	}
	dayStart, dayEnd := s.dayRange(statDate)

	limit := query.Limit
	if limit == 0 {
		limit = 10
	}

	rankList, err := s.repo.GetWardWarningRank(ctx, query.HospitalID, dayStart, dayEnd, limit)
	if err != nil {
		return WardWarningRankData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	return WardWarningRankData{RankList: rankList}, nil
}

// GetManagedWardList 返回在管病区分页列表。
func (s *Service) GetManagedWardList(ctx context.Context, query ManagedWardListQuery) (ManagedWardListData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return ManagedWardListData{}, err
	}

	statDate, parseErr := s.parseDateOrToday(query.StatDate)
	if parseErr != nil {
		return ManagedWardListData{}, parseErr
	}
	_, dayEnd := s.dayRange(statDate)

	pageNo := query.PageNo
	if pageNo == 0 {
		pageNo = 1
	}
	pageSize := query.PageSize
	if pageSize == 0 {
		pageSize = 20
	}

	result, err := s.repo.GetManagedWardList(ctx, query.HospitalID, dayEnd, strings.TrimSpace(query.Keyword), pageNo, pageSize)
	if err != nil {
		return ManagedWardListData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	return result, nil
}

// GetGlucoseAnalysis 返回高/正常/低血糖占比分析。
func (s *Service) GetGlucoseAnalysis(ctx context.Context, query GlucoseAnalysisQuery) (GlucoseAnalysisData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return GlucoseAnalysisData{}, err
	}

	statDate, parseErr := s.parseDateOrToday(query.StatDate)
	if parseErr != nil {
		return GlucoseAnalysisData{}, parseErr
	}
	dayStart, dayEnd := s.dayRange(statDate)

	result, err := s.repo.GetGlucoseAnalysis(ctx, query.HospitalID, query.Scope, dayStart, dayEnd, s.thresholds)
	if err != nil {
		return GlucoseAnalysisData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	return result, nil
}

// GetWardAbnormalRank 返回病区血糖异常排行。
func (s *Service) GetWardAbnormalRank(ctx context.Context, query WardAbnormalRankQuery) (WardAbnormalRankData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return WardAbnormalRankData{}, err
	}

	statDate, parseErr := s.parseDateOrToday(query.StatDate)
	if parseErr != nil {
		return WardAbnormalRankData{}, parseErr
	}
	dayStart, dayEnd := s.dayRange(statDate)

	limit := query.Limit
	if limit == 0 {
		limit = 10
	}

	rankList, err := s.repo.GetWardAbnormalRank(ctx, query.HospitalID, dayStart, dayEnd, limit)
	if err != nil {
		return WardAbnormalRankData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	return WardAbnormalRankData{RankList: rankList}, nil
}

// GetAbnormalPatientPanels 返回多个异常患者面板数据。
func (s *Service) GetAbnormalPatientPanels(ctx context.Context, query AbnormalPatientPanelsQuery) (AbnormalPatientPanelsData, *apperror.AppError) {
	if err := s.ensureHospitalExists(ctx, query.HospitalID); err != nil {
		return AbnormalPatientPanelsData{}, err
	}

	statDate, parseErr := s.parseDateOrToday(query.StatDate)
	if parseErr != nil {
		return AbnormalPatientPanelsData{}, parseErr
	}
	dayStart, dayEnd := s.dayRange(statDate)

	pageSize := query.PageSize
	if pageSize == 0 {
		pageSize = 5
	}

	panelTypes, panelErr := s.parsePanelTypes(query.PanelTypes)
	if panelErr != nil {
		return AbnormalPatientPanelsData{}, panelErr
	}

	panels, err := s.repo.GetAbnormalPatientPanels(ctx, query.HospitalID, dayStart, dayEnd, panelTypes, pageSize, s.thresholds)
	if err != nil {
		return AbnormalPatientPanelsData{}, apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}

	return AbnormalPatientPanelsData{Panels: panels}, nil
}

// ensureHospitalExists 校验医院是否存在。
func (s *Service) ensureHospitalExists(ctx context.Context, hospitalID string) *apperror.AppError {
	exists, err := s.repo.HospitalExists(ctx, hospitalID)
	if err != nil {
		return apperror.Wrap(apperror.CodeInternal, "系统内部错误", err)
	}
	if !exists {
		return apperror.New(apperror.CodeHospitalAbsent, "医院不存在")
	}
	return nil
}

// parseDateOrToday 解析日期字符串；为空时取当前时区当天零点。
func (s *Service) parseDateOrToday(value string) (time.Time, *apperror.AppError) {
	if strings.TrimSpace(value) == "" {
		now := time.Now().In(s.timezone)
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.timezone), nil
	}
	date, err := time.ParseInLocation("2006-01-02", value, s.timezone)
	if err != nil {
		return time.Time{}, apperror.Wrap(apperror.CodeDateInvalid, "日期格式错误", err)
	}
	return date, nil
}

// parseDateRange 解析日期区间，支持只传一端并自动补齐。
func (s *Service) parseDateRange(startDate string, endDate string) (time.Time, time.Time, *apperror.AppError) {
	startDate = strings.TrimSpace(startDate)
	endDate = strings.TrimSpace(endDate)

	if startDate == "" && endDate == "" {
		today, _ := s.parseDateOrToday("")
		start, end := s.dayRange(today)
		return start, end, nil
	}

	if startDate == "" {
		startDate = endDate
	}
	if endDate == "" {
		endDate = startDate
	}

	start, err := time.ParseInLocation("2006-01-02", startDate, s.timezone)
	if err != nil {
		return time.Time{}, time.Time{}, apperror.Wrap(apperror.CodeDateInvalid, "日期格式错误", err)
	}
	endDateValue, err := time.ParseInLocation("2006-01-02", endDate, s.timezone)
	if err != nil {
		return time.Time{}, time.Time{}, apperror.Wrap(apperror.CodeDateInvalid, "日期格式错误", err)
	}
	if endDateValue.Before(start) {
		return time.Time{}, time.Time{}, apperror.New(apperror.CodeParamInvalid, "参数校验失败")
	}

	startBoundary, _ := s.dayRange(start)
	_, endBoundary := s.dayRange(endDateValue)
	return startBoundary, endBoundary, nil
}

// dayRange 返回某天的左闭右开时间范围 [00:00:00, 次日00:00:00)。
func (s *Service) dayRange(date time.Time) (time.Time, time.Time) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, s.timezone)
	end := start.AddDate(0, 0, 1)
	return start, end
}

// parsePanelTypes 解析并校验面板类型列表，支持逗号分隔。
func (s *Service) parsePanelTypes(raw string) ([]string, *apperror.AppError) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return append([]string(nil), defaultPanelTypes...), nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))

	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if _, ok := panelLabels[item]; !ok {
			return nil, apperror.New(apperror.CodeEnumInvalid, "枚举值非法")
		}
		if _, repeated := seen[item]; repeated {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}

	if len(result) == 0 {
		return nil, apperror.New(apperror.CodeParamInvalid, "参数校验失败")
	}
	return result, nil
}

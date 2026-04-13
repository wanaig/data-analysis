package dataanalysis

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Repository 负责所有数据库读写与聚合查询。
type Repository struct {
	db *gorm.DB
}

// NewRepository 创建 Repository。
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// HospitalExists 校验医院是否存在。
func (r *Repository) HospitalExists(ctx context.Context, hospitalID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Hospital{}).Where("id = ?", hospitalID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetOverview 查询概览页顶部四个指标。
func (r *Repository) GetOverview(ctx context.Context, hospitalID string, dayStart time.Time, dayEnd time.Time) (OverviewData, error) {
	result := OverviewData{}

	if err := r.db.WithContext(ctx).Model(&Ward{}).
		Where("hospital_id = ?", hospitalID).
		Count(&result.TotalWardCount).Error; err != nil {
		return OverviewData{}, err
	}

	if err := r.db.WithContext(ctx).Model(&Patient{}).
		Where("hospital_id = ? AND is_managed = ? AND (managed_at IS NULL OR managed_at < ?)", hospitalID, true, dayEnd).
		Count(&result.TotalManagedPatientCount).Error; err != nil {
		return OverviewData{}, err
	}

	if err := r.db.WithContext(ctx).Model(&Patient{}).
		Where("hospital_id = ? AND managed_at >= ? AND managed_at < ?", hospitalID, dayStart, dayEnd).
		Count(&result.TodayManagedPatientCount).Error; err != nil {
		return OverviewData{}, err
	}

	if err := r.db.WithContext(ctx).Model(&Patient{}).
		Distinct("ward_id").
		Where("hospital_id = ? AND managed_at >= ? AND managed_at < ?", hospitalID, dayStart, dayEnd).
		Count(&result.TodayManagedWardCount).Error; err != nil {
		return OverviewData{}, err
	}

	return result, nil
}

// GetPatientStructure 查询性别分布和年龄分布。
func (r *Repository) GetPatientStructure(ctx context.Context, hospitalID string, start time.Time, end time.Time) (PatientStructureData, error) {
	base := r.db.WithContext(ctx).Model(&Patient{}).
		Where("hospital_id = ? AND is_managed = ?", hospitalID, true).
		Where("managed_at >= ? AND managed_at < ?", start, end)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return PatientStructureData{}, err
	}

	type genderRow struct {
		Gender string `gorm:"column:gender"`
		Count  int64  `gorm:"column:count"`
	}
	var genderRows []genderRow
	if err := base.Session(&gorm.Session{}).
		Select("gender, COUNT(*) AS count").
		Group("gender").
		Scan(&genderRows).Error; err != nil {
		return PatientStructureData{}, err
	}

	genderCounts := make(map[string]int64, len(genderRows))
	for _, row := range genderRows {
		genderCounts[strings.ToLower(row.Gender)] = row.Count
	}
	genderDistribution := []DistributionItem{
		{Name: "男", Count: genderCounts["male"], Ratio: roundRatio(genderCounts["male"], total)},
		{Name: "女", Count: genderCounts["female"], Ratio: roundRatio(genderCounts["female"], total)},
	}

	type birthRow struct {
		BirthDate time.Time `gorm:"column:birth_date"`
		Count     int64     `gorm:"column:count"`
	}
	var birthRows []birthRow
	if err := base.Session(&gorm.Session{}).
		Select("birth_date, COUNT(*) AS count").
		Group("birth_date").
		Scan(&birthRows).Error; err != nil {
		return PatientStructureData{}, err
	}

	ageCounter := map[string]int64{
		"18以下":  0,
		"18-25": 0,
		"26-35": 0,
		"36-45": 0,
		"46-60": 0,
		"60以上":  0,
	}
	refDate := end.Add(-time.Nanosecond)
	for _, row := range birthRows {
		age := calculateAge(row.BirthDate, refDate)
		ageCounter[ageRangeLabel(age)] += row.Count
	}

	ageOrder := []string{"18以下", "18-25", "26-35", "36-45", "46-60", "60以上"}
	ageDistribution := make([]DistributionItem, 0, len(ageOrder))
	for _, item := range ageOrder {
		count := ageCounter[item]
		ageDistribution = append(ageDistribution, DistributionItem{
			Range: item,
			Count: count,
			Ratio: roundRatio(count, total),
		})
	}

	return PatientStructureData{
		GenderDistribution: genderDistribution,
		AgeDistribution:    ageDistribution,
	}, nil
}

// GetWardWarningRank 查询病区预警人数排行（按去重患者数排序）。
func (r *Repository) GetWardWarningRank(ctx context.Context, hospitalID string, dayStart time.Time, dayEnd time.Time, limit int) ([]WardWarningRankItem, error) {
	query := `
SELECT ward_id, ward_name, warning_count, rank_no
FROM (
	SELECT
		we.ward_id,
		w.name AS ward_name,
		COUNT(DISTINCT we.patient_id) AS warning_count,
		ROW_NUMBER() OVER (ORDER BY COUNT(DISTINCT we.patient_id) DESC, w.name ASC) AS rank_no
	FROM warning_events we
	JOIN wards w ON w.id = we.ward_id
	WHERE we.hospital_id = ?
		AND we.warning_at >= ?
		AND we.warning_at < ?
	GROUP BY we.ward_id, w.name
) ranked
ORDER BY rank_no
LIMIT ?`

	var rankList []WardWarningRankItem
	if err := r.db.WithContext(ctx).Raw(query, hospitalID, dayStart, dayEnd, limit).Scan(&rankList).Error; err != nil {
		return nil, err
	}
	return rankList, nil
}

// GetManagedWardList 查询在管病区分页列表和在管人数。
func (r *Repository) GetManagedWardList(ctx context.Context, hospitalID string, dayEnd time.Time, keyword string, pageNo int, pageSize int) (ManagedWardListData, error) {
	offset := (pageNo - 1) * pageSize

	countQuery := r.db.WithContext(ctx).Model(&Ward{}).Where("hospital_id = ?", hospitalID)
	if keyword != "" {
		countQuery = countQuery.Where("name ILIKE ?", "%"+keyword+"%")
	}

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return ManagedWardListData{}, err
	}

	subQuery := r.db.WithContext(ctx).Model(&Patient{}).
		Select("ward_id, COUNT(*) AS managed_patient_count").
		Where("hospital_id = ? AND is_managed = ? AND (managed_at IS NULL OR managed_at < ?)", hospitalID, true, dayEnd).
		Group("ward_id")

	query := r.db.WithContext(ctx).Table("wards AS w").
		Select("w.id AS ward_id, w.name AS ward_name, COALESCE(mp.managed_patient_count, 0) AS managed_patient_count").
		Joins("LEFT JOIN (?) AS mp ON mp.ward_id = w.id", subQuery).
		Where("w.hospital_id = ?", hospitalID)
	if keyword != "" {
		query = query.Where("w.name ILIKE ?", "%"+keyword+"%")
	}

	var records []ManagedWardRecord
	if err := query.Order("managed_patient_count DESC, w.name ASC").
		Limit(pageSize).
		Offset(offset).
		Scan(&records).Error; err != nil {
		return ManagedWardListData{}, err
	}

	return ManagedWardListData{
		Total:    total,
		PageNo:   pageNo,
		PageSize: pageSize,
		Records:  records,
	}, nil
}

// GetGlucoseAnalysis 查询高/正常/低血糖次数及占比。
func (r *Repository) GetGlucoseAnalysis(ctx context.Context, hospitalID string, scope string, dayStart time.Time, dayEnd time.Time, thresholds GlucoseThresholds) (GlucoseAnalysisData, error) {
	query := r.db.WithContext(ctx).Table("glucose_records AS gr").
		Where("gr.hospital_id = ? AND gr.measured_at >= ? AND gr.measured_at < ?", hospitalID, dayStart, dayEnd)

	if scope == ScopeManaged {
		query = query.Joins("JOIN patients p ON p.id = gr.patient_id AND p.hospital_id = gr.hospital_id").
			Where("p.is_managed = ? AND (p.managed_at IS NULL OR p.managed_at <= ?)", true, dayEnd)
	}

	var row struct {
		HighCount   int64 `gorm:"column:high_count"`
		NormalCount int64 `gorm:"column:normal_count"`
		LowCount    int64 `gorm:"column:low_count"`
		TotalCount  int64 `gorm:"column:total_count"`
	}

	if err := query.Select(`
COALESCE(SUM(CASE WHEN gr.glucose_value > ? THEN 1 ELSE 0 END), 0) AS high_count,
COALESCE(SUM(CASE WHEN gr.glucose_value >= ? AND gr.glucose_value <= ? THEN 1 ELSE 0 END), 0) AS normal_count,
COALESCE(SUM(CASE WHEN gr.glucose_value < ? THEN 1 ELSE 0 END), 0) AS low_count,
COUNT(*) AS total_count`, thresholds.High, thresholds.Low, thresholds.High, thresholds.Low).
		Scan(&row).Error; err != nil {
		return GlucoseAnalysisData{}, err
	}

	summary := []GlucoseSummaryItem{
		{
			Type:  "high",
			Label: "高血糖次数",
			Count: row.HighCount,
			Ratio: roundRatio(row.HighCount, row.TotalCount),
		},
		{
			Type:  "normal",
			Label: "正常血糖次数",
			Count: row.NormalCount,
			Ratio: roundRatio(row.NormalCount, row.TotalCount),
		},
		{
			Type:  "low",
			Label: "低血糖次数",
			Count: row.LowCount,
			Ratio: roundRatio(row.LowCount, row.TotalCount),
		},
	}

	return GlucoseAnalysisData{
		Scope:   scope,
		Summary: summary,
	}, nil
}

// GetWardAbnormalRank 查询病区异常患者排行（按去重患者数排序）。
func (r *Repository) GetWardAbnormalRank(ctx context.Context, hospitalID string, dayStart time.Time, dayEnd time.Time, limit int) ([]WardAbnormalRankItem, error) {
	query := `
SELECT ward_id, ward_name, abnormal_count, rank_no
FROM (
	SELECT
		gr.ward_id,
		w.name AS ward_name,
		COUNT(DISTINCT gr.patient_id) AS abnormal_count,
		ROW_NUMBER() OVER (ORDER BY COUNT(DISTINCT gr.patient_id) DESC, w.name ASC) AS rank_no
	FROM glucose_records gr
	JOIN wards w ON w.id = gr.ward_id
	WHERE gr.hospital_id = ?
		AND gr.measured_at >= ?
		AND gr.measured_at < ?
		AND gr.is_abnormal = TRUE
	GROUP BY gr.ward_id, w.name
) ranked
ORDER BY rank_no
LIMIT ?`

	var rankList []WardAbnormalRankItem
	if err := r.db.WithContext(ctx).Raw(query, hospitalID, dayStart, dayEnd, limit).Scan(&rankList).Error; err != nil {
		return nil, err
	}
	return rankList, nil
}

// roundRatio 按百分比计算占比并保留两位小数。
func roundRatio(count int64, total int64) float64 {
	if total == 0 {
		return 0
	}
	raw := float64(count) / float64(total) * 100
	return math.Round(raw*100) / 100
}

// calculateAge 根据出生日期和参考日期计算周岁。
func calculateAge(birthDate time.Time, refDate time.Time) int {
	if birthDate.IsZero() {
		return 0
	}
	age := refDate.Year() - birthDate.Year()
	if refDate.Month() < birthDate.Month() || (refDate.Month() == birthDate.Month() && refDate.Day() < birthDate.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}

// ageRangeLabel 将年龄映射到预设区间标签。
func ageRangeLabel(age int) string {
	switch {
	case age < 18:
		return "18以下"
	case age <= 25:
		return "18-25"
	case age <= 35:
		return "26-35"
	case age <= 45:
		return "36-45"
	case age <= 60:
		return "46-60"
	default:
		return "60以上"
	}
}

// normalizeGender 归一化性别文本，兼容中英文写法。
func normalizeGender(gender string) string {
	switch strings.ToLower(strings.TrimSpace(gender)) {
	case "male", "m", "男":
		return "男"
	case "female", "f", "女":
		return "女"
	default:
		return "未知"
	}
}

// normalizeSeverity 归一化严重程度，非法值回退为 mild。
func normalizeSeverity(severity string) string {
	s := strings.ToLower(strings.TrimSpace(severity))
	switch s {
	case "severe", "moderate", "mild":
		return s
	default:
		return "mild"
	}
}

// highSeverity 根据高血糖阈值判断严重程度。
func highSeverity(value float64, thresholds GlucoseThresholds) string {
	switch {
	case value >= thresholds.HighSevere:
		return "severe"
	case value >= thresholds.HighModerate:
		return "moderate"
	default:
		return "mild"
	}
}

// lowSeverity 根据低血糖阈值判断严重程度。
func lowSeverity(value float64, thresholds GlucoseThresholds) string {
	switch {
	case value <= thresholds.LowSevere:
		return "severe"
	case value <= thresholds.LowModerate:
		return "moderate"
	default:
		return "mild"
	}
}

// formatGlucoseValue 将血糖值格式化为去尾零字符串。
func formatGlucoseValue(value float64) string {
	formatted := fmt.Sprintf("%.2f", value)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")
	return formatted
}

// buildAbnormalDesc 组装异常描述文本，例如“餐前(15.4)”。
func buildAbnormalDesc(mealPhase string, value float64) string {
	v := formatGlucoseValue(value)
	phase := strings.TrimSpace(mealPhase)
	if phase == "" {
		return fmt.Sprintf("(%s)", v)
	}
	return fmt.Sprintf("%s(%s)", phase, v)
}

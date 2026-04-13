package dataanalysis

import (
	"context"
	"time"
)

// GetAbnormalPatientPanels 根据面板类型逐个查询并组装结果。
func (r *Repository) GetAbnormalPatientPanels(ctx context.Context, hospitalID string, dayStart time.Time, dayEnd time.Time, panelTypes []string, pageSize int, thresholds GlucoseThresholds) ([]AbnormalPanel, error) {
	panels := make([]AbnormalPanel, 0, len(panelTypes))

	for _, panelType := range panelTypes {
		var (
			panel AbnormalPanel
			err   error
		)

		switch panelType {
		case PanelTypeHigh24H:
			panel, err = r.fetchHigh24HPanel(ctx, hospitalID, dayEnd, pageSize, thresholds)
		case PanelTypeTodayWarning:
			panel, err = r.fetchTodayWarningPanel(ctx, hospitalID, dayStart, dayEnd, pageSize)
		case PanelTypeUnmanagedWarning:
			panel, err = r.fetchUnmanagedWarningPanel(ctx, hospitalID, dayStart, dayEnd, pageSize)
		case PanelTypeLow24H:
			panel, err = r.fetchLow24HPanel(ctx, hospitalID, dayEnd, pageSize, thresholds)
		}
		if err != nil {
			return nil, err
		}
		panels = append(panels, panel)
	}

	return panels, nil
}

// fetchHigh24HPanel 查询近 24 小时高血糖患者面板。
func (r *Repository) fetchHigh24HPanel(ctx context.Context, hospitalID string, dayEnd time.Time, pageSize int, thresholds GlucoseThresholds) (AbnormalPanel, error) {
	windowStart := dayEnd.Add(-24 * time.Hour)

	var total int64
	if err := r.db.WithContext(ctx).Table("glucose_records AS gr").
		Distinct("gr.patient_id").
		Where("gr.hospital_id = ? AND gr.measured_at >= ? AND gr.measured_at < ? AND gr.glucose_value > ?", hospitalID, windowStart, dayEnd, thresholds.High).
		Count(&total).Error; err != nil {
		return AbnormalPanel{}, err
	}

	type row struct {
		PatientID    string  `gorm:"column:patient_id"`
		PatientName  string  `gorm:"column:patient_name"`
		Gender       string  `gorm:"column:gender"`
		Age          int     `gorm:"column:age"`
		WardName     string  `gorm:"column:ward_name"`
		BedNo        string  `gorm:"column:bed_no"`
		MealPhase    string  `gorm:"column:meal_phase"`
		GlucoseValue float64 `gorm:"column:glucose_value"`
	}

	query := `
SELECT
	latest.patient_id,
	p.name AS patient_name,
	p.gender,
	EXTRACT(YEAR FROM AGE(?, p.birth_date))::int AS age,
	w.name AS ward_name,
	COALESCE(p.bed_no, '') AS bed_no,
	COALESCE(latest.meal_phase, '') AS meal_phase,
	latest.glucose_value
FROM (
	SELECT DISTINCT ON (gr.patient_id)
		gr.patient_id,
		gr.ward_id,
		gr.meal_phase,
		gr.glucose_value,
		gr.measured_at
	FROM glucose_records gr
	WHERE gr.hospital_id = ?
		AND gr.measured_at >= ?
		AND gr.measured_at < ?
		AND gr.glucose_value > ?
	ORDER BY gr.patient_id, gr.measured_at DESC
) latest
JOIN patients p ON p.id = latest.patient_id
JOIN wards w ON w.id = latest.ward_id
ORDER BY latest.glucose_value DESC, latest.measured_at DESC
LIMIT ?`

	var rows []row
	if err := r.db.WithContext(ctx).Raw(query, dayEnd.Add(-time.Nanosecond), hospitalID, windowStart, dayEnd, thresholds.High, pageSize).Scan(&rows).Error; err != nil {
		return AbnormalPanel{}, err
	}

	records := make([]AbnormalPanelRecord, 0, len(rows))
	for _, item := range rows {
		records = append(records, AbnormalPanelRecord{
			PatientID:    item.PatientID,
			PatientName:  item.PatientName,
			Gender:       normalizeGender(item.Gender),
			Age:          item.Age,
			WardName:     item.WardName,
			BedNo:        item.BedNo,
			AbnormalDesc: buildAbnormalDesc(item.MealPhase, item.GlucoseValue),
			Severity:     highSeverity(item.GlucoseValue, thresholds),
		})
	}

	return AbnormalPanel{
		Type:    PanelTypeHigh24H,
		Label:   panelLabels[PanelTypeHigh24H],
		Total:   total,
		Records: records,
	}, nil
}

// fetchLow24HPanel 查询近 24 小时低血糖患者面板。
func (r *Repository) fetchLow24HPanel(ctx context.Context, hospitalID string, dayEnd time.Time, pageSize int, thresholds GlucoseThresholds) (AbnormalPanel, error) {
	windowStart := dayEnd.Add(-24 * time.Hour)

	var total int64
	if err := r.db.WithContext(ctx).Table("glucose_records AS gr").
		Distinct("gr.patient_id").
		Where("gr.hospital_id = ? AND gr.measured_at >= ? AND gr.measured_at < ? AND gr.glucose_value < ?", hospitalID, windowStart, dayEnd, thresholds.Low).
		Count(&total).Error; err != nil {
		return AbnormalPanel{}, err
	}

	type row struct {
		PatientID    string  `gorm:"column:patient_id"`
		PatientName  string  `gorm:"column:patient_name"`
		Gender       string  `gorm:"column:gender"`
		Age          int     `gorm:"column:age"`
		WardName     string  `gorm:"column:ward_name"`
		BedNo        string  `gorm:"column:bed_no"`
		MealPhase    string  `gorm:"column:meal_phase"`
		GlucoseValue float64 `gorm:"column:glucose_value"`
	}

	query := `
SELECT
	latest.patient_id,
	p.name AS patient_name,
	p.gender,
	EXTRACT(YEAR FROM AGE(?, p.birth_date))::int AS age,
	w.name AS ward_name,
	COALESCE(p.bed_no, '') AS bed_no,
	COALESCE(latest.meal_phase, '') AS meal_phase,
	latest.glucose_value
FROM (
	SELECT DISTINCT ON (gr.patient_id)
		gr.patient_id,
		gr.ward_id,
		gr.meal_phase,
		gr.glucose_value,
		gr.measured_at
	FROM glucose_records gr
	WHERE gr.hospital_id = ?
		AND gr.measured_at >= ?
		AND gr.measured_at < ?
		AND gr.glucose_value < ?
	ORDER BY gr.patient_id, gr.measured_at DESC
) latest
JOIN patients p ON p.id = latest.patient_id
JOIN wards w ON w.id = latest.ward_id
ORDER BY latest.glucose_value ASC, latest.measured_at DESC
LIMIT ?`

	var rows []row
	if err := r.db.WithContext(ctx).Raw(query, dayEnd.Add(-time.Nanosecond), hospitalID, windowStart, dayEnd, thresholds.Low, pageSize).Scan(&rows).Error; err != nil {
		return AbnormalPanel{}, err
	}

	records := make([]AbnormalPanelRecord, 0, len(rows))
	for _, item := range rows {
		records = append(records, AbnormalPanelRecord{
			PatientID:    item.PatientID,
			PatientName:  item.PatientName,
			Gender:       normalizeGender(item.Gender),
			Age:          item.Age,
			WardName:     item.WardName,
			BedNo:        item.BedNo,
			AbnormalDesc: buildAbnormalDesc(item.MealPhase, item.GlucoseValue),
			Severity:     lowSeverity(item.GlucoseValue, thresholds),
		})
	}

	return AbnormalPanel{
		Type:    PanelTypeLow24H,
		Label:   panelLabels[PanelTypeLow24H],
		Total:   total,
		Records: records,
	}, nil
}

// fetchTodayWarningPanel 查询当日预警患者面板。
func (r *Repository) fetchTodayWarningPanel(ctx context.Context, hospitalID string, dayStart time.Time, dayEnd time.Time, pageSize int) (AbnormalPanel, error) {
	var total int64
	if err := r.db.WithContext(ctx).Table("warning_events AS we").
		Distinct("we.patient_id").
		Where("we.hospital_id = ? AND we.warning_at >= ? AND we.warning_at < ?", hospitalID, dayStart, dayEnd).
		Count(&total).Error; err != nil {
		return AbnormalPanel{}, err
	}

	type row struct {
		PatientID    string `gorm:"column:patient_id"`
		PatientName  string `gorm:"column:patient_name"`
		Gender       string `gorm:"column:gender"`
		Age          int    `gorm:"column:age"`
		WardName     string `gorm:"column:ward_name"`
		BedNo        string `gorm:"column:bed_no"`
		AbnormalDesc string `gorm:"column:abnormal_desc"`
		Severity     string `gorm:"column:severity"`
	}

	query := `
SELECT
	latest.patient_id,
	p.name AS patient_name,
	p.gender,
	EXTRACT(YEAR FROM AGE(?, p.birth_date))::int AS age,
	w.name AS ward_name,
	COALESCE(p.bed_no, '') AS bed_no,
	COALESCE(latest.abnormal_desc, '') AS abnormal_desc,
	COALESCE(latest.severity, 'mild') AS severity
FROM (
	SELECT DISTINCT ON (we.patient_id)
		we.patient_id,
		we.ward_id,
		we.abnormal_desc,
		we.severity,
		we.warning_at
	FROM warning_events we
	WHERE we.hospital_id = ?
		AND we.warning_at >= ?
		AND we.warning_at < ?
	ORDER BY we.patient_id, we.warning_at DESC
) latest
JOIN patients p ON p.id = latest.patient_id
JOIN wards w ON w.id = latest.ward_id
ORDER BY latest.warning_at DESC
LIMIT ?`

	var rows []row
	if err := r.db.WithContext(ctx).Raw(query, dayEnd.Add(-time.Nanosecond), hospitalID, dayStart, dayEnd, pageSize).Scan(&rows).Error; err != nil {
		return AbnormalPanel{}, err
	}

	records := make([]AbnormalPanelRecord, 0, len(rows))
	for _, item := range rows {
		records = append(records, AbnormalPanelRecord{
			PatientID:    item.PatientID,
			PatientName:  item.PatientName,
			Gender:       normalizeGender(item.Gender),
			Age:          item.Age,
			WardName:     item.WardName,
			BedNo:        item.BedNo,
			AbnormalDesc: item.AbnormalDesc,
			Severity:     normalizeSeverity(item.Severity),
		})
	}

	return AbnormalPanel{
		Type:    PanelTypeTodayWarning,
		Label:   panelLabels[PanelTypeTodayWarning],
		Total:   total,
		Records: records,
	}, nil
}

// fetchUnmanagedWarningPanel 查询当日未管预警患者面板。
func (r *Repository) fetchUnmanagedWarningPanel(ctx context.Context, hospitalID string, dayStart time.Time, dayEnd time.Time, pageSize int) (AbnormalPanel, error) {
	var total int64
	if err := r.db.WithContext(ctx).Table("warning_events AS we").
		Distinct("we.patient_id").
		Where("we.hospital_id = ? AND we.warning_at >= ? AND we.warning_at < ? AND we.is_managed = FALSE", hospitalID, dayStart, dayEnd).
		Count(&total).Error; err != nil {
		return AbnormalPanel{}, err
	}

	type row struct {
		PatientID    string `gorm:"column:patient_id"`
		PatientName  string `gorm:"column:patient_name"`
		Gender       string `gorm:"column:gender"`
		Age          int    `gorm:"column:age"`
		WardName     string `gorm:"column:ward_name"`
		BedNo        string `gorm:"column:bed_no"`
		AbnormalDesc string `gorm:"column:abnormal_desc"`
		Severity     string `gorm:"column:severity"`
	}

	query := `
SELECT
	latest.patient_id,
	p.name AS patient_name,
	p.gender,
	EXTRACT(YEAR FROM AGE(?, p.birth_date))::int AS age,
	w.name AS ward_name,
	COALESCE(p.bed_no, '') AS bed_no,
	COALESCE(latest.abnormal_desc, '') AS abnormal_desc,
	COALESCE(latest.severity, 'mild') AS severity
FROM (
	SELECT DISTINCT ON (we.patient_id)
		we.patient_id,
		we.ward_id,
		we.abnormal_desc,
		we.severity,
		we.warning_at
	FROM warning_events we
	WHERE we.hospital_id = ?
		AND we.warning_at >= ?
		AND we.warning_at < ?
		AND we.is_managed = FALSE
	ORDER BY we.patient_id, we.warning_at DESC
) latest
JOIN patients p ON p.id = latest.patient_id
JOIN wards w ON w.id = latest.ward_id
ORDER BY latest.warning_at DESC
LIMIT ?`

	var rows []row
	if err := r.db.WithContext(ctx).Raw(query, dayEnd.Add(-time.Nanosecond), hospitalID, dayStart, dayEnd, pageSize).Scan(&rows).Error; err != nil {
		return AbnormalPanel{}, err
	}

	records := make([]AbnormalPanelRecord, 0, len(rows))
	for _, item := range rows {
		records = append(records, AbnormalPanelRecord{
			PatientID:    item.PatientID,
			PatientName:  item.PatientName,
			Gender:       normalizeGender(item.Gender),
			Age:          item.Age,
			WardName:     item.WardName,
			BedNo:        item.BedNo,
			AbnormalDesc: item.AbnormalDesc,
			Severity:     normalizeSeverity(item.Severity),
		})
	}

	return AbnormalPanel{
		Type:    PanelTypeUnmanagedWarning,
		Label:   panelLabels[PanelTypeUnmanagedWarning],
		Total:   total,
		Records: records,
	}, nil
}

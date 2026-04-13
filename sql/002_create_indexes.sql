BEGIN;

-- 病区按医院查询。
CREATE INDEX IF NOT EXISTS idx_wards_hospital
    ON wards (hospital_id);

-- 患者按医院/病区/纳管状态组合查询。
CREATE INDEX IF NOT EXISTS idx_patients_hospital_ward_managed
    ON patients (hospital_id, ward_id, is_managed);

-- 血糖记录按医院和时间查询。
CREATE INDEX IF NOT EXISTS idx_glucose_records_hospital_date
    ON glucose_records (hospital_id, measured_at);

-- 血糖记录按病区、时间、异常状态查询。
CREATE INDEX IF NOT EXISTS idx_glucose_records_ward_date_abnormal
    ON glucose_records (ward_id, measured_at, is_abnormal);

-- 预警事件按医院和时间查询。
CREATE INDEX IF NOT EXISTS idx_warning_events_hospital_date
    ON warning_events (hospital_id, warning_at);

-- 预警事件按病区和时间查询。
CREATE INDEX IF NOT EXISTS idx_warning_events_ward_date
    ON warning_events (ward_id, warning_at);

COMMIT;

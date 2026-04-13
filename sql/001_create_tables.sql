BEGIN;

-- 开启 pgcrypto 扩展，使用 gen_random_uuid() 生成 UUID 主键。
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 医院表：存放医院基础信息。
CREATE TABLE IF NOT EXISTS hospitals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(128) NOT NULL
);

-- 病区表：一个医院下可有多个病区。
CREATE TABLE IF NOT EXISTS wards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    hospital_id uuid NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE,
    name varchar(128) NOT NULL
);

-- 患者表：记录患者基础信息和纳管状态。
CREATE TABLE IF NOT EXISTS patients (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    hospital_id uuid NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE,
    ward_id uuid NOT NULL REFERENCES wards(id) ON DELETE RESTRICT,
    name varchar(64) NOT NULL,
    gender varchar(16) NOT NULL CHECK (gender IN ('male', 'female')),
    birth_date date NOT NULL,
    bed_no varchar(32),
    is_managed boolean NOT NULL DEFAULT false,
    managed_at timestamptz
);

-- 血糖记录表：记录每次血糖测量值。
CREATE TABLE IF NOT EXISTS glucose_records (
    id bigserial PRIMARY KEY,
    hospital_id uuid NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE,
    ward_id uuid NOT NULL REFERENCES wards(id) ON DELETE RESTRICT,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    meal_phase varchar(32),
    glucose_value numeric(5,2) NOT NULL,
    measured_at timestamptz NOT NULL,
    is_abnormal boolean NOT NULL
);

-- 预警事件表：记录由血糖异常触发的预警。
CREATE TABLE IF NOT EXISTS warning_events (
    id bigserial PRIMARY KEY,
    hospital_id uuid NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE,
    ward_id uuid NOT NULL REFERENCES wards(id) ON DELETE RESTRICT,
    patient_id uuid NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    warning_type varchar(32) NOT NULL,
    severity varchar(16) NOT NULL CHECK (severity IN ('severe', 'moderate', 'mild')),
    abnormal_desc varchar(128),
    is_managed boolean NOT NULL DEFAULT false,
    warning_at timestamptz NOT NULL
);

COMMIT;

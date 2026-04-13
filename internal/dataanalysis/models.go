package dataanalysis

import "time"

// Hospital 对应医院主数据表。
type Hospital struct {
	ID   string `gorm:"type:uuid;primaryKey"`
	Name string `gorm:"type:varchar(128);not null"`
}

// TableName 指定 Hospital 的数据库表名。
func (Hospital) TableName() string {
	return "hospitals"
}

// Ward 对应病区主数据表。
type Ward struct {
	ID         string `gorm:"type:uuid;primaryKey"`
	HospitalID string `gorm:"type:uuid;not null"`
	Name       string `gorm:"type:varchar(128);not null"`
}

// TableName 指定 Ward 的数据库表名。
func (Ward) TableName() string {
	return "wards"
}

// Patient 对应患者信息表。
type Patient struct {
	ID         string     `gorm:"type:uuid;primaryKey"`
	HospitalID string     `gorm:"type:uuid;not null"`
	WardID     string     `gorm:"type:uuid;not null"`
	Name       string     `gorm:"type:varchar(64);not null"`
	Gender     string     `gorm:"type:varchar(16);not null"`
	BirthDate  time.Time  `gorm:"type:date;not null"`
	BedNo      string     `gorm:"type:varchar(32)"`
	IsManaged  bool       `gorm:"not null;default:false"`
	ManagedAt  *time.Time `gorm:"type:timestamptz"`
}

// TableName 指定 Patient 的数据库表名。
func (Patient) TableName() string {
	return "patients"
}

// GlucoseRecord 对应血糖测量记录表。
type GlucoseRecord struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	HospitalID   string    `gorm:"type:uuid;not null"`
	WardID       string    `gorm:"type:uuid;not null"`
	PatientID    string    `gorm:"type:uuid;not null"`
	MealPhase    string    `gorm:"type:varchar(32)"`
	GlucoseValue float64   `gorm:"type:numeric(5,2);not null"`
	MeasuredAt   time.Time `gorm:"type:timestamptz;not null"`
	IsAbnormal   bool      `gorm:"not null"`
}

// TableName 指定 GlucoseRecord 的数据库表名。
func (GlucoseRecord) TableName() string {
	return "glucose_records"
}

// WarningEvent 对应预警事件表。
type WarningEvent struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	HospitalID   string    `gorm:"type:uuid;not null"`
	WardID       string    `gorm:"type:uuid;not null"`
	PatientID    string    `gorm:"type:uuid;not null"`
	WarningType  string    `gorm:"type:varchar(32);not null"`
	Severity     string    `gorm:"type:varchar(16);not null"`
	AbnormalDesc string    `gorm:"type:varchar(128)"`
	IsManaged    bool      `gorm:"not null;default:false"`
	WarningAt    time.Time `gorm:"type:timestamptz;not null"`
}

// TableName 指定 WarningEvent 的数据库表名。
func (WarningEvent) TableName() string {
	return "warning_events"
}

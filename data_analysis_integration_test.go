package main_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"data-analysis/internal/dataanalysis"
	"data-analysis/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 测试使用的固定主键与统计日期，保证断言可重复。
const (
	testHospitalID = "11111111-1111-1111-1111-111111111111"
	testWardAID    = "22222222-2222-2222-2222-222222222221"
	testWardBID    = "22222222-2222-2222-2222-222222222222"
	testWardCID    = "22222222-2222-2222-2222-222222222223"
	testPatient1ID = "33333333-3333-3333-3333-333333333331"
	testPatient2ID = "33333333-3333-3333-3333-333333333332"
	testPatient3ID = "33333333-3333-3333-3333-333333333333"
	testPatient4ID = "33333333-3333-3333-3333-333333333334"
	testPatient5ID = "33333333-3333-3333-3333-333333333335"
	testStatDate   = "2026-04-13"
)

// apiEnvelope 对应统一响应外层结构。
type apiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"traceId"`
}

// TestDataAnalysisEndpointsIntegration 通过真实 PostgreSQL 容器验证完整链路。
func TestDataAnalysisEndpointsIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skip integration test in short mode")
	}

	db, cleanup := setupPostgresForIntegration(t)
	defer cleanup()

	applySQLScript(t, db, "sql/001_create_tables.sql")
	applySQLScript(t, db, "sql/002_create_indexes.sql")
	seedIntegrationData(t, db)

	router := buildIntegrationRouter(t, db)

	t.Run("overview", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/data-analysis/overview?hospitalId=%s&statDate=%s", testHospitalID, testStatDate)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.OverviewData
		mustUnmarshal(t, envelope.Data, &data)

		if data.TotalWardCount != 3 {
			t.Fatalf("totalWardCount mismatch: got=%d want=3", data.TotalWardCount)
		}
		if data.TotalManagedPatientCount != 4 {
			t.Fatalf("totalManagedPatientCount mismatch: got=%d want=4", data.TotalManagedPatientCount)
		}
		if data.TodayManagedPatientCount != 2 {
			t.Fatalf("todayManagedPatientCount mismatch: got=%d want=2", data.TodayManagedPatientCount)
		}
		if data.TodayManagedWardCount != 2 {
			t.Fatalf("todayManagedWardCount mismatch: got=%d want=2", data.TodayManagedWardCount)
		}
	})

	t.Run("patient structure", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/data-analysis/patient-structure?hospitalId=%s&startDate=%s&endDate=%s", testHospitalID, testStatDate, testStatDate)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.PatientStructureData
		mustUnmarshal(t, envelope.Data, &data)

		gender := make(map[string]dataanalysis.DistributionItem, len(data.GenderDistribution))
		for _, item := range data.GenderDistribution {
			gender[item.Name] = item
		}

		if gender["男"].Count != 2 || !floatEquals(gender["男"].Ratio, 100.0) {
			t.Fatalf("male distribution mismatch: %+v", gender["男"])
		}
		if gender["女"].Count != 0 || !floatEquals(gender["女"].Ratio, 0) {
			t.Fatalf("female distribution mismatch: %+v", gender["女"])
		}

		age := make(map[string]dataanalysis.DistributionItem, len(data.AgeDistribution))
		for _, item := range data.AgeDistribution {
			age[item.Range] = item
		}

		if age["18-25"].Count != 1 || !floatEquals(age["18-25"].Ratio, 50) {
			t.Fatalf("age 18-25 mismatch: %+v", age["18-25"])
		}
		if age["46-60"].Count != 1 || !floatEquals(age["46-60"].Ratio, 50) {
			t.Fatalf("age 46-60 mismatch: %+v", age["46-60"])
		}
	})

	t.Run("ward warning rank", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/data-analysis/ward-warning-rank?hospitalId=%s&statDate=%s&limit=10", testHospitalID, testStatDate)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.WardWarningRankData
		mustUnmarshal(t, envelope.Data, &data)

		if len(data.RankList) != 2 {
			t.Fatalf("rank list length mismatch: got=%d want=2", len(data.RankList))
		}
		if data.RankList[0].WardID != testWardAID || data.RankList[0].WarningCount != 2 {
			t.Fatalf("rank no1 mismatch: %+v", data.RankList[0])
		}
		if data.RankList[1].WardID != testWardBID || data.RankList[1].WarningCount != 1 {
			t.Fatalf("rank no2 mismatch: %+v", data.RankList[1])
		}
	})

	t.Run("managed ward list", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/data-analysis/managed-ward-list?hospitalId=%s&statDate=%s", testHospitalID, testStatDate)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.ManagedWardListData
		mustUnmarshal(t, envelope.Data, &data)

		if data.Total != 3 {
			t.Fatalf("total mismatch: got=%d want=3", data.Total)
		}
		if data.PageNo != 1 || data.PageSize != 20 {
			t.Fatalf("pagination mismatch: pageNo=%d pageSize=%d", data.PageNo, data.PageSize)
		}
		if len(data.Records) != 3 {
			t.Fatalf("records length mismatch: got=%d want=3", len(data.Records))
		}
		if data.Records[0].WardID != testWardAID || data.Records[0].ManagedPatientCount != 2 {
			t.Fatalf("first record mismatch: %+v", data.Records[0])
		}
	})

	t.Run("glucose analysis managed", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/data-analysis/glucose-analysis?hospitalId=%s&statDate=%s&scope=managed", testHospitalID, testStatDate)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.GlucoseAnalysisData
		mustUnmarshal(t, envelope.Data, &data)

		if data.Scope != dataanalysis.ScopeManaged {
			t.Fatalf("scope mismatch: got=%s", data.Scope)
		}
		if len(data.Summary) != 3 {
			t.Fatalf("summary length mismatch: got=%d want=3", len(data.Summary))
		}

		summary := make(map[string]dataanalysis.GlucoseSummaryItem, len(data.Summary))
		for _, item := range data.Summary {
			summary[item.Type] = item
		}

		if summary["high"].Count != 2 || !floatEquals(summary["high"].Ratio, 33.33) {
			t.Fatalf("high summary mismatch: %+v", summary["high"])
		}
		if summary["normal"].Count != 2 || !floatEquals(summary["normal"].Ratio, 33.33) {
			t.Fatalf("normal summary mismatch: %+v", summary["normal"])
		}
		if summary["low"].Count != 2 || !floatEquals(summary["low"].Ratio, 33.33) {
			t.Fatalf("low summary mismatch: %+v", summary["low"])
		}
	})

	t.Run("ward abnormal rank", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/data-analysis/ward-abnormal-rank?hospitalId=%s&statDate=%s&limit=10", testHospitalID, testStatDate)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.WardAbnormalRankData
		mustUnmarshal(t, envelope.Data, &data)

		if len(data.RankList) != 3 {
			t.Fatalf("rank list length mismatch: got=%d want=3", len(data.RankList))
		}
		if data.RankList[0].WardID != testWardAID || data.RankList[0].AbnormalCount != 2 {
			t.Fatalf("rank no1 mismatch: %+v", data.RankList[0])
		}
	})

	t.Run("abnormal patient panels", func(t *testing.T) {
		path := fmt.Sprintf(
			"/api/v1/data-analysis/abnormal-patient-panels?hospitalId=%s&statDate=%s&panelTypes=HIGH_24H,TODAY_WARNING,UNMANAGED_WARNING,LOW_24H&pageSize=5",
			testHospitalID,
			testStatDate,
		)
		status, envelope := performGET(t, router, path)
		if status != http.StatusOK {
			t.Fatalf("unexpected status: got=%d", status)
		}
		if envelope.Code != 0 {
			t.Fatalf("unexpected api code: got=%d", envelope.Code)
		}

		var data dataanalysis.AbnormalPatientPanelsData
		mustUnmarshal(t, envelope.Data, &data)

		if len(data.Panels) != 4 {
			t.Fatalf("panel count mismatch: got=%d want=4", len(data.Panels))
		}

		panelMap := make(map[string]dataanalysis.AbnormalPanel, len(data.Panels))
		for _, panel := range data.Panels {
			panelMap[panel.Type] = panel
		}

		if panelMap[dataanalysis.PanelTypeHigh24H].Total != 2 {
			t.Fatalf("HIGH_24H total mismatch: got=%d", panelMap[dataanalysis.PanelTypeHigh24H].Total)
		}
		if panelMap[dataanalysis.PanelTypeTodayWarning].Total != 3 {
			t.Fatalf("TODAY_WARNING total mismatch: got=%d", panelMap[dataanalysis.PanelTypeTodayWarning].Total)
		}
		if panelMap[dataanalysis.PanelTypeUnmanagedWarning].Total != 2 {
			t.Fatalf("UNMANAGED_WARNING total mismatch: got=%d", panelMap[dataanalysis.PanelTypeUnmanagedWarning].Total)
		}
		if panelMap[dataanalysis.PanelTypeLow24H].Total != 2 {
			t.Fatalf("LOW_24H total mismatch: got=%d", panelMap[dataanalysis.PanelTypeLow24H].Total)
		}

		highRecords := panelMap[dataanalysis.PanelTypeHigh24H].Records
		if len(highRecords) == 0 || highRecords[0].Severity != "moderate" {
			t.Fatalf("HIGH_24H first record mismatch: %+v", highRecords)
		}

		lowRecords := panelMap[dataanalysis.PanelTypeLow24H].Records
		if len(lowRecords) == 0 || lowRecords[0].Severity != "severe" {
			t.Fatalf("LOW_24H first record mismatch: %+v", lowRecords)
		}
	})

	t.Run("hospital not found", func(t *testing.T) {
		path := "/api/v1/data-analysis/overview?hospitalId=aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa&statDate=2026-04-13"
		status, envelope := performGET(t, router, path)
		if status != http.StatusNotFound {
			t.Fatalf("unexpected status: got=%d want=%d", status, http.StatusNotFound)
		}
		if envelope.Code != 40401 {
			t.Fatalf("unexpected api code: got=%d want=40401", envelope.Code)
		}
	})
}

// setupPostgresForIntegration 启动 PostgreSQL 容器并返回 gorm.DB 与清理函数。
func setupPostgresForIntegration(t *testing.T) (*gorm.DB, func()) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)

	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("data_analysis"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp").WithStartupTimeout(90*time.Second)),
	)
	if err != nil {
		cancel()
		t.Skipf("skip integration test: cannot start postgres container: %v", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable", "TimeZone=Asia/Shanghai")
	if err != nil {
		_ = container.Terminate(context.Background())
		cancel()
		t.Fatalf("get postgres connection string failed: %v", err)
	}

	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{})
	if err != nil {
		_ = container.Terminate(context.Background())
		cancel()
		t.Fatalf("open postgres failed: %v", err)
	}

	cleanup := func() {
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
		_ = container.Terminate(context.Background())
		cancel()
	}

	return db, cleanup
}

// buildIntegrationRouter 按生产链路组装测试专用路由。
func buildIntegrationRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()

	tz, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatalf("load location failed: %v", err)
	}

	repo := dataanalysis.NewRepository(db)
	service := dataanalysis.NewService(repo, tz, dataanalysis.GlucoseThresholds{
		High:         10.0,
		Low:          3.9,
		HighModerate: 13.9,
		HighSevere:   16.7,
		LowModerate:  3.3,
		LowSevere:    2.8,
	})
	handler := dataanalysis.NewHandler(service)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery(), middleware.TraceID())
	dataanalysis.RegisterRoutes(router, handler)
	return router
}

// applySQLScript 执行 SQL 文件中的建表/建索引语句。
func applySQLScript(t *testing.T, db *gorm.DB, path string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read sql file failed: path=%s err=%v", path, err)
	}

	statements := strings.Split(string(content), ";")
	for _, statement := range statements {
		sql := strings.TrimSpace(statement)
		if sql == "" {
			continue
		}
		if err := db.Exec(sql).Error; err != nil {
			t.Fatalf("execute sql failed: path=%s statement=%s err=%v", path, sql, err)
		}
	}
}

// seedIntegrationData 插入可覆盖所有接口断言的样例数据。
func seedIntegrationData(t *testing.T, db *gorm.DB) {
	t.Helper()

	statements := []string{
		fmt.Sprintf("INSERT INTO hospitals (id, name) VALUES ('%s', 'General Hospital');", testHospitalID),
		fmt.Sprintf("INSERT INTO wards (id, hospital_id, name) VALUES ('%s', '%s', 'Ward A');", testWardAID, testHospitalID),
		fmt.Sprintf("INSERT INTO wards (id, hospital_id, name) VALUES ('%s', '%s', 'Ward B');", testWardBID, testHospitalID),
		fmt.Sprintf("INSERT INTO wards (id, hospital_id, name) VALUES ('%s', '%s', 'Ward C');", testWardCID, testHospitalID),
		fmt.Sprintf("INSERT INTO patients (id, hospital_id, ward_id, name, gender, birth_date, bed_no, is_managed, managed_at) VALUES ('%s', '%s', '%s', 'Patient 1', 'male', '1980-01-01', '12A', TRUE, '2026-04-13 08:00:00+08');", testPatient1ID, testHospitalID, testWardAID),
		fmt.Sprintf("INSERT INTO patients (id, hospital_id, ward_id, name, gender, birth_date, bed_no, is_managed, managed_at) VALUES ('%s', '%s', '%s', 'Patient 2', 'female', '1990-06-15', '12B', TRUE, '2026-04-12 10:00:00+08');", testPatient2ID, testHospitalID, testWardAID),
		fmt.Sprintf("INSERT INTO patients (id, hospital_id, ward_id, name, gender, birth_date, bed_no, is_managed, managed_at) VALUES ('%s', '%s', '%s', 'Patient 3', 'male', '2005-03-10', '08A', TRUE, '2026-04-13 09:00:00+08');", testPatient3ID, testHospitalID, testWardBID),
		fmt.Sprintf("INSERT INTO patients (id, hospital_id, ward_id, name, gender, birth_date, bed_no, is_managed, managed_at) VALUES ('%s', '%s', '%s', 'Patient 4', 'female', '1970-09-20', '05C', FALSE, NULL);", testPatient4ID, testHospitalID, testWardBID),
		fmt.Sprintf("INSERT INTO patients (id, hospital_id, ward_id, name, gender, birth_date, bed_no, is_managed, managed_at) VALUES ('%s', '%s', '%s', 'Patient 5', 'male', '1960-11-11', '03D', TRUE, '2026-04-11 15:00:00+08');", testPatient5ID, testHospitalID, testWardCID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'Before Meal', 15.40, '2026-04-13 08:00:00+08', TRUE);", testHospitalID, testWardAID, testPatient1ID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'After Meal', 8.00, '2026-04-13 20:00:00+08', FALSE);", testHospitalID, testWardAID, testPatient1ID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'Before Meal', 3.20, '2026-04-13 09:00:00+08', TRUE);", testHospitalID, testWardAID, testPatient2ID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'Before Meal', 11.20, '2026-04-13 09:30:00+08', TRUE);", testHospitalID, testWardBID, testPatient3ID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'After Meal', 6.00, '2026-04-13 18:30:00+08', FALSE);", testHospitalID, testWardBID, testPatient3ID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'Before Meal', 9.00, '2026-04-13 12:00:00+08', FALSE);", testHospitalID, testWardBID, testPatient4ID),
		fmt.Sprintf("INSERT INTO glucose_records (hospital_id, ward_id, patient_id, meal_phase, glucose_value, measured_at, is_abnormal) VALUES ('%s', '%s', '%s', 'Before Meal', 2.70, '2026-04-13 07:00:00+08', TRUE);", testHospitalID, testWardCID, testPatient5ID),
		fmt.Sprintf("INSERT INTO warning_events (hospital_id, ward_id, patient_id, warning_type, severity, abnormal_desc, is_managed, warning_at) VALUES ('%s', '%s', '%s', 'glucose', 'severe', 'Before Meal(15.4)', TRUE, '2026-04-13 10:00:00+08');", testHospitalID, testWardAID, testPatient1ID),
		fmt.Sprintf("INSERT INTO warning_events (hospital_id, ward_id, patient_id, warning_type, severity, abnormal_desc, is_managed, warning_at) VALUES ('%s', '%s', '%s', 'glucose', 'moderate', 'After Meal(13.0)', FALSE, '2026-04-13 11:00:00+08');", testHospitalID, testWardAID, testPatient2ID),
		fmt.Sprintf("INSERT INTO warning_events (hospital_id, ward_id, patient_id, warning_type, severity, abnormal_desc, is_managed, warning_at) VALUES ('%s', '%s', '%s', 'glucose', 'mild', 'Before Meal(11.2)', FALSE, '2026-04-13 12:00:00+08');", testHospitalID, testWardBID, testPatient3ID),
		fmt.Sprintf("INSERT INTO warning_events (hospital_id, ward_id, patient_id, warning_type, severity, abnormal_desc, is_managed, warning_at) VALUES ('%s', '%s', '%s', 'glucose', 'severe', 'Before Meal(16.0)', FALSE, '2026-04-13 15:00:00+08');", testHospitalID, testWardAID, testPatient2ID),
		fmt.Sprintf("INSERT INTO warning_events (hospital_id, ward_id, patient_id, warning_type, severity, abnormal_desc, is_managed, warning_at) VALUES ('%s', '%s', '%s', 'glucose', 'mild', 'Before Meal(6.2)', TRUE, '2026-04-12 10:00:00+08');", testHospitalID, testWardCID, testPatient5ID),
	}

	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("seed sql failed: statement=%s err=%v", statement, err)
		}
	}
}

// performGET 发起 GET 请求并返回 HTTP 状态码与响应体。
func performGET(t *testing.T, router *gin.Engine, path string) (int, apiEnvelope) {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	var envelope apiEnvelope
	mustUnmarshal(t, recorder.Body.Bytes(), &envelope)
	return recorder.Code, envelope
}

// mustUnmarshal 是测试中的 JSON 反序列化辅助函数。
func mustUnmarshal(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("json unmarshal failed: err=%v body=%s", err, string(data))
	}
}

// floatEquals 以固定误差比较浮点数，避免测试受精度抖动影响。
func floatEquals(a float64, b float64) bool {
	return math.Abs(a-b) <= 0.01
}

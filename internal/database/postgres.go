package database

import (
	"fmt"
	"time"

	"data-analysis/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgres 创建 GORM PostgreSQL 连接，并初始化连接池参数。
func NewPostgres(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open postgres failed: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db failed: %w", err)
	}

	// 连接池参数使用中等流量下较稳妥的默认值。
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

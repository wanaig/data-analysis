package database

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"data-analysis/internal/config"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgres 创建 GORM PostgreSQL 连接，并初始化连接池参数。
func NewPostgres(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN), &gorm.Config{})
	if err != nil {
		// 当数据库不存在时，尝试自动创建后重连。
		if isDatabaseNotFoundError(err) {
			if createErr := ensureDatabaseExists(cfg.PostgresDSN); createErr != nil {
				return nil, fmt.Errorf("open postgres failed: %w; auto create database failed: %v", err, createErr)
			}

			db, err = gorm.Open(postgres.Open(cfg.PostgresDSN), &gorm.Config{})
		}

		if err != nil {
			return nil, fmt.Errorf("open postgres failed: %w", err)
		}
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

// isDatabaseNotFoundError 判断错误是否为“目标数据库不存在”。
func isDatabaseNotFoundError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "3D000"
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "sqlstate 3d000") ||
		(strings.Contains(message, "database") && strings.Contains(message, "does not exist")) ||
		(strings.Contains(message, "数据库") && strings.Contains(message, "不存在"))
}

// ensureDatabaseExists 使用管理库连接并创建缺失数据库。
func ensureDatabaseExists(dsn string) error {
	databaseName, err := extractDatabaseName(dsn)
	if err != nil {
		return err
	}

	adminDSN, err := replaceDatabaseName(dsn, "postgres")
	if err != nil {
		return err
	}

	adminDB, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return fmt.Errorf("open admin connection failed: %w", err)
	}
	defer adminDB.Close()

	var exists bool
	if err := adminDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", databaseName).Scan(&exists); err != nil {
		return fmt.Errorf("check database exists failed: %w", err)
	}
	if exists {
		return nil
	}

	if _, err := adminDB.Exec("CREATE DATABASE " + quoteIdentifier(databaseName)); err != nil {
		return fmt.Errorf("create database %s failed: %w", databaseName, err)
	}
	return nil
}

// extractDatabaseName 从 DSN 中提取数据库名，支持 URL 和 key-value 两种格式。
func extractDatabaseName(dsn string) (string, error) {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return "", fmt.Errorf("parse postgres dsn failed: %w", err)
		}
		name := strings.TrimPrefix(u.Path, "/")
		if strings.TrimSpace(name) == "" {
			return "", fmt.Errorf("postgres dsn missing database name")
		}
		return name, nil
	}

	for _, part := range strings.Fields(dsn) {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		if kv[0] == "dbname" && strings.TrimSpace(kv[1]) != "" {
			return kv[1], nil
		}
	}

	return "", fmt.Errorf("postgres dsn missing dbname")
}

// replaceDatabaseName 将 DSN 中数据库名替换为指定值。
func replaceDatabaseName(dsn string, databaseName string) (string, error) {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return "", fmt.Errorf("parse postgres dsn failed: %w", err)
		}
		u.Path = "/" + databaseName
		return u.String(), nil
	}

	parts := strings.Fields(dsn)
	replaced := false
	for i, part := range parts {
		if strings.HasPrefix(part, "dbname=") {
			parts[i] = "dbname=" + databaseName
			replaced = true
			break
		}
	}

	if !replaced {
		parts = append(parts, "dbname="+databaseName)
	}

	return strings.Join(parts, " "), nil
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

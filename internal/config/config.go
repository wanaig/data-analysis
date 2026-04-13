package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config 保存服务运行所需的全部配置项。
type Config struct {
	ServerPort       string
	PostgresDSN      string
	Timezone         *time.Location
	GlucoseHigh      float64
	GlucoseLow       float64
	HighModerateLine float64
	HighSevereLine   float64
	LowModerateLine  float64
	LowSevereLine    float64
}

// Load 从环境变量读取配置，并在缺失时使用默认值。
func Load() (*Config, error) {
	tz := getEnv("APP_TIMEZONE", "Asia/Shanghai")
	location, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("load timezone failed: %w", err)
	}

	return &Config{
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		PostgresDSN:      getEnv("POSTGRES_DSN", "host=127.0.0.1 user=postgres password=postgres dbname=data_analysis port=5432 sslmode=disable TimeZone=Asia/Shanghai"),
		Timezone:         location,
		GlucoseHigh:      getEnvFloat("GLUCOSE_HIGH_THRESHOLD", 10.0),
		GlucoseLow:       getEnvFloat("GLUCOSE_LOW_THRESHOLD", 3.9),
		HighModerateLine: getEnvFloat("GLUCOSE_HIGH_MODERATE", 13.9),
		HighSevereLine:   getEnvFloat("GLUCOSE_HIGH_SEVERE", 16.7),
		LowModerateLine:  getEnvFloat("GLUCOSE_LOW_MODERATE", 3.3),
		LowSevereLine:    getEnvFloat("GLUCOSE_LOW_SEVERE", 2.8),
	}, nil
}

// getEnv 读取字符串环境变量，未配置或为空时回退默认值。
func getEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

// getEnvFloat 读取浮点环境变量，解析失败时回退默认值。
func getEnvFloat(key string, fallback float64) float64 {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		parsed, err := strconv.ParseFloat(value, 64)
		if err == nil {
			return parsed
		}
	}
	return fallback
}

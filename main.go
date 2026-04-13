package main

import (
	"log"

	"data-analysis/internal/config"
	"data-analysis/internal/dataanalysis"
	"data-analysis/internal/database"
	"data-analysis/internal/middleware"

	"github.com/gin-gonic/gin"
)

// main 是服务启动入口，负责把配置、数据库、仓储、服务、路由组装起来。
func main() {
	// 1) 读取运行配置（优先环境变量，缺省走默认值）。
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	// 2) 初始化 PostgreSQL 连接与连接池。
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("init database failed: %v", err)
	}

	// 3) 组装依赖链：Repository -> Service -> Handler。
	repo := dataanalysis.NewRepository(db)
	service := dataanalysis.NewService(repo, cfg.Timezone, dataanalysis.GlucoseThresholds{
		High:         cfg.GlucoseHigh,
		Low:          cfg.GlucoseLow,
		HighModerate: cfg.HighModerateLine,
		HighSevere:   cfg.HighSevereLine,
		LowModerate:  cfg.LowModerateLine,
		LowSevere:    cfg.LowSevereLine,
	})
	handler := dataanalysis.NewHandler(service)

	// 4) 创建 Gin 引擎并挂载通用中间件。
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.TraceID())

	// 健康检查接口，通常用于存活探针/监控探针。
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 5) 注册业务路由。
	dataanalysis.RegisterRoutes(r, handler)

	// 6) 启动 HTTP 服务。
	addr := ":" + cfg.ServerPort
	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("start server failed: %v", err)
	}
}

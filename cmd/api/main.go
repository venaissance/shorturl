// Package main 是 Go 程序的入口
package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/user/shorturl/configs"
	"github.com/user/shorturl/internal/analytics"
	"github.com/user/shorturl/internal/cache"
	"github.com/user/shorturl/internal/database"
	"github.com/user/shorturl/internal/handler"
	"github.com/user/shorturl/internal/middleware"
	"github.com/user/shorturl/internal/model"
	"github.com/user/shorturl/internal/repository"
	"github.com/user/shorturl/internal/service"
	"github.com/user/shorturl/internal/util"
)

func main() {
	// ============================================================
	// Step 1: 加载配置
	// ============================================================
	cfg := configs.DefaultConfig()

	// ============================================================
	// Step 2: 初始化基础设施
	// ============================================================

	// MySQL
	db := database.InitMySQL(cfg.Database)
	if err := db.AutoMigrate(&model.ShortURL{}); err != nil {
		log.Fatalf("Failed to auto-migrate: %v", err)
	}

	// Redis（Phase 2 新增）
	redisClient := cache.InitRedis(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	urlCache := cache.NewShortURLCache(redisClient, 30*time.Minute) // 缓存 30 分钟

	// Snowflake ID 生成器（Phase 2 新增）
	// workerID=1：单机开发用 1，分布式部署时每个实例用不同 ID
	snowflake, err := util.NewSnowflake(1)
	if err != nil {
		log.Fatalf("Failed to create Snowflake: %v", err)
	}

	// Phase 3 新增：Analytics 点击事件收集器
	// 启动 2 个消费者协程处理点击事件
	collector := analytics.NewCollector(2)
	// 【注意】defer 确保程序退出时优雅关闭收集器，处理完剩余事件
	defer collector.Stop()

	// ============================================================
	// Step 3: 初始化各层（依赖注入）
	// ============================================================
	repo := repository.NewShortURLRepository(db)
	// Phase 3: 使用 WithCollector 注入 Analytics 收集器
	svc := service.NewShortURLService(repo, urlCache, snowflake, service.WithCollector(collector))
	h := handler.NewShortURLHandler(svc)

	// ============================================================
	// Step 4: 设置 Gin 路由
	// ============================================================
	r := gin.Default()

	// Phase 5 新增：Prometheus 指标中间件
	// 记录每个请求的延迟和计数，用于监控和告警
	r.Use(middleware.MetricsMiddleware())

	// 全局限流中间件（Phase 2 新增）
	// 每秒 100 个请求，允许突发 200 个
	r.Use(middleware.RateLimiter(100, 200))

	r.GET("/health", h.HealthCheck)

	// Phase 5 新增：Prometheus 指标端点
	// Prometheus server 会定期（默认 15s）拉取 /metrics 端点的数据
	// promhttp.Handler() 返回标准的 Prometheus 指标处理器
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := r.Group("/api/v1")
	{
		api.POST("/shorten", h.Shorten)
		// Phase 3 新增：点击统计接口
		api.GET("/stats/:code", h.Stats)
	}

	// 【注意】/:code 通配路由放在最后，精确路由（/health）优先级高于参数路由
	r.GET("/:code", h.Redirect)

	// ============================================================
	// Step 5: 启动 HTTP 服务器
	// ============================================================
	log.Printf("Server starting on %s", cfg.Server.Port)
	if err := r.Run(cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

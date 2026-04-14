// Package middleware — Prometheus 指标中间件（Phase 5）
//
// 【架构知识】可观测性三大支柱：
//   1. Metrics（指标）— 数值型数据，用于监控和告警（本文件实现）
//   2. Logging（日志）— 事件型数据，用于排查问题
//   3. Tracing（链路追踪）— 请求链路，用于分析性能瓶颈
//
// Prometheus 是云原生生态的标准监控方案，和 Grafana 配合使用：
//   Prometheus（采集+存储）→ Grafana（可视化+告警）
//
// 【学习要点】Prometheus 指标类型
//   Counter（计数器）：只增不减，如请求总数、错误总数
//   Gauge（仪表盘）：可增可减，如当前连接数、内存使用量
//   Histogram（直方图）：统计数据分布，如请求延迟的 P50/P95/P99
//   Summary（摘要）：类似 Histogram，但在客户端计算分位数
//
// 【学习要点】为什么用 Histogram 而不是 Summary？
//   Histogram 可以在服务端聚合（多个实例的指标可以合并计算）
//   Summary 在客户端计算分位数，无法跨实例聚合
//   对于分布式系统，Histogram 更实用
package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// 定义 Prometheus 指标
// 【Go 知识点】包级变量在 init() 之前初始化
// 这些变量在程序启动时就注册到 Prometheus 的全局注册表中
var (
	// httpRequestsTotal 请求计数器
	// 标签（labels）：method（GET/POST）、path（/api/v1/shorten）、status（200/404）
	// 【学习要点】标签让一个指标可以按多个维度切分
	// 例如：rate(http_requests_total{method="POST", status="201"}[5m])
	// 表示"过去 5 分钟 POST 请求成功创建的速率"
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// httpRequestDuration 请求延迟直方图
	// Buckets 定义了延迟分桶的边界（单位：秒）
	// 【学习要点】桶的含义：
	//   0.005 秒桶 = 小于 5ms 的请求数
	//   0.5 秒桶 = 小于 500ms 的请求数
	//   通过桶的分布可以计算 P50/P95/P99 延迟
	//
	// 例如 P95 = 0.1 表示 95% 的请求在 100ms 内完成
	// 这比"平均延迟"更有意义（平均值会被极端值拉高）
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
		},
		[]string{"method", "path"},
	)
)

// init 注册指标到 Prometheus 全局注册表
// 【Go 知识点】init() 是 Go 的特殊函数
// 每个包可以有多个 init()，在 main() 之前按依赖顺序自动执行
// 不需要显式调用，import 这个包就会自动执行 init()
// 类比前端：类似 ES Module 的顶层 await，import 时自动执行
func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
}

// MetricsMiddleware 创建 Prometheus 指标收集中间件
// 每个请求经过时自动记录请求计数和响应延迟
//
// 【架构知识】中间件模式的优势
// 指标收集逻辑只写一次，自动应用到所有路由
// 不需要在每个 Handler 里手动埋点
// 类比前端：类似 Axios 的响应拦截器统计 API 延迟
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		start := time.Now()

		// 调用后续中间件和 Handler
		// 【Go 知识点】c.Next() 执行请求处理链
		// Next 返回后，所有 Handler 已执行完毕，可以拿到响应状态码
		c.Next()

		// 计算请求耗时（秒）
		duration := time.Since(start).Seconds()

		// 获取请求的路由模式（如 /api/v1/shorten 而非 /api/v1/shorten?foo=bar）
		// 【注意】用 c.FullPath() 获取路由模板（如 /:code），而非实际路径（如 /abc123）
		// 这样相同路由的不同参数会聚合到同一个指标
		// 如果用实际路径，每个短码都是一个独立的指标，会导致指标爆炸（cardinality explosion）
		path := c.FullPath()
		if path == "" {
			path = "unknown" // 404 等未匹配路由
		}

		method := c.Request.Method
		status := strconv.Itoa(c.Writer.Status())

		// 记录指标
		httpRequestsTotal.WithLabelValues(method, path, status).Inc()
		httpRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}

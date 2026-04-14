// Package handler HTTP 请求处理层（Controller）
// 【架构知识】Handler 负责：
//  1. 解析 HTTP 请求参数
//  2. 调用 Service 层处理业务
//  3. 返回 HTTP 响应
// Handler 不应该包含业务逻辑！只做"翻译"：HTTP ↔ 业务对象
// 类比前端：Handler 类似 Next.js 的 API Route 或 Express 的 Controller
package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/user/shorturl/internal/service"
)

// ShortURLHandler HTTP 请求处理器
type ShortURLHandler struct {
	service *service.ShortURLService
}

// NewShortURLHandler 创建 Handler 实例
func NewShortURLHandler(svc *service.ShortURLService) *ShortURLHandler {
	return &ShortURLHandler{service: svc}
}

// ShortenRequest 创建短链接的请求体
// 【Go 知识点】binding:"required" 是 Gin 框架的校验标签
// 如果请求中没有 url 字段，Gin 会自动返回 400 错误
// 类似前端表单验证的 required 属性
type ShortenRequest struct {
	URL string `json:"url" binding:"required"` // 要缩短的原始 URL
}

// ShortenResponse 创建短链接的响应体
type ShortenResponse struct {
	ShortURL    string `json:"short_url"`    // 完整短链接，如 http://localhost:8080/aB3x9K
	ShortCode   string `json:"short_code"`   // 短码，如 aB3x9K
	OriginalURL string `json:"original_url"` // 原始 URL
}

// Shorten 处理 POST /api/shorten 请求
// 接收一个长 URL，返回对应的短链接
//
// 【Gin 知识点】
// gin.Context 是 Gin 的核心类型，包含请求和响应的所有信息
// 类似 Express 的 (req, res) 或 Next.js 的 NextRequest
func (h *ShortURLHandler) Shorten(c *gin.Context) {
	// Step 1: 解析请求体
	var req ShortenRequest

	// ShouldBindJSON 从请求 body 解析 JSON 到 struct
	// 类似 JS 的 JSON.parse(req.body)，但同时做类型检查和字段校验
	// 【Go 知识点】:= 是短变量声明，自动推断类型（类似 TS 的 const err = ...）
	if err := c.ShouldBindJSON(&req); err != nil {
		// c.JSON() 返回 JSON 响应
		// gin.H{} 是 map[string]interface{} 的快捷写法（类似 JS 的普通对象）
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request: url is required",
		})
		return // 【重要】必须 return，否则会继续执行下面的代码
	}

	// Step 2: 基本校验
	// 检查 URL 是否以 http:// 或 https:// 开头
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid URL: must start with http:// or https://",
		})
		return
	}

	// Step 3: 调用 Service 层处理业务逻辑
	result, err := h.service.Shorten(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create short URL",
		})
		return
	}

	// Step 4: 构造响应
	// 【学习要点】短链接域名在生产环境应该是配置项，不是硬编码
	// 这里为了简单先拼接，Phase 3 会用配置中心管理
	c.JSON(http.StatusCreated, ShortenResponse{
		ShortURL:    "http://localhost:8080/" + result.ShortCode,
		ShortCode:   result.ShortCode,
		OriginalURL: result.OriginalURL,
	})
}

// Redirect 处理 GET /:code 请求
// 根据短码查找原始 URL，然后 302 重定向
//
// 【学习要点】301 vs 302 重定向：
//   - 301 Moved Permanently：浏览器会缓存，下次直接跳转不经过服务器
//     优点：减少服务器压力
//     缺点：无法统计点击次数（因为浏览器不再请求服务器）
//   - 302 Found（临时重定向）：每次都经过服务器
//     优点：可以统计每次点击，可以随时修改目标 URL
//     缺点：每次都要查询数据库
//   结论：短链接服务用 302，因为需要统计和灵活性
func (h *ShortURLHandler) Redirect(c *gin.Context) {
	// c.Param("code") 获取 URL 路径参数
	// 路由定义为 GET /:code，所以 /aB3x9K 中 code = "aB3x9K"
	// 类似 Express 的 req.params.code
	code := c.Param("code")

	// 调用 Service 层解析短码
	originalURL, err := h.service.Resolve(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "short URL not found or expired",
		})
		return
	}

	// Phase 3 新增：异步记录点击事件
	// 【学习要点】在跳转前记录，即使重定向后用户离开也不丢统计
	// c.ClientIP() 获取客户端真实 IP（支持 X-Forwarded-For 等代理头）
	// c.GetHeader() 获取请求头，类似 JS 的 req.headers["user-agent"]
	h.service.RecordClick(
		code,
		c.ClientIP(),
		c.GetHeader("User-Agent"),
		c.GetHeader("Referer"),
	)

	// 302 重定向到原始 URL
	// c.Redirect 设置 Location 响应头并返回状态码
	c.Redirect(http.StatusFound, originalURL)
}

// Stats 处理 GET /api/v1/stats/:code 请求（Phase 3 新增）
// 返回短链接的点击统计数据
//
// 【架构知识】统计接口属于 Analytics 服务的职责
// 在真正的微服务中，这个请求会被路由到 Analytics 服务
// 本项目通过 Service 层的 GetCollector() 访问 Analytics 模块
func (h *ShortURLHandler) Stats(c *gin.Context) {
	code := c.Param("code")

	// 获取收集器
	collector := h.service.GetCollector()
	if collector == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "analytics not available",
		})
		return
	}

	// 查询统计数据
	stats := collector.GetStats(code)

	c.JSON(http.StatusOK, gin.H{
		"short_code":   stats.ShortCode,
		"total_clicks": stats.TotalClicks,
	})
}

// HealthCheck 健康检查接口
// 用途：K8s 的 livenessProbe / readinessProbe 会定期调用这个接口
// 如果返回 200，说明服务正常；否则 K8s 会重启 Pod
func (h *ShortURLHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

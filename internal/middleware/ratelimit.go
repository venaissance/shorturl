// Package middleware Gin 中间件
//
// 【架构知识】中间件（Middleware）是请求处理的管道（Pipeline）
// 每个请求经过中间件链：Logger → RateLimiter → Recovery → Handler
// 类比前端：类似 Express 的 app.use() 或 Axios 的拦截器
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================================
// 令牌桶限流器（Token Bucket）
// ============================================================
//
// 【学习要点】三种常见限流算法对比：
//
// 1. 令牌桶（Token Bucket）← 我们用这个
//    - 以固定速率往桶里放令牌，请求来了取一个令牌
//    - 桶满了多余的令牌丢弃
//    - 允许突发流量（burst）：桶里有多少令牌就能一次处理多少请求
//    - 应用：API 网关、Nginx、Go 标准库 rate.Limiter
//
// 2. 漏桶（Leaky Bucket）
//    - 请求像水一样倒进桶里，桶以固定速率漏水（处理请求）
//    - 桶满了就拒绝新请求
//    - 严格匀速，不允许突发
//    - 应用：消息队列消费限速
//
// 3. 滑动窗口（Sliding Window）
//    - 统计过去 N 秒内的请求数，超过阈值就拒绝
//    - 比固定窗口更平滑，但需要记录每个请求的时间
//    - 应用：Redis + Lua 实现分布式限流
//
// 【学习要点】为什么选令牌桶？
// 短链接跳转是突发读场景（某个短链被分享后瞬间大量访问）
// 令牌桶允许突发流量（burst），比漏桶更适合
// ============================================================

// tokenBucket 令牌桶实现
type tokenBucket struct {
	mu         sync.Mutex // 互斥锁：保证并发安全
	tokens     float64    // 当前桶中的令牌数
	maxTokens  float64    // 桶的最大容量（burst）
	refillRate float64    // 令牌补充速率（个/秒）
	lastRefill time.Time  // 上次补充令牌的时间
}

// newTokenBucket 创建令牌桶
// rate：每秒补充多少个令牌
// burst：桶的最大容量（允许的最大突发量）
func newTokenBucket(rate float64, burst int) *tokenBucket {
	return &tokenBucket{
		tokens:     float64(burst), // 初始满桶
		maxTokens:  float64(burst),
		refillRate: rate,
		lastRefill: time.Now(),
	}
}

// allow 尝试获取一个令牌
// 返回 true 表示放行，false 表示限流
func (tb *tokenBucket) allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	// 计算从上次补充到现在应该补充多少令牌
	// elapsed（秒）× refillRate（个/秒）= 应补充的令牌数
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	tb.lastRefill = now

	// 令牌数不能超过桶的最大容量
	if tb.tokens > tb.maxTokens {
		tb.tokens = tb.maxTokens
	}

	// 尝试消费一个令牌
	if tb.tokens >= 1 {
		tb.tokens--
		return true // 放行
	}

	return false // 限流
}

// RateLimiter 创建限流中间件
// rate：每秒允许的请求数
// burst：允许的最大突发请求数
//
// 【Go 知识点】这个函数返回一个 gin.HandlerFunc（函数返回函数）
// 这是 Go 中间件的标准模式，类似 JS 的高阶函数 / 闭包
// 外层函数接收配置参数，内层函数处理每个请求
func RateLimiter(rate float64, burst int) gin.HandlerFunc {
	bucket := newTokenBucket(rate, burst)

	// 返回中间件函数
	return func(c *gin.Context) {
		if !bucket.allow() {
			// 限流：返回 429 Too Many Requests
			// 【学习要点】HTTP 429 是专门为限流设计的状态码
			// Retry-After 头告诉客户端多久后重试
			c.Header("Retry-After", "1")
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded, please try again later",
			})
			// 【Go 知识点】c.Abort() 终止中间件链
			// 不调用 Abort 的话，后续的中间件和 Handler 还会执行
			c.Abort()
			return
		}

		// 放行：继续执行后续的中间件和 Handler
		// 【Go 知识点】c.Next() 调用下一个中间件/Handler
		// 类比 Express 的 next()
		c.Next()
	}
}

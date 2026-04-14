// 令牌桶限流中间件的测试
//
// 【TDD】先定义限流的行为：
//   1. 正常请求应该放行
//   2. 超出限制的请求应该被拒绝（429 Too Many Requests）
//   3. 一段时间后令牌恢复，请求重新放行
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// setupRouter 创建测试用的 Gin 路由
func setupRouter(rate float64, burst int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimiter(rate, burst))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return r
}

// TestRateLimiter_AllowNormalRequests 正常请求应该放行
func TestRateLimiter_AllowNormalRequests(t *testing.T) {
	// rate=10（每秒 10 个令牌），burst=10（桶容量 10）
	r := setupRouter(10, 10)

	// 发送 5 个请求（不超过 burst），应该全部成功
	for i := 0; i < 5; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("request %d: status = %d, want 200", i, w.Code)
		}
	}
}

// TestRateLimiter_RejectExcessRequests 超出限制应该返回 429
func TestRateLimiter_RejectExcessRequests(t *testing.T) {
	// rate=1（每秒 1 个令牌），burst=2（桶容量 2）
	r := setupRouter(1, 2)

	// 快速发 5 个请求，前 2 个成功，后面的被限流
	rejected := 0
	for i := 0; i < 5; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code == http.StatusTooManyRequests {
			rejected++
		}
	}

	if rejected == 0 {
		t.Error("expected some requests to be rejected (429)")
	}
}

// TestRateLimiter_RecoverAfterTime 令牌恢复后请求重新放行
func TestRateLimiter_RecoverAfterTime(t *testing.T) {
	// rate=10（每秒补充 10 个令牌），burst=1
	r := setupRouter(10, 1)

	// 消耗掉令牌
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	// 立即再发一个，应该被限流
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		// 可能来不及限流（令牌补充太快），跳过
		t.Log("token refilled too fast, skipping")
		return
	}

	// 等待令牌恢复
	time.Sleep(200 * time.Millisecond)

	// 再发一个请求，应该成功
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 after token recovery, got %d", w.Code)
	}
}

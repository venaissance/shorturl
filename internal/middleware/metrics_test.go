// Prometheus 指标中间件的测试
//
// 【测试策略】验证指标中间件是否正确记录请求计数和延迟
// 不需要启动 Prometheus 服务端，直接查询 Go 客户端的指标注册表
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

// setupMetricsRouter 创建带 Metrics 中间件的测试路由
func setupMetricsRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(MetricsMiddleware())
	r.GET("/test-metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

// TestMetricsMiddleware_CountsRequests 测试请求计数是否递增
func TestMetricsMiddleware_CountsRequests(t *testing.T) {
	r := setupMetricsRouter()

	// 发送 3 个请求
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test-metrics", nil)
		r.ServeHTTP(w, req)
	}

	// 查询计数器指标
	// 【Go 知识点】prometheus.DefaultGatherer 是全局指标收集器
	// Gather() 返回所有已注册指标的当前值
	metrics, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("Gather() error: %v", err)
	}

	// 查找 http_requests_total 指标
	found := false
	for _, mf := range metrics {
		if mf.GetName() == "http_requests_total" {
			found = true
			// 检查指标值
			for _, m := range mf.GetMetric() {
				// 找到 path="/test-metrics" 的指标
				if hasLabel(m.GetLabel(), "path", "/test-metrics") {
					count := m.GetCounter().GetValue()
					if count < 3 {
						t.Errorf("http_requests_total = %f, want >= 3", count)
					}
					t.Logf("http_requests_total = %f", count)
				}
			}
		}
	}
	if !found {
		t.Error("http_requests_total metric not found")
	}
}

// TestMetricsMiddleware_RecordsDuration 测试延迟直方图是否有记录
func TestMetricsMiddleware_RecordsDuration(t *testing.T) {
	r := setupMetricsRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test-metrics", nil)
	r.ServeHTTP(w, req)

	metrics, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("Gather() error: %v", err)
	}

	found := false
	for _, mf := range metrics {
		if mf.GetName() == "http_request_duration_seconds" {
			found = true
			for _, m := range mf.GetMetric() {
				if hasLabel(m.GetLabel(), "path", "/test-metrics") {
					count := m.GetHistogram().GetSampleCount()
					if count == 0 {
						t.Error("histogram sample count = 0, expected > 0")
					}
					t.Logf("histogram sample_count = %d, sample_sum = %f",
						count, m.GetHistogram().GetSampleSum())
				}
			}
		}
	}
	if !found {
		t.Error("http_request_duration_seconds metric not found")
	}
}

// hasLabel 检查指标标签列表中是否包含指定的键值对
func hasLabel(labels []*dto.LabelPair, name, value string) bool {
	for _, l := range labels {
		if l.GetName() == name && l.GetValue() == value {
			return true
		}
	}
	return false
}

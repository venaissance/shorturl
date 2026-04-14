// Package analytics 的测试文件
//
// 【测试策略】纯单元测试，不依赖外部服务（MySQL/Redis）
// Analytics 模块只用 Go 内置的 channel 和 sync.Map，所以可以完全本地测试
// 这也是微服务拆分的好处之一：每个模块可以独立测试
package analytics

import (
	"sync"
	"testing"
	"time"
)

// TestRecordClick_SingleEvent 测试单个点击事件记录
// 验证：发送一个事件后，统计数应该为 1
func TestRecordClick_SingleEvent(t *testing.T) {
	// 创建收集器，启动 1 个消费者协程
	collector := NewCollector(1)
	// 【Go 知识点】defer 确保测试结束后关闭收集器，释放 goroutine
	defer collector.Stop()

	// 发送一个点击事件
	collector.RecordClick(ClickEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "127.0.0.1",
		Timestamp: time.Now(),
	})

	// 等待消费者处理（channel 是异步的，需要等一下）
	// 【注意】生产环境不用 sleep，这里是测试的简化做法
	time.Sleep(50 * time.Millisecond)

	// 验证统计结果
	stats := collector.GetStats("abc123")
	if stats.TotalClicks != 1 {
		t.Errorf("TotalClicks = %d, want 1", stats.TotalClicks)
	}
}

// TestRecordClick_MultipleEvents 测试多个事件的计数累加
// 验证：发送 100 个相同短码的事件后，统计数应该为 100
func TestRecordClick_MultipleEvents(t *testing.T) {
	collector := NewCollector(2) // 2 个消费者并行处理
	defer collector.Stop()

	// 发送 100 个相同短码的事件
	for i := 0; i < 100; i++ {
		collector.RecordClick(ClickEvent{
			ShortCode: "multi01",
			IP:        "10.0.0.1",
			Timestamp: time.Now(),
		})
	}

	// 等待所有事件处理完
	time.Sleep(100 * time.Millisecond)

	stats := collector.GetStats("multi01")
	if stats.TotalClicks != 100 {
		t.Errorf("TotalClicks = %d, want 100", stats.TotalClicks)
	}
}

// TestRecordClick_DifferentCodes 测试不同短码的事件分别统计
// 验证：不同短码的点击互不影响
func TestRecordClick_DifferentCodes(t *testing.T) {
	collector := NewCollector(2)
	defer collector.Stop()

	// 发送不同短码的事件
	for i := 0; i < 10; i++ {
		collector.RecordClick(ClickEvent{ShortCode: "codeA", Timestamp: time.Now()})
	}
	for i := 0; i < 20; i++ {
		collector.RecordClick(ClickEvent{ShortCode: "codeB", Timestamp: time.Now()})
	}

	time.Sleep(100 * time.Millisecond)

	statsA := collector.GetStats("codeA")
	statsB := collector.GetStats("codeB")

	if statsA.TotalClicks != 10 {
		t.Errorf("codeA TotalClicks = %d, want 10", statsA.TotalClicks)
	}
	if statsB.TotalClicks != 20 {
		t.Errorf("codeB TotalClicks = %d, want 20", statsB.TotalClicks)
	}
}

// TestGetStats_NonExistent 测试查询不存在的短码
// 验证：不存在的短码应该返回 0 点击
func TestGetStats_NonExistent(t *testing.T) {
	collector := NewCollector(1)
	defer collector.Stop()

	stats := collector.GetStats("nonexist")
	if stats.TotalClicks != 0 {
		t.Errorf("TotalClicks = %d, want 0 for non-existent code", stats.TotalClicks)
	}
	if stats.ShortCode != "nonexist" {
		t.Errorf("ShortCode = %s, want nonexist", stats.ShortCode)
	}
}

// TestRecordClick_ConcurrentSafety 并发安全测试
// 验证：多个 goroutine 同时发送事件，计数不会丢失
// 【Go 知识点】并发测试是 Go 的重要测试场景
// Go 的 -race 参数可以检测数据竞争：go test -race ./...
func TestRecordClick_ConcurrentSafety(t *testing.T) {
	collector := NewCollector(4) // 4 个消费者
	defer collector.Stop()

	// 启动 10 个 goroutine，每个发送 100 个事件
	// 总计应该有 1000 个点击
	var wg sync.WaitGroup
	for g := 0; g < 10; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				collector.RecordClick(ClickEvent{
					ShortCode: "concurrent01",
					Timestamp: time.Now(),
				})
			}
		}()
	}

	// 等待所有发送者完成
	wg.Wait()
	// 再等消费者处理完
	time.Sleep(200 * time.Millisecond)

	stats := collector.GetStats("concurrent01")
	if stats.TotalClicks != 1000 {
		t.Errorf("TotalClicks = %d, want 1000 (concurrent safety issue)", stats.TotalClicks)
	}
}

// TestCollector_GracefulStop 测试优雅关闭
// 验证：Stop() 后不会 panic，之前的事件都已处理
func TestCollector_GracefulStop(t *testing.T) {
	collector := NewCollector(2)

	// 发送一些事件
	for i := 0; i < 50; i++ {
		collector.RecordClick(ClickEvent{ShortCode: "stop01", Timestamp: time.Now()})
	}

	// 优雅关闭（应该处理完剩余事件后退出）
	collector.Stop()

	// 关闭后查询统计（数据应该还在内存中）
	stats := collector.GetStats("stop01")
	if stats.TotalClicks != 50 {
		t.Errorf("TotalClicks = %d, want 50 after graceful stop", stats.TotalClicks)
	}
}

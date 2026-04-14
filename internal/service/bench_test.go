// 压测：对比 Redis 缓存 vs 纯 MySQL 的 Resolve 性能
//
// 运行方式：go test -bench=. -benchmem ./internal/service/
//
// 【Go 知识点】Go 内置 benchmark 框架
// 函数名以 Benchmark 开头，参数是 *testing.B
// b.N 由框架自动调整，直到结果稳定
// -benchmem 显示内存分配信息
package service

import (
	"testing"
)

// BenchmarkResolve_WithCache Redis 缓存命中时的性能
func BenchmarkResolve_WithCache(b *testing.B) {
	resetTable(&testing.T{})

	// 先创建一条短链接（会自动写入缓存）
	result, err := testService.Shorten("https://example.com/bench-cached")
	if err != nil {
		b.Fatal(err)
	}

	// 预热缓存
	testService.Resolve(result.ShortCode)

	// 【Go 知识点】b.ResetTimer() 重置计时器
	// 排除 setup 阶段的时间，只测量循环部分
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		testService.Resolve(result.ShortCode)
	}
}

// BenchmarkResolve_WithoutCache 无缓存直接查 MySQL
func BenchmarkResolve_WithoutCache(b *testing.B) {
	resetTable(&testing.T{})

	// 用无缓存的 Service 创建短链
	repo := testService.repo
	sf := testService.snowflake
	noCacheService := NewShortURLService(repo, nil, sf)

	result, err := noCacheService.Shorten("https://example.com/bench-nocache")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		noCacheService.Resolve(result.ShortCode)
	}
}

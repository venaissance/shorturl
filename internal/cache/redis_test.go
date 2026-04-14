// Package cache 的测试文件
//
// 【测试策略】连接真实 Redis 的集成测试
// 使用 DB 15（Redis 最后一个数据库）做测试，避免污染开发数据
package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	testCache  *ShortURLCache
	testClient *redis.Client
	ctx        = context.Background()
)

func TestMain(m *testing.M) {
	// 连接 Redis DB 15 用于测试
	testClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   15, // 用最后一个 DB 做测试
	})

	// 检查 Redis 是否可用
	if err := testClient.Ping(ctx).Err(); err != nil {
		panic("Redis not available: " + err.Error())
	}

	testCache = NewShortURLCache(testClient, 10*time.Minute)

	code := m.Run()

	// 清理测试数据
	testClient.FlushDB(ctx) // 清空 DB 15
	testClient.Close()
	os.Exit(code)
}

// 每个测试前清空 Redis
func resetRedis(t *testing.T) {
	t.Helper()
	testClient.FlushDB(ctx)
}

// TestSetAndGet 测试写入和读取缓存
func TestSetAndGet(t *testing.T) {
	resetRedis(t)

	// 写入缓存
	err := testCache.Set(ctx, "abc123", "https://example.com")
	if err != nil {
		t.Fatalf("Set() error: %v", err)
	}

	// 读取缓存
	url, found := testCache.Get(ctx, "abc123")
	if !found {
		t.Fatal("expected cache hit, got miss")
	}
	if url != "https://example.com" {
		t.Errorf("Get() = %s, want https://example.com", url)
	}
}

// TestGet_CacheMiss 测试缓存未命中
func TestGet_CacheMiss(t *testing.T) {
	resetRedis(t)

	_, found := testCache.Get(ctx, "nonexist")
	if found {
		t.Error("expected cache miss for non-existent key")
	}
}

// TestSetEmpty_PreventPenetration 测试空值缓存防穿透
// 【学习要点】缓存穿透：恶意请求不存在的 key，每次都打到 DB
// 解决方案：缓存空值，下次直接返回"不存在"
func TestSetEmpty_PreventPenetration(t *testing.T) {
	resetRedis(t)

	// 缓存空值
	err := testCache.SetEmpty(ctx, "notfound")
	if err != nil {
		t.Fatalf("SetEmpty() error: %v", err)
	}

	// 读取：应该命中，但值为空
	url, found := testCache.Get(ctx, "notfound")
	if !found {
		t.Fatal("expected cache hit for empty value")
	}
	if url != "" {
		t.Errorf("expected empty string, got %s", url)
	}
}

// TestDelete 测试删除缓存
func TestDelete(t *testing.T) {
	resetRedis(t)

	// 先写入
	testCache.Set(ctx, "del01", "https://delete-me.com")

	// 删除
	err := testCache.Delete(ctx, "del01")
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	// 确认已删除
	_, found := testCache.Get(ctx, "del01")
	if found {
		t.Error("expected cache miss after delete")
	}
}

// TestTTL_Expiration 测试缓存过期
func TestTTL_Expiration(t *testing.T) {
	// 创建一个 TTL 很短的缓存实例
	shortCache := NewShortURLCache(testClient, 100*time.Millisecond)

	resetRedis(t)

	shortCache.Set(ctx, "ttl01", "https://expire-soon.com")

	// 立即读取：应该命中
	_, found := shortCache.Get(ctx, "ttl01")
	if !found {
		t.Fatal("expected cache hit immediately after set")
	}

	// 等待过期（TTL + jitter 最多 120ms）
	time.Sleep(200 * time.Millisecond)

	// 再次读取：应该已过期
	_, found = shortCache.Get(ctx, "ttl01")
	if found {
		t.Error("expected cache miss after TTL expiration")
	}
}

// TestCacheKey_Format 测试缓存键格式
func TestCacheKey_Format(t *testing.T) {
	key := cacheKey("abc123")
	expected := "short:abc123"
	if key != expected {
		t.Errorf("cacheKey() = %s, want %s", key, expected)
	}
}

// Package service 的测试文件
//
// 【测试策略】Service 层集成测试，连接真实 MySQL + Redis
// Phase 2 测试覆盖：Snowflake ID、Redis 缓存、幂等性、过期检查
package service

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/user/shorturl/internal/cache"
	"github.com/user/shorturl/internal/model"
	"github.com/user/shorturl/internal/repository"
	"github.com/user/shorturl/internal/util"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	testDB      *gorm.DB
	testService *ShortURLService
	testRedis   *redis.Client
)

func TestMain(m *testing.M) {
	dsn := "root:root123@tcp(localhost:3306)/shorturl_test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to connect test database: %v", err)
	}
	testDB = db
	testDB.AutoMigrate(&model.ShortURL{})

	// Redis 测试连接
	testRedis = redis.NewClient(&redis.Options{Addr: "localhost:6379", DB: 15})
	testCache := cache.NewShortURLCache(testRedis, 10*time.Minute)

	// Snowflake ID 生成器
	sf, _ := util.NewSnowflake(1)

	repo := repository.NewShortURLRepository(testDB)
	testService = NewShortURLService(repo, testCache, sf)

	code := m.Run()
	testDB.Exec("DROP TABLE IF EXISTS short_urls")
	testRedis.FlushDB(context.Background())
	testRedis.Close()
	os.Exit(code)
}

func resetTable(t *testing.T) {
	t.Helper()
	testDB.Exec("TRUNCATE TABLE short_urls")
	testRedis.FlushDB(context.Background())
}

// TestShorten_Success 测试正常创建短链接（Phase 2：Snowflake ID）
func TestShorten_Success(t *testing.T) {
	resetTable(t)

	result, err := testService.Shorten("https://example.com/long-url")
	if err != nil {
		t.Fatalf("Shorten() error: %v", err)
	}
	if result.ShortCode == "" {
		t.Error("expected non-empty short_code")
	}
	// Phase 2: ID 应该是 Snowflake 生成的大数（不再是 1, 2, 3...）
	if result.ID < 1000 {
		t.Errorf("expected Snowflake ID (large number), got %d", result.ID)
	}
	t.Logf("Created: ID=%d, ShortCode=%s", result.ID, result.ShortCode)
}

// TestShorten_Idempotent 幂等性测试
func TestShorten_Idempotent(t *testing.T) {
	resetTable(t)
	url := "https://example.com/idempotent"
	first, _ := testService.Shorten(url)
	second, _ := testService.Shorten(url)
	if first.ShortCode != second.ShortCode {
		t.Errorf("idempotency broken: %s vs %s", first.ShortCode, second.ShortCode)
	}
}

// TestShorten_DifferentURLs 不同 URL 不同短码
func TestShorten_DifferentURLs(t *testing.T) {
	resetTable(t)
	first, _ := testService.Shorten("https://example.com/page-1")
	second, _ := testService.Shorten("https://example.com/page-2")
	if first.ShortCode == second.ShortCode {
		t.Errorf("different URLs got same short_code: %s", first.ShortCode)
	}
}

// TestResolve_CacheHit 测试缓存命中
// 【学习要点】第一次 Resolve 是 cache miss + DB 查询 + 回填缓存
// 第二次 Resolve 直接从 Redis 返回（cache hit），不查 DB
func TestResolve_CacheHit(t *testing.T) {
	resetTable(t)

	created, _ := testService.Shorten("https://example.com/cache-test")

	// 第一次 Resolve（cache miss → DB → 回填缓存）
	url1, err := testService.Resolve(created.ShortCode)
	if err != nil {
		t.Fatalf("first Resolve() error: %v", err)
	}

	// 第二次 Resolve（cache hit，直接返回）
	url2, err := testService.Resolve(created.ShortCode)
	if err != nil {
		t.Fatalf("second Resolve() error: %v", err)
	}

	if url1 != url2 || url1 != "https://example.com/cache-test" {
		t.Errorf("Resolve() results inconsistent: %s vs %s", url1, url2)
	}

	// 验证 Redis 中确实有缓存
	val, err := testRedis.Get(context.Background(), "short:"+created.ShortCode).Result()
	if err != nil {
		t.Fatalf("Redis GET error: %v", err)
	}
	if val != "https://example.com/cache-test" {
		t.Errorf("Redis cached value = %s, want https://example.com/cache-test", val)
	}
}

// TestResolve_NotFound 测试不存在的短码
func TestResolve_NotFound(t *testing.T) {
	resetTable(t)
	_, err := testService.Resolve("nonexist")
	if err == nil {
		t.Error("expected error for non-existent short_code")
	}
}

// TestResolve_CachePenetrationProtection 测试缓存穿透防护
// 查询不存在的短码后，应该缓存空值，下次直接返回不查 DB
func TestResolve_CachePenetrationProtection(t *testing.T) {
	resetTable(t)

	// 查询不存在的短码
	testService.Resolve("fake123")

	// 验证 Redis 中缓存了空值
	val, err := testRedis.Get(context.Background(), "short:fake123").Result()
	if err != nil {
		t.Fatalf("expected empty value cached, got error: %v", err)
	}
	if val != "" {
		t.Errorf("expected empty cached value, got: %s", val)
	}
}

// TestResolve_Expired 测试过期短链
func TestResolve_Expired(t *testing.T) {
	resetTable(t)
	pastTime := time.Now().Add(-1 * time.Hour)
	testDB.Create(&model.ShortURL{
		ID: 999999, ShortCode: "exp001",
		OriginalURL: "https://expired.com", ExpiresAt: &pastTime,
	})

	_, err := testService.Resolve("exp001")
	if err == nil {
		t.Error("expected error for expired short URL")
	}
}

// Package cache Redis 缓存层
//
// 【架构知识】Cache-Aside（旁路缓存）模式
// 这是最常用的缓存策略，读写流程如下：
//
// 读流程：
//   1. 先查 Redis → 命中则直接返回（cache hit）
//   2. Redis 没有 → 查 MySQL → 写入 Redis → 返回（cache miss）
//
// 写流程（创建/更新短链接时）：
//   1. 写入 MySQL
//   2. 写入 Redis（或者删除 Redis 让下次读时重建）
//
// 【学习要点】为什么不用 Write-Through（写穿透）？
// Write-Through 每次写都同时写 DB 和缓存，保证强一致性
// 但短链接场景是"写少读多"（创建一次，跳转千万次）
// Cache-Aside 更灵活：缓存只存热点数据，冷数据不占 Redis 内存
//
// 【学习要点】缓存三大问题
//   缓存穿透：查询不存在的 key → 请求穿透到 DB
//     解决：缓存空值（本项目使用）或布隆过滤器
//   缓存击穿：热点 key 过期瞬间大量请求打到 DB
//     解决：互斥锁（singleflight）或永不过期
//   缓存雪崩：大量 key 同时过期 → DB 瞬间压力
//     解决：过期时间加随机偏移
package cache

import (
	"context"
	"log"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

// ShortURLCache Redis 缓存管理器
type ShortURLCache struct {
	client *redis.Client // Redis 客户端实例
	ttl    time.Duration // 缓存过期时间（TTL = Time To Live）
}

// NewShortURLCache 创建缓存实例
// 【Go 知识点】context.Context 是 Go 的上下文传递机制
// 用于控制超时、取消、传递请求级别的数据
// 类比前端：类似 React Context 或 AbortController
func NewShortURLCache(client *redis.Client, ttl time.Duration) *ShortURLCache {
	return &ShortURLCache{
		client: client,
		ttl:    ttl,
	}
}

// cacheKey 生成缓存键
// 统一前缀 "short:" 避免和其他业务的 key 冲突
func cacheKey(shortCode string) string {
	return "short:" + shortCode
}

// Get 从缓存获取原始 URL
// 返回值：(url, found)
//   - found=true, url 有值 → 缓存命中
//   - found=true, url="" → 缓存了空值（该短码不存在，防止缓存穿透）
//   - found=false → 缓存未命中，需要查数据库
func (c *ShortURLCache) Get(ctx context.Context, shortCode string) (string, bool) {
	key := cacheKey(shortCode)

	// Redis GET 命令
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		// redis.Nil 表示 key 不存在（cache miss）
		return "", false
	}
	if err != nil {
		// Redis 故障时降级：当缓存不存在，走数据库
		// 【学习要点】缓存层故障不应该阻塞服务
		// 缓存是加速层，不是必要层，挂了就降级到 DB
		log.Printf("[Cache] Redis GET error: %v", err)
		return "", false
	}

	return val, true
}

// Set 写入缓存
// 【学习要点】TTL 加随机偏移防止缓存雪崩
// 如果所有 key 设置相同的过期时间，它们会同时过期
// 同时过期 → 大量请求同时打到 DB → DB 可能崩溃
// 加随机偏移（±20%）让过期时间分散开
func (c *ShortURLCache) Set(ctx context.Context, shortCode, originalURL string) error {
	key := cacheKey(shortCode)

	// 基础 TTL + 随机偏移（0 ~ 20% 的 TTL）
	jitter := time.Duration(rand.Int63n(int64(c.ttl) / 5))
	expiration := c.ttl + jitter

	return c.client.Set(ctx, key, originalURL, expiration).Err()
}

// SetEmpty 缓存空值（防止缓存穿透）
// 当查询一个不存在的短码时，也在 Redis 中存一条空记录
// 下次查同样的短码就直接返回"不存在"，不用再查数据库
// 空值用较短的过期时间（1 分钟），避免占用太多内存
func (c *ShortURLCache) SetEmpty(ctx context.Context, shortCode string) error {
	key := cacheKey(shortCode)
	return c.client.Set(ctx, key, "", 1*time.Minute).Err()
}

// Delete 删除缓存（短链接更新或删除时调用）
func (c *ShortURLCache) Delete(ctx context.Context, shortCode string) error {
	key := cacheKey(shortCode)
	return c.client.Del(ctx, key).Err()
}

// InitRedis 初始化 Redis 连接
func InitRedis(addr, password string, db int) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,     // Redis 地址，如 "localhost:6379"
		Password: password, // 密码，空字符串表示无密码
		DB:       db,       // 数据库编号（Redis 有 16 个数据库，0-15）
		// 【学习要点】Redis 连接池参数（和 MySQL 连接池类似）
		PoolSize:     100,              // 最大连接数
		MinIdleConns: 10,               // 最小空闲连接数
		ReadTimeout:  3 * time.Second,  // 读超时
		WriteTimeout: 3 * time.Second,  // 写超时
	})

	// 测试连接
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Redis connected successfully")
	return client
}

// Package service 业务逻辑层
// 【架构知识】Service 层处理业务规则，协调 Repository、Cache 和工具函数
// 分层架构：Handler(HTTP) → Service(业务逻辑) → Repository(数据库) + Cache(Redis)
package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/user/shorturl/internal/analytics"
	"github.com/user/shorturl/internal/cache"
	"github.com/user/shorturl/internal/model"
	"github.com/user/shorturl/internal/repository"
	"github.com/user/shorturl/internal/util"
	"gorm.io/gorm"
)

// ShortURLService 短链接业务逻辑
type ShortURLService struct {
	repo      *repository.ShortURLRepository // 数据访问层
	cache     *cache.ShortURLCache           // Redis 缓存层（Phase 2 新增）
	snowflake *util.Snowflake                // 分布式 ID 生成器（Phase 2 新增）
	collector *analytics.Collector           // 点击事件收集器（Phase 3 新增）
}

// NewShortURLService 创建 Service 实例
// 【Go 知识点】依赖注入：Service 不自己创建依赖，而是通过参数传入
// Phase 2 新增了 cache 和 snowflake 两个依赖
// Phase 3 新增了 collector（点击事件收集器），可以为 nil（向后兼容）
func NewShortURLService(repo *repository.ShortURLRepository, cache *cache.ShortURLCache, sf *util.Snowflake, opts ...Option) *ShortURLService {
	svc := &ShortURLService{
		repo:      repo,
		cache:     cache,
		snowflake: sf,
	}
	// 【Go 知识点】可变参数 + Option 模式
	// opts ...Option 表示可以传 0 到多个 Option
	// 这样新增参数时不需要修改已有的调用代码（向后兼容）
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

// Option 函数式选项，用于配置 ShortURLService 的可选依赖
// 【Go 知识点】函数类型可以像值一样传递
// 这是 Go 社区流行的 Functional Options 模式
type Option func(*ShortURLService)

// WithCollector 注入点击事件收集器（Phase 3 新增）
func WithCollector(c *analytics.Collector) Option {
	return func(s *ShortURLService) {
		s.collector = c
	}
}

// GetCollector 获取收集器实例（供 Handler 层调用查询统计）
func (s *ShortURLService) GetCollector() *analytics.Collector {
	return s.collector
}

// Shorten 核心业务：将长链接转为短链接
//
// Phase 2 改进（对比 Phase 1）：
//   - Phase 1: INSERT(临时短码) → Base62(自增ID) → UPDATE(正式短码) = 2 次 DB 操作
//   - Phase 2: Snowflake生成ID → Base62(ID) → INSERT(正式短码) = 1 次 DB 操作 ✅
//   - 新增：创建成功后写入 Redis 缓存
func (s *ShortURLService) Shorten(originalURL string) (*model.ShortURL, error) {
	ctx := context.Background()

	// Step 1: 检查是否已存在（幂等性保证）
	existing, err := s.repo.FindByOriginalURL(originalURL)
	if err == nil && existing != nil {
		log.Printf("[Shorten] URL already exists, short_code=%s", existing.ShortCode)
		return existing, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Step 2: 用 Snowflake 生成全局唯一 ID，再 Base62 编码为短码
	// 【学习要点】对比 Phase 1 的改进：
	//   Phase 1: 依赖 MySQL 自增 ID → 需要两次 DB 操作
	//   Phase 2: Snowflake 在应用层生成 ID → 一次 INSERT 搞定
	//   额外好处：ID 不可预测（包含时间戳+机器ID+序列号）
	id := s.snowflake.Generate()
	shortCode := util.Encode(id)

	shortURL := &model.ShortURL{
		ID:          id,
		ShortCode:   shortCode,
		OriginalURL: originalURL,
	}

	// Step 3: 一次 INSERT 写入数据库（不再需要 UPDATE）
	if err := s.repo.Create(shortURL); err != nil {
		return nil, err
	}

	// Step 4: 写入 Redis 缓存（异步写，失败不影响主流程）
	// 【学习要点】缓存写入失败不应该导致创建失败
	// 最差情况：缓存没写入，下次读时 cache miss 再回填
	if s.cache != nil {
		if err := s.cache.Set(ctx, shortCode, originalURL); err != nil {
			log.Printf("[Shorten] cache set failed (non-critical): %v", err)
		}
	}

	log.Printf("[Shorten] Created: %s → %s", shortCode, originalURL)
	return shortURL, nil
}

// Resolve 核心业务：根据短码查找原始 URL
//
// Phase 2 改进：加入 Redis 缓存，读流程变为：
//   1. 先查 Redis → 命中则直接返回（毫秒级响应）
//   2. Redis 没有 → 查 MySQL → 回填 Redis → 返回
//   3. MySQL 也没有 → 缓存空值（防穿透）→ 返回 404
//
// 【学习要点】这就是 Cache-Aside 读流程
// 热点短链接的跳转延迟从 ~5ms（MySQL）降到 ~0.5ms（Redis）
func (s *ShortURLService) Resolve(shortCode string) (string, error) {
	ctx := context.Background()

	// Step 1: 先查 Redis 缓存
	if s.cache != nil {
		url, found := s.cache.Get(ctx, shortCode)
		if found {
			if url == "" {
				// 空值缓存命中 → 该短码确定不存在（防穿透）
				return "", errors.New("short URL not found")
			}
			// 缓存命中 → 直接返回，不查数据库
			return url, nil
		}
		// cache miss → 继续查数据库
	}

	// Step 2: 查 MySQL 数据库
	shortURL, err := s.repo.FindByShortCode(shortCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 数据库也没有 → 缓存空值防穿透
			if s.cache != nil {
				s.cache.SetEmpty(ctx, shortCode)
			}
			return "", errors.New("short URL not found")
		}
		return "", err
	}

	// 检查过期
	if shortURL.IsExpired() {
		return "", errors.New("short URL has expired")
	}

	// Step 3: 回填 Redis 缓存（下次直接命中）
	if s.cache != nil {
		if err := s.cache.Set(ctx, shortCode, shortURL.OriginalURL); err != nil {
			log.Printf("[Resolve] cache set failed (non-critical): %v", err)
		}
	}

	return shortURL.OriginalURL, nil
}

// RecordClick 记录点击事件（Phase 3 新增）
// 【学习要点】这个方法由 Handler 在跳转时调用
// 传入请求上下文信息（IP、UA、Referer）用于统计分析
func (s *ShortURLService) RecordClick(shortCode, ip, userAgent, referer string) {
	if s.collector == nil {
		return // 没有注入收集器则跳过（向后兼容）
	}
	// 【架构知识】异步发送，不阻塞跳转响应
	// collector.RecordClick 内部使用 select+default，即使 channel 满了也不阻塞
	s.collector.RecordClick(analytics.ClickEvent{
		ShortCode: shortCode,
		UserAgent: userAgent,
		Referer:   referer,
		IP:        ip,
		Timestamp: time.Now(),
	})
}

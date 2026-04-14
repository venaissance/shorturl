# Phase 2 学习笔记：缓存 + 高并发优化

## Phase 1 留下的问题

Phase 1 完成了一个能用的单体 MVP，但在"真实流量"面前有明显短板：

1. **每次跳转都查 MySQL**：短链接是"写一次、读千万次"的场景，每次 302 跳转都走磁盘查询，延迟高且 DB 容易成为瓶颈。
2. **ID 生成依赖数据库**：自增 ID 需要先 INSERT 再 UPDATE，两次 DB 操作；而且 ID 可预测、分布式部署会冲突。
3. **没有任何流量保护**：如果某条短链被分享到社交媒体，瞬间的访问量可以直接把服务打挂。

Phase 2 的目标就是逐一解决这三个问题：用 Redis 做缓存层（问题 1）、用 Snowflake 替换自增 ID（问题 2）、用令牌桶做限流（问题 3）。

---

## 目录

- [一、Snowflake 分布式 ID 生成器](#一snowflake-分布式-id-生成器)
- [二、Redis 缓存](#二redis-缓存)
- [三、令牌桶限流中间件](#三令牌桶限流中间件)
- [四、Go 并发基础](#四go-并发基础)
- [五、Go Benchmark 压测框架](#五go-benchmark-压测框架)
- [六、API 示例](#六api-示例)
- [七、Phase 1 → Phase 2 改进总结](#七phase-1--phase-2-改进总结)
- [八、Phase 2 的不足和 Phase 3 方向](#八phase-2-的不足和-phase-3-方向)

---

## 一、Snowflake 分布式 ID 生成器

### 为什么替换 MySQL 自增 ID？

Phase 1 用自增 ID 有三个问题：
1. **两次数据库操作**：先 INSERT（拿到自增 ID）→ Base62 编码 → UPDATE（写入短码）
2. **ID 可预测**：自增 ID 从 1 开始，攻击者可以遍历所有短链接
3. **分布式冲突**：多台 MySQL 实例的自增 ID 会重复

Snowflake 在应用层生成 ID，一次 INSERT 搞定，不依赖数据库。

### 64 位 ID 结构图

**【学习要点】Snowflake ID 就像一个精心设计的"数字身份证号"**

身份证号的结构是：地区码 + 出生日期 + 顺序码 + 校验码，每段有不同含义。Snowflake ID 也一样，64 位被精确分配给不同用途：

```
┌──────────────────────────────────────────────────────────────────┐
│                        64 位 Snowflake ID                         │
├───┬──────────────────────────┬────────────┬──────────────────────┤
│ 0 │      41 位时间戳          │ 10位机器ID  │    12 位序列号        │
│   │   (毫秒级，可用 69 年)    │ (0-1023)   │    (0-4095)          │
├───┼──────────────────────────┼────────────┼──────────────────────┤
│ 1 │          41              │    10      │        12            │
└───┴──────────────────────────┴────────────┴──────────────────────┘

与身份证号类比：
  身份证:  110101    19900315    001     X
           地区码    出生日期    顺序码   校验码
           ↓         ↓          ↓        ↓
  雪花ID:  机器ID    时间戳      序列号   (无校验位)
           哪台机器   什么时候     第几个
```

| 部分 | 位数 | 范围 | 作用 | 身份证类比 |
|------|------|------|------|-----------|
| 符号位 | 1 | 固定 0 | 保证 ID 为正数 | - |
| 时间戳 | 41 | 约 69 年 | 保证趋势递增（对 B+ 树友好） | 出生日期（按时间排列） |
| 机器 ID | 10 | 0-1023 | 区分不同实例，避免冲突 | 地区码（按地区区分） |
| 序列号 | 12 | 0-4095 | 同一毫秒内区分不同 ID | 顺序码（同地区同天区分） |

**理论性能**：单机每秒 4,096,000 个 ID（4096 x 1000ms）。

### 自定义纪元（Epoch）

```go
epoch int64 = 1704067200000 // 2024-01-01 00:00:00 UTC
```

**【学习要点】为什么不用 Unix 纪元（1970 年）？**

不用 Unix 纪元（1970 年），而是用 2024 年作为起点。41 位时间戳从 2024 年开始，可以用到 2093 年。如果从 1970 年开始，41 位到 2039 年就溢出了。这就像身份证如果只留 2 位年份（"千年虫"问题），2000 年就出问题了。

### 核心生成逻辑

```go
func (s *Snowflake) Generate() uint64 {
    s.mu.Lock()         // 加互斥锁，保证同一时刻只有一个 goroutine 生成 ID
    defer s.mu.Unlock() // 函数返回前自动解锁（类比 JS 的 finally）

    now := time.Now().UnixMilli() - epoch  // 当前时间相对于自定义纪元的偏移

    if now == s.timestamp {
        // 同一毫秒内：序列号 +1
        // 【Go 知识点】& 按位与运算：sequence & 4095 等价于 sequence % 4096，位运算更快
        s.sequence = (s.sequence + 1) & maxSequence
        if s.sequence == 0 {
            // 序列号溢出（4096 个用完了），自旋等待到下一毫秒
            for now <= s.timestamp {
                now = time.Now().UnixMilli() - epoch
            }
        }
    } else {
        s.sequence = 0  // 新的毫秒，序列号归零
    }

    s.timestamp = now

    // 拼接各部分：时间戳左移22位 | 机器ID左移12位 | 序列号
    // 【Go 知识点】| 是按位或运算，将各部分放到 64 位中的正确位置
    // 实际代码用常量 timestampShift=22, workerIDShift=12，这里展开写方便理解
    return uint64(now<<timestampShift) | uint64(s.workerID<<workerIDShift) | uint64(s.sequence)
}
```

**拼接原理图**（以时间戳=100, 机器ID=5, 序列号=3 为例）：

```
时间戳 100  左移 22 位:  00...0 1100100 0000000000 000000000000
机器ID   5  左移 12 位:  00...0 0000000 0000000101 000000000000
序列号   3            :  00...0 0000000 0000000000 000000000011
                        ─────────────────────────────────────
按位或 (|) 合并        :  00...0 1100100 0000000101 000000000011
                         ↑ 时间戳区域   ↑ 机器ID    ↑ 序列号
```

### 位运算速查（前端工程师补课）

| 运算 | Go 语法 | JS 等价 | 含义 |
|------|---------|---------|------|
| 左移 | `x << n` | `x << n` | x 乘以 2^n |
| 按位或 | `x \| y` | `x \| y` | 合并两个数的位 |
| 按位与 | `x & y` | `x & y` | 取公共位 |
| 取模优化 | `x & (2^n - 1)` | 同 | 等价于 `x % 2^n`，但更快 |

### Snowflake 的权衡

| 优点 | 缺点 |
|------|------|
| 不依赖数据库 | 依赖机器时钟（NTP 回拨会导致 ID 重复） |
| 高性能（纯内存计算） | 需要分配 workerID（运维负担） |
| 趋势递增（B+ 树友好） | 不同机器生成的 ID 不严格递增 |
| 全局唯一 | ID 中嵌入了时间戳（可推算生成时间） |

### 前端类比：ID 生成方案对比

| 方案 | 前端等价 | 特点 |
|------|---------|------|
| MySQL 自增 | 数据库 auto_increment | 简单，但需要数据库参与 |
| UUID v4 | `crypto.randomUUID()` | 随机，无序，索引性能差 |
| Snowflake | 无直接等价 | 有序 + 唯一 + 高性能 |
| ULID | `ulid()` (npm包) | 类似 Snowflake 思想，前端可用 |

---

## 二、Redis 缓存

### 前端工程师的困惑：后端为什么还要自己建缓存？

前端天然有浏览器帮你管缓存（HTTP Cache-Control、ETag、localStorage、Service Worker），你从来不用操心"请求到了服务器之后怎么加速"。但后端没有"浏览器"这一层。每个请求到达后端都是裸的 —— 不带 304、没有 disk cache、也没有 memory cache。数据全在 MySQL 磁盘上，每次都走磁盘 IO 拿数据。

Redis 就是后端给自己造的"浏览器缓存"：一个纯内存的 KV 存储，读写延迟在微秒级（MySQL 是毫秒级）。它不是"必须有"，而是"有了之后快很多" —— 和浏览器缓存的定位完全一样。

| 层次 | 前端世界 | 后端世界 |
|------|---------|---------|
| 内存缓存 | 变量 / React state / Vuex store | Redis / Memcached |
| 持久缓存 | localStorage / IndexedDB | 无直接等价（Redis 可持久化但一般当内存用） |
| 持久存储 | 后端 API（远端数据库） | MySQL / PostgreSQL |
| 缓存失效 | Cache-Control / ETag / SWR | TTL / 主动删除 / Cache-Aside 模式 |

### Cache-Aside（旁路缓存）模式

这是最常用的缓存策略，核心思想：缓存是数据库的"加速层"，不是"必要层"。

**【学习要点】前端类比**：Cache-Aside 就像浏览器缓存。浏览器先检查本地缓存（localStorage/memory），没有才发网络请求（fetch API），请求回来后存入缓存。Redis 就是后端的"浏览器缓存"。

### 读流程（ASCII 图）

```
                           ┌──────────────┐
                           │  客户端请求   │
                           │ GET /:code   │
                           └──────┬───────┘
                                  │
                           ┌──────▼───────┐
                           │  查 Redis    │
                           │ GET short:xx │
                           └──────┬───────┘
                                  │
                        ┌─────────┴─────────┐
                        │                   │
                  Cache Hit             Cache Miss
                  (~0.5ms)                  │
                        │            ┌──────▼───────┐
                        │            │  查 MySQL    │
                        │            │ SELECT ...   │
                        │            └──────┬───────┘
                        │                   │
                        │          ┌────────┴────────┐
                        │          │                 │
                        │       找到记录          未找到
                        │          │                 │
                        │   ┌──────▼───────┐  ┌─────▼──────┐
                        │   │ 回填 Redis   │  │ 缓存空值   │
                        │   │ SET short:xx │  │ SET "" 1m  │
                        │   └──────┬───────┘  └─────┬──────┘
                        │          │                 │
                  ┌─────▼──────────▼─┐        ┌─────▼──────┐
                  │   返回原始 URL    │        │  返回 404  │
                  │   302 重定向     │        │            │
                  └──────────────────┘        └────────────┘
```

对应代码（`service/short_url.go` 的 `Resolve` 方法）：

```go
// Step 1: 先查 Redis
url, found := s.cache.Get(ctx, shortCode)
if found {
    if url == "" {
        return "", errors.New("not found")  // 空值缓存命中（防穿透）
    }
    return url, nil  // 缓存命中，不查数据库
}

// Step 2: 查 MySQL
shortURL, err := s.repo.FindByShortCode(shortCode)
// ...

// Step 3: 回填 Redis
s.cache.Set(ctx, shortCode, shortURL.OriginalURL)
```

### 写流程

```
创建短链接 → 写 MySQL (主流程) → 写 Redis (非关键路径，失败可忽略)
```

**【学习要点】关键设计**：缓存写入失败不应导致创建失败。最差情况是下次读时 cache miss，再从 DB 回填。

```go
// 缓存写入失败只打日志，不影响主流程
if err := s.cache.Set(ctx, shortCode, originalURL); err != nil {
    log.Printf("[Shorten] cache set failed (non-critical): %v", err)
}
```

### 缓存三大问题详解

#### 1. 缓存穿透（Cache Penetration）

```
                     恶意请求
                   /abc /xyz /999 ...（全是不存在的短码）
                        │
                   ┌────▼────┐
                   │  Redis  │ ← 全部 Miss
                   └────┬────┘
                        │ 全部穿透
                   ┌────▼────┐
                   │  MySQL  │ ← 被大量无效查询打爆
                   └─────────┘
```

**问题**：查询不存在的 key，每次都穿透到 DB。恶意攻击者可以大量请求不存在的短码。

**解决方案：缓存空值**（本项目使用）

```go
// 数据库也没有 → 缓存一个空字符串，TTL 较短（1 分钟）
func (c *ShortURLCache) SetEmpty(ctx context.Context, shortCode string) error {
    return c.client.Set(ctx, cacheKey(shortCode), "", 1*time.Minute).Err()
}

// 读取时判断：空字符串表示"确认不存在"
url, found := cache.Get(ctx, shortCode)
if found && url == "" {
    // 空值缓存命中 → 不查数据库，直接返回 404
}
```

空值用较短的 TTL（1 分钟），避免占用过多内存。

**其他方案**：布隆过滤器（Bloom Filter）—— 一个概率型数据结构，能快速判断"一定不存在"或"可能存在"。类比前端的 `Set.has()`，但更省内存（用位数组实现）。

#### 2. 缓存击穿（Cache Breakdown）

```
                   热点短链过期的瞬间
                        │
            ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
            │req│ │req│ │req│ │req│ │req│  ← 1000 个并发请求
            └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘
              └──────┴──────┴──────┴──────┘
                          │
                   ┌──────▼──────┐
                   │   Redis     │ ← 刚好过期，全部 Miss
                   └──────┬──────┘
                          │ 1000 个请求同时打到 DB
                   ┌──────▼──────┐
                   │   MySQL     │ ← 可能被瞬间打爆
                   └─────────────┘
```

**问题**：热点 key 过期的瞬间，大量请求同时打到 DB。

**解决方案**（本项目未实现，了解即可）：
- **互斥锁（singleflight）**：只让一个请求查 DB，其他请求等待结果。类比前端：多个组件同时请求同一个 API 时，可以用 `Promise` 去重，只发一个请求。
- **永不过期 + 后台更新**：缓存不设过期，后台异步刷新。

#### 3. 缓存雪崩（Cache Avalanche）

```
   时刻 T：大量 key 同时过期
   ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
   │key│ │key│ │key│ │key│ │key│ │key│ │key│ │key│  ← 全部同时过期
   └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘
     └──────┴──────┴──────┴──────┴──────┴──────┴──────┘
                              │
                       ┌──────▼──────┐
                       │   MySQL     │ ← 瞬间大量请求，DB 崩溃
                       └─────────────┘
```

**问题**：大量 key 同时过期 → 瞬间大量请求打到 DB → DB 崩溃。

**解决方案：TTL 加随机偏移（jitter）**

```go
func (c *ShortURLCache) Set(ctx context.Context, shortCode, originalURL string) error {
    // 基础 TTL + 随机偏移（0 ~ 20% 的 TTL）
    jitter := time.Duration(rand.Int63n(int64(c.ttl) / 5))
    expiration := c.ttl + jitter
    return c.client.Set(ctx, key, originalURL, expiration).Err()
}
```

如果基础 TTL 是 1 小时，实际过期时间在 60~72 分钟之间随机分布，避免集中过期。

**前端类比**：类似 SWR（stale-while-revalidate）的缓存策略。不是所有缓存同时失效，而是分散过期时间。

### 缓存三大问题速查表

| 问题 | 触发条件 | 后果 | 解决方案 | 本项目实现 |
|------|---------|------|---------|-----------|
| 穿透 | 查询不存在的 key | DB 被无效查询打爆 | 缓存空值 / 布隆过滤器 | 缓存空值（1min TTL） |
| 击穿 | 热点 key 过期 | 大量请求瞬间打到 DB | singleflight / 永不过期 | 未实现 |
| 雪崩 | 大量 key 同时过期 | DB 瞬间负载暴增 | TTL 随机偏移 | 20% jitter |

### Redis 连接池配置

```go
client := redis.NewClient(&redis.Options{
    Addr:         "localhost:6379",
    PoolSize:     100,             // 最大连接数
    MinIdleConns: 10,              // 最小空闲连接
    ReadTimeout:  3 * time.Second, // 读超时
    WriteTimeout: 3 * time.Second, // 写超时
})
```

| 参数 | 含义 | 类比 |
|------|------|------|
| PoolSize | 最大连接数 | 类似浏览器对同一域名的最大并发连接数（6个） |
| MinIdleConns | 最小空闲连接 | 预热连接，避免冷启动 |
| ReadTimeout | 读超时 | 类似 fetch 的 AbortController timeout |
| WriteTimeout | 写超时 | 同上 |

### 缓存降级策略

**【学习要点】** Redis 故障时不应阻塞服务，降级到直接查 DB。缓存是"加速层"不是"必要层"。

```go
val, err := c.client.Get(ctx, key).Result()
if err != nil {
    log.Printf("[Cache] Redis GET error: %v", err)
    return "", false  // 当作 cache miss，走数据库
}
```

前端类比：类似 Service Worker 缓存失败时 fallback 到网络请求。

---

## 三、令牌桶限流中间件

### 三种限流算法对比

```
令牌桶 (Token Bucket)           漏桶 (Leaky Bucket)          滑动窗口 (Sliding Window)
┌─────────────┐               ┌─────────────┐              ┌─────────────────────┐
│  ○ ○ ○ ○ ○  │ ← 令牌        │  请求 请求   │ ← 请求入桶    │ [1s][2s][3s][4s][5s] │
│  ○ ○ ○      │               │  请求 请求   │              │  3   2   5   1   4   │ ← 计数
│  ○           │               │  请求       │              └─────────────────────┘
└──────┬──────┘               └──────┬──────┘                        │
       │                             │                        统计窗口内总数
  固定速率放入                    固定速率漏出                  超过阈值则拒绝
  请求来了取一个                  桶满则拒绝
       │                             │
  允许突发！                    严格匀速！
```

| 算法 | 原理 | 突发流量 | 实现复杂度 | 典型应用 |
|------|------|---------|-----------|---------|
| **令牌桶** | 固定速率放令牌，请求消耗令牌 | 允许（桶有多少就能处理多少） | 中 | API 网关、Nginx、Go rate.Limiter |
| **漏桶** | 请求入桶，固定速率出桶 | 不允许（严格匀速） | 低 | 消息队列消费限速 |
| **滑动窗口** | 统计过去 N 秒请求数 | 部分允许 | 高 | Redis + Lua 分布式限流 |

**【学习要点】为什么短链接服务选令牌桶？**

短链接跳转是突发读场景：某个短链被分享到社交媒体后，瞬间会有大量访问。令牌桶允许突发流量（burst），比漏桶更适合。

**前端类比与本质区别**：令牌桶表面上类似 lodash 的 `throttle`，但目的完全不同：

| | 前端 debounce/throttle | 后端限流 |
|---|---|---|
| **保护谁** | 保护自己（减少不必要的 API 调用） | 保护下游（防止 DB/服务被打爆） |
| **信任谁** | 信任用户会跑你的代码 | 不信任任何人（恶意爬虫、DDoS 不会跑你的前端代码） |
| **粒度** | 单个用户的单个操作 | 全局 / 按 IP / 按用户 |
| **失败后果** | 用户体验差（重复请求） | 服务宕机（数据库被打爆，所有用户受影响） |

前端限流是"礼貌"，后端限流是"安全"。即使前端做了 throttle，后端也必须有自己的限流 —— 因为攻击者可以绕过前端直接调 API。

### 令牌桶原理图

```
                    以固定速率补充令牌（refillRate）
                          │ │ │
                          ▼ ▼ ▼
                    ┌──────────────┐
                    │  ○ ○ ○ ○ ○  │ ← 桶容量 = maxTokens (burst)
                    │  ○ ○ ○      │    超过容量的令牌丢弃
                    │  ○ ○        │
                    └──────┬──────┘
                           │
        请求到来 ─────────→ 取一个令牌
                           │
                    ┌──────┴──────┐
                    │             │
               有令牌(>=1)    无令牌(0)
                    │             │
                 放行请求     返回 429
                 c.Next()    Too Many Requests
```

### 令牌桶实现详解

```go
type tokenBucket struct {
    mu         sync.Mutex // 互斥锁：保证并发安全
    tokens     float64    // 当前桶中的令牌数
    maxTokens  float64    // 桶的最大容量（最大突发量）
    refillRate float64    // 令牌补充速率（个/秒）
    lastRefill time.Time  // 上次补充令牌的时间
}

func (tb *tokenBucket) allow() bool {
    tb.mu.Lock()
    defer tb.mu.Unlock()

    now := time.Now()
    // 【学习要点】懒计算：不是真的定时放令牌，而是在检查时一次性补上
    // elapsed（秒）x refillRate（个/秒）= 应补充的令牌数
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
        return true  // 放行
    }
    return false  // 限流
}
```

**【学习要点】懒计算（Lazy Evaluation）技巧**

不需要一个后台 goroutine 持续往桶里放令牌。而是在每次 `allow()` 时，根据距离上次的时间差"补齐"令牌。这和前端的"虚拟滚动"思想类似 —— 不真的渲染 10000 行，而是在滚动时动态计算应该显示哪些行。

### Gin 中间件模式

```go
// 【Go 知识点】函数返回函数（高阶函数 / 闭包）
// 外层函数接收配置参数，内层函数处理每个请求
// 类比 Express：const rateLimit = (config) => (req, res, next) => { ... }
func RateLimiter(rate float64, burst int) gin.HandlerFunc {
    bucket := newTokenBucket(rate, burst)
    return func(c *gin.Context) {
        if !bucket.allow() {
            c.Header("Retry-After", "1")                 // 告诉客户端 1 秒后重试
            c.JSON(429, gin.H{"error": "rate limit exceeded"})
            c.Abort()  // 终止中间件链（不调用后续 Handler）
            return
        }
        c.Next()  // 放行，继续后续中间件和 Handler
    }
}
```

**中间件链执行流程**：

```
请求 → Logger → RateLimiter → Recovery → Handler → 响应
                    │
               allow() == false?
                    │
                 c.Abort() → 直接返回 429，后续 Handler 不执行
```

| Go Gin | Express (JS) | 说明 |
|--------|-------------|------|
| `gin.HandlerFunc` | `(req, res, next) => {}` | 中间件函数签名 |
| `c.Next()` | `next()` | 调用下一个中间件 |
| `c.Abort()` | 不调用 `next()` | 终止中间件链 |
| `c.JSON(429, ...)` | `res.status(429).json(...)` | 返回 JSON 响应 |
| HTTP 429 | HTTP 429 | 专门为限流设计的状态码 |

### 当前限流的局限性

本项目的限流是**单机版**：令牌桶只在单个进程内生效。

```
┌──────────┐     ┌──────────┐     ┌──────────┐
│ 实例 1   │     │ 实例 2   │     │ 实例 3   │
│ 桶:100/s │     │ 桶:100/s │     │ 桶:100/s │
└──────────┘     └──────────┘     └──────────┘
     ↑                ↑                ↑
     └────── 各自独立限流，总共允许 300/s ──────┘

分布式限流方案：Redis + Lua 脚本（共享令牌桶）
所有实例查询同一个 Redis key，实现全局统一限流
```

---

## 四、Go 并发基础

### goroutine 对比

Go 的轻量级协程，比系统线程轻量 1000 倍：

```go
// 启动一个 goroutine（类比 JS 的异步任务）
go func() {
    fmt.Println("hello from goroutine")
}()
```

| 对比维度 | goroutine | 系统线程 | JS async/Web Worker |
|---------|-----------|---------|-------------------|
| 内存开销 | ~2KB 初始栈（可动态增长） | ~1MB 固定栈 | N/A（async 是单线程） |
| 创建成本 | 极低（纳秒级） | 高（微秒级） | 极低（async） / 高（Worker） |
| 调度方式 | Go 运行时调度（M:N 模型） | OS 内核调度 | 事件循环 |
| 通信方式 | channel（CSP 模型） | 共享内存 + 锁 | postMessage / Promise |
| 数量级 | 轻松百万级 | 通常数千 | Worker 通常个位数 |

**【学习要点】一句话理解 goroutine**：goroutine 就像"几乎零成本的 Web Worker"。JS 里开一个 Web Worker 很重（独立线程、独立内存、postMessage 通信），所以你只开几个。Go 的 goroutine 只需要 2KB 内存，可以随手开百万个，运行时自动分配到 CPU 核上。

**前端工程师理解 goroutine 的关键**

```
JS 世界（单线程 + 事件循环）：
  main thread ─── async task 1 ─── async task 2 ─── ...
  所有"并发"其实是交替执行，同一时刻只有一个在运行

Go 世界（多线程 + 多 goroutine）：
  OS Thread 1 ─── goroutine A ─── goroutine C ─── ...
  OS Thread 2 ─── goroutine B ─── goroutine D ─── ...
  多个 goroutine 可以真正同时在不同 CPU 核上运行
```

### sync.Mutex（互斥锁）

保证同一时刻只有一个 goroutine 访问共享资源：

```go
type Counter struct {
    mu    sync.Mutex
    count int
}

func (c *Counter) Increment() {
    c.mu.Lock()         // 加锁：其他 goroutine 到这里会等待
    defer c.mu.Unlock() // 函数返回前自动解锁
    c.count++           // 临界区：只有一个 goroutine 能执行
}
```

**【学习要点】为什么 JS 不需要锁？**

JS 是单线程的，同一时刻只有一个函数在执行，不存在"两个函数同时修改同一个变量"的问题。Go 有真并发（多个 goroutine 在多个 CPU 核上同时运行），所以需要锁来保护共享数据。

Snowflake 和 TokenBucket 都用了 `sync.Mutex` 保证并发安全。

**前端最接近的类比：Promise 串行化**

虽然 JS 没有锁，但有一种场景很接近 —— 当你想保证多个异步操作按顺序执行、不互相覆盖时：

```javascript
// 前端"穷人版互斥锁"：用 Promise 链串行化写操作
let queue = Promise.resolve();
function safeUpdate(data) {
  queue = queue.then(() => fetch('/api/update', { body: data }));
  return queue;
}
// 即使多处同时调用 safeUpdate，请求也会排队执行，不会互相覆盖
```

Go 的 `sync.Mutex` 做的是同样的事 —— 保证同一时刻只有一个执行者在操作共享数据。区别是 JS 本来就是单线程所以很少需要，Go 是真并发所以到处都需要。

### sync.WaitGroup

等待一组 goroutine 全部完成：

```go
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)  // 计数器 +1
    go func() {
        defer wg.Done()  // 完成时计数器 -1
        // 做一些工作...
    }()
}

wg.Wait()  // 阻塞直到计数器归零（所有 goroutine 完成）
```

**前端类比**：

```javascript
// JS 等价写法：
const tasks = Array(10).fill(null).map(() => doWork());
await Promise.all(tasks);  // 等待所有 Promise 完成
```

| Go | JS | 说明 |
|----|-----|------|
| `wg.Add(1)` | `tasks.push(promise)` | 注册一个待完成的任务 |
| `wg.Done()` | Promise resolve | 标记一个任务完成 |
| `wg.Wait()` | `await Promise.all()` | 等待所有任务完成 |

### Go 并发工具速查

| 工具 | 适用场景 | 性能 | 前端类比 |
|------|---------|------|---------|
| `sync.Mutex` | 保护临界区（读写都需要锁） | 中等 | 无直接等价（JS 单线程） |
| `sync.RWMutex` | 读多写少场景（读锁共享） | 读性能好 | 无直接等价 |
| `sync.WaitGroup` | 等待一组 goroutine 完成 | - | `Promise.all()` |
| `sync.Map` | 并发安全的键值存储 | 好 | 无直接等价（JS Map 无并发问题） |
| `atomic` | 简单的计数器/标志位 | 最好 | 无直接等价 |
| `channel` | goroutine 间通信 | 取决于缓冲 | `EventEmitter` / `postMessage` |

---

## 五、Go Benchmark 压测框架

### 基本用法

```go
func BenchmarkResolve(b *testing.B) {
    // 初始化（不计入测量时间）
    setup()
    b.ResetTimer()  // 重置计时器，排除 setup 时间

    for i := 0; i < b.N; i++ {
        // b.N 由框架自动调整，直到结果统计稳定
        service.Resolve(shortCode)
    }
}
```

运行命令：

```bash
go test -bench=. -benchmem ./internal/service/
```

| 参数 | 含义 | 类比 |
|------|------|------|
| `-bench=.` | 运行所有 Benchmark 函数 | Jest 的 `--testNamePattern` |
| `-benchmem` | 显示内存分配信息 | Chrome DevTools Memory 面板 |
| `-benchtime=5s` | 每个测试至少运行 5 秒 | 增加样本量 |
| `-count=3` | 重复运行 3 次（减少噪声） | 多次测量取平均 |

### 输出解读

```
BenchmarkResolve-12    28700    43000 ns/op    264 B/op    3 allocs/op
                  ↑      ↑         ↑             ↑           ↑
              CPU核数  执行次数   每次耗时       每次内存    内存分配次数
```

前端类比：类似 `console.time()` + Chrome Performance 面板，但更系统化。Go 的 benchmark 框架会自动调整 `b.N` 直到统计结果稳定，比手动计时准确。

### 压测代码详解

```go
// 有缓存版本：测试 Redis 缓存命中时的性能
func BenchmarkResolve_WithCache(b *testing.B) {
    resetTable(&testing.T{})

    // 先创建一条短链接（会自动写入缓存）
    result, err := testService.Shorten("https://example.com/bench-cached")
    if err != nil { b.Fatal(err) }

    // 预热缓存：确保第一次读已经写入 Redis
    testService.Resolve(result.ShortCode)

    b.ResetTimer()  // 排除初始化时间
    for i := 0; i < b.N; i++ {
        testService.Resolve(result.ShortCode)
    }
}

// 无缓存版本：测试直接查 MySQL 的性能
func BenchmarkResolve_WithoutCache(b *testing.B) {
    resetTable(&testing.T{})

    // 创建无缓存的 Service（cache 传 nil）
    noCacheService := NewShortURLService(repo, nil, sf)
    result, _ := noCacheService.Shorten("https://example.com/bench-nocache")

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        noCacheService.Resolve(result.ShortCode)
    }
}
```

### Phase 2 压测数据（Apple M4 Pro）

| 指标 | 有缓存 (Redis) | 无缓存 (MySQL) | 提升倍数 |
|------|---------------|---------------|---------|
| QPS | ~28,700 ops/s | ~10,100 ops/s | **2.8x** |
| 平均延迟 | 43 us | 116 us | **2.7x** |
| 每次内存 | 264 B/op | 4,667 B/op | **17.7x** |
| 内存分配次数 | 3 allocs/op | 18 allocs/op | **6x** |

```
性能对比柱状图（ASCII）

QPS (ops/s)            延迟 (us)              内存 (B/op)
28,700 ████████████     43   ██                264  █
10,100 ████             116  █████             4,667 █████████████████
       有缓存  无缓存        有缓存  无缓存           有缓存  无缓存
```

**【学习要点】关键发现**：

- **QPS 提升 2.8 倍**：Redis 内存读取 vs MySQL 磁盘查询
- **延迟降低 2.7 倍**：43us vs 116us
- **内存效率提升 17.7 倍**：Redis 返回纯字符串 vs MySQL 返回完整 ORM 对象

### 为什么内存差距最大？

```
无缓存路径（4,667 B/op, 18 allocs）:
  MySQL 查询 → 网络 IO → GORM 反射解析 → 创建 ShortURL 结构体 → 中间对象

有缓存路径（264 B/op, 3 allocs）:
  Redis GET → 网络 IO → 返回字符串
```

GORM 的 ORM 映射（反射 + 结构体创建）是内存开销的主要来源。前端类比：类似 JSON.parse() 一个大对象 vs 直接使用字符串，前者需要创建大量中间对象。

---

## 六、API 示例

### 创建短链接（与 Phase 1 相同，内部实现优化）

```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/very/long/url"}'

# 响应 201:
{
  "short_url": "http://localhost:8080/aB3x9K",
  "short_code": "aB3x9K",
  "original_url": "https://www.example.com/very/long/url"
}
```

### 跳转（缓存命中时响应更快）

```bash
curl -v http://localhost:8080/aB3x9K
# 响应 302, Location: https://www.example.com/very/long/url
# 缓存命中：~0.5ms | 缓存未命中：~5ms
```

### 触发限流

```bash
# 快速发送大量请求测试限流
for i in $(seq 1 200); do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/api/v1/shorten \
    -H "Content-Type: application/json" \
    -d '{"url": "https://example.com"}'
done

# 前面的请求返回 201，触发限流后返回 429:
# {
#   "error": "rate limit exceeded, please try again later"
# }
# 响应头包含: Retry-After: 1
```

---

## 七、Phase 1 → Phase 2 改进总结

| 维度 | Phase 1 | Phase 2 | 改进说明 |
|------|---------|---------|---------|
| ID 生成 | MySQL 自增 ID | Snowflake 分布式 ID | 一次 INSERT，不可预测，支持分布式 |
| 创建流程 | INSERT → Base62 → UPDATE（2次DB） | Snowflake → Base62 → INSERT（1次DB） | 减少一次 DB 操作 |
| 读取性能 | 每次查 MySQL（~5ms） | 先查 Redis（~0.5ms） | 延迟降低 10x |
| 缓存穿透 | 无防护 | 空值缓存（1min TTL） | 防恶意攻击 |
| 缓存雪崩 | 无防护 | TTL 随机偏移（20% jitter） | 防集中过期 |
| 限流 | 无 | 令牌桶中间件（可配置 rate/burst） | 保护后端不被打爆 |
| 并发安全 | 未涉及 | sync.Mutex 保护共享资源 | 高并发下 ID 不重复 |
| 性能基准 | 无 | Go Benchmark 框架 | 有数据量化优化效果 |

### 架构演进图

```
Phase 1 (单体 MVP):
  Client → Gin Handler → Service → MySQL
                                     ↑
                              每次都查 DB

Phase 2 (缓存 + 高并发):
  Client → RateLimiter → Handler → Service → Redis (缓存层)
                                      ↓           ↓ miss
                                   Snowflake    MySQL
                                   (ID 生成)
```

---

## 八、Phase 2 的不足和 Phase 3 方向

### 当前不足

1. **限流是单机版**：令牌桶只在单个进程内生效，多实例部署时各自独立限流
2. **缓存击穿未防护**：热点 key 过期时仍可能打爆 DB
3. **没有缓存预热**：冷启动时全部 cache miss，瞬间打到 DB
4. **没有监控指标**：不知道缓存命中率、限流触发率等关键数据
5. **没有点击统计**：跳转后无法统计访问量

### Phase 3 方向

| 方向 | 技术 | 解决的问题 |
|------|------|-----------|
| 微服务拆分 | gRPC + Protobuf | 按业务域解耦，独立部署 |
| 点击统计 | Go channel + 消费者模式 | 异步记录点击，不阻塞跳转 |
| 异步通信 | Go channel（模拟 Kafka） | 服务间解耦，削峰填谷 |
| 函数式选项 | Functional Options 模式 | API 向后兼容，新增功能不破坏旧代码 |

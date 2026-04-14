# Phase 3 学习笔记：微服务拆分（模拟）

## 目录

- [一、微服务拆分的动机和原则](#一微服务拆分的动机和原则)
- [二、gRPC 与 Protocol Buffers](#二grpc-与-protocol-buffers)
- [三、Protobuf 语法详解](#三protobuf-语法详解)
- [四、Go Channel 与异步事件处理](#四go-channel-与异步事件处理)
- [五、Functional Options 模式](#五functional-options-模式)
- [六、并发安全工具链](#六并发安全工具链)
- [七、API 示例](#七api-示例)
- [八、Phase 2 → Phase 3 改进总结](#八phase-2--phase-3-改进总结)
- [九、Phase 3 的不足和 Phase 4 方向](#九phase-3-的不足和-phase-4-方向)

---

## 一、微服务拆分的动机和原则

### 为什么要从单体走向微服务？

Phase 1-2 是一个单体应用：所有功能（短链接创建、跳转、缓存、限流）都在一个进程里。当业务增长时会遇到问题：

```
单体架构的问题：

┌──────────────────────────────────────┐
│            单体应用                    │
│  ┌──────────┐  ┌──────────┐          │
│  │ 短链接    │  │ 统计分析  │          │
│  │ 创建/跳转 │  │ 点击记录  │          │
│  └──────────┘  └──────────┘          │
│       一起部署，一起扩容，一起崩溃       │
└──────────────────────────────────────┘

问题 1：统计分析出 bug，整个服务崩溃（包括跳转）
问题 2：统计需要更多 CPU，但跳转需要更多内存 → 无法分别扩容
问题 3：不同团队改同一个代码库 → 合并冲突
```

### 微服务 vs 单体对比

| 维度 | 单体架构 | 微服务架构 | 前端类比 |
|------|---------|-----------|---------|
| 部署 | 一个包部署全部 | 每个服务独立部署 | monorepo vs multi-repo |
| 扩容 | 整体扩容 | 按需扩容某个服务 | 整站 CDN vs 按页面分配资源 |
| 故障 | 一个模块崩全崩 | 故障隔离 | 一个组件报错白屏 vs ErrorBoundary 隔离 |
| 开发 | 代码耦合度高 | 团队独立开发 | 一个大 bundle vs 微前端(Module Federation) |
| 复杂度 | 代码复杂 | 运维复杂（网络、一致性） | CSS-in-JS 简单 vs micro-frontend 协调复杂 |
| 通信 | 函数调用（纳秒） | 网络调用（毫秒） | import 组件 vs iframe postMessage |

### 拆分原则：按业务域（Domain）拆分

```
✅ 正确：按业务域拆分
┌──────────────────┐    ┌──────────────────┐
│ Shortener Service │    │ Analytics Service │
│ - 创建短链接      │    │ - 记录点击        │
│ - 解析跳转        │    │ - 统计分析        │
│ - 管理短链元数据   │    │ - 生成报表        │
└──────────────────┘    └──────────────────┘

❌ 错误：按技术层拆分
┌──────────────────┐    ┌──────────────────┐
│   API Service     │    │  Database Service │
│ - 所有 HTTP 接口  │    │ - 所有 DB 操作    │
└──────────────────┘    └──────────────────┘
```

前端类比：微前端拆分也是按业务域（用户中心、商品、订单），而不是按 UI 层（头部、侧边栏、内容区）。

### 本项目的微服务拆分设计

```
┌───────────────────────────────────────────────────┐
│                    API Gateway                     │
│                  (Gin Router)                      │
└────────┬──────────────────────────┬───────────────┘
         │                          │
    同步调用(gRPC)             异步事件(channel)
         │                          │
         ▼                          ▼
┌────────────────┐         ┌────────────────┐
│   Shortener    │         │   Analytics    │
│   Service      │ ──────→ │   Service      │
│                │ channel  │                │
│ - 创建短链接   │ (模拟    │ - 记录点击     │
│ - 解析跳转     │  Kafka)  │ - 统计查询     │
│ - 缓存管理     │         │ - 数据聚合     │
└────────────────┘         └────────────────┘
     核心域                     支撑域
  (跳转不能挂)              (统计挂了没事)
```

**【学习要点】故障隔离**：即使 Analytics 服务挂了，短链接跳转不受影响。这就是微服务的核心价值之一。

---

## 二、gRPC 与 Protocol Buffers

### gRPC 是什么？

gRPC 是 Google 开发的高性能 RPC（远程过程调用）框架。简单说，就是让你调用远程服务的方法像调用本地函数一样方便。

```
前端理解 RPC：
  普通 API 调用:  fetch('/api/v1/shorten', { body: JSON.stringify(data) })
  gRPC 调用:      client.CreateShortURL(request)  // 像调用本地函数
```

### gRPC vs REST 全面对比

| 特性 | REST | gRPC | 前端类比 |
|------|------|------|---------|
| 数据格式 | JSON（文本） | Protobuf（二进制） | JSON vs MessagePack |
| 传输协议 | HTTP/1.1 | HTTP/2 | fetch vs WebSocket |
| 序列化速度 | 慢（文本解析） | 快 3-10 倍 | JSON.parse vs ArrayBuffer |
| 消息大小 | 大（字段名重复） | 小（用数字编号） | `{name:"a"}` vs `[1,"a"]` |
| 流式传输 | 不支持 | 双向流 | SSE vs WebSocket |
| 浏览器支持 | 原生支持 | 需要 gRPC-Web 代理 | 直接用 vs 需要适配层 |
| 类型安全 | 需要额外工具(OpenAPI) | .proto 文件自动生成 | 手写 interface vs codegen |
| 代码生成 | Swagger/OpenAPI | protoc 编译器 | TypeScript 类型生成 |
| 适用场景 | 对外 API | 微服务内部通信 | 给第三方 vs 给自己内部用 |

### 什么时候用哪个？

```
┌─────────────────────────────────────────────────────┐
│                     选择决策树                        │
│                                                      │
│  对外公开 API？ ──── 是 ──→ REST (JSON + HTTP)       │
│       │                                              │
│       否                                              │
│       │                                              │
│  服务间高频通信？ ── 是 ──→ gRPC (Protobuf + HTTP/2) │
│       │                                              │
│       否                                              │
│       │                                              │
│  需要浏览器直接调用？── 是 ──→ REST 或 gRPC-Web      │
│       │                                              │
│       否 ──→ 都可以，按团队熟悉程度选                  │
└─────────────────────────────────────────────────────┘
```

**【学习要点】REST 和 gRPC 不是互斥的**

实际项目中，对外用 REST（给前端/第三方），内部用 gRPC（微服务间通信），这是最常见的架构。

---

## 三、Protobuf 语法详解

### Proto 文件 = 微服务的"接口契约"

Proto 文件定义了服务间通信的数据格式和方法签名。类似前端的 TypeScript interface + API 定义的结合体。

### 语法对比：Protobuf vs TypeScript vs JSON Schema

```protobuf
// Protobuf 语法
syntax = "proto3";
package shorturl;
option go_package = "github.com/user/shorturl/proto/pb";

message CreateShortURLRequest {
  string original_url = 1;   // 字段编号（不是默认值）
}

message CreateShortURLResponse {
  string short_code = 1;
  string short_url = 2;
  string original_url = 3;
}

service ShortenerService {
  rpc CreateShortURL(CreateRequest) returns (CreateResponse);
  rpc ResolveShortURL(ResolveRequest) returns (ResolveResponse);
}
```

```typescript
// TypeScript 等价写法
interface CreateShortURLRequest {
  original_url: string;
}

interface CreateShortURLResponse {
  short_code: string;
  short_url: string;
  original_url: string;
}

// API 定义（类似 tRPC 的 router）
interface ShortenerService {
  createShortURL(req: CreateRequest): Promise<CreateResponse>;
  resolveShortURL(req: ResolveRequest): Promise<ResolveResponse>;
}
```

```json
// JSON Schema 等价写法
{
  "type": "object",
  "properties": {
    "original_url": { "type": "string" }
  }
}
```

### Protobuf 核心语法要点

| 语法元素 | 说明 | TypeScript 类比 |
|---------|------|----------------|
| `syntax = "proto3"` | 指定 protobuf 版本 | `"strict"` in tsconfig |
| `package shorturl` | 命名空间，防止冲突 | TypeScript namespace |
| `option go_package` | 指定生成 Go 代码的包路径 | package.json 的 name |
| `message` | 数据结构定义 | `interface` |
| `service` | 服务接口定义 | API router 定义 |
| `rpc` | 远程方法定义 | API endpoint |
| `string field = 1` | 字段定义（1 是编号不是默认值） | `field: string` |

### 字段编号的意义

```protobuf
message GetShortURLInfoResponse {
  string short_code = 1;     // 编号 1
  string original_url = 2;   // 编号 2
  int64 created_at = 3;      // 编号 3
  int64 click_count = 4;     // 编号 4
}
```

**【学习要点】为什么 Protobuf 用数字编号而不是字段名？**

- JSON 序列化：`{"short_code":"abc","original_url":"https://..."}` —— 字段名占大量空间
- Protobuf 序列化：`[1,"abc",2,"https://..."]` —— 用编号代替字段名，更紧凑

**关键规则**：字段编号一旦使用就不能改（已有数据依赖这个编号）。可以新增编号，但不能修改已有的。类似数据库 migration：可以加字段，但不能改已有字段的含义。

### 两个服务的 Proto 定义

```protobuf
// Service 1: Shortener — 核心域（Core Domain）
service ShortenerService {
  rpc CreateShortURL(CreateShortURLRequest) returns (CreateShortURLResponse);
  rpc ResolveShortURL(ResolveShortURLRequest) returns (ResolveShortURLResponse);
  rpc GetShortURLInfo(GetShortURLInfoRequest) returns (GetShortURLInfoResponse);
}

// Service 2: Analytics — 支撑域（Supporting Domain）
service AnalyticsService {
  rpc RecordClick(RecordClickRequest) returns (RecordClickResponse);
  rpc GetStats(GetStatsRequest) returns (GetStatsResponse);
}
```

**【架构知识】DDD 域划分**

- **核心域（Core Domain）**：短链接的创建和跳转，这是产品的核心价值
- **支撑域（Supporting Domain）**：点击统计和分析，支撑核心功能但不是必要的

---

## 四、Go Channel 与异步事件处理

### Channel 是什么？

Channel 是 Go 的内置并发通信机制。可以把它想象成一个**线程安全的管道**：一端写入数据，另一端读取数据。

**前端类比对照表**：

| Go Channel | 前端等价 | 共同点 | 区别 |
|-----------|---------|--------|------|
| `chan T` | `EventEmitter` | 生产者-消费者模式 | channel 有类型安全 + 阻塞语义 |
| `ch <- event` | `emitter.emit('event', data)` | 发送数据 | channel 可以阻塞发送方 |
| `event := <-ch` | `emitter.on('event', callback)` | 接收数据 | channel 是拉取模式（主动取） |
| `make(chan T, 100)` | 消息队列 buffer | 有缓冲 | channel 满了会阻塞 |
| `close(ch)` | `emitter.removeAllListeners()` | 关闭 | channel 关闭后可以读取剩余数据 |
| goroutine 间用 channel 通信 | Web Worker 间用 `postMessage` | 跨执行上下文传递数据 | channel 有类型约束且支持阻塞同步 |

### Channel 核心特性

```go
// 1. 创建 channel
ch := make(chan ClickEvent, 10000)  // 有缓冲 channel，容量 10000

// 2. 发送数据（生产者）
ch <- event  // 如果 channel 满了，发送方阻塞等待

// 3. 接收数据（消费者）
event := <-ch  // 如果 channel 空了，接收方阻塞等待

// 4. 关闭 channel
close(ch)  // 关闭后不能再发送，但可以继续接收剩余数据
```

**【学习要点】Channel vs 消息队列的关系**

```
真实微服务架构:
  Shortener Service → Kafka Topic → Analytics Consumer
                       ↑ 跨进程    ↑ 消息持久化

本项目（模拟）:
  Service → Go Channel → Collector Worker
             ↑ 单进程内   ↑ 内存中（进程重启数据丢失）
```

Channel 是学习消息队列概念的绝佳工具。核心思想一样（异步解耦），只是 channel 在单进程内，Kafka 在跨进程。

### 异步事件处理全流程图

```
用户点击短链接
       │
       ▼
┌──────────────┐
│  Handler     │  GET /:code
│  Resolve()   │  查缓存/DB，获取原始 URL
│              │
│  RecordClick │ ← 非阻塞！不影响跳转速度
│  (异步投递)  │
└──────┬───────┘
       │ ① 302 重定向（立即返回给用户）
       │
       │ ② 同时异步投递点击事件
       ▼
┌──────────────┐
│  channel     │  eventCh (缓冲 10000)
│  [][][][][]  │  ← 模拟 Kafka Topic
└──────┬───────┘
       │
    ┌──┴──┐
    │     │
    ▼     ▼
┌──────┐ ┌──────┐
│Worker│ │Worker│  多个 goroutine 并行消费
│  1   │ │  2   │  ← 模拟 Kafka Consumer Group
└──┬───┘ └──┬───┘
   │        │
   ▼        ▼
┌──────────────┐
│  sync.Map +  │  更新点击计数
│  atomic.Add  │  （生产环境会写入 ClickHouse）
└──────────────┘
```

### Collector 核心代码详解

```go
type Collector struct {
    eventCh chan ClickEvent  // 事件通道（模拟 Kafka Topic）
    stats   sync.Map         // 并发安全的 map，存储每个短码的点击次数
    done    chan struct{}     // 退出信号通道（空 struct 不占内存）
    wg      sync.WaitGroup   // 等待消费者完成
}

func NewCollector(workerCount int) *Collector {
    c := &Collector{
        eventCh: make(chan ClickEvent, 10000),  // 缓冲 10000 个事件
        done:    make(chan struct{}),
    }
    // 启动多个消费者 goroutine
    for i := 0; i < workerCount; i++ {
        c.wg.Add(1)
        go c.processEvents()  // 每个 worker 是一个 goroutine
    }
    return c
}
```

### for-select 模式：Go 并发编程的核心

```go
// 消费者协程：不断从 channel 中取事件并处理
func (c *Collector) processEvents() {
    defer c.wg.Done()  // 退出时通知 WaitGroup

    for {
        select {
        case event, ok := <-c.eventCh:
            // 从事件通道接收事件
            if !ok {
                return  // 通道已关闭
            }
            c.handleEvent(event)

        case <-c.done:
            // 收到退出信号，排空通道后退出
            for {
                select {
                case event, ok := <-c.eventCh:
                    if !ok { return }
                    c.handleEvent(event)
                default:
                    return  // 通道已空
                }
            }
        }
    }
}
```

**【Go 知识点】select 语句**

select 是 Go 处理多个 channel 操作的语法，类似 switch 但用于 channel：

```
select {
case msg := <-ch1:     // ch1 有数据就执行
    handle(msg)
case msg := <-ch2:     // ch2 有数据就执行
    handle(msg)
case <-done:           // 收到退出信号
    return
default:               // 所有 channel 都没数据（非阻塞模式）
    // 做其他事
}
```

前端类比：

```javascript
// JS 中类似的概念：Promise.race()
const result = await Promise.race([
  ch1.receive(),   // 哪个先完成就用哪个
  ch2.receive(),
  doneSignal,
]);
```

### 非阻塞发送：保护跳转性能

```go
func (c *Collector) RecordClick(event ClickEvent) {
    // select + default 实现非阻塞发送
    select {
    case c.eventCh <- event:
        // 事件成功入队
    default:
        // channel 满了，丢弃事件（降级策略）
        log.Printf("WARNING: event channel full, dropping event")
    }
}
```

**【学习要点】设计取舍**

宁可丢少量统计数据，也不能阻塞用户跳转。这是一个典型的**可用性 vs 一致性**权衡：
- **跳转**（核心功能）：必须快、必须可用
- **统计**（辅助功能）：可以容忍少量丢失和延迟

前端类比：前端埋点（analytics.track）通常也是异步的，即使发送失败也不影响用户操作。Google Analytics 就是这个思路。

### 微服务通信模式对比

| 模式 | 技术 | 特点 | 适用场景 | 前端类比 |
|------|------|------|---------|---------|
| 同步请求-响应 | gRPC / REST | 调用方等待结果 | 需要立即获取结果 | await fetch() |
| 异步消息 | Kafka / Channel | 发送方不等待 | 可以延迟处理 | sendBeacon() / navigator.sendBeacon |
| 事件驱动 | Event Bus | 广播通知 | 多个消费者关注 | EventEmitter / CustomEvent |
| 流式 | gRPC Stream | 持续数据推送 | 实时数据 | WebSocket / SSE |

```
同步模式（gRPC）:
  Client ──请求──→ Server ──响应──→ Client
  调用方等待，适合"必须拿到结果"的场景

异步模式（MQ/Channel）:
  Producer ──事件──→ Queue ──事件──→ Consumer
  生产者不等待，适合"可以延迟处理"的场景
```

---

## 五、Functional Options 模式

### 问题：构造函数参数不断增长

```go
// Phase 2：3 个参数
svc := NewShortURLService(repo, cache, sf)

// Phase 3：想加 collector，但不想破坏已有代码
// ❌ 如果直接改函数签名：
// svc := NewShortURLService(repo, cache, sf, collector)
// 所有调用方都得改！

// ✅ 用 Functional Options：
svc := NewShortURLService(repo, cache, sf)                    // Phase 2 代码仍然有效
svc := NewShortURLService(repo, cache, sf, WithCollector(c))  // Phase 3 新增
```

### 实现详解

```go
// Step 1: 定义 Option 类型（函数类型）
type Option func(*ShortURLService)

// Step 2: 创建具体的 Option 函数
func WithCollector(c *analytics.Collector) Option {
    return func(s *ShortURLService) {
        s.collector = c
    }
}

// Step 3: 构造函数接收可变数量的 Option
func NewShortURLService(repo *repository.ShortURLRepository, 
    cache *cache.ShortURLCache, sf *util.Snowflake, 
    opts ...Option) *ShortURLService {
    
    svc := &ShortURLService{
        repo:      repo,
        cache:     cache,
        snowflake: sf,
    }
    // 应用所有选项
    for _, opt := range opts {
        opt(svc)
    }
    return svc
}
```

### 前端等价模式对比

```javascript
// JS 方式 1: Options Object（最常见）
const svc = new Service({
  repo,
  cache,
  collector: new Collector()  // 可选
});

// JS 方式 2: Builder Pattern
const svc = new ServiceBuilder()
  .withRepo(repo)
  .withCache(cache)
  .withCollector(collector)
  .build();

// Go 的 Functional Options 结合了两者的优点：
// - 像 Options Object 一样灵活
// - 像 Builder 一样可链式扩展
// - 但保留了 Go 的类型安全
```

| 模式 | Go | JavaScript | 优点 | 缺点 |
|------|-----|-----------|------|------|
| Functional Options | `WithCollector(c)` | - | 类型安全、向后兼容 | 代码量稍多 |
| Options Object | - | `{ collector: c }` | 简单直观 | 类型检查弱（需要 TS） |
| Builder Pattern | - | `.withX().withY()` | 链式调用美观 | 代码量多 |
| 默认参数 | - | `func(a, b=1)` | 最简单 | Go 不支持默认参数 |

### 为什么 Go 社区偏爱 Functional Options？

1. **向后兼容**：新增选项不改已有函数签名
2. **Go 不支持函数重载和默认参数**：不能像 TS 那样 `func(a: string, b?: number)`
3. **类型安全**：每个 Option 都有明确的类型
4. **自文档化**：`WithCollector(c)` 比 `Options{Collector: c}` 更清晰

---

## 六、并发安全工具链

### 本项目中的并发安全实践

```go
// 1. sync.Map — 并发安全的 map（存储点击计数）
type Collector struct {
    stats sync.Map  // key: string, value: *int64
}

// 普通 map 在并发读写时会 panic
// 【Go 知识点】Go 的设计哲学：宁可崩溃也不给错误数据
// JS 的 Map 没有这个问题（单线程）

// 2. atomic.AddInt64 — 原子操作（更新计数器）
val, _ := c.stats.LoadOrStore(event.ShortCode, new(int64))
counter := val.(*int64)
atomic.AddInt64(counter, 1)  // 一个 CPU 指令完成 读取-加1-写回
```

### 为什么用 atomic 而不是 Mutex？

```
Mutex 方式（需要上下文切换）:
  goroutine A:  Lock → 读 counter → 加 1 → 写 counter → Unlock
  goroutine B:  等待 Lock...                              Lock → 读 → 加 → 写 → Unlock

atomic 方式（一个 CPU 指令）:
  goroutine A:  atomic.Add(counter, 1)  ← 一步完成
  goroutine B:  atomic.Add(counter, 1)  ← CPU 硬件保证不冲突
```

| 工具 | 开销 | 适用场景 | 本项目用途 |
|------|------|---------|-----------|
| `sync.Mutex` | 中（需要上下文切换） | 复杂的临界区操作 | Snowflake ID 生成、令牌桶 |
| `sync.Map` | 低（读写分离优化） | 键值存储，读多写少 | 存储每个短码的点击计数指针 |
| `atomic` | 极低（单 CPU 指令） | 简单的计数器/标志位 | 更新点击计数 |
| `channel` | 取决于缓冲 | goroutine 间通信 | 传递点击事件 |

### 优雅关闭（Graceful Shutdown）

```go
func (c *Collector) Stop() {
    log.Println("Stopping collector...")
    close(c.done)   // 1. 通知消费者不再接收新事件
    c.wg.Wait()     // 2. 等待已有事件处理完毕
    log.Println("Collector stopped")
}
```

```
优雅关闭流程：
  1. close(done) → 发送退出信号
  2. Worker 收到信号 → 排空 eventCh 中的剩余事件
  3. 所有 Worker 退出 → wg.Wait() 返回
  4. 程序安全退出，不丢失已入队的事件

前端类比：
  类似 React 的 useEffect cleanup:
  useEffect(() => {
    const sub = subscribe();
    return () => sub.unsubscribe();  // 组件卸载时清理
  }, []);
```

---

## 七、API 示例

### 创建短链接（不变）

```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/long-article"}'

# 响应 201:
{
  "short_url": "http://localhost:8080/xK7mP2",
  "short_code": "xK7mP2",
  "original_url": "https://example.com/long-article"
}
```

### 跳转 + 自动记录点击（Phase 3 新增）

```bash
curl -v http://localhost:8080/xK7mP2
# 响应 302, Location: https://example.com/long-article
# 后台日志：[Analytics] Click recorded: code=xK7mP2, ip=127.0.0.1, ua=curl/8.0
```

跳转同时异步记录了点击事件，用户无感知。

### 查询统计数据（Phase 3 新增）

```bash
curl http://localhost:8080/api/v1/stats/xK7mP2

# 响应 200:
{
  "short_code": "xK7mP2",
  "total_clicks": 42
}
```

### gRPC 接口定义（本项目未实际部署，作为设计参考）

```protobuf
// 如果真正拆分为微服务，内部调用用 gRPC
// Shortener 调用 Analytics 记录点击：
rpc RecordClick(RecordClickRequest) returns (RecordClickResponse);

// 前端调用仍然走 REST:
// GET /:code → 302 跳转
// GET /api/v1/stats/:code → 统计数据
```

---

## 八、Phase 2 → Phase 3 改进总结

### Phase 2 遗留的问题

Phase 2 完成了缓存和限流，但回过头看有几个明显不足：

1. **没有点击统计**：短链接被点了多少次？从哪里来的？完全不知道。对产品来说这是核心数据需求。
2. **所有功能耦合在一个进程**：如果要加统计分析（CPU 密集），会拖慢跳转（IO 密集）。两者的资源需求不同，却只能一起扩容。
3. **新增功能会破坏已有代码**：`NewShortURLService(repo, cache, sf)` 参数列表写死了，每加一个依赖就要改所有调用方。
4. **没有服务间通信的概念**：真实后端不可能永远是单体，迟早要面对服务拆分和 RPC 调用。

Phase 3 针对这些问题逐一解决：用 channel 实现异步统计（问题 1、2），用 Functional Options 解决扩展性（问题 3），引入 gRPC/Protobuf 概念为未来拆分做准备（问题 4）。

| 维度 | Phase 2 | Phase 3 | 改进说明 |
|------|---------|---------|---------|
| 架构 | 单体（所有功能在一个进程） | 模块化拆分（模拟微服务） | 按业务域分离，故障隔离 |
| 接口契约 | 无 | Proto 文件定义 gRPC 接口 | 服务间通信标准化 |
| 点击统计 | 无 | channel + Worker 异步收集 | 不阻塞跳转，异步处理 |
| 通信模式 | 只有同步 HTTP | 同步(gRPC) + 异步(channel) | 灵活的通信方式选择 |
| API 扩展 | 基础 CRUD | 新增 Stats 统计接口 | 功能更完整 |
| 代码扩展性 | 构造函数参数固定 | Functional Options 模式 | 新增功能不破坏旧代码 |
| 并发工具 | sync.Mutex 为主 | sync.Map + atomic + channel | 更丰富的并发工具链 |

### 架构演进图

```
Phase 2 (缓存 + 限流):
  Client → RateLimiter → Handler → Service → Redis/MySQL
                                      ↓
                                   Snowflake

Phase 3 (微服务模拟):
  Client → RateLimiter → Handler → Service → Redis/MySQL
                                      │
                                      │ RecordClick (非阻塞)
                                      ▼
                                   channel → Worker 1
                                           → Worker 2
                                           → Worker N
                                                │
                                           sync.Map (统计)
```

---

## 九、Phase 3 的不足和 Phase 4 方向

### 当前不足

1. **只是模拟微服务**：所有代码仍在一个进程中，没有真正的网络调用
2. **Channel 不是消息队列**：进程重启数据丢失，不支持持久化
3. **统计数据存在内存中**：sync.Map 在进程重启后丢失，应该持久化到数据库
4. **没有容器化**：部署方式原始，环境不一致
5. **没有编排能力**：多个服务的启动顺序和依赖无法管理

### Phase 4 方向

| 方向 | 技术 | 解决的问题 |
|------|------|-----------|
| 容器化 | Docker | 环境标准化，"在我机器上能跑" |
| 多阶段构建 | Dockerfile | 极小镜像（~15MB） |
| 服务编排 | Docker Compose | 一键启动 App + MySQL + Redis |
| K8s 部署 | Deployment + Service | 自动扩缩容、健康检查、滚动更新 |
| 配置管理 | ConfigMap + Secret | 代码和配置分离 |

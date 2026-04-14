// Package analytics 点击事件收集与统计模块
//
// 【架构知识】微服务拆分 — Analytics 模块
// 在真正的微服务架构中，Analytics 会是一个独立部署的服务
// 通过消息队列（Kafka/RabbitMQ）接收来自 Shortener 服务的点击事件
//
// 本项目用 Go channel 模拟消息队列，实现相同的异步解耦效果：
//   Shortener → channel（模拟 Kafka） → Analytics（消费者）
//
// 【学习要点】为什么点击统计要异步？
// 用户点击短链接时，最重要的是"快速跳转"（302 重定向）
// 如果跳转的同时同步写数据库记录点击，会增加 5-10ms 延迟
// 异步方式：跳转立即返回，点击事件放入队列后台处理
// 即使统计处理慢或出错，也不影响用户跳转体验
//
// 【学习要点】Go channel 模拟消息队列
// channel 是 Go 的内置并发通信机制，类似 JavaScript 的消息传递
// 特点：
//   - 类型安全：channel 只能传递指定类型的数据
//   - 阻塞语义：发送方/接收方会等待对方准备好
//   - 有缓冲：buffered channel 可以存放一定量的消息
//
// 和真实消息队列的差异：
//   channel: 单进程内通信，进程重启数据丢失
//   Kafka:   跨进程/跨机器通信，消息持久化到磁盘
package analytics

import (
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// ClickEvent 点击事件数据结构
// 【Go 知识点】结构体定义了事件的数据格式
// 对应 proto 文件中的 RecordClickRequest
type ClickEvent struct {
	ShortCode string    // 被点击的短码
	UserAgent string    // 浏览器 User-Agent
	Referer   string    // 来源页面 URL
	IP        string    // 客户端 IP 地址
	Timestamp time.Time // 点击时间
}

// ClickStats 短码的统计数据
type ClickStats struct {
	ShortCode   string `json:"short_code"`   // 短码
	TotalClicks int64  `json:"total_clicks"` // 总点击次数
}

// Collector 点击事件收集器
// 【架构知识】Collector 扮演两个角色：
//   1. 生产者接口：RecordClick() 接收事件，放入 channel
//   2. 消费者协程：processEvents() 从 channel 取出事件并处理
// 这种模式叫 Producer-Consumer（生产者-消费者）模式
type Collector struct {
	// eventCh 是事件通道（模拟 Kafka Topic）
	// 【Go 知识点】chan ClickEvent 表示只能传递 ClickEvent 类型的通道
	// 缓冲大小 10000：最多暂存 10000 个未处理事件
	// 类比前端：类似 RxJS 的 Subject，但有背压（backpressure）控制
	eventCh chan ClickEvent

	// stats 存储每个短码的点击次数
	// 【Go 知识点】sync.Map 是并发安全的 map
	// 普通 map 在并发读写时会 panic（Go 的设计选择：宁可崩溃也不给错误数据）
	// sync.Map 不需要加锁，内部使用了读写分离的优化
	// key: string (shortCode), value: *int64 (点击计数)
	stats sync.Map

	// done 通知消费者协程退出
	// 【Go 知识点】空 struct{} 不占内存（0 字节），适合做纯信号通道
	done chan struct{}

	// wg 等待消费者协程完成
	// 【Go 知识点】WaitGroup 用于等待一组 goroutine 完成
	// 类比 Promise.all()，但用于 goroutine
	wg sync.WaitGroup
}

// NewCollector 创建并启动事件收集器
//
// workerCount: 消费者协程数量
// 【学习要点】多个消费者并行处理，提高吞吐量
// 类比 Kafka 的 Consumer Group：多个消费者分摊同一个 Topic 的消息
func NewCollector(workerCount int) *Collector {
	c := &Collector{
		// 【Go 知识点】make(chan T, size) 创建有缓冲通道
		// 缓冲满了之后，发送方会阻塞等待，起到背压控制的作用
		// 10000 是缓冲大小：可以暂存 10000 个事件
		eventCh: make(chan ClickEvent, 10000),
		done:    make(chan struct{}),
	}

	// 启动多个消费者 goroutine
	// 【Go 知识点】goroutine 是 Go 的轻量级线程
	// go func() 启动一个新的 goroutine（类比 JS 的 setTimeout，但更强大）
	// goroutine 的创建成本极低（~2KB 栈内存），可以轻松创建数万个
	for i := 0; i < workerCount; i++ {
		c.wg.Add(1) // 告诉 WaitGroup：又多了一个需要等待的 goroutine
		go c.processEvents()
	}

	log.Printf("[Analytics] Collector started with %d workers", workerCount)
	return c
}

// processEvents 消费者协程：不断从 channel 中取事件并处理
//
// 【Go 知识点】for-select 是 Go 并发编程的核心模式
// select 类似 switch，但用于 channel 操作：
//   - 多个 case 同时就绪时，随机选一个执行
//   - 所有 case 都没就绪时，阻塞等待
func (c *Collector) processEvents() {
	// defer: 函数退出前执行（类似 finally），通知 WaitGroup 本协程已完成
	defer c.wg.Done()

	for {
		select {
		case event, ok := <-c.eventCh:
			// 【Go 知识点】<-c.eventCh 从通道接收一个事件
			// ok=false 表示通道已关闭且没有更多数据
			if !ok {
				return // 通道关闭，退出协程
			}
			c.handleEvent(event)

		case <-c.done:
			// 收到退出信号，处理完剩余事件后退出
			// 【Go 知识点】排空通道，确保不丢事件
			for {
				select {
				case event, ok := <-c.eventCh:
					if !ok {
						return
					}
					c.handleEvent(event)
				default:
					// 通道已空，安全退出
					return
				}
			}
		}
	}
}

// handleEvent 处理单个点击事件
// 【学习要点】在真实系统中，这里会写入数据库或 ClickHouse
// ClickHouse 是列式数据库，特别适合统计分析场景（写入快、聚合查询快）
func (c *Collector) handleEvent(event ClickEvent) {
	// 使用 atomic 操作更新计数，保证并发安全
	// 【Go 知识点】atomic.AddInt64 是原子加操作
	// "原子"意味着操作不可分割：读取-修改-写回 在一个 CPU 指令内完成
	// 比加锁（mutex）性能高很多（无上下文切换）
	val, _ := c.stats.LoadOrStore(event.ShortCode, new(int64))
	counter := val.(*int64)
	atomic.AddInt64(counter, 1)

	log.Printf("[Analytics] Click recorded: code=%s, ip=%s, ua=%s",
		event.ShortCode, event.IP, event.UserAgent)
}

// RecordClick 记录一次点击事件（生产者接口）
//
// 【Go 知识点】这个方法是非阻塞的（大部分情况下）
// 因为 eventCh 有 10000 的缓冲，只要缓冲没满，发送是即时的
// 如果缓冲满了，会阻塞等待消费者处理
//
// 【架构知识】在真实系统中，这里会发送到 Kafka：
//   producer.Send("click-events", event)
// 本项目用 channel 模拟：
//   c.eventCh <- event
func (c *Collector) RecordClick(event ClickEvent) {
	// 【Go 知识点】select + default 实现非阻塞发送
	// 如果 channel 满了，走 default 分支（丢弃事件），而不是阻塞当前请求
	// 这保证了跳转接口的响应速度不受统计模块影响
	select {
	case c.eventCh <- event:
		// 事件成功入队
	default:
		// channel 满了，丢弃事件（降级策略）
		// 【学习要点】这是一个有意的设计取舍：
		// 宁可丢少量统计数据，也不能阻塞用户跳转
		// 生产环境中 Kafka 的缓冲远大于 channel，很少出现这种情况
		log.Printf("[Analytics] WARNING: event channel full, dropping event for %s", event.ShortCode)
	}
}

// GetStats 获取短码的点击统计
// 返回 ClickStats 包含总点击次数
func (c *Collector) GetStats(shortCode string) ClickStats {
	var totalClicks int64
	if val, ok := c.stats.Load(shortCode); ok {
		// 【Go 知识点】atomic.LoadInt64 原子读取
		// 保证读到的是完整的 int64 值，而不是写到一半的脏数据
		totalClicks = atomic.LoadInt64(val.(*int64))
	}
	return ClickStats{
		ShortCode:   shortCode,
		TotalClicks: totalClicks,
	}
}

// Stop 优雅关闭收集器
//
// 【学习要点】优雅关闭（Graceful Shutdown）
// 不是直接杀进程，而是：
//   1. 通知消费者不再接收新事件
//   2. 等待已有事件处理完毕
//   3. 然后退出
// 这样不会丢失已经入队的事件
func (c *Collector) Stop() {
	log.Println("[Analytics] Stopping collector...")
	// 发送退出信号
	close(c.done)
	// 等待所有消费者处理完毕
	c.wg.Wait()
	log.Println("[Analytics] Collector stopped")
}

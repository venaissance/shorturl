package util

import (
	"fmt"
	"sync"
	"time"
)

// ============================================================
// Snowflake 分布式 ID 生成器
// ============================================================
//
// 【为什么需要 Snowflake？】
// Phase 1 用 MySQL 自增 ID 有三个问题：
//   1. 需要先 INSERT 再 UPDATE（两次数据库操作）
//   2. 自增 ID 可预测（安全隐患，别人可以遍历你的短链接）
//   3. 分库分表时自增 ID 会冲突
//
// Snowflake 解决方案：在应用层生成全局唯一、趋势递增的 64 位 ID
// 不依赖数据库，一次 INSERT 搞定
//
// 【ID 结构】64 位，从高到低：
//
//   0 | 00000000 00000000 00000000 00000000 00000000 0 | 00000000 00 | 00000000 0000
//   ↑   ↑ 41 位时间戳（毫秒，可用 69 年）               ↑ 10 位机器ID  ↑ 12 位序列号
//   符号位                                              (0-1023)      (0-4095)
//
// 【学习要点】为什么这样分配？
//   - 41 位时间戳：保证 ID 按时间趋势递增（对 B+ 树友好）
//   - 10 位机器 ID：最多支持 1024 个节点同时生成
//   - 12 位序列号：同一毫秒内最多生成 4096 个 ID
//   - 理论性能：单机每秒 409.6 万个 ID
//
// 【学习要点】Snowflake 的核心权衡
//   优点：不依赖数据库、高性能、趋势递增、全局唯一
//   缺点：依赖机器时钟（时钟回拨会导致 ID 重复）
// ============================================================

const (
	// epoch 是自定义纪元（起始时间）
	// 用 2024-01-01 而非 Unix 纪元（1970），让 41 位时间戳能用更久
	// 从 2024 年开始，41 位可以用到 2093 年
	epoch int64 = 1704067200000 // 2024-01-01 00:00:00 UTC 的毫秒时间戳

	// 各部分的位数分配
	workerIDBits  = 10 // 机器 ID 占 10 位
	sequenceBits  = 12 // 序列号占 12 位

	// 最大值（通过位运算计算）
	// 【Go 知识点】<< 是左移运算，1 << 10 = 1024
	// -1 ^ (-1 << 10) = 1023，这是计算 N 位能表示的最大值的技巧
	maxWorkerID = -1 ^ (-1 << workerIDBits) // 1023
	maxSequence = -1 ^ (-1 << sequenceBits) // 4095

	// 位移量（用于将各部分拼接到正确位置）
	workerIDShift = sequenceBits                   // 12：机器 ID 左移 12 位
	timestampShift = sequenceBits + workerIDBits   // 22：时间戳左移 22 位
)

// Snowflake ID 生成器
type Snowflake struct {
	mu        sync.Mutex // 互斥锁，保证并发安全
	timestamp int64      // 上一次生成 ID 的时间戳（毫秒）
	workerID  int64      // 机器 ID（0-1023）
	sequence  int64      // 当前毫秒内的序列号（0-4095）
}

// NewSnowflake 创建 Snowflake 实例
// workerID：当前机器的唯一标识（0-1023）
// 分布式部署时，每个实例必须用不同的 workerID
func NewSnowflake(workerID int64) (*Snowflake, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, fmt.Errorf("workerID must be between 0 and %d, got %d", maxWorkerID, workerID)
	}
	return &Snowflake{
		workerID: workerID,
	}, nil
}

// Generate 生成一个全局唯一的 64 位 ID
//
// 算法步骤：
//  1. 获取当前毫秒时间戳
//  2. 如果和上次一样（同一毫秒内），序列号 +1
//  3. 如果序列号溢出（超过 4095），等到下一毫秒
//  4. 拼接：时间戳 | 机器ID | 序列号
func (s *Snowflake) Generate() uint64 {
	s.mu.Lock()         // 加锁：保证同一时刻只有一个 goroutine 生成 ID
	defer s.mu.Unlock() // defer：函数返回前自动解锁

	now := time.Now().UnixMilli() - epoch // 当前时间相对于自定义纪元的偏移

	if now == s.timestamp {
		// 同一毫秒内：序列号 +1
		// 【Go 知识点】& 是按位与运算
		// sequence & maxSequence 等价于 sequence % 4096，但位运算更快
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			// 序列号溢出（4096 个用完了），等到下一毫秒
			for now <= s.timestamp {
				now = time.Now().UnixMilli() - epoch
			}
		}
	} else {
		// 新的毫秒：序列号归零
		s.sequence = 0
	}

	s.timestamp = now

	// 拼接各部分
	// 【Go 知识点】| 是按位或运算，将各部分放到 64 位中的正确位置
	// 例如：时间戳放在高 41 位，机器 ID 放在中间 10 位，序列号放在低 12 位
	id := uint64(now<<timestampShift) |
		uint64(s.workerID<<workerIDShift) |
		uint64(s.sequence)

	return id
}

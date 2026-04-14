// Snowflake 分布式 ID 生成器的测试
//
// 【TDD 流程】先写测试 → 跑失败 → 写实现 → 跑通过
// 这些测试定义了 Snowflake 的行为契约：
//   1. 生成的 ID 必须全局唯一
//   2. 生成的 ID 必须单调递增（时间有序）
//   3. 并发场景下不能出现重复 ID
//   4. 不同 workerID 生成的 ID 不同
package util

import (
	"sync"
	"testing"
)

// TestSnowflake_UniqueIDs 测试生成的 ID 全局唯一
func TestSnowflake_UniqueIDs(t *testing.T) {
	sf, err := NewSnowflake(1)
	if err != nil {
		t.Fatalf("NewSnowflake() error: %v", err)
	}

	// 生成 10000 个 ID，检查是否有重复
	count := 10000
	ids := make(map[uint64]bool, count) // map 当 Set 用

	for i := 0; i < count; i++ {
		id := sf.Generate()
		if ids[id] {
			t.Fatalf("duplicate ID found: %d (at iteration %d)", id, i)
		}
		ids[id] = true
	}
}

// TestSnowflake_Monotonic 测试 ID 单调递增
// 【学习要点】单调递增的 ID 插入 B+ 树时总是追加到末尾
// 避免页分裂，和自增 ID 的优势一样
func TestSnowflake_Monotonic(t *testing.T) {
	sf, _ := NewSnowflake(1)

	var prev uint64
	for i := 0; i < 1000; i++ {
		id := sf.Generate()
		if id <= prev {
			t.Fatalf("ID not monotonic: prev=%d, current=%d (at %d)", prev, id, i)
		}
		prev = id
	}
}

// TestSnowflake_ConcurrentUnique 并发场景下的唯一性测试
// 【学习要点】并发安全是分布式 ID 生成器的核心要求
// 多个 goroutine 同时生成 ID 不能出现重复
func TestSnowflake_ConcurrentUnique(t *testing.T) {
	sf, _ := NewSnowflake(1)

	// 【Go 知识点】sync.WaitGroup 用于等待一组 goroutine 完成
	// 类比 JS 的 Promise.all()
	var wg sync.WaitGroup

	// 【Go 知识点】sync.Mutex 互斥锁，保护共享数据的并发安全
	// 类比 JS：JS 单线程不需要锁，但 Go 多线程需要
	var mu sync.Mutex
	ids := make(map[uint64]bool)

	workers := 10
	perWorker := 1000

	for w := 0; w < workers; w++ {
		wg.Add(1) // 计数器 +1

		// 【Go 知识点】go func() 启动一个 goroutine（轻量级线程）
		// 类比 JS：类似 setTimeout(fn, 0) 但真正并行执行
		go func() {
			defer wg.Done() // goroutine 结束时计数器 -1

			for i := 0; i < perWorker; i++ {
				id := sf.Generate()
				mu.Lock() // 加锁：同一时刻只有一个 goroutine 能操作 map
				if ids[id] {
					t.Errorf("concurrent duplicate ID: %d", id)
				}
				ids[id] = true
				mu.Unlock() // 解锁
			}
		}()
	}

	wg.Wait() // 等待所有 goroutine 完成

	expected := workers * perWorker
	if len(ids) != expected {
		t.Errorf("expected %d unique IDs, got %d", expected, len(ids))
	}
}

// TestSnowflake_DifferentWorkers 不同 workerID 生成不同的 ID
// 【学习要点】分布式部署时每个实例用不同 workerID
// 保证跨实例的全局唯一性
func TestSnowflake_DifferentWorkers(t *testing.T) {
	sf1, _ := NewSnowflake(1)
	sf2, _ := NewSnowflake(2)

	id1 := sf1.Generate()
	id2 := sf2.Generate()

	if id1 == id2 {
		t.Errorf("different workers generated same ID: %d", id1)
	}
}

// TestSnowflake_InvalidWorkerID 测试无效的 workerID
func TestSnowflake_InvalidWorkerID(t *testing.T) {
	// workerID 超出范围应该报错
	_, err := NewSnowflake(1024) // 10 位最大 1023
	if err == nil {
		t.Error("expected error for workerID > 1023")
	}

	_, err = NewSnowflake(-1)
	if err == nil {
		t.Error("expected error for negative workerID")
	}
}

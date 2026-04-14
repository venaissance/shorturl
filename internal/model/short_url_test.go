// Package model 的测试文件
//
// 【Go 测试基础】
// 1. 测试文件必须以 _test.go 结尾
// 2. 测试函数必须以 Test 开头，参数是 *testing.T
// 3. 运行命令：go test ./internal/model/ -v
//    -v 表示 verbose，打印每个测试的详细结果
// 4. 运行单个测试：go test ./internal/model/ -run TestIsExpired_NotExpired
package model

import (
	"testing"
	"time"
)

// TestIsExpired_NilExpiresAt 测试 ExpiresAt 为 nil 时（永不过期）
// 【测试命名规范】TestXxx_场景描述，下划线分隔"方法名"和"测试场景"
// 这样运行 go test -run TestIsExpired 就能只跑 IsExpired 相关的所有测试
func TestIsExpired_NilExpiresAt(t *testing.T) {
	// 构造测试数据：ExpiresAt 为默认零值（nil），表示永不过期
	s := ShortURL{
		ID:          1,
		ShortCode:   "abc",
		OriginalURL: "https://example.com",
		ExpiresAt:   nil, // 不设置过期时间
	}

	// 断言：不应该过期
	if s.IsExpired() {
		t.Error("expected not expired when ExpiresAt is nil")
	}
}

// TestIsExpired_FutureTime 测试 ExpiresAt 在未来（未过期）
func TestIsExpired_FutureTime(t *testing.T) {
	// time.Now().Add(1 * time.Hour) 表示当前时间 + 1 小时
	// 【Go 知识点】time.Duration 用于时间计算
	// 常用：time.Second, time.Minute, time.Hour
	future := time.Now().Add(1 * time.Hour)
	s := ShortURL{
		ID:          1,
		ShortCode:   "abc",
		OriginalURL: "https://example.com",
		ExpiresAt:   &future, // & 取地址，因为 ExpiresAt 是 *time.Time 指针类型
	}

	if s.IsExpired() {
		t.Error("expected not expired when ExpiresAt is in the future")
	}
}

// TestIsExpired_PastTime 测试 ExpiresAt 在过去（已过期）
func TestIsExpired_PastTime(t *testing.T) {
	// time.Now().Add(-1 * time.Hour) 表示当前时间 - 1 小时（过去）
	past := time.Now().Add(-1 * time.Hour)
	s := ShortURL{
		ID:          1,
		ShortCode:   "abc",
		OriginalURL: "https://example.com",
		ExpiresAt:   &past,
	}

	if !s.IsExpired() {
		t.Error("expected expired when ExpiresAt is in the past")
	}
}

// TestTableName 测试表名是否正确
// 看似简单，但这是防止有人重命名方法后忘记改表名的安全网
func TestTableName(t *testing.T) {
	s := ShortURL{}
	expected := "short_urls"

	if s.TableName() != expected {
		t.Errorf("TableName() = %s, want %s", s.TableName(), expected)
	}
}

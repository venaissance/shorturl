// Package util 的测试文件
// 【Go 知识点】Go 的测试文件必须以 _test.go 结尾
// 测试函数必须以 Test 开头，参数是 *testing.T
// 运行方式：go test ./internal/util/
package util

import "testing"

// TestEncode 测试 Base62 编码
func TestEncode(t *testing.T) {
	// 测试用例表：输入 → 期望输出
	// 【Go 知识点】这是"表驱动测试"（table-driven test），Go 社区推荐的测试模式
	// 类似于 Jest 的 test.each()
	tests := []struct {
		input    uint64 // 输入的数字
		expected string // 期望的 Base62 字符串
	}{
		{0, "0"},
		{1, "1"},
		{61, "Z"},          // 最后一个单字符
		{62, "10"},         // 第一个两字符
		{1000000, "4c92"},  // 常规数字
	}

	// 【Go 知识点】range 遍历切片，返回 (索引, 值)
	// _ 表示忽略索引（类似 JS 的 for...of，不需要 index 时）
	for _, tt := range tests {
		// t.Run 创建子测试，类似 Jest 的 describe/it
		result := Encode(tt.input)
		if result != tt.expected {
			// t.Errorf 报告测试失败，但不中断后续测试（t.Fatalf 会中断）
			t.Errorf("Encode(%d) = %s, want %s", tt.input, result, tt.expected)
		}
	}
}

// TestDecode 测试 Base62 解码
func TestDecode(t *testing.T) {
	tests := []struct {
		input    string
		expected uint64
	}{
		{"0", 0},
		{"1", 1},
		{"Z", 61},
		{"10", 62},
		{"4c92", 1000000},
	}

	for _, tt := range tests {
		result, err := Decode(tt.input)
		if err != nil {
			t.Errorf("Decode(%s) returned error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Decode(%s) = %d, want %d", tt.input, result, tt.expected)
		}
	}
}

// TestEncodeDecodeRoundTrip 往返测试：编码再解码应该得到原始值
// 【学习要点】往返测试（round-trip test）是验证编解码正确性的经典方法
func TestEncodeDecodeRoundTrip(t *testing.T) {
	testNumbers := []uint64{0, 1, 100, 9999, 1000000, 999999999}

	for _, num := range testNumbers {
		encoded := Encode(num)
		decoded, err := Decode(encoded)
		if err != nil {
			t.Errorf("Decode(Encode(%d)) returned error: %v", num, err)
			continue
		}
		if decoded != num {
			t.Errorf("Encode(%d) = %s, Decode(%s) = %d, round-trip failed",
				num, encoded, encoded, decoded)
		}
	}
}

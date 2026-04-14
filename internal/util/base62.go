// Package util 存放通用工具函数
package util

import (
	"fmt"
	"math"
	"strings"
)

// ============================================================
// Base62 编码：将数字转为短字符串
// ============================================================
//
// 【为什么用 Base62？】
// 短链接的核心需求：用尽可能短的字符串表示一个唯一 ID
//
// 对比不同编码方式（以 ID=1000000 为例）：
//   - 十进制：   "1000000"     → 7 个字符
//   - 十六进制： "f4240"       → 5 个字符
//   - Base62：   "4c92"        → 4 个字符
//   - Base64：   更短，但包含 +/= 等 URL 不友好字符
//
// Base62 使用 [0-9a-zA-Z] 共 62 个字符，全部是 URL 安全字符
// 6 位 Base62 可以表示 62^6 = 568 亿个不同的短链接，足够用
//
// 【学习要点】为什么不用 Base64？
// 标准 Base64 使用 [A-Za-z0-9+/]，其中 + 和 / 在 URL 中有特殊含义
// （+ 会被解析为空格，/ 是路径分隔符），还有 = 填充符
// URL-safe Base64 变体（RFC 4648）用 - 和 _ 替换 + 和 /，可以用于 URL
// 但 Base62 纯字母数字，不需要任何转换，复制粘贴不会被截断
// 而且 - 和 _ 在双击选中文本时可能被当作分隔符，用户体验不如纯字母数字
// ============================================================

// characters 是 Base62 的字符表
// 【Go 知识点】const 定义常量，编译时确定，不能修改
const characters = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// base 是进制基数（62）
// 【Go 知识点】uint64 是无符号 64 位整数，范围 0 ~ 18446744073709551615
const base = uint64(62)

// Encode 将数字 ID 编码为 Base62 字符串
// 例如：Encode(1000000) → "4c92"
//
// 算法原理（和十进制转二进制完全一样）：
//
//	反复对 62 取余数，余数作为当前位的字符
//	然后除以 62，处理下一位
//	最后反转结果（因为先算出的是低位）
//
// 【Go 知识点】
//   - func 关键字定义函数
//   - 参数格式：变量名在前，类型在后（和 TypeScript 相反）
//   - 返回值类型写在参数列表后面
func Encode(num uint64) string {
	// 特殊情况：0 直接返回 "0"
	if num == 0 {
		return string(characters[0])
	}

	// 【Go 知识点】strings.Builder 是高效的字符串拼接工具
	// 类似 Java 的 StringBuilder，避免每次拼接都创建新字符串
	var builder strings.Builder

	// 反复除以 62，取余数
	for num > 0 {
		// num % base 取余数，作为字符表的索引
		// 【Go 知识点】% 是取模运算符，和 JS 一样
		remainder := num % base
		builder.WriteByte(characters[remainder])

		// num / base 整除，处理下一位
		// 【Go 知识点】Go 的整数除法自动向下取整，不需要 Math.floor()
		num = num / base
	}

	// 反转字符串（因为先算出的是最低位）
	// 【Go 知识点】Go 没有内置的字符串反转，需要手动实现
	result := builder.String()
	runes := []rune(result)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		// 【Go 知识点】Go 支持多重赋值（类似 Python 的 a, b = b, a）
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// Decode 将 Base62 字符串解码回数字 ID
// 例如：Decode("4c92") → 1000000
//
// 算法原理（和二进制转十进制一样）：
//
//	从左到右遍历每个字符，结果 = 结果 × 62 + 当前字符的值
//
// 返回值有两个：(数字, 错误)
// 【Go 知识点】Go 函数可以返回多个值，通常最后一个是 error
// 这是 Go 的错误处理模式，替代 try-catch
func Decode(encoded string) (uint64, error) {
	var result uint64

	for _, char := range encoded {
		// strings.IndexRune 查找字符在字符表中的位置
		// 类似 JS 的 indexOf
		pos := strings.IndexRune(characters, char)
		if pos < 0 {
			// 【Go 知识点】fmt.Errorf 创建一个格式化的错误
			// %c 是字符占位符
			return 0, fmt.Errorf("invalid character: %c", char)
		}

		// 检查溢出：防止结果超过 uint64 最大值
		if result > (math.MaxUint64-uint64(pos))/base {
			return 0, fmt.Errorf("overflow: encoded string too large")
		}

		result = result*base + uint64(pos)
	}

	return result, nil
}

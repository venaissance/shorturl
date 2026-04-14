// Package model 定义数据模型（对应数据库表结构）
// 【Go 知识点】internal/ 目录下的包只能被同项目的代码引用，外部项目无法 import
// 这是 Go 语言的访问控制机制，比 private 关键字更强
package model

import "time"

// ShortURL 对应数据库 short_urls 表的一行记录
// 【Go 知识点】结构体标签（struct tag）是 `` 里的内容
// gorm:"..." 告诉 GORM（Go 的 ORM 库）如何映射到数据库字段
// json:"..." 告诉 JSON 序列化时用什么字段名（类似 TypeScript 的 @JsonProperty）
type ShortURL struct {
	// ID 主键
	// Phase 1 用 autoIncrement（数据库自增），Phase 2 改为 Snowflake 生成
	// 去掉 autoIncrement，由应用层提供 ID
	ID uint64 `gorm:"primaryKey" json:"id"`

	// ShortCode 短码，如 "aB3x9K"
	// gorm:"uniqueIndex" 自动创建唯一索引（和 init.sql 里的 uk_short_code 对应）
	// gorm:"size:10" 对应 VARCHAR(10)
	// Phase 2: Snowflake ID 的 Base62 编码最多 11 位，扩大到 16 位留余量
	ShortCode string `gorm:"uniqueIndex;size:16;not null" json:"short_code"`

	// OriginalURL 用户提交的原始长链接
	// gorm:"size:2048" 对应 VARCHAR(2048)
	OriginalURL string `gorm:"size:2048;not null" json:"original_url"`

	// CreatedAt 创建时间
	// gorm:"autoCreateTime" GORM 自动在创建时填充当前时间
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// UpdatedAt 更新时间
	// gorm:"autoUpdateTime" GORM 自动在更新时填充当前时间
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// ExpiresAt 过期时间，nil 表示永不过期
	// 【Go 知识点】*time.Time 是指针类型，可以为 nil（类似 TypeScript 的 null）
	// 非指针的 time.Time 不能为 nil，只能是零值
	ExpiresAt *time.Time `gorm:"default:null" json:"expires_at,omitempty"`
}

// TableName 指定表名
// 【Go 知识点】GORM 通过这个方法知道该用哪张表
// 如果不定义，GORM 会自动把 ShortURL 转为 short_urls（驼峰转蛇形 + 复数）
// 显式定义更清晰，避免歧义
func (ShortURL) TableName() string {
	return "short_urls"
}

// IsExpired 判断短链是否已过期
// 【Go 知识点】方法接收者可以是值类型(ShortURL)或指针类型(*ShortURL)
// 值类型：不修改原对象（只读）
// 指针类型：可以修改原对象
// 这里是只读判断，用值类型即可
func (s ShortURL) IsExpired() bool {
	// 没设置过期时间 → 永不过期
	if s.ExpiresAt == nil {
		return false
	}
	// time.Now().After(t) 判断当前时间是否在 t 之后
	return time.Now().After(*s.ExpiresAt)
}

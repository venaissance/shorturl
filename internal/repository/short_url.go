// Package repository 数据访问层（DAL / Data Access Layer）
// 【架构知识】Repository 模式把数据库操作封装起来，上层（Service）不直接接触 SQL
// 好处：换数据库时只改 Repository，不影响业务逻辑
// 类比前端：Repository 就像 API 请求封装层（api/xxx.ts）
package repository

import (
	"github.com/user/shorturl/internal/model"
	"gorm.io/gorm"
)

// ShortURLRepository 短链接数据访问对象
// 【Go 知识点】struct 嵌入 *gorm.DB 指针
// 这不是继承！Go 没有继承，这叫"组合"（composition）
// 通过组合获得 gorm.DB 的所有方法
type ShortURLRepository struct {
	db *gorm.DB // 数据库连接实例（小写 = 私有，外部无法直接访问）
}

// NewShortURLRepository 创建 Repository 实例
// 【Go 知识点】Go 没有构造函数，用 NewXxx() 函数替代
// 这是 Go 的惯用命名：New + 类型名
func NewShortURLRepository(db *gorm.DB) *ShortURLRepository {
	return &ShortURLRepository{db: db}
}

// Create 插入一条新的短链接记录
// 【Go 知识点】error 是 Go 的内置接口（interface），表示错误
// Go 没有 try-catch，所有错误都通过返回值传递
// 调用方必须检查 error 是否为 nil
func (r *ShortURLRepository) Create(shortURL *model.ShortURL) error {
	// r.db.Create() 是 GORM 提供的插入方法
	// 相当于：INSERT INTO short_urls (short_code, original_url, ...) VALUES (?, ?, ...)
	// GORM 会自动把 struct 字段映射到表列
	// 插入成功后，shortURL.ID 会被自动回填（GORM 特性）
	return r.db.Create(shortURL).Error
}

// FindByShortCode 通过短码查询记录
// 返回值：(*model.ShortURL, error)
// 【Go 知识点】Go 函数可以返回多个值，这是最常见的模式：(结果, 错误)
// 调用方：result, err := repo.FindByShortCode("abc")
func (r *ShortURLRepository) FindByShortCode(code string) (*model.ShortURL, error) {
	// 声明一个空的 ShortURL 结构体
	var shortURL model.ShortURL

	// r.db.Where().First() 相当于：
	// SELECT * FROM short_urls WHERE short_code = ? LIMIT 1
	//
	// 【GORM 知识】
	// Where("short_code = ?", code) — ? 是占位符，防止 SQL 注入
	//   【学习要点】SQL 注入（SQL Injection）：如果直接拼接字符串
	//   如 "WHERE short_code = '" + code + "'"，攻击者可以传入 "'; DROP TABLE short_urls;--"
	//   参数化查询（?占位符）让数据库把 code 当作"值"而非"SQL 代码"，从根本上杜绝注入
	// First(&shortURL) — 查询结果填充到 shortURL 变量中（传指针才能修改）
	// .Error — 返回错误信息，分三种情况：
	//   1. nil → 查到了记录，shortURL 已被填充
	//   2. gorm.ErrRecordNotFound → 没有匹配的记录（正常业务场景，非故障）
	//   3. 其他错误 → 数据库连接断开、SQL 语法错误等（真正的异常）
	//   调用方需要区分 2 和 3，用 errors.Is(err, gorm.ErrRecordNotFound)
	err := r.db.Where("short_code = ?", code).First(&shortURL).Error
	if err != nil {
		return nil, err
	}

	return &shortURL, nil
}

// FindByOriginalURL 通过原始 URL 查询（检查是否已存在）
// 用途：用户提交一个已经缩短过的 URL 时，直接返回之前的短码
// 【学习要点】这个查询命中 idx_original_url 前缀索引
func (r *ShortURLRepository) FindByOriginalURL(url string) (*model.ShortURL, error) {
	var shortURL model.ShortURL

	// SELECT * FROM short_urls WHERE original_url = ? LIMIT 1
	err := r.db.Where("original_url = ?", url).First(&shortURL).Error
	if err != nil {
		return nil, err
	}

	return &shortURL, nil
}

// UpdateShortCode 更新记录的短码字段
// 用于创建记录后回填 Base62 编码的短码
// 相当于：UPDATE short_urls SET short_code = ? WHERE id = ?
func (r *ShortURLRepository) UpdateShortCode(shortURL *model.ShortURL) error {
	// Model(shortURL) 指定要更新的记录（通过主键定位）
	// Update("short_code", ...) 只更新 short_code 字段
	// 【GORM 知识】Update 只更新指定字段，比 Save 更安全（Save 会更新所有字段）
	return r.db.Model(shortURL).Update("short_code", shortURL.ShortCode).Error
}

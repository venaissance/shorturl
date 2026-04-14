// Package repository 的测试文件
//
// 【测试分类】这是"集成测试"（Integration Test），因为它连接了真实的 MySQL
// 和"单元测试"的区别：
//   - 单元测试：不依赖外部（数据库、网络、文件系统），速度快，纯逻辑
//   - 集成测试：依赖真实外部组件，速度慢，但能发现真实问题
//
// 【学习要点】测试金字塔（Test Pyramid）
//   单元测试 (多)  ← 底层，快，数量最多
//   集成测试 (中)  ← 中层，验证组件协作
//   E2E 测试 (少)  ← 顶层，慢，验证完整流程
//
// 【Go 测试知识】TestMain 函数
// 如果测试文件中定义了 TestMain，Go 会先调用它而不是直接跑测试
// 用途：在所有测试之前做初始化（如连接数据库），之后做清理
package repository

import (
	"log"
	"os"
	"testing"

	"github.com/user/shorturl/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// testDB 是测试用的数据库连接，所有测试共享
// 【Go 知识点】包级变量（package-level variable），在包内所有函数中可见
var testDB *gorm.DB

// TestMain 是测试的入口函数，在所有 Test 函数之前执行
// 【Go 知识点】m.Run() 运行所有测试，返回退出码
// os.Exit(code) 用返回的退出码退出，0=成功，非0=失败
func TestMain(m *testing.M) {
	// 连接测试数据库（注意：用 shorturl_test 而不是 shorturl）
	// 【最佳实践】测试用独立数据库，避免污染开发数据
	dsn := "root:root123@tcp(localhost:3306)/shorturl_test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		// 测试时关闭 SQL 日志，减少输出噪音
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to connect test database: %v", err)
	}
	testDB = db

	// 自动建表（测试数据库可能是空的）
	if err := testDB.AutoMigrate(&model.ShortURL{}); err != nil {
		log.Fatalf("Failed to migrate test database: %v", err)
	}

	// 运行所有测试
	code := m.Run()

	// 测试结束后清理：删除测试表
	// 【注意】也可以选择不删，方便调试时查看测试数据
	testDB.Exec("DROP TABLE IF EXISTS short_urls")

	os.Exit(code)
}

// setupTestRepo 每个测试前的初始化函数
// 清空表数据 + 创建 Repository 实例
// 【最佳实践】每个测试用例从干净状态开始，互不影响
func setupTestRepo(t *testing.T) *ShortURLRepository {
	// 【Go 知识点】t.Helper() 标记这是一个辅助函数
	// 如果测试失败，错误信息会指向调用 setupTestRepo 的那行，而不是这个函数内部
	// 类似于 Jest 中 expect 失败时指向 test 函数而不是 expect 内部
	t.Helper()

	// TRUNCATE 清空表数据并重置自增 ID
	// 比 DELETE FROM 更快，因为不逐行删除，直接释放数据页
	testDB.Exec("TRUNCATE TABLE short_urls")

	return NewShortURLRepository(testDB)
}

// TestCreate_Success 测试正常创建记录
func TestCreate_Success(t *testing.T) {
	repo := setupTestRepo(t)

	// 构造测试数据
	shortURL := &model.ShortURL{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	}

	// 执行创建
	err := repo.Create(shortURL)

	// 断言：没有错误
	if err != nil {
		t.Fatalf("Create() returned error: %v", err)
	}

	// 断言：ID 被自动回填（GORM 在 INSERT 后会把自增 ID 写回 struct）
	if shortURL.ID == 0 {
		t.Error("expected ID to be auto-filled after Create, got 0")
	}

	// 断言：CreatedAt 被自动填充
	if shortURL.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be auto-filled")
	}
}

// TestCreate_DuplicateShortCode 测试短码重复时应该报错
// 【学习要点】UNIQUE 约束在数据库层面保证数据一致性
// 即使应用层有 bug 漏掉了重复检查，数据库也能兜底
func TestCreate_DuplicateShortCode(t *testing.T) {
	repo := setupTestRepo(t)

	// 先创建一条记录
	first := &model.ShortURL{ShortCode: "dup123", OriginalURL: "https://first.com"}
	if err := repo.Create(first); err != nil {
		t.Fatalf("first Create() failed: %v", err)
	}

	// 再创建一条相同短码的记录，应该失败
	second := &model.ShortURL{ShortCode: "dup123", OriginalURL: "https://second.com"}
	err := repo.Create(second)

	// 断言：应该返回错误（违反 UNIQUE 约束）
	if err == nil {
		t.Error("expected error when creating duplicate short_code, got nil")
	}
}

// TestFindByShortCode_Found 测试能通过短码找到记录
func TestFindByShortCode_Found(t *testing.T) {
	repo := setupTestRepo(t)

	// 先插入一条数据
	original := &model.ShortURL{ShortCode: "find01", OriginalURL: "https://find-me.com"}
	repo.Create(original)

	// 通过短码查询
	result, err := repo.FindByShortCode("find01")

	// 断言
	if err != nil {
		t.Fatalf("FindByShortCode() returned error: %v", err)
	}
	if result.OriginalURL != "https://find-me.com" {
		t.Errorf("OriginalURL = %s, want https://find-me.com", result.OriginalURL)
	}
	if result.ID != original.ID {
		t.Errorf("ID = %d, want %d", result.ID, original.ID)
	}
}

// TestFindByShortCode_NotFound 测试查找不存在的短码
func TestFindByShortCode_NotFound(t *testing.T) {
	repo := setupTestRepo(t)

	// 查找一个不存在的短码
	result, err := repo.FindByShortCode("nonexist")

	// 断言：应该返回错误，result 应该是 nil
	if err == nil {
		t.Error("expected error when short_code not found, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}

// TestFindByOriginalURL_Found 测试通过原始 URL 查找
func TestFindByOriginalURL_Found(t *testing.T) {
	repo := setupTestRepo(t)

	// 先插入
	repo.Create(&model.ShortURL{ShortCode: "url01", OriginalURL: "https://original.com/page"})

	// 通过原始 URL 查询
	result, err := repo.FindByOriginalURL("https://original.com/page")

	if err != nil {
		t.Fatalf("FindByOriginalURL() returned error: %v", err)
	}
	if result.ShortCode != "url01" {
		t.Errorf("ShortCode = %s, want url01", result.ShortCode)
	}
}

// TestFindByOriginalURL_NotFound 测试查找不存在的 URL
func TestFindByOriginalURL_NotFound(t *testing.T) {
	repo := setupTestRepo(t)

	result, err := repo.FindByOriginalURL("https://not-exist.com")

	if err == nil {
		t.Error("expected error when original_url not found, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}

// TestUpdateShortCode 测试更新短码
func TestUpdateShortCode(t *testing.T) {
	repo := setupTestRepo(t)

	// 先插入一条记录
	shortURL := &model.ShortURL{ShortCode: "old001", OriginalURL: "https://update-test.com"}
	repo.Create(shortURL)

	// 修改短码
	shortURL.ShortCode = "new001"
	err := repo.UpdateShortCode(shortURL)

	if err != nil {
		t.Fatalf("UpdateShortCode() returned error: %v", err)
	}

	// 验证：用新短码能查到
	found, err := repo.FindByShortCode("new001")
	if err != nil {
		t.Fatalf("FindByShortCode(new) returned error: %v", err)
	}
	if found.OriginalURL != "https://update-test.com" {
		t.Errorf("OriginalURL = %s, want https://update-test.com", found.OriginalURL)
	}

	// 验证：用旧短码查不到了
	_, err = repo.FindByShortCode("old001")
	if err == nil {
		t.Error("expected old short_code to be not found after update")
	}
}

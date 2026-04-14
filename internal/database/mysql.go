// Package database 数据库连接管理
// 【架构知识】数据库连接应该在应用启动时创建，全局复用
// 不要在每个请求里创建新连接——连接创建很昂贵（TCP 握手 + 鉴权）
// GORM 内部维护了连接池（connection pool），自动管理连接的复用和回收
package database

import (
	"log"
	"time"

	"github.com/user/shorturl/configs"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitMySQL 初始化 MySQL 连接并返回 GORM 实例
// 【Go 知识点】*gorm.DB 是指针类型，表示"数据库连接实例的地址"
// 用指针是因为数据库连接是重量级资源，不应该被复制
func InitMySQL(cfg configs.DatabaseConfig) *gorm.DB {
	// 生成 DSN（Data Source Name）连接字符串
	dsn := cfg.DSN()

	// gorm.Open 创建数据库连接
	// mysql.Open(dsn) 指定使用 MySQL 驱动
	// &gorm.Config{...} 是 GORM 配置
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		// Logger 配置：开发环境打印所有 SQL，方便调试
		// 生产环境应该设为 logger.Silent 或 logger.Error
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		// log.Fatalf 打印错误信息后直接退出程序（os.Exit(1)）
		// 数据库连不上 → 服务无法工作 → 直接退出是合理的
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}

	// 获取底层的 sql.DB 对象，配置连接池参数
	//
	// 【学习要点】连接池（Connection Pool）原理
	// 类比前端：类似浏览器对同一域名的并发连接数限制（HTTP/1.1 默认 6 个）
	// 数据库连接创建成本高（TCP 三次握手 + MySQL 鉴权 ≈ 几毫秒），复用已有连接能大幅降低延迟
	//
	// 连接池的三个核心参数形成一个平衡三角：
	//   MaxOpenConns：上限，防止压垮数据库
	//   MaxIdleConns：缓冲，平衡复用率和资源占用
	//   ConnMaxLifetime：回收，防止僵尸连接
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get underlying sql.DB: %v", err)
	}

	// SetMaxOpenConns 最大打开连接数（活跃 + 空闲）
	// 限制同时打开的数据库连接数，防止打爆 MySQL
	//
	// 【学习要点】如何确定这个值？
	// 公式：单实例最大连接数 ≤ MySQL max_connections / 应用实例数
	// MySQL 默认 max_connections = 151
	// 假设部署 2 个应用实例：每个最多 75 个连接
	// 这里设 100 是本地开发的宽松值，生产环境需要根据实际计算
	//
	// 设太大的后果：MySQL 连接数耗尽，所有应用都无法连接
	// 设太小的后果：高并发时请求排队等连接，延迟飙升
	sqlDB.SetMaxOpenConns(100)

	// SetMaxIdleConns 最大空闲连接数
	// 空闲连接 = 已创建但当前没有在用的连接，保留在池中以备复用
	//
	// 太小（如 1）：大部分请求都要新建连接，池化形同虚设
	// 太大（如 100）：每个空闲连接占用 ~1MB 内存 + 一个 MySQL 线程
	// 经验值：MaxIdleConns ≈ MaxOpenConns 的 10%~25%
	//
	// 【注意】MaxIdleConns 必须 ≤ MaxOpenConns，否则多出的空闲连接设置无效
	sqlDB.SetMaxIdleConns(10)

	// SetConnMaxLifetime 连接最大生存时间
	// 超过这个时间的连接会被关闭并重新创建
	//
	// 为什么需要这个？
	// 1. MySQL 有 wait_timeout（默认 8 小时），超时会主动关闭连接
	//    如果应用还持有这个连接，下次用就会报错
	// 2. 负载均衡器（如 ProxySQL）可能有更短的超时时间
	// 3. 定期回收有助于负载均衡（连接可能被路由到不同的 MySQL 实例）
	//
	// 经验值：设为 MySQL wait_timeout 的一半以下，确保应用先主动回收
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("MySQL connected successfully")
	return db
}

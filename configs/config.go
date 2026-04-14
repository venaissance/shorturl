// Package configs 集中管理应用配置
// 【Go 知识点】每个 Go 文件开头都要声明 package，同一目录下的文件必须是同一个 package
package configs

// Config 应用配置结构体
// 【Go 知识点】struct 是 Go 的核心数据类型，类似 TypeScript 的 interface
// 大写字母开头 = 公开（exported），小写 = 私有（unexported）
type Config struct {
	Server   ServerConfig   // 服务器配置
	Database DatabaseConfig // 数据库配置
	Redis    RedisConfig    // Redis 缓存配置（Phase 2 新增）
}

// RedisConfig Redis 连接配置
type RedisConfig struct {
	Addr     string // Redis 地址，如 "localhost:6379"
	Password string // 密码，空字符串表示无密码
	DB       int    // 数据库编号（0-15）
}

// ServerConfig HTTP 服务器相关配置
type ServerConfig struct {
	Port string // 监听端口，如 ":8080"
}

// DatabaseConfig MySQL 连接相关配置
// 【学习要点】DSN（Data Source Name）是数据库连接字符串的标准格式
type DatabaseConfig struct {
	Host     string // 数据库主机地址
	Port     string // 数据库端口
	User     string // 用户名
	Password string // 密码
	DBName   string // 数据库名
}

// DSN 生成 MySQL 连接字符串
// 格式：user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
// 【Go 知识点】这是"方法"——绑定在 DatabaseConfig 类型上的函数
// (c DatabaseConfig) 叫做"接收者"（receiver），类似 JS 的 this
func (c DatabaseConfig) DSN() string {
	return c.User + ":" + c.Password +
		"@tcp(" + c.Host + ":" + c.Port + ")/" +
		c.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}

// DefaultConfig 返回本地开发环境的默认配置
// 【Go 知识点】函数名大写 = 可以被其他包调用（exported）
func DefaultConfig() *Config {
	// &Config{...} 返回指针（pointer），避免复制整个结构体
	// 【Go 知识点】Go 的指针类似 C，但没有指针运算，更安全
	// * 表示指针类型，& 表示取地址
	return &Config{
		Server: ServerConfig{
			Port: ":8080",
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "3306",
			User:     "root",
			Password: "root123",
			DBName:   "shorturl",
		},
		Redis: RedisConfig{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		},
	}
}

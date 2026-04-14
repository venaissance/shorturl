-- ============================================================
-- 短链接服务 - 数据库初始化脚本
-- ============================================================
-- 【学习要点】数据库设计需要考虑：
--   1. 主键策略：自增 vs UUID vs Snowflake
--   2. 索引设计：查询模式决定索引
--   3. 字段类型：够用就好，避免浪费空间
--   4. 字符集：utf8mb4 支持完整 Unicode
-- ============================================================

USE shorturl;

-- 短链接映射表
-- 这是整个系统最核心的表，存储 "短码 <-> 原始URL" 的映射关系
CREATE TABLE IF NOT EXISTS `short_urls` (
    -- 【主键】使用自增 BIGINT
    -- 为什么不用 UUID？
    --   1. UUID 是 36 字节字符串，BIGINT 只要 8 字节，索引更紧凑
    --   2. 自增主键让 B+ 树顺序插入，避免页分裂（page split），写入性能更好
    --   3. 我们的短码是通过 Base62(id) 生成的，需要数字类型的主键
    -- 为什么用 BIGINT 而不是 INT？
    --   INT 最大约 21 亿，对于大型短链接服务不够用
    --   BIGINT 最大约 922 亿亿，足够用到地球毁灭
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,

    -- 【短码】Base62 编码后的短字符串，如 "aB3x9K"
    -- VARCHAR(16)：Snowflake ID 的 Base62 编码最多 11 位，留余量
    -- UNIQUE 索引：短码必须全局唯一，也是最高频的查询字段
    `short_code` VARCHAR(16) NOT NULL,

    -- 【原始URL】用户提交的长链接
    -- VARCHAR(2048)：URL 的事实标准最大长度
    -- 为什么不用 TEXT？VARCHAR 可以建索引，TEXT 不行（或需要前缀索引）
    `original_url` VARCHAR(2048) NOT NULL,

    -- 【创建时间】记录创建时间，用于数据分析和过期清理
    -- CURRENT_TIMESTAMP：MySQL 自动填充，应用层不需要关心
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- 【更新时间】自动更新，方便追踪记录变更
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    -- 【过期时间】可选字段，NULL 表示永不过期
    -- 支持短链过期是一个常见的产品需求
    `expires_at` TIMESTAMP NULL DEFAULT NULL,

    -- 主键
    PRIMARY KEY (`id`),

    -- 【唯一索引】短码查询（GET /:code 跳转）
    -- 这是 QPS 最高的查询：SELECT original_url FROM short_urls WHERE short_code = ?
    -- 唯一索引保证 O(log n) 查找 + 数据一致性
    UNIQUE KEY `uk_short_code` (`short_code`),

    -- 【普通索引】按原始 URL 查询（判断是否已经生成过短链）
    -- 前缀索引：只索引前 100 个字符，节省空间
    -- 为什么用前缀索引？完整 URL 可能 2048 字节，索引太大影响性能
    -- 代价：前缀索引不能用于 ORDER BY 和 GROUP BY
    KEY `idx_original_url` (`original_url`(100))

) ENGINE=InnoDB                         -- InnoDB：支持事务、行锁、外键（MyISAM 不支持）
  DEFAULT CHARSET=utf8mb4               -- 4 字节 Unicode，支持 emoji
  COLLATE=utf8mb4_unicode_ci            -- 大小写不敏感排序（ci = case insensitive）
  COMMENT='短链接映射表';

-- ============================================================
-- 【延伸】未来分库分表策略：
--   当单表超过 5000 万行时考虑分表
--   分片键（Shard Key）选择：short_code 的 hash
--   为什么不用 id？因为查询都是通过 short_code，用 id 分片会导致跨片查询
--   分 16 或 64 张表，通过 CRC32(short_code) % N 路由
-- ============================================================

# Contributing

感谢你对本项目的关注！以下是参与贡献的指南。

## 开发环境设置

### 前置依赖

- Go 1.23+
- Docker & Docker Compose
- Make

### 本地启动

```bash
# 1. 克隆仓库
git clone https://github.com/venaissance/shorturl.git
cd micro-services-learn

# 2. 安装 Go 依赖
make deps

# 3. 启动 MySQL 和 Redis
make db-up

# 4. 运行服务
make run
```

服务启动后访问 `http://localhost:8080`。

### 运行测试

```bash
make test
```

测试使用 SQLite 内存数据库，无需外部依赖即可运行。

## 提交规范

本项目遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <subject>

<body>
```

### Type

| 类型 | 说明 |
|------|------|
| `feat` | 新功能 |
| `fix` | Bug 修复 |
| `docs` | 文档变更 |
| `style` | 代码格式（不影响逻辑） |
| `refactor` | 重构（非新功能、非修复） |
| `perf` | 性能优化 |
| `test` | 测试相关 |
| `chore` | 构建/CI/辅助工具变更 |

### 示例

```
feat(cache): add Redis cache layer for URL resolution
fix(handler): return 404 instead of 500 for expired URLs
docs(readme): add architecture diagram
```

## 分支策略

- `main` — 稳定分支，通过 CI 后合入
- `feat/<name>` — 功能分支
- `fix/<name>` — 修复分支

## Pull Request 流程

1. Fork 仓库并创建功能分支
2. 编写代码和测试
3. 确保 `make test` 全部通过
4. 提交 PR 并描述变更内容
5. 等待 CI 通过和代码审查

## 代码风格

- 遵循 Go 官方编码规范（`gofmt`、`golangci-lint`）
- 每个导出的函数和类型必须有注释
- 测试文件与源文件放在同一包下，以 `_test.go` 结尾

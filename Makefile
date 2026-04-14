# Makefile — 项目常用命令集合
# 使用方式：make <target>，例如 make run, make test
# 类比前端：类似 package.json 的 scripts 字段
# 区别：Makefile 支持依赖关系（target A 依赖 target B 先执行）

# .PHONY 声明这些 target 不是文件名（避免和同名文件冲突）
# 【为什么需要？】如果目录下有个叫 "test" 的文件，make test 会认为目标已是最新而不执行
.PHONY: run build test clean deps db-up db-down db-reset help

# 默认目标：直接输入 make 时执行
.DEFAULT_GOAL := help

# ============================================================
# 依赖管理（类比 npm install）
# ============================================================

## deps: 下载并整理依赖
deps:
	go mod tidy

# ============================================================
# 开发常用命令
# ============================================================

## run: 启动服务（开发模式，不生成二进制，类比 npx ts-node）
run:
	go run cmd/api/main.go

## build: 编译成二进制文件（类比 npm run build）
build:
	go build -o bin/shorturl cmd/api/main.go

## test: 运行所有测试（类比 npm test）
test:
	go test ./... -v

## clean: 清理编译产物
clean:
	rm -rf bin/

# ============================================================
# 数据库管理
# ============================================================

## db-up: 启动 MySQL（Docker）
db-up:
	docker compose up -d mysql

## db-down: 停止 MySQL
db-down:
	docker compose down

## db-reset: 重置数据库（删除数据重新初始化）
db-reset:
	docker compose down -v
	rm -rf mysql-data
	docker compose up -d mysql

# ============================================================
# 帮助信息
# ============================================================

## help: 显示帮助
help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  deps      下载并整理依赖"
	@echo "  run       启动服务（开发模式）"
	@echo "  build     编译成二进制文件"
	@echo "  test      运行所有测试"
	@echo "  clean     清理编译产物"
	@echo "  db-up     启动 MySQL（Docker）"
	@echo "  db-down   停止 MySQL"
	@echo "  db-reset  重置数据库"

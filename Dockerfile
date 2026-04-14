# Dockerfile — 多阶段构建（Multi-Stage Build）
#
# 【架构知识】为什么用多阶段构建？
# Go 编译后是单个二进制文件，不需要运行时环境（不像 Node.js 需要 node_modules）
# 但编译需要 Go SDK（~500MB），运行只需要一个极简系统（~5MB）
#
# 多阶段构建的好处：
#   构建镜像：golang:1.23（~800MB）— 编译代码
#   运行镜像：alpine:3.19（~5MB）— 只放编译好的二进制
#   最终镜像大小：~15MB vs 单阶段 ~800MB
#
# 【学习要点】Docker 镜像层缓存
# Dockerfile 每一条指令都会生成一个"层"（layer）
# 如果某一层没变化，Docker 会使用缓存，跳过重新执行
# 所以把不常变的放前面（如 COPY go.mod），常变的放后面（如 COPY .）
# 这样修改代码后重新构建，只有后面几层需要重新执行

# ============================================================
# 第一阶段：构建（Builder）
# ============================================================
# 使用 Go 官方镜像作为构建环境
# AS builder 给这个阶段起名，后面可以引用
FROM golang:1.23-alpine AS builder

# 安装编译需要的系统工具
# 【注意】alpine 是精简版 Linux，默认不带 gcc
# CGO_ENABLED=0 可以避免对 C 库的依赖，但有些包需要
RUN apk add --no-cache gcc musl-dev

# 设置工作目录
# 【Go 知识点】WORKDIR 类似 cd，后续命令都在这个目录执行
WORKDIR /app

# 先复制依赖文件，利用 Docker 层缓存
# 如果 go.mod 和 go.sum 没变，这一层会使用缓存
# 避免每次修改代码都重新下载依赖（go mod download 很慢）
COPY go.mod go.sum ./
RUN go mod download

# 复制全部源代码
COPY . .

# 编译 Go 程序
# 【Go 知识点】CGO_ENABLED=0 禁用 CGO（C 语言互操作）
#   好处：生成的二进制完全静态链接，不依赖系统 C 库
#   可以在 scratch 或 alpine 等极简镜像中运行
# -ldflags="-s -w" 优化二进制大小：
#   -s 去掉符号表（symbol table）
#   -w 去掉调试信息（DWARF）
#   效果：二进制体积减少 ~30%
# -o /app/shorturl 指定输出路径
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/shorturl \
    cmd/api/main.go

# ============================================================
# 第二阶段：运行（Runner）
# ============================================================
# alpine 是极简 Linux 发行版（~5MB）
# 【学习要点】为什么不用 scratch（空镜像）？
# scratch 什么都没有（没有 shell、没有 ca-certificates）
# alpine 有基本工具，方便调试：docker exec -it <container> sh
# 生产环境可以考虑 distroless 镜像（Google 维护，比 alpine 更安全）
FROM alpine:3.19

# 安装 CA 证书（HTTPS 请求需要）和时区数据
# 【注意】不安装 ca-certificates，程序无法发起 HTTPS 请求（如调用第三方 API）
RUN apk add --no-cache ca-certificates tzdata

# 设置时区（日志时间显示为北京时间）
ENV TZ=Asia/Shanghai

# 创建非 root 用户运行应用
# 【学习要点】安全最佳实践：容器内不用 root 运行
# 如果应用被攻破，攻击者只有 appuser 的权限，不能控制整个容器
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# 从 builder 阶段复制编译好的二进制
# --from=builder 引用第一阶段的产物
# 只复制二进制文件，不复制源代码和 Go SDK
COPY --from=builder /app/shorturl /usr/local/bin/shorturl

# 切换到非 root 用户
USER appuser

# 声明容器监听的端口（文档性质，不实际暴露端口）
# 实际端口暴露需要 docker run -p 或 docker-compose ports
EXPOSE 8080

# 健康检查
# 【学习要点】容器健康检查 vs K8s 健康检查
# Dockerfile 的 HEALTHCHECK 被 Docker 使用
# K8s 的 livenessProbe/readinessProbe 会覆盖这个设置
# 两者不冲突，但 K8s 环境下通常只配 K8s 的探针
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1

# 启动命令
# 【Go 知识点】Go 编译后是单个二进制，直接运行即可
# 不需要 go run、不需要 node_modules、不需要 JVM
CMD ["shorturl"]

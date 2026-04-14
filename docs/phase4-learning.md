# Phase 4 学习笔记：容器化部署

## 目录

- [从 Phase 3 到 Phase 4：为什么需要容器化？](#从-phase-3-到-phase-4为什么需要容器化)
- [一、Docker 核心概念](#一docker-核心概念)
- [二、Dockerfile 逐行详解](#二dockerfile-逐行详解)
- [三、Docker Compose 编排详解](#三docker-compose-编排详解)
- [四、Kubernetes 核心概念](#四kubernetes-核心概念)
- [五、K8s 三种探针详解](#五k8s-三种探针详解)
- [六、滚动更新与零停机部署](#六滚动更新与零停机部署)
- [七、数据持久化：Named Volume vs Bind Mount](#七数据持久化named-volume-vs-bind-mount)
- [八、常用命令速查](#八常用命令速查)
- [九、Phase 3 → Phase 4 改进总结](#九phase-3--phase-4-改进总结)
- [十、Phase 4 的不足和 Phase 5 方向](#十phase-4-的不足和-phase-5-方向)

---

## 从 Phase 3 到 Phase 4：为什么需要容器化？

Phase 3 实现了微服务拆分（模拟），但留下了几个现实问题：

```
Phase 3 遗留问题                         Phase 4 怎么解决
─────────────────────────               ──────────────────────
❶ "在我机器上能跑"                       → Docker 镜像打包一切依赖
   Go/MySQL/Redis 版本不一致
   新人搭环境要半天

❷ 手动启动三个终端跑三个服务              → docker compose up -d 一条命令
   启动顺序还可能出错

❸ 没有健康检查                           → Docker HEALTHCHECK + K8s 探针
   服务挂了只能靠人肉发现                   自动检测和重启

❹ 配置硬编码 / 散落在 .env 文件中         → ConfigMap + 环境变量注入
                                           代码和配置彻底分离

❺ 没有扩缩容和零停机更新                  → K8s Deployment + 滚动更新
   升级 = 停服务 + 重启
```

---

## 一、Docker 核心概念

### Docker 三大核心概念

Docker 的三个核心概念和前端工程师熟悉的 npm 生态高度类似：

```
┌─────────────────────────────────────────────────────────┐
│                     Docker 概念类比                       │
├───────────────┬───────────────┬─────────────────────────┤
│   Docker      │   npm 类比    │   说明                   │
├───────────────┼───────────────┼─────────────────────────┤
│   镜像        │   npm package │   只读模板，包含运行环境  │
│   (Image)     │   (.tgz)     │   + 代码 + 依赖          │
├───────────────┼───────────────┼─────────────────────────┤
│   容器        │   node_modules│   镜像的运行实例          │
│   (Container) │   (安装后)    │   可读写，有自己的状态    │
├───────────────┼───────────────┼─────────────────────────┤
│   仓库        │   npm registry│   存储和分发镜像          │
│   (Registry)  │   (npmjs.com) │   Docker Hub / ECR / ACR │
└───────────────┴───────────────┴─────────────────────────┘
```

| Docker 概念 | npm 类比 | 说明 |
|------------|---------|------|
| Image（镜像） | npm package (.tgz) | 只读模板，包含运行所需的一切 |
| Container（容器） | node_modules（安装后的包） | 镜像的运行实例，可以启停 |
| Registry（仓库） | npmjs.com | 存储和分发镜像的中心 |
| Dockerfile | package.json + build script | 描述如何构建镜像 |
| docker build | npm pack | 构建镜像 |
| docker run | npm start / node app.js | 运行容器 |
| docker pull | npm install | 从仓库拉取镜像 |
| docker push | npm publish | 发布镜像到仓库 |
| docker-compose | npm scripts（组合多个命令） | 编排多个容器 |

### 镜像的分层结构

```
┌──────────────────────────────────┐
│  Layer 5: CMD ["shorturl"]       │ ← 启动命令
├──────────────────────────────────┤
│  Layer 4: COPY --from=builder    │ ← 复制编译产物
├──────────────────────────────────┤
│  Layer 3: RUN adduser            │ ← 创建用户
├──────────────────────────────────┤
│  Layer 2: RUN apk add            │ ← 安装依赖
├──────────────────────────────────┤
│  Layer 1: FROM alpine:3.19       │ ← 基础镜像
└──────────────────────────────────┘

每层都有缓存！如果某层没变化，Docker 跳过重新执行
类比前端：类似 webpack 的 module cache
如果源文件没改，对应 chunk 直接用缓存
```

**【学习要点】层缓存是 Docker 构建速度的关键**。把不常变的指令放前面（如安装依赖），常变的放后面（如复制代码）。这和前端把 vendor chunk 和 app chunk 分开打包是同样的思路。

---

## 二、Dockerfile 逐行详解

### Multi-Stage Build（多阶段构建）

**【学习要点】为什么需要多阶段构建？**

Go 的编译需要 Go SDK（~800MB），但运行只需要一个二进制文件（~15MB）。如果把编译环境也打进最终镜像，镜像会非常大。

```
单阶段构建：
  golang:1.23（800MB）+ 源码 + 编译产物 = ~800MB 镜像

多阶段构建：
  阶段 1: golang:1.23（800MB）→ 编译 → 产出二进制
  阶段 2: alpine:3.19（5MB）+ 二进制 = ~15MB 镜像
                                        体积缩小 50 倍！
```

前端类比：类似 CI 中编译 TypeScript → 只部署 JS 产物到 CDN。你不会把 node_modules 也部署上去。

### 第一阶段：构建（Builder）

```dockerfile
# 使用 Go 官方镜像作为构建环境
# AS builder 给这个阶段命名，后面可以引用
FROM golang:1.23-alpine AS builder

# 安装编译需要的系统工具（alpine 精简版不带 gcc）
RUN apk add --no-cache gcc musl-dev

# 设置工作目录（类似 cd，后续命令都在这个目录执行）
WORKDIR /app

# 先复制依赖文件（利用 Docker 层缓存）
# 如果 go.mod 没变，go mod download 这一层会使用缓存
# 避免每次改代码都重新下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制全部源代码（这层经常变化，放在后面）
COPY . .

# 编译 Go 程序
# CGO_ENABLED=0  禁用 C 语言互操作 → 生成完全静态链接的二进制
# -ldflags="-s -w"  去掉符号表和调试信息 → 体积减少 ~30%
# -o /app/shorturl  指定输出路径
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/shorturl \
    cmd/api/main.go
```

**Dockerfile 指令速查**：

| 指令 | 作用 | 前端类比 |
|------|------|---------|
| `FROM` | 指定基础镜像 | `FROM node:18`（起点） |
| `WORKDIR` | 设置工作目录 | `cd /app` |
| `COPY` | 复制文件到镜像 | 把源码放入构建环境 |
| `RUN` | 执行命令 | `npm install` / `npm run build` |
| `ENV` | 设置环境变量 | `.env` 文件 |
| `EXPOSE` | 声明端口（文档性质） | package.json 的 port 配置 |
| `CMD` | 容器启动命令 | `npm start` |
| `HEALTHCHECK` | 健康检查 | 定期 curl 检查服务是否正常 |
| `AS builder` | 命名构建阶段 | - |
| `--from=builder` | 从其他阶段复制文件 | 只取构建产物 |

### 第二阶段：运行（Runner）

```dockerfile
# alpine 是极简 Linux（~5MB），够运行 Go 二进制
# 为什么不用 scratch（完全空镜像）？
# scratch 什么都没有（无 shell、无 ca-certificates），无法调试
# alpine 有基本工具，可以 docker exec -it <container> sh 进去调试
FROM alpine:3.19

# 安装 CA 证书（HTTPS 请求需要）和时区数据
RUN apk add --no-cache ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

# 创建非 root 用户（安全最佳实践）
# 如果应用被攻破，攻击者只有 appuser 权限，不能控制容器
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# 从 builder 阶段复制编译好的二进制
# 只复制这一个文件，不复制源码和 Go SDK
COPY --from=builder /app/shorturl /usr/local/bin/shorturl

# 切换到非 root 用户
USER appuser

# 声明端口（文档性质，不实际暴露，需要 docker run -p）
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1

# 启动命令
CMD ["shorturl"]
```

### Go vs Node.js 的 Docker 对比

```
Go 应用:
  构建：golang:1.23 (800MB) → 编译为单个二进制
  运行：alpine:3.19 (5MB) + 二进制 (10MB) = ~15MB
  特点：不需要运行时，静态链接

Node.js 应用:
  构建：node:18 (900MB) → npm install + build
  运行：node:18-slim (180MB) + node_modules + dist = ~300MB+
  特点：需要 Node.js 运行时 + node_modules

Go 镜像是 Node.js 的 1/20，这是 Go 在容器化场景的巨大优势
```

---

## 三、Docker Compose 编排详解

### 为什么需要 Docker Compose？

短链接服务需要 3 个组件同时运行：App + MySQL + Redis。手动一个个启动容器太麻烦，Docker Compose 用一个 YAML 文件定义所有服务，一条命令全部启动。

```
没有 Compose（需要 3 条命令）：
  docker run mysql ...
  docker run redis ...
  docker run shorturl ...  // 还要手动配置网络和依赖

有了 Compose（1 条命令）：
  docker compose up -d    // 自动创建网络、按顺序启动、健康检查
```

### 架构图

```
┌─── Docker Compose 管理范围 ──────────────────────────────────┐
│                                                              │
│  ┌───────────────┐                                           │
│  │     App       │                                           │
│  │  shorturl:8080│ ────── mysql:3306 ──────┐                 │
│  │               │ ────── redis:6379 ──┐   │                 │
│  │  build: .     │                     │   │                 │
│  └───────────────┘                     │   │                 │
│                                        │   │                 │
│  ┌───────────────┐               ┌─────┴───┴─────┐          │
│  │    Redis      │               │    MySQL       │          │
│  │  redis:7      │               │  mysql:8.0     │          │
│  │  :6379        │               │  :3306         │          │
│  │               │               │                │          │
│  │  redis-data   │               │ ./mysql-data   │          │
│  │  (Volume)     │               │ (Bind Mount)   │          │
│  └───────────────┘               └────────────────┘          │
│                                                              │
│  ← Docker 自动创建内部网络，服务名就是 DNS 名 →               │
└──────────────────────────────────────────────────────────────┘
```

### 完整 docker-compose.yml 逐块讲解

#### App 服务

```yaml
services:
  app:
    build:
      context: .              # 构建上下文：当前目录（Dockerfile 所在位置）
      dockerfile: Dockerfile  # 使用哪个 Dockerfile
    container_name: shorturl-app
    ports:
      - "8080:8080"           # 宿主机:容器 端口映射
    environment:
      # 容器内通过服务名访问其他容器
      # Docker Compose 自动创建网络 + DNS
      # 所以不用 localhost，而用服务名
      - DB_HOST=mysql         # 不是 localhost:3306！
      - DB_PORT=3306
      - REDIS_ADDR=redis:6379 # 不是 localhost:6379！
      - DB_USER=root
      - DB_PASSWORD=root123
      - DB_NAME=shorturl
      - SERVER_PORT=:8080
    depends_on:
      mysql:
        condition: service_healthy  # 等 MySQL 健康检查通过才启动
      redis:
        condition: service_healthy  # 等 Redis 健康检查通过才启动
    restart: unless-stopped    # 崩溃自动重启（除非手动 stop）
    deploy:
      resources:
        limits:
          memory: 256M         # 最大内存 256MB
          cpus: "0.5"          # 最多 0.5 个 CPU
```

**【学习要点】depends_on 的两种用法**

```yaml
# 简单版：只保证启动顺序，不保证服务就绪
depends_on:
  - mysql

# 完整版：等健康检查通过才启动（推荐）
depends_on:
  mysql:
    condition: service_healthy
```

类比前端：简单版就像 `import` 只保证文件加载顺序。完整版就像 `await` 确保模块初始化完成再继续。

#### MySQL 服务

```yaml
  mysql:
    image: mysql:8.0
    container_name: shorturl-mysql
    environment:
      MYSQL_ROOT_PASSWORD: root123    # root 密码
      MYSQL_DATABASE: shorturl        # 自动创建数据库
      MYSQL_CHARSET: utf8mb4          # 支持 emoji
    ports:
      - "3306:3306"
    volumes:
      - ./mysql-data:/var/lib/mysql                           # Bind Mount（数据持久化）
      - ./scripts/init.sql:/docker-entrypoint-initdb.d/init.sql  # 首次启动自动执行
    command: --default-authentication-plugin=mysql_native_password
    # MySQL 8.0 默认用 caching_sha2_password，部分客户端不支持
    # 显式指定 mysql_native_password 兼容性更好
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 10s    # 每 10 秒检查
      timeout: 5s      # 超时 5 秒算失败
      retries: 3       # 连续 3 次失败标记 unhealthy
```

#### Redis 服务

```yaml
  redis:
    image: redis:7-alpine
    container_name: shorturl-redis
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data                              # Named Volume
    command: redis-server --appendonly yes             # 开启 AOF 持久化
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 3
```

### Docker Compose 关键配置速查

| 配置 | 说明 | 前端类比 |
|------|------|---------|
| `build.context` | 构建上下文目录 | webpack 的 context |
| `ports` | 端口映射 | dev server 的 port |
| `environment` | 环境变量 | `.env` 文件 |
| `depends_on` | 启动依赖顺序 | package.json 的 dependencies |
| `healthcheck` | 健康检查 | CI 中的 wait-on |
| `volumes` | 数据持久化 | 持久化 localStorage |
| `restart` | 重启策略 | PM2 的 --restart-delay |
| `deploy.resources` | 资源限制 | - |

### 服务发现机制

```
容器间通信流程：

  App 容器                Docker DNS                MySQL 容器
  ┌──────┐    ① mysql:3306    ┌──────┐    ② 172.18.0.2:3306   ┌──────┐
  │ App  │ ────────────────→ │ DNS  │ ──────────────────────→ │MySQL │
  └──────┘    域名解析        └──────┘    返回容器 IP           └──────┘

Docker Compose 自动为所有服务创建一个网络
服务名（mysql/redis）自动注册为 DNS 名
应用代码中直接用服务名连接，不用关心 IP
```

前端类比：类似开发时 `proxy` 配置把 `/api` 代理到后端服务，应用不用关心后端的真实地址。

---

## 四、Kubernetes 核心概念

### 为什么需要 K8s？前端部署的对照思考

前端部署通常很简单：`npm run build` → 产物丢到 Vercel / Nginx / CDN，就结束了。因为前端是**静态资源**，CDN 天然提供了多副本、负载均衡、自动容灾。

后端服务不一样——它是**有状态的进程**（连着数据库、占着内存），面对的问题是：

```
前端部署（Vercel/CDN）自动帮你做的事    后端部署需要自己解决
────────────────────────────────────   ───────────────────────
CDN 全球多节点 → 天然多副本              谁来管多个 App 副本？
边缘节点挂了 → CDN 自动切换              进程挂了谁来重启？
发布新版 → Vercel 自动灰度/回滚          怎么做到零停机更新？
流量暴涨 → CDN 自动扩容                  怎么根据 QPS 自动扩缩容？
```

Docker Compose 解决了"一条命令启动所有服务"，但它只管**一台机器**。当你需要上面这些能力时，就需要 Kubernetes：

```
Docker Compose：一台机器上编排多个容器（开发和测试环境够用）
Kubernetes：多台机器上编排多个容器（生产环境需要）
```

K8s 本质上就是后端世界的 "Vercel"——帮你管副本数、自动重启、零停机更新、负载均衡。只不过它更底层、更通用，所以配置也更复杂。

### 本地 Compose vs 生产 K8s

```
开发阶段：docker compose up -d
  ✅ 简单，一个 YAML 搞定
  ✅ 本地跑 App + MySQL + Redis
  ❌ 单机，没有高可用
  ❌ 没有自动扩缩容

生产阶段：kubectl apply -f k8s/
  ✅ 多副本（replicas: 3）
  ✅ 自动重启（探针检测）
  ✅ 零停机更新（滚动发布）
  ✅ 负载均衡（Service）
  ❌ 配置复杂，学习曲线陡峭

两者不是替代关系，而是不同阶段用不同工具：
  Compose = 开发/测试环境的"快速启动器"
  K8s     = 生产环境的"运维自动化平台"
```

前端类比：就像你本地用 `npm run dev` 开发，但生产不会把 dev server 部署上去——你会用 Vercel/Nginx。Compose 和 K8s 的关系也是如此。

### K8s 核心概念对照表

```
┌─────────────────────────────────────────────────────────┐
│                    K8s 层级关系                           │
│                                                          │
│  Deployment ──→ ReplicaSet ──→ Pod ──→ Container        │
│  (期望状态)     (维护副本数)    (调度单位)  (实际进程)      │
│                                                          │
│  类比：                                                   │
│  PM2 config ──→ cluster ──→ worker ──→ node process     │
└─────────────────────────────────────────────────────────┘
```

| K8s 概念 | 说明 | 前端/运维类比 |
|---------|------|-------------|
| **Pod** | 最小调度单位，包含 1 个或多个容器 | 一个 Docker 容器（通常 1 Pod = 1 容器） |
| **Deployment** | 管理 Pod 的创建、更新、扩缩容 | PM2 的 cluster mode 配置 |
| **ReplicaSet** | 维持指定数量的 Pod 副本 | `pm2 start app.js -i 3`（保持 3 个进程） |
| **Service** | 稳定的网络入口 + 负载均衡 | Nginx upstream（反向代理 + 负载均衡） |
| **ConfigMap** | 非敏感配置（端口、地址） | `.env.production` 文件 |
| **Secret** | 敏感配置（密码、Key） | `.env.local`（不入 git） |
| **Namespace** | 资源隔离 | 不同环境的 `.env` 文件 |
| **Ingress** | HTTP 路由层（域名/路径转发） | Nginx 的 `server_name` + `location` |
| **Node** | 集群中的一台机器 | 一台服务器 |

### Deployment 配置详解

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shorturl-api
  labels:
    app: shorturl
spec:
  replicas: 3              # 同时运行 3 个 Pod
  selector:
    matchLabels:
      app: shorturl         # 管理带有 app:shorturl 标签的 Pod
  template:
    metadata:
      labels:
        app: shorturl
    spec:
      containers:
      - name: shorturl-api
        image: shorturl:latest
        imagePullPolicy: Never  # 本地镜像，不从远程拉取
        ports:
        - containerPort: 8080
        envFrom:
        - configMapRef:
            name: shorturl-config  # 从 ConfigMap 注入环境变量
```

### 资源管理（requests vs limits）

```yaml
resources:
  requests:                # 调度保证（K8s 根据 requests 决定 Pod 放哪个 Node）
    cpu: "100m"            # 100 毫核 = 0.1 个 CPU
    memory: "64Mi"         # 64 MiB 内存
  limits:                  # 硬上限（超了会被限制/杀死）
    cpu: "500m"            # 最多 0.5 个 CPU
    memory: "128Mi"        # 最多 128 MiB（超了 OOM Kill）
```

**资源单位说明**：

| 单位 | 含义 | 举例 |
|------|------|------|
| `100m` CPU | 100 毫核 = 0.1 核 | 约等于 1/10 的 CPU 算力 |
| `1` CPU | 1 核 | 一个完整的 CPU 核心 |
| `64Mi` 内存 | 64 MiB (Mebibyte) | 约 67MB |
| `128Mi` 内存 | 128 MiB | 约 134MB |

```
requests vs limits 直觉理解：

requests（保底承诺）：
  "这个 Pod 至少需要 0.1 核 CPU 和 64Mi 内存"
  K8s 调度器保证 Node 有这么多空余资源才会把 Pod 放上去

limits（硬上限）：
  "这个 Pod 最多只能用 0.5 核 CPU 和 128Mi 内存"
  超过 CPU limits → 被节流（throttle），变慢但不死
  超过 Memory limits → OOM Kill（直接杀掉），然后重启

前端类比：
  requests 类似 CSS 的 min-width（最低保证）
  limits 类似 CSS 的 max-width（不能超过）
```

### Service 配置详解

```yaml
apiVersion: v1
kind: Service
metadata:
  name: shorturl-service
spec:
  type: ClusterIP           # 集群内部访问
  selector:
    app: shorturl            # 把流量转发给 label=shorturl 的 Pod
  ports:
  - port: 8080               # Service 暴露的端口
    targetPort: 8080          # Pod 的端口
  sessionAffinity: None       # 无状态服务，请求随机分配
```

**Service 类型对比**：

```
ClusterIP（默认）:  集群内部访问
  其他 Pod → shorturl-service:8080 → Pod1/Pod2/Pod3

NodePort:  每个 Node 开放端口
  外部 → Node IP:30080 → Service → Pod

LoadBalancer:  云厂商负载均衡器
  外部 → AWS ELB → Service → Pod

Ingress:  HTTP 路由层（最推荐）
  外部 → api.example.com → Ingress → Service → Pod
```

### ConfigMap 配置管理

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: shorturl-config
data:
  DB_HOST: "mysql-service"
  DB_PORT: "3306"
  DB_USER: "root"
  DB_NAME: "shorturl"
  REDIS_ADDR: "redis-service:6379"
  SERVER_PORT: ":8080"
  LOG_LEVEL: "info"
```

**【学习要点】12-Factor App 第三条：Config**

"配置应该存储在环境中"，不应该硬编码在代码里。同一份代码 + 不同的 ConfigMap = 不同环境。

```
前端类比：
  .env.development  → ConfigMap (dev namespace)
  .env.staging      → ConfigMap (staging namespace)
  .env.production   → ConfigMap (production namespace)
  代码不变，只换配置
```

**ConfigMap vs Secret**：

| 类型 | 存储内容 | 编码 | 示例 | 前端类比 |
|------|---------|------|------|---------|
| ConfigMap | 非敏感配置 | 明文 | 数据库地址、端口 | `.env` 文件 |
| Secret | 敏感配置 | Base64 | 密码、API Key | `.env.local`（不入 git） |

---

## 五、K8s 三种探针详解

### 探针概览

```
容器生命周期与探针关系：

  容器启动 ──────────────────────────────── 运行中 ──────── 终止
     │                                         │
     │ Startup Probe                           │ Liveness Probe
     │ "启动完了吗？"                           │ "还活着吗？"
     │ 失败 → 等待                              │ 失败 → 重启
     │ 成功 → 开启 Liveness + Readiness         │
     │                                         │ Readiness Probe
     │                                         │ "能接流量吗？"
     │                                         │ 失败 → 移除流量
     ▼                                         ▼
```

### 三种探针对比表

| 探针 | 问的问题 | 失败动作 | 何时开始 | 典型场景 |
|------|---------|---------|---------|---------|
| **Startup** | "启动完了吗？" | 继续等待 | 容器创建后 | 启动慢的应用（加载大模型、建索引） |
| **Liveness** | "还活着吗？" | **重启**容器 | Startup 成功后 | 死锁、内存泄漏、无限循环 |
| **Readiness** | "能接流量吗？" | **摘除**流量 | Startup 成功后 | DB 连接断开、依赖服务不可用 |

### 配置详解

```yaml
# Startup Probe（启动探针）
# 保护启动慢的容器，在它成功之前 Liveness 和 Readiness 不会执行
startupProbe:
  httpGet:
    path: /health
    port: 8080
  periodSeconds: 5          # 每 5 秒检查一次
  failureThreshold: 12      # 最多等 5s x 12 = 60 秒启动

# Liveness Probe（存活探针）
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 10   # 启动后等 10 秒开始探测
  periodSeconds: 15          # 每 15 秒探测一次
  timeoutSeconds: 3          # 单次超时 3 秒
  failureThreshold: 3       # 连续 3 次失败 → 重启

# Readiness Probe（就绪探针）
readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 10
  timeoutSeconds: 3
  failureThreshold: 3       # 连续 3 次失败 → 从 Service 中摘除
```

### 探针时间线示例

```
容器启动
  │
  ├── 0s:  Startup Probe 开始（每 5s 检查）
  │        Liveness/Readiness 还没开始
  │
  ├── 15s: Startup Probe 成功！
  │        Liveness Probe 开始（等 10s 后，每 15s 检查）
  │        Readiness Probe 开始（等 5s 后，每 10s 检查）
  │
  ├── 20s: Readiness Probe 首次成功 → Pod 开始接收流量
  ├── 25s: Liveness Probe 首次成功
  │
  │  ... 正常运行 ...
  │
  ├── 300s: DB 连接断开
  │         Readiness Probe 失败 → 流量摘除（不重启）
  │         等待 DB 恢复...
  │
  ├── 330s: DB 恢复
  │         Readiness Probe 成功 → 恢复接收流量
  │
  │  ... 继续运行 ...
  │
  ├── 600s: 程序死锁
  │         Liveness Probe 连续 3 次失败 → 重启容器
  │
  └── 605s: 容器重启，重新开始 Startup Probe 流程
```

**前端类比**：

| 探针 | 前端等价 |
|------|---------|
| Startup | `DOMContentLoaded` 事件（页面加载完成） |
| Liveness | `window.onerror` + 心跳检测（页面还活着吗？） |
| Readiness | API 健康检查（后端服务可用吗？） |

---

## 六、滚动更新与零停机部署

### 滚动更新原理

```yaml
strategy:
  type: RollingUpdate
  rollingUpdate:
    maxSurge: 1          # 更新时最多多出 1 个 Pod
    maxUnavailable: 0    # 不允许有 Pod 不可用
```

```
初始状态（3 个 v1 Pod）:
  [Pod v1] [Pod v1] [Pod v1]  ← 全部在服务

Step 1: 创建 1 个 v2 Pod（maxSurge=1，允许多 1 个）
  [Pod v1] [Pod v1] [Pod v1] [Pod v2 starting...]

Step 2: v2 Readiness 通过，开始接流量；关闭 1 个 v1
  [Pod v1] [Pod v1] [Pod v2 ready] [v1 terminating...]

Step 3: 继续替换
  [Pod v1] [Pod v2 ready] [Pod v2 ready]

Step 4: 全部替换完成
  [Pod v2] [Pod v2] [Pod v2]  ← 全部升级为 v2

整个过程始终有 3 个 Pod 在服务（maxUnavailable=0）
用户无感知！零停机！
```

### 三种部署策略对比

| 策略 | 原理 | 风险 | 回滚速度 | 前端类比 |
|------|------|------|---------|---------|
| 滚动更新 | 逐步替换旧 Pod | 低 | 中 | 渐进式部署（Vercel） |
| 蓝绿部署 | 两套环境，切换流量 | 低 | 极快 | 预发布环境 + DNS 切换 |
| 金丝雀发布 | 先给 1% 流量用新版 | 最低 | 快 | Feature Flag 灰度发布 |

---

## 七、数据持久化：Named Volume vs Bind Mount

### 两种持久化方式对比

```yaml
volumes:
  # Bind Mount：直接映射宿主机目录
  - ./mysql-data:/var/lib/mysql

  # Named Volume：Docker 管理的卷
  redis-data:/data
```

```
Bind Mount（绑定挂载）:
  宿主机目录 ←→ 容器目录
  ./mysql-data ←→ /var/lib/mysql

  特点：
  ✅ 可以直接在宿主机查看/修改文件
  ✅ 适合开发环境（代码热更新）
  ❌ 依赖宿主机目录结构
  ❌ 性能略差（macOS 上明显）

Named Volume（命名卷）:
  Docker 内部存储 ←→ 容器目录
  redis-data ←→ /data

  特点：
  ✅ Docker 管理，跨平台一致
  ✅ 性能好
  ✅ 可以备份和迁移
  ❌ 不能直接在宿主机查看文件
```

| 类型 | 管理方 | 性能 | 可移植性 | 适用场景 | 前端类比 |
|------|--------|------|---------|---------|---------|
| Bind Mount | 宿主机 | 一般 | 差 | 开发环境、代码挂载 | 本地文件系统 |
| Named Volume | Docker | 好 | 好 | 生产数据持久化 | 浏览器 IndexedDB |
| tmpfs | 内存 | 最好 | 无持久化 | 临时数据 | sessionStorage |

---

## 八、常用命令速查

### Docker 命令

```bash
# 构建镜像
docker build -t shorturl:latest .

# 运行容器
docker run -d -p 8080:8080 --name shorturl shorturl:latest

# 查看运行中的容器
docker ps

# 查看容器日志
docker logs -f shorturl

# 进入容器内部
docker exec -it shorturl sh

# 查看镜像大小
docker images shorturl
```

### Docker Compose 命令

```bash
# 启动所有服务（后台运行）
docker compose up -d

# 只启动依赖（本地开发时，App 用 go run）
docker compose up -d mysql redis

# 停止所有服务
docker compose down

# 停止并删除数据（重置）
docker compose down -v

# 查看服务状态
docker compose ps

# 实时查看日志
docker compose logs -f app

# 重新构建并启动
docker compose up -d --build
```

### kubectl 命令

```bash
# 查看 Pod 状态
kubectl get pods

# 查看 Pod 详细信息
kubectl describe pod shorturl-api-xxx

# 查看 Pod 日志
kubectl logs -f shorturl-api-xxx

# 应用配置
kubectl apply -f k8s/

# 扩缩容
kubectl scale deployment shorturl-api --replicas=5

# 查看滚动更新状态
kubectl rollout status deployment shorturl-api

# 回滚到上一版本
kubectl rollout undo deployment shorturl-api
```

---

## 九、Phase 3 → Phase 4 改进总结

| 维度 | Phase 3 | Phase 4 | 改进说明 |
|------|---------|---------|---------|
| 运行环境 | 本地安装 Go + MySQL + Redis | Docker 容器化 | "在我机器上能跑" → 到处都能跑 |
| 镜像大小 | - | ~15MB（多阶段构建） | Go 静态编译的优势 |
| 服务编排 | 手动启动每个服务 | docker compose up -d | 一条命令搞定 |
| 健康检查 | 无 | Docker + K8s 探针 | 自动检测和恢复故障 |
| 配置管理 | 硬编码 / 本地配置文件 | ConfigMap + 环境变量 | 代码与配置分离 |
| 扩缩容 | 手动 | K8s replicas + HPA | 自动根据负载调整副本数 |
| 部署策略 | 停机更新 | 滚动更新（零停机） | 用户无感知的版本升级 |
| 安全 | root 运行 | 非 root 用户 | 容器安全最佳实践 |

### 架构演进图

```
Phase 3 (本地开发):
  Terminal 1: go run cmd/api/main.go
  Terminal 2: mysql.server start
  Terminal 3: redis-server
  手动管理，环境不一致

Phase 4 (容器化):
  ┌─── docker compose up -d ──────────────────┐
  │  ┌─────┐    ┌───────┐    ┌───────┐       │
  │  │ App │───→│ MySQL │    │ Redis │       │
  │  │:8080│    │:3306  │    │:6379  │       │
  │  └─────┘    └───────┘    └───────┘       │
  │  健康检查 ✓  健康检查 ✓    健康检查 ✓      │
  └───────────────────────────────────────────┘

  ┌─── K8s 集群（生产级） ─────────────────────┐
  │  Deployment (replicas=3)                   │
  │  ┌─────┐  ┌─────┐  ┌─────┐               │
  │  │Pod 1│  │Pod 2│  │Pod 3│  ← 自动扩缩容  │
  │  └──┬──┘  └──┬──┘  └──┬──┘               │
  │     └────────┴────────┘                    │
  │              │                             │
  │         Service (LB)                       │
  │              │                             │
  │     ConfigMap + Secret                     │
  └────────────────────────────────────────────┘
```

---

## 十、Phase 4 的不足和 Phase 5 方向

### 当前不足

1. **没有 CI/CD**：代码推送后需要手动构建和部署
2. **没有监控**：不知道服务的性能指标（QPS、延迟、错误率）
3. **没有日志收集**：日志只在容器内，容器重建后丢失
4. **没有告警**：故障只能人工发现

### Phase 5 方向

| 方向 | 技术 | 解决的问题 |
|------|------|-----------|
| CI/CD | GitHub Actions | 自动化测试 + 构建 + 部署 |
| 监控指标 | Prometheus + Grafana | 实时监控 QPS、延迟、错误率 |
| 结构化日志 | slog (Go 1.21+) | 机器可读的日志，支持搜索和告警 |
| 可观测性 | Metrics + Logs + Traces | 快速定位和解决生产问题 |

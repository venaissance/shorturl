# Phase 5 学习笔记：CI/CD + 可观测性

## 目录

- [〇、从 Phase 4 到 Phase 5：解决什么问题？](#〇从-phase-4-到-phase-5解决什么问题)
- [一、CI/CD 概念与流水线设计](#一cicd-概念与流水线设计)
- [二、GitHub Actions 语法详解](#二github-actions-语法详解)
- [三、Prometheus 监控原理](#三prometheus-监控原理)
- [四、四种指标类型详解](#四四种指标类型详解)
- [五、PromQL 基础查询](#五promql-基础查询)
- [六、结构化日志](#六结构化日志)
- [七、可观测性三支柱](#七可观测性三支柱)
- [八、代码实现详解](#八代码实现详解)
- [九、Phase 4 → Phase 5 改进总结](#九phase-4--phase-5-改进总结)

---

## 〇、从 Phase 4 到 Phase 5：解决什么问题？

Phase 4 实现了容器化部署，但留下了四个明确的痛点：

1. **没有 CI/CD** — 代码推送后需要手动构建和部署
2. **没有监控** — 不知道服务的 QPS、延迟、错误率
3. **没有日志收集** — 日志只在容器内，容器重建后丢失
4. **没有告警** — 故障只能人工发现

Phase 5 逐一解决这些问题：GitHub Actions 解决 1，Prometheus 解决 2 和 4，slog 结构化日志解决 3。

---

## 一、CI/CD 概念与流水线设计

### CI/CD 是什么？

```
CI（Continuous Integration，持续集成）:
  开发者 push 代码 → 自动运行检查（lint + test + build）
  目标：尽早发现问题，每次提交都是可靠的

CD（Continuous Deployment，持续部署）:
  CI 通过后 → 自动部署到环境（staging/production）
  目标：减少人工介入，加快交付速度
```

**前端类比**：

| 概念 | 后端 CI/CD | 前端等价 |
|------|-----------|---------|
| CI | push 时自动 lint + test + build | Vercel/Netlify 自动 preview 部署 |
| CD | 自动部署到 staging/production | `main` 分支 push 后自动部署到生产 |
| 流水线 | lint → test → build → deploy | ESLint → Jest → webpack → CDN 上传 |
| 配置方式 | 手写 YAML 定义每一步 | Vercel 零配置，框架检测自动推断 |
| 测试依赖 | 需要数据库、缓存等真实服务 | 通常只需 Node.js（API 用 mock） |

### 本项目的 CI 流水线设计

```
                     push / PR 到 main
                           │
                    ┌──────▼──────┐
                    │   Lint      │  golangci-lint（~10s）
                    │  代码检查   │  发现格式/风格问题
                    └──────┬──────┘
                           │ 通过
                    ┌──────▼──────┐
                    │   Test      │  go test -race（~30s）
                    │  运行测试   │  发现逻辑错误 + 竞态条件
                    │  (MySQL+    │
                    │   Redis)    │
                    └──────┬──────┘
                           │ 通过
                    ┌──────▼──────┐
                    │   Build     │  go build（~60s）
                    │  编译检查   │  确认代码可以编译
                    └──────┬──────┘
                           │ 通过
                    ┌──────▼──────┐
                    │   Docker    │  docker build（~120s）
                    │  镜像构建   │  确认 Dockerfile 正确
                    └──────┬──────┘
                           │
                    ┌──────▼──────┐
                    │  ✅ 全部通过  │
                    │  PR 可以合入  │
                    └─────────────┘
```

**【学习要点】"快速失败"原则**

越快的检查越早执行。如果代码格式都不对（lint 几秒就能发现），没必要花 2 分钟跑测试和编译。

```
快 ←──────────────────────────→ 慢
lint(10s) → test(30s) → build(60s) → docker(120s)
  ↑           ↑           ↑           ↑
格式问题     逻辑错误     编译错误     部署问题
```

前端类比：类似 husky 的 pre-commit hook，先跑 eslint（快），通过了再跑 prettier（慢）。

---

## 二、GitHub Actions 语法详解

### 核心概念

```
Workflow (工作流)
  └── Event (触发事件): push, pull_request, schedule...
       └── Job (任务): 在一台虚拟机上运行
            └── Step (步骤): 一个个命令或 Action
```

前端类比：

| GitHub Actions | 前端等价 |
|---------------|---------|
| Workflow (.yml) | `package.json` scripts |
| Event | git hook / webhook |
| Job | 一个 npm script |
| Step | script 中的一条命令 |
| Action | 可复用的 npm 包（如 @actions/checkout） |

### ci.yml 逐块讲解

#### 触发条件

```yaml
name: CI

on:
  push:
    branches: [main, master]      # push 到 main 时触发
  pull_request:
    branches: [main, master]      # 向 main 发 PR 时触发
```

类比：类似 Vercel 的 "Deploy on push to main" 设置。

#### 环境变量

```yaml
env:
  GO_VERSION: "1.23"              # 统一团队 Go 版本
```

**【学习要点】** 统一版本避免"在我机器上能跑"问题。类比 `.nvmrc` 固定 Node.js 版本。

#### Job 1: Lint

```yaml
jobs:
  lint:
    name: Lint
    runs-on: ubuntu-latest        # GitHub 提供的 Ubuntu 虚拟机
    steps:
    - name: Checkout code
      uses: actions/checkout@v4   # 拉取代码（每个 Job 都在全新环境）

    - name: Setup Go
      uses: actions/setup-go@v5
      with:
        go-version: ${{ env.GO_VERSION }}

    - name: Run golangci-lint
      uses: golangci/golangci-lint-action@v6
      with:
        version: latest
```

**关键点**：
- `runs-on: ubuntu-latest` — 每个 Job 在一台全新的虚拟机上运行
- `uses: actions/checkout@v4` — 官方 Action，拉取代码到虚拟机
- `golangci-lint` — Go 社区标准 lint 工具，集成 50+ 个 linter，类比 ESLint

#### Job 2: Test（带 Service Containers）

```yaml
  test:
    name: Test
    runs-on: ubuntu-latest
    needs: lint                   # 依赖 lint 通过后才执行

    # Service Containers: CI 中启动测试依赖
    services:
      mysql:
        image: mysql:8.0
        env:
          MYSQL_ROOT_PASSWORD: root123
          MYSQL_DATABASE: shorturl_test
        ports:
          - 3306:3306
        options: >-
          --health-cmd="mysqladmin ping -h localhost"
          --health-interval=10s
          --health-timeout=5s
          --health-retries=5

      redis:
        image: redis:7-alpine
        ports:
          - 6379:6379
        options: >-
          --health-cmd="redis-cli ping"
          --health-interval=10s
          --health-timeout=5s
          --health-retries=5

    steps:
    - name: Checkout code
      uses: actions/checkout@v4

    - name: Setup Go
      uses: actions/setup-go@v5
      with:
        go-version: ${{ env.GO_VERSION }}

    - name: Download dependencies
      run: go mod download

    - name: Run tests
      run: go test -v -count=1 -race ./...
```

**【学习要点】Service Containers — 为什么前端 CI 不需要这个？**

前端测试通常 mock 掉后端 API（MSW、jest.mock），不需要真实数据库。但后端集成测试必须验证"SQL 真的能跑通"、"Redis 缓存真的能读写"，所以 CI 环境要启动真实的 MySQL 和 Redis。

GitHub Actions 的 `services` 字段可以在 CI 中启动 Docker 容器作为测试依赖。类似 docker-compose，但由 GitHub 管理生命周期。

```
CI 虚拟机内部：
  ┌──────────────────────────────────────┐
  │  Ubuntu VM                           │
  │  ┌────────┐  ┌───────┐  ┌───────┐  │
  │  │ Go App │  │ MySQL │  │ Redis │  │
  │  │  test  │→ │ :3306 │  │ :6379 │  │
  │  └────────┘  └───────┘  └───────┘  │
  │         ← 通过 localhost 访问 →     │
  └──────────────────────────────────────┘
```

**`go test -race` 的原理**：

Go 编译器在每个内存访问处插入检测代码，运行时检测是否有两个 goroutine 同时读写同一个变量。开销：CPU ~2x，内存 ~5-10x，所以只在 CI 中使用。

前端类比：类似 TypeScript 的严格模式 —— 开发时检查更严格，发现更多潜在问题。

#### Job 3: Build

```yaml
  build:
    name: Build
    runs-on: ubuntu-latest
    needs: test                   # 依赖 test 通过

    steps:
    - name: Checkout code
      uses: actions/checkout@v4

    - name: Setup Go
      uses: actions/setup-go@v5
      with:
        go-version: ${{ env.GO_VERSION }}

    - name: Build binary
      run: |
        CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
          -ldflags="-s -w" \
          -o bin/shorturl \
          cmd/api/main.go

    # 上传构建产物（Artifact）
    - name: Upload artifact
      uses: actions/upload-artifact@v4
      with:
        name: shorturl-binary
        path: bin/shorturl
        retention-days: 7          # 保留 7 天
```

**【学习要点】Artifact**：CI 的"构建产物"，可以在 GitHub Actions 页面下载。类比 Vercel 的 deployment output。

#### Job 4: Docker Build

```yaml
  docker:
    name: Docker Build
    runs-on: ubuntu-latest
    needs: build

    steps:
    - name: Checkout code
      uses: actions/checkout@v4

    - name: Build Docker image
      run: |
        docker build -t shorturl:latest .
        echo "Docker image built successfully"
        docker images shorturl
```

### Job 依赖关系图

```
  lint ──→ test ──→ build ──→ docker
  (10s)    (30s)    (60s)     (120s)

  needs: lint → test → build → docker
  任何步骤失败 → 整个流水线失败 → PR 不能合入
```

### GitHub Actions 语法速查

| 语法 | 说明 | 示例 |
|------|------|------|
| `on` | 触发条件 | `push`, `pull_request`, `schedule` |
| `jobs.<id>` | 定义一个 Job | `jobs: lint: ...` |
| `runs-on` | 运行环境 | `ubuntu-latest`, `macos-latest` |
| `needs` | Job 依赖 | `needs: lint`（lint 通过后才执行） |
| `steps` | 步骤列表 | `- name: xxx` |
| `uses` | 使用外部 Action | `uses: actions/checkout@v4` |
| `run` | 执行 shell 命令 | `run: go test ./...` |
| `with` | Action 参数 | `with: go-version: "1.23"` |
| `env` | 环境变量 | `env: GO_VERSION: "1.23"` |
| `services` | Service Containers | `services: mysql: image: mysql:8.0` |
| `strategy.matrix` | 矩阵构建 | 多版本/多平台并行测试 |

---

## 三、Prometheus 监控原理

### Prometheus 是什么？

Prometheus 是云原生生态的标准监控方案。和 Grafana 配合使用：
- **Prometheus**：采集 + 存储指标数据（时序数据库）
- **Grafana**：可视化 + 告警（Dashboard + Alert）

**前端工程师熟悉的监控工具对比**：

| 维度 | Sentry（前端常用） | Prometheus（后端标准） |
|------|-------------------|----------------------|
| 核心定位 | 错误追踪 + 性能监控 | 指标采集 + 告警 |
| 数据模型 | 事件（Error Event） | 时间序列（数值） |
| 采集方式 | SDK 主动上报（Push） | 服务端定期拉取（Pull） |
| 告警 | Sentry 内置 | 需搭配 Grafana + AlertManager |
| 前端等价能力 | `Performance.getEntriesByType()` 上报到 Sentry | 后端暴露 `/metrics` 端点，Prometheus 来读 |
| 付费模式 | SaaS 按事件量收费 | 开源自托管，免费 |

Sentry 侧重"哪里报错了"，Prometheus 侧重"系统整体健不健康"。后端两者都会用：Prometheus 看趋势和告警，出问题后用日志（类似 Sentry 的错误详情）定位根因。

### Pull 模型 vs Push 模型

```
Pull 模型（Prometheus 使用）:
  ┌────────────┐     定期拉取      ┌────────────┐
  │ Prometheus │ ──── GET ────→   │ App        │
  │ (监控中心)  │  /metrics       │ :8080      │
  │            │ ←── 指标数据 ──  │            │
  └────────────┘                  └────────────┘

  App 暴露 /metrics 端点，Prometheus 定期来"拉取"
  App 不需要知道 Prometheus 的地址

Push 模型（Datadog/New Relic 使用）:
  ┌────────────┐     主动推送      ┌────────────┐
  │ App        │ ──── POST ────→  │ 监控中心    │
  │ :8080      │  指标数据        │            │
  └────────────┘                  └────────────┘

  App 主动推送指标到监控中心
  App 需要知道监控中心的地址
```

| 模型 | 优点 | 缺点 | 代表 |
|------|------|------|------|
| Pull | App 解耦、易发现新服务、监控中心控制频率 | 需要服务发现、不适合短生命周期任务 | Prometheus |
| Push | 适合短生命周期任务、穿透防火墙 | App 耦合监控中心、可能打爆监控端 | Datadog, StatsD |

**前端类比**：

- Pull 模型类似"观察者模式"：Prometheus 像一个"轮询者"，定期来查看数据
- Push 模型类似"埋点 SDK"：前端 SDK（如 Google Analytics）主动发送数据到服务端

### Prometheus 架构概览

```
┌──────────────────────────────────────────────────────────┐
│                    Prometheus 生态                        │
│                                                          │
│  ┌─────────┐                                             │
│  │  App 1  │──┐                                          │
│  │ /metrics │  │   ┌──────────────┐    ┌──────────────┐  │
│  └─────────┘  ├──→│  Prometheus  │───→│   Grafana    │  │
│  ┌─────────┐  │   │  (采集+存储)  │    │  (可视化)    │  │
│  │  App 2  │──┤   │              │    │              │  │
│  │ /metrics │  │   │  PromQL 查询 │    │  Dashboard   │  │
│  └─────────┘  │   └──────┬───────┘    └──────────────┘  │
│  ┌─────────┐  │          │                               │
│  │  App 3  │──┘          │                               │
│  │ /metrics │     ┌──────▼───────┐                       │
│  └─────────┘     │ AlertManager │                       │
│                  │  (告警路由)   │                       │
│                  │ → Slack/邮件  │                       │
│                  └──────────────┘                        │
└──────────────────────────────────────────────────────────┘
```

---

## 四、四种指标类型详解

### 概览

```
┌───────────────────────────────────────────────────────────────┐
│                  Prometheus 四种指标类型                        │
├────────────┬───────────┬───────────────┬─────────────────────┤
│   类型      │   特征     │    场景        │   前端类比            │
├────────────┼───────────┼───────────────┼─────────────────────┤
│  Counter   │  只增不减  │  请求总数      │  页面 PV 计数器       │
│  Gauge     │  可增可减  │  当前连接数    │  在线用户数           │
│  Histogram │  数据分布  │  请求延迟      │  Web Vitals (LCP)   │
│  Summary   │  客户端分位│  请求延迟      │  navigator.timing   │
└────────────┴───────────┴───────────────┴─────────────────────┘
```

### Counter（计数器）

只增不减的计数器，适合统计"累计发生了多少次"。

```go
// 定义
httpRequestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",        // 指标名
        Help: "Total number of HTTP requests", // 描述
    },
    []string{"method", "path", "status"},   // 标签维度
)

// 使用
httpRequestsTotal.WithLabelValues("POST", "/api/v1/shorten", "201").Inc()
//                                  ↑          ↑              ↑
//                               method       path          status
```

**标签（Labels）** 让一个指标支持多维度切分：

```
http_requests_total{method="POST", path="/api/v1/shorten", status="201"} = 1542
http_requests_total{method="GET",  path="/:code",          status="302"} = 89312
http_requests_total{method="GET",  path="/:code",          status="404"} = 234
```

前端类比：类似 Google Analytics 的自定义维度（Custom Dimensions），一个事件可以按多个维度筛选。

### Gauge（仪表盘）

可增可减的数值，表示当前状态。

```go
// 示例：当前活跃连接数
activeConnections := prometheus.NewGauge(prometheus.GaugeOpts{
    Name: "active_connections",
    Help: "Number of active connections",
})

activeConnections.Inc()   // 连接建立 +1
activeConnections.Dec()   // 连接关闭 -1
activeConnections.Set(42) // 直接设置值
```

| Counter vs Gauge | Counter | Gauge |
|-----------------|---------|-------|
| 方向 | 只增不减 | 可增可减 |
| 重启后 | 从 0 开始（用 rate 计算速率） | 反映真实状态 |
| 典型指标 | 请求总数、错误总数 | 连接数、队列长度、温度 |
| 前端类比 | 页面 PV 总计 | 当前在线人数 |

### Histogram（直方图）

统计数据分布，是监控中最重要的类型。

```go
httpRequestDuration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request duration in seconds",
        Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
    },
    []string{"method", "path"},
)

// 记录一次请求的延迟
duration := time.Since(start).Seconds()
httpRequestDuration.WithLabelValues(method, path).Observe(duration)
```

**Buckets（桶）的含义**：

```
Buckets: [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0]

每个桶统计"小于等于该值"的请求数：
  le="0.005"  → 小于 5ms 的请求有多少个
  le="0.01"   → 小于 10ms 的请求有多少个
  le="0.1"    → 小于 100ms 的请求有多少个
  le="1.0"    → 小于 1s 的请求有多少个

示例数据：
  ┌──────────────────────────────────────────────────────┐
  │  延迟分布                                             │
  │                                                      │
  │  ████████████████████████  (80%)  < 5ms   — 缓存命中  │
  │  ██████████ (10%)          < 50ms  — 缓存未命中       │
  │  ████ (5%)                 < 100ms — 数据库查询       │
  │  █ (3%)                    < 500ms — 慢查询          │
  │  (2%)                      > 500ms — 超时            │
  └──────────────────────────────────────────────────────┘

由此可以计算分位数（Percentile）：
  P50（中位数）  → 50% 的请求延迟 ≈ 5ms
  P95           → 95% 的请求延迟 ≈ 50ms（SLO 常用指标）
  P99           → 99% 的请求延迟 ≈ 100ms
```

**【学习要点】为什么 P95/P99 比平均值更有意义？**

```
场景：100 个请求
  99 个请求耗时 1ms
  1 个请求耗时 1000ms（超时）

  平均延迟 = (99 * 1 + 1 * 1000) / 100 = 10.89ms  ← 看起来还行
  P99 延迟 = 1000ms  ← 暴露了真实问题！

平均值被极端值拉高/拉低，P95/P99 能反映"大多数用户"的真实体验。
```

前端类比：Web Vitals 中的 LCP、FID、CLS 也是看 P75（75% 用户的体验）。

### Summary（摘要）

类似 Histogram，但在客户端计算分位数。

| Histogram vs Summary | Histogram | Summary |
|---------------------|-----------|---------|
| 分位数计算 | 服务端（PromQL） | 客户端（应用内） |
| 跨实例聚合 | 可以（桶数据可合并） | 不可以 |
| 精确度 | 近似值（取决于桶划分） | 精确值 |
| 适用场景 | 分布式系统（推荐） | 单实例精确分位 |

**【学习要点】分布式系统优先用 Histogram**。因为 Summary 在客户端计算分位数，多个实例的 P99 无法合并（不能简单取平均）。

### 指标爆炸（Cardinality Explosion）

```go
// ❌ 错误：用实际路径 → 每个短码都是一个独立指标
path := c.Request.URL.Path  // /abc123, /xyz789, /hello42, ...
// 假设有 100 万个短码 → 100 万个指标 → Prometheus 内存爆炸

// ✅ 正确：用路由模板 → 相同路由聚合
path := c.FullPath()        // /:code
// 所有短码跳转聚合为一个指标
```

**【学习要点】** 标签的每个唯一组合都会创建一个时间序列。高基数的标签（如用户 ID、短码）会导致指标爆炸。

前端类比：类似 Google Analytics 中不应该把每个用户 ID 作为自定义维度，否则数据量会爆炸。

---

## 五、PromQL 基础查询

PromQL 是 Prometheus 的查询语言，用于从时序数据中提取有用信息。

### 常用查询示例

```promql
# 1. 当前请求总数
http_requests_total

# 2. 只看 POST 请求
http_requests_total{method="POST"}

# 3. 过去 5 分钟的请求速率（QPS）
rate(http_requests_total[5m])

# 4. 过去 5 分钟各 path 的 QPS
sum(rate(http_requests_total[5m])) by (path)

# 5. 错误率（5xx 请求占比）
sum(rate(http_requests_total{status=~"5.."}[5m])) /
sum(rate(http_requests_total[5m]))

# 6. P95 延迟（95% 的请求在多少秒内完成）
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# 7. P99 延迟
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

# 8. 按 path 分组的 P95 延迟
histogram_quantile(0.95,
  sum(rate(http_request_duration_seconds_bucket[5m])) by (le, path)
)
```

### PromQL 函数速查

| 函数 | 说明 | 示例 |
|------|------|------|
| `rate()` | 计算 Counter 的每秒增长率 | `rate(http_requests_total[5m])` |
| `sum()` | 聚合求和 | `sum(rate(...)) by (path)` |
| `histogram_quantile()` | 计算分位数 | `histogram_quantile(0.95, ...)` |
| `increase()` | 计算时间段内的增量 | `increase(http_requests_total[1h])` |
| `avg()` | 平均值 | `avg(rate(...)) by (instance)` |
| `max()` / `min()` | 最大/最小值 | `max(gauge_metric)` |
| `by()` | 按标签分组 | `sum(...) by (method, path)` |

前端类比：PromQL 类似 SQL，但专门用于时序数据。`rate()` 类似"求导"（变化率），`sum() by()` 类似 SQL 的 `GROUP BY`。

### 常见监控指标（RED 方法）

```
R — Rate（速率）:      每秒请求数（QPS）
E — Errors（错误率）:  失败请求占比
D — Duration（延迟）:  请求耗时分布

这三个指标能覆盖 90% 的服务监控需求。

对应 PromQL：
  Rate:     rate(http_requests_total[5m])
  Errors:   rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])
  Duration: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

前端类比：类似前端性能监控的核心指标：
- Rate → 页面访问量（PV）
- Errors → JS 错误率
- Duration → 页面加载时间（LCP）

---

## 六、结构化日志

### 非结构化 vs 结构化日志

```go
// 非结构化日志（传统方式）
log.Printf("request failed: %s, status=%d", path, status)
// 输出：2024/01/01 12:00:00 request failed: /api/v1/shorten, status=500
//       ↑ 纯文本，难以被机器解析

// 结构化日志（Go 1.21+ slog）
slog.Error("request failed", "path", path, "status", status)
// 输出：{"time":"2024-01-01T12:00:00","level":"ERROR","msg":"request failed","path":"/api/v1/shorten","status":500}
//       ↑ JSON 格式，机器可读
```

### 为什么需要结构化日志？

```
非结构化日志（纯文本）:
  2024/01/01 request failed: /api/v1/shorten, status=500
  2024/01/01 request failed: /api/v1/shorten, status=500
  2024/01/01 request success: /:code, status=302

  想查"所有 500 错误"？→ 只能用 grep 文本匹配，不精确
  想统计"每分钟 500 错误数"？→ 几乎不可能

结构化日志（JSON）:
  {"time":"...","level":"ERROR","msg":"request failed","path":"/api/v1/shorten","status":500}
  {"time":"...","level":"ERROR","msg":"request failed","path":"/api/v1/shorten","status":500}
  {"time":"...","level":"INFO","msg":"request success","path":"/:code","status":302}

  查"所有 500 错误"：WHERE status >= 500  ← 精确查询
  统计"每分钟 500 错误数"：GROUP BY minute WHERE status >= 500  ← 轻松实现
```

| 对比 | 非结构化 | 结构化 (JSON) |
|------|---------|--------------|
| 可读性 | 人类友好 | 需要工具美化 |
| 机器解析 | 困难（正则匹配） | 简单（JSON.parse） |
| 查询过滤 | grep 文本 | `level=ERROR AND status>=500` |
| 日志系统 | 难以入库 | ELK / Loki 直接解析 |
| 告警 | 难以自动化 | 基于字段的精确告警 |

前端类比：
- 非结构化 → `console.log("Error:", error.message)` 
- 结构化 → `console.log(JSON.stringify({level: "error", msg: error.message, stack: error.stack}))`

### Go slog 用法

```go
// Go 1.21+ 标准库内置
import "log/slog"

// 不同级别的日志
slog.Debug("cache hit", "key", shortCode)
slog.Info("request handled", "method", "GET", "path", path, "duration", duration)
slog.Warn("cache write failed", "error", err)
slog.Error("database error", "error", err, "query", sql)

// 输出（JSON Handler）:
// {"time":"...","level":"INFO","msg":"request handled","method":"GET","path":"/:code","duration":"2.3ms"}
```

### Go init() 函数

```go
func init() {
    prometheus.MustRegister(httpRequestsTotal)
    prometheus.MustRegister(httpRequestDuration)
}
```

**【Go 知识点】** `init()` 是 Go 的特殊函数：
- 在 `main()` 之前自动执行
- 每个包可以有多个 `init()`
- import 时就会执行该包的 `init()`
- 适合注册全局状态（如 Prometheus 指标）

前端类比：类似 ES Module 的顶层代码，`import` 时自动执行。

---

## 七、可观测性三支柱

### 三支柱概览

```
┌─────────────────────────────────────────────────────────┐
│                  可观测性三大支柱                          │
│                                                          │
│  Metrics（指标）                                          │
│  ═══════════                                              │
│  "发生了什么？"                                           │
│  - 数值型数据（Counter/Gauge/Histogram）                  │
│  - 用于监控告警和趋势分析                                 │
│  - 工具：Prometheus + Grafana                            │
│  - 前端类比：Web Vitals、Performance API                  │
│       │                                                  │
│       │ 发现异常（如 P95 延迟突增）                        │
│       ▼                                                  │
│  Logging（日志）                                          │
│  ═══════════                                              │
│  "为什么发生？"                                           │
│  - 事件型数据（结构化 JSON）                               │
│  - 用于排查具体问题                                       │
│  - 工具：ELK Stack / Loki + Grafana                      │
│  - 前端类比：console.log、Sentry 错误日志                  │
│       │                                                  │
│       │ 定位到具体请求后                                   │
│       ▼                                                  │
│  Tracing（链路追踪）                                      │
│  ═══════════                                              │
│  "在哪里发生？"                                           │
│  - 请求链路数据（跨服务调用链）                            │
│  - 用于分析分布式系统的性能瓶颈                            │
│  - 工具：Jaeger / Zipkin / OpenTelemetry                 │
│  - 前端类比：Chrome Performance Timeline                  │
│       │                                                  │
│       ▼                                                  │
│  精确定位并修复问题                                        │
└─────────────────────────────────────────────────────────┘
```

### 三支柱协作的排障流程

```
场景：用户反馈"短链跳转变慢了"

Step 1: Metrics（发现问题）
  Grafana Dashboard 显示 P95 延迟从 5ms 飙升到 500ms
  告警触发：http_request_duration_seconds > 0.5

Step 2: Logs（定位原因）
  查询结构化日志：
  {"level":"WARN","msg":"cache miss","key":"abc123","fallback":"mysql"}
  {"level":"ERROR","msg":"redis connection refused","error":"dial tcp: timeout"}
  发现：Redis 连接超时，所有请求 fallback 到 MySQL

Step 3: Traces（精确定位）
  查看请求链路：
  GET /:code (500ms)
    ├── Redis GET (timeout 3000ms) ← 瓶颈在这里！
    ├── MySQL SELECT (5ms)
    └── Response (1ms)

  根因：Redis 服务器内存满了，需要扩容
```

### 三支柱对比表

| 维度 | Metrics | Logs | Traces |
|------|---------|------|--------|
| 数据类型 | 数值（时序） | 文本/JSON（事件） | Span（调用链） |
| 存储效率 | 最高（压缩好） | 中等（量大） | 低（详细信息多） |
| 查询速度 | 最快（数值聚合） | 中等（文本搜索） | 慢（链路拼接） |
| 告警 | 最适合 | 可以 | 不适合 |
| 排障能力 | 发现问题 | 分析原因 | 精确定位 |
| 采样 | 全量 | 可采样 | 通常采样（1%~10%） |
| 本项目实现 | Prometheus 中间件 | slog 结构化日志 | 未实现（Phase 6 方向） |
| 前端类比 | Web Vitals Dashboard | Sentry 错误日志 | Chrome Performance |

---

## 八、代码实现详解

### Prometheus 指标中间件（metrics.go）

```go
// 定义指标（包级变量）
var (
    // Counter: 请求计数器，按 method/path/status 切分
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    // Histogram: 请求延迟直方图，按 method/path 切分
    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
        },
        []string{"method", "path"},
    )
)

// 自动注册到 Prometheus
func init() {
    prometheus.MustRegister(httpRequestsTotal)
    prometheus.MustRegister(httpRequestDuration)
}

// 中间件：自动记录每个请求的指标
func MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()      // 记录开始时间

        c.Next()                  // 执行请求处理链

        duration := time.Since(start).Seconds()  // 计算耗时

        // 用路由模板（/:code）而非实际路径（/abc123）避免指标爆炸
        path := c.FullPath()
        if path == "" {
            path = "unknown"      // 404 等未匹配路由
        }

        method := c.Request.Method
        status := strconv.Itoa(c.Writer.Status())

        // 记录指标
        httpRequestsTotal.WithLabelValues(method, path, status).Inc()
        httpRequestDuration.WithLabelValues(method, path).Observe(duration)
    }
}
```

**中间件工作流程**：

```
请求进入
  │
  ├── start = time.Now()          记录开始时间
  │
  ├── c.Next()                    执行所有 Handler
  │   ├── RateLimiter
  │   ├── Handler (Resolve/Shorten)
  │   └── ...
  │
  ├── duration = time.Since(start) 计算耗时
  │
  ├── httpRequestsTotal.Inc()      Counter +1
  ├── httpRequestDuration.Observe() 记录延迟到 Histogram
  │
  └── 响应返回
```

前端类比：类似 Axios 的响应拦截器统计 API 延迟：

```javascript
// Axios 拦截器版本
axios.interceptors.response.use(response => {
  const duration = Date.now() - response.config.metadata.startTime;
  metrics.record('api_duration', duration, { path: response.config.url });
  return response;
});
```

### /metrics 端点暴露

```go
// 在路由中注册 Prometheus 端点
import "github.com/prometheus/client_golang/prometheus/promhttp"

router.GET("/metrics", gin.WrapH(promhttp.Handler()))
```

访问 `http://localhost:8080/metrics` 输出：

```
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",path="/:code",status="302"} 1542
http_requests_total{method="POST",path="/api/v1/shorten",status="201"} 89
http_requests_total{method="GET",path="/:code",status="404"} 23

# HELP http_request_duration_seconds HTTP request duration in seconds
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{method="GET",path="/:code",le="0.005"} 1200
http_request_duration_seconds_bucket{method="GET",path="/:code",le="0.01"} 1400
http_request_duration_seconds_bucket{method="GET",path="/:code",le="0.1"} 1530
http_request_duration_seconds_bucket{method="GET",path="/:code",le="+Inf"} 1542
```

---

## 九、Phase 4 → Phase 5 改进总结

| 维度 | Phase 4 | Phase 5 | 改进说明 |
|------|---------|---------|---------|
| 代码质量 | 无自动检查 | golangci-lint 自动 lint | 每次 push 自动检查代码风格 |
| 测试 | 手动运行 | CI 自动跑 test + race 检测 | 自动发现逻辑错误和竞态条件 |
| 构建 | 手动 docker build | CI 自动构建 + 上传 Artifact | 自动验证 Dockerfile 正确性 |
| 监控 | 无 | Prometheus Counter + Histogram | 实时监控 QPS、延迟、错误率 |
| 日志 | log.Printf（纯文本） | slog（结构化 JSON） | 机器可读，支持搜索和告警 |
| 可观测性 | 无 | Metrics + Logs（三支柱中两个） | 可以发现和排查生产问题 |

### 架构演进图

```
Phase 4 (容器化):
  docker compose up → App + MySQL + Redis
  手动部署，没有自动化检查，出了问题靠猜

Phase 5 (CI/CD + 可观测性):
  ┌─── GitHub Actions 自动化 ────────────────────────┐
  │  push → lint → test → build → docker build       │
  └──────────────────────────────────────────────────┘

  ┌─── 可观测性 ─────────────────────────────────────┐
  │                                                   │
  │  App ──── /metrics ────→ Prometheus ──→ Grafana   │
  │   │                                               │
  │   └─── slog (JSON) ──→ ELK/Loki ──→ 查询告警     │
  │                                                   │
  └───────────────────────────────────────────────────┘

  出了问题：
  1. Grafana 看到 P95 延迟飙升 (Metrics)
  2. 查结构化日志定位原因 (Logs)
  3. （未来）查链路追踪精确定位 (Traces)
```

### 整个项目的学习路径回顾

```
Phase 1: 单体 MVP
  基础：Go 语法、分层架构、REST API、MySQL、GORM

Phase 2: 缓存 + 高并发
  性能：Redis 缓存、Snowflake ID、令牌桶限流、Go 并发

Phase 3: 微服务拆分
  架构：gRPC/Protobuf、Go Channel、异步处理、Functional Options

Phase 4: 容器化
  运维：Docker 多阶段构建、Compose 编排、K8s 部署、探针

Phase 5: CI/CD + 可观测性
  工程化：GitHub Actions、Prometheus 监控、结构化日志

每个 Phase 都在前一个 Phase 的基础上解决新的问题，
从"能跑"到"跑得快"到"拆得开"到"部署好"到"看得见"。
```

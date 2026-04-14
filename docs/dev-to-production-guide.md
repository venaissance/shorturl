# 前端和后端服务从开发到上线全链路拆解

> 写给正在转全栈的前端工程师。以大厂的实际工具链为参考，同时标注业界通用等价物。
> 读完这篇文档，你会清楚地知道：一个功能从你写下第一行代码，到用户在浏览器里看到，中间经历了什么。

---

## 一、概览：一个需求的完整生命周期

### 1.1 全景图

```
 需求            设计           开发          代码审查       持续集成        持续部署        监控          运维
  │              │              │              │              │              │              │              │
  ▼              ▼              ▼              ▼              ▼              ▼              ▼              ▼
┌─────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐
│ PRD │───→│ 技术方案 │───→│ 写代码  │───→│  CR    │───→│ CI 流水 │───→│ CD 部署 │───→│ 监控告 │───→│ 线上运  │
│ 评审 │    │ 评审    │    │ 自测   │    │ 评审   │    │ 线     │    │ 灰度   │    │ 警     │    │ 维     │
└─────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘
   │                                                                                       │
   │                           ┌──────────────────────────────────────────────────────────┐ │
   └───────────────────────────│            反馈闭环：监控发现问题 → 新的需求/bugfix         │─┘
                               └──────────────────────────────────────────────────────────┘
```

### 1.2 每个阶段的核心产出

| 阶段 | 产出物 | 前端 | 后端 |
|------|--------|------|------|
| 需求 | PRD 文档 | 交互稿 + 视觉稿 | API 设计文档 |
| 设计 | 技术方案 | 组件拆分 + 状态管理方案 | 系统架构图 + 数据库设计 |
| 开发 | 可运行的代码 | 页面/组件 + 单元测试 | API 接口 + 单元测试 + 集成测试 |
| CR | 被 approve 的 MR | - | - |
| CI | 构建产物 | 静态文件（JS/CSS/HTML） | 二进制文件 / Docker 镜像 |
| CD | 线上可访问 | CDN 上的静态资源 | K8s 集群中运行的 Pod |
| 监控 | 运行时数据 | 性能指标 + 错误日志 | Metrics + Logs + Traces |
| 运维 | 稳定运行 | CDN 管理 + 灰度控制 | 扩缩容 + 回滚 + 预案 |

### 1.3 这条链路的本质

无论前端还是后端，这条链路解决的核心问题是一样的：

```
开发者的代码  ──→  可信赖的变更  ──→  安全地送达用户
                    ▲                    ▲
                    │                    │
              CI + CR 保证质量    CD + 灰度控制风险
```

差异在于：

- **前端的产物是静态文件**，需要 CDN 分发，浏览器直接执行
- **后端的产物是长期运行的进程**，需要容器编排，持续提供服务

理解了这一点，后面的所有内容都是对这两种路径的展开。

---

## 二、开发阶段

### 2.1 本地开发环境

#### 前端环境

```
前端开发者的工作台
┌────────────────────────────────────────────────────────────┐
│                                                            │
│  Node.js (v18/v20/v22)     ← 运行时                       │
│  pnpm / npm / yarn          ← 包管理器（推荐 pnpm）  │
│  Vite / Webpack / Rspack    ← 构建工具                     │
│  React / Vue                ← UI 框架                      │
│  TypeScript                 ← 类型系统                     │
│  ESLint + Prettier          ← 代码规范                     │
│  VS Code                    ← IDE                          │
│                                                            │
│  本地服务：http://localhost:5173 (Vite dev server)         │
│                                                            │
└────────────────────────────────────────────────────────────┘
```

**启动流程：**

```bash
# 1. 安装依赖（类似 go mod download）
pnpm install

# 2. 启动开发服务器
pnpm dev
# Vite 启动 dev server → http://localhost:5173
# 支持 HMR（Hot Module Replacement）：修改代码后浏览器即时更新，不刷新页面

# 3. 运行单元测试
pnpm test
# 通常使用 Vitest 或 Jest
```

**HMR（热模块替换）的原理：**

```
你修改了一个 React 组件
        │
        ▼
Vite 检测到文件变化
        │
        ▼
只重新编译变更的模块（不是整个项目）
        │
        ▼
通过 WebSocket 推送给浏览器
        │
        ▼
浏览器替换旧模块，保留页面状态
        │
        ▼
整个过程 < 100ms
```

#### 后端环境

```
后端开发者的工作台
┌────────────────────────────────────────────────────────────┐
│                                                            │
│  Go (1.22/1.23)             ← 编程语言 + 运行时            │
│  go mod                     ← 包管理器（内置）              │
│  Docker Desktop             ← 运行依赖服务                 │
│  Docker Compose             ← 编排多个容器                 │
│  GoLand / VS Code           ← IDE                          │
│  golangci-lint              ← 代码规范                     │
│  Postman / curl / httpie    ← API 调试                     │
│                                                            │
│  本地服务：http://localhost:8080                            │
│  依赖服务：MySQL(:3306) + Redis(:6379)                     │
│                                                            │
└────────────────────────────────────────────────────────────┘
```

**启动流程（以本项目为例）：**

```bash
# 1. 启动依赖服务（MySQL + Redis）
docker compose up -d mysql redis
# MySQL 首次启动时自动执行 scripts/init.sql 建表

# 2. 下载 Go 依赖
go mod tidy    # 或 make deps

# 3. 启动应用
go run cmd/api/main.go    # 或 make run
# 服务启动在 :8080

# 4. 测试接口
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'

# 5. 运行测试
go test ./... -v    # 或 make test
```

#### 前端 vs 后端：开发体验对比

```
前端 Hot Reload                        后端重启
──────────────                         ──────────
                                       
修改 Button.tsx                        修改 handler.go
      │                                      │
      ▼                                      ▼
 Vite HMR (< 100ms)                   停止旧进程 → 重新编译 → 启动新进程
      │                                      │
      ▼                                      ▼
 浏览器自动更新                          约 1-3 秒（Go 编译很快）
 页面状态保留                            所有状态丢失（内存中的数据）
                                       需要重新发请求测试

改进方案：
  前端：Vite 原生支持，无需配置          后端：air / CompileDaemon 实现文件监听自动重启
                                             air 会监听 .go 文件变化，自动 go build + 重启
```

```bash
# 后端使用 air 实现类似 HMR 的体验
# 安装 air
go install github.com/air-verse/air@latest

# 在项目根目录运行
air
# air 监听 .go 文件变化 → 自动编译 → 自动重启服务
# 不需要手动 Ctrl+C 再 go run
```

#### 环境变量管理

```
前端环境变量                            后端环境变量
──────────────                         ──────────────

.env                                   .env（本地开发）
.env.development                       ConfigMap（K8s 环境）
.env.production                        配置中心（生产环境）

注入方式：                              注入方式：
  构建时替换                               运行时读取
  import.meta.env.VITE_API_URL            os.Getenv("DB_HOST")
  process.env.NEXT_PUBLIC_API_URL

关键区别：                              关键区别：
  前端环境变量会被打包到 JS 中              后端环境变量只在服务器内存中
  用户可以在浏览器 DevTools 看到            用户无法访问
  所以前端不能放任何密钥！！！              可以放数据库密码等敏感信息
```

本项目的环境变量（`.env.example`）：

```bash
# Server
SERVER_PORT=:8080

# MySQL
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=changeme   # 注意：只用于本地开发
DB_NAME=shorturl

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

### 2.2 分支策略

#### Git Flow vs Trunk-Based Development

```
Git Flow（传统模型）                    Trunk-Based（业界常见做法）
════════════════════                    ═══════════════════════════

main ──────●──────────●─────────       main ──●──●──●──●──●──●──●──●──
           │          │                       │  │  │  │  │  │  │  │
develop ───●──●──●──●─●──●──●──        feature  f  f  f  f  f  f  f
           │     │       │              branches（短生命周期：1-3 天）
feature ───●──●──┘       │
           │             │             特点：
release ───●─────────────┘             - 主干永远可部署
           │                           - feature 分支尽快合入
hotfix  ───●──                         - 通过 Feature Flag 控制未完成功能
                                       - 适合发布频率高的团队
分支多、长生命周期、合并冲突多
适合发布周期长（月级）的项目
```

**大厂常见做法：**

```
main（主干，保护分支，不能直接 push）
  │
  ├── feature/shorturl-create     ← 功能开发
  ├── feature/shorturl-analytics  ← 功能开发
  ├── fix/redirect-404            ← Bug 修复
  └── refactor/cache-layer        ← 重构
      │
      └── 开发完成后：
          1. 本地跑通测试
          2. 推到远端
          3. 发起 MR/PR（Merge Request / Pull Request）
          4. CR 通过 + CI 通过
          5. Squash Merge 到 main
          6. 删除 feature 分支
```

#### 分支命名规范

```bash
# 功能分支
feature/<简短描述>
feature/add-click-analytics
feature/shorturl-batch-create

# Bug 修复
fix/<简短描述>
fix/redirect-loop
fix/cache-inconsistency

# 重构
refactor/<简短描述>
refactor/repository-interface

# 文档
docs/<简短描述>
docs/api-reference

# 发布（如果用 Git Flow）
release/v1.2.0
hotfix/v1.2.1
```

#### 提交信息规范（Conventional Commits）

```bash
# 格式
<type>(<scope>): <subject>

# 示例
feat(handler): add batch shorten API
fix(cache): handle Redis connection timeout
refactor(service): extract URL validation logic
test(repository): add integration test for MySQL
docs(readme): update deployment instructions
perf(redirect): add cache-aside pattern for hot URLs
chore(ci): upgrade Go version to 1.23

# 类型说明
feat:     新功能
fix:      Bug 修复
refactor: 重构（不改功能不修 bug）
test:     测试
docs:     文档
perf:     性能优化
chore:    构建/工具变更
ci:       CI 配置变更
```

### 2.3 代码规范与自动化

#### 前端规范工具链

```
前端代码规范自动化
┌─────────────────────────────────────────────────────────┐
│                                                         │
│  ESLint          代码质量检查（未使用变量、隐式 any 等）  │
│      │                                                  │
│      ▼                                                  │
│  Prettier        代码格式化（缩进、引号、换行等）        │
│      │                                                  │
│      ▼                                                  │
│  TypeScript      类型检查（tsc --noEmit）                │
│      │                                                  │
│      ▼                                                  │
│  Husky           Git hooks 管理工具                     │
│      │                                                  │
│      ▼                                                  │
│  lint-staged     只检查暂存区的文件（不检查全部）        │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

**配置示例：**

```json
// package.json
{
  "scripts": {
    "lint": "eslint src/ --ext .ts,.tsx",
    "format": "prettier --write src/",
    "type-check": "tsc --noEmit",
    "prepare": "husky"
  },
  "lint-staged": {
    "*.{ts,tsx}": [
      "eslint --fix",
      "prettier --write"
    ]
  }
}
```

```bash
# 提交代码时自动触发的流程
git commit -m "feat: add new feature"
      │
      ▼
  Husky 触发 pre-commit hook
      │
      ▼
  lint-staged 只检查暂存文件
      │
      ├── ESLint 检查 + 自动修复
      ├── Prettier 格式化
      │
      ▼
  检查通过 → commit 成功
  检查失败 → commit 被阻止，开发者必须修复后重新提交
```

#### 后端规范工具链

```
后端代码规范自动化
┌─────────────────────────────────────────────────────────────┐
│                                                             │
│  gofmt / goimports      格式化（Go 社区唯一标准，没有争议） │
│      │                                                      │
│      ▼                                                      │
│  golangci-lint          集成 50+ linter 的元工具            │
│      │                  （类似 ESLint，但更快，并行执行）    │
│      ▼                                                      │
│  go vet                 静态分析（检测常见错误模式）         │
│      │                                                      │
│      ▼                                                      │
│  pre-commit hooks       提交前自动检查                      │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

```bash
# golangci-lint 常见检查项
golangci-lint run ./...

# 它集成了：
# - errcheck:   检查未处理的 error 返回值（Go 没有 try-catch，error 必须显式处理）
# - staticcheck: 类似 ESLint 的最佳实践检查
# - gosimple:    建议更简洁的写法
# - unused:      检测未使用的变量和函数
# - govet:       检测可疑的代码模式
```

#### 为什么 lint 规则不该放在 CLAUDE.md 而该放在工具链里

```
规则放在文档里                          规则放在工具链里
══════════════                         ═══════════════

"请使用 2 空格缩进"                    .prettierrc: { "tabWidth": 2 }
"请处理所有错误"                       golangci-lint errcheck

问题：                                  优势：
  - 依赖人的自觉（50% 遵从率）           - 工具强制执行（100% 遵从率）
  - 每个人理解不同                        - 团队没有争议
  - CR 时浪费时间讨论格式                 - commit 都不让你提交，根本到不了 CR
  - 新人不知道规则                        - 新人 clone 下来就自动生效

原则：能用工具强制的规则，不要用文字约定。
     CLAUDE.md / 规范文档只放工具无法检查的东西（如架构决策、业务约定）。
```

---

## 三、代码审查（Code Review）

### 3.1 CR 的目的

```
CR 不只是"找 bug"
━━━━━━━━━━━━━━━━

┌──────────────────────────────────────────┐
│  知识传递          │  代码质量           │
│  ──────────        │  ──────────         │
│  新人看老人的代码    │  逻辑正确性         │
│  → 学到架构模式      │  边界情况处理        │
│  → 了解业务上下文    │  安全漏洞检测        │
│                    │  性能问题发现        │
├──────────────────────────────────────────┤
│  架构守护          │  团队规范           │
│  ──────────        │  ──────────         │
│  防止技术债累积      │  统一编码风格        │
│  确保设计一致性      │  提高可维护性        │
│  分层约束检查        │  减少上线事故        │
└──────────────────────────────────────────┘
```

### 3.2 CR 文化

```
大厂 CR 流程
━━━━━━━━━━━━━━

开发者提交 MR
    │
    ▼
选择 Reviewer（通常 1-2 人）
    │    内部通常使用 GitLab 或自研 Code Review 平台
    │    业界等价：GitHub PR / GitLab MR
    ▼
Reviewer 收到通知（Lark/飞书消息）
    │
    ▼
Reviewer 逐行审查代码
    │
    ├── Comment: 提出问题或建议
    ├── Approve: 审查通过
    └── Request Changes: 需要修改
    │
    ▼
开发者根据 Comment 修改代码
    │
    ▼
所有 Reviewer Approve + CI 通过
    │
    ▼
Merge 到主干

核心规则：
  - 至少 1 个人 Approve 才能合入（可配置为 2 个）
  - CI 必须全部通过
  - 不允许自己 Approve 自己的 MR
  - 紧急 hotfix 可以事后补 CR，但必须补
```

### 3.3 前端 CR 关注点 vs 后端 CR 关注点

```
前端 CR 重点                            后端 CR 重点
──────────                             ──────────

[组件设计]                              [API 设计]
- 组件是否可复用？                      - RESTful 规范是否合理？
- props 设计是否清晰？                  - 请求/响应结构是否一致？
- 状态管理是否合理？                    - 错误码是否规范？
                                       
[性能]                                  [并发安全]
- 是否有不必要的 re-render？            - goroutine 是否有 race condition？
- 大列表是否用了虚拟滚动？              - 共享变量是否有并发保护？
- 图片是否做了懒加载？                  - channel 是否可能 deadlock？
                                       
[类型安全]                              [错误处理]
- TypeScript 类型是否完善？              - error 是否都被检查和处理？
- 是否滥用 any？                        - 是否有合适的错误包装和上报？
- 泛型使用是否合理？                    - panic 是否被 recover？
                                       
[样式]                                  [数据库]
- 是否符合设计稿？                      - SQL 查询是否有索引？
- 响应式适配是否完善？                  - 是否有 N+1 查询问题？
- 是否有样式污染？                      - 事务使用是否正确？
                                       
[安全]                                  [安全]
- XSS 防护（用户输入转义）              - SQL 注入防护
- CSRF token 是否正确使用？             - 认证/授权是否正确？
- 敏感信息是否暴露在前端？              - 输入参数是否校验？
                                       - 敏感数据是否加密？

[共同关注]
- 单元测试覆盖了核心逻辑吗？
- 代码是否容易理解（可读性）？
- 是否引入了不必要的复杂度？
- 变量/函数命名是否清晰？
```

### 3.4 CR Checklist

```markdown
## CR 自查清单（提 MR 前自己过一遍）

### 基础
- [ ] 代码能编译通过 / 构建成功
- [ ] 本地测试全部通过
- [ ] 没有 lint 错误
- [ ] commit message 符合规范

### 逻辑
- [ ] 边界情况已处理（空值、超长输入、并发场景）
- [ ] 错误处理完善（不吞错误、有适当的日志）
- [ ] 不包含硬编码的配置（数据库地址、密钥等）

### 性能
- [ ] 没有 O(n^2) 或更差的算法（除非数据量确认很小）
- [ ] 数据库查询有索引支撑
- [ ] 没有不必要的网络请求 / 数据库查询

### 安全
- [ ] 用户输入已校验和转义
- [ ] 敏感操作有权限检查
- [ ] 没有泄露敏感信息（日志中不打印密码）

### 可维护性
- [ ] 新增的公共函数有注释
- [ ] 复杂逻辑有注释解释"为什么"（不是"做了什么"）
- [ ] 变更有对应的测试
```

---

## 四、CI 流水线（持续集成）

### 4.1 前端 CI

```
前端 CI 流水线
━━━━━━━━━━━━

push 到远端
    │
    ▼
┌─────────────┐    ┌───────────────┐    ┌───────────────┐
│  install     │───→│  lint          │───→│  type-check    │
│  deps        │    │  (ESLint)     │    │  (tsc --noEmit)│
│  (pnpm i)   │    │  ~10s         │    │  ~15s          │
└─────────────┘    └───────────────┘    └───────────────┘
                                              │
                                              ▼
                   ┌───────────────┐    ┌───────────────┐
                   │  build         │←──│  unit test     │
                   │  (vite build)  │    │  (vitest)     │
                   │  ~30-60s       │    │  ~20-60s      │
                   └───────┬───────┘    └───────────────┘
                           │
                           ▼
                   ┌───────────────┐
                   │  upload to     │
                   │  CDN           │
                   │  ~10s          │
                   └───────────────┘
                           │
                   产物：dist/
                   ├── index.html         (~1KB)
                   ├── assets/
                   │   ├── index.a1b2c3.js   (~200KB gzip)
                   │   ├── index.d4e5f6.css  (~30KB gzip)
                   │   └── logo.g7h8i9.png   (~5KB)
                   └── favicon.ico
```

**GitHub Actions 配置示例（前端）：**

```yaml
name: Frontend CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: 20

      - name: Setup pnpm
        uses: pnpm/action-setup@v4
        with:
          version: 9

      - name: Install dependencies
        run: pnpm install --frozen-lockfile
        # --frozen-lockfile: 不更新 lock 文件，确保 CI 和本地一致

      - name: Lint
        run: pnpm lint

      - name: Type check
        run: pnpm type-check

      - name: Test
        run: pnpm test -- --coverage
        # --coverage: 生成测试覆盖率报告

      - name: Build
        run: pnpm build

      - name: Upload build artifact
        uses: actions/upload-artifact@v4
        with:
          name: dist
          path: dist/
```

### 4.2 后端 CI

```
后端 CI 流水线（本项目实际配置）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

push 到远端
    │
    ▼
┌─────────────┐     ┌───────────────────────────────────────┐
│  lint        │────→│  test                                  │
│  (golangci-  │     │  (go test -v -count=1 -race ./...)   │
│   lint)      │     │  需要 MySQL + Redis 服务              │
│  ~15s        │     │  ~30-120s                             │
└─────────────┘     └────────────────┬──────────────────────┘
                                     │
                                     ▼
                    ┌───────────────────────────────────────┐
                    │  build binary                          │
                    │  CGO_ENABLED=0 GOOS=linux go build    │
                    │  → bin/shorturl (~8MB)                 │
                    │  ~20s                                  │
                    └────────────────┬──────────────────────┘
                                     │
                                     ▼
                    ┌───────────────────────────────────────┐
                    │  build Docker image                    │
                    │  docker build -t shorturl:latest .     │
                    │  → 最终镜像 ~15MB                     │
                    │  ~60-120s                              │
                    └────────────────┬──────────────────────┘
                                     │
                                     ▼
                    ┌───────────────────────────────────────┐
                    │  push to registry (生产环境)           │
                    │  docker push registry.example/shorturl │
                    │  本项目 CI 只构建不推送（学习用）       │
                    └───────────────────────────────────────┘
```

**本项目的 CI 配置（`.github/workflows/ci.yml`）关键部分：**

```yaml
jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
      - uses: golangci/golangci-lint-action@v6

  test:
    needs: lint                    # 依赖 lint 通过
    services:
      mysql:                       # 启动 MySQL 容器作为测试依赖
        image: mysql:8.0
        env:
          MYSQL_ROOT_PASSWORD: root123
          MYSQL_DATABASE: shorturl_test
      redis:                       # 启动 Redis 容器
        image: redis:7-alpine
    steps:
      - run: go test -v -count=1 -race ./...
        # -race: 检测数据竞争（goroutine 并发访问共享变量）
        # -count=1: 禁用测试缓存

  build:
    needs: test                    # 依赖测试通过
    steps:
      - run: |
          CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
            -ldflags="-s -w" \
            -o bin/shorturl \
            cmd/api/main.go
        # CGO_ENABLED=0: 纯静态编译
        # -ldflags="-s -w": 去掉调试信息，减小体积 ~30%

  docker:
    needs: build
    steps:
      - run: docker build -t shorturl:latest .
```

### 4.3 前端 vs 后端 CI 对比表

| 对比项 | 前端 | 后端（Go） |
|--------|------|-----------|
| **构建产物** | 静态文件（JS/CSS/HTML/图片） | 单个二进制文件 / Docker 镜像 |
| **产物大小** | 通常 200KB-2MB（gzip 后） | 二进制 5-20MB / 镜像 15-50MB |
| **依赖管理** | `pnpm install` (~10s) | `go mod download` (~5s) |
| **Lint 工具** | ESLint + Prettier | golangci-lint + gofmt |
| **类型检查** | TypeScript `tsc --noEmit` | Go 编译器自带（编译即类型检查） |
| **单元测试** | Vitest / Jest | `go test` |
| **集成测试** | Cypress / Playwright（可选） | `go test` + 真实 MySQL/Redis |
| **构建时间** | 30-120s | 20-60s |
| **测试需要外部服务** | 通常不需要（mock API） | 通常需要（数据库、缓存） |
| **构建缓存** | node_modules 缓存 | Go module 缓存 + Docker layer 缓存 |

**内部工具 vs 开源等价物：**

| 内部 | 开源等价物 | 用途 |
|----------|-----------|------|
| ByteCI / 自研流水线 | GitHub Actions / GitLab CI | CI/CD 流水线 |
| TCE (Toutiao Cloud Engine) | Kubernetes | 容器编排 |
| 自研镜像仓库 | Docker Hub / Harbor / ECR | Docker 镜像存储 |
| ByteNPM | npmjs.com / Verdaccio | npm 私有仓库 |
| 自研 CDN (ByteCDN) | CloudFlare / Akamai / AWS CloudFront | 静态资源分发 |
| Code (内部 Git 平台) | GitHub / GitLab | 代码托管 + CR |
| Lark/飞书 | Slack / Microsoft Teams | 通知 + 协作 |
| 自研 APM | Datadog / New Relic | 应用性能监控 |
| Goofy (前端发布平台) | Vercel / Netlify | 前端部署 |

---

## 五、CD 流水线（持续部署）

### 5.1 前端部署

```
前端部署全景图
━━━━━━━━━━━━

                      CI 构建完成
                           │
                           ▼
                    ┌──────────────┐
                    │  构建产物     │
                    │  dist/       │
                    │  ├── index.html
                    │  ├── assets/
                    │  │   ├── index.a1b2c3.js
                    │  │   └── style.d4e5f6.css
                    │  └── favicon.ico
                    └──────┬───────┘
                           │
              ┌────────────┼────────────┐
              ▼            ▼            ▼
        ┌──────────┐ ┌──────────┐ ┌──────────┐
        │ 上传静态  │ │ 更新 HTML │ │ 刷新 CDN │
        │ 资源到CDN │ │ 入口文件  │ │ 缓存     │
        └──────────┘ └──────────┘ └──────────┘
```

#### 静态资源部署：hash 文件名 + CDN

```
为什么文件名带 hash？
━━━━━━━━━━━━━━━━━━

旧版本文件：                         新版本文件：
  index.a1b2c3.js                    index.x7y8z9.js
  style.d4e5f6.css                   style.m3n4o5.css

优势：
  1. 文件名不同 → CDN 可以设置永久缓存（max-age=31536000）
  2. 新版本上线 → 用户请求新文件名 → 不受旧缓存影响
  3. 如果内容没变 → hash 不变 → 用户继续用缓存
  4. 不需要手动刷新 CDN 缓存（因为文件名变了，是全新的 URL）

这就是「内容寻址」（Content Addressable）：
  文件名 = f(文件内容的 hash)
  内容变了 → 文件名变 → URL 变 → 浏览器自动请求新文件
```

#### HTML 入口文件更新策略

```
关键问题：index.html 不能带 hash
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

用户访问 https://example.com/ 时，浏览器请求的是 index.html
这个文件名不能变（不能叫 index.a1b2c3.html）

所以 index.html 的缓存策略必须不同：
  - 静态资源（JS/CSS/图片）：Cache-Control: max-age=31536000（一年）
  - index.html：           Cache-Control: no-cache（每次都验证）

部署顺序很重要：
  1. 先上传新的 JS/CSS 到 CDN（因为文件名不同，不影响旧版本）
  2. 再更新 index.html（引用新的 JS/CSS 文件名）

为什么这个顺序？
  如果先更新 index.html → 引用了还没上传的新 JS → 页面白屏
  先上传 JS → 旧 index.html 引用旧 JS → 正常
  再更新 index.html → 引用新 JS → 新用户看到新版本
```

#### 灰度发布

```
前端灰度的几种方式
━━━━━━━━━━━━━━━━

方式一：按 UID 分桶
──────────────────────────────────────
  用户请求 → Nginx/网关 读取 cookie 中的 uid
           → uid % 100
           → 0-4 (5%) 返回新版 index.html
           → 5-99 (95%) 返回旧版 index.html

方式二：按地域
──────────────────────────────────────
  北京用户 → 新版本
  其他城市 → 旧版本

方式三：按比例
──────────────────────────────────────
  5% 流量 → 新版本
  95% 流量 → 旧版本
  （通过 Nginx 的 split_clients 或负载均衡器实现）

方式四：Feature Flag（功能开关）
──────────────────────────────────────
  所有用户加载同一版本的代码
  代码中通过 if (featureFlag.enabled('new-feature')) 控制是否展示
  可以在运营平台实时开关，不需要重新部署

实践参考：
  Goofy（前端发布平台）支持按 UID 灰度
  通常流程：5% → 20% → 50% → 100%
  每个阶段观察 1-24 小时的监控数据
```

```
Nginx 灰度配置示例
━━━━━━━━━━━━━━━━━

# 按 cookie 中的 uid 分桶
map $cookie_uid $version {
    ~*[0-4]$   "new";      # uid 尾号 0-4 → 新版本（50%）
    default    "old";       # 其他 → 旧版本
}

server {
    listen 80;

    # 静态资源（带 hash 的文件）→ 长缓存
    location /assets/ {
        root /var/www;
        expires 1y;
        add_header Cache-Control "public, immutable";
    }

    # HTML 入口 → 根据灰度策略返回不同版本
    location / {
        if ($version = "new") {
            root /var/www/v2;
        }
        if ($version = "old") {
            root /var/www/v1;
        }
        add_header Cache-Control "no-cache";
    }
}
```

### 5.2 后端部署

```
后端部署全景图
━━━━━━━━━━━━

CI 构建完成
    │
    ▼
┌───────────────────┐
│  Docker Image      │
│  shorturl:v1.2.3  │
│  → Push to Registry│
└────────┬──────────┘
         │
         ▼
┌───────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                       │
│                                                            │
│  ┌──────────────────────────────────────────────────┐     │
│  │  Deployment: shorturl-api (replicas: 3)           │     │
│  │                                                    │     │
│  │  ┌────────┐   ┌────────┐   ┌────────┐           │     │
│  │  │ Pod-1  │   │ Pod-2  │   │ Pod-3  │           │     │
│  │  │ v1.2.3 │   │ v1.2.3 │   │ v1.2.3 │           │     │
│  │  └────────┘   └────────┘   └────────┘           │     │
│  └──────────────────────────────────────────────────┘     │
│                         ▲                                  │
│                         │                                  │
│  ┌──────────────────────┴───────────────────────────┐     │
│  │  Service: shorturl-service (ClusterIP)            │     │
│  │  负载均衡 → round-robin 分配到各 Pod              │     │
│  └──────────────────────────────────────────────────┘     │
│                         ▲                                  │
│                         │                                  │
│  ┌──────────────────────┴───────────────────────────┐     │
│  │  Ingress / LoadBalancer                           │     │
│  │  外部流量入口：api.example.com → Service           │     │
│  └──────────────────────────────────────────────────┘     │
│                                                            │
└───────────────────────────────────────────────────────────┘
```

#### 滚动更新（Rolling Update）

```
滚动更新过程（本项目 K8s 配置：maxSurge=1, maxUnavailable=0）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

初始状态（3 个 Pod 运行 v1）：
  [Pod-1 v1 ✓]  [Pod-2 v1 ✓]  [Pod-3 v1 ✓]

Step 1: 创建 1 个新 Pod（maxSurge=1，最多多出 1 个）
  [Pod-1 v1 ✓]  [Pod-2 v1 ✓]  [Pod-3 v1 ✓]  [Pod-4 v2 ...]
                                               启动中，运行 startupProbe

Step 2: Pod-4 启动完成并通过 readinessProbe → 接收流量
  [Pod-1 v1 ✓]  [Pod-2 v1 ✓]  [Pod-3 v1 ✓]  [Pod-4 v2 ✓]
  终止 Pod-1 ↓

Step 3: Pod-1 收到 SIGTERM → 优雅关闭 → 处理完当前请求后退出
  [Pod-1 终止中]  [Pod-2 v1 ✓]  [Pod-3 v1 ✓]  [Pod-4 v2 ✓]
  创建 Pod-5 ↓

Step 4:
  [Pod-2 v1 ✓]  [Pod-3 v1 ✓]  [Pod-4 v2 ✓]  [Pod-5 v2 ...]

Step 5:
  [Pod-3 v1 ✓]  [Pod-4 v2 ✓]  [Pod-5 v2 ✓]  [Pod-6 v2 ...]

Step 6（完成）:
  [Pod-4 v2 ✓]  [Pod-5 v2 ✓]  [Pod-6 v2 ✓]

全程服务不中断（maxUnavailable=0 保证始终有足够 Pod 服务）
```

#### 三种部署策略对比

```
策略一：滚动更新（Rolling Update）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

时间线 →
旧版本:  [████████████████████████──────────────────]
新版本:  [──────────────████████████████████████████]
                   渐进替换

优点: 不需要额外资源，K8s 默认策略
缺点: 新旧版本同时存在（可能有兼容性问题）
适用: 大部分场景


策略二：蓝绿部署（Blue-Green）
━━━━━━━━━━━━━━━━━━━━━━━━━━━

时间线 →
蓝（旧）: [████████████████████████│              ]  ← 瞬间停止
绿（新）: [                        │██████████████]  ← 瞬间启动
                            流量切换点

优点: 切换瞬间完成，回滚极快（切回蓝环境）
缺点: 需要双倍资源（两套环境同时运行）
适用: 对切换速度要求高、资源充足的场景


策略三：金丝雀发布（Canary）
━━━━━━━━━━━━━━━━━━━━━━━━

时间线 →
旧版本:  [████████████████████████████████──────]  95% → 0%
新版本:  [░░░░░░░░░░░░░░░████████████████████████]  5% → 100%
          5%流量    观察    确认无误后逐步放大

优点: 风险最小，可以用真实流量验证新版本
缺点: 流程复杂，需要流量管理基础设施
适用: 核心服务、用户量大、不能容忍出错的场景

实践参考:
  大部分服务使用滚动更新
  核心服务（如推荐引擎）使用金丝雀发布
  TCE（内部 K8s 平台）内建了灰度发布能力
```

#### K8s 三种探针

```
三种探针的作用和关系
━━━━━━━━━━━━━━━━━━

容器启动
    │
    ▼
[Startup Probe 开始探测]
    │
    ├── 失败（超过 failureThreshold）→ 杀掉重启
    │
    └── 成功 → Startup Probe 退出，交给 Liveness 和 Readiness
                    │
         ┌──────────┼──────────┐
         ▼                     ▼
  [Liveness Probe]      [Readiness Probe]
         │                     │
    回答: 活着吗？         回答: 能干活吗？
         │                     │
    失败 → 杀掉重启       失败 → 从 Service 摘掉（不分配流量）
    成功 → 继续运行       成功 → 挂回 Service（恢复流量）

实际场景：
  Startup:   Go 服务启动需要连接 MySQL、Redis、加载缓存 → 可能需要 10s
             没有 Startup Probe → Liveness 在服务还没启动好就判定失败 → 反复重启
  Liveness:  服务出现死锁、goroutine 泄露 → 虽然进程还在，但无法处理请求
             Liveness 失败 → K8s 重启容器 → 恢复正常
  Readiness: 服务刚启动还在建数据库连接 / 部署期间旧 Pod 即将下线
             Readiness 失败 → 暂时不给这个 Pod 分流量 → 避免用户看到错误
```

本项目的探针配置（`k8s/deployment.yaml`）：

```yaml
startupProbe:
  httpGet:
    path: /health
    port: 8080
  periodSeconds: 5
  failureThreshold: 12     # 最多等 60 秒启动

livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 15
  failureThreshold: 3

readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 10
  failureThreshold: 3
```

#### 回滚机制

```bash
# K8s 回滚命令
kubectl rollout undo deployment/shorturl-api
# 立即回滚到上一个版本

# 查看部署历史
kubectl rollout history deployment/shorturl-api
# REVISION  CHANGE-CAUSE
# 1         Initial deployment
# 2         Update to v1.2.3
# 3         Update to v1.2.4  ← 当前版本

# 回滚到特定版本
kubectl rollout undo deployment/shorturl-api --to-revision=2

# 回滚原理：
# K8s 保存了每次部署的 ReplicaSet（包含旧版本的 Pod 模板）
# 回滚 = 切换到旧的 ReplicaSet
# 过程和滚动更新一样，只是方向相反
```

### 5.3 前端 vs 后端部署对比表

| 对比项 | 前端 | 后端 |
|--------|------|------|
| **部署产物** | 静态文件上传到 CDN | Docker 镜像部署到 K8s |
| **运行环境** | 用户浏览器 | 服务器容器 |
| **进程模型** | 无进程（静态文件被下载执行） | 长期运行的进程（HTTP server） |
| **灰度粒度** | 按 HTML 入口文件版本 | 按 Pod / 按流量比例 |
| **回滚方式** | 切换 HTML 指向旧版资源 | `kubectl rollout undo` |
| **回滚速度** | 秒级（切换文件指针） | 分钟级（需要启动新 Pod） |
| **服务发现** | DNS 解析到 CDN | K8s Service + DNS |
| **负载均衡** | CDN 节点自带 | K8s Service round-robin |
| **健康检查** | 无（静态文件不需要） | startup/liveness/readiness 探针 |
| **扩缩容** | CDN 自动扩展 | K8s HPA (Horizontal Pod Autoscaler) |
| **内部工具** | Goofy 前端发布平台 | TCE (K8s 平台) |

---

## 六、配置管理

### 6.1 配置的分类

```
配置分类金字塔
━━━━━━━━━━━━

       /\
      /  \
     / 密钥 \           数据库密码、API Key、证书
    / Secret \          绝对不能提交到 Git
   /──────────\
  / 环境相关   \        数据库地址、Redis 地址、日志级别
 /  配置       \       不同环境（dev/staging/prod）不同
/────────────────\
/ 业务配置（Feature  \   功能开关、AB 实验配置、限流阈值
/  Flag / 运行时配置） \  需要不重启就能修改
/──────────────────────\
/ 构建配置                \   编译优化、环境标识、API base URL
/ Build-time Config       \  写死在构建产物中，修改需要重新构建
/──────────────────────────\
```

### 6.2 前端配置管理

```
前端环境变量注入
━━━━━━━━━━━━━━

方式一：构建时注入（Build Time）
──────────────────────────────

.env.development:
  VITE_API_URL=http://localhost:8080

.env.production:
  VITE_API_URL=https://api.example.com

代码中使用：
  const apiUrl = import.meta.env.VITE_API_URL

构建时（vite build）：
  import.meta.env.VITE_API_URL → 被替换为字面量 "https://api.example.com"

特点：
  - 值被"烤进"JS 文件，不能运行时修改
  - 修改配置需要重新构建 + 重新部署
  - 适合：API 地址、应用标识等不常变的配置


方式二：运行时注入（Runtime）
──────────────────────────────

方案 A：HTML meta 标签
  <meta name="api-url" content="https://api.example.com">
  → 部署时由 Nginx/模板引擎替换 content 值

方案 B：全局 JS 配置
  <script src="/config.js"></script>
  → config.js 由服务端根据环境动态生成
  → window.__CONFIG__ = { apiUrl: "https://..." }

方案 C：接口获取
  fetch('/api/config').then(config => { ... })
  → 页面加载时请求配置接口

特点：
  - 不需要重新构建，修改配置文件/接口即可
  - 适合：Feature Flag、AB 实验、需要频繁变更的配置
```

### 6.3 后端配置管理

```
后端配置来源优先级（从高到低）
━━━━━━━━━━━━━━━━━━━━━━━━━━

优先级 1：命令行参数
  ./shorturl --port=9090 --db-host=10.0.0.1

优先级 2：环境变量
  DB_HOST=10.0.0.1 ./shorturl

优先级 3：配置中心（Apollo / Nacos / etcd）
  程序启动时从配置中心拉取，运行时监听变更

优先级 4：配置文件
  config.yaml / config.toml

优先级 5：代码默认值
  configs.DefaultConfig()（本项目的做法）
```

**不同环境的配置来源：**

```
本地开发          测试环境           生产环境
═════════         ═════════         ═════════

.env 文件          K8s ConfigMap     配置中心（Apollo/Nacos）
环境变量           K8s Secret        K8s Secret
代码默认值                           环境变量

本项目做法：                         
  configs/config.go                  
  → DefaultConfig() 返回默认值       
  → main.go 读取环境变量覆盖         
```

本项目的配置管理：

```go
// configs/config.go — 默认配置
func DefaultConfig() *Config {
    return &Config{
        Server: ServerConfig{Port: ":8080"},
        Database: DatabaseConfig{
            Host: "localhost", Port: "3306",
            User: "root", Password: "root123", DBName: "shorturl",
        },
        Redis: RedisConfig{Addr: "localhost:6379"},
    }
}

// K8s 环境通过 ConfigMap 注入环境变量覆盖默认值
// k8s/configmap.yaml:
//   DB_HOST: "mysql-service"
//   REDIS_ADDR: "redis-service:6379"
```

### 6.4 敏感配置管理

```
敏感配置的演进路径
━━━━━━━━━━━━━━━━

Level 0: 硬编码在代码里（千万不要）
  password := "root123"
  → 提交到 Git → 所有人都能看到 → 安全事故

Level 1: .env 文件（本地开发可以）
  DB_PASSWORD=root123
  → .gitignore 排除 .env
  → 但服务器上怎么管理？

Level 2: K8s Secret（基本够用）
  kubectl create secret generic db-secret \
    --from-literal=DB_PASSWORD=s3cur3P@ss
  → Base64 编码存储（注意：Base64 不是加密！）
  → 需要 RBAC 控制谁能读取 Secret

Level 3: Vault / KMS（金融级安全）
  → 加密存储
  → 自动轮转密钥
  → 审计日志（谁在什么时候读取了什么密钥）
  → 内部有统一的密钥管理服务

生产环境最低标准：Level 2（K8s Secret）
金融/支付场景：Level 3（Vault）
```

### 6.5 Feature Flag（功能开关）

```
Feature Flag 工作原理
━━━━━━━━━━━━━━━━━━━

代码中：
  if (featureFlags.isEnabled("new-analytics-page", userId)) {
      return <NewAnalyticsPage />;
  } else {
      return <OldAnalyticsPage />;
  }

运营平台：
  ┌───────────────────────────────────────────┐
  │  Feature: new-analytics-page               │
  │  状态: 灰度中                              │
  │  规则:                                     │
  │    - 内部员工: 100% 开启                   │
  │    - 北京用户: 20% 开启                    │
  │    - 其他地区: 0% 关闭                     │
  │  [全量开启]  [全量关闭]  [调整规则]          │
  └───────────────────────────────────────────┘

优势：
  - 功能未完成可以先合代码（关闭状态），避免长期分支
  - 出问题秒级关闭，不需要回滚部署
  - 可以做 AB 实验（50% 用户看 A，50% 看 B）
  - 代码审查时就能看到完整功能

实践参考：
  大厂通常有统一的 AB 实验平台
  几乎所有用户可见的功能都通过 Feature Flag 上线
  先灰度 → 看数据 → 全量/回滚
```

---

## 七、监控与告警

### 7.1 前端监控

```
前端监控全景
━━━━━━━━━━

┌─────────────────────────────────────────────────────────┐
│                     用户浏览器                            │
│                                                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  性能监控     │  │  错误监控     │  │  行为追踪     │  │
│  │  Performance  │  │  Error       │  │  Analytics    │  │
│  │  FCP/LCP/CLS │  │  JS Error    │  │  PV/UV/Click │  │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  │
│         │                 │                 │           │
│         └─────────────────┼─────────────────┘           │
│                           │                             │
│                    SDK 采集上报                           │
└───────────────────────────┼─────────────────────────────┘
                            │
                            ▼
                   ┌──────────────────┐
                   │  数据收集服务      │
                   │  (Sentry / 自研)  │
                   └────────┬─────────┘
                            │
               ┌────────────┼────────────┐
               ▼            ▼            ▼
        ┌──────────┐ ┌──────────┐ ┌──────────┐
        │ 性能大盘  │ │ 错误聚合  │ │ 行为分析 │
        │ Dashboard │ │ 告警通知  │ │ 转化漏斗 │
        └──────────┘ └──────────┘ └──────────┘
```

#### 性能指标（Core Web Vitals）

```
核心性能指标
━━━━━━━━━━

FCP (First Contentful Paint) — 首次内容渲染
  用户从"白屏"到"看到第一个内容"的时间
  好：< 1.8s  需改进：1.8-3.0s  差：> 3.0s

LCP (Largest Contentful Paint) — 最大内容渲染
  页面主要内容渲染完成的时间（通常是最大的图片或文字块）
  好：< 2.5s  需改进：2.5-4.0s  差：> 4.0s

FID / INP (First Input Delay / Interaction to Next Paint) — 交互响应
  用户第一次交互到浏览器响应的延迟
  好：< 100ms  需改进：100-300ms  差：> 300ms

CLS (Cumulative Layout Shift) — 累积布局偏移
  页面元素意外移动的程度（比如广告加载导致内容跳动）
  好：< 0.1  需改进：0.1-0.25  差：> 0.25

TTI (Time to Interactive) — 可交互时间
  页面完全可交互（JS 加载完成、事件绑定完成）的时间
  好：< 3.8s  需改进：3.8-7.3s  差：> 7.3s

时间线示例：
  0s        1s        2s        3s        4s
  │─────────│─────────│─────────│─────────│
  ├─ FCP ──►│                              (用户看到内容)
  │         ├── LCP ─►│                    (主内容渲染)
  │         │    FID──►│                   (首次交互响应)
  │         │         │  TTI──►│           (完全可交互)
  │         └── CLS 在整个生命周期测量 ──►  (布局稳定性)
```

#### 错误监控

```
前端错误监控
━━━━━━━━━━━

常见错误类型：
  1. JS 运行时错误（TypeError、ReferenceError）
  2. Promise 未捕获的 rejection
  3. 资源加载失败（图片、JS、CSS 404）
  4. API 请求失败（网络超时、500 错误）
  5. 白屏（页面完全无法渲染）

Sentry 集成示例：
  import * as Sentry from "@sentry/react";

  Sentry.init({
    dsn: "https://xxx@sentry.example.com/1",
    tracesSampleRate: 0.1,    // 10% 的请求做性能追踪
    replaysSessionSampleRate: 0.01,  // 1% 的会话录制回放
  });

错误聚合的价值：
  同一个 bug 可能导致 10000 条错误日志
  Sentry 自动把它们聚合为 1 个 Issue
  附带：
    - 错误发生的 URL
    - 浏览器版本
    - 用户操作路径（breadcrumbs）
    - 堆栈信息（配合 source map 还原到源代码行号）
```

#### 埋点（用户行为追踪）

```
埋点分类
━━━━━━

1. 页面浏览（PV/UV）
   用户打开了哪些页面、停留了多长时间

2. 点击行为
   用户点击了哪些按钮、链接

3. 曝光追踪
   哪些内容进入了用户的可视区域

4. 自定义事件
   业务定义的关键操作（提交订单、分享链接等）

实践参考：
  大厂通常有统一的埋点 SDK（前端和客户端通用）
  产品经理定义埋点方案 → 前端/客户端开发者实现 → 数据分析师验证

代码示例：
  // 页面浏览
  tracker.pageView({ page: '/shorten' });

  // 按钮点击
  tracker.click({
    element: 'shorten-button',
    extra: { urlLength: url.length }
  });

  // 转化漏斗
  tracker.event('funnel', {
    step: 'paste_url',        // 步骤 1：粘贴 URL
    // step: 'click_shorten', // 步骤 2：点击缩短
    // step: 'copy_result',   // 步骤 3：复制结果
  });
```

### 7.2 后端监控

```
后端监控：可观测性三大支柱
━━━━━━━━━━━━━━━━━━━━━━━━

         Metrics                 Logs                   Traces
         指标                    日志                   链路追踪
         ──────                  ────                   ────────
         数值型                  文本型                  请求链路
         "发生了多少"            "发生了什么"            "怎么发生的"
         
         例：请求量 500/s        例：error parsing       例：请求经过了
              P99 延迟 200ms          JSON body               API → Service →
              错误率 0.1%            at handler.go:42          MySQL → Redis
         
         工具：                  工具：                  工具：
         Prometheus              ELK / Loki              Jaeger / SkyWalking
         + Grafana               + Grafana               + Grafana
         
         ┌──────────────┐   ┌──────────────┐   ┌──────────────┐
         │   Prometheus  │   │    Loki      │   │    Jaeger    │
         │   存储指标     │   │   存储日志   │   │  存储 Trace   │
         └──────┬───────┘   └──────┬───────┘   └──────┬───────┘
                │                  │                  │
                └──────────────────┼──────────────────┘
                                   │
                            ┌──────▼──────┐
                            │   Grafana    │
                            │   统一看板   │
                            └─────────────┘

内部等价：
  Metrics → 自研 Metrics 平台 + Prometheus 兼容
  Logs → 自研日志平台（支持结构化查询）
  Traces → 自研 Trace 平台（类似 Jaeger）
  统一看板 → Grafana / 自研大盘
```

#### Metrics（指标）—— 本项目已实现

本项目在 `internal/middleware/metrics.go` 中实现了 Prometheus 指标采集：

```
本项目的 Metrics 架构
━━━━━━━━━━━━━━━━━━━

HTTP 请求 → MetricsMiddleware() → Handler 处理 → 记录指标
                  │
                  ├── http_requests_total (Counter)
                  │   标签: method, path, status
                  │   例: http_requests_total{method="POST",path="/api/v1/shorten",status="201"} 42
                  │
                  └── http_request_duration_seconds (Histogram)
                      标签: method, path
                      桶: 5ms, 10ms, 25ms, 50ms, 100ms, 250ms, 500ms, 1s, 2.5s, 5s
                      例: http_request_duration_seconds_bucket{le="0.1"} 95
                          （100ms 以内完成的请求有 95 个）

Prometheus 查询（PromQL）示例：
  # 每秒请求数（QPS）
  rate(http_requests_total[5m])

  # P99 延迟
  histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

  # 错误率
  rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])
```

#### 四个黄金指标（Google SRE 提出）

```
四个黄金指标（Four Golden Signals）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

1. 延迟（Latency）
   成功请求的响应时间
   关注 P50/P95/P99，而不是平均值
   为什么？平均延迟 50ms 可能藏着 1% 的请求延迟 5 秒
   
   P50 = 50% 的请求在这个时间内完成（中位数）
   P95 = 95% 的请求在这个时间内完成
   P99 = 99% 的请求在这个时间内完成

2. 流量（Traffic）
   系统的负载量
   HTTP 服务：每秒请求数（QPS/RPS）
   消息队列：每秒消费消息数
   数据库：每秒查询数

3. 错误率（Errors）
   失败请求的比例
   HTTP 5xx / 总请求数
   目标：< 0.1%（千分之一）

4. 饱和度（Saturation）
   系统资源的使用程度
   CPU 使用率、内存使用率、磁盘 IO、连接池使用率
   超过 80% 就需要关注

这四个指标覆盖了"服务是否健康"的核心维度：
  延迟高 → 用户体验差
  流量异常 → 可能被攻击或上游故障
  错误多 → 功能不可用
  饱和度高 → 即将崩溃
```

#### Logs（日志）

```
日志级别与使用场景
━━━━━━━━━━━━━━━━

DEBUG   开发调试信息（生产环境关闭）
        log.Debug("cache hit", "key", shortCode)

INFO    正常业务流程
        log.Info("short URL created", "code", "abc123", "url", originalURL)

WARN    异常但可恢复
        log.Warn("cache miss, fallback to DB", "key", shortCode)

ERROR   错误，需要关注
        log.Error("failed to query MySQL", "err", err)

FATAL   致命错误，程序退出
        log.Fatal("failed to connect to database", "err", err)

结构化日志 vs 非结构化日志：

  非结构化（不推荐）：
    2024-01-15 10:30:45 ERROR: Failed to create short URL for https://example.com, error: duplicate key

  结构化（推荐）：
    {"time":"2024-01-15T10:30:45Z","level":"ERROR","msg":"failed to create short URL",
     "url":"https://example.com","error":"duplicate key","request_id":"abc-123"}

  为什么推荐结构化？
    - 可以被 ELK/Loki 解析和索引
    - 可以按字段搜索：level=ERROR AND url="https://example.com"
    - 可以聚合统计：每分钟 ERROR 日志数量
```

#### Traces（链路追踪）

```
一个请求的完整链路
━━━━━━━━━━━━━━━━

用户请求: POST /api/v1/shorten

Trace ID: abc-123-def-456

├── [Span 1] HTTP Handler    ──────────────────── 总耗时 45ms
│   │
│   ├── [Span 2] Validate URL        ─── 2ms
│   │
│   ├── [Span 3] Generate Short Code  ─── 1ms
│   │   │
│   │   ├── [Span 4] Snowflake ID    ─── 0.1ms
│   │   └── [Span 5] Base62 Encode   ─── 0.1ms
│   │
│   ├── [Span 6] Check Duplicate     ─── 15ms
│   │   │
│   │   ├── [Span 7] Redis GET       ─── 3ms (cache miss)
│   │   └── [Span 8] MySQL SELECT    ─── 12ms
│   │
│   ├── [Span 9] Save to MySQL       ─── 20ms
│   │   └── [Span 10] MySQL INSERT   ─── 20ms
│   │
│   └── [Span 11] Cache to Redis     ─── 5ms
│       └── [Span 12] Redis SET      ─── 5ms

价值：
  一眼就能看出 MySQL INSERT 占了 45% 的时间
  如果某个请求突然慢了，链路追踪直接定位到哪个环节
  跨服务调用时（A → B → C），可以看到完整调用链

实践参考：
  每个请求都带 Trace ID
  日志中打印 Trace ID
  出问题时：告警 → 看 Trace → 看具体 Span 的日志 → 定位根因
```

### 7.3 告警

#### 告警规则设计

```
告警规则示例（Prometheus AlertManager）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

# P99 延迟告警
- alert: HighLatencyP99
  expr: histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m])) > 0.5
  for: 5m                    # 持续 5 分钟才触发（避免瞬时尖刺）
  labels:
    severity: warning
  annotations:
    summary: "P99 延迟超过 500ms"
    description: "{{ $labels.instance }} 的 P99 延迟为 {{ $value }}s"

# 错误率告警
- alert: HighErrorRate
  expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.01
  for: 3m                    # 错误率超过 1% 持续 3 分钟
  labels:
    severity: critical
  annotations:
    summary: "错误率超过 1%"

# Pod 重启告警
- alert: PodRestarting
  expr: increase(kube_pod_container_status_restarts_total[1h]) > 3
  labels:
    severity: warning
  annotations:
    summary: "Pod 1 小时内重启超过 3 次"
```

#### 告警通知链路

```
告警通知链路
━━━━━━━━━━

Prometheus 检测到异常
    │
    ▼
AlertManager 接收告警
    │
    ├── 去重：相同告警不重复发送
    ├── 分组：同一服务的多个告警合并为一条通知
    ├── 静默：维护期间临时屏蔽告警
    └── 路由：根据 severity 发送到不同渠道
         │
         ├── critical → 电话 + 飞书消息 + PagerDuty
         ├── warning  → 飞书消息 + 邮件
         └── info     → 飞书群消息

实践参考：
  飞书机器人 webhook → 飞书群
  @具体人 → On-call 工程师
  升级链：5 分钟无响应 → 通知备用 On-call → 10 分钟无响应 → 通知 TL
```

#### On-call 轮班制度

```
On-call 轮班
━━━━━━━━━━━

周一    周二    周三    周四    周五    周六    周日
 A       B       C       A       B       A       B    ← Primary
 B       C       A       B       C       C       A    ← Secondary

Primary:  第一个接电话/处理告警的人
Secondary: Primary 联系不上时的备份

On-call 职责：
  1. 5 分钟内响应告警
  2. 评估影响范围（多少用户受影响？）
  3. 执行紧急处理（回滚/限流/降级）
  4. 事后写故障报告（Postmortem）

实践参考：
  On-call 排班在飞书日历中
  告警自动 @当前 On-call 人
  故障分级：P0(全站不可用) > P1(核心功能不可用) > P2(非核心功能异常) > P3(体验问题)
  P0 故障要求 15 分钟内拉起 War Room（线上会议），所有相关人参加
```

---

## 八、线上运维

### 8.1 日志查询和排障流程

```
线上排障标准流程
━━━━━━━━━━━━━━

Step 1: 接到告警 / 用户反馈
    │
    ▼
Step 2: 确认影响范围
    ├── 看监控大盘：错误率、延迟、流量是否异常
    ├── 看告警详情：哪个服务、哪个接口
    └── 判断严重程度：P0/P1/P2/P3
    │
    ▼
Step 3: 快速止血（先恢复服务，再查根因）
    ├── 如果是刚发布导致 → 立即回滚
    ├── 如果是流量突增 → 限流 / 扩容
    ├── 如果是依赖故障 → 降级（返回兜底数据）
    └── 如果是配置错误 → 修改配置 / 回滚配置
    │
    ▼
Step 4: 根因定位
    ├── Metrics: 哪个指标异常？从什么时间开始？
    ├── Logs: 对应时间段的 ERROR 日志
    ├── Traces: 具体请求的调用链路
    └── 关联变更: 最近有没有代码发布/配置变更/依赖升级？
    │
    ▼
Step 5: 修复
    │
    ▼
Step 6: 复盘（Postmortem）
    ├── 时间线：几点发现、几点止血、几点恢复
    ├── 根因分析：为什么发生？
    ├── 影响范围：多少用户受影响？
    └── 改进项：如何避免再次发生？
```

**日志查询示例：**

```bash
# 在 K8s 中查看 Pod 日志
kubectl logs -f deployment/shorturl-api --tail=100
# -f: 实时流式输出（类似 tail -f）
# --tail=100: 最近 100 行

# 按关键词过滤
kubectl logs deployment/shorturl-api | grep ERROR

# 在 ELK/Loki 中查询（Grafana 界面）
# 查询语句示例：
{app="shorturl"} |= "ERROR" | json | status >= 500
# 含义：app=shorturl 的日志中，包含 ERROR 且 status >= 500
```

### 8.2 灰度验证 → 全量发布

```
安全发布流程
━━━━━━━━━━

Step 1: 代码合入 main
    │
    ▼
Step 2: CI 全部通过
    │
    ▼
Step 3: 部署到 Staging 环境（预发布环境）
    │   连接生产数据库的只读副本
    │   功能验证 + 自动化测试
    │
    ▼
Step 4: 灰度 5%（金丝雀发布）
    │   观察 15-30 分钟
    │   看 Metrics：延迟、错误率是否正常
    │   看 Logs：有没有新的 ERROR
    │   看 Traces：调用链是否正常
    │
    ├── 异常 → 立即回滚 → 排查问题
    │
    ▼
Step 5: 灰度 20%
    │   观察 30 分钟 - 1 小时
    │
    ▼
Step 6: 灰度 50%
    │   观察 1-2 小时
    │
    ▼
Step 7: 全量 100%
    │   继续观察 24 小时
    │
    ▼
Step 8: 发布完成，清理旧版本资源

前端灰度时间线通常更短（因为影响范围可以通过 Feature Flag 精确控制）
后端灰度时间线通常更长（因为后端故障可能导致数据不一致）
```

### 8.3 紧急回滚操作

```
前端紧急回滚
━━━━━━━━━━━

方式一：切换 HTML 入口
  # Goofy（前端发布平台）一键回滚
  # 或 Nginx 配置切换到上一个版本的 HTML
  # 耗时：秒级

方式二：CDN 回源切换
  # CDN 回源地址指向上一个版本
  # 耗时：1-5 分钟（CDN 缓存刷新）

方式三：Feature Flag 关闭
  # 如果功能用了 Feature Flag
  # 直接在平台关闭 → 秒级生效
  # 不需要重新部署


后端紧急回滚
━━━━━━━━━━━

方式一：K8s 回滚
  kubectl rollout undo deployment/shorturl-api
  # 耗时：1-3 分钟（启动新 Pod + 滚动替换）

方式二：部署旧版本镜像
  kubectl set image deployment/shorturl-api \
    shorturl-api=shorturl:v1.2.2   # 回滚到 v1.2.2
  # 耗时：1-3 分钟

方式三：流量切换（蓝绿部署场景）
  # 把流量从绿环境切回蓝环境
  # 耗时：秒级

回滚后：
  1. 确认服务恢复正常
  2. 通知相关人员
  3. 排查根因
  4. 修复后重新走发布流程
```

### 8.4 容量规划

```
容量规划思路
━━━━━━━━━━

Step 1: 预估 QPS
  日活用户：100 万
  平均每人每天访问 10 次
  总请求量：1000 万/天
  日均 QPS = 10,000,000 / 86,400 ≈ 115 QPS
  峰值 QPS = 日均 × 3~5 ≈ 350-575 QPS（经验系数）

Step 2: 单 Pod 承载能力（压测得到）
  单个 Pod (0.5 CPU, 128Mi) 压测结果：
  - 200 QPS 时 P99 < 50ms
  - 500 QPS 时 P99 < 200ms
  - 1000 QPS 时 P99 > 500ms（开始打满）

Step 3: 计算需要几个 Pod
  目标：峰值 QPS 500，单 Pod 承载 200 QPS
  需要 Pod 数 = 500 / 200 = 2.5 → 向上取整 = 3
  再留 50% buffer（应对突发流量）= 3 × 1.5 ≈ 5 个 Pod

Step 4: 计算机器资源
  5 个 Pod × 0.5 CPU = 2.5 CPU 核心
  5 个 Pod × 128Mi = 640 Mi 内存
  加上 MySQL、Redis、系统开销...
  大约需要 1 台 4 核 8G 的机器（或 2 台 2 核 4G）

Step 5: 自动扩缩容（HPA）
  K8s HPA 根据 CPU 使用率自动调整 Pod 数量：
    CPU > 70% → 扩容（最多 10 个 Pod）
    CPU < 30% → 缩容（最少 2 个 Pod）
```

```yaml
# K8s HPA 配置示例
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: shorturl-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: shorturl-api
  minReplicas: 2           # 最少 2 个 Pod
  maxReplicas: 10          # 最多 10 个 Pod
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70    # CPU 超过 70% 就扩容
```

### 8.5 大促保障

```
大促保障全流程（如双 11、春晚红包）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

T-30天: 评估与规划
  ├── 预估峰值流量（通常是日常 5-10 倍）
  ├── 梳理核心链路（哪些服务不能挂）
  ├── 确定保障目标（可用性 99.99%）
  └── 资源申请（提前扩容机器）

T-14天: 全链路压测
  ├── 压测环境搭建（尽量和生产一致）
  ├── 录制生产流量 → 放大 5-10 倍回放
  ├── 找到瓶颈：数据库连接池不够？Redis 内存不足？
  └── 逐一优化并回归验证

T-7天: 预案演练
  ├── 限流预案：QPS 超过阈值 → 返回降级页面
  ├── 降级预案：非核心功能关闭（如推荐、评论）
  ├── 熔断预案：下游服务不可用 → 直接返回兜底数据
  ├── 切流预案：某机房故障 → 流量切到备用机房
  └── 每个预案都要实际演练，确认能生效

T-1天: 最终检查
  ├── 代码冻结（不允许任何发布）
  ├── 资源确认（Pod 数量、机器规格）
  ├── 值班安排（7×24 小时）
  └── 通讯群建好（War Room 群、决策群）

T-Day: 大促当天
  ├── 提前 2 小时扩容到预案容量
  ├── 实时盯监控大盘
  ├── 流量异常 → 按预案执行
  └── 活动结束 → 逐步缩容

T+1天: 复盘
  ├── 实际流量 vs 预估流量
  ├── 有没有触发预案？效果如何？
  ├── 发现了什么问题？
  └── 沉淀为文档，下次改进
```

```
限流降级示意（本项目的 RateLimiter 属于限流的一种）
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

正常流量:
  用户请求 → Rate Limiter → Handler → 正常响应

限流生效:
  用户请求 → Rate Limiter → 429 Too Many Requests
                            "系统繁忙，请稍后再试"

降级生效:
  用户请求 → Handler → 调用推荐服务超时
                     → 返回兜底数据（热门链接列表）
                        而不是返回错误

熔断生效:
  用户请求 → Handler → 检测到下游 MySQL 50% 请求超时
                     → 熔断器打开 → 直接返回缓存数据
                        不再请求 MySQL（保护 MySQL 不被打崩）
                     → 每隔 30 秒试探一个请求
                     → MySQL 恢复 → 熔断器关闭 → 恢复正常
```

---

## 九、前端 vs 后端全链路对比总表

| 阶段 | 维度 | 前端 | 后端（Go） |
|------|------|------|-----------|
| **开发** | 语言 | TypeScript (JavaScript) | Go |
| | 包管理 | pnpm / npm / yarn | go mod |
| | 构建工具 | Vite / Webpack / Rspack | go build |
| | 开发体验 | HMR 毫秒级热更新 | air 秒级重启 |
| | 依赖服务 | 通常不需要（mock API） | MySQL / Redis / Kafka |
| | 环境启动 | `pnpm dev` | `docker compose up -d` + `go run` |
| **规范** | Lint | ESLint | golangci-lint |
| | 格式化 | Prettier | gofmt（内置，无争议） |
| | 类型检查 | tsc --noEmit | 编译即类型检查 |
| | Git hooks | Husky + lint-staged | pre-commit |
| **CR** | 重点 | 组件设计/性能/类型 | 并发安全/错误处理/SQL |
| | 工具 | GitHub PR / GitLab MR / 飞书 Code | 同左 |
| **CI** | Lint | ESLint ~10s | golangci-lint ~15s |
| | 测试 | Vitest/Jest ~20-60s | go test ~30-120s |
| | 构建 | vite build ~30-60s | go build ~20s |
| | 特殊步骤 | type-check | race detection / Docker build |
| | 产物 | dist/ (静态文件) | 二进制 / Docker 镜像 |
| | 产物大小 | 200KB-2MB (gzip) | 8-20MB 二进制 / 15-50MB 镜像 |
| **CD** | 部署目标 | CDN + Nginx | K8s 集群 |
| | 部署方式 | 上传文件 + 切换入口 | 镜像推送 + 滚动更新 |
| | 灰度 | 按 UID/地域/比例切 HTML | 按 Pod/流量比例 |
| | 回滚速度 | 秒级（切文件指针） | 分钟级（启动新 Pod） |
| | 健康检查 | 无需（静态文件） | startup/liveness/readiness |
| | 扩缩容 | CDN 自动 | K8s HPA |
| **配置** | 环境区分 | .env.development/production | ConfigMap + Secret |
| | 注入时机 | 构建时（大部分） | 运行时（环境变量） |
| | 敏感配置 | 不允许放前端 | Secret / Vault |
| | 动态配置 | Feature Flag | 配置中心(Apollo/Nacos) |
| **监控** | 性能 | FCP/LCP/CLS/INP | P50/P95/P99 延迟 |
| | 错误 | Sentry / 自研 | 结构化日志 + 告警 |
| | 追踪 | 用户行为埋点 | 分布式链路追踪(Jaeger) |
| | 指标 | Web Vitals | Prometheus + Grafana |
| **运维** | 日志 | 浏览器 Console + Sentry | kubectl logs / ELK / Loki |
| | 回滚 | 切入口文件 / Feature Flag | kubectl rollout undo |
| | 容量 | CDN 带宽 | Pod 数量 + 机器规格 |
| | 大促 | CDN 预热 + 静态化 | 扩容 + 限流 + 降级 + 熔断 |
| **内部工具** | 发布平台 | Goofy | TCE (K8s) |
| | 监控 | 自研 APM | 自研 Metrics/Logs/Traces |
| | CDN | ByteCDN | - |
| | CI/CD | ByteCI | ByteCI |

---

## 十、这个短链接项目覆盖了哪些环节

下面对照全链路，标注本项目（micro-services-learn / shorturl）已经覆盖的环节和对应文件。

### 10.1 覆盖情况总览

```
全链路覆盖图
━━━━━━━━━━

需求 → 设计 → 开发 → CR → CI → CD → 监控 → 运维
                ✅    ⬜   ✅   ✅   ✅    ⬜

✅ = 项目已覆盖
⬜ = 项目未覆盖（或部分覆盖）
```

### 10.2 详细覆盖映射

| 全链路环节 | 覆盖程度 | 项目中的文件/功能 | 说明 |
|-----------|---------|------------------|------|
| **本地开发环境** | ✅ 完整 | `docker-compose.yml` `Makefile` `.env.example` `.vscode/launch.json` | Docker Compose 编排 MySQL+Redis，Makefile 统一命令 |
| **代码分层架构** | ✅ 完整 | `cmd/api/main.go` `internal/handler/` `internal/service/` `internal/repository/` `internal/cache/` `internal/model/` | Handler → Service → Repository/Cache 三层架构 |
| **配置管理** | ✅ 完整 | `configs/config.go` `.env.example` `k8s/configmap.yaml` | 代码默认值 + 环境变量 + K8s ConfigMap |
| **单元测试** | ✅ 完整 | `internal/handler/short_url_test.go` `internal/service/short_url_test.go` `internal/repository/short_url_test.go` `internal/cache/redis_test.go` `internal/util/base62_test.go` `internal/util/snowflake_test.go` `internal/model/short_url_test.go` `internal/middleware/metrics_test.go` `internal/middleware/ratelimit_test.go` `internal/analytics/collector_test.go` | 每个模块都有测试 |
| **基准测试** | ✅ 完整 | `internal/service/bench_test.go` | 性能基准测试 |
| **CI 流水线** | ✅ 完整 | `.github/workflows/ci.yml` | lint → test → build → Docker build |
| **Docker 容器化** | ✅ 完整 | `Dockerfile` `docker-compose.yml` | 多阶段构建，~15MB 镜像 |
| **K8s 部署** | ✅ 完整 | `k8s/deployment.yaml` `k8s/service.yaml` `k8s/configmap.yaml` | Deployment + Service + ConfigMap，包含三种探针 |
| **Prometheus 监控** | ✅ 完整 | `internal/middleware/metrics.go` | 请求计数器 + 延迟直方图 |
| **限流** | ✅ 完整 | `internal/middleware/ratelimit.go` | Token Bucket 限流 |
| **异步处理** | ✅ 完整 | `internal/analytics/collector.go` | Go channel 模拟消息队列，Producer-Consumer 模式 |
| **缓存策略** | ✅ 完整 | `internal/cache/redis.go` | Cache-Aside Pattern + TTL |
| **分布式 ID** | ✅ 完整 | `internal/util/snowflake.go` `internal/util/base62.go` | Snowflake ID + Base62 编码 |
| **Proto 定义** | ✅ 完整 | `proto/shorturl.proto` | gRPC/Protobuf 接口定义 |
| **Git 规范** | ✅ 部分 | `.github/PULL_REQUEST_TEMPLATE.md` `.github/ISSUE_TEMPLATE/` `.github/dependabot.yml` `CONTRIBUTING.md` | PR 模板、Issue 模板、贡献指南 |
| **安全** | ✅ 部分 | `SECURITY.md` `Dockerfile`（非 root 用户） | 安全策略文档、容器安全最佳实践 |

### 10.3 还差什么

| 全链路环节 | 缺失内容 | 学习建议 |
|-----------|---------|---------|
| **前端项目** | 项目纯后端，没有前端 | 尝试用 React/Vue 写一个短链接管理页面 |
| **代码审查** | 没有实际 CR 流程 | 在 GitHub 上给自己发 PR，模拟 CR 流程 |
| **CD 流水线** | CI 只构建不推送/不部署 | 添加 docker push + kubectl apply 步骤 |
| **灰度发布** | 没有灰度配置 | 学习 Istio / Nginx Ingress 的流量切分 |
| **日志系统** | 只有 log.Printf，没有结构化日志 | 引入 slog / zap，输出 JSON 格式日志 |
| **链路追踪** | 没有 Trace | 引入 OpenTelemetry SDK |
| **Grafana 大盘** | 有 Prometheus 指标但没有可视化 | 搭建 Grafana + 导入 Prometheus 数据源 |
| **告警规则** | 没有 AlertManager 配置 | 写 Prometheus alerting rules |
| **K8s Secret** | 密码放在 ConfigMap 中（不安全） | 改用 K8s Secret 管理敏感配置 |
| **HPA 自动扩缩容** | 没有 HPA 配置 | 添加 HPA 配置，压测验证扩缩容效果 |
| **Ingress** | Service 是 ClusterIP，无外部访问 | 添加 Ingress 配置，暴露外部访问 |
| **数据库迁移** | 只有 init.sql，没有版本化迁移 | 引入 golang-migrate 管理数据库 schema 变更 |
| **消息队列** | 用 channel 模拟，不是真正的 MQ | 引入 Kafka/RabbitMQ 做真正的异步解耦 |
| **大促保障** | 没有全链路压测/降级/熔断 | 学习 go-zero / sentinel-golang 的限流降级能力 |

### 10.4 建议的学习路径

```
你在这里
    │
    ▼
[Phase 1-5 已完成]  Go 基础 + MySQL + Redis + Docker + K8s + CI
    │
    ▼
推荐下一步：
    │
    ├── 方向 A：补前端（全栈完整闭环）
    │   ├── 用 React + Vite 写短链接管理页面
    │   ├── 实现前端 CI（lint + type-check + build）
    │   └── 部署到 CDN / Vercel / Goofy
    │
    ├── 方向 B：深入后端基础设施
    │   ├── 结构化日志（slog/zap）+ ELK/Loki
    │   ├── 链路追踪（OpenTelemetry + Jaeger）
    │   ├── Grafana 监控大盘搭建
    │   └── 告警规则 + AlertManager
    │
    ├── 方向 C：生产级运维能力
    │   ├── K8s Ingress + HPA + Secret
    │   ├── 灰度发布（Istio / Argo Rollouts）
    │   ├── 全链路压测（k6 / locust）
    │   └── 混沌工程（Chaos Mesh — 主动注入故障测试系统韧性）
    │
    └── 方向 D：微服务架构演进
        ├── 引入真正的消息队列（Kafka）
        ├── 服务拆分（Analytics 独立部署）
        ├── gRPC 服务间通信
        └── 服务网格（Istio/Linkerd）
```

---

> **最后一句话总结：** 从代码到用户能访问，前端走的是「静态文件 → CDN → 浏览器」的路，后端走的是「Docker 镜像 → K8s → 容器进程」的路。两条路在 CI 之前是相似的（写代码 → lint → 测试 → CR），在 CI 之后分道扬镳。理解这两条路的差异和共性，就理解了现代 Web 应用的完整交付链路。

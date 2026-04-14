# Phase 1 学习笔记：单体 MVP（短链接服务）

## 目录

- [一、Go 语法详解：从 TypeScript 到 Go](#一go-语法详解从-typescript-到-go)
- [二、Go Modules 依赖管理](#二go-modules-依赖管理)
- [三、分层架构深入](#三分层架构深入)
- [四、数据库设计深入](#四数据库设计深入)
- [五、GORM ORM 详解](#五gorm-orm-详解)
- [六、Gin 框架详解](#六gin-框架详解)
- [七、HTTP 协议基础](#七http-协议基础)
- [八、连接池深入](#八连接池深入)
- [九、测试体系完善](#九测试体系完善)
- [十、Phase 1 不足分析与 Phase 2 改进预览](#十phase-1-不足分析与-phase-2-改进预览)

---

## 一、Go 语法详解：从 TypeScript 到 Go

### 核心语法对照表

**【学习要点】Go 的设计哲学是"少即是多"**

Go 的作者 Rob Pike 说过："Go 的成功不在于它有什么特性，而在于它没有什么特性。" TypeScript 追求表达力（泛型、装饰器、条件类型），Go 追求简洁和可读性。一个 Go 程序员读另一个人的代码，基本不会遇到"看不懂的语法"。

**【前端工程师 FAQ】为什么 Go 没有 class？**

前端工程师第一次写 Go 最常问的问题。Go 用 `struct`（数据）+ 方法（绑定到 struct 的函数）替代了 class。没有继承，只有组合（composition）。Go 的设计者认为继承层级会导致脆弱的基类问题（修改父类影响所有子类），组合更灵活。

```
TypeScript（class + 继承）:
  class Animal { name: string; speak() {} }
  class Dog extends Animal { speak() { return "woof" } }

Go（struct + 组合 + 接口）:
  type Animal struct { Name string }
  type Dog struct { Animal }          // 组合，不是继承
  func (d Dog) Speak() string { return "woof" }

  关键区别：
  - Go 没有 extends / super
  - 通过嵌入（embedding）复用代码，不是继承
  - 多态通过 interface 实现，不是继承链
```

```
TypeScript 的特性数量                Go 的特性数量
████████████████████████  (~40+)     ████████████  (~25)
泛型、装饰器、联合类型、              没有继承、没有异常、没有泛型(1.18前)
映射类型、条件类型、enum...           没有类、没有构造函数...
```

| Go | TypeScript | 说明 |
|----|-----------|------|
| `func main()` | `function main()` | 入口函数 |
| `var x int = 1` | `let x: number = 1` | 变量声明 |
| `x := 1` | `const x = 1` | 短声明（自动推断类型）|
| `func(a int) string` | `(a: number) => string` | 函数签名（参数类型在后）|
| `(result, err)` | `try-catch` | 多返回值错误处理 |
| `*Type` (指针) | 引用类型（自动） | JS 对象默认引用传递 |
| `&value` (取地址) | 不需要 | Go 值类型需要显式取地址 |
| `struct` | `interface / type` | 定义数据结构 |
| `大写开头 = public` | `export` | 访问控制 |
| `小写开头 = private` | 无 export | 包内可见 |
| `interface` | `interface` | 但 Go 的是隐式实现（鸭子类型）|
| `goroutine` | `async/await` + `Web Worker` | 并发原语 |
| `channel` | `EventEmitter` / `postMessage` | 通信机制 |
| `defer` | `finally` | 延迟执行（资源清理）|
| `panic/recover` | `throw/catch` | 异常处理（不推荐常规使用）|

### 变量声明与类型系统

```go
// ---- Go 变量声明 ----
var name string = "hello"    // 完整声明（类型在变量名后面！）
var age = 25                 // 类型推断
count := 100                 // 短声明（最常用，只能在函数内部使用）
const maxRetry = 3           // 常量

// ---- TypeScript 等价 ----
// let name: string = "hello"
// let age = 25
// const count = 100
// const maxRetry = 3
```

**【Go 知识点】Go 的类型系统 vs TypeScript**

```
Go 类型系统（静态 + 强类型）:
  ┌──────────────────────────────────────────┐
  │  基础类型                                 │
  │  int, int8, int16, int32, int64          │
  │  uint, uint8, uint16, uint32, uint64     │
  │  float32, float64                        │
  │  string, bool, byte, rune                │
  ├──────────────────────────────────────────┤
  │  复合类型                                 │
  │  array [N]T    固定长度                   │
  │  slice []T     动态长度（最常用）          │
  │  map   map[K]V 键值对                     │
  │  struct        自定义结构体                │
  ├──────────────────────────────────────────┤
  │  特殊类型                                 │
  │  pointer  *T   指针                       │
  │  interface     接口（鸭子类型）            │
  │  channel  chan T  协程通信                 │
  │  func          函数也是类型                │
  └──────────────────────────────────────────┘

TypeScript 类型系统（静态 + 结构化）:
  ┌──────────────────────────────────────────┐
  │  number (不区分整数/浮点)                  │
  │  string, boolean                          │
  │  Array<T> / T[]                           │
  │  Record<K, V> / Map<K, V>                 │
  │  interface / type                         │
  │  union (A | B), intersection (A & B)      │
  │  generic <T>, conditional, mapped types   │
  └──────────────────────────────────────────┘
```

| 对比维度 | Go | TypeScript |
|---------|-----|-----------|
| 整数类型 | `int8/16/32/64`, `uint8/16/32/64` | 只有 `number`（64 位浮点） |
| 字符串 | 不可变字节序列，UTF-8 | 不可变 UTF-16 |
| 空值 | `nil`（仅指针/接口/map/slice/channel） | `null`, `undefined` |
| 类型转换 | 显式：`int64(x)` | 自动或 `as` 断言 |
| 零值 | 所有类型都有零值（int→0, string→"", bool→false） | `undefined` |

### 错误处理：Go 的 `error` vs TypeScript 的 `try-catch`

**【学习要点】这是前端转 Go 最需要适应的地方**

Go 没有 `try-catch`。每个可能出错的函数都返回 `(result, error)`，调用者必须逐个检查。这看起来啰嗦，但好处是：错误处理路径完全可见，不会有"深处抛出异常，外层忘记 catch"的问题。

```go
// ---- Go 错误处理（显式） ----
result, err := doSomething()
if err != nil {
    return fmt.Errorf("context info: %w", err)  // 包装错误，保留上下文
}
// 使用 result...

// ---- TypeScript 等价（隐式） ----
// try {
//   const result = await doSomething()
// } catch(err) {
//   throw new Error(`context info: ${err.message}`)
// }
```

**errors.Is() vs ==**：

```go
// 错误可以被包装（wrap），类似 JS 的 Error cause 链
originalErr := gorm.ErrRecordNotFound
wrappedErr := fmt.Errorf("query failed: %w", originalErr)

// == 只能比较最外层
wrappedErr == gorm.ErrRecordNotFound  // false !!

// errors.Is() 会递归拆包，找到链中的任意一层
errors.Is(wrappedErr, gorm.ErrRecordNotFound)  // true ✅
```

```
错误包装链：
  wrappedErr: "query failed: record not found"
       │
       ▼ Unwrap()
  gorm.ErrRecordNotFound: "record not found"

类比 JS 的 Error.cause (ES2022):
  new Error("query failed", { cause: originalError })
```

### defer/panic/recover 三件套

**【Go 知识点】`defer` — 延迟执行，类似 `finally`**

`defer` 语句注册一个函数调用，在当前函数返回前执行。多个 defer 按 LIFO（后进先出）顺序执行。

```go
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()  // 不管后面是否出错，函数返回前一定会关闭文件

    // 读文件...可能很长的逻辑
    // 不用担心忘记 Close，defer 已经安排好了
    return nil
}
```

```
defer 执行顺序（LIFO 栈）:

func example() {
    defer fmt.Println("1")  ──→  注册到 defer 栈
    defer fmt.Println("2")  ──→  注册到 defer 栈
    defer fmt.Println("3")  ──→  注册到 defer 栈
    fmt.Println("main")
}

执行输出:
  main    ← 先执行主体
  3       ← defer 栈弹出（后进先出）
  2
  1

类比 TypeScript:
  try {
    // main logic
  } finally {
    // cleanup（但只有一个 finally 块，不像 defer 可以写多个）
  }
```

**项目中的 defer 使用场景**：

```go
// 1. 互斥锁（Snowflake、TokenBucket）
func (s *Snowflake) Generate() uint64 {
    s.mu.Lock()
    defer s.mu.Unlock()  // 保证解锁，防止死锁
    // ... 生成 ID
}

// 2. 数据库资源（TestMain）
func TestMain(m *testing.M) {
    db := connectDB()
    defer db.Exec("DROP TABLE ...")  // 测试结束后清理
    code := m.Run()
    os.Exit(code)
}
```

**【Go 知识点】`panic` 和 `recover` — 异常处理（慎用）**

```go
// panic: 程序遇到不可恢复的错误时调用，终止当前 goroutine
// 类似 JS 的 throw，但在 Go 中只用于真正致命的错误

func mustConnect(dsn string) *sql.DB {
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        panic("database connection failed: " + err.Error())
        // 程序直接崩溃！不会继续执行
    }
    return db
}

// recover: 在 defer 函数中捕获 panic，阻止程序崩溃
// 类似 JS 的 catch，但只能在 defer 中使用

func safeHandler() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("Recovered from panic: %v\n", r)
            // 程序不会崩溃，继续运行
        }
    }()

    panic("something went wrong")  // 被 recover 捕获
}
```

```
panic/recover 执行流程：

  正常函数调用栈:
  main() → handler() → service() → panic("boom!")
                                        │
                            开始回退（unwind）调用栈
                                        │
                            执行每一层的 defer
                                        │
                   ┌────────────────────┤
                   │                    │
             defer 中有 recover()    defer 中没有 recover()
                   │                    │
              捕获 panic               继续回退
              程序恢复正常              直到 main() → 程序崩溃

  Gin 的 Recovery 中间件就是在最外层用 recover() 捕获所有 panic，
  防止单个请求的 panic 导致整个服务崩溃。
```

**error vs panic 使用原则**：

| 场景 | 使用 | 原因 |
|------|------|------|
| 文件不存在、网络超时、记录未找到 | `return error` | 可预期的业务错误，调用者可以处理 |
| 数据库连接失败（启动时） | `panic` 或 `log.Fatal` | 服务无法工作，没有继续运行的意义 |
| 数组越界、nil 指针解引用 | Go 运行时自动 panic | 编程错误（bug），需要修复代码 |
| HTTP 请求处理中的意外错误 | Gin `Recovery()` 中间件 recover | 防止单个请求搞崩整个服务 |

### interface（接口）— 鸭子类型

**【Go 知识点】Go 的接口是隐式实现的**

TypeScript 的接口需要 `implements` 关键字，Go 不需要。只要你的类型实现了接口要求的所有方法，它就自动满足该接口。这叫"鸭子类型"——如果它走路像鸭子，叫声像鸭子，那它就是鸭子。

```go
// 定义接口：只需要声明方法签名
type Repository interface {
    Create(shortURL *model.ShortURL) error
    FindByShortCode(code string) (*model.ShortURL, error)
}

// ShortURLRepository 实现了这两个方法
// 注意：没有 implements 关键字！Go 自动识别
type ShortURLRepository struct {
    db *gorm.DB
}

func (r *ShortURLRepository) Create(shortURL *model.ShortURL) error { ... }
func (r *ShortURLRepository) FindByShortCode(code string) (*model.ShortURL, error) { ... }

// ShortURLRepository 自动满足 Repository 接口
// 可以赋值给接口类型变量：
var repo Repository = NewShortURLRepository(db)  // 编译通过 ✅
```

```
Go 隐式接口 vs TypeScript 显式接口:

  TypeScript:
    interface Repository { create(url: ShortURL): Promise<void> }
    class MySQLRepo implements Repository {  // 必须写 implements
        async create(url: ShortURL) { ... }
    }

  Go:
    type Repository interface { Create(*model.ShortURL) error }
    type MySQLRepo struct { db *gorm.DB }
    func (r *MySQLRepo) Create(s *model.ShortURL) error { ... }
    // 不需要写"implements"，编译器自动匹配

  好处：
    1. 解耦——定义接口的包和实现接口的包不需要互相引用
    2. 后期抽象——先写实现，需要时再定义接口
    3. 测试替换——写一个 MockRepo 实现同样的方法，就能替换
```

**项目中的隐式接口体现**：

```go
// GORM 的 TableNamer 接口（gorm 包内定义）
type TableNamer interface {
    TableName() string
}

// 我们的 ShortURL 实现了 TableName() 方法
func (ShortURL) TableName() string { return "short_urls" }
// GORM 自动识别 ShortURL 满足 TableNamer 接口，使用我们返回的表名
```

### goroutine 预览（Phase 2 详解）

**【学习要点】Go 最强大的特性——原生并发支持**

Phase 1 还没用到 goroutine，但这是 Go 和 JS 最大的区别。先建立直觉，Phase 2 会深入。

```go
// 启动一个 goroutine，类似 JS 开启一个异步任务
go func() {
    fmt.Println("I'm running concurrently!")
}()

// 用 channel 在 goroutine 之间传递数据
ch := make(chan string)
go func() {
    ch <- "hello"  // 发送
}()
msg := <-ch        // 接收
```

```
JS 并发模型（单线程 + 事件循环）:
┌──────────────────────────────────────┐
│  Call Stack                          │
│  ┌──────────┐                        │
│  │ handler() │ → 同一时刻只有一个函数 │
│  └──────────┘                        │
│         ↓ 遇到 await                 │
│  ┌──────────────┐                    │
│  │ Event Queue   │ → 排队等待        │
│  │ callback 1    │                   │
│  │ callback 2    │                   │
│  └──────────────┘                    │
└──────────────────────────────────────┘

Go 并发模型（M:N 调度）:
┌──────────────────────────────────────┐
│  OS Thread 1    OS Thread 2          │
│  ┌────────┐     ┌────────┐           │
│  │ goro A │     │ goro C │           │
│  │ goro B │     │ goro D │  → 真正   │
│  └────────┘     └────────┘    并行！ │
│                                      │
│  Go Runtime Scheduler 在 OS 线程上   │
│  调度成千上万个 goroutine             │
└──────────────────────────────────────┘
```

| 对比 | JS async/await | Go goroutine |
|------|---------------|-------------|
| 并发模型 | 单线程，交替执行 | 多线程，真正并行 |
| 启动成本 | Promise 很低 | goroutine ~2KB |
| 数量 | 理论无限（但都在一个线程） | 轻松百万级（跨多核） |
| 通信 | 回调/Promise | channel（CSP 模型） |
| 共享状态 | 无竞态（单线程） | 需要锁（`sync.Mutex`）|
| CPU 密集 | 阻塞事件循环 | 自动利用多核 |

### 指针详解

```go
// Go 默认全是值传递，包括 struct
func modify(s ShortURL) {
    s.ShortCode = "changed"  // 修改的是副本，原始值不变
}

func modifyPtr(s *ShortURL) {
    s.ShortCode = "changed"  // 修改的是原始值（通过指针访问）
}

url := ShortURL{ShortCode: "abc"}
modify(url)           // url.ShortCode 仍然是 "abc"
modifyPtr(&url)       // url.ShortCode 变成 "changed"
```

```
值传递 vs 指针传递:

  值传递（默认）:
  ┌──────────┐  复制  ┌──────────┐
  │ url      │ ────→  │ s (副本)  │
  │ Code:abc │        │ Code:abc │  ← 修改这里不影响原始值
  └──────────┘        └──────────┘

  指针传递:
  ┌──────────┐        ┌──────────┐
  │ url      │ ←────  │ s (*指针) │
  │ Code:abc │        │ 地址:0x1 │  ← 通过地址直接修改原始值
  └──────────┘        └──────────┘

  JS 类比:
    基本类型 (number/string) → 值传递（和 Go 的 int/string 一样）
    对象/数组              → 引用传递（类似 Go 的指针，但是自动的）
    Go 的区别：struct 也是值传递！需要显式 &/*, JS 里对象天然是引用
```

**项目中指针使用的典型场景**：

| 场景 | 代码 | 为什么用指针 |
|------|------|-------------|
| 函数返回大对象 | `func DefaultConfig() *Config` | 避免复制整个 Config 结构体 |
| 方法需要修改接收者 | `func (r *ShortURLRepository) Create(...)` | Repository 需要使用内部的 db 字段 |
| GORM 填充结果 | `db.First(&shortURL)` | GORM 需要修改 shortURL 变量 |
| 可选字段（nullable） | `ExpiresAt *time.Time` | 指针可以为 nil，表示"无值" |

---

## 二、Go Modules 依赖管理

### import 路径为什么这么长

**【前端工程师 FAQ】为什么不是 `import "handler"` 而是 `import "github.com/user/shorturl/internal/handler"`？**

```
前端的 import:
  import { handler } from './handler'           ← 相对路径
  import express from 'express'                  ← npm 包名（短）

Go 的 import:
  import "github.com/user/shorturl/internal/handler"  ← 完整模块路径
  import "github.com/gin-gonic/gin"                    ← 完整仓库路径

为什么这样设计？
  Go 没有 npm 这样的中心化注册表。
  包名 = 代码的托管位置（仓库 URL），全球唯一，不会冲突。
  `go get` 直接从 URL 下载源码，不需要 npm publish。

  好处：不存在"包名抢注"问题（npm 上 is-odd、is-even 那种）
  代价：import 路径确实比较长，但 IDE 会自动补全
```

### go.mod 语法详解

**【学习要点】go.mod 是 Go 项目的"身份证"，类似 package.json**

```
go.mod 文件结构:

  ┌─────────────────────────────────────────────────────┐
  │  module github.com/user/shorturl    ← 模块路径      │
  │                                       (唯一标识)     │
  │  go 1.26.2                           ← Go 版本要求  │
  │                                                      │
  │  require (                           ← 直接依赖      │
  │      github.com/gin-gonic/gin v1.12.0               │
  │      gorm.io/gorm v1.31.1                            │
  │      gorm.io/driver/mysql v1.6.0                     │
  │  )                                                   │
  │                                                      │
  │  require (                           ← 间接依赖      │
  │      github.com/go-sql-driver/mysql v1.8.1 //indirect│
  │      ...                                              │
  │  )                                                   │
  └─────────────────────────────────────────────────────┘
```

| go.mod 指令 | 含义 | package.json 等价 |
|------------|------|-------------------|
| `module` | 模块路径（全局唯一标识） | `"name"` 字段 |
| `go 1.26.2` | 最低 Go 版本要求 | `"engines": {"node": ">=18"}` |
| `require` | 依赖声明 | `"dependencies"` |
| `// indirect` | 间接依赖（被依赖的依赖） | 不直接出现在 package.json |
| `replace` | 替换模块来源（本地开发用） | `"overrides"` / `link:` |
| `exclude` | 排除特定版本 | 无直接等价 |

### go.sum 与版本锁定

```
go.sum 每一行的结构:
  模块路径 版本 哈希算法:校验值

  github.com/gin-gonic/gin v1.12.0 h1:xxxx...=
  github.com/gin-gonic/gin v1.12.0/go.mod h1:yyyy...=
```

| 文件 | 作用 | 前端等价 |
|------|------|---------|
| `go.mod` | 声明依赖和版本范围 | `package.json` |
| `go.sum` | 锁定精确版本 + 校验哈希 | `package-lock.json` / `yarn.lock` |

**【Go 知识点】go.sum 比 package-lock.json 更安全**

go.sum 包含每个依赖的加密哈希（SHA-256），Go 工具链在下载时会自动校验。如果有人篡改了某个版本的代码（供应链攻击），哈希不匹配，构建直接失败。npm 的 lockfile 也有 integrity 哈希，但早期版本不强制校验。

### MVS（最小版本选择）算法

**【架构知识】Go 的版本选择与 npm 完全不同**

```
npm 的版本选择（倾向最新）:
  A 依赖 B@^1.2.0  →  npm 安装 B@1.9.9（满足范围的最新版本）
  可能引入未经测试的新版本行为

Go 的 MVS（倾向最小）:
  A 依赖 B@v1.2.0  →  Go 安装 B@v1.2.0（恰好满足要求的最小版本）
  除非有另一个依赖要求 B@v1.5.0，才升级到 v1.5.0

  依赖图示例:
  ┌─────────┐
  │ shorturl │
  │ 需要 gin │─── gin@v1.12.0 需要 validator@v10.20.0
  │ 需要 gorm│─── gorm@v1.31.1 需要 validator@v10.25.0
  └─────────┘
               MVS 选择 validator@v10.25.0（满足所有需求的最小版本）
```

| 对比 | npm (最大版本) | Go MVS (最小版本) |
|------|--------------|-------------------|
| 策略 | 安装满足约束的最新版本 | 安装满足约束的最小版本 |
| 优点 | 自动获得 bug 修复 | 高度可复现，更可预测 |
| 缺点 | 构建可能不可复现 | 可能错过安全修复 |
| lockfile | 必须用 lockfile 固定版本 | go.sum 天然精确 |

### 常用命令速查

```bash
go mod init github.com/user/shorturl  # 初始化模块（= npm init）
go mod tidy                           # 整理依赖：下载缺少的 + 删除多余的（= npm install + prune）
go get github.com/gin-gonic/gin@v1.12 # 添加/升级依赖（= npm install pkg@version）
go get -u ./...                       # 升级所有直接依赖到最新版本
go mod vendor                         # 将依赖复制到 vendor/ 目录
go mod why github.com/some/pkg        # 解释为什么需要这个依赖
go mod graph                          # 打印完整依赖图
```

### vendor 模式

```
不用 vendor（默认）:
  依赖存储在 $GOPATH/pkg/mod/（全局缓存，多项目共享）
  类比：pnpm 的全局 content-addressable store

使用 vendor:
  go mod vendor → 将依赖复制到项目的 vendor/ 目录
  go build -mod=vendor → 从 vendor/ 构建，不联网
  类比：npm 的 node_modules（但 Go 的 vendor 不是默认行为）

  什么时候用 vendor？
  1. CI/CD 环境需要离线构建
  2. 公司内部审计要求所有代码可见
  3. 不信任外部模块代理的可用性
```

### internal 目录约束

```
项目结构:
  github.com/user/shorturl/
  ├── cmd/api/main.go
  ├── internal/            ← 这个目录有特殊含义！
  │   ├── handler/
  │   ├── service/
  │   └── repository/
  └── pkg/                 ← 如果有，表示"可被外部引用"

  规则：internal/ 下的代码只能被 github.com/user/shorturl/ 内的代码引用
  外部项目 import "github.com/user/shorturl/internal/service" 会编译失败

  这是 Go 语言级别的访问控制，不是 lint 规则，是编译器强制的！
  前端没有等价物——只能靠 ESLint 的 no-restricted-imports 做弱约束
```

---

## 三、分层架构深入

### 项目目录结构

```
cmd/api/main.go          ← 入口：初始化各层，启动 HTTP 服务
internal/
  handler/               ← Controller 层：解析 HTTP 请求，返回响应
  service/               ← Service 层：业务逻辑（生成短码、检查过期）
  repository/            ← Repository 层：数据库 CRUD
  model/                 ← 数据模型（对应数据库表）
  database/              ← 数据库连接管理
  util/                  ← 工具函数（Base62 编解码）
configs/                 ← 配置管理
scripts/                 ← SQL 初始化脚本
```

**【前端工程师 FAQ】前端也分层，为什么后端的分层更严格？**

```
前端分层（松散约定）:
  pages/ → components/ → hooks/ → api/
  实际中经常跳层：组件直接调 api 层，hooks 里也写 UI 逻辑
  后果：项目能跑，但大了以后难以维护
  约束方式：code review + ESLint 规则（可绕过）

后端分层（强制约定）:
  Handler → Service → Repository → Database
  Go 的 internal/ 目录是编译器强制的访问控制
  跳层 = 代码审查不通过 + 架构腐化
  
  为什么后端更严格？
  1. 后端是多人长期维护的，代码生命周期远长于前端页面
  2. 后端的错误代价更高：数据库写错了数据难以回滚，前端刷新就好
  3. 后端需要可测试性：分层才能 mock 每一层进行独立测试
  4. 微服务演进：分层清晰才能把 Service 拆成独立服务
```

### 三层架构调用关系

```
┌────────────────────────────────────────────────────────────────┐
│                        HTTP 请求                               │
└───────────────────────────┬────────────────────────────────────┘
                            │
                   ┌────────▼─────────┐
                   │     Handler      │  ← 解析请求参数、校验、返回响应
                   │  (Controller)    │     不包含业务逻辑
                   │                  │     类比：Next.js API Route
                   └────────┬─────────┘
                            │ 调用
                   ┌────────▼─────────┐
                   │     Service      │  ← 业务逻辑编排
                   │  (Business)      │     生成短码、检查过期、幂等性
                   │                  │     类比：React Custom Hook
                   └────────┬─────────┘
                            │ 调用
                   ┌────────▼─────────┐
                   │   Repository     │  ← 数据库 CRUD 封装
                   │  (Data Access)   │     SQL 查询、ORM 操作
                   │                  │     类比：api/xxx.ts
                   └────────┬─────────┘
                            │
                   ┌────────▼─────────┐
                   │     MySQL        │
                   └──────────────────┘

  规则：每层只依赖下一层，不能跳层！
  ✅ Handler → Service → Repository
  ❌ Handler → Repository（跳过 Service）
  ❌ Repository → Handler（反向依赖）
```

### 前端 MVC/MVVM 类比

| 后端分层 | 前端 MVC | 前端 MVVM (Vue/React) | 职责 |
|---------|---------|---------------------|------|
| Handler | Controller | 页面组件 (Page) | 接收输入，协调展示 |
| Service | — | 自定义 Hook / Composable | 业务逻辑编排 |
| Repository | Model | API 请求层 (api/*.ts) | 数据获取/持久化 |
| Model (struct) | — | TypeScript interface | 数据结构定义 |

```
前端 MVVM 分层（对比后端三层架构）:

  ┌──────────────┐        ┌──────────────┐
  │   View       │        │  Handler     │
  │  (组件模板)   │  ←→    │  (HTTP 接口)  │
  └──────┬───────┘        └──────┬───────┘
         │                       │
  ┌──────▼───────┐        ┌──────▼───────┐
  │  ViewModel   │        │  Service     │
  │ (hooks/store)│  ←→    │  (业务逻辑)   │
  └──────┬───────┘        └──────┬───────┘
         │                       │
  ┌──────▼───────┐        ┌──────▼───────┐
  │   Model      │        │  Repository  │
  │  (api 层)    │  ←→    │  (数据访问)   │
  └──────────────┘        └──────────────┘
    前端 MVVM               后端三层
```

### 依赖注入（DI）

**【架构知识】依赖倒置原则（DIP）— SOLID 中的 D**

核心思想：高层模块不应该依赖低层模块的具体实现，两者都应该依赖抽象。

```go
// ---- 不好的做法（直接依赖具体实现）----
type ShortURLService struct {
    repo *ShortURLRepository  // 直接依赖 MySQL 实现
}
// 问题：想换成 PostgreSQL 就得改 Service 的代码

// ---- 好的做法（依赖抽象接口）----
type Repository interface {
    Create(*model.ShortURL) error
    FindByShortCode(string) (*model.ShortURL, error)
}

type ShortURLService struct {
    repo Repository  // 依赖接口，不关心具体实现
}
// 换数据库只需要提供新的 Repository 实现，Service 代码一行不改
```

**项目中的依赖注入实现**（在 `main.go` 中）：

```go
// Step 1: 创建基础设施
db := database.InitMySQL(cfg.Database)        // MySQL 连接

// Step 2: 创建 Repository（最底层）
repo := repository.NewShortURLRepository(db)  // 注入 db

// Step 3: 创建 Service（中间层）
svc := service.NewShortURLService(repo, ...)  // 注入 repo

// Step 4: 创建 Handler（最上层）
h := handler.NewShortURLHandler(svc)          // 注入 svc

// 依赖链：Handler ← Service ← Repository ← DB
// 每一层只知道下一层的"接口"，不知道具体实现
```

```
依赖注入 vs 直接创建:

  直接创建（紧耦合）:
  ┌──────────┐
  │ Handler  │──new──→ Service ──new──→ Repository ──new──→ DB
  └──────────┘
  每一层自己创建依赖，改一层可能影响所有层

  依赖注入（松耦合）:
  ┌──────────┐
  │  main()  │── 创建所有依赖，逐层注入
  └────┬─────┘
       ├── db = InitMySQL()
       ├── repo = NewRepo(db)          ← 注入 db
       ├── svc = NewService(repo, ...) ← 注入 repo
       └── h = NewHandler(svc)         ← 注入 svc

  前端类比:
    React Context / Vue Provide-Inject
    顶层提供依赖，子组件使用，不关心具体来源
```

### context.Context — Go 的请求上下文传递

**【前端工程师 FAQ】`context.Background()` 是什么？为什么到处都要传 `ctx`？**

```
Go 的 context 解决的问题:
  前端：一个请求的超时/取消由浏览器自动管理（AbortController）
  后端：一个 HTTP 请求可能触发多次数据库查询、Redis 调用、RPC 调用
        如果客户端断开了，这些下游调用应该全部取消 → 节省资源

  context 就是这个"取消信号"的载体，从 Handler 一路传到最底层

  前端类比:
    const controller = new AbortController()
    fetch(url, { signal: controller.signal })  // 传递取消信号
    controller.abort()  // 取消请求

    Go 等价:
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    db.WithContext(ctx).First(&result)  // 超时自动取消查询

  context.Background() = 最顶层的空 context（没有超时、没有取消信号）
  通常在 main() 或测试中使用，实际业务代码应从 gin.Context 获取：
    ctx := c.Request.Context()  // 从 HTTP 请求获取，客户端断开时自动取消
```

项目代码中 `service/short_url.go` 的 `ctx := context.Background()` 是简化写法，生产代码应从 Handler 层传入 `gin.Context` 对应的 context。

### Functional Options 模式

**【Go 知识点】项目中 `service.WithCollector(collector)` 用到了这个模式**

```go
// 定义 Option 类型：一个修改 Service 的函数
type Option func(*ShortURLService)

// 每个可选依赖对应一个 WithXxx 函数
func WithCollector(c *analytics.Collector) Option {
    return func(s *ShortURLService) { s.collector = c }
}

// 使用：可变参数，传 0 到多个 Option
svc := NewShortURLService(repo, cache, sf, WithCollector(collector))
```

```
为什么不直接加参数？

  直接加参数（每次新增依赖都要改签名）:
    Phase 1: NewShortURLService(repo)
    Phase 2: NewShortURLService(repo, cache, sf)          ← 旧调用全部编译失败
    Phase 3: NewShortURLService(repo, cache, sf, collector) ← 又改了

  Functional Options（新增依赖不影响旧代码）:
    Phase 1: NewShortURLService(repo)
    Phase 2: NewShortURLService(repo, cache, sf)
    Phase 3: NewShortURLService(repo, cache, sf, WithCollector(c))  ← 旧调用不受影响

  前端类比:
    // 类似把第 4 个参数改成 options 对象
    function createService(repo, cache, sf, options?: { collector?: Collector })
    // Go 没有可选参数和默认值，用 Functional Options 模拟
```

### Clean Architecture 对比

```
Clean Architecture（Bob 大叔）:

  ┌─────────────────────────────────┐
  │         Frameworks & Drivers    │  ← Gin, GORM, MySQL
  │    ┌─────────────────────────┐  │
  │    │   Interface Adapters    │  │  ← Handler, Repository 实现
  │    │  ┌───────────────────┐  │  │
  │    │  │   Use Cases       │  │  │  ← Service（业务逻辑）
  │    │  │  ┌─────────────┐  │  │  │
  │    │  │  │  Entities   │  │  │  │  ← Model（核心数据结构）
  │    │  │  └─────────────┘  │  │  │
  │    │  └───────────────────┘  │  │
  │    └─────────────────────────┘  │
  └─────────────────────────────────┘
  依赖方向：从外向内。内层不知道外层的存在。

  本项目的对应关系:
    Entities       → model/short_url.go
    Use Cases      → service/short_url.go
    Adapters       → handler/ + repository/
    Frameworks     → Gin + GORM + MySQL
```

---

## 四、数据库设计深入

### 表设计决策一览

| 决策点 | 选择 | 原因 |
|-------|------|------|
| 主键类型 | BIGINT（Phase 1 用 AUTO_INCREMENT，Phase 2 改为 Snowflake 应用层生成） | 顺序写入性能好，Base62 编码依赖数字 ID |
| 为什么不用 UUID | — | UUID 36 字节 vs BIGINT 8 字节，索引占用大 4 倍；随机写入导致页分裂 |
| short_code 索引 | UNIQUE INDEX | 查询频率最高，必须唯一 |
| original_url 索引 | 前缀索引(100) | URL 太长(2048)，完整索引太大；前缀索引够用 |
| 存储引擎 | InnoDB | 支持事务、行锁、MVCC；MyISAM 不支持事务 |
| 字符集 | utf8mb4 | 4 字节 Unicode，支持 emoji（utf8 只有 3 字节） |
| 排序规则 | utf8mb4_unicode_ci | ci = case insensitive，大小写不敏感比较 |

### B+ 树原理图

**【架构知识】理解 B+ 树是理解数据库性能的关键**

MySQL InnoDB 的索引底层都是 B+ 树。B+ 树是一种平衡多路搜索树，专为磁盘 IO 优化。

```
B+ 树结构（3 层，以 short_urls 的 id 主键为例）:

                        ┌─────────────────┐
                        │  [30]  [60]  [90]│  ← 根节点（内节点）
                        └──┬──────┬──────┬─┘    只存 key，不存数据
                           │      │      │
            ┌──────────────┤      │      ├──────────────┐
            │                     │                     │
    ┌───────▼───────┐   ┌────────▼────────┐   ┌────────▼────────┐
    │ [10] [20] [30]│   │ [40] [50] [60]  │   │ [70] [80] [90]  │
    └─┬────┬────┬───┘   └──┬────┬────┬────┘   └──┬────┬────┬────┘
      │    │    │           │    │    │            │    │    │
      ▼    ▼    ▼           ▼    ▼    ▼            ▼    ▼    ▼
    ┌───┐┌───┐┌───┐     ┌───┐┌───┐┌───┐       ┌───┐┌───┐┌───┐
    │1-9││10 ││20 │ ... │31 ││40 ││50 │  ...  │61 ││70 ││80 │ ← 叶子节点
    │...││...││...│     │...││...││...│       │...││...││...│   存完整行数据
    └─↔─┘└─↔─┘└─↔─┘     └─↔─┘└─↔─┘└─↔─┘       └─↔─┘└─↔─┘└─↔─┘
      ↑ 叶子节点之间用双向链表连接 → 支持范围查询和排序

B+ 树 vs B 树（面向磁盘优化）:
  1. 数据只存叶子节点 → 内节点能放更多 key → 树更矮 → 更少磁盘 IO
  2. 叶子节点链表连接 → 范围查询只需遍历链表，不用回溯到上层
  3. 查询性能稳定：任何记录都需要从根到叶子，路径等长 → O(log n)

类比前端:
  B+ 树就像一本多级目录的书:
    目录第一级：章（1-3章、4-6章、7-9章）
    目录第二级：节（1.1, 1.2, 1.3...）
    正文页（叶子）：实际内容，且页码连续排列
    找某一页：先看目录定位到哪一章 → 哪一节 → 翻到具体页
```

### 自增主键 vs UUID 的 B+ 树表现

```
自增主键写入模式:
  新记录总是插入最右侧叶子节点
  ┌───┐┌───┐┌───┐┌───┐┌───┐
  │ 1 ││ 2 ││ 3 ││ 4 ││ 5 │ → 新记录 6 插入这里
  └───┘└───┘└───┘└───┘└───┘   ↑
                              顺序 IO，不需要页分裂
                              写入性能：★★★★★

UUID 主键写入模式:
  新记录可能插入任意位置
  ┌───┐┌───┐┌───┐┌───┐┌───┐
  │ 2 ││ 5 ││ 7 ││ 8 ││ 9 │ ← UUID "3" 要插到 2 和 5 之间
  └───┘└───┘└───┘└───┘└───┘
         ↑ 页已满 → 触发页分裂（把一个页拆成两个）
                     随机 IO，性能大幅下降
                     写入性能：★★☆☆☆

  页分裂过程:
  ┌─────────────┐         ┌────────┐  ┌────────┐
  │ 2  5  7  8  │  →→→→   │ 2  3  5│  │ 7  8   │
  │   (页满了)   │  分裂   │  (新页) │  │(原来的) │
  └─────────────┘         └────────┘  └────────┘
  代价：额外的磁盘 IO + 空间浪费（每个页只用了一半）
```

### InnoDB 存储结构

**【架构知识】理解 InnoDB 的存储层级**

```
InnoDB 存储层级:
  ┌──────────────────────────────────────────────┐
  │                 表空间 (Tablespace)            │
  │  ┌──────────────────────────────────────────┐ │
  │  │            段 (Segment)                   │ │
  │  │  ┌──────────────────────────────────────┐ │ │
  │  │  │          区 (Extent) = 1MB           │ │ │
  │  │  │  ┌────┐ ┌────┐ ┌────┐     ┌────┐   │ │ │
  │  │  │  │Page│ │Page│ │Page│ ... │Page│   │ │ │
  │  │  │  │16KB│ │16KB│ │16KB│     │16KB│   │ │ │
  │  │  │  └────┘ └────┘ └────┘     └────┘   │ │ │
  │  │  │        64 个页组成一个区             │ │ │
  │  │  └──────────────────────────────────────┘ │ │
  │  └──────────────────────────────────────────┘ │
  └──────────────────────────────────────────────┘

  页（Page）是 InnoDB 的最小 IO 单位:
    大小：16KB（固定，可配置）
    类比：硬盘的"扇区"，每次至少读写一个页
    一个页能存多少行？
      short_urls 一行约 2200 字节（2048 URL + 元数据）
      一个 16KB 页 ≈ 7 行
      100 万行需要 ≈ 14 万页 ≈ 2.2GB

  聚簇索引（Clustered Index）:
    InnoDB 的主键索引就是聚簇索引
    数据行直接存储在 B+ 树叶子节点中（不是分开存储）
    所以"主键查询"只需一次 B+ 树查找
    非主键索引（二级索引）的叶子存的是主键值，需要"回表"再查一次
```

### 索引详解

```sql
-- short_urls 表的三个索引:

PRIMARY KEY (`id`)                    -- 聚簇索引：数据按 id 排序存储
UNIQUE KEY `uk_short_code` (`short_code`)  -- 二级唯一索引
KEY `idx_original_url` (`original_url`(100))  -- 前缀索引
```

```
查询 SELECT * FROM short_urls WHERE short_code = 'aB3x9K' 的执行过程:

  Step 1: 查二级索引 uk_short_code
  ┌──────────────────────┐
  │  B+ 树 (short_code)  │
  │  'aB3x9K' → id=1234 │  ← 找到对应的主键值
  └──────────┬───────────┘
             │
  Step 2: 回表（用主键查聚簇索引）
  ┌──────────▼───────────┐
  │  B+ 树 (id = 主键)    │
  │  id=1234 → 完整行数据 │  ← 取出完整记录
  └──────────────────────┘

  这就是"回表查询"——两次 B+ 树查找

  如果用 SELECT original_url FROM short_urls WHERE short_code = 'aB3x9K'
  并且有覆盖索引 (short_code, original_url)，就不需要回表 → 更快
```

**前缀索引的权衡**：

```
完整索引 vs 前缀索引:

  完整索引 idx_original_url(original_url):
    索引大小：每条记录最多 2048 字节 → 100 万条 ≈ 2GB 索引
    优点：精确匹配、支持 ORDER BY
    缺点：太大，内存放不下，影响查询性能

  前缀索引 idx_original_url(original_url(100)):
    索引大小：每条记录只有 100 字节 → 100 万条 ≈ 100MB
    优点：索引小 20 倍，内存能放下
    缺点：前 100 字符相同的 URL 无法区分，需要回表验证

  前端类比：
    完整索引 = 全文搜索（精确但耗资源）
    前缀索引 = autocomplete（只看前几个字符，快速缩小范围）
```

### MVCC 简介

**【架构知识】MVCC（多版本并发控制）让读写不互相阻塞**

```
MVCC 核心思想:
  每行数据维护多个版本，读操作看到的是某个"快照"，不需要等写操作完成

  事务 A（写）                     事务 B（读）
  ┌──────────────────┐           ┌──────────────────┐
  │ BEGIN             │           │ BEGIN             │
  │                   │           │                   │
  │ UPDATE url SET    │           │ SELECT * FROM url │
  │ code = 'new'      │           │ WHERE id = 1      │
  │                   │           │ → 看到 code='old' │ ← 看到的是修改前的版本！
  │ COMMIT            │           │                   │
  │                   │           │ SELECT * FROM url │
  │                   │           │ WHERE id = 1      │
  │                   │           │ → 还是 code='old' │ ← 可重复读隔离级别
  │                   │           │ COMMIT            │
  └──────────────────┘           └──────────────────┘

  隐藏列（InnoDB 为每行自动添加）:
  ┌──────┬───────────┬──────────────┬──────────────┐
  │  id  │ short_code│ trx_id       │ roll_pointer │
  │      │           │ 最后修改事务ID│ 指向旧版本    │
  └──────┴───────────┴──────────────┴──────┬───────┘
                                           │
                                    ┌──────▼───────┐
                                    │  Undo Log    │
                                    │  旧版本数据   │ ← 读事务从这里读取
                                    └──────────────┘

  类比前端:
    MVCC 像 React 的 concurrent mode:
    - React 渲染新 UI 时，旧 UI 还在展示（不阻塞用户交互）
    - 新 UI 准备好了才切换
    - MVCC 也是：写操作创建新版本，读操作看旧版本，互不干扰
```

---

## 五、GORM ORM 详解

### 什么是 ORM

**【学习要点】ORM 把数据库表映射为代码中的对象（struct/class）**

**【前端工程师 FAQ】前端直接 `fetch('/api/xxx')` 就行了，为什么后端需要 ORM？**

```
前端工程师的数据获取方式:
  const data = await fetch('/api/users/1').then(r => r.json())
  // API 返回 JSON，直接用。数据库的事情是后端处理的。

后端工程师面对的是数据库:
  数据库不返回 JSON！它返回的是"行和列"的二维表格。
  你需要手动把每一列的值取出来，放到 struct/对象的对应字段上。

  前端类比：想象每次 fetch 返回的不是 JSON，而是 CSV，
  你需要手动 split 每一行、每一列，再赋值给对象属性。
  ORM 就是帮你自动做这件事的工具。
```

```
不用 ORM（直接写 SQL）:
  rows, _ := db.Query("SELECT id, short_code, original_url FROM short_urls WHERE id = ?", 1)
  for rows.Next() {
      var id uint64; var code, url string
      rows.Scan(&id, &code, &url)  // 手动绑定每个字段
  }

用 GORM:
  var shortURL model.ShortURL
  db.First(&shortURL, 1)  // 一行搞定，自动映射字段

前端类比:
  不用 ORM = 用 fetch 手动解析 JSON
  用 ORM = 用 Prisma/TypeORM 自动映射
```

| GORM | Prisma (TypeScript) | TypeORM (TypeScript) |
|------|--------------------|--------------------|
| `gorm:"primaryKey"` | `@id` | `@PrimaryGeneratedColumn()` |
| `gorm:"uniqueIndex"` | `@unique` | `@Column({ unique: true })` |
| `gorm:"size:2048"` | `@db.VarChar(2048)` | `@Column("varchar", { length: 2048 })` |
| `gorm:"autoCreateTime"` | `@default(now())` | `@CreateDateColumn()` |
| `db.AutoMigrate()` | `prisma migrate dev` | `synchronize: true` |
| Struct Tag `gorm:"..."` | Schema DSL 文件 | 装饰器 (Decorator) |

### Model 定义详解

```go
// 对应 scripts/init.sql 中的 short_urls 表
type ShortURL struct {
    // 主键：Phase 1 用自增，Phase 2 改为 Snowflake
    ID uint64 `gorm:"primaryKey" json:"id"`

    // 短码：唯一索引 + 限制长度
    // gorm tag 控制数据库映射，json tag 控制 API 响应格式
    ShortCode string `gorm:"uniqueIndex;size:16;not null" json:"short_code"`

    // 原始 URL
    OriginalURL string `gorm:"size:2048;not null" json:"original_url"`

    // 时间戳：GORM 自动管理
    CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
    UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

    // 过期时间：*time.Time 指针，可以为 nil（表示永不过期）
    ExpiresAt *time.Time `gorm:"default:null" json:"expires_at,omitempty"`
}
```

**【Go 知识点】Struct Tag 的三层含义**

```
`gorm:"primaryKey;autoIncrement" json:"id" binding:"required"`
  │                                │            │
  ├── gorm tag: 数据库映射         │            │
  │   primaryKey → PRIMARY KEY     │            │
  │   uniqueIndex → UNIQUE INDEX   │            │
  │   size:2048 → VARCHAR(2048)    │            │
  │   autoCreateTime → 自动填充    │            │
  │                                │            │
  ├── json tag: JSON 序列化        │            │
  │   "id" → 字段名变为小写        │            │
  │   omitempty → 零值时省略该字段  │            │
  │                                │            │
  └── binding tag: Gin 请求校验    │            │
      required → 必填              │            │

TypeScript 等价:
  Prisma:   @id @default(autoincrement()) @map("id")
  TypeORM:  @PrimaryGeneratedColumn() id: number
```

### AutoMigrate 自动迁移

```go
// main.go 中的自动迁移
db.AutoMigrate(&model.ShortURL{})
```

```
AutoMigrate 做了什么:
  1. 检查 short_urls 表是否存在
  2. 不存在 → CREATE TABLE（根据 struct 定义）
  3. 已存在 → 对比 struct 和表结构
     - struct 新增了字段 → ALTER TABLE ADD COLUMN
     - 字段类型变了 → ALTER TABLE MODIFY COLUMN
     - struct 删除了字段 → 不处理（安全考虑，不自动删列）

  ┌─────────────┐      比较      ┌─────────────┐
  │ ShortURL    │  ←─────────→  │ short_urls  │
  │ struct 定义  │               │ 数据库表结构  │
  └─────────────┘               └─────────────┘
        │                              │
        │  struct 新增 ExpiresAt 字段   │
        │                              │
        ▼                              ▼
  ALTER TABLE short_urls ADD COLUMN expires_at TIMESTAMP NULL

  前端类比:
    Prisma: prisma migrate dev（生成 migration 文件并执行）
    TypeORM: synchronize: true（类似，但也不推荐在生产用）
    GORM AutoMigrate 和 TypeORM synchronize 类似，都只适合开发环境
    生产环境应该用显式的 migration 脚本（scripts/init.sql）
```

### CRUD 操作详解

```go
// ===== Create（INSERT）=====
shortURL := &model.ShortURL{
    ShortCode:   "aB3x9K",
    OriginalURL: "https://example.com",
}
err := db.Create(shortURL).Error
// SQL: INSERT INTO short_urls (short_code, original_url, created_at, updated_at) VALUES (?, ?, ?, ?)
// 插入后 shortURL.ID 被自动回填

// ===== Read（SELECT）=====
// 单条查询
var result model.ShortURL
db.First(&result, 1)
// SQL: SELECT * FROM short_urls WHERE id = 1 LIMIT 1

// 条件查询
db.Where("short_code = ?", "aB3x9K").First(&result)
// SQL: SELECT * FROM short_urls WHERE short_code = 'aB3x9K' LIMIT 1

// 多条查询
var results []model.ShortURL
db.Where("created_at > ?", time.Now().Add(-24*time.Hour)).Find(&results)
// SQL: SELECT * FROM short_urls WHERE created_at > '2024-01-01 00:00:00'

// ===== Update（UPDATE）=====
db.Model(&shortURL).Update("short_code", "newCode")
// SQL: UPDATE short_urls SET short_code = 'newCode', updated_at = NOW() WHERE id = ?

// 多字段更新
db.Model(&shortURL).Updates(map[string]interface{}{
    "short_code":   "newCode",
    "original_url": "https://new.example.com",
})

// ===== Delete（DELETE）=====
db.Delete(&shortURL)
// SQL: DELETE FROM short_urls WHERE id = ?
```

### 链式调用

**【学习要点】GORM 的链式调用和前端的 Prisma / Knex 非常相似**

```go
// GORM 链式调用
db.Where("created_at > ?", startDate).
   Where("original_url LIKE ?", "%example%").
   Order("created_at DESC").
   Limit(10).
   Offset(20).
   Find(&results)

// SQL:
// SELECT * FROM short_urls
// WHERE created_at > '2024-01-01' AND original_url LIKE '%example%'
// ORDER BY created_at DESC
// LIMIT 10 OFFSET 20
```

```
链式调用对比:

  GORM (Go):
    db.Where("status = ?", 1).Order("id DESC").Limit(10).Find(&results)

  Prisma (TypeScript):
    prisma.shortUrl.findMany({
      where: { status: 1 },
      orderBy: { id: 'desc' },
      take: 10
    })

  Knex.js (TypeScript):
    knex('short_urls').where('status', 1).orderBy('id', 'desc').limit(10)

  三者思想一致：构建查询 → 惰性执行 → 返回结果
```

### 错误处理

```go
// GORM 的错误处理有三种情况
result := db.Where("short_code = ?", code).First(&shortURL)

// 1. result.Error == nil → 找到记录
// 2. errors.Is(result.Error, gorm.ErrRecordNotFound) → 没找到（正常业务场景）
// 3. 其他错误 → 数据库连接问题、SQL 错误等（需要报警）

// 项目中的惯用写法：
shortURL, err := repo.FindByShortCode(code)
if err != nil {
    if errors.Is(err, gorm.ErrRecordNotFound) {
        // 正常情况：短码不存在 → 返回 404
        return "", errors.New("short URL not found")
    }
    // 异常情况：数据库出问题 → 返回 500
    return "", err
}
```

```
错误处理决策树:

  repo.FindByShortCode(code) 返回 err
       │
       ├── err == nil
       │   └── 成功，使用结果
       │
       ├── errors.Is(err, gorm.ErrRecordNotFound)
       │   └── 记录不存在（HTTP 404）
       │       前端类比：API 返回 null / undefined
       │
       └── 其他 err
           └── 数据库错误（HTTP 500）
               前端类比：fetch 抛出网络错误
```

---

## 六、Gin 框架详解

### Gin 是什么

**【学习要点】Gin 是 Go 生态最流行的 HTTP 框架，类比 Node.js 的 Express/Koa**

```
Gin 在 Go Web 框架中的位置:

  ┌─────────────────────────────────────────────┐
  │  net/http（标准库）                          │ ← 太底层，手动解析路由
  │  ┌─────────────────────────────────────────┐ │
  │  │ Gin / Echo / Fiber / Chi（框架）         │ │ ← 路由、中间件、参数绑定
  │  │ ┌─────────────────────────────────────┐ │ │
  │  │ │ Beego / Iris（全栈框架）             │ │ │ ← ORM、模板、CLI 集成
  │  │ └─────────────────────────────────────┘ │ │
  │  └─────────────────────────────────────────┘ │
  └─────────────────────────────────────────────┘

  类比 Node.js:
    net/http ≈ Node.js 的 http 模块
    Gin      ≈ Express
    Beego    ≈ NestJS
```

| Gin (Go) | Express (Node.js) | Koa (Node.js) |
|----------|-------------------|---------------|
| `gin.Default()` | `express()` | `new Koa()` |
| `r.GET("/path", handler)` | `app.get("/path", handler)` | `router.get("/path", handler)` |
| `r.Use(middleware)` | `app.use(middleware)` | `app.use(middleware)` |
| `c.JSON(200, data)` | `res.json(data)` | `ctx.body = data` |
| `c.Param("id")` | `req.params.id` | `ctx.params.id` |
| `c.Query("page")` | `req.query.page` | `ctx.query.page` |
| `c.ShouldBindJSON(&req)` | `req.body` (需 body-parser) | `ctx.request.body` |
| `c.Next()` | `next()` | `await next()` |
| `c.Abort()` | 不调用 `next()` | 不调用 `await next()` |

### 路由匹配：Radix Tree

**【架构知识】Gin 使用 Radix Tree（压缩前缀树）做路由匹配，性能远超线性遍历**

```
假设注册了这些路由:
  GET /api/v1/shorten
  GET /api/v1/stats/:code
  GET /health
  GET /:code

Radix Tree 结构:
                    ┌───┐
                    │ / │ ← 根节点
                    └─┬─┘
          ┌───────────┼───────────┐
          │           │           │
     ┌────▼────┐ ┌────▼────┐ ┌───▼────┐
     │  api/   │ │ health  │ │ :code  │
     └────┬────┘ └─────────┘ └────────┘
          │                   参数路由
     ┌────▼────┐              (优先级最低)
     │  v1/   │
     └────┬────┘
    ┌─────┼──────┐
    │            │
┌───▼────┐ ┌────▼─────┐
│shorten │ │stats/    │
└────────┘ └────┬─────┘
               │
          ┌────▼────┐
          │ :code   │
          └─────────┘

路由匹配过程 (GET /api/v1/shorten):
  / → api/ → v1/ → shorten ✅  （3 次字符串比较）

Express 的路由匹配:
  线性遍历所有注册的路由，逐一正则匹配
  路由越多越慢 → O(n)

Gin 的 Radix Tree:
  按公共前缀分层查找 → O(路径长度)
  1000 个路由和 10 个路由的查找速度几乎一样
```

**路由优先级规则**：

```
精确路由优先于参数路由:

  r.GET("/health", ...)     ← 精确路由
  r.GET("/:code", ...)      ← 参数路由

  请求 GET /health → 匹配 /health（精确优先）
  请求 GET /aB3x9K → 匹配 /:code（参数路由兜底）

  这就是为什么 main.go 中 /:code 放在最后定义的原因
  （虽然 Gin 按优先级匹配，但把通配路由放最后是好习惯）
```

### gin.Context 生命周期

**【Go 知识点】`gin.Context` 是 Gin 的核心类型，贯穿请求的完整生命周期**

```
gin.Context 生命周期:

  HTTP 请求到达
       │
  ┌────▼─────────────────────────────────────────────────┐
  │  gin.Context 创建（从 sync.Pool 复用，减少 GC 压力）  │
  │                                                       │
  │  包含:                                                │
  │    Request   *http.Request      原始请求               │
  │    Writer    ResponseWriter     响应写入器              │
  │    Params    路径参数 (/:code)                         │
  │    handlers  []HandlerFunc      中间件 + 处理器链       │
  │    index     int                当前执行到第几个 handler│
  │    Keys      map[string]any     请求级别的键值存储      │
  │    Errors    errorMsgs          错误收集               │
  └────┬─────────────────────────────────────────────────┘
       │
       ▼  中间件链执行
  Logger → RateLimiter → Recovery → Handler
       │                                │
       │        c.Next() 驱动链式执行     │
       │        c.Abort() 中断链          │
       │                                │
       ▼                                ▼
  ┌──────────────────────────────────────────────────────┐
  │  gin.Context 回收到 sync.Pool（清零后复用给下个请求） │
  └──────────────────────────────────────────────────────┘

  类比前端:
    gin.Context ≈ Express 的 (req, res) + Koa 的 ctx
    但 Go 的一个 context 就把请求、响应、中间件状态全包了
```

### 中间件链原理图

**【架构知识】Gin 的中间件是洋葱模型，和 Koa 完全一样**

```
请求执行流程（洋葱模型）:

  Request ─────────────────────────────────────→
           │                                   │
    ┌──────▼──────┐                            │
    │   Logger    │                            │
    │  (进入)     │                            │
    │   c.Next()──┼──→ ┌──────────────┐        │
    │             │    │ RateLimiter  │        │
    │             │    │  (进入)      │        │
    │             │    │  c.Next() ───┼──→ ┌────────────┐
    │             │    │             │    │  Recovery  │
    │             │    │             │    │  c.Next()──┼──→ Handler
    │             │    │             │    │            │    │
    │             │    │             │    │  (返回) ◄──┼────┘
    │             │    │  (返回) ◄───┼────┘            │
    │  (返回) ◄───┼────┘             │                 │
    └─────────────┘                  │                 │
           │                                           │
  Response ◄───────────────────────────────────────────┘

gin.Default() 默认包含两个中间件:
  1. Logger — 打印请求日志（方法、路径、状态码、耗时）
  2. Recovery — 捕获 panic，防止服务崩溃

项目额外添加:
  3. RateLimiter — 令牌桶限流（Phase 2）
  4. MetricsMiddleware — Prometheus 指标收集（Phase 5）
```

```go
// 中间件的本质：一个接收 *gin.Context 的函数
// 外层函数接收配置，返回中间件函数（闭包/高阶函数）

// Go 写法:
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()  // 执行后续中间件和 Handler
        latency := time.Since(start)
        log.Printf("%s %s %d %v", c.Request.Method, c.Request.URL, c.Writer.Status(), latency)
    }
}

// Express 等价写法:
// const logger = () => (req, res, next) => {
//     const start = Date.now()
//     next()  // 执行后续中间件
//     console.log(`${req.method} ${req.url} ${res.statusCode} ${Date.now() - start}ms`)
// }
```

### 请求处理完整流程

以 `POST /api/v1/shorten` 为例：

```
请求: POST /api/v1/shorten
Body: {"url": "https://example.com/very/long/url"}

  ┌─────────────────────────────────────────────────────────┐
  │ 1. Gin 路由匹配                                         │
  │    Radix Tree: / → api/ → v1/ → shorten → 找到 Handler  │
  └───────────────────────────┬─────────────────────────────┘
                              │
  ┌───────────────────────────▼─────────────────────────────┐
  │ 2. 中间件链执行                                          │
  │    Logger → RateLimiter(allow?) → Recovery → h.Shorten   │
  └───────────────────────────┬─────────────────────────────┘
                              │
  ┌───────────────────────────▼─────────────────────────────┐
  │ 3. Handler (handler/short_url.go)                       │
  │    a. c.ShouldBindJSON(&req)  解析 JSON body             │
  │    b. 校验 URL 格式（http:// 或 https://）                │
  │    c. h.service.Shorten(req.URL)  调用 Service           │
  │    d. c.JSON(201, response)  返回 JSON 响应               │
  └───────────────────────────┬─────────────────────────────┘
                              │
  ┌───────────────────────────▼─────────────────────────────┐
  │ 4. Service (service/short_url.go)                       │
  │    a. repo.FindByOriginalURL()  幂等性检查               │
  │    b. Snowflake生成ID → Base62(ID) 生成短码（Phase 2 改进）│
  │    c. repo.Create()  一次 INSERT 写入数据库               │
  │    d. cache.Set()  写入 Redis 缓存（Phase 2 新增）        │
  └───────────────────────────┬─────────────────────────────┘
                              │
  响应: 201 Created
  {"short_url": "http://localhost:8080/aB3x9K",
   "short_code": "aB3x9K",
   "original_url": "https://example.com/very/long/url"}
```

---

## 七、HTTP 协议基础

### 请求/响应结构

**【学习要点】作为前端工程师你每天都在用 HTTP，但可能没仔细看过原始结构**

```
HTTP 请求结构（POST /api/v1/shorten）:

  ┌─────────────────────────────────────────────────────┐
  │  POST /api/v1/shorten HTTP/1.1          ← 请求行    │
  │  Host: localhost:8080                    ← 请求头    │
  │  Content-Type: application/json                      │
  │  Content-Length: 47                                   │
  │  User-Agent: curl/8.0                                │
  │                                          ← 空行      │
  │  {"url": "https://example.com/long"}     ← 请求体    │
  └─────────────────────────────────────────────────────┘

HTTP 响应结构（201 Created）:

  ┌─────────────────────────────────────────────────────┐
  │  HTTP/1.1 201 Created                    ← 状态行    │
  │  Content-Type: application/json                      │
  │  Content-Length: 120                                  │
  │  Date: Thu, 01 Jan 2025 00:00:00 GMT                 │
  │                                          ← 空行      │
  │  {"short_url": "...", "short_code": "...",           │
  │   "original_url": "..."}                 ← 响应体    │
  └─────────────────────────────────────────────────────┘
```

### HTTP 状态码全表

```
状态码分类:

  1xx 信息性 (很少直接用)
  ├── 100 Continue          继续发送请求体
  └── 101 Switching Proto.  WebSocket 升级

  2xx 成功 ✅
  ├── 200 OK                通用成功（GET 查询成功）
  ├── 201 Created           资源已创建（POST 创建成功）    ← 本项目 Shorten 接口
  ├── 204 No Content        成功但无响应体（DELETE 成功）
  └── 206 Partial Content   部分内容（Range 请求，断点续传）

  3xx 重定向 ↪
  ├── 301 Moved Permanently 永久重定向（浏览器缓存）
  ├── 302 Found             临时重定向（每次都经过服务器）  ← 本项目跳转接口
  ├── 304 Not Modified      资源未修改（浏览器用缓存）
  └── 307 Temporary Redirect 临时重定向（保持方法不变）

  4xx 客户端错误 ❌
  ├── 400 Bad Request       请求格式错误                   ← 本项目参数校验失败
  ├── 401 Unauthorized      未认证（需要登录）
  ├── 403 Forbidden         无权限（已认证但权限不足）
  ├── 404 Not Found         资源不存在                     ← 本项目短码不存在
  ├── 405 Method Not Allowed 方法不允许（GET 请求 POST 接口）
  ├── 409 Conflict          资源冲突（重复创建）
  ├── 429 Too Many Requests 限流                          ← Phase 2 限流响应
  └── 422 Unprocessable     语义错误（JSON 合法但业务不合法）

  5xx 服务器错误 💥
  ├── 500 Internal Server Error 通用服务器错误             ← 本项目内部异常
  ├── 502 Bad Gateway       上游服务不可达
  ├── 503 Service Unavailable 服务不可用（维护中）
  └── 504 Gateway Timeout   上游服务超时
```

**本项目使用的状态码**：

| 状态码 | 场景 | 代码 |
|--------|------|------|
| 200 OK | 健康检查 | `c.JSON(http.StatusOK, ...)` |
| 201 Created | 创建短链接成功 | `c.JSON(http.StatusCreated, ...)` |
| 302 Found | 短链接跳转 | `c.Redirect(http.StatusFound, url)` |
| 400 Bad Request | 参数缺失或格式错误 | `c.JSON(http.StatusBadRequest, ...)` |
| 404 Not Found | 短码不存在或已过期 | `c.JSON(http.StatusNotFound, ...)` |
| 500 Internal Server Error | 数据库操作失败 | `c.JSON(http.StatusInternalServerError, ...)` |

### Content-Type 详解

```
常见 Content-Type:

  请求（客户端 → 服务器）:
  ┌──────────────────────────┬──────────────────────────────────┐
  │ application/json         │ JSON 格式（本项目使用）           │
  │ application/x-www-form-  │ 表单数据（key=value&key2=value2）│
  │   urlencoded             │                                  │
  │ multipart/form-data      │ 文件上传                         │
  │ text/plain               │ 纯文本                           │
  └──────────────────────────┴──────────────────────────────────┘

  响应（服务器 → 客户端）:
  ┌──────────────────────────┬──────────────────────────────────┐
  │ application/json         │ JSON 数据（API 响应）             │
  │ text/html                │ HTML 页面                         │
  │ text/css                 │ CSS 样式表                        │
  │ application/javascript   │ JS 脚本                           │
  │ image/png, image/webp    │ 图片                              │
  └──────────────────────────┴──────────────────────────────────┘

Gin 中的 Content-Type 处理:
  c.ShouldBindJSON(&req)   ← 要求 Content-Type: application/json
  c.JSON(200, data)        ← 自动设置 Content-Type: application/json
  c.Redirect(302, url)     ← 自动设置 Location 头
```

### RESTful API 设计原则

**【架构知识】REST 不是技术标准，是一种设计风格**

```
RESTful 核心原则:

  1. 资源（Resource）: URL 表示资源，用名词不用动词
     ✅ POST /api/v1/short-urls        （创建短链接资源）
     ❌ POST /api/v1/createShortUrl    （动词不 RESTful）
     本项目: POST /api/v1/shorten      （简化，也可接受）

  2. HTTP 方法表示操作:
     GET    = 读取    SELECT
     POST   = 创建    INSERT
     PUT    = 全量更新 UPDATE（替换整个资源）
     PATCH  = 部分更新 UPDATE（只修改部分字段）
     DELETE = 删除    DELETE

  3. 状态码表示结果:
     2xx = 成功    4xx = 客户端错误    5xx = 服务器错误

  4. URL 层级表示关系:
     /api/v1/users/:id/orders    （用户的订单列表）
     本项目: /api/v1/stats/:code  （某个短码的统计数据）
```

**本项目的 API 设计**：

| 方法 | 路径 | 功能 | RESTful 评价 |
|------|------|------|-------------|
| POST | `/api/v1/shorten` | 创建短链接 | `/api/v1/short-urls` 更规范 |
| GET | `/:code` | 短链接跳转 | 这不是 API，是面向用户的功能页面 |
| GET | `/api/v1/stats/:code` | 查看统计 | 规范的资源嵌套 |
| GET | `/health` | 健康检查 | 运维用，不属于业务 API |

### 301 vs 302 重定向

```
301 永久重定向:
  Client ──GET /abc──→ Server
  Client ◄──301, Location: https://example.com──
  浏览器记住：/abc 永远指向 https://example.com
  下次访问 /abc → 浏览器直接跳转，不经过服务器

  ┌─────────┐  第一次  ┌──────────┐  301  ┌──────────────────┐
  │ Browser │ ───────→ │ Server   │ ────→ │ example.com      │
  └─────────┘          └──────────┘       └──────────────────┘
  ┌─────────┐  第二次                     ┌──────────────────┐
  │ Browser │ ────────────────────────→   │ example.com      │
  └─────────┘   直接跳转，不经过服务器     └──────────────────┘

302 临时重定向:
  每次都经过服务器 → 服务器可以记录每次访问（统计点击）
  也可以随时修改目标 URL（灵活性）

  ┌─────────┐  每次都  ┌──────────┐  302  ┌──────────────────┐
  │ Browser │ ───────→ │ Server   │ ────→ │ example.com      │
  └─────────┘          │ 记录统计  │       └──────────────────┘
                       └──────────┘

  结论：短链接服务用 302，因为需要统计和灵活性
```

---

## 八、连接池深入

### 为什么需要连接池

**【学习要点】数据库连接创建是"昂贵"操作**

**【前端工程师 FAQ】前端没有"连接池"这个概念，为什么后端需要？**

```
前端的 HTTP 请求是"无状态"的:
  fetch('/api/xxx')  // 发完就断开，下次重新连接
  浏览器底层有 HTTP Keep-Alive 和连接复用，但你完全不用管

后端和数据库之间是"有状态"的长连接:
  每个数据库连接 = 一条 TCP 连接 + 鉴权 + 会话状态
  创建一次要 2-10ms，而一次 SQL 查询本身只要 0.5ms
  如果每个请求都新建连接，建连接的时间比查询本身还长

  前端类比：
  想象每次调 API 都要先花 2 秒做 OAuth 登录，拿到 token 后只用了 0.1 秒查数据。
  连接池 = 提前登录好几十个账号，请求来了直接借一个用，用完还回去。
```

```
创建一个 MySQL 连接的过程:

  App                          MySQL
   │  ── TCP SYN ────────────→  │     ┐
   │  ◄─ TCP SYN+ACK ─────────  │     ├ TCP 三次握手 (~0.5ms)
   │  ── TCP ACK ────────────→  │     ┘
   │                             │
   │  ── Authentication ─────→  │     ┐
   │  ◄─ Auth Response ──────   │     ├ MySQL 鉴权 (~1ms)
   │                             │     ┘
   │  ── SET charset=utf8mb4 →  │     ┐
   │  ◄─ OK ─────────────────   │     ├ 初始化设置 (~0.5ms)
   │                             │     ┘
   │                             │
   总计：~2ms（本地）/ ~10ms（跨机房）

  如果每个 HTTP 请求都新建连接:
    100 QPS × 10ms = 1 秒内花 1 秒在建连接上 → 完全不可行

  连接池方案:
    预先创建 N 个连接，请求来了"借"一个，用完"还"回去
    建连接的开销只在启动时支付一次
```

### 连接状态机

```
连接在池中的生命周期:

  ┌──────────────────────────────────────────────────────────┐
  │                    连接池 (Connection Pool)               │
  │                                                          │
  │  创建连接                                                 │
  │  (TCP握手+鉴权)                                          │
  │       │                                                  │
  │       ▼                                                  │
  │  ┌─────────┐    请求来了    ┌─────────┐                  │
  │  │  IDLE   │ ──────────→  │ IN USE  │                  │
  │  │  空闲    │              │  使用中  │                  │
  │  │         │ ◄──────────  │         │                  │
  │  └────┬────┘    请求完成   └────┬────┘                  │
  │       │                        │                        │
  │       │ 空闲超时               │ 查询出错                │
  │       │ 或达到 MaxLifetime     │ 或连接断开              │
  │       ▼                        ▼                        │
  │  ┌─────────┐              ┌─────────┐                  │
  │  │ EXPIRED │              │ BROKEN  │                  │
  │  │  过期    │              │  损坏   │                  │
  │  └────┬────┘              └────┬────┘                  │
  │       │                        │                        │
  │       └────────┬───────────────┘                        │
  │                ▼                                        │
  │           ┌─────────┐                                   │
  │           │ CLOSED  │ ← 关闭 TCP 连接，从池中移除       │
  │           └─────────┘                                   │
  │                │                                        │
  │                ▼                                        │
  │           如果池中连接数 < MaxIdleConns                  │
  │           → 自动创建新连接补充                           │
  └──────────────────────────────────────────────────────────┘
```

### 连接池参数详解

```go
// database/mysql.go 中的配置
sqlDB.SetMaxOpenConns(100)           // 最大连接数（活跃 + 空闲）
sqlDB.SetMaxIdleConns(10)            // 最大空闲连接数
sqlDB.SetConnMaxLifetime(time.Hour)  // 连接最大寿命
```

```
三个参数的关系:

  MaxOpenConns = 100（天花板）
  ┌────────────────────────────────────────────────┐
  │  Active(使用中): 最多 100 个                    │
  │  ┌────────────────────────────────────────────┐ │
  │  │  MaxIdleConns = 10（空闲保留数）            │ │
  │  │  ┌──────────────────┐                      │ │
  │  │  │  空闲连接: 最多 10│                      │ │
  │  │  │  ○ ○ ○ ○ ○       │                      │ │
  │  │  │  ○ ○ ○ ○ ○       │                      │ │
  │  │  └──────────────────┘                      │ │
  │  └────────────────────────────────────────────┘ │
  └────────────────────────────────────────────────┘

  低流量时（10 QPS）:
    使用中：~10 个连接
    空闲：10 个连接待命
    新请求来了直接复用空闲连接 → 0ms 连接创建开销

  高流量时（100 QPS）:
    使用中：~100 个连接（全满）
    空闲：0 个
    新请求来了 → 排队等待空闲连接 → 延迟增加

  超高流量（200 QPS）:
    100 个连接全在用
    多余的 100 个请求在排队
    → 可能超时 → 需要扩容或限流
```

### MySQL wait_timeout 关联

```
MySQL wait_timeout = 28800 秒（8 小时）:
  如果一个连接空闲超过 8 小时，MySQL 会主动关闭它

Go ConnMaxLifetime = 1 小时:
  Go 在连接使用 1 小时后主动回收，远早于 MySQL 的 8 小时超时

为什么 ConnMaxLifetime 要小于 wait_timeout?
  ┌────────────────────────────────────────────────────┐
  │                                                     │
  │  0h      1h        8h                               │
  │  │───────│─────────│                                │
  │  创建   Go回收    MySQL超时                         │
  │                                                     │
  │  如果 ConnMaxLifetime > wait_timeout:               │
  │  0h              8h       9h                        │
  │  │───────────────│────────│                         │
  │  创建          MySQL关闭  Go才想回收                 │
  │                   ↑                                 │
  │                   Go 不知道连接已被 MySQL 关闭       │
  │                   下次用这个连接 → 报错！             │
  └────────────────────────────────────────────────────┘

  经验公式：ConnMaxLifetime = wait_timeout / 2（或更短）
```

### 连接泄漏检测

**【学习要点】连接泄漏是后端常见的线上事故**

```
什么是连接泄漏:
  借出连接后忘记归还 → 池中可用连接越来越少 → 最终耗尽 → 所有请求超时

常见原因:
  1. 查询返回 rows 后没有 Close
     rows, _ := db.Query("SELECT ...")
     // 忘记 defer rows.Close() → 连接不会归还到池中

  2. 事务没有 Commit/Rollback
     tx := db.Begin()
     // 中间出错直接 return → 事务没结束 → 连接不归还

  3. 长时间持有连接（慢查询）
     db.Raw("SELECT SLEEP(60)") → 连接被占用 60 秒

如何检测:
  // 定期打印连接池状态
  stats := sqlDB.Stats()
  log.Printf("Open: %d, InUse: %d, Idle: %d, WaitCount: %d",
      stats.OpenConnections,  // 当前打开的连接数
      stats.InUse,            // 正在使用的连接数
      stats.Idle,             // 空闲连接数
      stats.WaitCount)        // 等待连接的请求数

  如果 InUse 持续增长不下降 → 大概率连接泄漏

前端类比:
  连接泄漏 ≈ 内存泄漏
  React 组件卸载后 setInterval 没有 clearInterval → 持续占用资源
  Go 的 rows 没 Close / 事务没 Commit → 持续占用连接
```

### 连接池参数调优公式

| 参数 | 公式 | 本项目值 | 说明 |
|------|------|---------|------|
| MaxOpenConns | MySQL max_connections / 实例数 | 100 | 单实例开发用 |
| MaxIdleConns | MaxOpenConns × 10%~25% | 10 | 太大浪费内存 |
| ConnMaxLifetime | wait_timeout / 2 | 1h | 避免使用已被 MySQL 关闭的连接 |
| ConnMaxIdleTime | 5~10 min | 未设置 | 空闲连接的最长闲置时间 |

---

## 九、测试体系完善

### Go 测试基础

```bash
go test ./...             # 运行所有测试
go test ./... -v          # 详细输出每个测试结果
go test -run TestShorten  # 只跑名字匹配的测试
go test -cover            # 查看测试覆盖率
go test -coverprofile=c.out && go tool cover -html=c.out  # 生成覆盖率 HTML 报告
go test -race ./...       # 检测数据竞争（并发 bug）
```

| Go test 命令 | Jest 等价 | 说明 |
|-------------|----------|------|
| `go test ./...` | `jest` | 运行所有测试 |
| `go test -v` | `jest --verbose` | 详细输出 |
| `go test -run TestXxx` | `jest -t "xxx"` | 按名字过滤 |
| `go test -cover` | `jest --coverage` | 覆盖率 |
| `go test -race` | 无等价（JS 单线程不需要） | 检测竞态条件 |
| `go test -count=1` | 无等价 | 禁用测试缓存 |

### 表驱动测试（Table-Driven Test）

**【Go 知识点】Go 社区最推崇的测试模式**

```go
// 项目中 base62_test.go 的表驱动测试
func TestEncode(t *testing.T) {
    tests := []struct {
        input    uint64
        expected string
    }{
        {0, "0"},
        {1, "1"},
        {61, "Z"},
        {62, "10"},
        {1000000, "4c92"},
    }

    for _, tt := range tests {
        result := Encode(tt.input)
        if result != tt.expected {
            t.Errorf("Encode(%d) = %s, want %s", tt.input, result, tt.expected)
        }
    }
}
```

```
表驱动测试 vs Jest test.each:

  Go（表驱动）:
    tests := []struct{ input int; want string }{ ... }
    for _, tt := range tests { 实际测试逻辑 }

  Jest (test.each):
    test.each([[0, "0"], [1, "1"], [62, "10"]])(
      'Encode(%i) = %s', (input, expected) => { ... }
    )

  核心思想相同：
    测试数据和测试逻辑分离
    新增用例只需要加一行数据，不需要写新的测试函数
```

### t.Run 子测试

```go
func TestIsExpired(t *testing.T) {
    // t.Run 创建子测试，类似 Jest 的 describe + it
    t.Run("nil expires_at should not be expired", func(t *testing.T) {
        s := ShortURL{ExpiresAt: nil}
        if s.IsExpired() {
            t.Error("expected not expired")
        }
    })

    t.Run("future time should not be expired", func(t *testing.T) {
        future := time.Now().Add(1 * time.Hour)
        s := ShortURL{ExpiresAt: &future}
        if s.IsExpired() {
            t.Error("expected not expired")
        }
    })

    t.Run("past time should be expired", func(t *testing.T) {
        past := time.Now().Add(-1 * time.Hour)
        s := ShortURL{ExpiresAt: &past}
        if !s.IsExpired() {
            t.Error("expected expired")
        }
    })
}
```

```
运行子测试:
  go test -run TestIsExpired                    # 运行所有子测试
  go test -run TestIsExpired/nil_expires_at     # 只运行特定子测试
  go test -run TestIsExpired/future             # 模糊匹配

输出:
  === RUN   TestIsExpired
  === RUN   TestIsExpired/nil_expires_at_should_not_be_expired
  --- PASS: TestIsExpired/nil_expires_at_should_not_be_expired
  === RUN   TestIsExpired/future_time_should_not_be_expired
  --- PASS: TestIsExpired/future_time_should_not_be_expired
  === RUN   TestIsExpired/past_time_should_be_expired
  --- PASS: TestIsExpired/past_time_should_be_expired
  --- PASS: TestIsExpired

Jest 等价:
  describe('IsExpired', () => {
    it('nil expires_at should not be expired', () => { ... })
    it('future time should not be expired', () => { ... })
    it('past time should be expired', () => { ... })
  })
```

### t.Parallel 并行测试

```go
func TestEncode(t *testing.T) {
    tests := []struct {
        name  string
        input uint64
        want  string
    }{
        {"zero", 0, "0"},
        {"one", 1, "1"},
        {"large", 1000000, "4c92"},
    }

    for _, tt := range tests {
        tt := tt  // 【Go 知识点】捕获循环变量！Go 1.21 及以前不加这行，并行测试会共享同一个 tt
                  // 注意：Go 1.22+ 已修复此问题（循环变量每次迭代都是新变量），本项目用 go 1.26.2 可以省略这行
                  // 但保留它不会有副作用，且能兼容旧版本，社区仍推荐写上
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()  // 标记为可并行执行
            result := Encode(tt.input)
            if result != tt.want {
                t.Errorf("Encode(%d) = %s, want %s", tt.input, result, tt.want)
            }
        })
    }
}
```

```
t.Parallel() 的效果:

  不用 Parallel（串行）:
    Test/zero  ──────→ Test/one  ──────→ Test/large  ──────→ Done
    总时间 = 三个测试时间之和

  用 Parallel（并行）:
    Test/zero  ──────→
    Test/one   ──────→  Done（三个同时跑）
    Test/large ──────→
    总时间 = 最慢的那个测试时间

  注意事项:
    并行测试不能共享可变状态（如数据库中的同一条记录）
    纯函数测试（如 Base62 编解码）最适合并行
    数据库集成测试通常不用 Parallel（会互相干扰）
```

### testify 断言库

Go 标准库的 `testing` 包没有 `assert`，需要手动写 `if` 判断。社区常用 `testify` 简化：

```go
// 标准库（本项目使用的方式）
if result != expected {
    t.Errorf("got %s, want %s", result, expected)
}

// testify/assert（更简洁，类似 Jest 的 expect）
assert.Equal(t, expected, result)           // assert.Equal(t, want, got)
assert.NoError(t, err)                      // 断言无错误
assert.Nil(t, obj)                          // 断言为 nil
assert.Contains(t, "hello world", "hello")  // 断言包含子串
```

| testify | Jest | 说明 |
|---------|------|------|
| `assert.Equal(t, want, got)` | `expect(got).toBe(want)` | 相等断言 |
| `assert.NoError(t, err)` | `expect(fn).not.toThrow()` | 无错误 |
| `assert.Nil(t, x)` | `expect(x).toBeNull()` | 为空 |
| `assert.Len(t, arr, 3)` | `expect(arr).toHaveLength(3)` | 长度 |
| `require.Equal(t, ...)` | — | 失败立即终止（assert 继续运行）|

**本项目没有使用 testify**，手动写 `if + t.Errorf`。对于简单项目足够，复杂项目推荐引入 testify 提升可读性。

### TestMain 模式

**【Go 知识点】TestMain 控制整个包的测试生命周期**

```go
// handler/short_url_test.go 中的 TestMain
func TestMain(m *testing.M) {
    // ===== 所有测试之前（Setup）=====
    gin.SetMode(gin.TestMode)

    // 连接测试数据库（注意用 shorturl_test，不是生产库！）
    db, _ := gorm.Open(mysql.Open(testDSN), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent),
    })
    db.AutoMigrate(&model.ShortURL{})

    // 初始化所有依赖
    repo := repository.NewShortURLRepository(db)
    svc := service.NewShortURLService(repo, testCache, sf)
    h := handler.NewShortURLHandler(svc)

    // 设置路由
    testRouter = gin.New()
    testRouter.POST("/api/v1/shorten", h.Shorten)
    testRouter.GET("/:code", h.Redirect)

    // ===== 运行所有测试 =====
    code := m.Run()

    // ===== 所有测试之后（Teardown）=====
    db.Exec("DROP TABLE IF EXISTS short_urls")
    testRedis.FlushDB(context.Background())
    testRedis.Close()

    os.Exit(code)
}
```

```
TestMain 执行流程:

  go test ./internal/handler/
       │
       ▼
  TestMain(m *testing.M)
       │
       ├── Setup: 建数据库连接、初始化依赖
       │
       ├── m.Run() ← 执行包内所有 Test 函数
       │   ├── TestHealthCheck
       │   ├── TestShorten_Success
       │   ├── TestShorten_MissingURL
       │   ├── TestRedirect_Success
       │   └── TestEndToEnd_CreateAndRedirect
       │
       ├── Teardown: 清理数据库、关闭连接
       │
       └── os.Exit(code) ← 返回测试结果

  Jest 等价:
    beforeAll(() => { 建连接、初始化 })
    afterAll(() => { 清理、断开 })
```

### HTTP 测试（不启动服务器）

```go
// 构造请求 + 虚拟响应记录器
w := httptest.NewRecorder()
req := httptest.NewRequest("POST", "/api/v1/shorten",
    strings.NewReader(`{"url": "https://example.com/test"}`))
req.Header.Set("Content-Type", "application/json")

// 在内存中完成请求处理（不启动 HTTP 服务器）
testRouter.ServeHTTP(w, req)

// 检查响应
if w.Code != http.StatusCreated {
    t.Errorf("status = %d, want 201", w.Code)
}
var resp ShortenResponse
json.Unmarshal(w.Body.Bytes(), &resp)
if resp.ShortCode == "" {
    t.Error("expected non-empty short_code")
}
```

```
httptest 的工作原理:

  真实 HTTP 请求:
  Client ─── TCP ─── OS ─── Gin Router ─── Handler
                     ↑ 网络开销

  httptest 请求:
  Test ─── httptest.NewRequest ─── Gin Router ─── Handler
           ↑ 纯内存，无网络开销
           httptest.NewRecorder 捕获响应

  前端等价:
    supertest (Express):
      const res = await request(app).post('/api/shorten').send({url: '...'})
      expect(res.status).toBe(201)

    不启动真正服务器，也不占用端口，测试更快更稳定
```

### 覆盖率报告

```bash
# 生成覆盖率报告
go test -coverprofile=coverage.out ./...

# 在终端查看
go tool cover -func=coverage.out
# 输出:
# github.com/user/shorturl/internal/util/base62.go:55:    Encode    100.0%
# github.com/user/shorturl/internal/util/base62.go:99:    Decode    100.0%
# github.com/user/shorturl/internal/model/short_url.go:55: IsExpired 100.0%
# total:                                                    (statements)  78.5%

# 生成 HTML 可视化报告（在浏览器中打开）
go tool cover -html=coverage.out -o coverage.html
```

```
覆盖率可视化:

  绿色 = 被测试覆盖    红色 = 未被覆盖

  func Encode(num uint64) string {
      if num == 0 {           ← 绿色 ✅（TestEncode 的 {0, "0"} 覆盖）
          return string(characters[0])
      }
      var builder strings.Builder
      for num > 0 {           ← 绿色 ✅
          remainder := num % base
          builder.WriteByte(characters[remainder])
          num = num / base
      }
      // ... 反转
      return string(runes)    ← 绿色 ✅
  }

  func Decode(encoded string) (uint64, error) {
      // ...
      if result > (math.MaxUint64-uint64(pos))/base {
          return 0, fmt.Errorf("overflow")  ← 红色 ❌ 没有测试溢出场景
      }
      // ...
  }
```

### 测试分层策略

```
本项目的测试金字塔:

                    ┌─────────┐
                    │ Handler │  ← HTTP 集成测试（最慢，依赖 DB + Redis）
                    │  Tests  │     验证完整请求链路
                   ┌┴─────────┴┐
                   │  Service  │  ← 业务集成测试（中等，依赖 DB）
                   │   Tests   │     验证业务逻辑编排
                  ┌┴───────────┴┐
                  │ Repository  │  ← 数据库集成测试（中等，依赖 DB）
                  │   Tests     │     验证 SQL 正确性
                 ┌┴─────────────┴┐
                 │  Model/Util   │  ← 纯单元测试（最快，无外部依赖）
                 │    Tests      │     验证纯逻辑
                 └───────────────┘

  测试数量应该是金字塔形：底层最多，顶层最少
  执行速度也是金字塔形：底层最快，顶层最慢
```

| 层级 | 测试文件 | 依赖 | 速度 | 验证什么 |
|------|---------|------|------|---------|
| Util | `util/base62_test.go` | 无 | <1ms/case | 编解码正确性 |
| Model | `model/short_url_test.go` | 无 | <1ms/case | IsExpired 逻辑 |
| Repository | `repository/short_url_test.go` | MySQL | ~5ms/case | CRUD 操作 |
| Service | `service/short_url_test.go` | MySQL + Redis | ~10ms/case | 业务编排 |
| Handler | `handler/short_url_test.go` | MySQL + Redis | ~20ms/case | HTTP 链路 |

---

## 十、Phase 1 不足分析与 Phase 2 改进预览

### Phase 1 架构回顾

```
Phase 1 的请求链路（没有缓存、没有限流、没有分布式 ID）:

  Client ──→ Gin Router ──→ Handler ──→ Service ──→ Repository ──→ MySQL
                                          │
                                    每次都查 MySQL
                                    ID 用自增（可预测）
                                    没有限流保护
```

### 不足分析

**1. 每次跳转都查 MySQL（性能瓶颈）**

```
问题场景：
  一个短链接被分享到微博 → 瞬间 10 万次访问
  每次访问都要查 MySQL → MySQL 扛不住 → 服务瘫痪

  请求量   MySQL 延迟
  10/s     5ms        正常
  100/s    10ms       开始变慢
  1000/s   50ms       明显卡顿
  10000/s  timeout    服务不可用 💥

Phase 2 方案：Redis 缓存
  热点短链接缓存在 Redis 中
  缓存命中延迟 ~0.5ms，比 MySQL ~5ms 快 10 倍
  MySQL 只处理缓存未命中的请求
```

**2. 自增 ID 可预测（安全隐患）**

```
问题：
  自增 ID 从 1 开始：1, 2, 3, 4, 5...
  Base62 编码后：1, 2, 3, 4, 5...（小数字编码后仍然很短且有规律）
  攻击者可以遍历：
    GET /1 → 第一个短链接
    GET /2 → 第二个短链接
    ...
    GET /100000 → 轻松爬取所有短链接

Phase 2 方案：Snowflake 分布式 ID
  ID 包含时间戳 + 机器 ID + 序列号 → 不可预测
  Base62 编码后如 "aB3x9K" → 无法推算下一个
```

**3. 创建短链接需要两次数据库操作**

```
Phase 1 创建流程:
  ① INSERT INTO short_urls (original_url) → 拿到自增 ID = 1234
  ② shortCode = Base62(1234) = "jU"
  ③ UPDATE short_urls SET short_code = 'jU' WHERE id = 1234
  共计：2 次数据库操作

  为什么需要两次？
    自增 ID 只有在 INSERT 后才知道
    但短码是根据 ID 算出来的
    所以只能先插入（拿 ID）→ 再更新（写短码）

Phase 2 创建流程:
  ① id = Snowflake.Generate() → 在应用层生成 ID
  ② shortCode = Base62(id) = "aB3x9K"
  ③ INSERT INTO short_urls (id, short_code, original_url)
  共计：1 次数据库操作 ✅
```

**4. 没有限流（可被恶意攻击）**

```
没有限流的后果:
  攻击者可以发送大量请求:
    for i in $(seq 1 100000); do
      curl -X POST /api/v1/shorten -d '{"url": "https://evil.com"}'
    done

  后果:
  - MySQL 被大量写入打爆
  - 短链接被刷满存储空间
  - 正常用户无法使用服务

Phase 2 方案：令牌桶限流中间件
  每秒最多 100 个请求，允许突发 200 个
  超过限制返回 429 Too Many Requests
```

**5. 没有性能基准（无法量化优化效果）**

```
Phase 2 方案：Go Benchmark 框架
  BenchmarkResolve_WithCache      28,700 ops/s   43us/op
  BenchmarkResolve_WithoutCache   10,100 ops/s   116us/op
  缓存提升 2.8 倍——有数据支撑的优化
```

### Phase 1 → Phase 2 改进总览

| 维度 | Phase 1 | Phase 2 | 改进说明 |
|------|---------|---------|---------|
| ID 生成 | MySQL 自增 ID | Snowflake 分布式 ID | 一次 INSERT，不可预测 |
| 创建流程 | INSERT → Base62 → UPDATE（2 次 DB） | Snowflake → Base62 → INSERT（1 次 DB） | 减少 50% DB 操作 |
| 读取性能 | 每次查 MySQL（~5ms） | 先查 Redis（~0.5ms） | 延迟降低 10 倍 |
| 缓存穿透 | 无防护 | 空值缓存（1min TTL） | 防恶意攻击 |
| 缓存雪崩 | 无防护 | TTL 随机偏移（20% jitter） | 防集中过期 |
| 限流 | 无 | 令牌桶中间件 | 保护后端不被打爆 |
| 并发安全 | 未涉及 | sync.Mutex 保护共享资源 | 高并发下数据正确 |
| 性能基准 | 无 | Go Benchmark 框架 | 量化优化效果 |

### 架构演进图

```
Phase 1（单体 MVP）:
  Client → Gin Handler → Service → MySQL
                                     ↑
                              每次都查 DB
                              自增 ID（可预测）
                              没有限流保护

Phase 2（缓存 + 高并发）:
  Client → RateLimiter → Handler → Service → Redis（缓存层）
                                      ↓           ↓ miss
                                   Snowflake    MySQL
                                   (ID 生成)

Phase 3（微服务雏形）:
  Client → Gateway → ShortURL Service → Redis → MySQL
                  ↘
                   Analytics Service → Channel → Consumer → Stats
```

### 学到了什么

```
Phase 1 的核心收获（前端工程师视角）:

  ┌─────────────────────────────────────────────────────────┐
  │  语言层面                                                │
  │  ✅ Go 基础语法（struct、指针、error、defer）             │
  │  ✅ Go vs TypeScript 的思维差异                          │
  │  ✅ Go Modules 依赖管理                                  │
  ├─────────────────────────────────────────────────────────┤
  │  架构层面                                                │
  │  ✅ 三层架构（Handler → Service → Repository）           │
  │  ✅ 依赖注入（构造函数注入）                              │
  │  ✅ 分层测试策略（单元测试 → 集成测试）                   │
  ├─────────────────────────────────────────────────────────┤
  │  数据库层面                                              │
  │  ✅ MySQL 表设计（索引、主键策略、字符集）                │
  │  ✅ GORM ORM 基础（CRUD、链式调用、AutoMigrate）         │
  │  ✅ 连接池原理和参数调优                                  │
  ├─────────────────────────────────────────────────────────┤
  │  Web 框架层面                                            │
  │  ✅ Gin 框架（路由、中间件、Context）                     │
  │  ✅ HTTP 协议深入（状态码、Content-Type、RESTful）        │
  │  ✅ httptest 内存测试（不启动服务器）                     │
  └─────────────────────────────────────────────────────────┘
```

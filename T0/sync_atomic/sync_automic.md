# `sync/atomic` 专题教程

只讲 `sync/atomic`，从概念到实战。

---

## 目录

1. 它是什么、解决什么问题
2. 五种基本原子操作
3. 旧式函数 vs 类型化原子（优先用后者）
4. 常用类型与实战场景
5. 内存序语义
6. 坑与反模式
7. 选型：什么时候用 atomic，什么时候别用
8. 快速参考卡

---

## 1. 它是什么、解决什么问题

`sync/atomic` 提供对**单个变量**的**无锁原子操作**：读、写、改都不会被其他 goroutine 打断，也不需要加锁。

**它解决的问题**：多个 goroutine 并发读写同一个简单变量（`int`、`bool`、指针）时，用 `Mutex` 太重、会成为瓶颈；用原子操作可以做到**无锁、无阻塞、单条 CPU 指令级**的同步。

**它不解决的问题**（极其重要）：

- ❌ 多个变量之间的一致性
- ❌ 复合数据结构（map/slice/struct）
- ❌ "先检查再修改"的多步逻辑（除非自己写 CAS 循环）
- ❌ 阻塞等待某个条件

一句话定位：**它是"单变量、单次操作"的性能利器，不是万能的同步工具。**

官方开篇警告：

> "这些函数需要极其小心才能正确使用。除非是特殊的底层应用，否则最好使用 channel 或 `sync` 包中的设施。"

---

## 2. 五种基本原子操作

所有 API 都是这五种操作的组合：

| 操作 | 类型化方法 | 语义（伪代码） | 用途 |
| ------ | ----------- | --------------- | ------ |
| **交换 Swap** | `Swap(new)` | `old = *p; *p = new; return old` | 写入新值并拿回旧值 |
| **比较并交换 CAS** | `CompareAndSwap(old, new)` | `if *p == old { *p = new; return true } return false` | 条件更新，无锁算法核心 |
| **加法 Add** | `Add(delta)` | `*p += delta; return *p` | 计数器（负数即减） |
| **读取 Load** | `Load()` | `return *p` | 原子读 |
| **写入 Store** | `Store(v)` | `*p = v` | 原子写 |

**CAS 是最重要的一个**：它是实现"先判断再改"的唯一原子手段，也是无锁数据结构的基础。但 CAS 通常要写成循环重试。

---

## 3. 旧式函数 vs 类型化原子（优先用后者）

### 旧式（Go 1.0 就有，仍可用，但新代码别这么写）

```go
var counter int64
atomic.AddInt64(&counter, 1)          // 操作指针
old := atomic.LoadInt64(&counter)
atomic.CompareAndSwapInt64(&counter, old, old+1)
```

需要传指针、手动对类型（`Int32/Int64/Uint32/...`）。

### 类型化原子（Go 1.19+，推荐）

```go
var counter atomic.Int64
counter.Add(1)                         // 方法调用，类型安全
old := counter.Load()
counter.CompareAndSwap(old, old+1)
```

**类型化原子的三大优势：**

1. **类型安全**：方法直接挂在类型上，不用指针和类型断言。
2. **自动处理 64 位对齐**：在 32 位平台（x86/ARM），旧式 `atomic.AddInt64` 要求变量 8 字节对齐，否则 panic；类型化原子由运行时保证对齐，**自动安全**。
3. **杜绝非原子误用**：字段是 `atomic.Int64` 类型，编译器不允许你直接 `counter++`，强制走原子方法。

### 可用的类型

| 类型 | 说明 |
| ------ | ------ |
| `atomic.Bool` | 布尔 |
| `atomic.Int32` / `atomic.Int64` | 有符号整数 |
| `atomic.Uint32` / `atomic.Uint64` | 无符号整数 |
| `atomic.Uintptr` | 指针大小的无符号整数 |
| `atomic.Pointer[T]` | 泛型指针（Go 1.19+） |
| `atomic.Value` | 任意类型（需保持类型一致） |

### 会不会被移除？

**不会。** 官方明确**拒绝**了弃用旧式函数的提案（Issue #55302），理由是旧函数无技术问题、弃用属破坏性变更。类型化原子只是**推荐的新写法**，旧 API 永久保留。工具链的 `atomictypes` 分析器只会"建议"迁移，不强制。

---

## 4. 常用类型与实战场景

### 场景 1：并发计数器 / 指标（最常见）

```go
type Metrics struct {
    requests atomic.Int64
    errors   atomic.Int64
    bytes    atomic.Uint64
}

func (m *Metrics) Handle(req []byte, err error) {
    m.requests.Add(1)
    m.bytes.Add(uint64(len(req)))
    if err != nil {
        m.errors.Add(1)
    }
}

func (m *Metrics) Snapshot() (req, errs int64, b uint64) {
    return m.requests.Load(), m.errors.Load(), m.bytes.Load()
}
```

**为什么适合**：每个字段独立累加，无一致性要求。用 `Mutex` 会让所有请求串行化。

典型落地：QPS、错误数、吞吐量、连接数、限流计数。

---

### 场景 2：开关 / 标志位（`atomic.Bool`）

```go
type Server struct {
    shutdown atomic.Bool
    wg       sync.WaitGroup
}

func (s *Server) Shutdown() {
    s.shutdown.Store(true)
    s.wg.Wait() // 阻塞直到计数器归零
}

func (s *Server) worker() {
    defer s.wg.Done() // 计数器减1
    for !s.shutdown.Load() {
        doWork()
    }
}
```

典型落地：优雅关闭、健康检查标志、feature toggle。

---

### 场景 3：配置热更新 / 共享对象整体替换（`atomic.Pointer[T]`）

这是 `atomic` 相对 `Mutex` **优势最大**的场景：读极频繁、写极稀少，读方完全无锁。

```go
type Config struct {
    Timeout time.Duration
    Retries int
}

var currentConfig atomic.Pointer[Config]

// 后台周期性重载
func reload() {
    cfg := loadFromFile()
    currentConfig.Store(cfg)   // 原子替换整个指针
}

// 请求路径读配置，零锁开销
func handler() {
    cfg := currentConfig.Load() // 拿到完整一致的快照
    _ = cfg.Timeout
}
```

**关键前提**：被指向的对象**发布后不可变**（immutable）。要改字段就造新对象整体替换，绝不原地修改——否则读方可能看到半新半旧。

典型落地：动态配置、路由表、黑名单、证书轮换、缓存对象整体替换。

---

### 场景 4：懒加载 / 一次性初始化（CAS 双检）

```go
type LazyConn struct {
    conn atomic.Pointer[Conn]
    mu   sync.Mutex // 仅保护首次初始化
}

func (l *LazyConn) Get() *Conn {
    if c := l.conn.Load(); c != nil { // 快路径：无锁
        return c
    }
    l.mu.Lock()
    defer l.mu.Unlock()
    if c := l.conn.Load(); c != nil { // 双重检查
        return c
    }
    c := dial()
    l.conn.Store(c)
    return c
}
```

99.9% 的调用走无锁快路径，只有首次加锁。

---

### 场景 5：单变量状态机（CAS 迁移）

```go
type State struct {
    status atomic.Int32 // 0=idle, 1=running, 2=done
}

func (s *State) TryStart() bool {
    return s.status.CompareAndSwap(0, 1) // idle → running 才成功
}

func (s *State) Finish() bool {
    return s.status.CompareAndSwap(1, 2) // running → done 才成功
}
```

典型落地：任务状态机、连接状态、并发准入判断。

---

### 场景 6：ID / 序列号生成

```go
type IDGen struct {
    seq atomic.Uint64
}

func (g *IDGen) Next() uint64 {
    return g.seq.Add(1) // 严格递增，并发安全
}
```

---

## 5. 内存序语义

这是常被忽略但很重要的一点。

官方保证：**所有原子操作表现为以某种顺序一致（sequentially consistent）的顺序执行。** 这与 C++ 的顺序一致原子、Java 的 `volatile` 语义相同。

**对你意味着：**

- ✅ 原子操作之间，你**不用**手动加内存屏障，可以认为它们按代码顺序全局可见。
- ❌ 但顺序一致性**只保证原子操作本身**。如果你同时还在读写**非原子**变量，那些非原子操作与原子操作之间的顺序**没有任何保证**——混用依然是数据竞争。

**实践结论**：一个变量一旦被多 goroutine 并发访问，就要么全用原子操作，要么全在锁保护下，**不要一半原子一半裸读写**。

---

## 6. 坑与反模式

### ❌ 坑 1：用原子做"先检查再修改"

```go
// 错误！Load 和 Add 之间可能被别人插队
if balance.Load() >= amount {
    balance.Add(-amount) // 可能超扣
}
```

正确做法是 CAS 循环：

```go
for {
    old := balance.Load()
    if old < amount {
        return ErrInsufficient
    }
    if balance.CompareAndSwap(old, old-amount) {
        return nil
    }
    // CAS 失败说明别人改过，重试
}
```

代码立刻变难读，且高冲突时空转烧 CPU。

---

### ❌ 坑 2：用原子保护两个需要一致的变量

```go
// 错误：别人可能看到"新 balance + 旧 version"
account.balance.Add(-100)
account.version.Add(1)
```

两个原子操作之间**没有原子性**。要一致，用 `Mutex` 全包住。

---

### ❌ 坑 3：用原子保护复合结构

`atomic.Pointer[map]` 只能**整体替换指针**，不能原地增删元素。要改 map，必须"复制 → 改副本 → 整体 Store"（写时复制），成本高。频繁修改复合结构应直接用 `Mutex` 或 `sync.Map`。

---

### ❌ 坑 4：高冲突下的 CAS 自旋

`atomic` 的优势只在**低冲突**时成立。高冲突时 CAS 反复失败、空转，可能比 `Mutex` 让出 CPU 更浪费。

---

### ❌ 坑 5：以为原子能阻塞等待

原子操作**不能阻塞**。"等某个值变成 X"只能忙轮询（`for x.Load() != X {}`），白烧 CPU。要阻塞等待，用 `channel` 或 `Cond`。

---

### ❌ 坑 6：`atomic.Value` 类型不一致

`atomic.Value` 一旦存了某类型，后续 `Store` 必须是**完全相同的具体类型**，否则 panic。且存进去的值发布后不应再被修改（否则是数据竞争）。

---

### ❌ 坑 7：混用原子与非原子访问

同一个变量，一部分代码用 `Load/Store`，另一部分直接 `x = 1`——这仍是**数据竞争**，`-race` 会报。所有访问必须统一走原子。

---

## 7. 选型：什么时候用 atomic，什么时候别用

### ✅ 适合用 atomic

| 条件 | 例子 |
| ------ | ------ |
| 单个简单变量 | 计数器、标志位、指针 |
| 单次操作即完成 | `Add`、`Store`、整体 `Swap` |
| 低到中等冲突 | 统计计数、配置读取 |
| 读多写少 | `atomic.Pointer` 配置热更新 |
| 单变量 CAS 状态迁移 | 状态机 |

### ❌ 不适合用 atomic

| 情况 | 应该用 |
| ------ | -------- |
| 多个变量要保持一致 | `Mutex` |
| 保护 map/slice/struct | `Mutex` / `RWMutex` |
| 复杂"先判断再改"逻辑 | `Mutex`（或 CAS 但难维护） |
| 需要阻塞等待条件 | `channel` / `Cond` |
| 高冲突热点 | `Mutex`（让出 CPU 更划算） |
| 拿不准 | `Mutex` |

### 决策规则

```
保护单个简单变量？
├─ 是 → 操作是"累加/置位/整体替换/单变量CAS"？
│        ├─ 是 → atomic ✅
│        └─ 否（多步逻辑）→ 优先 Mutex，CAS 循环仅在你确信低冲突时用
└─ 否 → Mutex ✅
```

**务实做法**：结构体用 `Mutex` 保护复杂状态，同时用几个 `atomic` 字段做高频统计，避免计数器把整把锁变成瓶颈。这是最常见、最稳妥的混用方式。

---

## 8. 快速参考卡

```go
// 声明（类型化，推荐）
var (
    flag    atomic.Bool
    count   atomic.Int64
    total   atomic.Uint64
    cfgPtr  atomic.Pointer[Config]
    anyVal  atomic.Value
)

// 读
flag.Load()
count.Load()

// 写
flag.Store(true)
count.Store(0)

// 加
count.Add(1)
count.Add(-1)

// 交换
old := count.Swap(100)

// CAS（单变量条件更新）
for {
    old := count.Load()
    if count.CompareAndSwap(old, old+1) {
        break
    }
}

// 指针整体替换
cfgPtr.Store(&Config{Timeout: 3 * time.Second})
c := cfgPtr.Load()
```

**三条铁律：**

1. **只保护单变量、单次操作**；多变量一致用 `Mutex`。
2. **同变量所有访问统一走原子**，不混裸读写。
3. **低冲突才用**；高冲突或复杂逻辑，`Mutex` 更划算也更清晰。

---

## 一句话总结

> **`sync/atomic` 为单个简单变量提供无锁、单指令级的原子读/写/改，是低冲突热点场景的性能利器；但它只管"一次操作一个变量"，多变量一致、复合结构、阻塞等待一律交给 `Mutex`/`channel`。新代码优先用类型化原子（`atomic.Int64` 等），旧 API 永久保留不必恐慌。**

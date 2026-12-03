# sync

`sync` 包是 Go 语言并发编程的基础工具包，提供了一系列底层同步原语，用于协调多个 goroutine 对共享资源的访问。它的设计初衷是提供**轻量、高效**的同步机制，适合封装成更高级别的并发安全组件。

---

### 核心类型详解

#### 1. Mutex：互斥锁

`sync.Mutex` 是最基本的锁，保证同一时间只有一个 goroutine 能进入临界区。它提供 `Lock()` 和 `Unlock()` 两个方法。

**使用模式**：通常配合 `defer` 使用，确保即使发生 panic 也能释放锁。

```go
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}
```

**注意事项**：

- **禁止复制**：`Mutex` 一旦使用后就不能复制，因为复制会破坏其内部状态（`state` 和 `sema` 字段），导致锁行为异常。
- **临界区要短**：`Mutex` 只适合保护纳秒级的短小临界区。如果临界区内包含网络调用、文件读写等耗时操作，应考虑重新设计。

---

#### 2. RWMutex：读写锁

`sync.RWMutex` 区分读操作和写操作，允许多个 goroutine **同时读**，但**写操作是排他的**。

| 操作 | 方法 | 行为 |
| ------ | ------ | ------ |
| 获取读锁 | `RLock()` | 可多个 goroutine 同时持有 |
| 释放读锁 | `RUnlock()` | |
| 获取写锁 | `Lock()` | 排他，阻塞所有读锁和写锁 |
| 释放写锁 | `Unlock()` | |

**典型场景**：读多写少的缓存结构。

```go
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) string {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.data[key]
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}
```

**选型建议**：不要无脑使用 `RWMutex`。Go 官方建议，除非**读写比例悬殊**且**读操作耗时较长**，否则优先使用更简单的 `Mutex`，并通过基准测试验证性能收益。在写操作频繁的场景下，`RWMutex` 的写锁可能面临较长等待。

---

#### 3. WaitGroup：等待组

`sync.WaitGroup` 用于等待一组 goroutine 全部完成。内部维护一个计数器。

| 方法 | 作用 |
| ------ | ------ |
| `Add(delta int)` | 增加计数（通常在启动 goroutine 前调用） |
| `Done()` | 计数减 1（等价于 `Add(-1)`） |
| `Wait()` | 阻塞直到计数归零 |

```go
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(n int) {
        defer wg.Done()
        // 执行任务
    }(i)
}
wg.Wait() // 等待所有 5 个 goroutine 完成
```

**注意事项**：

- `Add` 必须在 `Wait` **之前**调用（通常在每个 goroutine 启动前），否则可能引发 panic。
- 如果 `Add` 或 `Done` 使计数变为负数，程序会 panic。
- `WaitGroup` 在 `Wait` 返回后可以被重新使用，但必须确保上一次的 `Wait` 已经完成。

---

#### 4. Once：只执行一次

`sync.Once` 保证某个函数在程序生命周期内**只执行一次**，常用于单例模式、懒初始化等场景。

```go
var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

**Go 1.21+ 的函数式封装**：`sync` 包新增了 `OnceFunc`、`OnceValue`、`OnceValues` 三个辅助函数，它们返回一个**可并发调用**的闭包，无需显式声明 `sync.Once` 变量。

```go
// OnceValue：只执行一次并缓存返回值
getData := sync.OnceValue(func() []byte {
    return loadFromDisk("config.json")
})
// 多次调用 getData()，loadFromDisk 只执行一次
```

如果 `f` 发生 panic，返回的函数在每次调用时都会以相同的值 panic。

---

#### 5. Map：并发安全的 map

内置 `map` 不是并发安全的。`sync.Map` 提供了并发安全的键值存储，针对**读多写少**且**键集合相对稳定**的场景进行了优化。

| 方法 | 作用 |
| ------ | ------ |
| `Store(key, value)` | 设置键值 |
| `Load(key)` | 读取，返回 `(value, ok)` |
| `LoadOrStore(key, value)` | 存在则返回已有值，否则存入并返回新值 |
| `Delete(key)` | 删除键 |
| `Range(f)` | 遍历，`f` 返回 `false` 时停止 |

```go
var cache sync.Map
cache.Store("key", "value")
v, ok := cache.Load("key")
cache.Delete("key")
cache.Range(func(key, value any) bool {
    fmt.Printf("%v: %v\n", key, value)
    return true // 继续遍历
})
```

**注意**：`sync.Map` 并非通用 map 的替代品。对于非上述特征的场景，使用 `Mutex`/`RWMutex` 保护的普通 map 可能性能更好，且类型安全性更强。

---

#### 6. Pool：对象池

`sync.Pool` 用于缓存临时对象，减少频繁的内存分配和 GC 压力。池中的对象可以随时被 GC 回收，因此**不能依赖池中一定存在对象**，获取到的对象也应视为**临时的**，不保证唯一性或持久性。

```go
var bufferPool = sync.Pool{
    New: func() any { return new(bytes.Buffer) },
}

func useBuffer() {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer bufferPool.Put(buf)
    buf.Reset()
    buf.WriteString("data")
    // 使用 buf
}
```

每次 `Get` 后应重置对象状态，`Put` 前确保对象不再被其他 goroutine 引用。

---

#### 7. Cond：条件变量

`sync.Cond` 用于 goroutine 之间基于**条件**的等待与通知，通常与 `Mutex` 配合使用。

| 方法 | 作用 |
| ------ | ------ |
| `Wait()` | 原子地解锁关联的 Locker 并阻塞，被唤醒后重新加锁 |
| `Signal()` | 唤醒一个等待者 |
| `Broadcast()` | 唤醒所有等待者 |

**关键模式**：`Wait` 返回后，**条件可能仍不满足**（可能被虚假唤醒），因此必须放在**循环**中检查条件：

```go
c.L.Lock()
for !condition() {
    c.Wait()
}
// 此时条件成立，使用共享数据
c.L.Unlock()
```

---

### Locker 接口

`sync.Locker` 是一个极简接口，只包含 `Lock()` 和 `Unlock()` 两个方法。`Mutex` 和 `RWMutex` 的写锁都实现了该接口，使得代码可以面向接口编程，在需要时替换不同的锁实现。

---

### 最佳实践与核心原则

1. **优先使用 channel**：`sync` 包的官方文档明确指出，除了 `Once` 和 `WaitGroup`，大多数类型主要供底层库使用。**更高级别的同步，优先考虑用 channel 和通信来完成**，这更符合 Go 的并发哲学。

2. **禁止复制**：包含 `sync` 包类型的值**不应被复制**。复制 `Mutex`、`RWMutex`、`Cond`、`Map` 等会导致其内部状态分裂，引发难以调试的并发 bug。

3. **`Mutex` 临界区保持短小**：避免在持有锁期间执行 I/O、网络请求或其他阻塞操作。

4. **按场景选型**：
   - 简单的互斥保护 → `Mutex`
   - 读远多于写的共享数据 → 可考虑 `RWMutex`，但需基准测试验证
   - 等待批量任务完成 → `WaitGroup`
   - 一次性初始化/单例 → `Once` / `OnceFunc` / `OnceValue`
   - 键稳定的并发缓存 → 可评估 `sync.Map`
   - 高频临时对象复用 → `sync.Pool`
   - 基于条件的复杂等待 → `Cond` + `Mutex`

5. **用 `-race` 检测竞态**：在测试中始终启用 `go test -race`，它是发现同步问题的第一道防线。

---

`sync` 包是 Go 并发工具箱中的“螺丝刀”——简单、直接、高效，但需要精确使用。理解每种原语的**语义边界**（何时该用、何时不该用）比记住 API 更重要。

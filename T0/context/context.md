# Go `context` 包学习指南

下面按"概念 → 接口 → 构造函数 → 实践规则 → 常见陷阱"的顺序，把 `context` 包讲清楚。

---

## 一、为什么需要 context

在 Go 的并发模型里，一个请求往往会被拆成多个 goroutine、多次 RPC/DB 调用。你需要一种机制来回答三个问题：

1. **这个请求还要不要继续做？**（取消信号）
2. **最晚什么时候必须结束？**（deadline）
3. **这次请求相关的数据是什么？**（请求作用域的值，如 trace ID、用户身份）

`context.Context` 就是这三件事的统一载体，并且它天然支持**树形传播**：取消父级，所有子级自动取消。

---

## 二、`Context` 接口（4 个方法）

```go
type Context interface {
    Deadline() (deadline time.Time, ok bool)
    Done() <-chan struct{}
    Err() error
    Value(key any) any
}
```

逐个理解：

### 1. `Deadline()`

返回截止时间和是否存在。没有截止时间时 `ok == false`。多次调用返回相同结果。

### 2. `Done()`

返回一个 channel，**当这个 Context 应该被取消时被关闭**。

- 如果 Context 永远不会被取消，`Done()` 可能返回 `nil`（在 `select` 中会永久阻塞，这是设计意图）。
- 用法几乎总是配合 `select`：

```go
select {
case <-ctx.Done():
    return ctx.Err()
case v := <-workCh:
    // 正常处理
}
```

注意：`Done` channel 的关闭可能是**异步**的，即在 cancel 函数返回之后才发生。

### 3. `Err()`

- `Done` 未关闭时返回 `nil`。
- `Done` 关闭后返回非 nil 错误：
  - `context.Canceled`：被主动取消
  - `context.DeadlineExceeded`：截止时间到了
- 一旦返回非 nil，之后每次调用都返回同一个值。

### 4. `Value(key)`

返回与该 key 关联的值。**只用于请求作用域数据**，不要拿它传函数可选参数（那是坏味道）。

---

## 三、两个"根" Context

```go
ctx := context.Background() // 非 nil、空、永不取消、无值、无 deadline
ctx := context.TODO()       // 同上，语义上是"还没想好用什么"
```

- `Background` 用作 `main`、初始化、测试、以及**入站请求的顶层 Context**。
- `TODO` 用在"这个函数还没改成接收 Context 参数"的过渡期，方便以后 grep 出来补上。

两者都**不要传 nil**，即使函数允许。

---

## 四、派生 Context 的四个构造函数

所有派生函数都遵循同一个模式：接收 parent，返回**子 Context** 和**取消函数**。

### 1. `WithCancel`

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()
```

- 子 Context 的 `Done` 在以下任一情况关闭：调用 `cancel`、父级 `Done` 关闭。
- **必须调用 cancel**，否则会泄漏子 Context 及其子级，直到父级被取消。`go vet` 会检查所有控制流路径是否调用了 CancelFunc。

典型用途：手动停止一个后台 goroutine。

```go
func gen(ctx context.Context) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        for i := 1; ; i++ {
            select {
            case <-ctx.Done():
                return
            case ch <- i:
            }
        }
    }()
    return ch
}
```

### 2. `WithDeadline(parent, d)`

```go
ctx, cancel := context.WithDeadline(parent, time.Now().Add(2*time.Second))
defer cancel()
```

- 子 Context 的 deadline 调整为**不晚于 d**。如果父级 deadline 更早，则等价于直接返回 parent（语义上）。
- 到点后 `Done` 关闭，`Err()` 返回 `DeadlineExceeded`。

### 3. `WithTimeout(parent, timeout)`

```go
ctx, cancel := context.WithTimeout(parent, 100*time.Millisecond)
defer cancel()
```

就是 `WithDeadline(parent, time.Now().Add(timeout))` 的语法糖。**仍然必须 defer cancel**，即使操作在超时前完成，也要释放资源（计时器等）。

```go
func slowOperationWithTimeout(ctx context.Context) (Result, error) {
    ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
    defer cancel() // 提前完成时释放资源
    return slowOperation(ctx)
}
```

### 4. `WithValue(parent, key, val)`

context.WithValue 的主要用途是：在单个请求的生命周期内，跨 API 边界和多个协程传递请求作用域的元数据。它不用于传递函数的可选参数或业务逻辑数据。

```go
ctx = context.WithValue(ctx, userKey, u)
```

- 只用于**请求作用域、跨进程/API 传递**的数据。
- **key 必须可比较**，且**不要用 string 或内置类型**，以免不同包之间冲突。正确做法：定义非导出类型。

```go
package user

type key int
var userKey key

func NewContext(ctx context.Context, u *User) context.Context {
    return context.WithValue(ctx, userKey, u)
}
func FromContext(ctx context.Context) (*User, bool) {
    u, ok := ctx.Value(userKey).(*User)
    return u, ok
}
```

> 小技巧：为避免 `interface{}` 装箱分配，key 常用 `struct{}` 具体类型；导出的 key 变量静态类型用指针或接口。

---

## 五、取消原因（Go 1.20+）

普通 `CancelFunc` 只能告诉你"被取消了"，不能告诉你"为什么"。`Cause` 系列补上了这个能力。

```go
ctx, cancel := context.WithCancelCause(parent)
cancel(myError)

ctx.Err()              // context.Canceled
context.Cause(ctx)     // myError
```

- `WithCancelCause` 返回 `CancelCauseFunc`，调用时传入 cause。
- `WithDeadlineCause` / `WithTimeoutCause` 在到期时设置 cause；但**它们返回的普通 CancelFunc 不设置 cause**。
- `Cause(c)`：若由 `CancelCauseFunc(err)` 取消则返回 `err`，否则返回与 `c.Err()` 相同的值；未取消返回 `nil`。
- **首次取消生效**：如果父级先以 cause1 取消，子级再以 cause2 取消，则父子都返回 cause1；反之各自保留自己的 cause。

---

## 六、其他实用工具

### `AfterFunc(ctx, f)`（Go 1.21+）

在 ctx 取消后，于**独立 goroutine** 中执行 f；若 ctx 已取消，则立即异步执行。多次调用互不影响。

```go
stop := context.AfterFunc(ctx, func() { /* 清理 */ })
defer stop() // 返回 true 表示成功阻止了 f 执行
```

- `stop()` 返回 `false` 有两种可能：f 已被启动，或 f 已被停止。
- `stop()` **不等待** f 完成，需要的话自己同步。
- 如果 ctx 实现了 `AfterFunc(func()) func() bool` 方法，会优先使用它（便于自定义调度）。

典型场景：把 `sync.Cond`、`net.Conn` 这类不支持 ctx 的阻塞操作"嫁接"到取消信号上。

### `WithoutCancel(parent)`（Go 1.21+）

派生一个**不会随父级取消**的 Context：无 Deadline、`Err()` 为 nil、`Done()` 为 nil、`Cause` 为 nil，但**仍保留父级的 Value**。

用途：在请求取消后仍需完成的操作（如写审计日志、上报指标），但又想带上请求作用域的值。

---

## 七、必须遵守的工程规则

1. **不要存进 struct**，显式作为第一个参数传入，命名 `ctx`：

   ```go
   func DoSomething(ctx context.Context, arg Arg) error
   ```

2. **不要传 nil**，用 `TODO()` 占位。
3. **Value 只放请求作用域数据**，不放函数可选参数。
4. **每个派生 Context 都要 defer cancel**，否则泄漏。
5. **Context 是并发安全的**，可被多个 goroutine 同时使用。
6. **取消是级联的**：取消父级会取消所有子级。

---

## 八、常见陷阱

| 陷阱 | 说明 |
| ------ | ------ |
| 忘记 `defer cancel()` | 子 Context 泄漏，计时器不释放，直到父级取消 |
| 用 string 作 key | 不同包之间易冲突；应用自定义非导出类型 |
| 把 Context 存进 struct | 破坏显式传递，静态分析难检查 |
| 用 `Value` 传可选参数 | 隐藏依赖，破坏接口清晰度 |
| 在 `select` 里忽略 `ctx.Done()` | 取消信号无法生效，goroutine 泄漏 |
| `cancel()` 后以为工作已停止 | `CancelFunc` 不等待，只是发信号 |
| 用 `WithTimeout` 却不 defer cancel | 即使提前返回，计时器资源也要靠 cancel 释放 |

---

## 九、一句话记忆

> **Context 是一棵可级联取消的树，携带 deadline、取消信号和请求作用域的值；派生必 cancel，传递走首参，Value 只放请求数据。**

如果你想动手练，推荐从官方 `WithCancel` 的 goroutine 泄漏示例和 `AfterFunc` 的 `net.Conn` / `sync.Cond` 示例入手，这几个最能体现设计意图。需要我针对某个函数写一个可运行的完整示例吗？

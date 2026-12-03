# Go Channel 详解

channel 是 Go 并发编程的核心原语，配合 goroutine 实现 **"不要通过共享内存来通信，而要通过通信来共享内存"** 的设计哲学。

---

## 一、本质与创建

channel 是**内建类型**，用 `make` 创建：

```go
ch := make(chan int)       // 无缓冲通道（容量 0）
ch := make(chan int, 10)   // 有缓冲通道（容量 10）
```

- **无缓冲通道**：发送和接收必须同时就绪，数据直接交接（同步会合点），本身不存储数据。
- **有缓冲通道**：底层是环形缓冲区（FIFO 队列），缓冲未满/未空时可异步收发。

创建后 `ch` 是双向的；传参/返回时可收窄为单向（见下文）。

---

## 二、发送、接收、关闭

```go
ch <- 1        // 发送
v := <-ch      // 接收
v, ok := <-ch  // 接收并判断通道是否已关闭
close(ch)      // 关闭（只能由发送方关闭）
```

**关键规则：**

1. **发送阻塞**：无缓冲时等接收方就绪；有缓冲且满时阻塞。
2. **接收阻塞**：通道为空时阻塞。
3. **关闭后**：接收立即返回零值，`ok == false`；`for range` 会自然结束。
4. **向已关闭通道发送** → **panic**；**重复 close** → **panic**。
5. **从已关闭通道接收** → 不 panic，返回零值和 `false`。

```go
ch := make(chan int, 2)
ch <- 1
ch <- 2
close(ch)

for v := range ch {   // 遍历完自动退出
    fmt.Println(v)    // 1, 2
}
v, ok := <-ch         // v=0, ok=false
```

---

## 三、方向类型：单向通道

| 类型 | 含义 | 允许操作 |
|------|------|---------|
| `chan T` | 双向 | 收发均可 |
| `chan<- T` | 只写（发送专用） | `ch <- x`、`close(ch)` |
| `<-chan T` | 只读（接收专用） | `<-ch`、`for range` |

**双向可隐式转为单向，反向不行：**

```go
ch := make(chan int)
var send chan<- int = ch   // ✅
var recv <-chan int = ch   // ✅
// var bi chan int = send  // ❌
```

**约定俗成**：生产者参数用 `chan<- T`，消费者/生成器返回值用 `<-chan T`，在编译期约束数据流向。

---

## 四、`select` 多路复用

```go
select {
case v := <-ch1:
    fmt.Println("收到", v)
case ch2 <- x:
    fmt.Println("发送成功")
case <-ctx.Done():
    fmt.Println("被取消")
default:
    fmt.Println("没有任何通道就绪")  // 非阻塞分支
}
```

- 多个 case 同时就绪时**随机选一个**。
- 没有 `default` 时**阻塞**直到某个 case 就绪。
- 常配合 `context.Done()` 实现取消/超时。

---

## 五、与 `context` 配合：可取消的生成器

你之前的例子就是这个模式：

```go
gen := func(ctx context.Context) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)          // 保证关闭，range 能正常退出
        for i := 0; ; i++ {
            select {
            case ch <- i:        // 尝试发送
            case <-ctx.Done():   // 取消信号
                return
            }
        }
    }()
    return ch                    // 收窄为只读
}
```

消费方：

```go
ctx, cancel := context.WithCancel(context.Background())
ch := gen(ctx)
for v := range ch {
    if v > 5 {
        cancel()   // 触发 ctx.Done()，生成器退出并 close(ch)
        break
    }
}
```

这里 channel 负责**传数据**，context 负责**传取消信号**，两者职责分明。

---

## 六、常见并发模式

**1. 生成器（Generator）** —— 上面已展示。

**2. 扇出 / 扇入（Fan-out / Fan-in）**

```go
func fanIn(chs ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    for _, ch := range chs {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(ch)
    }
    go func() {
        wg.Wait()
        close(out)     // 所有输入关闭后才关闭输出
    }()
    return out
}
```

**3. Worker Pool**

```go
jobs := make(chan int, 100)
results := make(chan int, 100)

for w := 0; w < 3; w++ {
    go func() {
        for j := range jobs {
            results <- j * j
        }
    }()
}
// 发送 jobs → close(jobs) → 收集 results
```

**4. 超时控制**

```go
select {
case v := <-ch:
    fmt.Println(v)
case <-time.After(2 * time.Second):
    fmt.Println("超时")
}
```

---

## 七、常见陷阱

| 陷阱 | 说明 | 规避 |
|------|------|------|
| **goroutine 泄漏** | 发送方永远等不到接收方 | 用 `ctx.Done()` 或 buffered channel 兜底 |
| **死锁** | 主 goroutine 无缓冲通道自己发自己收 | 发送/接收必须在不同 goroutine |
| **向 nil 通道收发** | 永久阻塞 | 明确初始化 |
| **重复 close / 向已关闭发送** | panic | 只让发送方 close 一次，用 `sync.Once` 或统一关闭点 |
| **谁 close** | 接收方不应 close | **发送方负责关闭**，且只在确知没有更多数据时 |
| **range 不退出** | 忘记 close | 发送完成后 `defer close(ch)` |

**nil 通道的妙用**：在 `select` 里禁用某个 case：

```go
var ch chan int // nil
select {
case v := <-ch:  // 永远阻塞，相当于这个 case 被禁用
case <-ctx.Done():
}
```

---

## 八、底层一句话总结

- **无缓冲**：同步会合点，**发送和接收直接交接**，没有存储。
- **有缓冲**：底层**环形缓冲区 + FIFO**，本质上是一个**并发安全的队列**，但额外带有阻塞、`select`、`close`、方向类型等语言级语义。
- 阻塞/唤醒由 **runtime 调度器**管理，你不需要手动加锁。

---

## 九、练习建议（对应你的 T0 清单）

1. 手写**生成器 + 可取消**（结合 context）。
2. 实现**扇入扇出**和 **worker pool**。
3. 用 `select` + `time.After` 实现**超时**。
4. 故意制造 **goroutine 泄漏**，再用 `pprof`/`goleak` 排查。
5. 对比**无缓冲 vs 有缓冲**在阻塞行为上的差异。
6. 理解 **nil channel 在 select 中禁用 case** 的技巧。

channel 的语法不复杂，难点在**并发模式的设计**和**泄漏/死锁的排查**，建议每个模式都手写一遍并跑测试验证。

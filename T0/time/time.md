# time

`time` 包是 Go 标准库中用于**测量和显示时间**的核心包。它的 API 设计精妙但细节很多，下面按重要性和使用频率帮你梳理。

---

## 一、两个核心类型

整个包围绕两个类型展开：

| 类型 | 本质 | 用途 |
| ------ | ------ | ------ |
| `time.Time` | 一个**时间点**（纳秒精度） | 表示"什么时候" |
| `time.Duration` | `int64` 纳秒计数 | 表示"多长时间" |

```go
var t time.Time       // 时间点
var d time.Duration   // 时长，如 3 * time.Second
```

`Duration` 约能表示 ±290 年，超过会截断到最大/最小值。

---

## 二、创建时间：`Now` / `Date` / `Unix`

```go
t1 := time.Now()                                    // 当前时间（带单调时钟）
t2 := time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC) // 指定年月日时分秒
t3 := time.Unix(1257894000, 0)                      // Unix 秒
t4 := time.UnixMilli(1257894000000)                 // 毫秒（Go 1.17+）
t5 := time.UnixMicro(1257894000000000)              // 微秒（Go 1.17+）
```

`Date` 的月/日等参数**允许越界并自动归一化**：`Date(2009, 10, 32, ...)` 会变成 11 月 1 日。

---

## 三、最重要的设计：单调时钟（Monotonic Clock）

这是 `time` 包最容易被忽视、但面试和 bug 排查中最重要的点。

操作系统提供两种时钟：

- **wall clock（墙上时钟）**：告诉你"现在几点"，会被 NTP 同步、手动改时间而**跳变**；
- **monotonic clock（单调时钟）**：只增不减，用于**测量流逝时间**。

`time.Now()` 返回的 `Time` **同时包含两者**。规则是：

- **报时类操作**（Format、Date 等）用 wall clock；
- **比较和相减**（`Sub`、`Before`、`After`、`Equal`、`Compare`）优先用 monotonic clock。

所以这段代码**永远得到约 20ms 的正数**，即使中途系统时间被改：

```go
start := time.Now()
... 耗时 20ms 的操作 ...
elapsed := time.Since(start)  // 稳，不受改时间影响
```

**关键细节：**

1. **哪些操作会剥掉 monotonic 读数**：`AddDate`、`Round`、`Truncate`、`In`、`Local`、`UTC` 都会剥离（因为它们是对"墙上时间"的运算）。`Add` 会**保留**。
2. **规范剥离方式**：`t = t.Round(0)`。
3. **序列化会丢失**：`MarshalJSON`、`MarshalText`、`GobEncode` 等都不带 monotonic 读数；反序列化/`Parse`/`Date`/`Unix` 创建的时间**没有** monotonic 读数。
4. **`==` 陷阱**：Go 的 `==` 比较的不只是时间点，还包括 **Location 和 monotonic 读数**。所以两个"同一时刻"的 `Time` 用 `==` 可能不等：

```go
t1 := time.Now()
t2 := t1.Round(0)        // 剥掉 monotonic
t1 == t2                 // ❌ false（monotonic 不同）
t1.Equal(t2)             // ✅ true（只比较时间点）
```

**结论：永远用 `t.Equal(u)` 而不是 `t == u`；不要把 `Time` 直接当 map key。** 如果非要当 key，先统一 `t.UTC().Round(0)`。

---

## 四、时间运算

### 1. 加减

```go
t.Add(d)                  // 时间点 + 时长（保留 monotonic）
t.AddDate(years, months, days)  // 按日历加年/月/日（剥离 monotonic）
t.Sub(u)                  // 两个时间点相减 → Duration
```

`AddDate` 的坑：**"一天"不一定是 24 小时**，夏令时切换日可能是 23 或 25 小时。它按 `Location` 的日历计算：

```go
// 苏黎世 2023-03-26 夏令时开始，这天只有 23 小时
startZurich.AddDate(0, 0, 1)  // 仍是次日 12:00，但绝对时长是 23h
```

### 2. 时长转换与格式化

```go
d := 90 * time.Minute
d.Hours()        // 1.5（float64）
d.Minutes()      // 90（float64）
d.Seconds()      // 5400（float64）
d.Milliseconds() // 5400000（int64）
d.Nanoseconds()  // int64
d.String()       // "1h30m0s"
```

**换算技巧**（文档明确给出）：

```go
int64(d / time.Millisecond)      // 算"包含多少个单位"
time.Duration(n) * time.Second   // 整数转 Duration
```

`Round` / `Truncate` 按 `Duration` 取整：

```go
d.Round(time.Second)     // 四舍五入到秒
d.Truncate(time.Minute)  // 向下截断到分钟
```

---

## 五、格式化与解析：Layout 魔法

Go 不用 `%Y-%m-%d` 那种占位符，而是用一个**参考时间**做模板：

> **参考时间：`Mon Jan 2 15:04:05 MST 2006`**（即 `01/02 03:04:05PM '06 -0700`）

你把"参考时间写成你想要的样子"，`Format`/`Parse` 就照这个模式套用。

```go
t.Format("2006-01-02 15:04:05")  // "2009-11-10 23:00:00"
t.Format(time.RFC3339)           // "2009-11-10T23:00:00Z"
t.Format(time.Kitchen)           // "11:00PM"
```

常用常量：`RFC3339`、`RFC3339Nano`、`DateTime`、`DateOnly`、`TimeOnly`、`Stamp` 系列。

**解析：**

```go
t, err := time.Parse(time.RFC3339, "2009-11-10T23:00:00Z")   // 无时区信息按 UTC
t, err := time.ParseInLocation("2006-01-02", "2012-07-09", loc) // 按指定时区
d, err := time.ParseDuration("2h45m")  // 解析时长字符串
```

**易错点：**

- `Parse` 缺时区信息时按 **UTC**；要按本地/指定时区用 `ParseInLocation`。
- 解析 `"MST"` 这种时区缩写时，未知缩写会被记录为"零偏移的伪造时区"，**建议用数字偏移或 `ParseInLocation`**。
- 两位年份 `06`：`>= 69` 视为 19xx，`< 69` 视为 20xx。
- 闰秒（第 60 秒）**无法解析**。

---

## 六、时区：`Location`

```go
time.UTC            // UTC
time.Local          // 系统本地时区
time.FixedZone("CST", 8*3600)   // 固定偏移 +8
time.LoadLocation("America/New_York")  // 加载 IANA 时区
```

- `t.In(loc)` / `t.UTC()` / `t.Local()` 只改变**显示时区**，不改变实际时间点。
- 序列化 `Time`（JSON 等）**只存偏移，不存时区名**，会丢失夏令时信息。
- 想内嵌时区数据库（避免依赖系统 tzdata）：`import _ "time/tzdata"`。

---

## 七、定时器与时钟：Timer / Ticker

### 1. `time.Sleep(d)`

暂停当前 goroutine 至少 d（`d <= 0` 立即返回）。

### 2. `Timer`（一次性）

```go
timer := time.NewTimer(2 * time.Second)
defer timer.Stop()
select {
case <-timer.C:      // 2 秒后触发
case <-ctx.Done():
}
```

- `After(d)` 等价于 `NewTimer(d).C`，一行搞定超时。
- `AfterFunc(d, f)`：到点后在**自己的 goroutine** 里执行 `f`，可 `Stop` 取消。

### 3. `Ticker`（周期性）

```go
ticker := time.NewTicker(1 * time.Second)
defer ticker.Stop()
for {
    select {
    case <-ticker.C:
        // 每秒执行
    case <-ctx.Done():
        return
    }
}
```

- `Tick(d)` 是 `NewTicker(d).C` 的便捷封装，`d <= 0` 返回 nil。
- 消费慢时 Ticker 会**丢 tick 或调整间隔**来追赶。

### 4. Go 1.23 的重要变化

| 变化 | 影响 |
|------|------|
| GC 能回收未停止的 Timer/Ticker | 不再必须 `defer Stop()` 防泄漏，但想**主动停止**仍要调 |
| Timer 的 C 改为**无缓冲** | `Stop`/`Reset` 后**不会**收到过期值，无需再手动 drain |

`Reset` 的语义也变清晰：Go 1.23 起 `Reset` 后保证不会收到旧设置的值。

---

## 八、常用比较与判断

```go
t.Before(u) / t.After(u) / t.Equal(u)   // 比较（优先 monotonic）
t.Compare(u)                            // 三向比较，-1/0/+1（Go 1.20+）
t.IsZero()                              // 是否是零值（公元 1 年 1 月 1 日）
t.IsDST()                               // 是否夏令时（Go 1.17+）
```

---

## 九、获取时间各分量

```go
t.Year() / t.Month() / t.Day()
t.Hour() / t.Minute() / t.Second() / t.Nanosecond()
t.Weekday()
t.YearDay()
t.ISOWeek()      // ISO 8601 年 + 周数
t.Clock()        // hour, min, sec
t.Date()         // year, Month, day
t.Zone()         // 时区名, 偏移秒
t.ZoneBounds()   // 当前时区的起止时间（Go 1.19+）
```

---

## 十、序列化

```go
t.MarshalJSON()   // RFC3339 字符串（JSON 默认走它）
t.MarshalText()   // 同 AppendText，RFC3339 + 亚秒
t.MarshalBinary() // 二进制
```

**注意**：JSON 序列化用 RFC3339，且**不包含 monotonic 读数**；`Time` 作为 struct 字段直接 `json.Marshal` 即可。

---

## 十一、和你学习清单的对应

在你的 T0 清单里，`time` 这一项的核心练习点：

| 练习 | 涉及 API |
| ------ | --------- |
| 时间格式化/解析 | `Format`、`Parse`、`ParseInLocation`、layout 常量 |
| 时长计算 | `Duration`、`Sub`、`Add`、`Since`、`Until`、`ParseDuration` |
| Timer/Ticker | `NewTimer`、`After`、`AfterFunc`、`NewTicker`、`Tick`、`Stop`、`Reset` |
| 与 context 配合超时 | `context.WithTimeout` + `<-ctx.Done()`，对比 `time.After` |
| 单调时钟陷阱 | `t == u` vs `t.Equal(u)`，`t.Round(0)` 剥离 |
| 时区 | `LoadLocation`、`In`、`FixedZone` |

---

## 十二、最容易踩的坑（速查）

1. **`==` 比较 `Time`** → 用 `Equal`。
2. **忘了 `Location`** → 跨时区比较前先 `UTC()`。
3. **`AddDate` 的"天"不等于 24h** → 夏令时。
4. **`Parse` 默认 UTC** → 要本地时区用 `ParseInLocation`。
5. **`UnixNano()` 在 1678–2262 年之外未定义** → 零值 `Time` 调它结果未定义。
6. **`Duration` 溢出** → ±290 年，`Sub` 会截断到最大/最小值。
7. **旧版本 Timer 泄漏** → Go 1.23 前要 `Stop`，之后 GC 能回收。

---

## 一句话总结

`time` 包 = **`Time`（时间点，含 wall + monotonic 双时钟）+ `Duration`（时长）**，核心能力是**创建、运算、格式化/解析、时区转换、定时器**；最需要记住的设计是**比较用 `Equal` 不用 `==`**、**layout 用参考时间 `2006-01-02 15:04:05`**、**`AddDate` 按日历而非固定 24h**。

`bytes` 和 `strings` 是 Go 标准库中一对高度对称的包：**`strings` 操作不可变的 `string`，`bytes` 操作可变的 `[]byte`**。函数名、语义、返回值结构几乎一一对应，但底层类型和可变性带来了一系列实际差异。

---

## 一、核心区别：类型与可变性

| | `strings` | `bytes` |
| --- | --- | --- |
| 操作对象 | `string`（不可变字节序列） | `[]byte`（可变字节切片） |
| 能否原地修改 | 不能，所有“修改”都返回新字符串 | 能，切片可原地改元素 |
| 返回值 | 多数返回 `string` | 多数返回 `[]byte`，且常是**原切片的子切片** |
| 切片语义 | 子串共享底层数组，但不可写 | 子切片共享底层数组，**可写，会互相影响** |

这是最根本的差异：`strings.Trim(s, " ")` 返回新字符串；`bytes.Trim(b, " ")` 返回 `b` 的子切片，改它会影响原 `b`。

---

## 二、函数对应关系

两个包的函数几乎一一对应：

| 功能 | `strings` | `bytes` |
| --- | --- | --- |
| 判断包含 | `Contains` | `Contains` |
| 前后缀 | `HasPrefix` / `HasSuffix` | `HasPrefix` / `HasSuffix` |
| 查找 | `Index` / `IndexByte` | `Index` / `IndexByte` |
| 切分 | `Split` / `Fields` / `Cut` | `Split` / `Fields` / `Cut` |
| 裁剪 | `Trim` / `TrimSpace` | `Trim` / `TrimSpace` |
| 替换 | `ReplaceAll` | `ReplaceAll` |
| 大小写 | `ToLower` / `ToUpper` | `ToLower` / `ToUpper` |
| 拼接 | `Join([]string, sep)` | `Join([][]byte, sep)` |
| 迭代器 | `SplitSeq` / `Lines` | `SplitSeq` / `Lines` |

差异主要在参数和返回类型：`strings.Join` 接收 `[]string`，`bytes.Join` 接收 `[][]byte`；`strings.Split` 返回 `[]string`，`bytes.Split` 返回 `[][]byte`。

---

## 三、各自独有的能力

### `strings` 独有

- **`Builder`**：高效构建字符串，零值可用，`WriteString` 追加，`String()` 取出。这是 Go 里循环拼字符串的标准工具。
- **`Reader`**：从字符串读取，实现 `io.Reader` 等接口，比 `bytes.NewBufferString` 更轻量、只读。

### `bytes` 独有

- **`Buffer`**：**可读可写**的可变字节缓冲区，零值可用，实现 `io.Reader`、`io.Writer` 等。这是 `strings.Builder` 没有的“读写双向”能力。
- **`Reader`**：从 `[]byte` 读取，**只读但支持 `Seek`**；`strings.Reader` 也支持 `Seek`，但 `bytes.Reader` 还实现 `io.ReaderAt`，可从任意偏移读。
- **`Runes`**：把 `[]byte` 解码为 `[]rune`。
- **`Clone`**：复制字节切片，`Clone(nil)` 返回 `nil`。

关键区别：**`bytes.Buffer` 可读可写，`strings.Builder` 只写不可读**（`Builder` 没有 `Read` 方法）。需要“先写后读”的缓冲区用 `bytes.Buffer`；只需要拼字符串用 `strings.Builder`。

---

## 四、性能与分配

- **`string` 不可变**：`strings` 的“修改”必然分配新字符串，但换来的是可以安全共享、作为 map 键、并发只读无需加锁。
- **`[]byte` 可变**：`bytes` 的切分、裁剪常返回子切片，**不复制**，省分配；代价是子切片与原切片共享底层数组，长期持有小片段会拖住大数组，需要 `Clone` 切断。
- **转换有成本**：`[]byte(s)` 和 `string(b)` 都会复制（编译器对某些临时场景有优化，但不能依赖）。频繁在 `string` 和 `[]byte` 之间来回转会抵消各自优势。

---

## 五、怎么选

**用 `strings` 的场景**

- 处理文本、配置、日志、HTTP 头等只读或少量拼接的字符串；
- 需要把字符串作为 map 键；
- 需要并发安全地只读共享；
- 循环拼字符串用 `strings.Builder`。

**用 `bytes` 的场景**

- 处理二进制数据、网络包、文件内容、序列化结果；
- 需要原地修改字节、需要可变缓冲区；
- 需要“先写后读”的 `bytes.Buffer`；
- 需要 `io.ReaderAt` 从任意偏移读取；
- 高频切分且希望返回子切片、避免复制。

**典型配合**：读网络/文件得到 `[]byte`，用 `bytes` 包切分解析；需要作为字符串展示或当 map 键时再 `string(b)` 转换一次，而不是反复转。

---

## 六、一个具体对比

```go
s := "a,b,c"
parts := strings.Split(s, ",")   // []string，每个元素是新字符串头，但共享 s 的底层字节
// parts[0] = "x" 不合法，string 不可变

b := []byte("a,b,c")
subs := bytes.Split(b, ",")      // [][]byte，每个元素是 b 的子切片
subs[0][0] = 'x'                 // 合法，b 变成 "x,b,c"，subs[0] 也跟着变
```

同一个操作，`strings` 返回不可变结果，`bytes` 返回可写子切片——这就是两个包最本质的分野。

---

一句话总结：**`strings` 面向不可变文本，安全、可共享、适合当键，拼字符串用 `Builder`；`bytes` 面向可变字节，切分不复制、可原地改、有可读写的 `Buffer` 和可 seek 的 `Reader`。函数名基本对称，选哪个取决于你手里是 `string` 还是 `[]byte`，以及需不需要可变性和零复制切分。**

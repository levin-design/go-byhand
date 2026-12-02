`bytes` 包用于**操作字节切片（`[]byte`）**，可以看作 `strings` 包在字节切片上的对应版本。核心结论是：**凡是 `strings` 对字符串做的事，`bytes` 几乎都有对应函数对 `[]byte` 做一遍，再加上可读写的 `Buffer` 和只读可 seek 的 `Reader` 两个类型。**

---

## 一、包级常量与变量

- **`MinRead = 512`**：`Buffer.ReadFrom` 传给 `Read` 的最小缓冲区大小；只要缓冲区在容纳 `r` 内容之外还有至少 `MinRead` 字节，`ReadFrom` 就不会扩容。
- **`ErrTooLarge`**：缓冲区内存无法分配时，`Buffer` 相关操作会以它 panic。

---

## 二、函数：与 `strings` 一一对应

### 比较与判断

- `Equal(a, b)`：长度相同且字节相同即相等，`nil` 等价于空切片。
- `Compare(a, b)`：字典序三路比较，返回 `0`、`-1`、`+1`。
- `EqualFold(s, t)`：按 Unicode 简单大小写折叠判断相等。
- `Contains` / `ContainsAny` / `ContainsRune` / `ContainsFunc`：判断子切片、任意字符、某个 rune、满足条件的 rune 是否存在。
- `HasPrefix` / `HasSuffix`：判断前后缀。

### 查找

- `Index` / `IndexAny` / `IndexByte` / `IndexRune` / `IndexFunc`：首次出现位置，找不到返回 `-1`。
- `LastIndex` / `LastIndexAny` / `LastIndexByte` / `LastIndexFunc`：最后一次出现位置。
- `IndexRune` 在 `r == utf8.RuneError` 时返回第一个非法 UTF-8 字节序列的位置。

### 切分与裁剪

- `Cut` / `CutLast` / `CutPrefix` / `CutSuffix`：围绕首个/最后一个分隔符或前后缀切分，返回 `before`、`after`、`found`。**返回的是原切片的子切片，不是副本**。
- `Split` / `SplitN` / `SplitAfter` / `SplitAfterN`：按分隔符切分为 `[][]byte`；`n` 语义同 `strings`（`n>0` 最多 n 个，`n==0` 返回 nil，`n<0` 全部）。
- `SplitSeq` / `SplitAfterSeq` / `FieldsSeq` / `FieldsFuncSeq`（Go 1.24）：迭代器版本，不构造 `[][]byte`。
- `Fields` / `FieldsFunc`：按空白或自定义条件切分，丢弃首尾连续分隔符，每个元素非空。
- `Trim` / `TrimLeft` / `TrimRight` / `TrimFunc` / `TrimSpace` / `TrimPrefix` / `TrimSuffix`：去除首尾字符、空白或前后缀。

### 替换与映射

- `Replace` / `ReplaceAll`：替换前 n 个或全部非重叠匹配。
- `Map`：对每个 UTF-8 码点应用映射函数，返回负值则删除该字符。
- `Repeat`：重复字节切片；`count` 为负或长度溢出会 panic。

### 大小写

- `ToLower` / `ToUpper` / `ToTitle`：按 Unicode 规则转换，返回新切片。
- `ToLowerSpecial` / `ToUpperSpecial` / `ToTitleSpecial`：使用指定特殊大小写规则。
- `Title` 已弃用，词边界处理不好 Unicode 标点，建议用 `golang.org/x/text/cases`。

### 其他

- `Count(s, sep)`：统计非重叠出现次数；`sep` 为空时返回 `1 + UTF-8 码点数`。
- `Join(s [][]byte, sep []byte)`：用分隔符连接。
- `Runes(s)`：把 `[]byte` 解码为 `[]rune`。
- `Clone(b)`（Go 1.20）：返回 `b[:len(b)]` 的副本，`Clone(nil)` 返回 `nil`。
- `ToValidUTF8(s, replacement)`：把非法 UTF-8 字节序列替换为 `replacement`。
- `Lines(s)`（Go 1.24）：返回按换行分割的迭代器，产出的行**包含行尾换行符**；空切片不产出任何行；末行无换行则不含换行。

---

## 三、类型：`Buffer`

`Buffer` 是**可变大小的字节缓冲区**，零值即可用，同时实现读和写。主要方法：

**写入**

- `Write` / `WriteByte` / `WriteRune` / `WriteString`：追加数据，必要时扩容；过大时 panic `ErrTooLarge`。
- `ReadFrom(r io.Reader)`：从 `r` 读到 EOF 并追加，返回读取字节数；过大时 panic。
- `Grow(n)`：保证还能再写 n 字节而不扩容；`n` 为负 panic。

**读取**

- `Read` / `ReadByte` / `ReadRune` / `ReadBytes(delim)` / `ReadString(delim)`：从缓冲区读；`ReadRune` 遇到非法 UTF-8 会消耗一个字节并返回 `U+FFFD`。
- `Next(n)`：返回接下来 n 字节并前进；不足 n 则返回全部。
- `Peek(n)`（Go 1.26）：返回接下来 n 字节但不前进；不足 n 时同时返回 `io.EOF`。
- `UnreadByte` / `UnreadRune`：回退上一次读取。

**查看与状态**

- `Bytes()`：返回未读部分的切片，**只在下次修改前有效，且别名底层内容**。
- `String()`：返回未读部分字符串；`nil` 指针返回 `"<nil>"`。构建字符串更高效的方式是 `strings.Builder`。
- `Len()`：未读字节数；`Cap()`：底层切片容量；`Available()`：未使用字节数。
- `AvailableBuffer()`（Go 1.21）：返回容量为 `Available()` 的空缓冲区，供紧接着的 `Write` 使用，只在下次写前有效。
- `Reset()`：清空但保留底层存储，等价于 `Truncate(0)`。
- `Truncate(n)`：只保留前 n 个未读字节，保留存储；`n` 为负或超长 panic。
- `WriteTo(w io.Writer)`：把数据写到 `w` 直到排空或出错。

**构造**

- `NewBuffer(buf []byte)`：用 `buf` 初始化，**接管所有权**，调用后不应再使用 `buf`。
- `NewBufferString(s string)`：用字符串初始化，用于读已有字符串。
- 多数情况直接 `var b bytes.Buffer` 或 `new(bytes.Buffer)` 即可。

---

## 四、类型：`Reader`

`Reader` 是**只读、支持 seek** 的字节切片读取器，实现 `io.Reader`、`io.ReaderAt`、`io.WriterTo`、`io.Seeker`、`io.ByteScanner`、`io.RuneScanner`。零值相当于空切片 Reader。

- `NewReader(b []byte)`：从 `b` 读取。
- `Len()`：未读字节数。
- `Read`：实现 `io.Reader`。
- `Seek`：实现 `io.Seeker`。
- `Reset(b)`（Go 1.7）：重置为从 `b` 读取。
- `Size()`（Go 1.5）：底层切片原始长度，不受除 `Reset` 外的方法影响。

与 `Buffer` 的区别：`Reader` **只读、可 seek**；`Buffer` **可读可写、不可 seek**。

---

## 五、使用要点

1. **`bytes` 与 `strings` 高度对称**：需要 `[]byte` 版本时优先想到 `bytes`，函数名和语义基本一致。
2. **`Cut` 系列返回子切片而非副本**，长期持有小片段时会拖住原底层数组，必要时用 `Clone`。
3. **`Buffer` 的 `Bytes()` 和 `AvailableBuffer()` 返回的切片只在下次修改前有效**，不要长期持有。
4. **`Buffer.String()` 适合一次性取出结果**；高频构建字符串仍推荐 `strings.Builder`，文档也明确指向它。
5. **`NewBuffer` 会接管传入切片的所有权**，调用后不要再使用原切片；只想设初始容量时，传长度 0、容量为目标值的切片。
6. **`Split` 保留空元素，`Fields` 丢弃首尾空白且不产生空元素**，与 `strings` 行为一致。
7. **Go 1.24 起有 `*Seq` 迭代器**，只遍历时用它们避免构造 `[][]byte`。

---

一句话总结：**`bytes` 是 `[]byte` 版的 `strings`——比较、查找、切分、裁剪、替换、大小写、迭代器一应俱全，外加可读写的 `Buffer` 和只读可 seek 的 `Reader`；注意子切片别名、`Buffer` 切片的有效期和 `NewBuffer` 的所有权转移。**

# strings

## JOEL ON SOFTWARE

stackflow的前CEO对于字符编码的讲解，他阐述了**字符是抽象码点，字节是编码结果；不知道编码的字符串，等于没有意义的数据**。

[JOEL sworn if you don't know the basics of characters,characdter sets,encodings,and Unicode, he will punish you by making you peel onions for 6 months in a submarine.](https://www.joelonsoftware.com/2003/10/08/the-absolute-minimum-every-software-developer-absolutely-positively-must-know-about-unicode-and-character-sets-no-excuses/)

## Go中的Strings、bytes、runnes、characters

这篇文章来自Rob Pike 在 2013 年写的经典文章 《Strings, bytes, runes and characters in Go，
回答一个困惑：**“为什么我索引 Go 字符串的第 n 个位置，得到的不是第 n 个字符？”**

### 结论

Go 中的字符串**本质上是只读的字节切片**，它可以包含任意字节，**不保证**一定是 Unicode、UTF-8 或任何预定义格式的文本。因此，对字符串进行索引（`s[i]`）得到的是**字节（byte）**，而不是字符。

### 文章要点

**1. 字符串是什么？**
在 Go 中，字符串在效果上就是一个只读的 `[]byte`。你可以把它想象成一堆字节的集合。文章用一个包含非 ASCII 字节的例子说明，直接打印这种字符串会出现乱码，但通过 `%x` 或 `%+q` 格式化输出，就能看清它底层的字节真相。

**2. UTF-8 与字符串字面量**
Go 的**源代码本身被定义为 UTF-8 文本**。这意味着，当你写下一个字符串字面量（比如 `` `⌘` ``）时，源文件里存储的就是这个符号的 UTF-8 字节序列（`e2 8c 98`）。所以，只要字符串字面量里没有故意写字节级的转义符（如 `\xNN`），它天然就是合法的 UTF-8 数据。但要注意，字符串**变量**本身仍然可以容纳任意字节。

**3. 码点、字符与 Rune**

* **码点（Code Point）**：Unicode 标准用“码点”来指代一个具体的值，比如 `U+2318` 代表符号 ⌘。
* **字符（Character）的歧义**：一个“字符”可能由多个码点组合而成。例如，字母 `à` 可以是单个码点 `U+00E0`，也可以由 `a` (`U+0061`) 加上组合重音符 (`U+0300`) 来表示。因此，在计算机里定义“字符”很模糊。
* **Rune**：为了避免歧义，Go 引入了 `rune`，它是 `int32` 的别名，用来明确表示一个 **Unicode 码点**。

**4. 如何正确遍历字符？**
因为字符串是字节，用 `for i := 0; i < len(s); i++` 循环拿到的是字节。如果想按 Unicode 码点（rune）来遍历，应该使用 **`for range` 循环**。`for range` 会自动解码 UTF-8，每次迭代返回当前 rune 的**起始字节位置**和 **rune 值**本身。

### 总结

**Go 字符串 = 只读字节切片**。索引得到字节，`for range` 得到 rune。写代码时心里要清楚你在操作的是**字节**还是**Unicode 码点**，两者不能混为一谈。

## Golang STD `strings` 包主要实现了对`UTF-8`的字符串的操作

Golang标准库`strings`接口文档没有任何的常量和变量，他主要阐述了各种操作字符串的函数。

### 函数分类速览

**1. 查找与判断**

* `Contains` / `ContainsAny` / `ContainsRune` / `ContainsFunc`：判断子串、任意字符、某个 rune 或满足条件的 rune 是否存在。
* `HasPrefix` / `HasSuffix`：判断前缀、后缀。
* `Index` / `IndexAny` / `IndexByte` / `IndexRune` / `IndexFunc`：返回首次出现的位置，找不到返回 `-1`。
* `LastIndex` / `LastIndexAny` / `LastIndexByte` / `LastIndexFunc`：返回最后一次出现的位置。

**2. 比较**

* `Compare(a, b)`：字典序三路比较，返回 `0`、`-1`、`+1`。文档提醒：通常直接用 `==`、`<`、`>` 更清晰也更快，只有在需要三路比较（如 `slices.SortFunc`）时才用 `Compare`。
* `EqualFold`：按 Unicode 简单大小写折叠判断是否相等，比普通大小写不敏感更通用。

**3. 切分与裁剪**

* `Cut` / `CutLast` / `CutPrefix` / `CutSuffix`：围绕首个/最后一个分隔符或前后缀切分，返回 `before`、`after` 和 `found`。
* `Split` / `SplitN` / `SplitAfter` / `SplitAfterN`：按分隔符切分为切片；`N` 控制返回数量（`n>0` 最多 n 个，`n==0` 返回 nil，`n<0` 全部）。
* `SplitSeq` / `SplitAfterSeq` / `FieldsSeq` / `FieldsFuncSeq`：Go 1.24 新增的**迭代器版本**，不构造切片，按需产出子串。
* `Fields` / `FieldsFunc`：按空白或自定义条件切分，丢弃首尾连续分隔符，返回的每个元素都非空。
* `Trim` / `TrimLeft` / `TrimRight` / `TrimFunc` / `TrimSpace` / `TrimPrefix` / `TrimSuffix`：去除首尾字符、空白或指定前后缀。

**4. 替换与映射**

* `Replace` / `ReplaceAll`：替换前 n 个或全部非重叠匹配。
* `Map`：对每个字符应用映射函数，返回负值则删除该字符。
* `Replacer`（类型）：`NewReplacer(oldnew ...string)` 创建可并发安全使用的多组替换器，提供 `Replace` 和 `WriteString`。

**5. 大小写转换**

* `ToLower` / `ToUpper` / `ToTitle`：按 Unicode 规则转换大小写。
* `ToLowerSpecial` / `ToUpperSpecial` / `ToTitleSpecial`：使用指定 `unicode.CaseRange` 的特殊大小写规则。
* `Title` 已弃用，因其词边界规则不能正确处理 Unicode 标点，建议改用 `golang.org/x/text/cases`。

**6. 构建与拼接**

* `Join`：用分隔符连接字符串切片。
* `Repeat`：重复字符串；`count` 为负或长度溢出会 panic。
* `Builder`（类型，Go 1.10）：高效构建字符串，最小化内存复制，零值可用，不可复制非零 Builder。提供 `Write`、`WriteByte`、`WriteRune`、`WriteString`、`Grow`、`Len`、`Cap`、`Reset`、`String`。
* `Clone`（Go 1.18）：返回字符串的全新副本，适合只保留大字符串的一小段子串时减少内存占用；空字符串不分配。文档强调应少用，仅在性能分析表明需要时使用。

**7. 其他工具**

* `Count`：统计非重叠子串出现次数；`substr` 为空时返回 `1 + Unicode 码点数`。
* `ToValidUTF8`：把无效 UTF-8 字节序列替换为指定替换串。
* `Lines`（Go 1.24）：返回按换行分割的迭代器，产出的行**包含行尾换行符**；字符串为空则不产出任何行；最后一行若无换行则不含换行。
* `Reader`（类型）：实现 `io.Reader`、`io.ReaderAt`、`io.ByteReader`、`io.ByteScanner`、`io.RuneReader`、`io.RuneScanner`、`io.Seeker`、`io.WriterTo`，从字符串读取，零值相当于空字符串 Reader。提供 `NewReader`、`Len`、`Read`、`Reset`、`Seek`、`Size`。

### 总结

`strings` 包**没有导出任何常量或变量**，全部能力由函数和 `Builder`、`Reader`、`Replacer` 三个类型提供；它围绕 UTF-8 字符串的查找、比较、切分、裁剪、替换、大小写转换和高效构建展开，Go 1.24 起还补充了多个基于迭代器、不构造切片的 `*Seq` 函数。

好的，下面按两种视角帮你筛选 `strings` 包里最值得记住的函数。

---

# 记忆

## 一、日常最常用

**判断与查找**

* `Contains(s, substr)`、`HasPrefix`、`HasSuffix`：最常见的三种判断。
* `Index(s, substr)`：找位置，找不到返回 `-1`。
* `Count(s, substr)`：统计出现次数。

**切分**

* `Split(s, sep)`：按分隔符切分，返回 `[]string`。
* `Fields(s)`：按任意空白切分，自动丢弃首尾空白，比 `Split(s, " ")` 更稳。
* `Cut(s, sep)`：只关心“第一个分隔符前后是什么”时用它，一次返回 `before, after, found`，比 `Split` + 索引更清晰。

**裁剪**

* `TrimSpace(s)`：去首尾空白，最常用。
* `TrimPrefix` / `TrimSuffix`：去指定前后缀。
* `Trim(s, cutset)`：去首尾指定字符集合。

**替换与拼接**

* `ReplaceAll(s, old, new)`：全部替换。
* `Join(elems, sep)`：拼接切片。
* `Repeat(s, n)`：重复。

**大小写**

* `ToLower` / `ToUpper`：常规转换。
* `EqualFold(a, b)`：大小写不敏感比较，比 `ToLower(a) == ToLower(b)` 更正确、更省分配。

**构建**

* `Builder`：循环拼接字符串时的标准选择，避免 `+=` 的反复分配。典型用法：

  ```go
  var b strings.Builder
  for _, s := range parts { b.WriteString(s) }
  result := b.String()
  ```

**其他**

* `Compare(a, b)`：只在需要三路比较（如排序回调）时用；普通比较直接用 `==`、`<`。
* `Clone(s)`：只在“大字符串里只留一小段、想释放大字符串内存”时用，平时别用。

---

## 二、性能敏感场景

**优先用迭代器版本，避免构造切片**
Go 1.24 起新增：

* `SplitSeq` / `SplitAfterSeq`：替代 `Split` / `SplitAfter`，边遍历边产出，不分配 `[]string`。
* `FieldsSeq` / `FieldsFuncSeq`：替代 `Fields` / `FieldsFunc`。
* `Lines`：按行遍历，适合逐行处理大文本。

典型写法：

```go
for part := range strings.SplitSeq(s, ",") {
    // 处理 part，不产生切片
}
```

**优先用字节级函数**

* `IndexByte(s, c)`：找单个字节，比 `Index(s, string(c))` 快，且不分配。
* `LastIndexByte`：同理。

**需要多组固定替换时用 `Replacer`**

* `NewReplacer(old1, new1, old2, new2, ...)` 一次构建，多次 `Replace`，比反复 `ReplaceAll` 高效，且**并发安全**。

**需要重复拼接时用 `Builder` 并预分配**

* `b.Grow(n)` 预估容量，减少扩容。
* `b.Len()`、`b.Cap()` 可用于监控。

**只保留大字符串的一小段时用 `Clone`**

* 子串会共享底层数组，导致整个大字符串无法释放；`Clone` 复制出独立小字符串，可显著降内存。但文档明确说“应少用，只在 profiling 表明需要时用”。

**避免不必要的转换**

* 不要为了比较而 `[]byte(s)` 或 `[]rune(s)`；`strings` 包函数本身就是按 UTF-8 字节处理的。
* 大小写不敏感比较用 `EqualFold`，不要先 `ToLower` 再比较（会多一次分配）。

---

## 三、容易踩坑的点

* `Split(s, "")` 会在**每个 UTF-8 序列之后**切分，不是按“字符”切分。
* `Split` 和 `Fields` 行为不同：`Split` 保留空串，`Fields` 丢弃首尾空白且不产生空元素。
* `Count(s, "")` 返回 `1 + Unicode 码点数`，不是 0。
* `Cut` 找不到分隔符时返回 `s, "", false`，不会 panic，适合替代“先 `Index` 再切片”的写法。
* `Title` 已弃用，词边界处理不好 Unicode 标点，需要标题化时用 `golang.org/x/text/cases`。
* `Builder` 不可复制非零值；需要传递时用指针。

---

一句话记忆版：**判断用 `Contains`/`HasPrefix`，切分用 `Split`/`Fields`/`Cut`，裁剪用 `TrimSpace`/`TrimPrefix`，替换用 `ReplaceAll`，拼接用 `Builder`/`Join`，比较用 `EqualFold`，大文本遍历用 `*Seq` 迭代器，字节查找用 `IndexByte`。**

# 练习

用一个具体场景检验：

给你一个可能很大的文本，按行处理，每行按逗号切分，过滤空字段，统计某个前缀出现的次数，最后拼一个报告。

中级后端应该能：

用 strings.Lines 或 bufio.Scanner 逐行，不一次性 Split(s, "\n")；

用 strings.SplitSeq 或 Split 切字段，知道前者不分配切片；

用 Fields 或手动判空过滤空字段，知道 Split 会保留空串；

用 HasPrefix + Count 或遍历统计；

用 Builder 拼报告，知道循环里 += 不行；

知道大字符串子串要用 Clone 避免拖住整个底层数组。

能独立写出上面这段、并解释每个选择的原因，就算达到中级后端对 Go 字符串的熟练度了。

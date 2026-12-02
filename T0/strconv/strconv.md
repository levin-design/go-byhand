`strconv` 包用于在基本数据类型和它们的字符串表示之间做转换。核心可以概括为：**数值解析用 `Parse*`，数值格式化用 `Format*`，字符串字面量处理用 `Quote*`/`Unquote*`，`Append*` 是格式化到 `[]byte` 的零分配版本。**

下面按功能分类总结。

---

## 一、包级常量与变量

- **`IntSize`**：`int` 或 `uint` 的位数（32 或 64）。
- **`ErrRange`**：值超出目标类型范围。
- **`ErrSyntax`**：语法不合法。
- **`NumError`**（类型）：记录转换失败，字段为 `Func`（失败函数名）、`Num`（输入）、`Err`（原因，如 `ErrRange`、`ErrSyntax`），支持 `Unwrap`。

---

## 二、数值转换

### 最常用的一对

- `Atoi(s string) (int, error)`：等价于 `ParseInt(s, 10, 0)` 再转 `int`。
- `Itoa(i int) string`：等价于 `FormatInt(int64(i), 10)`。

### 解析（字符串 → 数值）

- `ParseBool(s)`：接受 `1, t, T, TRUE, true, True, 0, f, F, FALSE, false, False`，其他返回错误。
- `ParseInt(s, base, bitSize)`：`base` 为 0 时按前缀推断（`0b` 二进制、`0`/`0o` 八进制、`0x` 十六进制，否则十进制）；`base` 为 0 时允许 Go 整数字面量中的下划线。`bitSize` 取 0/8/16/32/64，对应 `int`/`int8`/.../`int64`。
- `ParseUint(s, base, bitSize)`：同 `ParseInt`，但**不允许符号前缀**。
- `ParseFloat(s, bitSize)`：接受十进制和十六进制浮点数，识别 `NaN`、`Inf`、`Infinity`（大小写不敏感）。`bitSize` 为 32 时结果仍是 `float64`，但可无损转 `float32`。
- `ParseComplex(s, bitSize)`：`bitSize` 为 64（`complex64`）或 128（`complex128`），接受 `N`、`Ni`、`N±Ni` 形式，可带括号，不能含空格。

**解析函数的共同点**：返回最宽类型（`int64`、`uint64`、`float64`），若 `bitSize` 指定了更窄宽度，可无损转成窄类型。错误类型为 `*NumError`，语法错误返回 `ErrSyntax`，越界返回 `ErrRange`（此时返回该类型最大/最小幅值，浮点为 `±Inf`）。

### 格式化（数值 → 字符串）

- `FormatBool(b)`：返回 `"true"` 或 `"false"`。
- `FormatInt(i int64, base)`、`FormatUint(i uint64, base)`：`base` 取 2–36，10 以上用 `a`–`z` 小写字母。
- `FormatFloat(f, fmt, prec, bitSize)`：`fmt` 可取 `'b'`（二进制指数）、`'e'`/`'E'`（十进制指数）、`'f'`（无指数）、`'g'`/`'G'`（大指数用 e/E，否则 f）、`'x'`/`'X'`（十六进制）。`prec` 控制位数，`-1` 表示用能精确还原 `f` 的最少位数。
- `FormatComplex(c, fmt, prec, bitSize)`（Go 1.15）：格式化为 `(a+bi)`，`fmt`/`prec` 含义同 `FormatFloat`，`bitSize` 为 64 或 128。

### 追加到 `[]byte`（避免中间字符串分配）

`AppendBool`、`AppendInt`、`AppendUint`、`AppendFloat` 分别等价于对应 `Format*`，但把结果追加到 `dst []byte` 并返回扩展后的缓冲区，适合高频拼接场景。

---

## 三、字符串字面量转换

### 加引号

- `Quote(s)`：返回双引号 Go 字符串字面量，控制字符和非打印字符用转义序列。
- `QuoteToASCII(s)`：同上，但保证结果是 ASCII，非 ASCII 用 `\u` 转义。
- `QuoteRune(r)` / `QuoteRuneToASCII(r)`：返回单引号 rune 字面量；非法码点按 `U+FFFD` 处理。
- `QuoteToGraphic(s)` / `QuoteRuneToGraphic(r)`（Go 1.6）：保留 Unicode 图形字符不转义，非图形字符才转义。
- `AppendQuote*` 系列：上述 `Quote*` 的 `[]byte` 追加版本。

### 去引号

- `Unquote(s)`：把单引号、双引号或反引号 Go 字面量解析为字符串值；单引号字面量返回单字符字符串。
- `UnquoteChar(s, quote)`：解码第一个字符/字节，返回 `value`（码点或字节）、`multibyte`（是否需要多字节 UTF-8）、`tail`（剩余部分）、`err`。`quote` 参数决定允许哪种转义引号（`'`、`"` 或 0 表示都允许）。
- `QuotedPrefix(s)`（Go 1.17）：返回 `s` 前缀处的合法引号字符串，若开头不是合法引号字符串则返回错误。

### 判断

- `CanBackquote(s)`：判断 `s` 能否原样表示为单行反引号字符串（不含除 tab 外的控制字符）。
- `IsPrint(r)`：按 Go 定义判断 rune 是否可打印（字母、数字、标点、符号、ASCII 空格）。
- `IsGraphic(r)`（Go 1.6）：按 Unicode 定义判断是否为图形字符（类别 L、M、N、P、S、Zs）。

---

## 四、使用要点

1. **`Atoi`/`Itoa` 只处理十进制 `int`**；需要其他进制、其他宽度或 `uint`/`float` 时用 `Parse*`/`Format*`。
2. **`ParseInt` 的 `base=0` 会自动识别前缀**，这是解析带 `0x`/`0b`/`0o` 字符串的便捷方式，但也会允许下划线。
3. **解析错误要区分 `ErrSyntax` 和 `ErrRange`**：前者是格式不对，后者是数值越界；越界时返回的是边界值而非 0。
4. **`FormatFloat` 的 `prec=-1`** 表示“用最少位数精确还原”，是输出浮点数时常用的选择。
5. **高频拼接数值到字节缓冲时用 `Append*`**，比先 `Format*` 再 `append` 少一次字符串分配。
6. **`Quote` 系列用于生成 Go 源码或调试输出**；`Unquote` 系列用于解析 Go 字面量，不用于一般文本反转义。

---

一句话总结：**`strconv` 是 Go 的类型转换枢纽——`Parse*` 从字符串拿数值，`Format*` 把数值变字符串，`Append*` 是零分配版本，`Quote*`/`Unquote*` 处理 Go 字面量，错误统一用 `*NumError` 区分语法与越界。**

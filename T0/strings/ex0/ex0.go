package main

import (
	"fmt"
	"strings"
)

func main() {
	tests := []struct {
		name   string
		text   string
		prefix string
		want   int
	}{
		{
			name:   "普通多行",
			text:   "tag:go,tag:db,,x\n" + "tag:go2,y\n" + "tag:go,z\n",
			prefix: "tag:",
			want:   4,
		},
		{
			name:   "CRLF 行尾",
			text:   "tag:a,tag:b\r\n" + "tag:c\r\n",
			prefix: "tag:",
			want:   3,
		},
		{
			name:   "末尾无换行",
			text:   "tag:a\n" + "tag:b",
			prefix: "tag:",
			want:   2,
		},
		{
			name:   "空文本",
			text:   "",
			prefix: "tag:",
			want:   0,
		},
		{
			name:   "只有逗号",
			text:   ",,,\n" + ",,\n",
			prefix: "tag:",
			want:   0,
		},
		{
			name:   "空前缀匹配所有非空字段",
			text:   "a,b,,c\n",
			prefix: "",
			want:   3,
		},
		{
			name:   "无命中",
			text:   "x,y,z\n",
			prefix: "tag:",
			want:   0,
		},
		{
			name:   "非法 UTF-8 字节",
			text:   "tag:\xff\xfe,tag:ok\n",
			prefix: "tag:",
			want:   2, // 按字节切分，tag:\xff\xfe 仍以 "tag:" 开头
		},
		{
			name:   "多行含空字段和空行",
			text:   "\n" + "tag:a,,tag:b\n" + "\n" + ",tag:c,\n",
			prefix: "tag:",
			want:   3,
		},
	}

	pass := 0
	for _, tt := range tests {
		got, report := AnalyzeLog(tt.text, tt.prefix)
		ok := got == tt.want
		if ok {
			pass++
		}
		status := "PASS"
		if !ok {
			status = "FAIL"
		}
		fmt.Printf("[%s] %s: got=%d want=%d\n", status, tt.name, got, tt.want)
		if !ok {
			fmt.Printf("  report:\n%s", indent(report, "  "))
		}
	}
	fmt.Printf("\n%d/%d passed\n", pass, len(tests))
}

func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = prefix + l
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// 我自己写的，存在以下问题：
// 1.返回值写错，report 永远是空字符串
// 2.strings.Trim(slice, " ") 的返回值没接住
// 3.空字段没有过滤
// 4.报告在内层循环里拼接，行数和字段数一多就爆炸,fmt.Sprintf 再 WriteString 多了一次中间分配，可以直接 fmt.Fprintf(&rep, ...) 写入 Builder。
/* 6.strings.Split 每行分配一个切片
核心区别在于**内存分配**：`strings.Split` 会一次性把全部子串装进一个 `[]string` 切片里返回，而 `strings.SplitSeq` 返回的是一个迭代器，按需逐个产出子串，**不构造那个切片**。

### 📊 具体差异对比

*   **`strings.Split(s, sep)`**
    *   **返回类型**：`[]string`。
    *   **内存行为**：**立即分配**一个切片，把所有分割结果都存进去。即使你只用到第一个元素，它也会把全部结果算好。
    *   **适用场景**：需要对结果进行**随机访问**（比如 `parts[0]`），或者需要把整个切片传给其他函数、在循环外保留结果时。

*   **`strings.SplitSeq(s, sep)`**
    *   **返回类型**：`iter.Seq[string]`（一个迭代器）。
    *   **内存行为**：**不分配结果切片**。只有在你用 `for range` 循环时，它才在每次迭代时“临时”计算并产出一个子串。
    *   **适用场景**：仅仅是为了**遍历**所有结果。如果循环中途 `break` 或 `return` 了，剩余部分根本不会被计算，省下了无谓的开销。

### ⚡ 性能差距有多大

Go 官方在 2025 年对标准库 `cmd/go` 内部代码做了一次替换（把 `for range strings.Split` 改成 `for range strings.SplitSeq`），并公布了基准测试数据。在一个典型的解析场景下：

*   **耗时**：平均减少了 **17.72%**。
*   **内存分配量**：平均减少了 **42.96%**。
*   **分配次数**：平均减少了 **33.91%**。

### 💡 对你的代码意味着什么

在你的 `AnalyzeLog` 里，内层循环是 `for field := range strings.SplitSeq(line, ",")`。因为你对切分出来的字段**只是按顺序遍历、判断前缀**，用完就丢，从来不需要回头去拿 `fields[2]` 这种操作，所以 `SplitSeq` 是更合适的选择。`Split` 虽然功能上完全正确，但它会为每一行都分配一个切片，行数一多，GC 压力就上来了。Go 官方的现代化工具（`gopls`）也会专门提示：**当 `Split` 的结果只用于 `range` 循环时，建议替换为 `SplitSeq`**。

一句话：**只遍历用 `SplitSeq`，要随机访问用 `Split`。**
*/
func AnalyzeLog(text, prefix string) (count int, report string) {
	count_pref := 0
	var rep strings.Builder
	for line := range strings.Lines(text) { // 逐行
		for sli := range strings.SplitSeq(line, ",") { // 按照，分隔

			sli = strings.Trim(sli, " ") // 移除空格字符
			if sli == "" {
				continue
			}
			if strings.HasPrefix(sli, prefix) {
				count_pref++
			}
			fmt.Fprintf(&rep, "prefix: %s, hit: %d\n", prefix, count_pref)

		}
	}
	return count_pref, rep.String()
}

func AnalyzeLog_demo(text, prefix string) (count int, report string) {
	count = 0

	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")

		for field := range strings.SplitSeq(line, ",") {
			if field == "" { // 过滤空字段
				continue
			}
			if strings.HasPrefix(field, prefix) {
				count++
			}
		}
	}

	var b strings.Builder
	b.Grow(64)
	fmt.Fprintf(&b, "prefix: %s\n", prefix)
	fmt.Fprintf(&b, "hit: %d\n", count)
	if count > 0 {
		b.WriteString("status: found\n")
	} else {
		b.WriteString("status: not found\n")
	}
	return count, b.String()
}

`slices` 包用泛型为**任意类型的切片**提供通用操作函数，是 Go 1.21 起标准库对切片算法的官方统一入口。核心可以概括为：**查找、比较、排序、增删改、去重、拼接、迭代器，全部泛型化，替代过去手写循环或 `sort.Slice` 的零散做法。**

---

## 一、包级常量与变量

- **Constants：空**。
- **Variables：空**。
- **Types：空**。

所有能力都通过泛型函数提供，没有导出类型。

---

## 二、查找与判断

- `Contains(s, v)`：是否包含 `v`（要求 `comparable`）。
- `ContainsFunc(s, f)`：是否存在满足 `f` 的元素，命中即停。
- `Index(s, v)`：首次出现位置，找不到返回 `-1`。
- `IndexFunc(s, f)`：首个满足 `f` 的元素下标，找不到返回 `-1`。
- `BinarySearch(x, target)`：在**升序**切片中二分查找，返回最早出现位置或应插入位置，以及是否命中。
- `BinarySearchFunc(x, target, cmp)`：自定义比较函数的二分查找，要求 `cmp` 与切片排序一致。

---

## 三、比较

- `Equal(s1, s2)`：长度相同且所有元素相等；**空切片与 nil 切片视为相等**；浮点 `NaN` 不相等。
- `EqualFunc(s1, s2, eq)`：用自定义相等函数逐对比较。
- `Compare(s1, s2)`：按 `cmp.Compare` 逐元素字典序比较，返回 `0`/`-1`/`+1`；前缀相同时短切片更小。
- `CompareFunc(s1, s2, cmp)`：自定义比较函数版本，`cmp` 全返回 0 时按长度决定结果。

---

## 四、排序与有序性

- `Sort(x)`：对 `cmp.Ordered` 类型升序排序；浮点 `NaN` 排在最前。
- `SortFunc(x, cmp)`：自定义比较函数排序，**不保证稳定**；`cmp` 必须是严格弱序，不可比较项返回 0。
- `SortStableFunc(x, cmp)`：稳定排序，相等元素保持原顺序。
- `IsSorted(x)` / `IsSortedFunc(x, cmp)`：判断是否升序。
- `Sorted(seq)`（Go 1.23）：从迭代器收集、排序、返回新切片；空序列返回 nil。
- `SortedFunc(seq, cmp)` / `SortedStableFunc(seq, cmp)`：同上，用自定义比较函数，后者稳定。

---

## 五、增删改

- `Insert(s, i, v...)`：在 `i` 处插入若干元素，原地修改并返回；`i > len(s)` 时 panic；复杂度 O(len(s)+len(v))。
- `Delete(s, i, j)`：删除 `s[i:j]`，原地修改；会清零尾部被移除的位置；**批量删除一次调用比逐个删更高效**。
- `DeleteFunc(s, del)`：删除所有满足 `del` 的元素，原地修改并清零尾部。
- `Replace(s, i, j, v...)`：用 `v...` 替换 `s[i:j]`，原地修改；`len(v) < j-i` 时清零尾部。
- `Compact(s)`：把**连续重复**元素合并为一个（类似 Unix `uniq`），原地修改，清零尾部。
- `CompactFunc(s, eq)`：自定义相等函数的 `Compact`，连续相等段保留第一个。
- `Reverse(s)`：原地反转。
- `Clip(s)`：去掉多余容量，返回 `s[:len(s):len(s)]`。
- `Grow(s, n)`：保证还能再追加 n 个元素而不扩容；`n` 为负或过大 panic。
- `Clone(s)`：浅拷贝，元素按赋值复制，结果可能有额外容量。

---

## 六、极值与拼接

- `Min(x)` / `Max(x)`：返回最小/最大值，**空切片 panic**；浮点会传播 `NaN`。
- `MinFunc(x, cmp)` / `MaxFunc(x, cmp)`：自定义比较；多个极值时返回**第一个**。
- `Concat(slices ...S)`：拼接多个切片返回新切片；结果为空时返回 nil。
- `Repeat(x, count)`：重复切片 `count` 次，结果长度和容量都是 `len(x)*count`，**永不为 nil**；`count` 为负或溢出 panic。

---

## 七、迭代器与收集（Go 1.23）

- `All(s)`：按顺序产出 `(index, value)` 的 `iter.Seq2`。
- `Backward(s)`：倒序产出 `(index, value)`。
- `Values(s)`：只产出元素值。
- `Collect(seq)`：把迭代器收集成新切片；空序列返回 nil。
- `AppendSeq(s, seq)`：把迭代器元素追加到 `s` 并返回；空序列保持 `s` 的 nilness。
- `Chunk(s, n)`：把切片切成长度最多为 n 的连续子切片迭代器；除最后一块外都是 n；子切片容量被裁剪到长度；`s` 为空则序列为空；`n < 1` panic。

---

## 八、使用要点

1. **泛型约束**：需要比较用 `comparable`，需要排序/大小比较用 `cmp.Ordered`；自定义逻辑用 `*Func` 版本。
2. **原地修改**：`Insert`、`Delete`、`Replace`、`Compact`、`Reverse` 都原地改 `s` 并返回结果，**必须接返回值**，不能假设长度不变。
3. **清零语义**：`Delete`、`DeleteFunc`、`Replace`、`Compact` 会把新长度之后的元素清零，避免拖住引用、便于 GC。
4. **nilness 保持**：`Clone`、`Clip`、`Grow`、`Compact`、`Delete`、`Insert`、`Replace`、`AppendSeq` 等尽量保持输入的 nilness；`Concat` 空结果为 nil，`Repeat` 结果永不为 nil。
5. **排序稳定性**：需要稳定用 `SortStableFunc` / `SortedStableFunc`；`SortFunc` 不保证稳定。
6. **`NaN` 行为**：`Sort` 把 `NaN` 排最前；`Min`/`Max` 遇到 `NaN` 会传播 `NaN`。
7. **批量删除**：`Delete(s, i, j)` 一次删一段，比循环逐个 `Delete` 高效。
8. **与 `bytes`/`strings` 的分工**：`slices` 管通用算法（排序、查找、增删、去重），`bytes`/`strings` 管字节和文本的专用操作（切分、大小写、UTF-8）。

---

一句话总结：**`slices` 是任意类型切片的泛型算法库——查找用 `Contains`/`Index`/`BinarySearch`，比较用 `Equal`/`Compare`，排序用 `Sort`/`SortFunc`/`SortStableFunc`，增删改用 `Insert`/`Delete`/`Replace`/`Compact`，极值用 `Min`/`Max`，拼接用 `Concat`/`Repeat`，迭代器用 `All`/`Values`/`Collect`/`Chunk`；注意原地修改要接返回值、清零语义、nilness 保持和排序稳定性。**

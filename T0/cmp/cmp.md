# cmp

cmp包提供与比较有序值相关的类型和函数

# 索引

- [func Compare](#func-compare)

- [func Less](#func-less)

- [func Or](#func-or)

- [Type Order](#type-order)

# func Compare

```go
package main

import (
 "cmp"
 "fmt"
 "math"
)

func main() {
 fmt.Println(cmp.Compare(1, 2))
 fmt.Println(cmp.Compare("a", "aa"))
 fmt.Println(cmp.Compare(1.5, 1.5))
 fmt.Println(cmp.Compare(math.NaN(), 1.0))
}

```

# func Less

```go
package main

import (
 "cmp"
 "fmt"
 "math"
)

func main() {
 fmt.Println(cmp.Less(1, 2))
 fmt.Println(cmp.Less("a", "aa"))
 fmt.Println(cmp.Less(1.0, math.NaN()))
 fmt.Println(cmp.Less(math.NaN(), 1.0))
}

```

# func Or

```go
package main

import (
 "cmp"
 "fmt"
)

func main() {
 // Suppose we have some user input
 // that may or may not be an empty string
 userInput1 := ""
 userInput2 := "some text"

 fmt.Println(cmp.Or(userInput1, "default"))
 fmt.Println(cmp.Or(userInput2, "default"))
 fmt.Println(cmp.Or(userInput1, userInput2, "default"))
}
```

```go
package main

import (
 "cmp"
 "fmt"
 "slices"
 "strings"
)

func main() {
 type Order struct {
  Product  string
  Customer string
  Price    float64
 }
 orders := []Order{
  {"foo", "alice", 1.00},
  {"bar", "bob", 3.00},
  {"baz", "carol", 4.00},
  {"foo", "alice", 2.00},
  {"bar", "carol", 1.00},
  {"foo", "bob", 4.00},
 }
 // Sort by customer first, product second, and last by higher price
 slices.SortFunc(orders, func(a, b Order) int {
  return cmp.Or(
   strings.Compare(a.Customer, b.Customer),
   strings.Compare(a.Product, b.Product),
   cmp.Compare(b.Price, a.Price),
  )
 })
 for _, order := range orders {
  fmt.Printf("%s %s %.2f\n", order.Product, order.Customer, order.Price)
 }

}

```

# Type Order

```go
type Ordered interface {
 ~int | ~int8 | ~int16 | ~int32 | ~int64 |
  ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
  ~float32 | ~float64 |
  ~string
}
```

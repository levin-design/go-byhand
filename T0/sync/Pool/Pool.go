package main

import (
	"fmt"
	"sync"
)

var pool = sync.Pool{
	New: func() any {
		fmt.Println("  [池子空了，新建一个]")
		return "新对象"
	},
}

func main() {
	// 第一次 Get：池子空，触发 New
	a := pool.Get()
	fmt.Println("拿到:", a)

	// 还回去
	//	pool.Put(a)

	// 第二次 Get：池子里有，直接复用，不触发 New
	b := pool.Get()
	fmt.Println("拿到:", b)
}

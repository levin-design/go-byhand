package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // 添加计数
		go func(id int) {
			defer wg.Done()
			fmt.Printf("任务 %d 开始\n", id)
			time.Sleep(time.Duration(id) * time.Second)
			fmt.Printf("任务 %d 结束\n", id)
		}(i)
	}
	wg.Wait() // 如果不wait，那么可能导致goroutine没有执行完，main就返回来
	fmt.Println("全部任务完成")
}

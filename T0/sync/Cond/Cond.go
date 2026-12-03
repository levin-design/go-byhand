package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false

	// 等待者
	go func() {
		mu.Lock()
		for !ready { // 必须用 for
			fmt.Println("等待中...")
			cond.Wait() // 解锁 + 阻塞，被唤醒后重新加锁
		}
		fmt.Println("条件满足了，继续执行")
		mu.Unlock()
	}()

	time.Sleep(1 * time.Second) // 让等待者先进入 Wait

	// 通知者
	mu.Lock()
	ready = true
	mu.Unlock()
	cond.Signal() // 唤醒一个等待者

	time.Sleep(100 * time.Millisecond) // 等打印完
}

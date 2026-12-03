package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)
	done := make(chan struct{})
	go func() {
		defer close(ch) // 永远不会触发
		for {
			ch <- 1 // 发送
			time.Sleep(10 * time.Millisecond)
		}
	}()

	go func() {
		for {
			v, ok := <-ch // 接收并判断对方通道是否已关闭
			fmt.Printf("%v, %v\n", v, ok)
			if !ok {
				fmt.Println("对端通道关闭") //  永远不会触发
				close(done)
				return
			}
		}
	}()

	time.Sleep(1 * time.Second)
}

// main退出后也就是进程结束后，所有的goroutine将会被强制结束
// 如果使用context那么可以动态控制goroutine的结束，如取消信号，超时，传递请求参数

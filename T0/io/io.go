package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	src := strings.NewReader("hello, io composability")

	// 装饰器链：LimitReader -> TeeReader -> 哈希
	hasher := sha256.New()

	// 限制最多读取 10 字节
	limited := io.LimitReader(src, 10)

	// 读取时同步写入哈希器
	tee := io.TeeReader(limited, hasher)

	// 把读取到的数据同时输出到标准输出和哈希器（TeeReader 已经处理了哈希侧）
	// 这里再用 MultiWriter 把“标准输出”和“一个计数器”组合起来演示写入侧组合
	counter := &countWriter{}
	dst := io.MultiWriter(os.Stdout, counter)

	n, err := io.Copy(dst, tee)
	if err != nil {
		fmt.Fprintf(os.Stderr, "copy error: %v\n", err)
		return
	}

	fmt.Printf("\nread %d bytes, counter=%d, sha256=%x\n", n, counter.n, hasher.Sum(nil))
}

type countWriter struct{ n int }

func (c *countWriter) Write(p []byte) (int, error) {
	c.n += len(p)
	return len(p), nil
}

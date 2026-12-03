package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// 自定义 cause，注意是 error 类型，包不会检查它的具体类型
var (
	errUserAbort  = errors.New("user aborted")
	errTimeoutBiz = errors.New("business timeout")
	errParent     = errors.New("parent canceled first")
	errChild      = errors.New("child canceled first")
)

func section(title string) {
	fmt.Printf("\n===== %s =====\n", title)
}

func main() {
	// ------------------------------------------------------------
	// 1. 基本用法：WithCancelCause + Cause 返回显式 cause
	// ------------------------------------------------------------
	section("1. WithCancelCause")
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errUserAbort) // 显式声明错误

	fmt.Println("ctx.Err()        =", ctx.Err())            // context.Canceled
	fmt.Println("context.Cause(ctx) =", context.Cause(ctx)) // user aborted

	// ------------------------------------------------------------
	// 2. WithTimeoutCause：到期路径会设置 cause
	// ------------------------------------------------------------
	section("2. WithTimeoutCause 自然到期")
	ctx2, cancel2 := context.WithTimeoutCause(context.Background(), 50*time.Millisecond, errTimeoutBiz)
	defer cancel2()
	<-ctx2.Done()

	fmt.Println("ctx2.Err()         =", ctx2.Err())           // context.DeadlineExceeded
	fmt.Println("context.Cause(ctx2) =", context.Cause(ctx2)) // business timeout

	// ------------------------------------------------------------
	// 3. WithTimeoutCause：手动 cancel() 不设置 cause
	// ------------------------------------------------------------
	section("3. WithTimeoutCause 手动取消")
	ctx3, cancel3 := context.WithTimeoutCause(context.Background(), time.Hour, errTimeoutBiz)
	defer cancel3()
	cancel3() // 普通 CancelFunc，不写入 errTimeoutBiz

	fmt.Println("ctx3.Err()         =", ctx3.Err())           // context.Canceled
	fmt.Println("context.Cause(ctx3) =", context.Cause(ctx3)) // context.Canceled（回退到 Err）

	// ------------------------------------------------------------
	// 4. Cause 的回退规则：未取消 / 普通取消 / 有 cause
	// ------------------------------------------------------------
	section("4. Cause 回退规则")
	ctx4a, _ := context.WithCancelCause(context.Background())
	fmt.Println("未取消: Err =", ctx4a.Err(), ", Cause =", context.Cause(ctx4a)) // nil, nil

	ctx4b, cancel4b := context.WithCancel(context.Background())
	cancel4b()
	fmt.Println("普通取消: Err =", ctx4b.Err(), ", Cause =", context.Cause(ctx4b)) // Canceled, Canceled

	ctx4c, cancel4c := context.WithCancelCause(context.Background())
	cancel4c(errUserAbort)
	fmt.Println("有 cause: Err =", ctx4c.Err(), ", Cause =", context.Cause(ctx4c)) // Canceled, user aborted

	// ------------------------------------------------------------
	// 5. 首次取消生效：父先取消，子后取消 → 子继承父的 cause
	// ------------------------------------------------------------
	section("5. 父先取消，子后取消")
	parent5, cancelParent5 := context.WithCancelCause(context.Background())
	child5, cancelChild5 := context.WithCancelCause(parent5)

	cancelParent5(errParent) // 父先取消
	cancelChild5(errChild)   // 子后取消，无效

	fmt.Println("parent Cause =", context.Cause(parent5)) // parent canceled first
	fmt.Println("child  Cause =", context.Cause(child5))  // parent canceled first（继承父）

	// ------------------------------------------------------------
	// 6. 首次取消生效：子先取消，父后取消 → 各自保留自己的 cause
	// ------------------------------------------------------------
	section("6. 子先取消，父后取消")
	parent6, cancelParent6 := context.WithCancelCause(context.Background())
	child6, cancelChild6 := context.WithCancelCause(parent6)

	cancelChild6(errChild)   // 子先取消
	cancelParent6(errParent) // 父后取消

	fmt.Println("parent Cause =", context.Cause(parent6)) // parent canceled first
	fmt.Println("child  Cause =", context.Cause(child6))  // child canceled first（保留自己的）

	// ------------------------------------------------------------
	// 7. 综合：超时与手动取消竞争，谁先谁定 cause
	// ------------------------------------------------------------
	section("7. 超时 vs 手动取消竞争")
	// 自动触发
	ctx7, cancel7 := context.WithTimeoutCause(context.Background(), 100*time.Millisecond, errTimeoutBiz)
	defer cancel7()

	go func() {
		time.Sleep(100 * time.Millisecond)
		// 手动触发
		cancel7()
	}()

	<-ctx7.Done()
	fmt.Println("ctx7.Err()         =", ctx7.Err())           // context.Canceled（手动赢）
	fmt.Println("context.Cause(ctx7) =", context.Cause(ctx7)) // context.Canceled（手动 cancel 不设 cause）
}

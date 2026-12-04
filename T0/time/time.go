package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	fmt.Println("===== 场景1：格式化与解析 =====")
	formatAndParse()

	fmt.Println("\n===== 场景2：Duration 运算 =====")
	durationMath()

	fmt.Println("\n===== 场景3：测量耗时（单调时钟） =====")
	measureElapsed()

	fmt.Println("\n===== 场景4：Timer 实现超时 =====")
	timeoutWithTimer()

	fmt.Println("\n===== 场景5：Ticker 周期任务 + context 优雅退出 =====")
	tickerWithContext()
}

// ---------- 场景1：格式化与解析 ----------
func formatAndParse() {
	now := time.Now()

	// 1.1 用 layout 格式化（layout 是"参考时间"的写法）
	fmt.Println("默认 String():", now.String())
	fmt.Println("RFC3339:      ", now.Format(time.RFC3339))
	fmt.Println("DateTime:     ", now.Format(time.DateTime))
	fmt.Println("自定义:       ", now.Format("2006年01月02日 15:04:05"))

	// 1.2 解析字符串 → Time
	s := "2026-12-03T10:30:00Z"
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}
	fmt.Println("解析结果:", t)

	// 1.3 解析"无时区"字符串：Parse 默认按 UTC，ParseInLocation 按指定时区
	loc, _ := time.LoadLocation("Asia/Shanghai")
	tUTC, _ := time.Parse("2006-01-02 15:04:05", "2026-12-03 10:30:00")
	tSH, _ := time.ParseInLocation("2006-01-02 15:04:05", "2026-12-03 10:30:00", loc)
	fmt.Println("Parse 默认(UTC):     ", tUTC)
	fmt.Println("ParseInLocation(上海):", tSH)

	// 1.4 时区转换：只改显示时区，不改时间点
	fmt.Println("同一时刻在上海:", tUTC.In(loc))
	fmt.Println("同一时刻在UTC: ", tUTC.UTC())

	// 1.5 解析 Duration 字符串
	d, err := time.ParseDuration("2h45m30s")
	fmt.Println("ParseDuration:", d, "err:", err)
}

// ---------- 场景2：Duration 运算 ----------
func durationMath() {
	d := 90 * time.Minute

	fmt.Println("d =", d)                     // 1h30m0s
	fmt.Println("d.Hours()   =", d.Hours())   // 1.5
	fmt.Println("d.Minutes() =", d.Minutes()) // 90
	fmt.Println("d.Seconds() =", d.Seconds()) // 5400

	// 单位换算技巧
	fmt.Println("包含多少个秒:", int64(d/time.Second))                // 5400
	fmt.Println("10秒的Duration:", time.Duration(10)*time.Second) // 10s

	// Round 四舍五入 / Truncate 向下截断
	d2 := 1*time.Hour + 15*time.Minute + 30*time.Second
	fmt.Println("d2.Round(1m)   =", d2.Round(time.Minute))        // 1h16m0s
	fmt.Println("d2.Truncate(10m)=", d2.Truncate(10*time.Minute)) // 1h10m0s

	// 时间点加减
	t := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	fmt.Println("t.Add(30m)     =", t.Add(30*time.Minute))
	fmt.Println("t.AddDate(0,1,0)=", t.AddDate(0, 1, 0))        // 加一个月
	fmt.Println("t.Sub(t.Add(1h))=", t.Sub(t.Add(1*time.Hour))) // -1h0m0s
}

// ---------- 场景3：测量耗时（单调时钟） ----------
func measureElapsed() {
	// 正确做法：Since 用单调时钟，不受系统改时间影响
	start := time.Now()
	time.Sleep(50 * time.Millisecond)
	elapsed := time.Since(start)
	fmt.Println("Since 测耗时:", elapsed)

	// 对比：Sub 同样优先用单调时钟
	start2 := time.Now()
	time.Sleep(30 * time.Millisecond)
	fmt.Println("Sub 测耗时:", time.Now().Sub(start2))

	// ⚠️ 坑：== 比较 Time 包含 Location 和单调时钟读数
	t1 := time.Now()
	t2 := t1.Round(0)                          // 剥掉单调时钟
	fmt.Println("t1 == t2   :", t1 == t2)      // false（单调时钟读数不同）
	fmt.Println("t1.Equal(t2):", t1.Equal(t2)) // true（只比时间点）
}

// ---------- 场景4：Timer 实现超时 ----------
func timeoutWithTimer() {
	done := make(chan struct{})
	go func() {
		time.Sleep(200 * time.Millisecond) // 模拟耗时操作
		close(done)
	}()

	timer := time.NewTimer(100 * time.Millisecond)
	defer timer.Stop() // 好习惯：不再需要时停掉

	select {
	case <-done:
		fmt.Println("任务在超时前完成")
	case <-timer.C:
		fmt.Println("超时了（100ms）")
	}

	// 更简洁：time.After 等价于 NewTimer(d).C
	select {
	case <-time.After(50 * time.Millisecond):
		fmt.Println("After: 50ms 到了")
	}
}

// ---------- 场景5：Ticker 周期任务 + context 优雅退出 ----------
func tickerWithContext() {
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	count := 0
	for {
		select {
		case t := <-ticker.C:
			count++
			fmt.Println("tick", count, "at", t.Format("15:04:05.000"))
		case <-ctx.Done():
			fmt.Println("context 超时，退出循环，共 tick", count, "次")
			return
		}
	}
}

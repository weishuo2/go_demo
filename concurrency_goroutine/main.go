package main

import (
	"fmt"
	"time"
)

// =============================
// 示例1：goroutine 基础
// =============================
// goroutine 是 Go 的轻量级线程，用 go 关键字启动
// 启动成本极低（初始栈约 2KB），可以同时运行数百万个

func sayHello(id int) {
	fmt.Printf("goroutine %d: Hello!\n", id)
	time.Sleep(10 * time.Millisecond)
	fmt.Printf("goroutine %d: Done\n", id)
}

// =============================
// 示例2：匿名 goroutine
// =============================
func anonymousGoroutine() {
	for i := 0; i < 3; i++ {
		i := i // 注意：捕获循环变量，必须重新赋值（Go 1.22+ 已自动修复）
		go func() {
			fmt.Printf("匿名 goroutine, i = %d\n", i)
		}()
	}
}

// =============================
// 示例3：goroutine 与主程序生命周期
// =============================
// 主程序（main goroutine）退出时，所有子 goroutine 会被强制终止
// 所以需要某种方式"等待"子 goroutine 完成（此处用 Sleep 演示，实际用 WaitGroup）
func lifecycleDemo() {
	fmt.Println("\n--- goroutine 生命周期 ---")
	go func() {
		time.Sleep(50 * time.Millisecond)
		fmt.Println("子 goroutine 完成工作")
	}()
	// 如果没有这行 Sleep，main 退出后子 goroutine 来不及打印
	time.Sleep(100 * time.Millisecond)
	fmt.Println("主 goroutine 结束")
}

func main() {
	fmt.Println("=== goroutine 基础示例 ===")

	// 启动 5 个 goroutine 并发执行
	fmt.Println("--- 并发启动 5 个 goroutine ---")
	for i := 1; i <= 5; i++ {
		go sayHello(i) // 立即返回，不会阻塞
	}
	// 等待所有 goroutine 执行完毕（简单演示，实际应用用 WaitGroup）
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n--- 匿名 goroutine ---")
	anonymousGoroutine()
	time.Sleep(100 * time.Millisecond)

	lifecycleDemo()

	fmt.Println("\n关键点总结:")
	fmt.Println("1. go 关键字 + 函数调用 即可启动 goroutine")
	fmt.Println("2. goroutine 是并发执行的，执行顺序不确定")
	fmt.Println("3. main goroutine 退出 = 整个程序退出")
	fmt.Println("4. 生产中用 sync.WaitGroup 等待，而非 time.Sleep")
}


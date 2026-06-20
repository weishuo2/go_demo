package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// =============================
// select 核心概念
// =============================
// select 像 switch，但专门用于 channel 操作
// 同时监听多个 channel，哪个 case 就绪就执行哪个
// 多个 case 同时就绪时，随机选一个（公平调度）

// =============================
// 示例1：基础 select
// =============================
func basicSelect() {
	fmt.Println("--- 基础 select ---")
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	ch1 <- "来自 ch1"
	ch2 <- "来自 ch2"

	// 两个都就绪，随机选一个
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("收到:", msg)
		case msg := <-ch2:
			fmt.Println("收到:", msg)
		}
	}
	fmt.Println()
}

// =============================
// 示例2：select + default（非阻塞）
// =============================
// 加上 default case，select 不再阻塞
// 当没有 channel 就绪时，立即执行 default
func nonBlockingSelect() {
	fmt.Println("--- select + default 非阻塞 ---")
	ch := make(chan int, 1)

	// 尝试接收（channel 为空）
	select {
	case v := <-ch:
		fmt.Println("收到:", v)
	default:
		fmt.Println("channel 为空，执行 default") // 立即执行
	}

	ch <- 42

	// 尝试接收（channel 有数据）
	select {
	case v := <-ch:
		fmt.Println("收到:", v) // 执行这个
	default:
		fmt.Println("channel 为空，执行 default")
	}
	fmt.Println()
}

// =============================
// 示例3：select + timeout（超时控制）
// =============================
// time.After 返回一个在指定时间后发送数据的 channel
// 常用于给 channel 操作设置超时
func timeoutSelect() {
	fmt.Println("--- select + timeout 超时控制 ---")
	ch := make(chan string)

	go func() {
		// 模拟耗时操作（随机 0~300ms）
		delay := time.Duration(rand.Intn(300)) * time.Millisecond
		time.Sleep(delay)
		ch <- "操作完成"
	}()

	select {
	case result := <-ch:
		fmt.Println("成功:", result)
	case <-time.After(150 * time.Millisecond): // 超时 150ms
		fmt.Println("超时！操作耗时过长")
	}
	fmt.Println()
}

// =============================
// 示例4：context 超时与取消（生产推荐）
// =============================
// context 是 Go 官方推荐的超时/取消机制
// WithTimeout：自动超时取消
// WithCancel：手动取消
// ctx.Done()：返回一个 channel，取消/超时时关闭
func contextDemo() {
	fmt.Println("--- context 超时取消 ---")

	// 创建一个 200ms 超时的 context
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel() // 最佳实践：始终调用 cancel 释放资源

	result := make(chan string, 1)

	go func() {
		// 模拟一个需要 100ms 的操作
		time.Sleep(100 * time.Millisecond)
		result <- "数据处理完成"
	}()

	select {
	case res := <-result:
		fmt.Println("成功:", res)
	case <-ctx.Done():
		fmt.Println("context 取消/超时:", ctx.Err())
	}

	// 演示手动取消
	fmt.Println("\n--- context 手动取消 ---")
	ctx2, cancel2 := context.WithCancel(context.Background())

	go func() {
		select {
		case <-ctx2.Done():
			fmt.Println("goroutine 收到取消信号，退出:", ctx2.Err())
		}
	}()

	time.Sleep(50 * time.Millisecond)
	cancel2() // 手动发出取消信号
	time.Sleep(50 * time.Millisecond)
	fmt.Println()
}

// =============================
// 示例5：select 实现优先级
// =============================
// Go 的 select 是随机的，但可以用嵌套/循环实现优先级
func prioritySelect() {
	fmt.Println("--- select 实现优先级 ---")
	high := make(chan string, 5)
	low := make(chan string, 5)

	// 填充数据
	for i := 0; i < 3; i++ {
		high <- fmt.Sprintf("高优先级-%d", i)
		low <- fmt.Sprintf("低优先级-%d", i)
	}

	// 先尽量消费高优先级，再处理低优先级
	for len(high)+len(low) > 0 {
		select {
		case msg := <-high:
			fmt.Println("处理:", msg)
		default:
			// 高优先级队列空了，再处理低优先级
			select {
			case msg := <-low:
				fmt.Println("处理:", msg)
			default:
				goto done
			}
		}
	}
done:
	fmt.Println()
}

func main() {
	rand.Seed(time.Now().UnixNano())
	fmt.Println("=== select 多路复用示例 ===")

	basicSelect()
	nonBlockingSelect()

	// 运行多次，观察超时随机性
	for i := 0; i < 3; i++ {
		timeoutSelect()
	}

	contextDemo()
	prioritySelect()

	fmt.Println("关键点总结:")
	fmt.Println("1. select：同时监听多个 channel，就绪即执行")
	fmt.Println("2. select + default：非阻塞操作，channel 未就绪走 default")
	fmt.Println("3. select + time.After：简单超时控制")
	fmt.Println("4. context：生产推荐，支持超时、取消、跨函数传递")
	fmt.Println("5. 嵌套 select：可实现优先级调度")
}

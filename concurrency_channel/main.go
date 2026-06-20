package main

import (
	"fmt"
	"time"
)

// =============================
// Channel 核心概念
// =============================
// Channel 是 goroutine 之间通信的管道
// Go 哲学："不要通过共享内存来通信，而要通过通信来共享内存"
// 语法：make(chan 类型, [缓冲大小])

// =============================
// 示例1：无缓冲 channel（同步通信）
// =============================
// 无缓冲 channel：发送方必须等待接收方准备好，反之亦然（强同步）
func unbufferedChannel() {
	fmt.Println("\n--- 无缓冲 channel ---")
	ch := make(chan string) // 无缓冲

	go func() {
		fmt.Println("生产者：准备发送数据...")
		ch <- "Hello from goroutine" // 阻塞，直到有人接收
		fmt.Println("生产者：数据已被接收，继续执行")
	}()

	time.Sleep(50 * time.Millisecond) // 模拟主 goroutine 做其他事
	msg := <-ch                       // 接收，此时生产者解除阻塞
	fmt.Printf("消费者：收到 %q\n", msg)
}

// =============================
// 示例2：有缓冲 channel（异步通信）
// =============================
// 有缓冲 channel：缓冲区未满时发送不阻塞，缓冲区空时接收阻塞
func bufferedChannel() {
	fmt.Println("\n--- 有缓冲 channel ---")
	ch := make(chan int, 3) // 缓冲大小为 3

	// 可以连续发送 3 个，不会阻塞
	ch <- 1
	ch <- 2
	ch <- 3
	fmt.Printf("缓冲区长度: %d, 容量: %d\n", len(ch), cap(ch))

	fmt.Println("接收:", <-ch)
	fmt.Println("接收:", <-ch)
	fmt.Println("接收:", <-ch)
}

// =============================
// 示例3：用 channel 做任务结果汇聚（Fan-in 模式）
// =============================
func worker(id int, jobs <-chan int, results chan<- int) {
	// jobs <-chan int  表示只读 channel（方向限制，更安全）
	// results chan<- int 表示只写 channel
	for job := range jobs { // range channel：循环接收直到 channel 关闭
		result := job * job // 模拟计算：平方
		fmt.Printf("  worker-%d 处理任务 %d => %d\n", id, job, result)
		time.Sleep(10 * time.Millisecond)
		results <- result
	}
}

func workerPoolDemo() {
	fmt.Println("\n--- Worker Pool 模式 ---")
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	// 启动 3 个 worker goroutine
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// 发送 9 个任务
	for j := 1; j <= 9; j++ {
		jobs <- j
	}
	close(jobs) // 关闭 channel，worker 的 range 循环会退出

	// 收集所有结果
	sum := 0
	for i := 0; i < 9; i++ {
		sum += <-results
	}
	fmt.Printf("所有任务完成，结果之和: %d\n", sum)
}

// =============================
// 示例4：done channel（通知退出）
// =============================
func doneChannelDemo() {
	fmt.Println("\n--- done channel 优雅退出 ---")
	done := make(chan struct{}) // 空结构体，不占内存，仅用于信号

	go func() {
		for {
			select {
			case <-done:
				fmt.Println("收到退出信号，goroutine 退出")
				return
			default:
				fmt.Println("goroutine 正在工作...")
				time.Sleep(20 * time.Millisecond)
			}
		}
	}()

	time.Sleep(70 * time.Millisecond)
	close(done) // 广播退出信号（所有监听 done 的 goroutine 都能收到）
	time.Sleep(30 * time.Millisecond)
}

func main() {
	fmt.Println("=== Channel 通信示例 ===")

	unbufferedChannel()
	bufferedChannel()
	workerPoolDemo()
	doneChannelDemo()

	fmt.Println("\n关键点总结:")
	fmt.Println("1. 无缓冲 channel：同步，发送/接收必须配对")
	fmt.Println("2. 有缓冲 channel：异步，缓冲区满才阻塞发送")
	fmt.Println("3. range channel：优雅遍历，close 后自动退出")
	fmt.Println("4. 单向 channel（<-chan / chan<-）：限制使用方向，更安全")
	fmt.Println("5. close(done)：可以广播通知多个 goroutine 退出")
}

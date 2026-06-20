package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// =============================
// 示例1：sync.WaitGroup —— 等待一组 goroutine 完成
// =============================
// WaitGroup 内部维护一个计数器
// Add(n)：计数器 +n
// Done()：计数器 -1（等价于 Add(-1)）
// Wait()：阻塞，直到计数器归零
func waitGroupDemo() {
	fmt.Println("--- sync.WaitGroup ---")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // 每启动一个 goroutine 前 +1
		go func(id int) {
			defer wg.Done() // goroutine 结束时 -1（defer 保证一定执行）
			fmt.Printf("  goroutine %d 完成\n", id)
		}(i)
	}

	wg.Wait() // 阻塞，直到 5 个 goroutine 全部完成
	fmt.Println("所有 goroutine 已完成")
}

// =============================
// 示例2：数据竞争问题演示（Race Condition）
// =============================
// 多个 goroutine 同时读写同一变量 -> 数据竞争 -> 结果不确定
func raceConditionDemo() {
	fmt.Println("--- 数据竞争（错误示范）---")
	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // ❌ 非原子操作：读 -> 加1 -> 写，多线程下会丢失更新
		}()
	}
	wg.Wait()
	// 结果几乎不会等于 1000，因为存在竞争
	fmt.Printf("  期望 1000，实际得到: %d（存在数据竞争）\n\n", counter)
}

// =============================
// 示例3：sync.Mutex —— 互斥锁解决数据竞争
// =============================
// Mutex 保证同一时刻只有一个 goroutine 持有锁（临界区）
func mutexDemo() {
	fmt.Println("--- sync.Mutex 解决数据竞争 ---")
	var mu sync.Mutex
	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()   // 加锁：其他 goroutine 会阻塞在这里
			counter++   // ✅ 临界区：只有持锁者能执行
			mu.Unlock() // 解锁：其他 goroutine 可以竞争锁
		}()
	}
	wg.Wait()
	fmt.Printf("  加锁后，期望 1000，实际得到: %d ✓\n\n", counter)
}

// =============================
// 示例4：sync.RWMutex —— 读写锁（读多写少场景）
// =============================
// RLock/RUnlock：读锁，多个读操作可以并发
// Lock/Unlock：写锁，独占，与其他读写互斥
type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func (s *SafeMap) Set(key string, val int) {
	s.mu.Lock() // 写锁（独占）
	defer s.mu.Unlock()
	s.m[key] = val
}

func (s *SafeMap) Get(key string) int {
	s.mu.RLock() // 读锁（可并发）
	defer s.mu.RUnlock()
	return s.m[key]
}

func rwMutexDemo() {
	fmt.Println("--- sync.RWMutex（线程安全 Map）---")
	sm := &SafeMap{m: make(map[string]int)}
	var wg sync.WaitGroup

	// 3 个写操作
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", n)
			sm.Set(key, n*10)
			fmt.Printf("  写: %s = %d\n", key, n*10)
		}(i)
	}
	wg.Wait()

	// 多个并发读
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", n)
			fmt.Printf("  读: %s = %d\n", key, sm.Get(key))
		}(i)
	}
	wg.Wait()
	fmt.Println()
}

// =============================
// 示例5：sync/atomic —— 原子操作（最轻量）
// =============================
// 适合简单的数值操作（计数器），比 Mutex 更高效
func atomicDemo() {
	fmt.Println("--- sync/atomic 原子操作 ---")
	var counter int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1) // ✅ 原子加，无需加锁
		}()
	}
	wg.Wait()
	fmt.Printf("  atomic 计数结果: %d ✓\n\n", atomic.LoadInt64(&counter))
}

// =============================
// 示例6：sync.Once —— 只执行一次（单例模式）
// =============================
var (
	instance *SafeMap
	once     sync.Once
)

func getInstance() *SafeMap {
	once.Do(func() { // 无论多少个 goroutine 调用，内部函数只执行一次
		fmt.Println("  初始化单例...")
		instance = &SafeMap{m: make(map[string]int)}
	})
	return instance
}

func onceDemo() {
	fmt.Println("--- sync.Once 单例模式 ---")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			getInstance()
		}()
	}
	wg.Wait()
	fmt.Println("  5 个 goroutine 并发调用，但初始化只执行了一次")
}

func main() {
	fmt.Println("=== sync 同步原语示例 ===")

	waitGroupDemo()
	raceConditionDemo()
	mutexDemo()
	rwMutexDemo()
	atomicDemo()
	onceDemo()

	fmt.Println("关键点总结:")
	fmt.Println("1. WaitGroup：等待一批 goroutine 完成，替代 time.Sleep")
	fmt.Println("2. Mutex：互斥锁，解决数据竞争（临界区保护）")
	fmt.Println("3. RWMutex：读多写少场景，读并发提升性能")
	fmt.Println("4. atomic：简单数值操作，比 Mutex 轻量高效")
	fmt.Println("5. Once：保证初始化代码只执行一次（并发安全的单例）")
	fmt.Println("\n建议：go build -race ./... 可检测数据竞争")
}

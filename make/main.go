package main

import "fmt"

func main() {
	demoSlice()
	demoMap()
	demoChannel()
}

// -------------------------------------------------------
// 1. make slice
// -------------------------------------------------------
func demoSlice() {
	fmt.Println("=== make slice ===")

	// make([]T, len, cap)
	// len=3: 初始3个可用元素(零值), cap=5: 底层数组预留5个位置
	s := make([]int, 3, 5)
	fmt.Printf("初始  len=%d cap=%d %v\n", len(s), cap(s), s)

	// append 不超过 cap, 不会重新分配底层数组
	s = append(s, 10, 20)
	fmt.Printf("追加2 len=%d cap=%d %v\n", len(s), cap(s), s)

	// 超出 cap 后, Go 自动扩容(通常翻倍)
	s = append(s, 30)
	fmt.Printf("超cap len=%d cap=%d %v\n", len(s), cap(s), s)

	// 预知容量时提前分配, 避免多次扩容
	preAlloc := make([]int, 0, 100) // len=0, cap=100
	for i := 0; i < 100; i++ {
		preAlloc = append(preAlloc, i)
	}
	fmt.Printf("预分配 len=%d cap=%d\n", len(preAlloc), cap(preAlloc))

	fmt.Println()
}

// -------------------------------------------------------
// 2. make map
// -------------------------------------------------------
func demoMap() {
	fmt.Println("=== make map ===")

	// 不预分配: make(map[K]V)
	m1 := make(map[string]int)
	m1["a"] = 1
	fmt.Printf("m1 = %v\n", m1)

	// 预分配桶数量(hint): make(map[K]V, hint)
	// 只是优化内存, 不限制实际容量
	m2 := make(map[string]int, 10)
	for i := 0; i < 5; i++ {
		key := fmt.Sprintf("key%d", i)
		m2[key] = i * i
	}
	fmt.Printf("m2 len=%d %v\n", len(m2), m2)

	// 读取不存在的 key 返回零值, 用 ok 判断
	val, ok := m2["missing"]
	fmt.Printf("missing key: val=%d ok=%v\n", val, ok)

	fmt.Println()
}

// -------------------------------------------------------
// 3. make channel
// -------------------------------------------------------
func demoChannel() {
	fmt.Println("=== make channel ===")

	// 无缓冲通道: 发送方阻塞直到接收方就绪
	unbuffered := make(chan int)
	go func() { unbuffered <- 42 }()
	fmt.Printf("无缓冲 recv: %d\n", <-unbuffered)

	// 有缓冲通道: 缓冲区未满时发送不阻塞
	buffered := make(chan string, 3)
	buffered <- "hello"
	buffered <- "world"
	fmt.Printf("有缓冲 len=%d cap=%d\n", len(buffered), cap(buffered))
	fmt.Printf("recv: %s, %s\n", <-buffered, <-buffered)

	fmt.Println()
}

package main

import (
	"fmt"
	"strings"
	"unsafe"
)

func main() {
	demoStringHeader()
	demoStringConvert()
	demoStringConcat()
	demoStringBuilder()
}

// -------------------------------------------------------
// 1. string 内部结构: 只有 指针+长度, 共 16 字节
// -------------------------------------------------------
func demoStringHeader() {
	fmt.Println("=== string 内部结构 ===")

	s := "Hello, Go!"
	// unsafe.Sizeof 只计算 header, 不含底层字节
	fmt.Printf("sizeof string header = %d bytes\n", unsafe.Sizeof(s))
	fmt.Printf("len(s) = %d (实际字节数)\n", len(s))

	// 多个变量引用同一底层数组, 不额外分配
	sub := s[7:] // "Go!" — 与 s 共享底层数组
	fmt.Printf("s   header addr  = %p\n", &s)
	fmt.Printf("sub header addr  = %p\n", &sub)
	// 两者 Data 指针指向同一块内存(偏移量不同)

	fmt.Println()
}

// -------------------------------------------------------
// 2. string <-> []byte 转换的内存行为
// -------------------------------------------------------
func demoStringConvert() {
	fmt.Println("=== string <-> []byte 转换 ===")

	s := "hello"

	// 常规转换: 会复制一份字节 (写安全)
	b := []byte(s)
	b[0] = 'H'
	fmt.Printf("修改 []byte 后: s=%q b=%q (互不影响)\n", s, b)

	// []byte -> string 同样复制
	s2 := string(b)
	fmt.Printf("重新转换: s2=%q\n", s2)

	// 编译器在某些场景会做"零拷贝"优化:
	//   map[string(b)] 查找, strings/bytes 比较等
	// 开发者无需手动处理, 了解即可
	m := map[string]int{"Hello": 1}
	fmt.Printf("map 查找(可能零拷贝): %d\n", m[string(b)])

	fmt.Println()
}

// -------------------------------------------------------
// 3. 字符串拼接的内存开销对比
// -------------------------------------------------------
func demoStringConcat() {
	fmt.Println("=== 字符串拼接开销 ===")

	// 方式1: += 每次产生新字符串(新分配)
	s := ""
	for i := 0; i < 5; i++ {
		s += fmt.Sprintf("item%d ", i)
	}
	fmt.Printf("+= 结果: %q\n", s)

	// 方式2: strings.Join — 预先计算总长, 只分配一次
	parts := []string{"foo", "bar", "baz", "qux"}
	joined := strings.Join(parts, "-")
	fmt.Printf("Join 结果: %q\n", joined)

	fmt.Println()
}

// -------------------------------------------------------
// 4. strings.Builder — 最优的大量拼接方式
// -------------------------------------------------------
func demoStringBuilder() {
	fmt.Println("=== strings.Builder ===")

	var sb strings.Builder
	// 预分配底层 buf, 避免自动扩容
	sb.Grow(64)

	for i := 0; i < 5; i++ {
		fmt.Fprintf(&sb, "line%d\n", i)
	}

	result := sb.String() // 零拷贝: 直接引用内部 buf
	fmt.Printf("Builder 容量 cap=%d 长度 len=%d\n", sb.Cap(), sb.Len())
	fmt.Printf("结果:\n%s", result)

	// Reset 复用 Builder, 保留底层 buf
	sb.Reset()
	fmt.Printf("Reset 后 cap=%d len=%d\n", sb.Cap(), sb.Len())

	fmt.Println()
}

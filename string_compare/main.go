package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	demoContentEqual()
	demoAddressEqual()
	demoSummary()
}

// -------------------------------------------------------
// 1. 内容相同: 用 == 或 reflect.DeepEqual
// -------------------------------------------------------
func demoContentEqual() {
	fmt.Println("=== 内容比较 ===")

	s1 := "hello"
	s2 := "hello"         // 编译器可能复用同一字面量
	s3 := string([]byte{'h', 'e', 'l', 'l', 'o'}) // 运行时构造, 独立内存

	// == 只比较内容(字节序列), 不关心底层地址
	fmt.Printf("s1 == s2 : %v\n", s1 == s2)
	fmt.Printf("s1 == s3 : %v\n", s1 == s3) // true, 内容相同即相等

	// reflect.DeepEqual 对 string 同样只比较内容
	fmt.Printf("DeepEqual(s1,s3): %v\n", reflect.DeepEqual(s1, s3))

	fmt.Println()
}

// -------------------------------------------------------
// 2. 地址相同: 取底层 Data 指针比较
// -------------------------------------------------------
func demoAddressEqual() {
	fmt.Println("=== 地址比较 ===")

	s1 := "hello"
	s2 := s1              // 浅拷贝, 共享底层数组
	s3 := string([]byte{'h', 'e', 'l', 'l', 'o'}) // 独立副本

	p1 := dataPtr(s1)
	p2 := dataPtr(s2)
	p3 := dataPtr(s3)

	fmt.Printf("s1 data ptr = %p\n", p1)
	fmt.Printf("s2 data ptr = %p\n", p2)
	fmt.Printf("s3 data ptr = %p\n", p3)

	fmt.Printf("\ns1 与 s2 地址相同: %v  (s2 := s1 浅拷贝)\n", p1 == p2)
	fmt.Printf("s1 与 s3 地址相同: %v  (s3 独立构造)\n", p1 == p3)
	fmt.Printf("s1 与 s3 内容相同: %v\n", s1 == s3)

	// 子串切片: 与原串共享底层数组, 但 Data 指针偏移
	sub := s1[1:3] // "el"
	pSub := dataPtr(sub)
	fmt.Printf("\ns1    data ptr = %p\n", p1)
	fmt.Printf("sub   data ptr = %p  (偏移 %d 字节)\n", pSub,
		uintptr(unsafe.Pointer(pSub))-uintptr(unsafe.Pointer(p1)))

	fmt.Println()
}

// dataPtr 返回字符串底层字节数组的起始指针
func dataPtr(s string) *byte {
	return unsafe.StringData(s)
}

// -------------------------------------------------------
// 3. 总结对比
// -------------------------------------------------------
func demoSummary() {
	fmt.Println("=== 总结 ===")

	a := "go"
	b := a
	c := string([]byte{'g', 'o'})

	fmt.Printf("%-20s %-10s %-10s\n", "", "a vs b", "a vs c")
	fmt.Printf("%-20s %-10v %-10v\n", "内容相同(==)", a == b, a == c)
	fmt.Printf("%-20s %-10v %-10v\n", "地址相同(dataPtr)",
		dataPtr(a) == dataPtr(b),
		dataPtr(a) == dataPtr(c))
}

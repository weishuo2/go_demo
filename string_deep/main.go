package main

import (
	"fmt"
	"strings"
	"unsafe"
)

func main() {
	demoStringImmutable()
	demoByteSliceEdit()
	demoBuilder()
}

// -------------------------------------------------------
// 1. string 是只读的
// -------------------------------------------------------
func demoStringImmutable() {
	fmt.Println("=== string 只读性 ===")

	s := "hello"
	// s[0] = 'H'  // 取消注释会编译报错: cannot assign to s[0]

	// 变量可以重新赋值(换指针), 但不是修改原字节
	before := unsafe.StringData(s) // 原底层数组地址
	s = "world"
	after := unsafe.StringData(s) // 新底层数组地址
	fmt.Printf("重新赋值前 data ptr = %p\n", before)
	fmt.Printf("重新赋值后 data ptr = %p\n", after)
	fmt.Printf("指针变了, 原 \"hello\" 字节未被修改\n")

	fmt.Println()
}

// -------------------------------------------------------
// 2. []byte 可写, 与 string 互转时会复制
// -------------------------------------------------------
func demoByteSliceEdit() {
	fmt.Println("=== []byte 可写 & 与 string 互转 ===")

	s := "hello"

	// string -> []byte: 复制一份字节, 可自由修改
	b := []byte(s)
	fmt.Printf("转换前: s=%q  b=%v\n", s, b)

	b[0] = 'H'
	b[4] = '!'
	fmt.Printf("修改后: s=%q  b=%q  (s 未受影响)\n", s, b)

	// []byte -> string: 再复制回来, 得到新字符串
	s2 := string(b)
	fmt.Printf("转回 string: s2=%q\n", s2)

	// 内存示意:
	// s  → [h][e][l][l][o]   (原始, 只读)
	//        ↓ 复制
	// b  → [H][e][l][l][!]   (独立副本, 可写)
	//        ↓ 复制
	// s2 → [H][e][l][l][!]   (新字符串, 只读)

	fmt.Println()
}

// -------------------------------------------------------
// 3. strings.Builder: 可写 + 可读 + 自动扩容
// -------------------------------------------------------
func demoBuilder() {
	fmt.Println("=== strings.Builder 可写/可读/自动扩容 ===")

	var sb strings.Builder

	// --- 写入方法 ---
	sb.WriteString("Hello")      // 追加字符串
	sb.WriteByte(',')            // 追加单个字节
	sb.WriteRune(' ')            // 追加 Unicode 字符
	fmt.Fprintf(&sb, "%s!", "Go") // 格式化追加
	fmt.Printf("写入后 len=%d cap=%d\n", sb.Len(), sb.Cap())

	// --- 读取 ---
	result := sb.String() // 零拷贝: 直接把内部 []byte 转成 string
	fmt.Printf("读取结果: %q\n", result)

	// --- 自动扩容演示 ---
	fmt.Println("\n--- 自动扩容过程 ---")
	var sb2 strings.Builder
	prevCap := sb2.Cap()
	for i := 0; i < 200; i++ {
		sb2.WriteByte('x')
		if sb2.Cap() != prevCap {
			fmt.Printf("len=%3d 时扩容: cap %d → %d\n", sb2.Len(), prevCap, sb2.Cap())
			prevCap = sb2.Cap()
		}
	}

	// --- Grow 手动预分配, 避免自动扩容 ---
	fmt.Println("\n--- Grow 预分配 ---")
	var sb3 strings.Builder
	sb3.Grow(200) // 一次性预留 200 字节
	capAfterGrow := sb3.Cap()
	for i := 0; i < 200; i++ {
		sb3.WriteByte('x')
	}
	fmt.Printf("Grow(200) 后 cap=%d, 写入200字节后 cap=%d (未扩容)\n",
		capAfterGrow, sb3.Cap())

	fmt.Println()
}

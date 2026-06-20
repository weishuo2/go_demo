package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	demoByteVsRune()
	demoBuilderModify()
	demoDeepCopy()
}

// -------------------------------------------------------
// 1. byte vs rune
// -------------------------------------------------------
func demoByteVsRune() {
	fmt.Println("=== byte vs rune ===")

	// byte  = uint8  : 1个字节, 只能表示 ASCII (0~127)
	// rune  = int32  : 4个字节, 表示一个 Unicode 码点

	s := "Hello,世界"

	fmt.Printf("字符串: %q\n", s)
	fmt.Printf("len(s) = %d  ← 字节数, 不是字符数\n", len(s))
	fmt.Printf("字符数 = %d  ← utf8.RuneCountInString\n\n", utf8.RuneCountInString(s))

	// 按 byte 遍历: 中文字符被拆成多个字节, 会乱码
	fmt.Println("--- 按 byte 遍历 (index, byte值) ---")
	for i := 0; i < len(s); i++ {
		fmt.Printf("  [%2d] byte=%3d  char=%q\n", i, s[i], s[i])
	}

	// 按 rune 遍历: 每次取一个完整的 Unicode 字符
	fmt.Println("\n--- 按 rune 遍历 (index, rune值) ---")
	for i, r := range s {
		fmt.Printf("  [%2d] rune=U+%04X  char=%q  size=%d字节\n",
			i, r, r, utf8.RuneLen(r))
	}

	// 直接转换
	var b byte = 'A' // uint8, 只放 ASCII
	var r rune = '世' // int32, 放任意 Unicode
	fmt.Printf("\nbyte 'A' = %d, rune '世' = U+%04X (%d)\n", b, r, r)

	fmt.Println()
}

// -------------------------------------------------------
// 2. 怎么修改 strings.Builder
// -------------------------------------------------------
func demoBuilderModify() {
	fmt.Println("=== 修改 strings.Builder ===")

	var sb strings.Builder

	// 写入
	sb.WriteString("Hello, World!")
	fmt.Printf("初始: %q\n", sb.String())

	// --- 方式1: Reset 清空后重写 ---
	sb.Reset()
	sb.WriteString("Hello, Go!")
	fmt.Printf("Reset重写: %q\n", sb.String())

	// --- 方式2: 取出来改, 再写回去 ---
	// Builder 没有直接修改某个字节的方法
	// 正确做法: String() 取出 → []byte 修改 → Reset 重写
	content := []byte(sb.String()) // 取出并复制
	content[7] = 'g'               // 修改 'G' -> 'g'
	sb.Reset()
	sb.Write(content)
	fmt.Printf("取出修改再写回: %q\n", sb.String())

	// --- 方式3: 拼接新内容 (最常用) ---
	sb.Reset()
	sb.WriteString("prefix-")
	sb.WriteString("middle-")
	sb.WriteString("suffix")
	fmt.Printf("分段拼接: %q\n", sb.String())

	// --- 方式4: 截断末尾 N 个字节 ---
	full := sb.String()
	sb.Reset()
	sb.WriteString(full[:len(full)-7]) // 去掉末尾 "-suffix"
	fmt.Printf("截断末尾: %q\n", sb.String())

	fmt.Println()
}

// -------------------------------------------------------
// 3. 深拷贝字符串
// -------------------------------------------------------
func demoDeepCopy() {
	fmt.Println("=== 深拷贝字符串 ===")

	// ---- 先理解: string 赋值是浅拷贝 ----
	s1 := "hello"
	s2 := s1 // 只复制 header(指针+长度), 底层字节共享
	_ = s2
	// 但由于 string 不可变, 浅拷贝在实践中通常没问题

	// ---- 真正需要深拷贝的场景 ----
	// 当 string 是从一个大 []byte 切出来的子串时,
	// 即使只用一小段, 底层大数组也无法被 GC 回收

	// 模拟: 一个很大的数据块
	bigData := make([]byte, 1<<20) // 1 MB
	for i := range bigData {
		bigData[i] = 'x'
	}
	bigStr := string(bigData) // 1MB 字符串

	// 浅"截取": sub 持有 bigStr 底层数组的引用, 1MB 无法回收
	subShallow := bigStr[:5]

	// 深拷贝方式1: strings.Clone (Go 1.20+, 推荐)
	subClone := strings.Clone(subShallow)

	// 深拷贝方式2: string([]byte(...)) 手动复制
	subManual := string([]byte(subShallow))

	// 深拷贝方式3: strings.Builder
	var sb strings.Builder
	sb.WriteString(subShallow)
	subBuilder := sb.String()

	fmt.Printf("原始截取(浅): %q  与 bigStr 共享底层数组\n", subShallow)
	fmt.Printf("Clone  (深): %q  独立内存, bigStr 可被GC\n", subClone)
	fmt.Printf("Manual (深): %q  同上\n", subManual)
	fmt.Printf("Builder(深): %q  同上\n", subBuilder)

	fmt.Printf("\n三种深拷贝结果是否相同: %v\n",
		subClone == subManual && subManual == subBuilder)

	fmt.Println()
}

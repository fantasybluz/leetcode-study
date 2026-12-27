package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func flippingBits(n int) int {
	// 只翻轉低 32 位元：和 32 個 1 做 XOR。Go 的 ^ 放在兩數中間是 XOR，放在前面是取反
	return n ^ 0xFFFFFFFF
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, n int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, flippingBits(n))
	}
}

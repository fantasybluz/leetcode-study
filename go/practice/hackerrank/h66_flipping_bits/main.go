// 66. Flipping bits(翻轉位元)（簡單）
// 題目：https://www.hackerrank.com/challenges/flipping-bits/problem
// 測試：go test ./practice/hackerrank/h66_flipping_bits

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func flippingBits(n int) int {
	panic("TODO: 在這裡寫你的解法")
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

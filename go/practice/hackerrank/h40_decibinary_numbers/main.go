// 40. Decibinary Numbers(十進二進位數)（困難）
// 題目：https://www.hackerrank.com/challenges/decibinary-numbers/problem
// 測試：go test ./practice/hackerrank/h40_decibinary_numbers

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func decibinaryNumbers(x int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, x int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &x)
		fmt.Fprintln(out, decibinaryNumbers(x))
	}
}

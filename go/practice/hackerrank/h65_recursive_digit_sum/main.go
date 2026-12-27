// 65. Recursive Digit Sum(遞迴位數和)（中等）
// 題目：https://www.hackerrank.com/challenges/recursive-digit-sum/problem
// 測試：go test ./practice/hackerrank/h65_recursive_digit_sum

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func superDigit(n string, k int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n string
	var k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, superDigit(n, k))
}

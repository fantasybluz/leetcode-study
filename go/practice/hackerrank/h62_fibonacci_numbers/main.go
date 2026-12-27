// 62. Recursion: Fibonacci Numbers(遞迴：費氏數列)（簡單）
// 題目：https://www.hackerrank.com/challenges/ctci-fibonacci-numbers/problem
// 測試：go test ./practice/hackerrank/h62_fibonacci_numbers

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func fibonacci(n int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, fibonacci(n))
}

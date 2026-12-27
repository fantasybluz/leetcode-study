// 23. Special String Again(特殊子字串計數)（中等）
// 題目：https://www.hackerrank.com/challenges/special-palindrome-again/problem
// 測試：go test ./practice/hackerrank/h23_special_string_again

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func substrCount(n int, s string) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	var s string
	fmt.Fscan(in, &n, &s)
	fmt.Fprintln(out, substrCount(n, s))
}

// 4. Repeated String(重複字串)（簡單）
// 題目：https://www.hackerrank.com/challenges/repeated-string/problem
// 測試：go test ./practice/hackerrank/h04_repeated_string

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func repeatedString(s string, n int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s string
	var n int
	fmt.Fscan(in, &s, &n)
	fmt.Fprintln(out, repeatedString(s, n))
}

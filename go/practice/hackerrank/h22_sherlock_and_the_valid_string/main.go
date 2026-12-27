// 22. Sherlock and the Valid String(夏洛克與有效字串)（中等）
// 題目：https://www.hackerrank.com/challenges/sherlock-and-valid-string/problem
// 測試：go test ./practice/hackerrank/h22_sherlock_and_the_valid_string

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func isValid(s string) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s string
	fmt.Fscan(in, &s)
	fmt.Fprintln(out, isValid(s))
}

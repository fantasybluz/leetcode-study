// 41. Balanced Brackets(括號是否平衡)（中等）
// 題目：https://www.hackerrank.com/challenges/balanced-brackets/problem
// 測試：go test ./practice/hackerrank/h41_balanced_brackets

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func isBalanced(s string) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	var s string
	fmt.Fscan(in, &n)
	for ; n > 0; n-- {
		fmt.Fscan(in, &s)
		fmt.Fprintln(out, isBalanced(s))
	}
}

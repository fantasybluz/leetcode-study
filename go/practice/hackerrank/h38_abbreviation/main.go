// 38. Abbreviation(縮寫轉換)（中等）
// 題目：https://www.hackerrank.com/challenges/abbr/problem
// 測試：go test ./practice/hackerrank/h38_abbreviation

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func abbreviation(a, b string) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	var a, b string
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &a, &b)
		fmt.Fprintln(out, abbreviation(a, b))
	}
}

// 11. Two Strings(兩個字串)（簡單）
// 題目：https://www.hackerrank.com/challenges/two-strings/problem
// 測試：go test ./practice/hackerrank/h11_two_strings

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func twoStrings(s1, s2 string) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var p int
	var s1, s2 string
	fmt.Fscan(in, &p)
	for ; p > 0; p-- {
		fmt.Fscan(in, &s1, &s2)
		fmt.Fprintln(out, twoStrings(s1, s2))
	}
}

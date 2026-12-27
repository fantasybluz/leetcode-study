// 24. Common Child(共同子孫)（中等）
// 題目：https://www.hackerrank.com/challenges/common-child/problem
// 測試：go test ./practice/hackerrank/h24_common_child

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func commonChild(s1, s2 string) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s1, s2 string
	fmt.Fscan(in, &s1, &s2)
	fmt.Fprintln(out, commonChild(s1, s2))
}

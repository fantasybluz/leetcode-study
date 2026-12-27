// 63. Recursion: Davis' Staircase(遞迴：Davis 的樓梯)（中等）
// 題目：https://www.hackerrank.com/challenges/ctci-recursive-staircase/problem
// 測試：go test ./practice/hackerrank/h63_davis_staircase

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func stepPerms(n int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var s, n int
	fmt.Fscan(in, &s)
	for ; s > 0; s-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, stepPerms(n))
	}
}

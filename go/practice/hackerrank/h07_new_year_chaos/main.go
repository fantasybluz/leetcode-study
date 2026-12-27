// 7. New Year Chaos(新年大混亂)（中等）
// 題目：https://www.hackerrank.com/challenges/new-year-chaos/problem
// 測試：go test ./practice/hackerrank/h07_new_year_chaos

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式（範本是直接印出，這裡改成回傳字串）
func minimumBribes(q []int) string {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var t, n int
	fmt.Fscan(in, &t)
	for ; t > 0; t-- {
		fmt.Fscan(in, &n)
		fmt.Fprintln(out, minimumBribes(readInts(in, n)))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

// 28. Max Min(最大最小差)（中等）
// 題目：https://www.hackerrank.com/challenges/angry-children/problem
// 測試：go test ./practice/hackerrank/h28_max_min

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maxMin(k int, arr []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, maxMin(k, readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

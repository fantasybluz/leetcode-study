// 19. Merge Sort: Counting Inversions(合併排序：逆序對計數)（困難）
// 題目：https://www.hackerrank.com/challenges/ctci-merge-sort/problem
// 測試：go test ./practice/hackerrank/h19_counting_inversions

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func countInversions(arr []int) int {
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
		fmt.Fprintln(out, countInversions(readInts(in, n)))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

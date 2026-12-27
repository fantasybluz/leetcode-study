// 25. Minimum Absolute Difference in an Array(陣列中的最小絕對差)（簡單）
// 題目：https://www.hackerrank.com/challenges/minimum-absolute-difference-in-an-array/problem
// 測試：go test ./practice/hackerrank/h25_minimum_absolute_difference

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minimumAbsoluteDifference(arr []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, minimumAbsoluteDifference(readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

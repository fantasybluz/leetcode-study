// 51. Matrix(拆路隔離機器)（困難）
// 題目：https://www.hackerrank.com/challenges/matrix/problem
// 測試：go test ./practice/hackerrank/h51_matrix

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minTime(roads [][]int, machines []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	roads := make([][]int, n-1)
	for i := range roads {
		roads[i] = readInts(in, 3)
	}
	fmt.Fprintln(out, minTime(roads, readInts(in, k)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

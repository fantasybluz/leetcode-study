// 9. Array Manipulation(陣列區間加值)（困難）
// 題目：https://www.hackerrank.com/challenges/crush/problem
// 測試：go test ./practice/hackerrank/h09_array_manipulation

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func arrayManipulation(n int, queries [][]int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, m int
	fmt.Fscan(in, &n, &m)
	queries := make([][]int, m)
	for i := range queries {
		queries[i] = readInts(in, 3)
	}
	fmt.Fprintln(out, arrayManipulation(n, queries))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

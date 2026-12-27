// 14. Frequency Queries(頻率查詢)（中等）
// 題目：https://www.hackerrank.com/challenges/frequency-queries/problem
// 測試：go test ./practice/hackerrank/h14_frequency_queries

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func freqQuery(queries [][]int) []int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	fmt.Fscan(in, &q)
	queries := make([][]int, q)
	for i := range queries {
		queries[i] = readInts(in, 2)
	}
	for _, x := range freqQuery(queries) {
		fmt.Fprintln(out, x)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

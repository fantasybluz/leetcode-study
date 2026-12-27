package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func arrayManipulation(n int, queries [][]int) int {
	diff := make([]int, n+2) // 差分陣列，1-based
	for _, q := range queries {
		diff[q[0]] += q[2]
		diff[q[1]+1] -= q[2]
	}
	cur, best := 0, 0
	for i := 1; i <= n; i++ {
		cur += diff[i] // 前綴和就是位置 i 的實際值
		best = max(best, cur)
	}
	return best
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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

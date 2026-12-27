package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func maxMin(k int, arr []int) int {
	sort.Ints(arr)
	best := math.MaxInt
	// 排序後最佳的 k 個數一定是連續的一段
	for i := 0; i+k <= len(arr); i++ {
		best = min(best, arr[i+k-1]-arr[i])
	}
	return best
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

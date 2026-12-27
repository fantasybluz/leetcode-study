package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func minimumAbsoluteDifference(arr []int) int {
	sort.Ints(arr)
	best := math.MaxInt
	// 排序後最小差一定出現在相鄰兩數
	for i := 1; i < len(arr); i++ {
		best = min(best, arr[i]-arr[i-1])
	}
	return best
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

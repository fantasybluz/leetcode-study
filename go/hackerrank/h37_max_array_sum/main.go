package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maxSubsetSum(arr []int) int {
	if len(arr) == 1 {
		return arr[0]
	}
	// prev2 = dp[i-2], prev1 = dp[i-1]
	prev2, prev1 := arr[0], max(arr[0], arr[1])
	for _, x := range arr[2:] {
		prev2, prev1 = prev1, max(prev1, max(prev2+x, x))
	}
	return prev1
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, maxSubsetSum(readInts(in, n)))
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

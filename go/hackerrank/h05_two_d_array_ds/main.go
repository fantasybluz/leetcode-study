package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

// HackerRank 上只要實作這個函式
func hourglassSum(arr [][]int) int {
	best := math.MinInt // 數值可能全為負，不能從 0 開始
	for i := 0; i+2 < 6; i++ {
		for j := 0; j+2 < 6; j++ {
			s := arr[i][j] + arr[i][j+1] + arr[i][j+2] +
				arr[i+1][j+1] +
				arr[i+2][j] + arr[i+2][j+1] + arr[i+2][j+2]
			best = max(best, s)
		}
	}
	return best
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	arr := make([][]int, 6)
	for i := range arr {
		arr[i] = readInts(in, 6)
	}
	fmt.Fprintln(out, hourglassSum(arr))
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

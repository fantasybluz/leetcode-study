package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func candies(n int, arr []int) int {
	c := make([]int, n)
	// 由左往右：比左邊高分就要比左邊多
	for i := range arr {
		c[i] = 1
		if i > 0 && arr[i] > arr[i-1] {
			c[i] = c[i-1] + 1
		}
	}
	// 由右往左：比右邊高分就要比右邊多
	sum := c[n-1]
	for i := n - 2; i >= 0; i-- {
		if arr[i] > arr[i+1] {
			c[i] = max(c[i], c[i+1]+1)
		}
		sum += c[i]
	}
	return sum
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, candies(n, readInts(in, n)))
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

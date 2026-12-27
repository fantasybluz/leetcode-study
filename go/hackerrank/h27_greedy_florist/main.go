package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func getMinimumCost(k int, c []int) int {
	sort.Sort(sort.Reverse(sort.IntSlice(c))) // 貴的先買，乘數最小
	total := 0
	for i, price := range c {
		total += (i/k + 1) * price // 第 i/k 輪，每人已買 i/k 朵
	}
	return total
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, getMinimumCost(k, readInts(in, n)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func maximumToys(prices []int, k int) int {
	sort.Ints(prices) // 先買最便宜的，數量最多
	toys := 0
	for _, p := range prices {
		if p > k {
			break
		}
		k -= p
		toys++
	}
	return toys
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, maximumToys(readInts(in, n), k))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func maximumSum(a []int, m int) int {
	// Go 沒有 TreeSet，改成把所有前綴和排序後只看相鄰的，一樣是 O(n log n)
	type prefix struct{ sum, idx int }
	pre := make([]prefix, len(a))
	sum, best := 0, 0
	for i, x := range a {
		sum = (sum + x%m) % m
		pre[i] = prefix{sum, i}
		best = max(best, sum) // 從開頭到目前這段
	}
	sort.Slice(pre, func(i, j int) bool {
		if pre[i].sum != pre[j].sum {
			return pre[i].sum < pre[j].sum
		}
		return pre[i].idx < pre[j].idx
	})
	for i := 1; i < len(pre); i++ {
		// 較大的前綴出現得比較早，相減取餘數後最接近 m
		if pre[i].idx < pre[i-1].idx {
			best = max(best, pre[i-1].sum-pre[i].sum+m)
		}
	}
	return best
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, n, m int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &n, &m)
		fmt.Fprintln(out, maximumSum(readInts(in, n), m))
	}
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

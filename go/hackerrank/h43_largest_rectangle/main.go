package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func largestRectangle(h []int) int {
	n, best := len(h), 0
	st := []int{} // 存索引
	for i := 0; i <= n; i++ {
		cur := 0 // 高度 0 的哨兵
		if i < n {
			cur = h[i]
		}
		for len(st) > 0 && h[st[len(st)-1]] >= cur {
			height := h[st[len(st)-1]]
			st = st[:len(st)-1]
			left := -1
			if len(st) > 0 {
				left = st[len(st)-1]
			}
			best = max(best, height*(i-left-1))
		}
		st = append(st, i)
	}
	return best
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n int
	fmt.Fscan(in, &n)
	fmt.Fprintln(out, largestRectangle(readInts(in, n)))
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

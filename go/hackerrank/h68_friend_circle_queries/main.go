package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maxCircle(queries [][]int) []int {
	parent, size := make(map[int]int), make(map[int]int) // 人的編號可能到 1e9，用 map 存
	find := func(x int) int {
		if _, ok := parent[x]; !ok { // 第一次出現，自成一圈
			parent[x], size[x] = x, 1
		}
		for parent[x] != x {
			parent[x] = parent[parent[x]] // 路徑壓縮
			x = parent[x]
		}
		return x
	}
	res := make([]int, 0, len(queries))
	best := 0
	for _, q := range queries {
		a, b := find(q[0]), find(q[1])
		if a != b {
			if size[a] < size[b] {
				a, b = b, a // 小的接到大的底下
			}
			parent[b] = a
			size[a] += size[b]
		}
		best = max(best, size[a]) // 圈子只會合併不會拆，最大值只增不減
		res = append(res, best)
	}
	return res
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	fmt.Fscan(in, &q)
	queries := make([][]int, q)
	for i := range queries {
		queries[i] = readInts(in, 2)
	}
	for _, x := range maxCircle(queries) {
		fmt.Fprintln(out, x)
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

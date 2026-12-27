package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

// HackerRank 上只要實作這個函式
func minTime(roads [][]int, machines []int) int {
	n := len(roads) + 1 // 樹有 n-1 條邊
	parent := make([]int, n)
	hasMachine := make([]bool, n) // 這個連通塊裡是否已經有機器
	for i := range parent {
		parent[i] = i
	}
	for _, m := range machines {
		hasMachine[m] = true
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	// 由大到小「保留」道路，會把兩台機器連起來的那條才拆
	sort.Slice(roads, func(i, j int) bool { return roads[i][2] > roads[j][2] })
	total := 0
	for _, r := range roads {
		a, b := find(r[0]), find(r[1])
		if hasMachine[a] && hasMachine[b] {
			total += r[2]
		} else {
			parent[a] = b
			hasMachine[b] = hasMachine[a] || hasMachine[b]
		}
	}
	return total
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	roads := make([][]int, n-1)
	for i := range roads {
		roads[i] = readInts(in, 3)
	}
	fmt.Fprintln(out, minTime(roads, readInts(in, k)))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

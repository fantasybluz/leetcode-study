package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func roadsAndLibraries(n, cLib, cRoad int, cities [][]int) int {
	if cLib <= cRoad {
		return n * cLib // 每個城市各蓋一座
	}
	parent := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]] // 路徑壓縮
			x = parent[x]
		}
		return x
	}
	components := n
	for _, e := range cities {
		if a, b := find(e[0]), find(e[1]); a != b {
			parent[a] = b
			components--
		}
	}
	// 每個連通塊：1 座圖書館 + (大小 - 1) 條路
	return components*cLib + (n-components)*cRoad
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, n, m, cLib, cRoad int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &n, &m, &cLib, &cRoad)
		cities := make([][]int, m)
		for i := range cities {
			cities[i] = readInts(in, 2)
		}
		fmt.Fprintln(out, roadsAndLibraries(n, cLib, cRoad, cities))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

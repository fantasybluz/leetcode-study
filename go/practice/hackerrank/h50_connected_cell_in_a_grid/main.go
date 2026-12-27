// 50. DFS: Connected Cell in a Grid(最大連通區塊)（困難）
// 題目：https://www.hackerrank.com/challenges/ctci-connected-cell-in-a-grid/problem
// 測試：go test ./practice/hackerrank/h50_connected_cell_in_a_grid

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maxRegion(grid [][]int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, m int
	fmt.Fscan(in, &n, &m)
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = readInts(in, m)
	}
	fmt.Fprintln(out, maxRegion(grid))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

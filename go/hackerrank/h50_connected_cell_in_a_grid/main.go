package main

import (
	"bufio"
	"fmt"
	"os"
)

// 從 (r, c) 出發把整塊相連的 1 標成 0，回傳這塊的大小
func dfs(grid [][]int, r, c int) int {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[0]) || grid[r][c] == 0 {
		return 0
	}
	grid[r][c] = 0
	size := 1
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ { // 8 個方向（含斜角）；自己已經變 0，不用特別跳過
			size += dfs(grid, r+dr, c+dc)
		}
	}
	return size
}

// HackerRank 上只要實作這個函式
func maxRegion(grid [][]int) int {
	best := 0
	for r := range grid {
		for c := range grid[r] {
			best = max(best, dfs(grid, r, c))
		}
	}
	return best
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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

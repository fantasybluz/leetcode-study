// 45. Castle on the Grid(城堡棋盤最少步數)（中等）
// 題目：https://www.hackerrank.com/challenges/castle-on-the-grid/problem
// 測試：go test ./practice/hackerrank/h45_castle_on_the_grid

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minimumMoves(grid []string, startX, startY, goalX, goalY int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, startX, startY, goalX, goalY int
	fmt.Fscan(in, &n)
	grid := make([]string, n)
	for i := range grid {
		fmt.Fscan(in, &grid[i])
	}
	fmt.Fscan(in, &startX, &startY, &goalX, &goalY)
	fmt.Fprintln(out, minimumMoves(grid, startX, startY, goalX, goalY))
}

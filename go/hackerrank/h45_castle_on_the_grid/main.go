package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func minimumMoves(grid []string, startX, startY, goalX, goalY int) int {
	type point struct{ r, c int }
	n := len(grid)
	start, goal := point{startX, startY}, point{goalX, goalY}
	dist := map[point]int{start: 0} // struct 可以直接當 map 的 key
	dirs := []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for q := []point{start}; len(q) > 0; q = q[1:] {
		cur := q[0]
		if cur == goal {
			return dist[cur]
		}
		for _, d := range dirs {
			// 一路滑到撞牆或出界，沿途每一格都是多 1 步可到
			next := point{cur.r + d.r, cur.c + d.c}
			for next.r >= 0 && next.r < n && next.c >= 0 && next.c < n && grid[next.r][next.c] != 'X' {
				if _, seen := dist[next]; !seen {
					dist[next] = dist[cur] + 1
					q = append(q, next)
				}
				next.r += d.r
				next.c += d.c
			}
		}
	}
	return -1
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

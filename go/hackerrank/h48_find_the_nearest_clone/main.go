package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func findShortest(graphNodes int, graphFrom, graphTo, ids []int, val int) int {
	adj := make([][]int, graphNodes+1)
	for i, u := range graphFrom {
		v := graphTo[i]
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}
	// 多源 BFS：所有顏色為 val 的節點同時當起點；src 為 0 代表還沒走過
	dist, src := make([]int, graphNodes+1), make([]int, graphNodes+1)
	q := []int{}
	for i, color := range ids {
		if color == val {
			src[i+1] = i + 1
			q = append(q, i+1)
		}
	}
	best := -1
	for ; len(q) > 0; q = q[1:] {
		u := q[0]
		for _, w := range adj[u] {
			if src[w] == 0 {
				dist[w] = dist[u] + 1
				src[w] = src[u]
				q = append(q, w)
			} else if src[w] != src[u] {
				// 兩個不同起點的範圍碰頭
				if d := dist[u] + dist[w] + 1; best == -1 || d < best {
					best = d
				}
			}
		}
	}
	return best
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, m, val int
	fmt.Fscan(in, &n, &m)
	from, to := make([]int, m), make([]int, m)
	for i := range from {
		fmt.Fscan(in, &from[i], &to[i])
	}
	ids := readInts(in, n)
	fmt.Fscan(in, &val)
	fmt.Fprintln(out, findShortest(n, from, to, ids, val))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

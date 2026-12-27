package main

import (
	"bufio"
	"fmt"
	"os"
)

type graph struct {
	adj [][]int
}

func newGraph(n int) *graph {
	return &graph{adj: make([][]int, n)}
}

func (g *graph) addEdge(u, v int) { // 無向圖，兩邊都要加
	g.adj[u] = append(g.adj[u], v)
	g.adj[v] = append(g.adj[v], u)
}

func (g *graph) shortestReach(start int) []int {
	dist := make([]int, len(g.adj))
	for i := range dist {
		dist[i] = -1
	}
	dist[start] = 0
	for q := []int{start}; len(q) > 0; q = q[1:] {
		u := q[0]
		for _, v := range g.adj[u] {
			if dist[v] == -1 {
				dist[v] = dist[u] + 6 // 每條邊長度固定是 6
				q = append(q, v)
			}
		}
	}
	return dist
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var queries, n, m, u, v, start int
	fmt.Fscan(in, &queries)
	for ; queries > 0; queries-- {
		fmt.Fscan(in, &n, &m)
		g := newGraph(n)
		for ; m > 0; m-- {
			fmt.Fscan(in, &u, &v)
			g.addEdge(u-1, v-1) // 題目節點從 1 起算
		}
		fmt.Fscan(in, &start)
		dist := g.shortestReach(start - 1)
		printInts(out, append(dist[:start-1], dist[start:]...)) // 起點本身不輸出
	}
}

// 印成一行，以空白分隔
func printInts(out *bufio.Writer, a []int) {
	for i, x := range a {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, x)
	}
	fmt.Fprintln(out)
}

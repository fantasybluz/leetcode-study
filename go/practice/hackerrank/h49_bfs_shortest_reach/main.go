// 49. BFS: Shortest Reach in a Graph(BFS 最短距離)（困難）
// 題目：https://www.hackerrank.com/challenges/ctci-bfs-shortest-reach/problem
// 測試：go test ./practice/hackerrank/h49_bfs_shortest_reach

package main

import (
	"bufio"
	"fmt"
	"os"
)

type graph struct {
	// TODO: 需要哪些欄位？
}

func newGraph(n int) *graph {
	panic("TODO: 在這裡寫你的解法")
}

func (g *graph) addEdge(u, v int) {
	panic("TODO: 在這裡寫你的解法")
}

func (g *graph) shortestReach(start int) []int {
	panic("TODO: 在這裡寫你的解法")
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

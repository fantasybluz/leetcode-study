package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func balancedForest(c []int, edges [][]int) int {
	n := len(c)
	g := make([][]int, n)
	for _, e := range edges {
		u, v := e[0]-1, e[1]-1
		g[u] = append(g[u], v)
		g[v] = append(g[v], u)
	}
	// 第一次 DFS：求每個子樹的總和
	sub := make([]int, n)
	var total func(u, parent int) int
	total = func(u, parent int) int {
		sub[u] = c[u]
		for _, v := range g[u] {
			if v != parent {
				sub[u] += total(v, u)
			}
		}
		return sub[u]
	}
	sum := total(0, -1)
	best := -1
	update := func(x int) {
		if best == -1 || x < best {
			best = x
		}
	}
	// anc：目前 DFS 路徑上的祖先子樹和；vis：已經走完、和目前節點不相交的子樹和
	anc, vis := map[int]int{sum: 1}, make(map[int]int)
	// 第二次 DFS：進入時檢查，離開時從 anc 移到 vis
	var dfs func(u, parent int)
	dfs = func(u, parent int) {
		for _, v := range g[u] {
			if v == parent {
				continue
			}
			s := sub[v]
			if 2*s == sum {
				update(s) // 只切一刀，新節點自成一棵樹
			}
			// v 是兩棵相等的樹之一，另一棵也是 s，剩下 sum-2s 補到 s
			if 3*s >= sum && (vis[s] > 0 || vis[sum-2*s] > 0 || anc[2*s] > 0 || anc[sum-s] > 0) {
				update(3*s - sum)
			}
			// v 是被補的那棵，其餘兩棵各 (sum-s)/2
			if h := (sum - s) / 2; (sum-s)%2 == 0 && 3*s <= sum && (vis[h] > 0 || anc[h+s] > 0) {
				update(h - s)
			}
			anc[s]++
			dfs(v, u)
			anc[s]--
			vis[s]++
		}
	}
	dfs(0, -1)
	return best
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, n int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &n)
		c := readInts(in, n)
		edges := make([][]int, n-1)
		for i := range edges {
			edges[i] = readInts(in, 2)
		}
		fmt.Fprintln(out, balancedForest(c, edges))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

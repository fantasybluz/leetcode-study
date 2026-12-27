package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func swapNodes(indexes [][]int, queries []int) [][]int {
	n := len(indexes)
	// 節點編號 1..n，-1 代表沒有子節點
	left, right, depth := make([]int, n+1), make([]int, n+1), make([]int, n+1)
	for i, p := range indexes {
		left[i+1], right[i+1] = p[0], p[1]
	}
	// BFS 算每個節點的深度（根是 1）
	depth[1] = 1
	for q := []int{1}; len(q) > 0; q = q[1:] {
		u := q[0]
		for _, v := range []int{left[u], right[u]} {
			if v != -1 {
				depth[v] = depth[u] + 1
				q = append(q, v)
			}
		}
	}
	result := [][]int{}
	for _, k := range queries {
		// 深度是 k 的倍數就交換左右子樹
		for i := 1; i <= n; i++ {
			if depth[i]%k == 0 {
				left[i], right[i] = right[i], left[i]
			}
		}
		// Go 的堆疊會自動長大，中序走訪可以放心用遞迴
		order := make([]int, 0, n)
		var inorder func(u int)
		inorder = func(u int) {
			if u == -1 {
				return
			}
			inorder(left[u])
			order = append(order, u)
			inorder(right[u])
		}
		inorder(1)
		result = append(result, order)
	}
	return result
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, t int
	fmt.Fscan(in, &n)
	indexes := make([][]int, n)
	for i := range indexes {
		indexes[i] = readInts(in, 2)
	}
	fmt.Fscan(in, &t)
	for _, row := range swapNodes(indexes, readInts(in, t)) {
		printInts(out, row)
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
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

// 31. Swap Nodes [Algo](交換節點)（中等）
// 題目：https://www.hackerrank.com/challenges/swap-nodes-algo/problem
// 測試：go test ./practice/hackerrank/h31_swap_nodes

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func swapNodes(indexes [][]int, queries []int) [][]int {
	panic("TODO: 在這裡寫你的解法")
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

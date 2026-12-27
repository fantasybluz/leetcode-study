// 56. Balanced Forest(平衡森林)（困難）
// 題目：https://www.hackerrank.com/challenges/balanced-forest/problem
// 測試：go test ./practice/hackerrank/h56_balanced_forest

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func balancedForest(c []int, edges [][]int) int {
	panic("TODO: 在這裡寫你的解法")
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

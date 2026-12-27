// 48. Find the nearest clone(最近的同色節點)（中等）
// 題目：https://www.hackerrank.com/challenges/find-the-nearest-clone/problem
// 測試：go test ./practice/hackerrank/h48_find_the_nearest_clone

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func findShortest(graphNodes int, graphFrom, graphTo, ids []int, val int) int {
	panic("TODO: 在這裡寫你的解法")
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

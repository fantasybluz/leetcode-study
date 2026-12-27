// 47. Roads and Libraries(道路與圖書館)（中等）
// 題目：https://www.hackerrank.com/challenges/torque-and-development/problem
// 測試：go test ./practice/hackerrank/h47_roads_and_libraries

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func roadsAndLibraries(n, cLib, cRoad int, cities [][]int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, n, m, cLib, cRoad int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &n, &m, &cLib, &cRoad)
		cities := make([][]int, m)
		for i := range cities {
			cities[i] = readInts(in, 2)
		}
		fmt.Fprintln(out, roadsAndLibraries(n, cLib, cRoad, cities))
	}
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

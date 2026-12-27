// 33. Triple sum(三元組和)（中等）
// 題目：https://www.hackerrank.com/challenges/triple-sum/problem
// 測試：go test ./practice/hackerrank/h33_triple_sum

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func triplets(a, b, c []int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var la, lb, lc int
	fmt.Fscan(in, &la, &lb, &lc)
	a, b, c := readInts(in, la), readInts(in, lb), readInts(in, lc)
	fmt.Fprintln(out, triplets(a, b, c))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

// 13. Count Triplets(等比三元組計數)（中等）
// 題目：https://www.hackerrank.com/challenges/count-triplets-1/problem
// 測試：go test ./practice/hackerrank/h13_count_triplets

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func countTriplets(arr []int, r int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, r int
	fmt.Fscan(in, &n, &r)
	fmt.Fprintln(out, countTriplets(readInts(in, n), r))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

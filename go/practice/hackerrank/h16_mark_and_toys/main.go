// 16. Mark and Toys(馬克買玩具)（簡單）
// 題目：https://www.hackerrank.com/challenges/mark-and-toys/problem
// 測試：go test ./practice/hackerrank/h16_mark_and_toys

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func maximumToys(prices []int, k int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	fmt.Fprintln(out, maximumToys(readInts(in, n), k))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

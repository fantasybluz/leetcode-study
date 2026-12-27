// 26. Luck Balance(運氣平衡)（簡單）
// 題目：https://www.hackerrank.com/challenges/luck-balance/problem
// 測試：go test ./practice/hackerrank/h26_luck_balance

package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func luckBalance(k int, contests [][]int) int {
	panic("TODO: 在這裡寫你的解法")
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var n, k int
	fmt.Fscan(in, &n, &k)
	contests := make([][]int, n)
	for i := range contests {
		contests[i] = readInts(in, 2)
	}
	fmt.Fprintln(out, luckBalance(k, contests))
}

func readInts(in *bufio.Reader, n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

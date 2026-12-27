package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

const (
	maxV   = 300000 // 第 10^16 個數的十進位值約 28.5 萬
	digits = 20     // 2^19 > maxV
)

var (
	dp  [digits][maxV + 1]int // dp[p][v]：用最低 p 個位數湊出值 v 的方法數
	cum [maxV + 1]int         // cum[v]：十進位值 <= v 的總數
)

func precompute() {
	dp[0][0] = 1
	for p := 1; p < digits; p++ {
		w := 1 << (p - 1)
		for v := 0; v <= maxV; v++ {
			for d := 0; d <= 9 && d*w <= v; d++ {
				dp[p][v] += dp[p-1][v-d*w]
			}
		}
	}
	sum := 0
	for v := range cum {
		sum += dp[digits-1][v]
		cum[v] = sum
	}
}

// HackerRank 上只要實作這個函式
func decibinaryNumbers(x int) int {
	if cum[maxV] == 0 { // 第一次呼叫才建表，之後的查詢共用
		precompute()
	}
	// 1. 二分搜尋第一個 cum[v] >= x 的 v
	v := sort.Search(maxV, func(v int) bool { return cum[v] >= x })
	r := x
	if v > 0 {
		r -= cum[v-1]
	}
	// 2. 由高位往低位決定每一位數字
	result, rem := 0, v
	for p := digits - 2; p >= 0; p-- {
		w := 1 << p
		d := 0
		for r > dp[p][rem-d*w] {
			r -= dp[p][rem-d*w]
			d++
		}
		rem -= d * w
		result = result*10 + d
	}
	return result
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q, x int
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &x)
		fmt.Fprintln(out, decibinaryNumbers(x))
	}
}

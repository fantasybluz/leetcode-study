package main

import (
	"bufio"
	"fmt"
	"os"
)

// HackerRank 上只要實作這個函式
func abbreviation(a, b string) string {
	n, m := len(a), len(b)
	// dp[i][j]：a 的前 i 個字元能否變成 b 的前 j 個字元
	dp := make([][]bool, n+1)
	for i := range dp {
		dp[i] = make([]bool, m+1)
	}
	dp[0][0] = true
	for i := 0; i < n; i++ {
		lower := a[i] >= 'a' && a[i] <= 'z'
		upper := a[i]
		if lower {
			upper -= 'a' - 'A'
		}
		for j := 0; j <= m; j++ {
			if !dp[i][j] {
				continue
			}
			if lower { // 小寫字母可以直接刪掉
				dp[i+1][j] = true
			}
			if j < m && upper == b[j] { // 轉大寫後和 b[j] 相同就配對
				dp[i+1][j+1] = true
			}
		}
	}
	if dp[n][m] {
		return "YES"
	}
	return "NO"
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush() // 忘了 Flush 就不會輸出

	var q int
	var a, b string
	fmt.Fscan(in, &q)
	for ; q > 0; q-- {
		fmt.Fscan(in, &a, &b)
		fmt.Fprintln(out, abbreviation(a, b))
	}
}

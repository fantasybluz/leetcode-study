package p0062

func uniquePaths(m int, n int) int {
	dp := make([]int, n)
	for j := range dp {
		dp[j] = 1 // 第一列全是 1
	}
	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			dp[j] += dp[j-1] // 上方（舊值）+ 左方（新值）
		}
	}
	return dp[n-1]
}

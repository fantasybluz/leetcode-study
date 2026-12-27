package p0070

func climbStairs(n int) int {
	a, b := 1, 1 // a = dp[i-1], b = dp[i]
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

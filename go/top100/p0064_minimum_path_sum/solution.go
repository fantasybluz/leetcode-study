package p0064

func minPathSum(grid [][]int) int {
	dp := make([]int, len(grid[0]))
	for i, row := range grid {
		for j, x := range row {
			switch {
			case i == 0 && j == 0:
				dp[j] = x
			case i == 0:
				dp[j] = dp[j-1] + x // 第一列只能從左邊來
			case j == 0:
				dp[j] += x // 第一行只能從上面來
			default:
				dp[j] = min(dp[j], dp[j-1]) + x // 上方 vs 左方
			}
		}
	}
	return dp[len(dp)-1]
}

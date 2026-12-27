package p0198

func rob(nums []int) int {
	prev2, prev1 := 0, 0 // dp[i-2], dp[i-1]
	for _, x := range nums {
		prev2, prev1 = prev1, max(prev1, prev2+x) // 不偷 / 偷這間
	}
	return prev1
}

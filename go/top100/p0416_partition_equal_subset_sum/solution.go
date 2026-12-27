package p0416

func canPartition(nums []int) bool {
	sum := 0
	for _, x := range nums {
		sum += x
	}
	if sum%2 == 1 {
		return false
	}
	target := sum / 2
	dp := make([]bool, target+1)
	dp[0] = true
	for _, x := range nums {
		for j := target; j >= x; j-- { // 由大到小，確保每個數只用一次
			dp[j] = dp[j] || dp[j-x]
		}
		if dp[target] {
			return true
		}
	}
	return dp[target]
}

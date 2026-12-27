package p0053

func maxSubArray(nums []int) int {
	cur, best := nums[0], nums[0]
	for _, x := range nums[1:] {
		// 前面累積的和是負的就丟掉，從自己重新開始
		cur = max(x, cur+x)
		best = max(best, cur)
	}
	return best
}

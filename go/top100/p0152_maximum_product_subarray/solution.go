package p0152

func maxProduct(nums []int) int {
	// 中間乘積可能超過 64 位元，用 float64 避免溢位
	first := float64(nums[0])
	curMax, curMin, best := first, first, first
	for _, v := range nums[1:] {
		x := float64(v)
		a, b := curMax*x, curMin*x
		curMax = max(x, a, b) // 負負得正：最小值也可能變最大
		curMin = min(x, a, b)
		best = max(best, curMax)
	}
	return int(best)
}

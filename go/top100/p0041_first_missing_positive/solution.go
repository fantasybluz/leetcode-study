package p0041

func firstMissingPositive(nums []int) int {
	n := len(nums)
	// 把值 v(1..n) 放到索引 v-1 的位置
	for i := range nums {
		for nums[i] > 0 && nums[i] <= n && nums[nums[i]-1] != nums[i] {
			j := nums[i] - 1 // 先存起來，交換時索引才不會變
			nums[i], nums[j] = nums[j], nums[i]
		}
	}
	for i, x := range nums {
		if x != i+1 {
			return i + 1
		}
	}
	return n + 1
}

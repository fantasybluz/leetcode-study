package p0031

import "slices"

func nextPermutation(nums []int) {
	i := len(nums) - 2
	for i >= 0 && nums[i] >= nums[i+1] { // 找轉折點
		i--
	}
	if i >= 0 {
		j := len(nums) - 1
		for nums[j] <= nums[i] { // 右邊比 nums[i] 大的最小值
			j--
		}
		nums[i], nums[j] = nums[j], nums[i]
	}
	slices.Reverse(nums[i+1:]) // 尾巴改成最小（遞增）
}

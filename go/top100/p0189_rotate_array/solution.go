package p0189

import "slices"

func rotate(nums []int, k int) {
	k %= len(nums) // k 可能大於 n
	// 三次反轉：整體、前 k 個、後 n-k 個；子 slice 共用底層陣列，會改到原陣列
	slices.Reverse(nums)
	slices.Reverse(nums[:k])
	slices.Reverse(nums[k:])
}

package p0287

func findDuplicate(nums []int) int {
	// 第一階段：在環內相遇（Go 沒有 do-while，所以先各走一次）
	slow, fast := nums[0], nums[nums[0]]
	for slow != fast {
		slow = nums[slow]
		fast = nums[nums[fast]]
	}
	slow = 0 // 第二階段：找環的入口
	for slow != fast {
		slow = nums[slow]
		fast = nums[fast]
	}
	return slow
}

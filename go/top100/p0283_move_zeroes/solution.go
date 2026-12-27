package p0283

func moveZeroes(nums []int) {
	slow := 0 // 下一個非零元素要放的位置
	for fast := range nums {
		if nums[fast] != 0 {
			nums[slow], nums[fast] = nums[fast], nums[slow]
			slow++
		}
	}
}

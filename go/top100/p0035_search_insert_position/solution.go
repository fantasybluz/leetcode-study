package p0035

func searchInsert(nums []int, target int) int {
	lo, hi := 0, len(nums) // 左閉右開 [lo, hi)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid // mid 可能就是答案
		}
	}
	return lo // 第一個 >= target 的位置
}

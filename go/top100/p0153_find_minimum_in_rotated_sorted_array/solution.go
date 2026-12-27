package p0153

func findMin(nums []int) int {
	lo, hi := 0, len(nums)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			lo = mid + 1 // 最小值在右半
		} else {
			hi = mid // mid 可能就是最小值
		}
	}
	return nums[lo]
}

package p0015

import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	res := [][]int{}
	n := len(nums)
	for i := 0; i < n-2; i++ {
		if nums[i] > 0 {
			break // 最小值已大於 0，不可能湊成 0
		}
		if i > 0 && nums[i] == nums[i-1] {
			continue // 跳過重複的第一個數
		}
		l, r := i+1, n-1
		for l < r {
			sum := nums[i] + nums[l] + nums[r]
			if sum < 0 {
				l++
			} else if sum > 0 {
				r--
			} else {
				res = append(res, []int{nums[i], nums[l], nums[r]})
				for l < r && nums[l] == nums[l+1] { // 跳過重複
					l++
				}
				for l < r && nums[r] == nums[r-1] {
					r--
				}
				l++
				r--
			}
		}
	}
	return res
}

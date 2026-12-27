package p0300

import "slices"

func lengthOfLIS(nums []int) int {
	tails := []int{} // tails[k] = 長度 k+1 的遞增子序列的最小結尾
	for _, x := range nums {
		i, _ := slices.BinarySearch(tails, x) // 第一個 >= x 的位置
		if i == len(tails) {
			tails = append(tails, x) // 接在尾端，長度 +1
		} else {
			tails[i] = x
		}
	}
	return len(tails)
}

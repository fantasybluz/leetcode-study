package p0078

import "slices"

func subsets(nums []int) [][]int {
	res := [][]int{}
	path := []int{}
	var backtrack func(start int)
	backtrack = func(start int) {
		res = append(res, slices.Clone(path)) // 每個節點都是一個子集合
		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			backtrack(i + 1) // 只往後挑，避免重複
			path = path[:len(path)-1]
		}
	}
	backtrack(0)
	return res
}

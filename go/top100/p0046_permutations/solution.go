package p0046

import "slices"

func permute(nums []int) [][]int {
	res := [][]int{}
	path := []int{}
	used := make([]bool, len(nums))
	var backtrack func()
	backtrack = func() {
		if len(path) == len(nums) {
			res = append(res, slices.Clone(path)) // 要複製一份，否則底層陣列會被改掉
			return
		}
		for i, x := range nums {
			if used[i] {
				continue
			}
			used[i] = true
			path = append(path, x)
			backtrack()
			path = path[:len(path)-1] // 撤銷選擇
			used[i] = false
		}
	}
	backtrack()
	return res
}

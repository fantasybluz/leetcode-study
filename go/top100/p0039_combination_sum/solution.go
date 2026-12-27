package p0039

import "slices"

func combinationSum(candidates []int, target int) [][]int {
	slices.Sort(candidates)
	res := [][]int{}
	path := []int{}
	var backtrack func(start, remain int)
	backtrack = func(start, remain int) {
		if remain == 0 {
			res = append(res, slices.Clone(path))
			return
		}
		for i := start; i < len(candidates); i++ {
			if candidates[i] > remain {
				break // 已排序，後面只會更大
			}
			path = append(path, candidates[i])
			backtrack(i, remain-candidates[i]) // 傳 i：可重複使用
			path = path[:len(path)-1]
		}
	}
	backtrack(0, target)
	return res
}

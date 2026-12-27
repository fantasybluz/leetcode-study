package p0056

import "slices"

func merge(intervals [][]int) [][]int {
	slices.SortFunc(intervals, func(a, b []int) int { return a[0] - b[0] }) // 依起點排序
	res := [][]int{}
	for _, in := range intervals {
		if len(res) == 0 || res[len(res)-1][1] < in[0] {
			res = append(res, []int{in[0], in[1]}) // 不重疊，開新區間
		} else {
			last := res[len(res)-1]       // slice 共用底層陣列，改 last 就是改 res
			last[1] = max(last[1], in[1]) // 重疊，延長終點
		}
	}
	return res
}

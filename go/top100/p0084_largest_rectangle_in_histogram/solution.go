package p0084

func largestRectangleArea(heights []int) int {
	n, best := len(heights), 0
	st := []int{} // 存索引，高度由底到頂遞增
	for i := 0; i <= n; i++ {
		h := 0 // 最後補一根高度 0 的柱子
		if i < n {
			h = heights[i]
		}
		for len(st) > 0 && h < heights[st[len(st)-1]] {
			height := heights[st[len(st)-1]]
			st = st[:len(st)-1]
			left := -1 // 左邊第一根更矮的
			if len(st) > 0 {
				left = st[len(st)-1]
			}
			best = max(best, height*(i-left-1))
		}
		st = append(st, i)
	}
	return best
}

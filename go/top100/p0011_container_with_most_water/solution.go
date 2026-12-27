package p0011

func maxArea(height []int) int {
	l, r, best := 0, len(height)-1, 0
	for l < r {
		best = max(best, min(height[l], height[r])*(r-l))
		// 移動較矮的一邊，才有機會變大
		if height[l] < height[r] {
			l++
		} else {
			r--
		}
	}
	return best
}

package p0042

func trap(height []int) int {
	l, r := 0, len(height)-1
	leftMax, rightMax, water := 0, 0, 0
	for l < r {
		leftMax = max(leftMax, height[l])
		rightMax = max(rightMax, height[r])
		// 較矮的一側，水位由它自己的最大值決定
		if leftMax < rightMax {
			water += leftMax - height[l]
			l++
		} else {
			water += rightMax - height[r]
			r--
		}
	}
	return water
}

package p0239

func maxSlidingWindow(nums []int, k int) []int {
	dq := []int{} // 存索引，對應的值由大到小
	res := make([]int, 0, len(nums)-k+1)
	for i, x := range nums {
		if len(dq) > 0 && dq[0] <= i-k {
			dq = dq[1:] // 移除已滑出視窗的
		}
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= x {
			dq = dq[:len(dq)-1] // 比新值小的不可能再當最大
		}
		dq = append(dq, i)
		if i >= k-1 {
			res = append(res, nums[dq[0]])
		}
	}
	return res
}

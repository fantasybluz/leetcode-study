package p0238

func productExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)
	res[0] = 1
	// 第一趟：res[i] = 左邊所有數的乘積
	for i := 1; i < n; i++ {
		res[i] = res[i-1] * nums[i-1]
	}
	// 第二趟：再乘上右邊所有數的乘積
	right := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= right
		right *= nums[i]
	}
	return res
}

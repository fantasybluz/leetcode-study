package p0045

func jump(nums []int) int {
	jumps, end, far := 0, 0, 0
	for i := 0; i < len(nums)-1; i++ {
		far = max(far, i+nums[i])
		if i == end { // 這一層走完，必須再跳一次
			jumps++
			end = far
		}
	}
	return jumps
}

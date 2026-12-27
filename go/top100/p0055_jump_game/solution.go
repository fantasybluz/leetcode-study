package p0055

func canJump(nums []int) bool {
	far := 0
	for i, x := range nums {
		if i > far {
			return false // 這格已經到不了
		}
		far = max(far, i+x)
		if far >= len(nums)-1 {
			return true
		}
	}
	return true
}

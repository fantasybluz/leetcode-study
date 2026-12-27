package p0136

func singleNumber(nums []int) int {
	x := 0
	for _, v := range nums {
		x ^= v // 成對的數字互相抵消
	}
	return x
}

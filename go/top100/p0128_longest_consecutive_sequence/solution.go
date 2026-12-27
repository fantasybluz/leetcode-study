package p0128

func longestConsecutive(nums []int) int {
	set := make(map[int]bool, len(nums))
	for _, x := range nums {
		set[x] = true
	}
	best := 0
	for x := range set {
		if set[x-1] {
			continue // 只從序列起點開始數
		}
		length := 1
		for set[x+length] {
			length++
		}
		best = max(best, length)
	}
	return best
}

package p0003

func lengthOfLongestSubstring(s string) int {
	var last [128]int // 每個字元上次出現的位置 + 1，0 代表沒出現過
	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		left = max(left, last[c]) // 重複了，左界跳到重複字元的下一格
		last[c] = right + 1
		best = max(best, right-left+1)
	}
	return best
}

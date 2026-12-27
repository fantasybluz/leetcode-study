package p0076

func minWindow(s string, t string) string {
	var need [128]int
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	missing := len(t) // 還缺幾個字元
	left, bestStart, bestLen := 0, 0, len(s)+1
	for right := 0; right < len(s); right++ {
		if need[s[right]] > 0 {
			missing--
		}
		need[s[right]]--
		for missing == 0 { // 視窗已涵蓋 t，嘗試縮小
			if right-left+1 < bestLen {
				bestLen = right - left + 1
				bestStart = left
			}
			need[s[left]]++
			if need[s[left]] > 0 {
				missing++ // 移出的是必要字元
			}
			left++
		}
	}
	if bestLen > len(s) {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}

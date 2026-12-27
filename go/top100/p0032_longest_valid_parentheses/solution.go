package p0032

func longestValidParentheses(s string) int {
	st := []int{-1} // 分隔點：最後一個無法配對的位置
	best := 0
	for i := range s {
		if s[i] == '(' {
			st = append(st, i)
			continue
		}
		st = st[:len(st)-1]
		if len(st) == 0 {
			st = append(st, i) // 這個 ')' 配不到，當新分隔點
		} else {
			best = max(best, i-st[len(st)-1])
		}
	}
	return best
}

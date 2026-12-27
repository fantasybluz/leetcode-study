package p0394

import "strings"

func decodeString(s string) string {
	counts := []int{}
	strs := []string{}
	cur := ""
	k := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			k = k*10 + int(c-'0') // 多位數
		case c == '[':
			counts = append(counts, k) // 保存外層狀態
			strs = append(strs, cur)
			k, cur = 0, ""
		case c == ']':
			last := len(counts) - 1
			cur = strs[last] + strings.Repeat(cur, counts[last])
			counts, strs = counts[:last], strs[:last]
		default:
			cur += string(c)
		}
	}
	return cur
}

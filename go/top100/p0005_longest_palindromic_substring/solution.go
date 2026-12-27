package p0005

func longestPalindrome(s string) string {
	start, maxLen := 0, 0
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			l--
			r++
		}
		if r-l-1 > maxLen { // 實際回文是 s[l+1..r-1]
			maxLen = r - l - 1
			start = l + 1
		}
	}
	for i := range s {
		expand(i, i)   // 奇數長度
		expand(i, i+1) // 偶數長度
	}
	return s[start : start+maxLen]
}

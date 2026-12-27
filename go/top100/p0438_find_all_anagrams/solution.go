package p0438

func findAnagrams(s string, p string) []int {
	res := []int{}
	n, m := len(s), len(p)
	if n < m {
		return res
	}
	var need, win [26]int
	for i := 0; i < m; i++ {
		need[p[i]-'a']++
		win[s[i]-'a']++
	}
	if win == need { // 陣列可以直接用 == 比較，slice 不行
		res = append(res, 0)
	}
	for i := m; i < n; i++ {
		win[s[i]-'a']++   // 右邊進一個
		win[s[i-m]-'a']-- // 左邊出一個
		if win == need {
			res = append(res, i-m+1)
		}
	}
	return res
}

package p0131

import "slices"

func partition(s string) [][]string {
	n := len(s)
	// pal[i][j]：s[i..j] 是否為回文
	pal := make([][]bool, n)
	for i := range pal {
		pal[i] = make([]bool, n)
	}
	for i := n - 1; i >= 0; i-- {
		for j := i; j < n; j++ {
			pal[i][j] = s[i] == s[j] && (j-i < 2 || pal[i+1][j-1])
		}
	}
	res := [][]string{}
	path := []string{}
	var backtrack func(start int)
	backtrack = func(start int) {
		if start == n {
			res = append(res, slices.Clone(path))
			return
		}
		for end := start; end < n; end++ {
			if !pal[start][end] {
				continue
			}
			path = append(path, s[start:end+1])
			backtrack(end + 1)
			path = path[:len(path)-1]
		}
	}
	backtrack(0)
	return res
}

package p0022

func generateParenthesis(n int) []string {
	res := []string{}
	path := make([]byte, 0, 2*n)
	var backtrack func(open, closed int)
	backtrack = func(open, closed int) {
		if len(path) == 2*n {
			res = append(res, string(path))
			return
		}
		if open < n { // 左括號還沒用完
			path = append(path, '(')
			backtrack(open+1, closed)
			path = path[:len(path)-1]
		}
		if closed < open { // 右括號不能多於左括號
			path = append(path, ')')
			backtrack(open, closed+1)
			path = path[:len(path)-1]
		}
	}
	backtrack(0, 0)
	return res
}

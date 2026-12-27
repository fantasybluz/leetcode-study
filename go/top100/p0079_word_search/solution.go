package p0079

func exist(board [][]byte, word string) bool {
	m, n := len(board), len(board[0])
	var dfs func(r, c, k int) bool
	dfs = func(r, c, k int) bool {
		if r < 0 || r >= m || c < 0 || c >= n || board[r][c] != word[k] {
			return false
		}
		if k == len(word)-1 {
			return true
		}
		saved := board[r][c]
		board[r][c] = '#' // 標記已走過
		found := dfs(r+1, c, k+1) || dfs(r-1, c, k+1) ||
			dfs(r, c+1, k+1) || dfs(r, c-1, k+1)
		board[r][c] = saved // 回溯：還原
		return found
	}
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			if dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}

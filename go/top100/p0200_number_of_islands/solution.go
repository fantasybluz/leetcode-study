package p0200

func numIslands(grid [][]byte) int {
	m, n, count := len(grid), len(grid[0]), 0
	var dfs func(i, j int)
	dfs = func(i, j int) {
		if i < 0 || j < 0 || i >= m || j >= n || grid[i][j] != '1' {
			return
		}
		grid[i][j] = '0' // 標記為已拜訪
		dfs(i+1, j)
		dfs(i-1, j)
		dfs(i, j+1)
		dfs(i, j-1)
	}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				count++   // 碰到沒走過的陸地 = 新島嶼
				dfs(i, j) // 把整座島淹掉，避免重複計算
			}
		}
	}
	return count
}

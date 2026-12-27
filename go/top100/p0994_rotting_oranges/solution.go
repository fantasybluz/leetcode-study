package p0994

func orangesRotting(grid [][]int) int {
	m, n, fresh := len(grid), len(grid[0]), 0
	q := [][2]int{}
	// 所有腐爛橘子同時當作 BFS 起點（多源 BFS）
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 2 {
				q = append(q, [2]int{i, j})
			} else if grid[i][j] == 1 {
				fresh++
			}
		}
	}
	minutes := 0
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	// 還有新鮮橘子且佇列非空才繼續，一層 = 一分鐘
	for fresh > 0 && len(q) > 0 {
		minutes++
		next := [][2]int{}
		for _, cur := range q {
			for _, d := range dirs {
				r, c := cur[0]+d[0], cur[1]+d[1]
				if r < 0 || c < 0 || r >= m || c >= n || grid[r][c] != 1 {
					continue
				}
				grid[r][c] = 2 // 入佇列時就標記，避免重複加入
				fresh--
				next = append(next, [2]int{r, c})
			}
		}
		q = next
	}
	if fresh > 0 {
		return -1
	}
	return minutes
}

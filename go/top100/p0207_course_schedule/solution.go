package p0207

func canFinish(numCourses int, prerequisites [][]int) bool {
	graph := make([][]int, numCourses)
	indeg := make([]int, numCourses)
	// [a, b] 表示要先修 b 才能修 a：建一條 b -> a 的邊
	for _, p := range prerequisites {
		graph[p[1]] = append(graph[p[1]], p[0])
		indeg[p[0]]++
	}
	q := []int{}
	for i, d := range indeg {
		if d == 0 {
			q = append(q, i) // 沒有先修條件的課可以直接修
		}
	}
	taken := 0
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		taken++
		for _, nxt := range graph[c] {
			indeg[nxt]--
			if indeg[nxt] == 0 {
				q = append(q, nxt) // 先修都完成了，換它可以修
			}
		}
	}
	// 有環的課程永遠不會入度歸零，所以修不完
	return taken == numCourses
}

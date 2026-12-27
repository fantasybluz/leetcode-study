package p0199

func rightSideView(root *TreeNode) []int {
	res := []int{}
	if root == nil {
		return res
	}
	q := []*TreeNode{root}
	for len(q) > 0 {
		sz := len(q)
		res = append(res, q[sz-1].Val) // 每層最後一個就是從右邊看得到的
		for _, node := range q[:sz] {
			if node.Left != nil {
				q = append(q, node.Left)
			}
			if node.Right != nil {
				q = append(q, node.Right)
			}
		}
		q = q[sz:]
	}
	return res
}

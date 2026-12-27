package p0102

func levelOrder(root *TreeNode) [][]int {
	res := [][]int{}
	if root == nil {
		return res
	}
	q := []*TreeNode{root}
	for len(q) > 0 {
		sz := len(q) // 目前佇列裡剛好是一整層
		level := make([]int, 0, sz)
		for i := 0; i < sz; i++ {
			node := q[i]
			level = append(level, node.Val)
			if node.Left != nil {
				q = append(q, node.Left)
			}
			if node.Right != nil {
				q = append(q, node.Right)
			}
		}
		q = q[sz:] // 整層處理完一次丟掉
		res = append(res, level)
	}
	return res
}

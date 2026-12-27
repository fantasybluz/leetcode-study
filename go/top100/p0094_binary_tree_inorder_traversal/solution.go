package p0094

func inorderTraversal(root *TreeNode) []int {
	res := []int{}
	st := []*TreeNode{}
	cur := root
	for cur != nil || len(st) > 0 {
		// 一路往左走到底，沿途節點先存起來
		for cur != nil {
			st = append(st, cur)
			cur = cur.Left
		}
		cur = st[len(st)-1]
		st = st[:len(st)-1]
		res = append(res, cur.Val) // 左子樹處理完才輪到自己
		cur = cur.Right            // 再處理右子樹
	}
	return res
}

package p0230

func kthSmallest(root *TreeNode, k int) int {
	st := []*TreeNode{}
	cur := root
	for cur != nil || len(st) > 0 {
		for cur != nil {
			st = append(st, cur)
			cur = cur.Left
		}
		cur = st[len(st)-1]
		st = st[:len(st)-1]
		// BST 的中序走訪是由小到大，第 k 個彈出的就是答案
		k--
		if k == 0 {
			return cur.Val
		}
		cur = cur.Right
	}
	return -1 // 題目保證 k 合法，不會走到這裡
}

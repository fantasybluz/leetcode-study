package p0114

func flatten(root *TreeNode) {
	for cur := root; cur != nil; cur = cur.Right {
		if cur.Left == nil {
			continue
		}
		// 找左子樹的最右節點，它在前序中緊接在右子樹之前
		pre := cur.Left
		for pre.Right != nil {
			pre = pre.Right
		}
		pre.Right = cur.Right // 把原本的右子樹接到它後面
		cur.Right = cur.Left  // 左子樹整個搬到右邊
		cur.Left = nil
	}
}

package p0105

func buildTree(preorder []int, inorder []int) *TreeNode {
	pos := make(map[int]int, len(inorder)) // 值 -> 在中序中的位置
	for i, v := range inorder {
		pos[v] = i
	}
	preIdx := 0 // 前序中下一個要當根的位置
	// 用中序區間 [lo, hi] 建樹
	var build func(lo, hi int) *TreeNode
	build = func(lo, hi int) *TreeNode {
		if lo > hi {
			return nil
		}
		root := &TreeNode{Val: preorder[preIdx]}
		preIdx++
		mid := pos[root.Val]
		// 前序是 根-左-右，所以一定要先建左子樹
		root.Left = build(lo, mid-1)
		root.Right = build(mid+1, hi)
		return root
	}
	return build(0, len(inorder)-1)
}

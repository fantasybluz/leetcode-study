package p0543

func diameterOfBinaryTree(root *TreeNode) int {
	best := 0
	// 回傳以 node 為起點往下最長的路徑節點數（高度）
	var depth func(node *TreeNode) int
	depth = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		l := depth(node.Left)
		r := depth(node.Right)
		best = max(best, l+r) // 經過 node 的最長路徑邊數
		return 1 + max(l, r)
	}
	depth(root)
	return best
}

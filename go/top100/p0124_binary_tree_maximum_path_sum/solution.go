package p0124

func maxPathSum(root *TreeNode) int {
	best := root.Val
	// 回傳「從 node 往下走一條單邊路徑」能得到的最大和
	var gain func(node *TreeNode) int
	gain = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		l := max(0, gain(node.Left)) // 負的貢獻乾脆不要
		r := max(0, gain(node.Right))
		best = max(best, node.Val+l+r) // 以 node 為轉折點的完整路徑
		return node.Val + max(l, r)    // 往上只能帶一邊
	}
	gain(root)
	return best
}

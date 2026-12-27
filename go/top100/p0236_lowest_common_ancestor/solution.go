package p0236

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	// 走到空或碰到 p、q 其中之一就回傳自己
	if root == nil || root == p || root == q {
		return root
	}
	l := lowestCommonAncestor(root.Left, p, q)
	r := lowestCommonAncestor(root.Right, p, q)
	if l != nil && r != nil {
		return root // p、q 分在兩邊，root 就是最近共同祖先
	}
	if l != nil { // 都在同一邊，往上傳那一邊的結果
		return l
	}
	return r
}

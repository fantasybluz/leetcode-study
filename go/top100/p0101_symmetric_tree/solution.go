package p0101

func isSymmetric(root *TreeNode) bool {
	return isMirror(root.Left, root.Right)
}

// 判斷兩棵樹是否互為鏡像
func isMirror(a, b *TreeNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil || a.Val != b.Val {
		return false
	}
	// 外側對外側、內側對內側
	return isMirror(a.Left, b.Right) && isMirror(a.Right, b.Left)
}

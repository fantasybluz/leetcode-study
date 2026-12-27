package p0226

func invertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	// 右邊兩個呼叫都算完才會賦值，所以可以直接交換
	root.Left, root.Right = invertTree(root.Right), invertTree(root.Left)
	return root
}

package p0098

import "math"

func isValidBST(root *TreeNode) bool {
	return check(root, math.MinInt, math.MaxInt)
}

// 每個節點的值必須落在開區間 (lo, hi) 內；Go 的 int 是 64 位元，邊界不會撞到節點值
func check(node *TreeNode, lo, hi int) bool {
	if node == nil {
		return true
	}
	if node.Val <= lo || node.Val >= hi {
		return false
	}
	// 往左走：上界變成自己；往右走：下界變成自己
	return check(node.Left, lo, node.Val) && check(node.Right, node.Val, hi)
}

package p0108

func sortedArrayToBST(nums []int) *TreeNode {
	if len(nums) == 0 {
		return nil
	}
	mid := (len(nums) - 1) / 2 // 取中間當根，左右節點數才會平均
	return &TreeNode{
		Val:   nums[mid],
		Left:  sortedArrayToBST(nums[:mid]), // 切 slice 不會複製元素
		Right: sortedArrayToBST(nums[mid+1:]),
	}
}
